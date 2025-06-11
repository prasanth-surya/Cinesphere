// Package suggest answers "what should I watch tonight": three quick
// questions, the profile from onboarding, and a few picks from TMDB.
package suggest

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/feedback"
	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
	"github.com/prasanth-surya/Cinesphere/api/internal/profile"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

// A Mood is what a feeling means to the catalogue: TMDB genres (any of
// them), keywords that narrow further when titles are tagged that way,
// and an era when the feeling is about when a film is from.
type Mood struct {
	Key      string
	Genres   []int
	Keywords []string // TMDB keyword names, any of them
	YearTo   int      // only titles from before this year, when set
	GrownUp  bool     // not offered in kids mode
}

// MoodList is every mood a person can pick, in the order shown. Movies
// and tv share most genre ids; where tv differs (action/adventure,
// sci-fi/fantasy) the tv id is listed too.
var MoodList = []Mood{
	{Key: "light", Genres: []int{35, 16, 10751, 10402}},
	{Key: "funny", Genres: []int{35, 16}},
	{Key: "thrilling", Genres: []int{53, 28, 80, 9648, 10759}},
	{Key: "action", Genres: []int{28, 12, 10759}},
	{Key: "scary", Genres: []int{27, 53, 9648}, GrownUp: true},
	{Key: "dark", Genres: []int{80, 53, 18}, Keywords: []string{"neo-noir", "gangster", "serial killer", "revenge", "dystopia"}, GrownUp: true},
	{Key: "mysterious", Genres: []int{9648, 80, 53}, Keywords: []string{"whodunit", "detective", "conspiracy", "missing person"}},
	{Key: "emotional", Genres: []int{18, 10749}},
	{Key: "romantic", Genres: []int{10749, 35}},
	{Key: "thoughtful", Genres: []int{18, 36, 99, 878, 10765}},
	{Key: "inspiring", Genres: []int{18, 36, 10751}, Keywords: []string{"based on true story", "underdog", "inspirational", "sports", "perseverance"}},
	{Key: "adventurous", Genres: []int{12, 14, 10759, 10765}},
	{Key: "weird", Genres: []int{35, 14, 878, 10765, 27}, Keywords: []string{"surreal", "surrealism", "dark comedy", "absurd", "satire", "cult film"}, GrownUp: true},
	{Key: "nostalgic", Genres: []int{18, 35, 28, 10749, 12}, YearTo: 1999},
}

// MoodGenres is what each mood means in TMDB genres, any of them.
var MoodGenres = map[string][]int{}

// Moods lists the moods a person can browse by, in the order shown. It
// must match profile.Moods, which cannot import this package.
var Moods = []string{}

func init() {
	for _, m := range MoodList {
		MoodGenres[m.Key] = m.Genres
		Moods = append(Moods, m.Key)
	}
}

// MoodByKey finds a mood; the second value is false for an unknown one.
func MoodByKey(key string) (Mood, bool) {
	for _, m := range MoodList {
		if m.Key == key {
			return m, true
		}
	}
	return Mood{}, false
}

// MoodsFor lists the moods a catalogue mode offers: kids mode leaves out
// the grown-up ones.
func MoodsFor(mode catalog.Mode) []string {
	out := []string{}
	for _, m := range MoodList {
		if mode == catalog.KidsOnly && m.GrownUp {
			continue
		}
		out = append(out, m.Key)
	}
	return out
}

// CompanyFor lists who might be watching; kids mode has no partner.
func CompanyFor(mode catalog.Mode) []string {
	if mode == catalog.KidsOnly {
		return []string{"alone", "family", "friends"}
	}
	return []string{"alone", "partner", "family", "friends"}
}

// moodParams is the discover query for a mood, keywords included.
func (s *Service) moodParams(ctx context.Context, m Mood, kind string) tmdb.DiscoverParams {
	p := tmdb.DiscoverParams{Genres: pickGenres(m.Genres, kind), YearTo: m.YearTo}
	if len(m.Keywords) > 0 {
		p.Keywords = s.catalog.KeywordIDs(ctx, m.Keywords...)
	}
	return p
}

