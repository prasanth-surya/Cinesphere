// Package profile holds the onboarding answers: what someone likes to watch,
// in which languages, and how much time they have.
package profile

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
)

var Moods = []string{"light", "thrilling", "emotional", "thoughtful", "scary", "romantic", "funny"}
var TimeOptions = []string{"30m", "1h", "2h", "binge"}

type Profile struct {
	Languages   []string   `json:"languages"`
	Genres      []int      `json:"genres"`
	Kinds       []string   `json:"kinds"`
	Moods       []string   `json:"moods"`
	TimePerDay  string     `json:"time_per_day"`
	OnboardedAt *time.Time `json:"onboarded_at"`
}

type Service struct {
	db   *pgxpool.Pool
	auth *auth.Service
}

func New(db *pgxpool.Pool, a *auth.Service) *Service {
	return &Service{db: db, auth: a}
}

func (s *Service) Get(ctx context.Context, userID int64) (Profile, error) {
	var p Profile
	err := s.db.QueryRow(ctx,
		`select languages, genres, kinds, moods, time_per_day, onboarded_at from profiles where user_id = $1`, userID).
		Scan(&p.Languages, &p.Genres, &p.Kinds, &p.Moods, &p.TimePerDay, &p.OnboardedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{Languages: []string{}, Genres: []int{}, Kinds: []string{}, Moods: []string{}}, nil
	}
	return p, err
}

func (s *Service) Save(ctx context.Context, userID int64, p Profile) (Profile, error) {
	p = clean(p)
	_, err := s.db.Exec(ctx,
		`insert into profiles (user_id, languages, genres, kinds, moods, time_per_day, onboarded_at)
		 values ($1, $2, $3, $4, $5, $6, now())
		 on conflict (user_id) do update set
		   languages = excluded.languages, genres = excluded.genres, kinds = excluded.kinds,
		   moods = excluded.moods, time_per_day = excluded.time_per_day,
		   onboarded_at = coalesce(profiles.onboarded_at, now()), updated_at = now()`,
		userID, p.Languages, p.Genres, p.Kinds, p.Moods, p.TimePerDay)
	if err != nil {
		return p, err
	}
	return s.Get(ctx, userID)
}

func clean(p Profile) Profile {
	p.Languages = dedupe(p.Languages)
	p.Kinds = keep(dedupe(p.Kinds), []string{"movie", "tv"})
	p.Moods = keep(dedupe(p.Moods), Moods)
	if !contains(TimeOptions, p.TimePerDay) {
		p.TimePerDay = ""
	}
	if p.Genres == nil {
		p.Genres = []int{}
	}
	return p
}

func dedupe(xs []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range xs {
		if x != "" && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func keep(xs, allowed []string) []string {
	out := []string{}
	for _, x := range xs {
		if contains(allowed, x) {
			out = append(out, x)
		}
	}
	return out
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/profile", s.auth.Require(s.handleGet))
	mux.HandleFunc("PUT /api/profile", s.auth.Require(s.handleSave))
	mux.HandleFunc("GET /api/onboarding", s.handleOptions)
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	p, err := s.Get(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not read profile")
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}

func (s *Service) handleSave(w http.ResponseWriter, r *http.Request) {
	var p Profile
	if err := httpx.Decode(r, &p); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad profile")
		return
	}
	saved, err := s.Save(r.Context(), auth.UserFrom(r.Context()).ID, p)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save profile")
		return
	}
	httpx.JSON(w, http.StatusOK, saved)
}

// The choices the onboarding screens offer, so the web app and the API
// agree on the words.
func (s *Service) handleOptions(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]any{
		"kinds": []string{"movie", "tv"},
		"moods": Moods,
		"time":  TimeOptions,
	})
}
