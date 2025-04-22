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

// Moods, in the order shown; suggest.MoodList says what each one means.
var Moods = []string{"light", "funny", "thrilling", "action", "scary", "dark", "mysterious", "emotional", "romantic", "thoughtful", "inspiring", "adventurous", "weird", "nostalgic"}
var TimeOptions = []string{"30m", "1h", "2h", "binge"}

// How someone likes a story told. These feed the recommendations once a
// title's keywords are known; until then they are kept and shown back.
var Styles = []string{
	"mind-bending", "twists", "slow-burn", "emotional", "complex-characters", "realistic",
	"dark", "nonlinear", "world-building", "visual", "character-driven", "fast-paced",
}
var RuntimeOptions = []string{"short", "medium", "long"}
var EraOptions = []string{"classic", "modern", "any"}
var ReachOptions = []string{"popular", "hidden", "mix"}
var AudioOptions = []string{"original", "dubbed", "either"}
var ShowStatusOptions = []string{"completed", "running", "either"}

type Favourite struct {
	Kind   string `json:"kind"`
	TmdbID int    `json:"tmdb_id"`
}

type Profile struct {
	Languages   []string    `json:"languages"`
	Genres      []int       `json:"genres"`
	Kinds       []string    `json:"kinds"`
	Moods       []string    `json:"moods"`
	TimePerDay  string      `json:"time_per_day"`
	Styles      []string    `json:"styles"`
	Runtime     string      `json:"runtime"`
	Era         string      `json:"era"`
	Reach       string      `json:"reach"`
	Audio       string      `json:"audio"`
	ShowStatus  string      `json:"show_status"`
	AvoidGenres []int       `json:"avoid_genres"`
	Favourites  []Favourite `json:"favourites"`
	OnboardedAt *time.Time  `json:"onboarded_at"`
}

func empty() Profile {
	return Profile{Languages: []string{}, Genres: []int{}, Kinds: []string{}, Moods: []string{},
		Styles: []string{}, AvoidGenres: []int{}, Favourites: []Favourite{}}
}

type Service struct {
	db   *pgxpool.Pool
	auth *auth.Service
}

func New(db *pgxpool.Pool, a *auth.Service) *Service {
	return &Service{db: db, auth: a}
}

func (s *Service) Get(ctx context.Context, userID int64) (Profile, error) {
	p := empty()
	err := s.db.QueryRow(ctx,
		`select languages, genres, kinds, moods, time_per_day, styles, runtime, era, reach, audio, show_status, avoid_genres, onboarded_at
		 from profiles where user_id = $1`, userID).
		Scan(&p.Languages, &p.Genres, &p.Kinds, &p.Moods, &p.TimePerDay, &p.Styles, &p.Runtime, &p.Era, &p.Reach,
			&p.Audio, &p.ShowStatus, &p.AvoidGenres, &p.OnboardedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return empty(), nil
	}
	if err != nil {
		return p, err
	}
	rows, err := s.db.Query(ctx, `select kind, tmdb_id from favourites where user_id = $1 order by added_at`, userID)
	if err != nil {
		return p, err
	}
	p.Favourites, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Favourite])
	if p.Favourites == nil {
		p.Favourites = []Favourite{}
	}
	return p, err
}

func (s *Service) Save(ctx context.Context, userID int64, p Profile) (Profile, error) {
	p = clean(p)
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return p, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx,
		`insert into profiles (user_id, languages, genres, kinds, moods, time_per_day, styles, runtime, era, reach, audio, show_status, avoid_genres, onboarded_at)
		 values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, now())
		 on conflict (user_id) do update set
		   languages = excluded.languages, genres = excluded.genres, kinds = excluded.kinds,
		   moods = excluded.moods, time_per_day = excluded.time_per_day, styles = excluded.styles,
		   runtime = excluded.runtime, era = excluded.era, reach = excluded.reach, audio = excluded.audio,
		   show_status = excluded.show_status, avoid_genres = excluded.avoid_genres,
		   onboarded_at = coalesce(profiles.onboarded_at, now()), updated_at = now()`,
		userID, p.Languages, p.Genres, p.Kinds, p.Moods, p.TimePerDay, p.Styles, p.Runtime, p.Era, p.Reach,
		p.Audio, p.ShowStatus, p.AvoidGenres)
	if err != nil {
		return p, err
	}
	if _, err := tx.Exec(ctx, `delete from favourites where user_id = $1`, userID); err != nil {
		return p, err
	}
	for _, f := range p.Favourites {
		if _, err := tx.Exec(ctx, `insert into favourites (user_id, kind, tmdb_id) values ($1, $2, $3) on conflict do nothing`,
			userID, f.Kind, f.TmdbID); err != nil {
			return p, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return p, err
	}
	return s.Get(ctx, userID)
}

func clean(p Profile) Profile {
	p.Languages = dedupe(p.Languages)
	p.Kinds = keep(dedupe(p.Kinds), []string{"movie", "tv"})
	p.Moods = keep(dedupe(p.Moods), Moods)
	p.Styles = keep(dedupe(p.Styles), Styles)
	p.TimePerDay = oneOf(p.TimePerDay, TimeOptions)
	p.Runtime = oneOf(p.Runtime, RuntimeOptions)
	p.Era = oneOf(p.Era, EraOptions)
	p.Reach = oneOf(p.Reach, ReachOptions)
	p.Audio = oneOf(p.Audio, AudioOptions)
	p.ShowStatus = oneOf(p.ShowStatus, ShowStatusOptions)
	if p.Genres == nil {
		p.Genres = []int{}
	}
	if p.AvoidGenres == nil {
		p.AvoidGenres = []int{}
	}
	// A genre cannot be both wanted and avoided; avoiding wins.
	wanted := []int{}
	for _, g := range p.Genres {
		if !containsInt(p.AvoidGenres, g) {
			wanted = append(wanted, g)
		}
	}
	p.Genres = wanted
	favs := []Favourite{}
	for _, f := range p.Favourites {
		if (f.Kind == "movie" || f.Kind == "tv") && f.TmdbID > 0 && len(favs) < 10 {
			favs = append(favs, f)
		}
	}
	p.Favourites = favs
	return p
}

func oneOf(v string, allowed []string) string {
	if contains(allowed, v) {
		return v
	}
	return ""
}

func containsInt(xs []int, x int) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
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
		"kinds":       []string{"movie", "tv"},
		"moods":       Moods,
		"time":        TimeOptions,
		"styles":      Styles,
		"runtime":     RuntimeOptions,
		"era":         EraOptions,
		"reach":       ReachOptions,
		"audio":       AudioOptions,
		"show_status": ShowStatusOptions,
	})
}
