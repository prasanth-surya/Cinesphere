package auth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
)

// A stand-in for Google: hands out a token for any code and describes it.
func fakeGoogle(t *testing.T, identity map[string]string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			r.ParseForm()
			if r.Form.Get("code") != "good-code" || r.Form.Get("client_secret") != "secret" {
				w.WriteHeader(400)
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"id_token": "tok"})
		case "/tokeninfo":
			json.NewEncoder(w).Encode(identity)
		}
	}))
}

func googleServer(t *testing.T, identity map[string]string) (*httptest.Server, *http.Client) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	pool.Exec(ctx, `delete from users where email in ('g@example.com', 'linked@example.com')`)
	fake := fakeGoogle(t, identity)
	mux := http.NewServeMux()
	a := auth.New(pool)
	a.Routes(mux, false)
	a.GoogleRoutes(mux, &auth.Google{
		ClientID: "client", ClientSecret: "secret", RedirectURL: "http://api/cb", AppURL: "http://app",
		AuthURL: fake.URL + "/auth", TokenURL: fake.URL + "/token", TokenInfoURL: fake.URL + "/tokeninfo",
	}, false)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); fake.Close(); pool.Close() })
	c := &http.Client{Jar: newJar(), CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return srv, c
}

func start(t *testing.T, c *http.Client, srv *httptest.Server) string {
	t.Helper()
	res, err := c.Get(srv.URL + "/api/auth/google/start")
	if err != nil || res.StatusCode != http.StatusFound {
		t.Fatalf("start: %v %v", err, res)
	}
	res.Body.Close()
	to, _ := url.Parse(res.Header.Get("Location"))
	if to.Query().Get("client_id") != "client" || to.Query().Get("scope") != "openid email profile" {
		t.Fatalf("auth url %s", to)
	}
	return to.Query().Get("state")
}

func TestGoogleSignInCreatesAndThenFindsTheAccount(t *testing.T) {
	srv, c := googleServer(t, map[string]string{"sub": "g-1", "email": "G@Example.com", "email_verified": "true", "name": "Gee", "aud": "client"})
	state := start(t, c, srv)
	res, _ := c.Get(srv.URL + "/api/auth/google/callback?code=good-code&state=" + state)
	res.Body.Close()
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != "http://app/onboarding" {
		t.Fatalf("callback: %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	me, _ := c.Get(srv.URL + "/api/auth/me")
	var u auth.User
	json.NewDecoder(me.Body).Decode(&u)
	if u.Email != "g@example.com" || u.Name != "Gee" {
		t.Fatalf("me %+v", u)
	}
	// The second time is a plain sign-in, straight to the home page.
	state = start(t, c, srv)
	res, _ = c.Get(srv.URL + "/api/auth/google/callback?code=good-code&state=" + state)
	res.Body.Close()
	if res.Header.Get("Location") != "http://app/" {
		t.Fatalf("second sign-in went to %s", res.Header.Get("Location"))
	}
	// A password login for a Google-only account says so.
	if r := post(t, c, srv.URL+"/api/auth/login", `{"email":"g@example.com","password":"anything"}`); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("password login: %d", r.StatusCode)
	}
}

func TestGoogleLinksAnExistingPasswordAccount(t *testing.T) {
	srv, c := googleServer(t, map[string]string{"sub": "g-2", "email": "linked@example.com", "email_verified": "true", "name": "Linked", "aud": "client"})
	post(t, c, srv.URL+"/api/auth/register", `{"email":"linked@example.com","name":"Before","password":"long-enough"}`)
	post(t, c, srv.URL+"/api/auth/logout", ``)
	state := start(t, c, srv)
	res, _ := c.Get(srv.URL + "/api/auth/google/callback?code=good-code&state=" + state)
	res.Body.Close()
	if res.Header.Get("Location") != "http://app/" {
		t.Fatalf("linking should not re-onboard: %s", res.Header.Get("Location"))
	}
	me, _ := c.Get(srv.URL + "/api/auth/me")
	var u auth.User
	json.NewDecoder(me.Body).Decode(&u)
	if u.Name != "Before" {
		t.Fatalf("name should stay: %+v", u)
	}
}

func TestGoogleRefusals(t *testing.T) {
	srv, c := googleServer(t, map[string]string{"sub": "g-3", "email": "g@example.com", "email_verified": "true", "aud": "someone-else"})
	state := start(t, c, srv)
	res, _ := c.Get(srv.URL + "/api/auth/google/callback?code=good-code&state=wrong")
	res.Body.Close()
	if !strings.Contains(res.Header.Get("Location"), "/sign-in?error=") {
		t.Fatalf("bad state: %s", res.Header.Get("Location"))
	}
	state = start(t, c, srv)
	res, _ = c.Get(srv.URL + "/api/auth/google/callback?code=good-code&state=" + state)
	res.Body.Close()
	if !strings.Contains(res.Header.Get("Location"), "/sign-in?error=") {
		t.Fatalf("wrong audience accepted: %s", res.Header.Get("Location"))
	}
	me, _ := c.Get(srv.URL + "/api/auth/me")
	if me.StatusCode != http.StatusUnauthorized {
		t.Fatal("a refused sign-in left a session")
	}
	var providers map[string]bool
	r, _ := http.Get(srv.URL + "/api/auth/providers")
	json.NewDecoder(r.Body).Decode(&providers)
	if !providers["google"] || !providers["password"] {
		t.Fatalf("providers %v", providers)
	}
}
