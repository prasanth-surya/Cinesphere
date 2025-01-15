// Package library is a user's own shelf: the watchlist and their ratings.
package library

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

type Entry struct {
	tmdb.Title
	AddedAt   time.Time  `json:"added_at"`
	WatchedAt *time.Time `json:"watched_at"`
}

type Rating struct {
	Kind    string    `json:"kind"`
	TmdbID  int       `json:"tmdb_id"`
	Stars   int       `json:"stars"`
	Note    string    `json:"note"`
	RatedAt time.Time `json:"rated_at"`
}

type Service struct {
	db      *pgxpool.Pool
	auth    *auth.Service
	catalog *catalog.Service
}

func New(db *pgxpool.Pool, a *auth.Service, c *catalog.Service) *Service {
	return &Service{db: db, auth: a, catalog: c}
}

func (s *Service) Watchlist(ctx context.Context, userID int64) ([]Entry, error) {
	rows, err := s.db.Query(ctx,
		`select kind, tmdb_id, added_at, watched_at from watchlist where user_id = $1 order by added_at desc`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Entry{}
	for rows.Next() {
		var e Entry
		var kind string
		var id int
		if err := rows.Scan(&kind, &id, &e.AddedAt, &e.WatchedAt); err != nil {
			return nil, err
		}
		t, err := s.catalog.Title(ctx, kind, id)
		if err != nil {
			return nil, err
		}
		e.Title = t
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Service) Add(ctx context.Context, userID int64, kind string, id int) error {
	if _, err := s.catalog.Title(ctx, kind, id); err != nil {
		return err
	}
	_, err := s.db.Exec(ctx,
		`insert into watchlist (user_id, kind, tmdb_id) values ($1, $2, $3) on conflict do nothing`, userID, kind, id)
	return err
}

func (s *Service) Remove(ctx context.Context, userID int64, kind string, id int) error {
	_, err := s.db.Exec(ctx, `delete from watchlist where user_id = $1 and kind = $2 and tmdb_id = $3`, userID, kind, id)
	return err
}

func (s *Service) MarkWatched(ctx context.Context, userID int64, kind string, id int, watched bool) error {
	var err error
	if watched {
		if err := s.catalog.Released(ctx, kind, id); err != nil {
			return err
		}
		_, err = s.db.Exec(ctx,
			`insert into watchlist (user_id, kind, tmdb_id, watched_at) values ($1, $2, $3, now())
			 on conflict (user_id, kind, tmdb_id) do update set watched_at = now()`, userID, kind, id)
	} else {
		_, err = s.db.Exec(ctx,
			`update watchlist set watched_at = null where user_id = $1 and kind = $2 and tmdb_id = $3`, userID, kind, id)
	}
	return err
}

func (s *Service) Ratings(ctx context.Context, userID int64) ([]Rating, error) {
	rows, err := s.db.Query(ctx,
		`select kind, tmdb_id, stars, note, rated_at from ratings where user_id = $1 order by rated_at desc`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Rating])
}

func (s *Service) Rate(ctx context.Context, userID int64, kind string, id, stars int, note string) (Rating, error) {
	// A rating always refers to a title the cache knows, so later sums over
	// genres and languages have something to join on.
	if err := s.catalog.Released(ctx, kind, id); err != nil {
		return Rating{}, err
	}
	var r Rating
	err := s.db.QueryRow(ctx,
		`insert into ratings (user_id, kind, tmdb_id, stars, note) values ($1, $2, $3, $4, $5)
		 on conflict (user_id, kind, tmdb_id) do update set stars = excluded.stars, note = excluded.note, rated_at = now()
		 returning kind, tmdb_id, stars, note, rated_at`, userID, kind, id, stars, note).
		Scan(&r.Kind, &r.TmdbID, &r.Stars, &r.Note, &r.RatedAt)
	return r, err
}

func (s *Service) Unrate(ctx context.Context, userID int64, kind string, id int) error {
	_, err := s.db.Exec(ctx, `delete from ratings where user_id = $1 and kind = $2 and tmdb_id = $3`, userID, kind, id)
	return err
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/watchlist", s.auth.Require(s.handleWatchlist))
	mux.HandleFunc("PUT /api/watchlist/{kind}/{id}", s.auth.Require(s.handleAdd))
	mux.HandleFunc("DELETE /api/watchlist/{kind}/{id}", s.auth.Require(s.handleRemove))
	mux.HandleFunc("PUT /api/watchlist/{kind}/{id}/watched", s.auth.Require(s.handleWatched))
	mux.HandleFunc("GET /api/ratings", s.auth.Require(s.handleRatings))
	mux.HandleFunc("PUT /api/ratings/{kind}/{id}", s.auth.Require(s.handleRate))
	mux.HandleFunc("DELETE /api/ratings/{kind}/{id}", s.auth.Require(s.handleUnrate))
}

func target(r *http.Request) (string, int, bool) {
	kind := r.PathValue("kind")
	id, _ := strconv.Atoi(r.PathValue("id"))
	return kind, id, catalog.ValidKind(kind) && id > 0
}

func (s *Service) handleWatchlist(w http.ResponseWriter, r *http.Request) {
	list, err := s.Watchlist(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not read the watchlist")
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (s *Service) handleAdd(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := target(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	err := s.Add(r.Context(), auth.UserFrom(r.Context()).ID, kind, id)
	var e *tmdb.Error
	if errors.As(err, &e) && e.Status == http.StatusNotFound {
		httpx.Error(w, http.StatusNotFound, "no such title")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not add to the watchlist")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleRemove(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := target(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	if err := s.Remove(r.Context(), auth.UserFrom(r.Context()).ID, kind, id); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not remove")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleWatched(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := target(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		Watched bool `json:"watched"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "watched is required")
		return
	}
	if err := s.MarkWatched(r.Context(), auth.UserFrom(r.Context()).ID, kind, id, in.Watched); catalog.NotOut(w, err) {
		return
	} else if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not update")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleRatings(w http.ResponseWriter, r *http.Request) {
	list, err := s.Ratings(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not read ratings")
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (s *Service) handleRate(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := target(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		Stars int    `json:"stars"`
		Note  string `json:"note"`
	}
	if err := httpx.Decode(r, &in); err != nil || in.Stars < 1 || in.Stars > 5 || len(in.Note) > 2000 {
		httpx.Error(w, http.StatusBadRequest, "stars must be 1 to 5")
		return
	}
	rating, err := s.Rate(r.Context(), auth.UserFrom(r.Context()).ID, kind, id, in.Stars, in.Note)
	if catalog.NotOut(w, err) {
		return
	}
	var e *tmdb.Error
	if errors.As(err, &e) && e.Status == http.StatusNotFound {
		httpx.Error(w, http.StatusNotFound, "no such title")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save the rating")
		return
	}
	httpx.JSON(w, http.StatusOK, rating)
}

func (s *Service) handleUnrate(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := target(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	if err := s.Unrate(r.Context(), auth.UserFrom(r.Context()).ID, kind, id); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not remove the rating")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
