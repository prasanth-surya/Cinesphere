// Package collections is the person's own named lists of titles.
package collections

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

type Collection struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Public      bool      `json:"public"`
	Count       int       `json:"count"`
	Cover       string    `json:"cover"` // poster path of the first title, for the card
	UpdatedAt   time.Time `json:"updated_at"`
}

type Item struct {
	tmdb.Title
	Position int `json:"position"`
}

type Service struct {
	db      *pgxpool.Pool
	auth    *auth.Service
	catalog *catalog.Service
}

func New(db *pgxpool.Pool, a *auth.Service, c *catalog.Service) *Service {
	return &Service{db: db, auth: a, catalog: c}
}

var ErrNotFound = errors.New("collection not found")

func (s *Service) List(ctx context.Context, userID int64) ([]Collection, error) {
	rows, err := s.db.Query(ctx,
		`select c.id, c.name, c.description, c.public, c.updated_at,
		        (select count(*) from collection_items i where i.collection_id = c.id),
		        coalesce((select t.poster_path from collection_items i join titles t on t.kind = i.kind and t.tmdb_id = i.tmdb_id
		                  where i.collection_id = c.id order by i.position limit 1), '')
		 from collections c where c.user_id = $1 order by c.updated_at desc`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Collection{}
	for rows.Next() {
		var c Collection
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.Public, &c.UpdatedAt, &c.Count, &c.Cover); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Service) Create(ctx context.Context, userID int64, name, description string, public bool) (Collection, error) {
	var c Collection
	err := s.db.QueryRow(ctx,
		`insert into collections (user_id, name, description, public) values ($1, $2, $3, $4)
		 returning id, name, description, public, updated_at`, userID, name, description, public).
		Scan(&c.ID, &c.Name, &c.Description, &c.Public, &c.UpdatedAt)
	return c, err
}

func (s *Service) Update(ctx context.Context, userID, id int64, name, description string, public bool) error {
	tag, err := s.db.Exec(ctx,
		`update collections set name = $3, description = $4, public = $5, updated_at = now() where user_id = $1 and id = $2`,
		userID, id, name, description, public)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	_, err := s.db.Exec(ctx, `delete from collections where user_id = $1 and id = $2`, userID, id)
	return err
}

// Get reads one collection with its titles; a public one is readable by
// anyone, so viewerID may be 0.
func (s *Service) Get(ctx context.Context, viewerID, id int64) (Collection, []Item, error) {
	var c Collection
	var owner int64
	err := s.db.QueryRow(ctx, `select id, user_id, name, description, public, updated_at from collections where id = $1`, id).
		Scan(&c.ID, &owner, &c.Name, &c.Description, &c.Public, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && owner != viewerID && !c.Public) {
		return c, nil, ErrNotFound
	}
	if err != nil {
		return c, nil, err
	}
	rows, err := s.db.Query(ctx, `select kind, tmdb_id, position from collection_items where collection_id = $1 order by position`, id)
	if err != nil {
		return c, nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var kind string
		var tmdbID, pos int
		if err := rows.Scan(&kind, &tmdbID, &pos); err != nil {
			return c, nil, err
		}
		t, err := s.catalog.Title(ctx, kind, tmdbID)
		if err != nil {
			return c, nil, err
		}
		items = append(items, Item{Title: t, Position: pos})
	}
	c.Count = len(items)
	if len(items) > 0 {
		c.Cover = items[0].PosterPath
	}
	return c, items, rows.Err()
}

func (s *Service) owns(ctx context.Context, userID, id int64) error {
	var n int
	err := s.db.QueryRow(ctx, `select count(*) from collections where user_id = $1 and id = $2`, userID, id).Scan(&n)
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Service) Add(ctx context.Context, userID, id int64, kind string, tmdbID int) error {
	if err := s.owns(ctx, userID, id); err != nil {
		return err
	}
	if _, err := s.catalog.Title(ctx, kind, tmdbID); err != nil {
		return err
	}
	_, err := s.db.Exec(ctx,
		`insert into collection_items (collection_id, kind, tmdb_id, position)
		 values ($1, $2, $3, (select coalesce(max(position), 0) + 1 from collection_items where collection_id = $1))
		 on conflict do nothing`, id, kind, tmdbID)
	if err == nil {
		_, err = s.db.Exec(ctx, `update collections set updated_at = now() where id = $1`, id)
	}
	return err
}

func (s *Service) Remove(ctx context.Context, userID, id int64, kind string, tmdbID int) error {
	if err := s.owns(ctx, userID, id); err != nil {
		return err
	}
	_, err := s.db.Exec(ctx, `delete from collection_items where collection_id = $1 and kind = $2 and tmdb_id = $3`, id, kind, tmdbID)
	return err
}

// Reorder takes the full order as "kind:id" keys; anything left out keeps
// its place after them.
func (s *Service) Reorder(ctx context.Context, userID, id int64, keys []string) error {
	if err := s.owns(ctx, userID, id); err != nil {
		return err
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for i, k := range keys {
		kind, rest, ok := strings.Cut(k, ":")
		tmdbID, _ := strconv.Atoi(rest)
		if !ok || tmdbID <= 0 {
			continue
		}
		if _, err := tx.Exec(ctx, `update collection_items set position = $4 where collection_id = $1 and kind = $2 and tmdb_id = $3`, id, kind, tmdbID, i+1); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// Membership says which of the person's collections hold a title.
func (s *Service) Membership(ctx context.Context, userID int64, kind string, tmdbID int) ([]int64, error) {
	rows, err := s.db.Query(ctx,
		`select c.id from collections c join collection_items i on i.collection_id = c.id
		 where c.user_id = $1 and i.kind = $2 and i.tmdb_id = $3`, userID, kind, tmdbID)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if ids == nil {
		ids = []int64{}
	}
	return ids, err
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/collections", s.auth.Require(s.handleList))
	mux.HandleFunc("POST /api/collections", s.auth.Require(s.handleCreate))
	mux.HandleFunc("GET /api/collections/{id}", s.handleGet)
	mux.HandleFunc("PUT /api/collections/{id}", s.auth.Require(s.handleUpdate))
	mux.HandleFunc("DELETE /api/collections/{id}", s.auth.Require(s.handleDelete))
	mux.HandleFunc("PUT /api/collections/{id}/items/{kind}/{tmdb}", s.auth.Require(s.handleAdd))
	mux.HandleFunc("DELETE /api/collections/{id}/items/{kind}/{tmdb}", s.auth.Require(s.handleRemove))
	mux.HandleFunc("PUT /api/collections/{id}/order", s.auth.Require(s.handleReorder))
	mux.HandleFunc("GET /api/collections/of/{kind}/{tmdb}", s.auth.Require(s.handleMembership))
}

type form struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Public      bool   `json:"public"`
}

func readForm(r *http.Request) (form, bool) {
	var f form
	if err := httpx.Decode(r, &f); err != nil {
		return f, false
	}
	f.Name = strings.TrimSpace(f.Name)
	return f, f.Name != "" && len(f.Name) <= 100 && len(f.Description) <= 2000
}

func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func (s *Service) handleList(w http.ResponseWriter, r *http.Request) {
	out, err := s.List(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not read collections")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (s *Service) handleCreate(w http.ResponseWriter, r *http.Request) {
	f, ok := readForm(r)
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "a name up to 100 characters is required")
		return
	}
	c, err := s.Create(r.Context(), auth.UserFrom(r.Context()).ID, f.Name, f.Description, f.Public)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not create the collection")
		return
	}
	httpx.JSON(w, http.StatusCreated, c)
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	var viewer int64
	if c, err := r.Cookie("cs_session"); err == nil {
		if u, err := s.auth.UserByToken(r.Context(), c.Value); err == nil {
			viewer = u.ID
		}
	}
	c, items, err := s.Get(r.Context(), viewer, pathID(r))
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not read the collection")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"collection": c, "items": items})
}

func (s *Service) handleUpdate(w http.ResponseWriter, r *http.Request) {
	f, ok := readForm(r)
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "a name up to 100 characters is required")
		return
	}
	err := s.Update(r.Context(), auth.UserFrom(r.Context()).ID, pathID(r), f.Name, f.Description, f.Public)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save the collection")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.Delete(r.Context(), auth.UserFrom(r.Context()).ID, pathID(r)); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not delete the collection")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func item(r *http.Request) (string, int, bool) {
	kind := r.PathValue("kind")
	id, _ := strconv.Atoi(r.PathValue("tmdb"))
	return kind, id, catalog.ValidKind(kind) && id > 0
}

