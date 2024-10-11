package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Google is the OAuth client: Desk sends the person to Google, Google sends
// them back with a code, the code buys an id token, and the token's email
// and subject name the account.
type Google struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string // this API's callback
	AppURL       string // where to send the person afterwards
	// Overridable for tests.
	AuthURL      string
	TokenURL     string
	TokenInfoURL string
	HTTP         *http.Client
}

func (g *Google) Enabled() bool { return g != nil && g.ClientID != "" && g.ClientSecret != "" }

func (g *Google) defaults() {
	if g.AuthURL == "" {
		g.AuthURL = "https://accounts.google.com/o/oauth2/v2/auth"
	}
	if g.TokenURL == "" {
		g.TokenURL = "https://oauth2.googleapis.com/token"
	}
	if g.TokenInfoURL == "" {
		g.TokenInfoURL = "https://oauth2.googleapis.com/tokeninfo"
	}
	if g.HTTP == nil {
		g.HTTP = &http.Client{Timeout: 10 * time.Second}
	}
}

const stateCookie = "cs_oauth_state"

var ErrGoogle = errors.New("google sign-in failed")

func (s *Service) GoogleRoutes(mux *http.ServeMux, g *Google, secure bool) {
	g.defaults()
	s.google = g
	mux.HandleFunc("GET /api/auth/google/start", s.handleGoogleStart(secure))
	mux.HandleFunc("GET /api/auth/google/callback", s.handleGoogleCallback(secure))
}

func (s *Service) handleGoogleStart(secure bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.google.Enabled() {
			http.Error(w, "google sign-in is not set up", http.StatusNotFound)
			return
		}
		b := make([]byte, 16)
		rand.Read(b)
		state := hex.EncodeToString(b)
		http.SetCookie(w, &http.Cookie{Name: stateCookie, Value: state, Path: "/api/auth/google", MaxAge: 600, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
		q := url.Values{}
		q.Set("client_id", s.google.ClientID)
		q.Set("redirect_uri", s.google.RedirectURL)
		q.Set("response_type", "code")
		q.Set("scope", "openid email profile")
		q.Set("state", state)
		q.Set("prompt", "select_account")
		http.Redirect(w, r, s.google.AuthURL+"?"+q.Encode(), http.StatusFound)
	}
}

func (s *Service) handleGoogleCallback(secure bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		g := s.google
		fail := func(reason string) {
			http.Redirect(w, r, g.AppURL+"/sign-in?error="+url.QueryEscape(reason), http.StatusFound)
		}
		c, err := r.Cookie(stateCookie)
		if err != nil || c.Value == "" || c.Value != r.URL.Query().Get("state") {
			fail("That sign-in link was not ours. Try again.")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: stateCookie, Value: "", Path: "/api/auth/google", MaxAge: -1, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
		if e := r.URL.Query().Get("error"); e != "" {
			fail("Google did not sign you in.")
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			fail("Google sent no code back.")
			return
		}
		u, isNew, err := s.SignInWithGoogle(r.Context(), code)
		if err != nil {
			fail("Google sign-in failed. Try again.")
			return
		}
		token, err := s.startSession(r.Context(), u.ID)
		if err != nil {
			fail("Could not start a session.")
			return
		}
		setCookie(w, token, secure)
		to := g.AppURL + "/"
		if isNew {
			to = g.AppURL + "/onboarding"
		}
		http.Redirect(w, r, to, http.StatusFound)
	}
}

type googleIdentity struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Aud           string `json:"aud"`
}

// SignInWithGoogle swaps the code for an id token, checks it with Google,
// and finds or creates the account. An existing password account with the
// same email is linked rather than duplicated.
func (s *Service) SignInWithGoogle(ctx context.Context, code string) (User, bool, error) {
	g := s.google
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", g.ClientID)
	form.Set("client_secret", g.ClientSecret)
	form.Set("redirect_uri", g.RedirectURL)
	form.Set("grant_type", "authorization_code")
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, g.TokenURL, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := g.HTTP.Do(req)
	if err != nil {
		return User{}, false, err
	}
	defer res.Body.Close()
	var tok struct {
		IDToken string `json:"id_token"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&tok) != nil || tok.IDToken == "" {
		return User{}, false, fmt.Errorf("%w: token exchange %d", ErrGoogle, res.StatusCode)
	}

	// Google checks the token's signature for us and tells us what is in it.
	info, err := g.HTTP.Get(g.TokenInfoURL + "?id_token=" + url.QueryEscape(tok.IDToken))
	if err != nil {
		return User{}, false, err
	}
	defer info.Body.Close()
	var id googleIdentity
	if info.StatusCode != http.StatusOK || json.NewDecoder(info.Body).Decode(&id) != nil {
		return User{}, false, fmt.Errorf("%w: token check %d", ErrGoogle, info.StatusCode)
	}
	if id.Aud != g.ClientID || id.Sub == "" || id.Email == "" || id.EmailVerified != "true" {
		return User{}, false, fmt.Errorf("%w: token not for us", ErrGoogle)
	}
	return s.upsertGoogle(ctx, id)
}

func (s *Service) upsertGoogle(ctx context.Context, id googleIdentity) (User, bool, error) {
	email := strings.ToLower(strings.TrimSpace(id.Email))
	name := strings.TrimSpace(id.Name)
	if name == "" {
		name = strings.Split(email, "@")[0]
	}
	var u User
	scan := func(row pgx.Row) error { return row.Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt) }
	err := scan(s.db.QueryRow(ctx,
		`update users set picture = $2, name = case when name = '' then $3 else name end where google_sub = $1
		 returning id, email, name, created_at`, id.Sub, id.Picture, name))
	if err == nil {
		return u, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return u, false, err
	}
	// Same email already registered with a password: link the two.
	err = scan(s.db.QueryRow(ctx,
		`update users set google_sub = $1, picture = $2 where email = $3 and google_sub is null
		 returning id, email, name, created_at`, id.Sub, id.Picture, email))
	if err == nil {
		return u, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return u, false, err
	}
	err = scan(s.db.QueryRow(ctx,
		`insert into users (email, name, password_hash, google_sub, picture) values ($1, $2, '', $3, $4)
		 returning id, email, name, created_at`, email, name, id.Sub, id.Picture))
	return u, true, err
}