// browseMood asks with the mood's keywords first; when nothing is tagged
// that way (smaller languages rarely are), the genres alone answer.
func (s *Service) browseMood(ctx context.Context, kind string, p tmdb.DiscoverParams) (tmdb.Page, error) {
	out, err := s.catalog.Browse(ctx, kind, p)
	if err == nil && len(out.Results) == 0 && len(p.Keywords) > 0 {
		p.Keywords = nil
		out, err = s.catalog.Browse(ctx, kind, p)
	}
	return out, err
}

type Answers struct {
	Mood     string `json:"mood"`
	Time     string `json:"time,omitempty"` // kept from older asks; no longer used
	Company  string `json:"company"`        // alone, partner, family, friends
	Language string `json:"language"`       // optional override, iso 639-1
	// MinRating keeps only titles scored at least this on TMDB; 0 is any.
	MinRating float64 `json:"min_rating,omitempty"`
}

type Pick struct {
	tmdb.Title
	Why string `json:"why"`
}

type Suggestion struct {
	ID      int64     `json:"id"`
	AskedAt time.Time `json:"asked_at"`
	Answers Answers   `json:"answers"`
	Picks   []Pick    `json:"picks"`
}

type Service struct {
	db      *pgxpool.Pool
	auth    *auth.Service
	catalog *catalog.Service
	profile *profile.Service
	rand    *rand.Rand
}

func New(db *pgxpool.Pool, a *auth.Service, c *catalog.Service, p *profile.Service) *Service {
	return &Service{db: db, auth: a, catalog: c, profile: p, rand: rand.New(rand.NewSource(time.Now().UnixNano()))}
}

var ErrBadAnswers = errors.New("a mood is required")

// ByMood is "explore by mood": the mood's genres, the profile's languages
// when signed in, popular first, nothing already watched or turned down.
func (s *Service) ByMood(ctx context.Context, userID int64, mode catalog.Mode, mood, kind string, page int) (tmdb.Page, error) {
	m, ok := MoodByKey(mood)
	if !ok || !catalog.ValidKind(kind) || (mode == catalog.KidsOnly && m.GrownUp) {
		return tmdb.Page{}, ErrBadAnswers
	}
	prof := profile.Profile{}
	if userID > 0 {
		var err error
		if prof, err = s.profile.Get(ctx, userID); err != nil {
			return tmdb.Page{}, err
		}
	}
	lang := ""
	if len(prof.Languages) == 1 {
		lang = prof.Languages[0]
	}
	// Best first, with enough votes behind them that the top of the list
	// is films people actually agree on, not this week's release.
	p := s.moodParams(ctx, m, kind)
	p.Language, p.SortBy, p.Page, p.MinVotes = lang, "vote_average.desc", page, 500
	out, err := s.browseMood(ctx, kind, p)
	if err != nil {
		return out, err
	}
	if userID > 0 {
		kept := []tmdb.Title{}
		for _, c := range s.dropSeen(ctx, userID, scoredOf(out.Results)) {
			kept = append(kept, c.Title)
		}
		out.Results = kept
	}
	return out, nil
}

func scoredOf(ts []tmdb.Title) []scored {
	out := make([]scored, 0, len(ts))
	for _, t := range ts {
		out = append(out, scored{Title: t})
	}
	return out
}

