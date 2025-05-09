package catalog

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/catalog/genres", s.handleGenres)
	mux.HandleFunc("GET /api/catalog/languages", s.handleLanguages)
	// People live under their own path: a {kind} route would swallow them.
	mux.HandleFunc("GET /api/people/search", s.handlePeopleSearch)
	mux.HandleFunc("GET /api/people/{id}", s.handlePerson)
	mux.HandleFunc("GET /api/catalog/{kind}", s.handleBrowse)
	mux.HandleFunc("GET /api/lists/{kind}/{list}", s.handleList)
	mux.HandleFunc("GET /api/catalog/{kind}/search", s.handleSearch)
	mux.HandleFunc("GET /api/catalog/{kind}/{id}", s.handleTitle)
	mux.HandleFunc("GET /api/catalog/{kind}/{id}/extras", s.handleExtras)
	mux.HandleFunc("GET /api/catalog/tv/{id}/season/{n}", s.handleSeason)
}

func (s *Service) handleExtras(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	id := atoi(r.PathValue("id"))
	if !ValidKind(kind) || id <= 0 {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	e, err := s.Extras(r.Context(), kind, id)
	if err != nil {
		upstream(w, err)
		return
	}
	if SafeMode(r) {
		e.Similar = s.Filter(r.Context(), Level(r), e.Similar)
	}
	httpx.JSON(w, http.StatusOK, e)
}

func (s *Service) handleSeason(w http.ResponseWriter, r *http.Request) {
	id := atoi(r.PathValue("id"))
	n := atoi(r.PathValue("n"))
	if id <= 0 || n <= 0 {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	eps, err := s.Episodes(r.Context(), id, n)
	if err != nil {
		upstream(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, eps)
}

func (s *Service) handleGenres(w http.ResponseWriter, r *http.Request) {
	out := map[string][]tmdb.Genre{}
	for _, kind := range Kinds {
		g, err := s.Genres(r.Context(), kind)
		if err != nil {
			upstream(w, err)
			return
		}
		out[kind] = g
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (s *Service) handleLanguages(w http.ResponseWriter, r *http.Request) {
	langs, err := s.Languages(r.Context())
	if err != nil {
		upstream(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, langs)
}

func (s *Service) handleBrowse(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	if !ValidKind(kind) {
		httpx.Error(w, http.StatusNotFound, "unknown kind")
		return
	}
	q := r.URL.Query()
	p := tmdb.DiscoverParams{
		Language:  q.Get("language"),
		SortBy:    q.Get("sort"),
		Year:      atoi(q.Get("year")),
		Page:      atoi(q.Get("page")),
		MinRating: float64(atoi(q.Get("rating"))),
		Runtime:   q.Get("runtime"),
		YearFrom:  atoi(q.Get("from")),
		YearTo:    atoi(q.Get("to")),
	}
	if q.Get("reach") == "hidden" {
		// Hidden gems: enough votes to trust, not enough to be famous.
		p.MinVotes = 150
		p.MaxVotes = 3000
		if p.SortBy == "" {
			p.SortBy = "rating"
		}
	}
	for _, g := range strings.Split(q.Get("genres"), ",") {
		if n := atoi(g); n > 0 {
			p.Genres = append(p.Genres, n)
		}
	}
	switch p.SortBy {
	case "", "popular":
		p.SortBy = "popularity.desc"
	case "rating":
		p.SortBy = "vote_average.desc"
		if p.MinVotes == 0 {
			// A score needs a crowd behind it, or a 9.3 from a hundred
			// people sits above the classics.
			p.MinVotes = 300
		}
	case "newest":
		p.SortBy = "primary_release_date.desc"
	default:
		httpx.Error(w, http.StatusBadRequest, "sort must be popular, rating or newest")
		return
	}
	page, err := s.Paged(r.Context(), Level(r), "browse:"+kind+":"+listKey(r), p.Page, func(n int) (tmdb.Page, error) {
		p.Page = n
		return s.Browse(r.Context(), kind, p)
	})
	if err != nil {
		upstream(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, page)
}

// TMDB's ready lists, by kind: what the bar's menus open.
var readyLists = map[string]map[string]bool{
	"movie": {"popular": true, "now_playing": true, "upcoming": true, "top_rated": true},
	"tv":    {"popular": true, "airing_today": true, "on_the_air": true, "top_rated": true},
}

func (s *Service) handleList(w http.ResponseWriter, r *http.Request) {
	kind, list := r.PathValue("kind"), r.PathValue("list")
	if !ValidKind(kind) || !readyLists[kind][list] {
		httpx.Error(w, http.StatusNotFound, "unknown list")
		return
	}
	page, err := s.Paged(r.Context(), Level(r), "list:"+kind+":"+list, atoi(r.URL.Query().Get("page")), func(n int) (tmdb.Page, error) {
		p, err := s.tmdb.List(r.Context(), kind, list, s.country, n)
		if err == nil {
			s.remember(r.Context(), p.Results)
		}
		return p, err
	})
	if err != nil {
		upstream(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, page)
}

func (s *Service) handleSearch(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	if !ValidKind(kind) {
		httpx.Error(w, http.StatusNotFound, "unknown kind")
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		httpx.Error(w, http.StatusBadRequest, "q is required")
		return
	}
	page, err := s.Paged(r.Context(), Level(r), "search:"+kind+":"+query, atoi(r.URL.Query().Get("page")), func(n int) (tmdb.Page, error) {
		return s.Search(r.Context(), kind, query, n)
	})
	if err != nil {
		upstream(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, page)
}

func (s *Service) handleTitle(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	id := atoi(r.PathValue("id"))
	if !ValidKind(kind) || id <= 0 {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	t, err := s.Title(r.Context(), kind, id)
	if err != nil {
		upstream(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

func upstream(w http.ResponseWriter, err error) {
	var e *tmdb.Error
	if errors.As(err, &e) && e.Status == http.StatusNotFound {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	httpx.Error(w, http.StatusBadGateway, "the movie database did not answer")
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func (s *Service) handlePeopleSearch(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		httpx.Error(w, http.StatusBadRequest, "q is required")
		return
	}
	people, err := s.tmdb.SearchPeople(r.Context(), query)
	if err != nil {
		upstream(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, people)
}

func (s *Service) handlePerson(w http.ResponseWriter, r *http.Request) {
	id := atoi(r.PathValue("id"))
	if id <= 0 {
		httpx.Error(w, http.StatusNotFound, "not found")
		return
	}
	p, err := s.tmdb.Person(r.Context(), id)
	if err != nil {
		upstream(w, err)
		return
	}
	s.remember(r.Context(), p.Cast)
	s.remember(r.Context(), p.Crew)
	if SafeMode(r) {
		p.Cast = s.Filter(r.Context(), Level(r), p.Cast)
		p.Crew = s.Filter(r.Context(), Level(r), p.Crew)
	}
	httpx.JSON(w, http.StatusOK, p)
}

// listKey names a list by its query, page aside, so one walk serves all its pages.
func listKey(r *http.Request) string {
	q := r.URL.Query()
	q.Del("page")
	return q.Encode()
}
