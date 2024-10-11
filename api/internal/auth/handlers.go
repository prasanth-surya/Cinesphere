package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
)

const cookieName = "cs_session"

type ctxKey struct{}

func (s *Service) Routes(mux *http.ServeMux, secure bool) {
	mux.HandleFunc("POST /api/auth/register", s.handleRegister(secure))
	mux.HandleFunc("POST /api/auth/login", s.handleLogin(secure))
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout(secure))
	mux.HandleFunc("GET /api/auth/providers", s.handleProviders)
	mux.HandleFunc("GET /api/auth/me", s.Require(s.handleMe))
	mux.HandleFunc("PUT /api/auth/me", s.Require(s.handleRename))
	mux.HandleFunc("DELETE /api/auth/me", s.Require(s.handleDelete(secure)))
}

func (s *Service) handleRename(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if err := httpx.Decode(r, &in); err != nil || strings.TrimSpace(in.Name) == "" || len(in.Name) > 80 {
		httpx.Error(w, http.StatusBadRequest, "a name up to 80 characters is required")
		return
	}
	u, err := s.Rename(r.Context(), UserFrom(r.Context()).ID, in.Name)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save the name")
		return
	}
	httpx.JSON(w, http.StatusOK, u)
}

func (s *Service) handleDelete(secure bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Password string `json:"password"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			httpx.Error(w, http.StatusBadRequest, "password is required")
			return
		}
		err := s.DeleteAccount(r.Context(), UserFrom(r.Context()).ID, in.Password)
		if errors.Is(err, ErrBadLogin) {
			httpx.Error(w, http.StatusUnauthorized, "wrong password")
			return
		}
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "could not delete the account")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
		w.WriteHeader(http.StatusNoContent)
	}
}

// Require wraps a handler so it only runs with a signed-in user in the context.
func (s *Service) Require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "sign in first")
			return
		}
		u, err := s.UserByToken(r.Context(), c.Value)
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "sign in first")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	}
}

func UserFrom(ctx context.Context) User {
	u, _ := ctx.Value(ctxKey{}).(User)
	return u
}

func (s *Service) handleRegister(secure bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Email    string `json:"email"`
			Name     string `json:"name"`
			Password string `json:"password"`
		}
		if err := httpx.Decode(r, &in); err != nil || in.Email == "" || in.Name == "" {
			httpx.Error(w, http.StatusBadRequest, "email, name and password are required")
			return
		}
		u, token, err := s.Register(r.Context(), in.Email, in.Name, in.Password)
		switch {
		case errors.Is(err, ErrEmailTaken):
			httpx.Error(w, http.StatusConflict, err.Error())
			return
		case errors.Is(err, ErrWeakPassword):
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		case err != nil:
			httpx.Error(w, http.StatusInternalServerError, "could not register")
			return
		}
		setCookie(w, token, secure)
		httpx.JSON(w, http.StatusCreated, u)
	}
}

func (s *Service) handleLogin(secure bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			httpx.Error(w, http.StatusBadRequest, "email and password are required")
			return
		}
		u, token, err := s.Login(r.Context(), in.Email, in.Password)
		if errors.Is(err, ErrBadLogin) || errors.Is(err, ErrUseGoogle) {
			httpx.Error(w, http.StatusUnauthorized, err.Error())
			return
		}
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "could not sign in")
			return
		}
		setCookie(w, token, secure)
		httpx.JSON(w, http.StatusOK, u)
	}
}

func (s *Service) handleLogout(secure bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(cookieName); err == nil {
			s.Logout(r.Context(), c.Value)
		}
		http.SetCookie(w, &http.Cookie{
			Name: cookieName, Value: "", Path: "/", MaxAge: -1,
			HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
		})
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Service) handleMe(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, UserFrom(r.Context()))
}

func setCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(sessionTTL),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// Which ways in exist, so the sign-in page shows only real buttons.
func (s *Service) handleProviders(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]bool{"password": true, "google": s.google.Enabled()})
}
