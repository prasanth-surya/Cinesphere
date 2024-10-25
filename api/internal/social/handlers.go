package social

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
)

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/me/social", s.auth.Require(s.handleMe))
	mux.HandleFunc("PUT /api/me/username", s.auth.Require(s.handleUsername))
	mux.HandleFunc("PUT /api/me/visibility", s.auth.Require(s.handleVisibility))
	mux.HandleFunc("GET /api/u/{username}", s.handleProfile)
	mux.HandleFunc("PUT /api/u/{username}/follow", s.auth.Require(s.handleFollow(true)))
	mux.HandleFunc("DELETE /api/u/{username}/follow", s.auth.Require(s.handleFollow(false)))
	mux.HandleFunc("PUT /api/u/{username}/block", s.auth.Require(s.handleBlock(true)))
	mux.HandleFunc("DELETE /api/u/{username}/block", s.auth.Require(s.handleBlock(false)))
	mux.HandleFunc("GET /api/u/{username}/followers", s.handlePeople("followers"))
	mux.HandleFunc("GET /api/u/{username}/following", s.handlePeople("following"))
	mux.HandleFunc("POST /api/reports", s.auth.Require(s.handleReport))
	mux.HandleFunc("PUT /api/reviews/{username}/{kind}/{id}/like", s.auth.Require(s.handleLike(true)))
	mux.HandleFunc("DELETE /api/reviews/{username}/{kind}/{id}/like", s.auth.Require(s.handleLike(false)))
	mux.HandleFunc("GET /api/titles/{kind}/{id}/reviews", s.handleTitleReviews)
	mux.HandleFunc("GET /api/people", s.auth.Require(s.handleSearch))
	mux.HandleFunc("GET /api/feed", s.auth.Require(s.handleFeed))
}

// viewer is the signed-in user's id, or 0 on a public route without a session.
func (s *Service) viewer(r *http.Request) int64 {
	if u := auth.UserFrom(r.Context()); u.ID > 0 {
		return u.ID
	}
	c, err := r.Cookie("cs_session")
	if err != nil {
		return 0
	}
	u, err := s.auth.UserByToken(r.Context(), c.Value)
	if err != nil {
		return 0
	}
	return u.ID
}

func (s *Service) userID(r *http.Request, username string) (int64, bool) {
	var id int64
	err := s.db.QueryRow(r.Context(), `select id from users where username = $1`, strings.ToLower(username)).Scan(&id)
	return id, err == nil
}

func (s *Service) handleMe(w http.ResponseWriter, r *http.Request) {
	me, err := s.Me(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not load that")
		return
	}
	httpx.JSON(w, http.StatusOK, me)
}

func (s *Service) handleUsername(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad request")
		return
	}
	switch err := s.SetUsername(r.Context(), auth.UserFrom(r.Context()).ID, in.Username); {
	case errors.Is(err, ErrBadUsername):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrUsernameTaken):
		httpx.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "could not save that")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Service) handleVisibility(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Public        bool   `json:"public"`
		ShareActivity bool   `json:"share_activity"`
		Bio           string `json:"bio"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad request")
		return
	}
	if err := s.SetVisibility(r.Context(), auth.UserFrom(r.Context()).ID, in.Public, in.ShareActivity, strings.TrimSpace(in.Bio)); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save that")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleProfile(w http.ResponseWriter, r *http.Request) {
	p, err := s.Get(r.Context(), s.viewer(r), r.PathValue("username"))
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "no such person")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not load that")
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}

func (s *Service) handleFollow(follow bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.userID(r, r.PathValue("username"))
		if !ok {
			httpx.Error(w, http.StatusNotFound, "no such person")
			return
		}
		err := s.Follow(r.Context(), auth.UserFrom(r.Context()).ID, target, follow)
		switch {
		case errors.Is(err, ErrNotFound), errors.Is(err, ErrBlocked):
			httpx.Error(w, http.StatusNotFound, "no such person")
		case err != nil:
			httpx.Error(w, http.StatusInternalServerError, "could not save that")
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}

func (s *Service) handleBlock(block bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.userID(r, r.PathValue("username"))
		if !ok {
			httpx.Error(w, http.StatusNotFound, "no such person")
			return
		}
		if err := s.Block(r.Context(), auth.UserFrom(r.Context()).ID, target, block); err != nil {
			httpx.Error(w, http.StatusNotFound, "no such person")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Service) handlePeople(which string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		viewer := s.viewer(r)
		p, err := s.Get(r.Context(), viewer, r.PathValue("username"))
		if err != nil {
			httpx.Error(w, http.StatusNotFound, "no such person")
			return
		}
		where := `u.id in (select follower_id from follows where followed_id = $2)`
		if which == "following" {
			where = `u.id in (select followed_id from follows where follower_id = $2)`
		}
		people, err := s.People(r.Context(), viewer, "", where, p.ID)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "could not load that")
			return
		}
		httpx.JSON(w, http.StatusOK, people)
	}
}

func (s *Service) handleReport(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Kind     string `json:"kind"`
		TmdbID   int    `json:"tmdb_id"`
		Reason   string `json:"reason"`
	}
	if err := httpx.Decode(r, &in); err != nil || strings.TrimSpace(in.Reason) == "" {
		httpx.Error(w, http.StatusBadRequest, "say what is wrong")
		return
	}
	about, ok := s.userID(r, in.Username)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "no such person")
		return
	}
	if err := s.Report(r.Context(), auth.UserFrom(r.Context()).ID, about, in.Kind, in.TmdbID, strings.TrimSpace(in.Reason)); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not save that")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func title(r *http.Request) (string, int, bool) {
	kind := r.PathValue("kind")
	id, _ := strconv.Atoi(r.PathValue("id"))
	return kind, id, catalog.ValidKind(kind) && id > 0
}

func (s *Service) handleLike(like bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kind, id, ok := title(r)
		author, found := s.userID(r, r.PathValue("username"))
		if !ok || !found {
			httpx.Error(w, http.StatusNotFound, "no such review")
			return
		}
		if err := s.LikeReview(r.Context(), auth.UserFrom(r.Context()).ID, author, kind, id, like); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "could not save that")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Service) handleTitleReviews(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := title(r)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "no such title")
		return
	}
	rs, err := s.TitleReviews(r.Context(), s.viewer(r), kind, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not load that")
		return
	}
	httpx.JSON(w, http.StatusOK, rs)
}

func (s *Service) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) < 2 {
		httpx.JSON(w, http.StatusOK, []Person{})
		return
	}
	people, err := s.People(r.Context(), auth.UserFrom(r.Context()).ID, q,
		`(u.username like $2 or lower(u.name) like $2) and u.id <> $1`, "%"+strings.ToLower(q)+"%")
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not search")
		return
	}
	httpx.JSON(w, http.StatusOK, people)
}

func (s *Service) handleFeed(w http.ResponseWriter, r *http.Request) {
	items, err := s.Feed(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not load the feed")
		return
	}
	httpx.JSON(w, http.StatusOK, items)
}
