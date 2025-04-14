package assistant

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

// Themes map onto TMDB keywords; the names must match TMDB's exactly.
var themeKeywords = map[string][]string{
	"zombie": {"zombie"}, "space": {"space"}, "time travel": {"time travel"}, "heist": {"heist"}, "true story": {"based on true story"},
	"biopic": {"biography", "biopic"}, "superhero": {"superhero"},
	"marvel": {"marvel cinematic universe (mcu)"}, "dc": {"dc extended universe (dceu)", "dc comics"}, "comic book": {"comic book"},
	"post-apocalyptic": {"post-apocalyptic"}, "dystopia": {"dystopia"}, "cyberpunk": {"cyberpunk"}, "serial killer": {"serial killer"},
	"slasher": {"slasher"}, "haunted house": {"haunted house"}, "ghost": {"ghost"}, "found footage": {"found footage"}, "vampire": {"vampire"},
	"monster": {"monster"}, "shark": {"shark"}, "alien": {"alien"}, "dinosaur": {"dinosaur"}, "robot": {"robot"},
	"artificial intelligence": {"artificial intelligence"}, "dragon": {"dragon"}, "magic": {"magic"}, "revenge": {"revenge"},
	"courtroom": {"courtroom"}, "prison": {"prison"}, "hacker": {"hacker"}, "spy": {"spy"}, "assassin": {"assassin"}, "gangster": {"gangster"},
	"mafia": {"mafia"}, "con artist": {"con artist"}, "kidnapping": {"kidnapping"}, "detective": {"detective"}, "whodunit": {"whodunit"},
	"noir": {"noir"}, "psychological thriller": {"psychological thriller"}, "survival": {"survival"}, "martial arts": {"martial arts"},
	"samurai": {"samurai"}, "pirate": {"pirate"}, "medieval": {"medieval"}, "mythology": {"mythology"}, "sports": {"sports"},
	"cricket": {"cricket"}, "boxing": {"boxing"}, "football": {"football (soccer)"}, "road trip": {"road trip"}, "coming of age": {"coming of age"},
	"high school": {"high school"}, "college": {"college"}, "wedding": {"wedding"}, "christmas": {"christmas"}, "musical": {"musical"},
	"video game": {"based on video game"}, "book": {"based on novel or book"}, "remake": {"remake"}, "black and white": {"black and white"},
}

// How a theme reads in a sentence when it is not just the word itself.
var themeNames = map[string]string{"marvel": "Marvel", "dc": "DC", "book": "book-based", "video game": "game-based", "true story": "true-story", "artificial intelligence": "AI"}

// keywords turns themes into TMDB keyword ids, remembering lookups.
func (s *Service) keywords(ctx context.Context, themes []string) []int {
	var ids []int
	for _, theme := range themes {
		s.kwMu.Lock()
		cached, ok := s.kw[theme]
		s.kwMu.Unlock()
		if !ok {
			// The keyword search is the flakiest TMDB call; only a clean
			// answer is remembered.
			var err error
			for attempt := 0; attempt < 3; attempt++ {
				if cached, err = s.tmdb.KeywordIDs(ctx, themeKeywords[theme]...); err == nil {
					break
				}
				time.Sleep(300 * time.Millisecond)
			}
			if err == nil {
				if cached == nil {
					cached = []int{}
				}
				s.kwMu.Lock()
				s.kw[theme] = cached
				s.kwMu.Unlock()
			}
		}
		ids = append(ids, cached...)
	}
	return ids
}

func themeWord(theme string) string {
	if n, ok := themeNames[theme]; ok {
		return n
	}
	return theme
}

// chat answers small talk.
func chat(kind string) (string, []string) {
	switch kind {
	case "greet":
		return "Hi! I'm Cinesphere's film guide. Ask me for a mood, a genre, a language or a length, a title you liked, or what's trending.",
			[]string{"Something funny tonight", "Thrilling Telugu movies", "What's trending", "Hidden gems"}
	case "thanks":
		return "Anytime. Ask whenever you're stuck for something to watch.",
			[]string{"What should I watch tonight", "What's trending", "Highest rated"}
	}
	return "I find movies and series by mood, genre, language, length or year, by a theme like heists or time travel, by who's in them, or like a title you enjoyed. " +
			"Ask about any title and I'll tell you its rating, length, release date and where it streams. I also know what's trending, and what's on your watchlist, diary and ratings.",
		[]string{"Feel good Telugu movies", "Where can I watch Dune", "Movies by Christopher Nolan", "What's on my watchlist"}
}