func (s *Service) Suggest(ctx context.Context, userID int64, mode catalog.Mode, a Answers) (Suggestion, error) {
	mood, ok := MoodByKey(a.Mood)
	if !ok || (mode == catalog.KidsOnly && mood.GrownUp) {
		return Suggestion{}, ErrBadAnswers
	}
	prof, err := s.profile.Get(ctx, userID)
	if err != nil {
		return Suggestion{}, err
	}

	// Movies and series both, unless the profile wants only one.
	kinds := []string{"movie", "tv"}
	if len(prof.Kinds) == 1 {
		kinds = prof.Kinds
	}
	languages := prof.Languages
	if a.Language != "" {
		languages = []string{a.Language}
	}
	if len(languages) == 0 {
		languages = []string{""}
	}

	seen := map[string]bool{}
	candidates := []scored{}
	for _, kind := range kinds {
		for _, lang := range languages {
			p := s.moodParams(ctx, mood, kind)
			p.Language, p.SortBy, p.Page = lang, "popularity.desc", 1+s.rand.Intn(3)
			if a.MinRating > 0 {
				p.MinRating, p.MinVotes = a.MinRating, 100
			}
			page, err := s.browseMood(ctx, kind, p)
			if err == nil && len(page.Results) == 0 && p.Page > 1 {
				// A narrow ask (a small language, a high floor) may not
				// reach the random page; the first one still has titles.
				p.Page = 1
				page, err = s.browseMood(ctx, kind, p)
			}
			if err != nil {
				return Suggestion{}, err
			}
			for _, t := range page.Results {
				key := t.Kind + ":" + itoa(t.ID)
				// Under five with votes behind it is a dud or a joke vote.
				if seen[key] || t.VoteAverage < a.MinRating || (t.VoteCount >= 20 && t.VoteAverage < 5) {
					continue
				}
				seen[key] = true
				candidates = append(candidates, scored{t, score(t, prof, a)})
			}
		}
	}
	candidates = s.dropSeen(ctx, userID, candidates)
	// Safe and kids mode are applied here, to the whole pool, so the
	// picks are chosen from what may be shown rather than thinned after.
	candidates = s.allowed(ctx, mode, candidates)
	// Asking again should bring something new: what the last few asks
	// offered sits out, unless that would leave nothing at all.
	if recent := s.recentPicks(ctx, userID); len(recent) > 0 {
		fresh := []scored{}
		for _, c := range candidates {
			if !recent[c.Kind+":"+itoa(c.ID)] {
				fresh = append(fresh, c)
			}
		}
		if len(fresh) > 0 {
			candidates = fresh
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].score > candidates[j].score })

	picks := []Pick{}
	for i := 0; i < len(candidates) && i < 3; i++ {
		picks = append(picks, Pick{Title: candidates[i].Title, Why: why(candidates[i].Title, prof, a)})
	}

	answers, _ := json.Marshal(a)
	picksJSON, _ := json.Marshal(picks)
	var out Suggestion
	err = s.db.QueryRow(ctx,
		`insert into suggestions (user_id, answers, picks) values ($1, $2, $3) returning id, asked_at`,
		userID, answers, picksJSON).Scan(&out.ID, &out.AskedAt)
	out.Answers, out.Picks = a, picks
	return out, err
}

