package assistant

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/feedback"
	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
	"github.com/prasanth-surya/Cinesphere/api/internal/profile"
	"github.com/prasanth-surya/Cinesphere/api/internal/suggest"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

const maxPicks = 8

// Answer is what comes back: a line of text, the titles it refers to,
// and a few things to ask next.
type Answer struct {
	Reply  string       `json:"reply"`
	Picks  []tmdb.Title `json:"picks"`
	Chips  []string     `json:"chips"`
	Intent Intent       `json:"intent"`
}

type Service struct {
	db      *pgxpool.Pool
	auth    *auth.Service
	catalog *catalog.Service
	profile *profile.Service
	tmdb    *tmdb.Client
	kwMu    sync.Mutex
	kw      map[string][]int // theme -> TMDB keyword ids
}

func New(db *pgxpool.Pool, a *auth.Service, c *catalog.Service, p *profile.Service, t *tmdb.Client) *Service {
	return &Service{db: db, auth: a, catalog: c, profile: p, tmdb: t, kw: map[string][]int{}}
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/ask", s.handleAsk)
}

func (s *Service) handleAsk(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Message  string  `json:"message"`
		Previous *Intent `json:"previous"` // what the last answer was about, for follow-ups
	}
	if err := httpx.Decode(r, &in); err != nil || strings.TrimSpace(in.Message) == "" || len(in.Message) > 300 {
		httpx.Error(w, http.StatusBadRequest, "ask something")
		return
	}
	var userID int64
	if c, err := r.Cookie("cs_session"); err == nil {
		if u, err := s.auth.UserByToken(r.Context(), c.Value); err == nil {
			userID = u.ID
		}
	}
	a, err := s.Ask(r.Context(), userID, catalog.Level(r), in.Message, in.Previous)
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not look that up right now")
		return
	}
	httpx.JSON(w, http.StatusOK, a)
}

// vocab is the genre and language names the parser can recognise.
func (s *Service) vocab(ctx context.Context) (map[string]int, map[string]string, map[int]string, map[string]string) {
	genres := map[string]int{}
	genreName := map[int]string{}
	for _, kind := range []string{"movie", "tv"} {
		gs, _ := s.catalog.Genres(ctx, kind)
		for _, g := range gs {
			genres[strings.ToLower(g.Name)] = g.ID
			genreName[g.ID] = g.Name
		}
	}
	langs := map[string]string{}
	langName := map[string]string{}
	ls, _ := s.catalog.Languages(ctx)
	for _, l := range ls {
		langs[strings.ToLower(l.EnglishName)] = l.Code
		langName[l.Code] = l.EnglishName
	}
	for code, name := range map[string]string{"ja": "Japanese", "ko": "Korean", "zh": "Chinese", "hi": "Hindi", "te": "Telugu", "ta": "Tamil", "ml": "Malayalam", "kn": "Kannada"} {
		if _, ok := langName[code]; !ok {
			langName[code] = name
		}
	}
	return genres, langs, genreName, langName
}