// lookup finds the one title a question is about.
func (s *Service) lookup(ctx context.Context, query, kind string) (tmdb.Title, bool) {
	found := s.searchKind(ctx, query, kind)
	if len(found) == 0 {
		return tmdb.Title{}, false
	}
	// The exact title with the most votes, else the best-voted one that
	// contains the words, else the most popular: a sequel that is the
	// talk of the week should not stand in for the film people mean.
	best, bestScore := found[0], -1
	for _, t := range found {
		score := 0
		switch lower := strings.ToLower(t.Title); {
		case lower == query:
			score = 2
		case strings.Contains(lower, query):
			score = 1
		}
		if score > bestScore || (score == bestScore && t.VoteCount > best.VoteCount) {
			best, bestScore = t, score
		}
	}
	if full, err := s.tmdb.Details(ctx, best.Kind, best.ID); err == nil && full.ID != 0 {
		full.Kind = best.Kind
		if full.Title == "" {
			full.Title = best.Title
		}
		return full, true
	}
	return best, true
}

// searchKind searches one kind, or both when none was asked, most popular first.
func (s *Service) searchKind(ctx context.Context, query, kind string) []tmdb.Title {
	if kind == "" {
		return s.search(ctx, query)
	}
	page, err := s.catalog.Search(ctx, kind, query, 1)
	if err != nil {
		return nil
	}
	return page.Results
}

// fact answers one question about a title from its details.
func fact(t tmdb.Title, e tmdb.Extras, ask string) string {
	name := t.Title
	switch ask {
	case "rating":
		return ratingLine(name, t)
	case "runtime":
		if t.Kind == "tv" {
			seasons := 0
			for _, s := range e.Seasons {
				if s.Number > 0 {
					seasons++
				}
			}
			if e.EpisodeCount == 0 {
				return fmt.Sprintf("I don't know how long %s runs.", name)
			}
			line := fmt.Sprintf("%s has %d %s and %d episodes", name, seasons, plural(seasons, "season"), e.EpisodeCount)
			if e.Runtime > 0 {
				line += fmt.Sprintf(" of about %s each", span(e.Runtime))
			}
			return line + "."
		}
		if e.Runtime == 0 {
			return fmt.Sprintf("I don't know how long %s is.", name)
		}
		return fmt.Sprintf("%s runs %s.", name, span(e.Runtime))
	case "release":
		return releaseLine(name, t)
	case "where":
		return whereLine(name, e)
	case "credits":
		line := creditsLine(name, e)
		if line == "" {
			return fmt.Sprintf("I don't have the credits for %s.", name)
		}
		return line
	}
	// About: the essentials in one breath.
	head := name
	if y := year(t.ReleaseDate); y != "" {
		head += " (" + y + ")"
	}
	bits := []string{head}
	if e.Runtime > 0 && t.Kind != "tv" {
		bits = append(bits, span(e.Runtime))
	}
	if t.VoteCount >= 20 {
		bits = append(bits, fmt.Sprintf("%.1f/10 on TMDB", t.VoteAverage))
	}
	out := strings.Join(bits, ", ") + "."
	if c := creditsLine("It", e); c != "" {
		out += " " + c
	}
	if o := firstSentences(t.Overview, 220); o != "" {
		out += " " + o
	}
	return out
}

func ratingLine(name string, t tmdb.Title) string {
	if t.VoteCount < 20 {
		return fmt.Sprintf("%s hasn't got enough votes on TMDB for a fair score yet.", name)
	}
	verdict := "Not well liked."
	switch {
	case t.VoteAverage >= 8:
		verdict = "That's excellent."
	case t.VoteAverage >= 7:
		verdict = "Solidly liked."
	case t.VoteAverage >= 6:
		verdict = "Mixed."
	}
	return fmt.Sprintf("%s is rated %.1f/10 on TMDB from %s votes. %s", name, t.VoteAverage, commas(t.VoteCount), verdict)
}

