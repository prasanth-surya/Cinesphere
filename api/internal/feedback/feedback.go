// Package feedback keeps what a person said about a suggestion, so the
// home rows and the picks for tonight stop showing what they turned down.
package feedback

import (
	"context"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
)

type Service struct {
	db   *pgxpool.Pool
	auth *auth.Service
}

func New(db *pgxpool.Pool, a *auth.Service) *Service {
	return &Service{db: db, auth: a}
}

func (s *Service) Give(ctx context.Context, userID int64, kind string, id int, verdict string) error {
	_, err := s.db.Exec(ctx,
		`insert into feedback (user_id, kind, tmdb_id, verdict) values ($1, $2, $3, $4)
		 on conflict (user_id, kind, tmdb_id) do update set verdict = excluded.verdict, given_at = now()`,
		userID, kind, id, verdict)
	return err
}

func (s *Service) Clear(ctx context.Context, userID int64, kind string, id int) error {
	_, err := s.db.Exec(ctx, `delete from feedback where user_id = $1 and kind = $2 and tmdb_id = $3`, userID, kind, id)
	return err
}

func (s *Service) Get(ctx context.Context, userID int64, kind string, id int) (string, error) {
	var v string
	err := s.db.QueryRow(ctx, `select verdict from feedback where user_id = $1 and kind = $2 and tmdb_id = $3`, userID, kind, id).Scan(&v)
	if err != nil {
		return "", nil
	}
	return v, nil
}

// TurnedDown lists "kind:id" keys the person does not want suggested.
func TurnedDown(ctx context.Context, db *pgxpool.Pool, userID int64) map[string]bool {
	out := map[string]bool{}
	rows, err := db.Query(ctx, `select kind, tmdb_id from feedback where user_id = $1 and verdict in ('dislike', 'hide')`, userID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var id int
		if rows.Scan(&kind, &id) == nil {
			out[kind+":"+strconv.Itoa(id)] = true
		}
	}
	return out
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/feedback/{kind}/{id}", s.auth.Require(s.handleGet))
	mux.HandleFunc("PUT /api/feedback/{kind}/{id}", s.auth.Require(s.handleGive))
	mux.HandleFunc("DELETE /api/feedback/{kind}/{id}", s.auth.Require(s.handleClear))
}

func target(r *http.Request) (string, int, bool) {
	kind := r.PathValue("kind")
	id, _ := strconv.Atoi(r.PathValue("id"))
	return kind, id, catalog.ValidKind(kind) && id > 0
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := target(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	v, _ := s.Get(r.Context(), auth.UserFrom(r.Context()).ID, kind, id)
	httpx.JSON(w, http.StatusOK, map[string]string{"verdict": v})
}

func (s *Service) handleGive(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := target(r)
	var in struct {
		Verdict string `json:"verdict"`
	}
	if err := httpx.Decode(r, &in); err != nil || !ok || (in.Verdict != "like" && in.Verdict != "dislike" && in.Verdict != "hide") {
		httpx.Error(w, http.StatusBadRequest, "verdict must be like, dislike or hide")
		return
	}
	if err := s.Give(r.Context(), auth.UserFrom(r.Context()).ID, kind, id, in.Verdict); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleClear(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := target(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	if err := s.Clear(r.Context(), auth.UserFrom(r.Context()).ID, kind, id); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not clear")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