// Ask answers one question for one person (userID 0 when signed out).
func (s *Service) Ask(ctx context.Context, userID int64, mode catalog.Mode, text string, previous *Intent) (Answer, error) {
	genres, langs, genreName, langName := s.vocab(ctx)
	it := Parse(text, genres, langs)
	if previous != nil {
		it = Merge(*previous, it)
	}
	a := Answer{Intent: it, Picks: []tmdb.Title{}}

	var prof profile.Profile
	if userID > 0 {
		prof, _ = s.profile.Get(ctx, userID)
	}
	skip := map[string]bool{}
	if userID > 0 {
		skip = s.seen(ctx, userID)
		for k := range feedback.TurnedDown(ctx, s.db, userID) {
			skip[k] = true
		}
	}
	finish := func(picks []tmdb.Title, keepSeen bool) {
		out := []tmdb.Title{}
		for _, t := range picks {
			if !keepSeen && skip[t.Kind+":"+itoa(t.ID)] {
				continue
			}
			out = append(out, t)
		}
		out = s.catalog.Filter(ctx, mode, out)
		if len(out) > maxPicks {
			out = out[:maxPicks]
		}
		a.Picks = out
	}

	kind := it.Kind
	if kind == "" {
		kind = "movie"
		if len(prof.Kinds) == 1 && prof.Kinds[0] == "tv" {
			kind = "tv"
		}
	}

	switch {
	case it.Chat != "":
		a.Reply, a.Chips = chat(it.Chat)
		return a, nil

	case it.About != "":
		t, ok := s.lookup(ctx, it.About, it.Kind)
		if !ok {
			a.Reply = fmt.Sprintf("I couldn't find “%s”. Check the spelling, or ask me for something like it.", it.About)
			a.Chips = []string{"What's trending", "Hidden gems", "What should I watch tonight"}
			return a, nil
		}
		finish([]tmdb.Title{t}, true)
		if len(a.Picks) == 0 {
			a.Reply = fmt.Sprintf("%s is hidden while safe mode is on.", t.Title)
			a.Chips = []string{"What's trending", "Something funny tonight"}
			return a, nil
		}
		e, _ := s.catalog.Extras(ctx, t.Kind, t.ID)
		a.Reply = fact(t, e, it.Ask)
		a.Chips = []string{}
		for ask, chip := range map[string]string{"rating": "Is it good", "where": "Where can I watch it", "credits": "Who's in it", "runtime": "How long is it"} {
			if ask != it.Ask && len(a.Chips) < 2 {
				a.Chips = append(a.Chips, chip)
			}
		}
		sort.Strings(a.Chips)
		a.Chips = append(a.Chips, "Something like it")
		return a, nil

	case it.List != "" && len(it.Languages) == 0:
		picks, reply := s.listTitles(ctx, it.List, kind)
		finish(picks, false)
		a.Reply = reply
		if len(a.Picks) == 0 {
			a.Reply = "I can't see that list right now. Try again in a moment."
		}
		it.Kind = kind
		a.Intent = it
		a.Chips = chipsFor(it, kind)
		return a, nil

	case it.Library != "":
		if userID == 0 {
			a.Reply = "Sign in and I can read your watchlist, diary and ratings."
			a.Chips = []string{"Thrilling Telugu movies", "Something funny tonight", "Hidden gems"}
			return a, nil
		}
		picks, reply := s.library(ctx, userID, it.Library)
		finish(picks, true)
		a.Reply = reply
		if len(a.Picks) == 0 {
			a.Reply = map[string]string{"watchlist": "Your watchlist is empty. Ask me for something and I'll find you a few.", "diary": "Nothing in your diary yet. Log what you watch and I'll keep track.", "ratings": "You haven't rated anything yet."}[it.Library]
		}
		a.Chips = []string{"What should I watch tonight", "Something short", "Hidden gems"}
		return a, nil

	case it.Like != "":
		base, picks := s.similar(ctx, it.Like, it.Kind)
		if base == nil {
			a.Reply = fmt.Sprintf("I couldn't find anything called “%s”.", it.Like)
			a.Chips = []string{"Thrilling movies", "Something funny", "What should I watch tonight"}
			return a, nil
		}
		finish(picks, false)
		a.Reply = fmt.Sprintf("If you liked %s, try these.", base.Title)
		a.Chips = []string{"Something lighter", "Same but a series", "Hidden gems like it"}
		return a, nil

	case it.Person != "":
		name, picks := s.byPerson(ctx, it.Person, it.Kind)
		if name == "" {
			a.Reply = fmt.Sprintf("I don't know anyone called “%s”.", it.Person)
			a.Chips = []string{"Movies with Vijay Sethupathi", "Films by Christopher Nolan"}
			return a, nil
		}
		if it.Top {
			picks = bestRated(picks)
		}
		finish(picks, false)
		a.Reply = fmt.Sprintf("%s with %s.", kindWord(it.Kind, true), name)
		if it.Top {
			a.Reply = fmt.Sprintf("The best rated %s with %s.", strings.ToLower(kindWord(it.Kind, true)), name)
		}
		a.Chips = []string{"Their best rated", "Something recent", "Hidden gems"}
		return a, nil

	case it.Query != "":
		picks, who := s.resolveQuery(ctx, it.Query, it.Kind)
		if it.Top {
			picks = bestRated(picks)
		}
		finish(picks, true)
		if len(a.Picks) == 0 {
			a.Reply = fmt.Sprintf("I couldn't find anything for “%s”. Try a mood, a genre, a language, or a title you liked.", it.Query)
			a.Chips = []string{"Thrilling Telugu movies", "Something funny tonight", "Hidden gems", "What's on my watchlist"}
			return a, nil
		}
		if who != "" {
			a.Reply = fmt.Sprintf("%s with %s.", kindWord(it.Kind, true), who)
			a.Chips = []string{"Their best rated", "Something recent", "Hidden gems"}
			return a, nil
		}
		a.Reply = fmt.Sprintf("Here's what I found for “%s”.", it.Query)
		if it.Top {
			a.Reply = fmt.Sprintf("The best rated for “%s”.", it.Query)
		}
		a.Chips = []string{"Something like the first one", "Hidden gems", "What should I watch tonight"}
		return a, nil
	}

	// A browse: moods and genres, themes, languages, length, years.
	p := tmdb.DiscoverParams{SortBy: "popularity.desc", MinVotes: 100, Runtime: it.Runtime, MaxMin: it.MaxMin, MinMin: it.MinMin, YearFrom: it.YearFrom, YearTo: it.YearTo}
	if len(it.Themes) > 0 {
		p.Keywords = s.keywords(ctx, it.Themes)
	}
	if it.List == "upcoming" || it.List == "now_playing" {
		p.YearFrom, p.MinVotes = time.Now().Year(), 10
		p.SortBy = "primary_release_date.desc"
	}
	p.Genres = append(p.Genres, it.Genres...)
	for _, key := range it.Moods {
		m, ok := suggest.MoodByKey(key)
		if !ok {
			continue
		}
		p.Genres = append(p.Genres, m.Genres...)
		if len(m.Keywords) > 0 {
			p.Keywords = append(p.Keywords, s.catalog.KeywordIDs(ctx, m.Keywords...)...)
		}
		if m.YearTo > 0 && p.YearTo == 0 && p.YearFrom == 0 {
			p.YearTo = m.YearTo
		}
	}
	if len(p.Genres) == 0 && it.Suggest {
		p.Genres = prof.Genres
	}
	if it.Top {
		// A score means little until thousands have voted; smaller
		// languages step down from there below.
		p.MinVotes, p.SortBy = 2000, "vote_average.desc"
	}
	if it.Hidden {
		p.MinVotes, p.MaxVotes, p.SortBy = 150, 3000, "vote_average.desc"
		p.MinRating = 7
	}
	languages := it.Languages
	if len(languages) == 0 {
		languages = prof.Languages
	}
	if len(languages) > 3 {
		languages = languages[:3]
	}
	browse := func(p tmdb.DiscoverParams, languages []string) ([]tmdb.Title, error) {
		if len(languages) == 0 {
			page, err := s.catalog.Browse(ctx, kind, p)
			return page.Results, err
		}
		var lists [][]tmdb.Title
		for _, lang := range languages {
			q := p
			q.Language = lang
			if page, err := s.catalog.Browse(ctx, kind, q); err == nil {
				lists = append(lists, page.Results)
			}
		}
		return deal(lists), nil
	}
	// TMDB's own runtime filter lets long films through, so lengths are
	// checked here against each title's details and unknowns dropped.
	browseChecked := func(p tmdb.DiscoverParams, languages []string) ([]tmdb.Title, error) {
		picks, err := browse(p, languages)
		lo, hi := p.MinMin, p.MaxMin
		if p.Runtime == "short" && hi == 0 {
			hi = 99
		}
		if p.Runtime == "long" && lo == 0 {
			lo = 151
		}
		if err != nil || (lo == 0 && hi == 0) || kind != "movie" {
			return picks, err
		}
		return s.withinRuntime(ctx, picks, lo, hi), nil
	}
	picks, err := browseChecked(p, languages)
	if err != nil {
		return a, err
	}
	finish(picks, false)
	// When every filter together finds nothing, let go of the tightest
	// ones in turn and say so, rather than answer with an empty list.
	// Each step lets go of one more thing and keeps what the earlier
	// steps let go of. Every step first asks at the usual vote floor,
	// then at lower ones: smaller languages have few titles with a
	// hundred votes, but a top list from a handful of votes is noise, so
	// the floor goes back up once the language is let go of.
	floors := []int{p.MinVotes, 20}
	if it.Top {
		floors = []int{p.MinVotes, 300, 100}
	}
	attempt := func(q tmdb.DiscoverParams, langs []string, skipFirst bool) bool {
		for i, floor := range floors {
			if (i == 0 && skipFirst) || floor > p.MinVotes {
				continue
			}
			q.MinVotes = floor
			if picks, _ = browseChecked(q, langs); len(picks) > 0 {
				finish(picks, false)
				if len(a.Picks) > 0 {
					return true
				}
			}
		}
		return false
	}
	relaxed := ""
	q := p
	if len(a.Picks) == 0 {
		attempt(q, languages, true)
	}
	if len(a.Picks) == 0 && (q.Runtime != "" || q.MaxMin > 0 || q.MinMin > 0) {
		short := q.Runtime == "short" || q.MaxMin > 0
		q.Runtime, q.MaxMin, q.MinMin = "", 0, 0
		if attempt(q, languages, false) {
			relaxed = "Nothing that long, so here they are at any length."
			if short {
				relaxed = "Nothing that short, so here they are at any length."
			}
		}
		it.Runtime, it.MaxMin, it.MinMin = "", 0, 0
	}
	if len(a.Picks) == 0 && (q.YearFrom > 0 || q.YearTo > 0) && it.List == "" {
		q.YearFrom, q.YearTo = 0, 0
		if attempt(q, languages, false) {
			relaxed = "Nothing from those years, so here they are from any year."
		}
		it.YearFrom, it.YearTo = 0, 0
	}
	if len(a.Picks) == 0 && len(languages) > 0 {
		if attempt(q, nil, false) {
			relaxed = "Nothing in those languages, so here they are from anywhere."
		}
		languages = nil
	}
	if len(a.Picks) == 0 && len(q.Keywords) > 0 {
		q.Keywords = nil
		if attempt(q, nil, false) {
			relaxed = "Nothing quite like that, so here's the nearest I could get."
		}
		it.Themes = nil
	}
	a.Reply = s.describe(it, kind, languages, genreName, langName, len(a.Picks))
	if relaxed != "" {
		a.Reply = relaxed + " " + a.Reply
	}
	it.Kind = kind
	a.Intent = it
	a.Chips = chipsFor(it, kind)
	return a, nil
}