func releaseLine(name string, t tmdb.Title) string {
	d, err := time.Parse("2006-01-02", t.ReleaseDate)
	if err != nil {
		return fmt.Sprintf("I don't know when %s comes out.", name)
	}
	when := d.Format("2 January 2006")
	switch {
	case d.After(time.Now()):
		return fmt.Sprintf("%s is out on %s.", name, when)
	case t.Kind == "tv":
		return fmt.Sprintf("%s first aired on %s.", name, when)
	}
	return fmt.Sprintf("%s came out on %s.", name, when)
}

func whereLine(name string, e tmdb.Extras) string {
	p := e.Providers
	if p == nil {
		return fmt.Sprintf("I can't see %s on any streaming service in India right now.", name)
	}
	if len(p.Stream) > 0 {
		return fmt.Sprintf("%s streams on %s in India.", name, list(providerNames(p.Stream)))
	}
	shops := providerNames(append(append([]tmdb.Provider{}, p.Rent...), p.Buy...))
	if len(shops) > 0 {
		return fmt.Sprintf("%s isn't on a subscription service in India right now; you can rent or buy it on %s.", name, list(shops))
	}
	return fmt.Sprintf("I can't see %s on any streaming service in India right now.", name)
}

func creditsLine(name string, e tmdb.Extras) string {
	var makers []string
	role := "directed by"
	for _, p := range e.Crew {
		if p.Role == "Director" {
			makers = appendOnce(makers, p.Name)
		}
	}
	if len(makers) == 0 {
		role = "created by"
		for _, p := range e.Crew {
			if p.Role == "Creator" {
				makers = appendOnce(makers, p.Name)
			}
		}
	}
	var cast []string
	for _, p := range e.Cast {
		if len(cast) == 3 {
			break
		}
		cast = appendOnce(cast, p.Name)
	}
	switch {
	case len(makers) > 0 && len(cast) > 0:
		return fmt.Sprintf("%s was %s %s, with %s.", name, role, list(makers), list(cast))
	case len(makers) > 0:
		return fmt.Sprintf("%s was %s %s.", name, role, list(makers))
	case len(cast) > 0:
		return fmt.Sprintf("%s stars %s.", name, list(cast))
	}
	return ""
}

// listTitles is a TMDB ready list: what's trending, in cinemas or coming up.
func (s *Service) listTitles(ctx context.Context, which, kind string) ([]tmdb.Title, string) {
	switch which {
	case "now_playing":
		name := "now_playing"
		reply := "In cinemas in India right now."
		if kind == "tv" {
			name, reply = "on_the_air", "Series on air right now."
		}
		page, _ := s.tmdb.List(ctx, kind, name, "IN", 1)
		return page.Results, reply
	case "upcoming":
		name := "upcoming"
		reply := "Coming soon to cinemas in India."
		if kind == "tv" {
			name, reply = "on_the_air", "Series on air right now; I can't see what's coming up for TV."
		}
		page, _ := s.tmdb.List(ctx, kind, name, "IN", 1)
		return page.Results, reply
	}
	page, _ := s.tmdb.Trending(ctx, kind)
	return page.Results, "What everyone's watching this week."
}

func providerNames(ps []tmdb.Provider) []string {
	var out []string
	for _, p := range ps {
		out = appendOnce(out, strings.TrimSuffix(strings.TrimSuffix(p.Name, " with Ads"), " Standard with Ads"))
	}
	return out
}

func year(date string) string {
	if len(date) >= 4 {
		return date[:4]
	}
	return ""
}

func span(min int) string {
	h, m := min/60, min%60
	switch {
	case h == 0:
		return fmt.Sprintf("%dm", m)
	case m == 0:
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

func commas(n int) string {
	s := itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// list joins names the way a sentence would: "A, B and C".
func list(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// firstSentences keeps the start of a blurb, cut at a sentence end.
func firstSentences(text string, max int) string {
	text = strings.TrimSpace(text)
	if len(text) <= max {
		return text
	}
	cut := strings.LastIndex(text[:max], ". ")
	if cut < max/3 {
		cut = strings.LastIndex(text[:max], " ")
		return text[:cut] + "…"
	}
	return text[:cut+1]
}
