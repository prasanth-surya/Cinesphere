// Package home builds the signed-in home page: rows of titles, each with
// a reason, from the profile, the shelf and what is current on TMDB.
package home

import (
	"context"
	"math/rand"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/feedback"
	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
	"github.com/prasanth-surya/Cinesphere/api/internal/profile"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

type Row struct {
	Key    string       `json:"key"`
	Title  string       `json:"title"`
	Reason string       `json:"reason,omitempty"`
	Titles []tmdb.Title `json:"titles"`
}

type Page struct {
	Rows   []Row       `json:"rows"`
	Random *tmdb.Title `json:"random"`
}

type Service struct {
	db      *pgxpool.Pool
	auth    *auth.Service
	catalog *catalog.Service
	profile *profile.Service
	tmdb    *tmdb.Client
	country string

	mu     sync.Mutex
	cache  map[string]cached
	styles *styleKeywords

	artMu sync.Mutex
	art   *Art
	artAt time.Time
}

type cached struct {
	at   time.Time
	page tmdb.Page
}

func New(db *pgxpool.Pool, a *auth.Service, c *catalog.Service, p *profile.Service, t *tmdb.Client, country string) *Service {
	return &Service{db: db, auth: a, catalog: c, profile: p, tmdb: t, country: country, cache: map[string]cached{}, styles: newStyleKeywords(t)}
}

const rowSize = 14

// The public lists change slowly; keep each for an hour so the home page
// is one TMDB call per row at most, not one per visit.
func (s *Service) listed(ctx context.Context, key string, fetch func() (tmdb.Page, error)) ([]tmdb.Title, error) {
	s.mu.Lock()
	hit, ok := s.cache[key]
	s.mu.Unlock()
	if ok && time.Since(hit.at) < time.Hour {
		return hit.page.Results, nil
	}
	page, err := fetch()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.cache[key] = cached{at: time.Now(), page: page}
	s.mu.Unlock()
	return page.Results, nil
}

func (s *Service) Build(ctx context.Context, user *auth.User) (Page, error) {
	var prof profile.Profile
	if user != nil {
		var err error
		if prof, err = s.profile.Get(ctx, user.ID); err != nil {
			return Page{}, err
		}
	}
	seen := map[string]bool{}
	turnedDown := map[string]bool{}
	affinity := Affinity{}
	if user != nil {
		seen = s.seen(ctx, user.ID)
		turnedDown = feedback.TurnedDown(ctx, s.db, user.ID)
		affinity = loadAffinity(ctx, s.db, user.ID)
	}
	avoid := map[int]bool{}
	for _, g := range prof.AvoidGenres {
		avoid[g] = true
	}
	keep := func(titles []tmdb.Title, skipSeen bool) []tmdb.Title {
		out := []tmdb.Title{}
		for _, t := range titles {
			// Watched things stay off the discovery rows only; something
			// turned down stays off every row.
			if turnedDown[key(t)] || (skipSeen && seen[key(t)]) {
				continue
			}
			bad := false
			for _, g := range t.GenreIDs {
				if avoid[g] {
					bad = true
					break
				}
			}
			if !bad && t.PosterPath != "" {
				out = append(out, t)
			}
			if len(out) == rowSize {
				break
			}
		}
		return out
	}

	page := Page{Rows: []Row{}}
	add := func(r Row) {
		if len(r.Titles) >= 4 {
			page.Rows = append(page.Rows, r)
		}
	}

	taste := taste{prof: prof, affinity: affinity}
	if user != nil && prof.OnboardedAt != nil {
		made, err := s.madeForYou(ctx, taste)
		if err == nil {
			add(Row{Key: "made-for-you", Title: "Made for you", Reason: reason(prof), Titles: keep(made, true)})
		}
		if fav := s.favourite(ctx, prof); fav != nil {
			recs, err := s.tmdb.Recommendations(ctx, fav.Kind, fav.ID)
			if err == nil {
				add(Row{Key: "because", Title: "Because you loved " + fav.Title, Titles: keep(recs.Results, true)})
			}
		}
		gems, err := s.hiddenGems(ctx, taste)
		if err == nil {
			add(Row{Key: "hidden-gems", Title: "Hidden gems", Reason: "Well rated, not widely seen, in your languages", Titles: keep(gems, true)})
		}
		if len(prof.Styles) > 0 {
			story, err := s.yourKindOfStory(ctx, taste)
			if err == nil {
				add(Row{Key: "story", Title: "Your kind of story", Reason: storyReason(prof), Titles: keep(story, true)})
			}
		}
	}

	trending, err := s.listed(ctx, "trending", func() (tmdb.Page, error) { return s.tmdb.Trending(ctx, "all") })
	if err == nil {
		add(Row{Key: "trending", Title: "Trending this week", Titles: keep(trending, false)})
	}
	now, err := s.listed(ctx, "now_playing", func() (tmdb.Page, error) { return s.tmdb.List(ctx, "movie", "now_playing", s.country, 1) })
	if err == nil {
		add(Row{Key: "new", Title: "New in cinemas", Titles: keep(now, false)})
	}
	upcoming, err := s.listed(ctx, "upcoming", func() (tmdb.Page, error) { return s.tmdb.List(ctx, "movie", "upcoming", s.country, 1) })
	if err == nil {
		add(Row{Key: "upcoming", Title: "Coming soon", Titles: keep(upcoming, false)})
	}
	airing, err := s.listed(ctx, "on_the_air", func() (tmdb.Page, error) { return s.tmdb.List(ctx, "tv", "on_the_air", "", 1) })
	if err == nil {
		add(Row{Key: "airing", Title: "Shows airing now", Titles: keep(airing, false)})
	}

	if user != nil {
		if cont := s.shelf(ctx, user.ID, "continue"); len(cont) > 0 {
			// Up front: what they are in the middle of.
			page.Rows = append([]Row{{Key: "continue", Title: "Continue watching", Titles: cont}}, page.Rows...)
		}
		if wl := s.shelf(ctx, user.ID, "watchlist"); len(wl) > 0 {
			page.Rows = append(page.Rows, Row{Key: "watchlist", Title: "Your watchlist", Titles: wl})
		}
		if recent := s.shelf(ctx, user.ID, "recent"); len(recent) > 0 {
			page.Rows = append(page.Rows, Row{Key: "recent", Title: "Recently watched", Titles: recent})
		}
	}

	pool := []tmdb.Title{}
	for _, r := range page.Rows {
		if r.Key == "made-for-you" || r.Key == "hidden-gems" || r.Key == "trending" {
			pool = append(pool, r.Titles...)
		}
	}
	if len(pool) > 0 {
		t := pool[rand.Intn(len(pool))]
		page.Random = &t
	}
	return page, nil
}

func key(t tmdb.Title) string { return t.Kind + ":" + itoa(t.ID) }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

// Everything watched, rated or favourited stays off the discovery rows.
func (s *Service) seen(ctx context.Context, userID int64) map[string]bool {
	out := map[string]bool{}
	rows, err := s.db.Query(ctx,
		`select kind, tmdb_id from watchlist where user_id = $1 and watched_at is not null
		 union select kind, tmdb_id from ratings where user_id = $1
		 union select kind, tmdb_id from favourites where user_id = $1`, userID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var id int
		if rows.Scan(&kind, &id) == nil {
			out[kind+":"+itoa(id)] = true
		}
	}
	return out
}

func (s *Service) shelf(ctx context.Context, userID int64, which string) []tmdb.Title {
	query := `select kind, tmdb_id from watchlist where user_id = $1 and watched_at is null order by added_at desc limit 14`
	switch which {
	case "recent":
		query = `select kind, tmdb_id from watchlist where user_id = $1 and watched_at is not null order by watched_at desc limit 14`
	case "continue":
		query = `select 'tv', tmdb_id from show_status where user_id = $1 and status = 'watching' order by updated_at desc limit 14`
	}
	rows, err := s.db.Query(ctx, query, userID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []tmdb.Title{}
	for rows.Next() {
		var kind string
		var id int
		if rows.Scan(&kind, &id) != nil {
			continue
		}
		if t, err := s.catalog.Title(ctx, kind, id); err == nil {
			out = append(out, t)
		}
	}
	return out
}

func (s *Service) favourite(ctx context.Context, prof profile.Profile) *tmdb.Title {
	if len(prof.Favourites) == 0 {
		return nil
	}
	f := prof.Favourites[rand.Intn(len(prof.Favourites))]
	t, err := s.catalog.Title(ctx, f.Kind, f.TmdbID)
	if err != nil {
		return nil
	}
	return &t
}

// A discover call per kind and language, scored against the profile.
func (s *Service) madeForYou(ctx context.Context, tp taste) ([]tmdb.Title, error) {
	prof := tp.prof
	kinds := prof.Kinds
	if len(kinds) == 0 {
		kinds = []string{"movie", "tv"}
	}
	langs := prof.Languages
	if len(langs) == 0 {
		langs = []string{""}
	}
	sort := "popularity.desc"
	if prof.Reach == "hidden" {
		sort = "vote_average.desc"
	}
	// One ranked list per language, then dealt out in turns, so a person
	// who watches in two languages sees both near the top.
	byLang := [][]tmdb.Title{}
	seen := map[string]bool{}
	for _, lang := range langs {
		var all []scored
		for _, kind := range kinds {
			page, err := s.tmdb.Discover(ctx, kind, tmdb.DiscoverParams{Genres: pickGenres(prof.Genres, kind), Language: lang, SortBy: sort, Page: 1, MinVotes: 100})
			if err != nil {
				return nil, err
			}
			for _, t := range page.Results {
				if seen[key(t)] {
					continue
				}
				seen[key(t)] = true
				all = append(all, scored{t, score(t, tp)})
			}
		}
		byLang = append(byLang, rank(all))
	}
	return deal(byLang), nil
}

func deal(lists [][]tmdb.Title) []tmdb.Title {
	out := []tmdb.Title{}
	for i := 0; ; i++ {
		added := false
		for _, l := range lists {
			if i < len(l) {
				out = append(out, l[i])
				added = true
			}
		}
		if !added {
			return out
		}
	}
}

// yourKindOfStory matches the storytelling styles from onboarding through
// TMDB keywords: any of them, in the person's languages, best first.
type taste struct {
	prof     profile.Profile
	affinity Affinity
}

func (s *Service) yourKindOfStory(ctx context.Context, tp taste) ([]tmdb.Title, error) {
	prof := tp.prof
	keywords := s.styles.For(ctx, prof.Styles)
	if len(keywords) == 0 {
		return nil, nil
	}
	langs := prof.Languages
	if len(langs) == 0 {
		langs = []string{""}
	}
	byLang := [][]tmdb.Title{}
	for _, lang := range langs {
		var all []scored
		for _, kind := range []string{"movie", "tv"} {
			page, err := s.tmdb.Discover(ctx, kind, tmdb.DiscoverParams{Keywords: keywords, Language: lang, SortBy: "vote_average.desc", MinVotes: 200})
			if err != nil {
				return nil, err
			}
			for _, t := range page.Results {
				all = append(all, scored{t, score(t, tp)})
			}
		}
		byLang = append(byLang, rank(all))
	}
	return deal(byLang), nil
}

func storyReason(prof profile.Profile) string {
	names := map[string]string{
		"mind-bending": "mind-bending", "twists": "full of twists", "slow-burn": "slow burns", "emotional": "emotional",
		"complex-characters": "complex characters", "realistic": "realistic", "dark": "dark", "nonlinear": "told out of order",
		"world-building": "big worlds", "visual": "visually striking", "character-driven": "character-driven", "fast-paced": "fast-paced",
	}
	out := []string{}
	for _, st := range prof.Styles {
		if n, ok := names[st]; ok && len(out) < 3 {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "You said you like " + joinWords(out)
}

func joinWords(xs []string) string {
	switch len(xs) {
	case 1:
		return xs[0]
	case 2:
		return xs[0] + " and " + xs[1]
	default:
		return xs[0] + ", " + xs[1] + " and " + xs[2]
	}
}

func (s *Service) hiddenGems(ctx context.Context, tp taste) ([]tmdb.Title, error) {
	prof := tp.prof
	langs := prof.Languages
	if len(langs) == 0 {
		langs = []string{""}
	}
	// Good but not famous, within the genres they like: a couple of hundred
	// votes keeps out the odd concert film with nine votes and a 9.9, while
	// still reaching smaller languages.
	byLang := [][]tmdb.Title{}
	for _, lang := range langs {
		var all []scored
		page, err := s.tmdb.Discover(ctx, "movie", tmdb.DiscoverParams{Genres: pickGenres(prof.Genres, "movie"), Language: lang, SortBy: "vote_average.desc", Page: 1 + rand.Intn(2), MinVotes: 150})
		if err != nil {
			return nil, err
		}
		for _, t := range page.Results {
			if t.VoteCount <= 4000 && t.VoteAverage >= 7 && t.VoteAverage < 9 {
				all = append(all, scored{t, score(t, tp)})
			}
		}
		byLang = append(byLang, rank(all))
	}
	return deal(byLang), nil
}

type scored struct {
	tmdb.Title
	score float64
}

func rank(xs []scored) []tmdb.Title {
	sort.SliceStable(xs, func(i, j int) bool { return xs[i].score > xs[j].score })
	out := make([]tmdb.Title, 0, len(xs))
	for _, x := range xs {
		out = append(out, x.Title)
	}
	return out
}

func score(t tmdb.Title, tp taste) float64 {
	prof := tp.prof
	s := t.VoteAverage + tp.affinity.of(t.GenreIDs)
	for _, g := range t.GenreIDs {
		for _, want := range prof.Genres {
			if g == want {
				s += 1.5
			}
		}
	}
	for _, l := range prof.Languages {
		if l == t.OriginalLanguage {
			s += 1
		}
	}
	if prof.Reach == "popular" {
		s += t.Popularity / 100
	}
	if t.VoteCount < 100 {
		s -= 2
	}
	return s
}

// TV uses a few genre ids of its own; ask only for ones the kind knows.
func pickGenres(ids []int, kind string) []int {
	tvOnly := map[int]bool{10759: true, 10765: true, 10762: true, 10763: true, 10764: true, 10766: true, 10767: true, 10768: true}
	movieOnly := map[int]bool{28: true, 12: true, 14: true, 878: true, 10770: true, 36: true, 10402: true, 27: true, 53: true, 10752: true}
	out := []int{}
	for _, id := range ids {
		if kind == "tv" && movieOnly[id] || kind == "movie" && tvOnly[id] {
			continue
		}
		out = append(out, id)
	}
	return out
}

func reason(prof profile.Profile) string {
	if len(prof.Genres) > 0 && len(prof.Languages) > 0 {
		return "From your genres, in your languages"
	}
	if len(prof.Genres) > 0 {
		return "From your genres"
	}
	return "Popular right now"
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/home", s.handleHome)
	mux.HandleFunc("GET /api/art", s.handleArt)
}

// Works signed out too, with just the public rows.
func (s *Service) handleHome(w http.ResponseWriter, r *http.Request) {
	var user *auth.User
	if c, err := r.Cookie("cs_session"); err == nil {
		if u, err := s.auth.UserByToken(r.Context(), c.Value); err == nil {
			user = &u
		}
	}
	page, err := s.Build(r.Context(), user)
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not build the home page")
		return
	}
	if catalog.SafeMode(r) {
		for i := range page.Rows {
			page.Rows[i].Titles = s.catalog.Filter(r.Context(), catalog.Level(r), page.Rows[i].Titles)
		}
		if page.Random != nil && len(s.catalog.Filter(r.Context(), catalog.Level(r), []tmdb.Title{*page.Random})) == 0 {
			page.Random = nil
		}
	}
	httpx.JSON(w, http.StatusOK, page)
}