// describe says in a sentence what the picks are.
func (s *Service) describe(it Intent, kind string, languages []string, genreName map[int]string, langName map[string]string, n int) string {
	if n == 0 {
		return "Nothing matches all of that. Drop a filter or try another mood."
	}
	var adj []string
	for _, t := range it.Themes {
		adj = append(adj, themeWord(t))
	}
	adj = append(adj, it.Moods...)
	if it.Hidden {
		adj = append(adj, "under-the-radar")
	}
	var names []string
	for _, g := range it.Genres {
		if name := genreName[g]; name != "" {
			names = append(names, strings.ToLower(name))
		}
	}
	var langs []string
	for _, l := range languages {
		if name := langName[l]; name != "" {
			langs = append(langs, name)
		}
	}
	parts := []string{"Here are some"}
	switch {
	case it.Top:
		parts = []string{"Here are the highest rated"}
	case it.List == "trending":
		parts = []string{"Here are the popular"}
	case it.List != "":
		parts = []string{"Here are the newest"}
	}
	parts = append(parts, adj...)
	parts = append(parts, langs...)
	parts = append(parts, names...)
	parts = append(parts, kindWord(kind, false))
	tail := ""
	switch {
	case it.MaxMin > 0:
		tail += " under " + spanWords(it.MaxMin)
	case it.MinMin > 0:
		tail += " over " + spanWords(it.MinMin)
	case it.Runtime == "short":
		tail += " under 100 minutes"
	case it.Runtime == "long":
		tail += " over two and a half hours"
	}
	switch {
	case it.YearFrom > 0 && it.YearTo > 0 && it.YearFrom == it.YearTo:
		tail += fmt.Sprintf(" from %d", it.YearFrom)
	case it.YearFrom > 0 && it.YearTo > 0:
		tail += fmt.Sprintf(" from the %ds", it.YearFrom)
	case it.YearFrom > 0:
		tail += fmt.Sprintf(" since %d", it.YearFrom)
	case it.YearTo > 0:
		tail += fmt.Sprintf(" from before %d", it.YearTo+1)
	}
	if it.Suggest && len(adj)+len(names) == 0 {
		return "Going by your taste, these should land" + tail + "."
	}
	return strings.Join(parts, " ") + tail + "."
}

