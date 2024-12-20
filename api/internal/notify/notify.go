// Package notify keeps the small in-app inbox: a new follower, a liked
// review, a watchlisted title that has come out. Each kind can be switched
// off, and the same notice is never sent twice.
package notify

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
)

type Notification struct {
	ID        int64      `json:"id"`
	Kind      string     `json:"kind"`
	Text      string     `json:"text"`
	Link      string     `json:"link"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
}

type Settings struct {
	Social   bool `json:"social"`
	Releases bool `json:"releases"`
}

type Service struct {
	db      *pgxpool.Pool
	auth    *auth.Service
	catalog *catalog.Service
}

func New(db *pgxpool.Pool, a *auth.Service, c *catalog.Service) *Service {
	return &Service{db: db, auth: a, catalog: c}
}

// add stores one notice unless the person switched that kind off or already has it.
func (s *Service) add(ctx context.Context, userID int64, kind string, actorID int64, titleKind string, tmdbID int, text, link string) error {
	column := "notify_releases"
	if kind == "follower" || kind == "like" {
		column = "notify_social"
	}
	_, err := s.db.Exec(ctx,
		`insert into notifications (user_id, kind, actor_id, title_kind, tmdb_id, text, link)
		 select $1, $2, $3, $4, $5, $6, $7 from users where id = $1 and `+column+`
		 on conflict do nothing`, userID, kind, actorID, titleKind, tmdbID, text, link)
	return err
}

func (s *Service) name(ctx context.Context, userID int64) (name, username string) {
	s.db.QueryRow(ctx, `select name, coalesce(username, '') from users where id = $1`, userID).Scan(&name, &username)
	return
}

// Followed tells someone they have a new follower.
func (s *Service) Followed(ctx context.Context, followerID, userID int64) error {
	name, username := s.name(ctx, followerID)
	return s.add(ctx, userID, "follower", followerID, "", 0, name+" started following you", "/u/"+username)
}

// Liked tells a reviewer someone liked their review.
func (s *Service) Liked(ctx context.Context, likerID, authorID int64, kind string, tmdbID int) error {
	name, _ := s.name(ctx, likerID)
	t, err := s.catalog.Title(ctx, kind, tmdbID)
	if err != nil {
		return err
	}
	return s.add(ctx, authorID, "like", likerID, kind, tmdbID, name+" liked your review of "+t.Title, "/title/"+kind+"/"+itoa(tmdbID))
}

// releases notices watchlisted titles that came out in the last week.
func (s *Service) releases(ctx context.Context, userID int64) {
	rows, err := s.db.Query(ctx,
		`select t.kind, t.tmdb_id, t.title from watchlist w join titles t on t.kind = w.kind and t.tmdb_id = w.tmdb_id
		 where w.user_id = $1 and w.watched_at is null and t.release_date <> ''
		   and t.release_date::date between current_date - 7 and current_date`, userID)
	if err != nil {
		return
	}
	type hit struct {
		kind, title string
		id          int
	}
	var hits []hit
	for rows.Next() {
		var h hit
		if rows.Scan(&h.kind, &h.id, &h.title) == nil {
			hits = append(hits, h)
		}
	}
	rows.Close()
	for _, h := range hits {
		s.add(ctx, userID, "release", 0, h.kind, h.id, h.title+" is out now", "/title/"+h.kind+"/"+itoa(h.id))
	}
}

func (s *Service) List(ctx context.Context, userID int64) ([]Notification, error) {
	s.releases(ctx, userID)
	rows, err := s.db.Query(ctx,
		`select id, kind, text, link, created_at, read_at from notifications where user_id = $1 order by created_at desc, id desc limit 50`, userID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Notification])
	if out == nil {
		out = []Notification{}
	}
	return out, err
}

func (s *Service) Unread(ctx context.Context, userID int64) int {
	s.releases(ctx, userID)
	var n int
	s.db.QueryRow(ctx, `select count(*) from notifications where user_id = $1 and read_at is null`, userID).Scan(&n)
	return n
}

func (s *Service) MarkRead(ctx context.Context, userID int64) error {
	_, err := s.db.Exec(ctx, `update notifications set read_at = now() where user_id = $1 and read_at is null`, userID)
	return err
}

func (s *Service) Settings(ctx context.Context, userID int64) (Settings, error) {
	var st Settings
	err := s.db.QueryRow(ctx, `select notify_social, notify_releases from users where id = $1`, userID).Scan(&st.Social, &st.Releases)
	return st, err
}

func (s *Service) SaveSettings(ctx context.Context, userID int64, st Settings) error {
	_, err := s.db.Exec(ctx, `update users set notify_social = $2, notify_releases = $3 where id = $1`, userID, st.Social, st.Releases)
	return err
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/notifications", s.auth.Require(func(w http.ResponseWriter, r *http.Request) {
		items, err := s.List(r.Context(), auth.UserFrom(r.Context()).ID)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "could not load notifications")
			return
		}
		httpx.JSON(w, http.StatusOK, items)
	}))
	mux.HandleFunc("GET /api/notifications/unread", s.auth.Require(func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]int{"count": s.Unread(r.Context(), auth.UserFrom(r.Context()).ID)})
	}))
	mux.HandleFunc("PUT /api/notifications/read", s.auth.Require(func(w http.ResponseWriter, r *http.Request) {
		if err := s.MarkRead(r.Context(), auth.UserFrom(r.Context()).ID); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "could not save that")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /api/notifications/settings", s.auth.Require(func(w http.ResponseWriter, r *http.Request) {
		st, err := s.Settings(r.Context(), auth.UserFrom(r.Context()).ID)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "could not load that")
			return
		}
		httpx.JSON(w, http.StatusOK, st)
	}))
	mux.HandleFunc("PUT /api/notifications/settings", s.auth.Require(func(w http.ResponseWriter, r *http.Request) {
		var st Settings
		if err := httpx.Decode(r, &st); err != nil {
			httpx.Error(w, http.StatusBadRequest, "bad request")
			return
		}
		if err := s.SaveSettings(r.Context(), auth.UserFrom(r.Context()).ID, st); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "could not save that")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