func (s *Service) handleAdd(w http.ResponseWriter, r *http.Request) {
	kind, tmdbID, ok := item(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	err := s.Add(r.Context(), auth.UserFrom(r.Context()).ID, pathID(r), kind, tmdbID)
	var te *tmdb.Error
	if errors.Is(err, ErrNotFound) || (errors.As(err, &te) && te.Status == http.StatusNotFound) {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not add the title")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleRemove(w http.ResponseWriter, r *http.Request) {
	kind, tmdbID, ok := item(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	err := s.Remove(r.Context(), auth.UserFrom(r.Context()).ID, pathID(r), kind, tmdbID)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not remove the title")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleReorder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Order []string `json:"order"`
	}
	if err := httpx.Decode(r, &in); err != nil || len(in.Order) > 1000 {
		httpx.Error(w, http.StatusBadRequest, "order is required")
		return
	}
	err := s.Reorder(r.Context(), auth.UserFrom(r.Context()).ID, pathID(r), in.Order)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not reorder")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleMembership(w http.ResponseWriter, r *http.Request) {
	kind, tmdbID, ok := item(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	ids, err := s.Membership(r.Context(), auth.UserFrom(r.Context()).ID, kind, tmdbID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not read collections")
		return
	}
	httpx.JSON(w, http.StatusOK, ids)
}