func chipsFor(it Intent, kind string) []string {
	chips := []string{}
	if kind == "tv" {
		chips = append(chips, "Movies instead")
	} else {
		chips = append(chips, "Series instead")
	}
	if !contains(it.Moods, "light") && !contains(it.Moods, "funny") {
		chips = append(chips, "Something lighter")
	}
	if !it.Hidden {
		chips = append(chips, "Hidden gems")
	}
	if !it.Top {
		chips = append(chips, "Highest rated")
	}
	if it.Runtime == "" {
		chips = append(chips, "Something short")
	}
	if it.YearTo == 0 {
		chips = append(chips, "Older ones")
	}
	return chips
}

func kindWord(kind string, capital bool) string {
	w := "titles"
	switch kind {
	case "movie":
		w = "movies"
	case "tv":
		w = "series"
	}
	if capital {
		return strings.ToUpper(w[:1]) + w[1:]
	}
	return w
}

// seen is everything the person has already watched, rated or kept.
func (s *Service) seen(ctx context.Context, userID int64) map[string]bool {
	out := map[string]bool{}
	rows, err := s.db.Query(ctx,
		`select kind, tmdb_id from watchlist where user_id = $1 and watched_at is not null
		 union select kind, tmdb_id from ratings where user_id = $1
		 union select kind, tmdb_id from favourites where user_id = $1
		 union select kind, tmdb_id from diary where user_id = $1`, userID)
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

func (s *Service) library(ctx context.Context, userID int64, which string) ([]tmdb.Title, string) {
	var query, reply string
	switch which {
	case "watchlist":
		query = `select kind, tmdb_id from watchlist where user_id = $1 and watched_at is null order by added_at desc limit 20`
		reply = "On your watchlist, newest first."
	case "diary":
		query = `select kind, tmdb_id from diary where user_id = $1 order by watched_on desc, id desc limit 20`
		reply = "What you watched most recently."
	default:
		query = `select kind, tmdb_id from ratings where user_id = $1 order by stars desc, rated_at desc limit 20`
		reply = "Your highest rated, best first."
	}
	rows, err := s.db.Query(ctx, query, userID)
	if err != nil {
		return nil, reply
	}
	defer rows.Close()
	var out []tmdb.Title
	seenHere := map[string]bool{}
	for rows.Next() {
		var kind string
		var id int
		if rows.Scan(&kind, &id) != nil || seenHere[kind+":"+itoa(id)] {
			continue
		}
		seenHere[kind+":"+itoa(id)] = true
		if t, err := s.catalog.Title(ctx, kind, id); err == nil {
			out = append(out, t)
		}
	}
	return out, reply
}

// similar finds the best match for a name, then what TMDB recommends after it.
func (s *Service) similar(ctx context.Context, name, kind string) (*tmdb.Title, []tmdb.Title) {
	kinds := []string{"movie", "tv"}
	if kind != "" {
		kinds = []string{kind}
	}
	var best *tmdb.Title
	for _, k := range kinds {
		page, err := s.catalog.Search(ctx, k, name, 1)
		if err != nil {
			continue
		}
		for i := range page.Results {
			t := page.Results[i]
			if best == nil || t.Popularity > best.Popularity {
				best = &t
			}
		}
	}
	if best == nil {
		return nil, nil
	}
	recs, err := s.tmdb.Recommendations(ctx, best.Kind, best.ID)
	if err != nil {
		return best, nil
	}
	return best, recs.Results
}

func (s *Service) byPerson(ctx context.Context, name, kind string) (string, []tmdb.Title) {
	hits, err := s.tmdb.SearchPeople(ctx, name)
	if err != nil || len(hits) == 0 {
		return "", nil
	}
	p, err := s.tmdb.Person(ctx, hits[0].ID)
	if err != nil {
		return "", nil
	}
	all := append([]tmdb.Title{}, p.Cast...)
	all = append(all, p.Crew...)
	sort.SliceStable(all, func(i, j int) bool { return all[i].Popularity > all[j].Popularity })
	var out []tmdb.Title
	seenHere := map[string]bool{}
	for _, t := range all {
		if kind != "" && t.Kind != kind {
			continue
		}
		if seenHere[t.Kind+":"+itoa(t.ID)] {
			continue
		}
		seenHere[t.Kind+":"+itoa(t.ID)] = true
		out = append(out, t)
	}
	return p.Name, out
}

// resolveQuery reads leftover words as a title, or as a person when the
// name fits better than any title does.
func (s *Service) resolveQuery(ctx context.Context, query, kind string) ([]tmdb.Title, string) {
	titles := s.searchKind(ctx, query, kind)
	// A title spelt exactly like the words wins unless a better-known
	// person has that name: "batman" is films, "prabhas" is the actor.
	exact := 0.0
	for _, t := range titles {
		if strings.EqualFold(t.Title, query) && t.Popularity > exact {
			exact = t.Popularity
		}
	}
	if hits, err := s.tmdb.SearchPeople(ctx, query); err == nil && len(hits) > 0 && hits[0].Popularity >= 0.5 && hits[0].Popularity > exact && nameFits(hits[0].Name, query) {
		if name, picks := s.byPerson(ctx, query, kind); name != "" && len(picks) > 0 {
			return picks, name
		}
	}
	return titles, ""
}

// nameFits says whether a person's name is what was typed: the whole name,
// or one of its words ("prabhas", "nolan").
func nameFits(name, query string) bool {
	name = strings.ToLower(name)
	if name == query || strings.Contains(name, query) {
		return true
	}
	for _, w := range strings.Fields(name) {
		if w == query {
			return true
		}
	}
	return false
}

func (s *Service) search(ctx context.Context, query string) []tmdb.Title {
	var out []tmdb.Title
	for _, k := range []string{"movie", "tv"} {
		if page, err := s.catalog.Search(ctx, k, query, 1); err == nil {
			out = append(out, page.Results...)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Popularity > out[j].Popularity })
	return out
}

// deal takes turns from each list so one language never crowds out the rest.
func deal(lists [][]tmdb.Title) []tmdb.Title {
	var out []tmdb.Title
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

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}

// spanWords says a length the way people do: "2 hours", "90 minutes", "2 and a half hours".
func spanWords(min int) string {
	switch {
	case min%60 == 0:
		h := min / 60
		if h == 1 {
			return "an hour"
		}
		return fmt.Sprintf("%d hours", h)
	case min%30 == 0:
		return fmt.Sprintf("%d and a half hours", min/60)
	}
	return fmt.Sprintf("%d minutes", min)
}

// withinRuntime keeps the titles whose known length falls inside [lo, hi].
func (s *Service) withinRuntime(ctx context.Context, titles []tmdb.Title, lo, hi int) []tmdb.Title {
	runtimes := make([]int, len(titles))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 6)
	for i, t := range titles {
		wg.Add(1)
		go func(i int, t tmdb.Title) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if e, err := s.catalog.Extras(ctx, t.Kind, t.ID); err == nil {
				runtimes[i] = e.Runtime
			}
		}(i, t)
	}
	wg.Wait()
	out := []tmdb.Title{}
	for i, t := range titles {
		r := runtimes[i]
		if r == 0 || (lo > 0 && r < lo) || (hi > 0 && r > hi) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// bestRated orders titles by their TMDB score, counting only those with
// enough votes for the score to mean something.
func bestRated(titles []tmdb.Title) []tmdb.Title {
	out := make([]tmdb.Title, 0, len(titles))
	for _, t := range titles {
		if t.VoteCount >= 100 {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].VoteAverage > out[j].VoteAverage })
	return out
}