func (s *Service) History(ctx context.Context, userID int64) ([]Suggestion, error) {
	rows, err := s.db.Query(ctx,
		`select id, asked_at, answers, picks from suggestions where user_id = $1 order by asked_at desc limit 20`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Suggestion{}
	for rows.Next() {
		var sg Suggestion
		var answers, picks []byte
		if err := rows.Scan(&sg.ID, &sg.AskedAt, &answers, &picks); err != nil {
			return nil, err
		}
		json.Unmarshal(answers, &sg.Answers)
		json.Unmarshal(picks, &sg.Picks)
		if sg.Picks == nil {
			sg.Picks = []Pick{}
		}
		out = append(out, sg)
	}
	return out, rows.Err()
}

type scored struct {
	tmdb.Title
	score float64
}

// allowed keeps the candidates the catalogue mode lets through.
func (s *Service) allowed(ctx context.Context, mode catalog.Mode, in []scored) []scored {
	if mode == catalog.Everything || len(in) == 0 {
		return in
	}
	titles := make([]tmdb.Title, 0, len(in))
	for _, c := range in {
		titles = append(titles, c.Title)
	}
	ok := map[string]bool{}
	for _, t := range s.catalog.Filter(ctx, mode, titles) {
		ok[t.Kind+":"+itoa(t.ID)] = true
	}
	out := []scored{}
	for _, c := range in {
		if ok[c.Kind+":"+itoa(c.ID)] {
			out = append(out, c)
		}
	}
	return out
}

// recentPicks is everything the last few asks suggested.
func (s *Service) recentPicks(ctx context.Context, userID int64) map[string]bool {
	out := map[string]bool{}
	rows, err := s.db.Query(ctx, `select picks from suggestions where user_id = $1 order by asked_at desc limit 6`, userID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var picks []Pick
		if rows.Scan(&raw) == nil && json.Unmarshal(raw, &picks) == nil {
			for _, p := range picks {
				out[p.Kind+":"+itoa(p.ID)] = true
			}
		}
	}
	return out
}

// Anything already watched or rated stays out of the picks.
func (s *Service) dropSeen(ctx context.Context, userID int64, in []scored) []scored {
	rows, err := s.db.Query(ctx,
		`select kind, tmdb_id from watchlist where user_id = $1 and watched_at is not null
		 union select kind, tmdb_id from ratings where user_id = $1`, userID)
	if err != nil {
		return in
	}
	defer rows.Close()
	skip := feedback.TurnedDown(ctx, s.db, userID)
	for rows.Next() {
		var kind string
		var id int
		if rows.Scan(&kind, &id) == nil {
			skip[kind+":"+itoa(id)] = true
		}
	}
	out := in[:0]
	for _, c := range in {
		if !skip[c.Kind+":"+itoa(c.ID)] {
			out = append(out, c)
		}
	}
	return out
}

func score(t tmdb.Title, prof profile.Profile, a Answers) float64 {
	s := t.VoteAverage
	for _, g := range t.GenreIDs {
		if containsInt(prof.Genres, g) {
			s += 1.5
		}
		if containsInt(MoodGenres[a.Mood], g) {
			s += 1
		}
	}
	if containsString(prof.Languages, t.OriginalLanguage) {
		s += 1
	}
	if t.VoteCount < 200 {
		s -= 1
	}
	return s
}

func why(t tmdb.Title, prof profile.Profile, a Answers) string {
	for _, g := range t.GenreIDs {
		if containsInt(prof.Genres, g) {
			return "one of your genres, and it suits a " + a.Mood + " mood"
		}
	}
	if containsString(prof.Languages, t.OriginalLanguage) {
		return "in a language you picked, with a " + a.Mood + " feel"
	}
	return "well liked and " + a.Mood
}

// tv uses a few different genre ids; keep the ones that exist for the kind.
func pickGenres(ids []int, kind string) []int {
	tvOnly := map[int]bool{10759: true, 10765: true}
	movieOnly := map[int]bool{28: true, 878: true, 12: true}
	out := []int{}
	for _, id := range ids {
		if kind == "tv" && movieOnly[id] || kind == "movie" && tvOnly[id] {
			continue
		}
		out = append(out, id)
	}
	return out
}

func containsInt(xs []int, x int) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func containsString(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/suggest", s.auth.Require(s.handleSuggest))
	mux.HandleFunc("GET /api/suggest", s.auth.Require(s.handleHistory))
	mux.HandleFunc("GET /api/suggest/questions", s.handleQuestions)
	mux.HandleFunc("GET /api/mood/{mood}", s.handleMood)
}

func (s *Service) handleMood(w http.ResponseWriter, r *http.Request) {
	var userID int64
	if c, err := r.Cookie("cs_session"); err == nil {
		if u, err := s.auth.UserByToken(r.Context(), c.Value); err == nil {
			userID = u.ID
		}
	}
	kind := r.URL.Query().Get("kind")
	if kind == "" {
		kind = "movie"
	}
	page := 0
	if p := r.URL.Query().Get("page"); p != "" {
		page, _ = strconv.Atoi(p)
	}
	key := "mood:" + r.PathValue("mood") + ":" + kind + ":" + strconv.FormatInt(userID, 10)
	out, err := s.catalog.Paged(r.Context(), catalog.Level(r), key, page, func(n int) (tmdb.Page, error) {
		return s.ByMood(r.Context(), userID, catalog.Level(r), r.PathValue("mood"), kind, n)
	})
	if errors.Is(err, ErrBadAnswers) {
		httpx.Error(w, http.StatusNotFound, "no such mood")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not find anything right now")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (s *Service) handleSuggest(w http.ResponseWriter, r *http.Request) {
	var a Answers
	if err := httpx.Decode(r, &a); err != nil {
		httpx.Error(w, http.StatusBadRequest, ErrBadAnswers.Error())
		return
	}
	out, err := s.Suggest(r.Context(), auth.UserFrom(r.Context()).ID, catalog.Level(r), a)
	if errors.Is(err, ErrBadAnswers) {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not find anything right now")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (s *Service) handleHistory(w http.ResponseWriter, r *http.Request) {
	out, err := s.History(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not read past suggestions")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (s *Service) handleQuestions(w http.ResponseWriter, r *http.Request) {
	mode := catalog.Level(r)
	httpx.JSON(w, http.StatusOK, map[string]any{
		"moods":   MoodsFor(mode),
		"time":    profile.TimeOptions,
		"company": CompanyFor(mode),
	})
}
