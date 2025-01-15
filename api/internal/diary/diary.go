// Package diary records what was actually watched: dated entries that
// allow rewatches, reviews beside ratings, and where someone is in a show.
package diary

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
	ID        int64      `json:"id"`
	Kind      string     `json:"kind"`
	TmdbID    int        `json:"tmdb_id"`
	WatchedOn string     `json:"watched_on"`
	Note      string     `json:"note"`
	Title     tmdb.Title `json:"title"`
}

type Review struct {
	Kind     string    `json:"kind"`
	TmdbID   int       `json:"tmdb_id"`
	Stars    int       `json:"stars"`
	Review   string    `json:"review"`
	Spoilers bool      `json:"spoilers"`
	Public   bool      `json:"public"`
	RatedAt  time.Time `json:"rated_at"`
}

type Progress struct {
	TmdbID     int        `json:"tmdb_id"`
	Status     string     `json:"status"`
	Watched    [][2]int   `json:"watched"` // season, episode pairs
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

type Service struct {
	db      *pgxpool.Pool
	auth    *auth.Service
	catalog *catalog.Service
}

func New(db *pgxpool.Pool, a *auth.Service, c *catalog.Service) *Service {
	return &Service{db: db, auth: a, catalog: c}
}

// Log adds a diary entry and, for the shelf, marks the watchlist row
// watched. A second entry for the same title is a rewatch.
func (s *Service) Log(ctx context.Context, userID int64, kind string, id int, watchedOn, note string) (Entry, error) {
	if err := s.catalog.Released(ctx, kind, id); err != nil {
		return Entry{}, err
	}
	day := time.Now()
	if watchedOn != "" {
		var err error
		if day, err = time.Parse("2006-01-02", watchedOn); err != nil {
			return Entry{}, ErrBadDate
		}
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Entry{}, err
	}
	defer tx.Rollback(ctx)
	var e Entry
	err = tx.QueryRow(ctx,
		`insert into diary (user_id, kind, tmdb_id, watched_on, note) values ($1, $2, $3, $4, $5)
		 returning id, kind, tmdb_id, to_char(watched_on, 'YYYY-MM-DD'), note`,
		userID, kind, id, day, note).Scan(&e.ID, &e.Kind, &e.TmdbID, &e.WatchedOn, &e.Note)
	if err != nil {
		return Entry{}, err
	}
	_, err = tx.Exec(ctx,
		`insert into watchlist (user_id, kind, tmdb_id, watched_at) values ($1, $2, $3, now())
		 on conflict (user_id, kind, tmdb_id) do update set watched_at = coalesce(watchlist.watched_at, now())`, userID, kind, id)
	if err != nil {
		return Entry{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Entry{}, err
	}
	e.Title, _ = s.catalog.Title(ctx, kind, id)
	return e, nil
}

var ErrBadDate = errors.New("watched_on must be a date like 2024-03-09")

func (s *Service) Entries(ctx context.Context, userID int64, year int) ([]Entry, error) {
	rows, err := s.db.Query(ctx,
		`select id, kind, tmdb_id, to_char(watched_on, 'YYYY-MM-DD'), note from diary
		 where user_id = $1 and ($2 = 0 or extract(year from watched_on) = $2)
		 order by watched_on desc, id desc limit 500`, userID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Kind, &e.TmdbID, &e.WatchedOn, &e.Note); err != nil {
			return nil, err
		}
		if e.Title, err = s.catalog.Title(ctx, e.Kind, e.TmdbID); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Service) Remove(ctx context.Context, userID, id int64) error {
	_, err := s.db.Exec(ctx, `delete from diary where user_id = $1 and id = $2`, userID, id)
	return err
}

func (s *Service) Note(ctx context.Context, userID, id int64, note string) error {
	tag, err := s.db.Exec(ctx, `update diary set note = $3 where user_id = $1 and id = $2`, userID, id, note)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// Review writes the words beside an existing rating, or makes one.
func (s *Service) Review(ctx context.Context, userID int64, kind string, id, stars int, review string, spoilers, public bool) (Review, error) {
	if err := s.catalog.Released(ctx, kind, id); err != nil {
		return Review{}, err
	}
	var r Review
	err := s.db.QueryRow(ctx,
		`insert into ratings (user_id, kind, tmdb_id, stars, review, spoilers, public)
		 values ($1, $2, $3, $4, $5, $6, $7)
		 on conflict (user_id, kind, tmdb_id) do update set
		   stars = excluded.stars, review = excluded.review, spoilers = excluded.spoilers, public = excluded.public, rated_at = now()
		 returning kind, tmdb_id, stars, review, spoilers, public, rated_at`,
		userID, kind, id, stars, review, spoilers, public).
		Scan(&r.Kind, &r.TmdbID, &r.Stars, &r.Review, &r.Spoilers, &r.Public, &r.RatedAt)
	return r, err
}

func (s *Service) MyReview(ctx context.Context, userID int64, kind string, id int) (*Review, error) {
	var r Review
	err := s.db.QueryRow(ctx,
		`select kind, tmdb_id, stars, review, spoilers, public, rated_at from ratings where user_id = $1 and kind = $2 and tmdb_id = $3`,
		userID, kind, id).Scan(&r.Kind, &r.TmdbID, &r.Stars, &r.Review, &r.Spoilers, &r.Public, &r.RatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Service) SetEpisodes(ctx context.Context, userID int64, showID int, pairs [][2]int, watched bool) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, p := range pairs {
		if watched {
			_, err = tx.Exec(ctx, `insert into episode_progress (user_id, tmdb_id, season, episode) values ($1, $2, $3, $4) on conflict do nothing`, userID, showID, p[0], p[1])
		} else {
			_, err = tx.Exec(ctx, `delete from episode_progress where user_id = $1 and tmdb_id = $2 and season = $3 and episode = $4`, userID, showID, p[0], p[1])
		}
		if err != nil {
			return err
		}
	}
	// Watching an episode means the show is being watched, unless already
	// marked otherwise.
	if watched && len(pairs) > 0 {
		_, err = tx.Exec(ctx, `insert into show_status (user_id, tmdb_id, status) values ($1, $2, 'watching') on conflict do nothing`, userID, showID)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Service) SetStatus(ctx context.Context, userID int64, showID int, status string) error {
	_, err := s.db.Exec(ctx,
		`insert into show_status (user_id, tmdb_id, status, finished_at)
		 values ($1, $2, $3, case when $3 = 'completed' then now() end)
		 on conflict (user_id, tmdb_id) do update set status = excluded.status,
		   finished_at = case when excluded.status = 'completed' then coalesce(show_status.finished_at, now()) else null end,
		   updated_at = now()`, userID, showID, status)
	return err
}

func (s *Service) ShowProgress(ctx context.Context, userID int64, showID int) (Progress, error) {
	p := Progress{TmdbID: showID, Watched: [][2]int{}}
	err := s.db.QueryRow(ctx, `select status, started_at, finished_at from show_status where user_id = $1 and tmdb_id = $2`, userID, showID).
		Scan(&p.Status, &p.StartedAt, &p.FinishedAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return p, err
	}
	rows, err := s.db.Query(ctx, `select season, episode from episode_progress where user_id = $1 and tmdb_id = $2 order by season, episode`, userID, showID)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var pair [2]int
		if err := rows.Scan(&pair[0], &pair[1]); err != nil {
			return p, err
		}
		p.Watched = append(p.Watched, pair)
	}
	return p, rows.Err()
}

// Shows being watched, for the Continue watching row.
func (s *Service) Continuing(ctx context.Context, userID int64) ([]Progress, error) {
	rows, err := s.db.Query(ctx, `select tmdb_id from show_status where user_id = $1 and status = 'watching' order by updated_at desc limit 14`, userID)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return nil, err
	}
	out := []Progress{}
	for _, id := range ids {
		p, err := s.ShowProgress(ctx, userID, id)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/diary", s.auth.Require(s.handleEntries))
	mux.HandleFunc("POST /api/diary", s.auth.Require(s.handleLog))
	mux.HandleFunc("PUT /api/diary/{id}", s.auth.Require(s.handleNote))
	mux.HandleFunc("DELETE /api/diary/{id}", s.auth.Require(s.handleRemove))
	mux.HandleFunc("GET /api/reviews/{kind}/{id}", s.auth.Require(s.handleMyReview))
	mux.HandleFunc("PUT /api/reviews/{kind}/{id}", s.auth.Require(s.handleReview))
	mux.HandleFunc("GET /api/shows/{id}/progress", s.auth.Require(s.handleProgress))
	mux.HandleFunc("PUT /api/shows/{id}/episodes", s.auth.Require(s.handleEpisodes))
	mux.HandleFunc("PUT /api/shows/{id}/status", s.auth.Require(s.handleStatus))
}

func (s *Service) handleEntries(w http.ResponseWriter, r *http.Request) {
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	out, err := s.Entries(r.Context(), auth.UserFrom(r.Context()).ID, year)
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not read the diary")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (s *Service) handleLog(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kind      string `json:"kind"`
		TmdbID    int    `json:"tmdb_id"`
		WatchedOn string `json:"watched_on"`
		Note      string `json:"note"`
	}
	if err := httpx.Decode(r, &in); err != nil || !catalog.ValidKind(in.Kind) || in.TmdbID <= 0 || len(in.Note) > 4000 {
		httpx.Error(w, http.StatusBadRequest, "kind and tmdb_id are required")
		return
	}
	e, err := s.Log(r.Context(), auth.UserFrom(r.Context()).ID, in.Kind, in.TmdbID, in.WatchedOn, in.Note)
	if catalog.NotOut(w, err) {
		return
	}
	if errors.Is(err, ErrBadDate) {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	var te *tmdb.Error
	if errors.As(err, &te) && te.Status == http.StatusNotFound {
		httpx.Error(w, http.StatusNotFound, "no such title")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not save the entry")
		return
	}
	httpx.JSON(w, http.StatusCreated, e)
}

func (s *Service) handleNote(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var in struct {
		Note string `json:"note"`
	}
	if err := httpx.Decode(r, &in); err != nil || len(in.Note) > 4000 {
		httpx.Error(w, http.StatusBadRequest, "note is required")
		return
	}
	err := s.Note(r.Context(), auth.UserFrom(r.Context()).ID, id, in.Note)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save the note")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleRemove(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := s.Remove(r.Context(), auth.UserFrom(r.Context()).ID, id); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not remove the entry")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func target(r *http.Request) (string, int, bool) {
	kind := r.PathValue("kind")
	id, _ := strconv.Atoi(r.PathValue("id"))
	return kind, id, catalog.ValidKind(kind) && id > 0
}

func (s *Service) handleMyReview(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := target(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	rv, err := s.MyReview(r.Context(), auth.UserFrom(r.Context()).ID, kind, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not read the review")
		return
	}
	if rv == nil {
		httpx.JSON(w, http.StatusOK, nil)
		return
	}
	httpx.JSON(w, http.StatusOK, rv)
}

func (s *Service) handleReview(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := target(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	var in struct {
		Stars    int    `json:"stars"`
		Review   string `json:"review"`
		Spoilers bool   `json:"spoilers"`
		Public   bool   `json:"public"`
	}
	if err := httpx.Decode(r, &in); err != nil || in.Stars < 1 || in.Stars > 5 || len(in.Review) > 10000 {
		httpx.Error(w, http.StatusBadRequest, "stars must be 1 to 5")
		return
	}
	rv, err := s.Review(r.Context(), auth.UserFrom(r.Context()).ID, kind, id, in.Stars, in.Review, in.Spoilers, in.Public)
	if catalog.NotOut(w, err) {
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save the review")
		return
	}
	httpx.JSON(w, http.StatusOK, rv)
}

func showID(r *http.Request) int {
	id, _ := strconv.Atoi(r.PathValue("id"))
	return id
}

func (s *Service) handleProgress(w http.ResponseWriter, r *http.Request) {
	id := showID(r)
	if id <= 0 {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	p, err := s.ShowProgress(r.Context(), auth.UserFrom(r.Context()).ID, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not read progress")
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}

func (s *Service) handleEpisodes(w http.ResponseWriter, r *http.Request) {
	id := showID(r)
	var in struct {
		Episodes [][2]int `json:"episodes"`
		Watched  bool     `json:"watched"`
	}
	if err := httpx.Decode(r, &in); err != nil || id <= 0 || len(in.Episodes) == 0 || len(in.Episodes) > 500 {
		httpx.Error(w, http.StatusBadRequest, "episodes are required")
		return
	}
	for _, p := range in.Episodes {
		if p[0] <= 0 || p[1] <= 0 {
			httpx.Error(w, http.StatusBadRequest, "season and episode start at 1")
			return
		}
	}
	if err := s.SetEpisodes(r.Context(), auth.UserFrom(r.Context()).ID, id, in.Episodes, in.Watched); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save progress")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleStatus(w http.ResponseWriter, r *http.Request) {
	id := showID(r)
	var in struct {
		Status string `json:"status"`
	}
	allowed := map[string]bool{"watching": true, "paused": true, "completed": true, "dropped": true}
	if err := httpx.Decode(r, &in); err != nil || id <= 0 || !allowed[in.Status] {
		httpx.Error(w, http.StatusBadRequest, "status must be watching, paused, completed or dropped")
		return
	}
	if err := s.SetStatus(r.Context(), auth.UserFrom(r.Context()).ID, id, in.Status); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save the status")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
