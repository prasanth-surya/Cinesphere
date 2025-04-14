// Package assistant answers questions about what to watch from the app's
// own data, with no language model: it reads the moods, genres, languages
// and names in a question and turns them into catalogue queries.
package assistant

import (
	"regexp"
	"sort"
	"strings"
	"time"
)

// Intent is what a question asked for.
type Intent struct {
	Kind      string   `json:"kind,omitempty"` // movie, tv or either
	Genres    []int    `json:"genres,omitempty"`
	Moods     []string `json:"moods,omitempty"`
	Languages []string `json:"languages,omitempty"`
	Runtime   string   `json:"runtime,omitempty"`
	MaxMin    int      `json:"max_min,omitempty"` // "under 2 hours" -> 120
	MinMin    int      `json:"min_min,omitempty"` // "over 3 hours" -> 180
	YearFrom  int      `json:"year_from,omitempty"`
	YearTo    int      `json:"year_to,omitempty"`
	Hidden    bool     `json:"hidden,omitempty"`
	Top       bool     `json:"top,omitempty"`     // highest rated first
	Like      string   `json:"like,omitempty"`    // a title to find more like
	Person    string   `json:"person,omitempty"`  // an actor or director
	Library   string   `json:"library,omitempty"` // watchlist, diary or ratings
	Suggest   bool     `json:"suggest,omitempty"` // "what should I watch"
	Query     string   `json:"query,omitempty"`   // leftover words, for search
}

var moodWords = map[string]string{
	"light": "light", "easy": "light", "feel-good": "light", "feelgood": "light", "cosy": "light", "cozy": "light", "chill": "light",
	"funny": "funny", "laugh": "funny", "hilarious": "funny", "laughs": "funny",
	"thrilling": "thrilling", "tense": "thrilling", "suspense": "thrilling", "suspenseful": "thrilling", "gripping": "thrilling", "edge": "thrilling",
	"scary": "scary", "creepy": "scary", "spooky": "scary", "frightening": "scary", "terrifying": "scary",
	"emotional": "emotional", "sad": "emotional", "cry": "emotional", "tearjerker": "emotional", "moving": "emotional", "heartbreaking": "emotional",
	"romantic": "romantic", "love": "romantic", "date": "romantic",
	"lighter": "light", "funnier": "funny", "scarier": "scary", "sadder": "emotional",
	"thoughtful": "thoughtful", "deep": "thoughtful", "mind-bending": "thoughtful", "smart": "thoughtful", "slow": "thoughtful", "philosophical": "thoughtful",
}

var genreAliases = map[string]string{
	"sci-fi": "science fiction", "scifi": "science fiction", "sci fi": "science fiction", "science-fiction": "science fiction",
	"animated": "animation", "cartoon": "animation", "cartoons": "animation", "anime": "animation",
	"comedies": "comedy", "thrillers": "thriller", "dramas": "drama", "documentaries": "documentary", "musicals": "music",
	"westerns": "western", "horrors": "horror", "mysteries": "mystery", "crime": "crime", "heist": "crime", "superhero": "action",
	"kids": "family", "children": "family", "docs": "documentary",
}

var languageAliases = map[string]string{
	"bollywood": "hi", "tollywood": "te", "kollywood": "ta", "mollywood": "ml", "sandalwood": "kn",
	"anime": "ja", "k-drama": "ko", "kdrama": "ko", "k-dramas": "ko", "kdramas": "ko",
	"mandarin": "zh", "chinese": "zh", "cantonese": "cn",
}

var (
	rePerson   = regexp.MustCompile(`\b(?:starring|featuring|directed by|with|by)\s+([a-z][a-z.'\- ]*)$`)
	reLike     = regexp.MustCompile(`\b(?:like|similar to|same as|in the vein of)\s+(.+)$`)
	reDecade   = regexp.MustCompile(`\b(?:(19|20)(\d)|(\d))0s\b`)
	reYear     = regexp.MustCompile(`\b(from|in|since|after|before)\s+((?:19|20)\d\d)\b`)
	reRuntime  = regexp.MustCompile(`\b(short|quick|brief)\b`)
	reLong     = regexp.MustCompile(`\b(long|epic|lengthy)\b`)
	reMaxMin   = regexp.MustCompile(`\b(?:under|below|less than|within|max|up to|not more than|shorter than)\s+(\d+(?:\.\d+)?|one|two|three)\s*(hours?|hrs?|h|minutes?|mins?|m)\b`)
	reMinMin   = regexp.MustCompile(`\b(?:over|above|more than|at least|longer than)\s+(\d+(?:\.\d+)?|two|three|four)\s*(hours?|hrs?|h|minutes?|mins?|m)\b`)
	reHidden   = regexp.MustCompile(`\b(hidden gems?|underrated|lesser[- ]known|obscure|under the radar|offbeat)\b`)
	reLibrary  = regexp.MustCompile(`\b(watchlist|diary|recently watched|last watched|what did i watch|watched lately|history|my ratings|my (?:top|best|highest) rated|(?:i|i've|i have|have i|what have i) rated|rated by me|favourites?|favorites?)\b`)
	reTop      = regexp.MustCompile(`\b(top rated|highest rated|high(?:ly)? rated|best rated|well rated|top(?: \d+)?|imdb|rotten tomatoes|critically acclaimed|acclaimed|best|greatest|of all time|all[- ]time|high(?:est)? ratings?|good ratings?)\b`)
	reSuggest  = regexp.MustCompile(`\b(what should i watch|what to watch|suggest|recommend|something to watch|tonight|pick (?:something|one) for me|surprise me)\b`)
	reOld      = regexp.MustCompile(`\b(old|older|classic|classics|vintage)\b`)
	reNew      = regexp.MustCompile(`\b(new|recent|latest|newest)\b`)
	reThisYear = regexp.MustCompile(`\bthis year\b`)
	reTV       = regexp.MustCompile(`\b(series|shows?|tv|episodes?|binge|k-?dramas?)\b`)
	reMovie    = regexp.MustCompile(`\b(movies?|films?|cinema|flicks?)\b`)
	reSpace    = regexp.MustCompile(`\s+`)
	reStrip    = regexp.MustCompile(`[^a-z0-9'\-. ]+`)
)

// Who someone watches with, not a person to look up.
var company = map[string]bool{"family": true, "friends": true, "friend": true, "partner": true, "kids": true, "children": true, "my": true, "subtitles": true, "me": true, "wife": true, "husband": true, "parents": true}

var fillers = map[string]bool{
	"a": true, "an": true, "some": true, "something": true, "anything": true, "me": true, "i": true, "want": true, "to": true, "see": true,
	"find": true, "please": true, "give": true, "good": true, "great": true, "best": true, "nice": true, "really": true, "for": true, "and": true,
	"or": true, "of": true, "on": true, "about": true, "can": true, "you": true, "any": true, "is": true, "are": true, "there": true, "what": true,
	"which": true, "do": true, "have": true, "got": true, "watch": true, "that": true, "this": true, "it": true, "in": true, "with": true, "from": true,
	"my": true, "today": true, "now": true, "evening": true, "night": true, "weekend": true, "us": true, "we": true,
	"instead": true, "ones": true, "one": true, "same": true, "but": true, "more": true, "their": true, "them": true, "these": true, "those": true,
}

// Parse reads a question. genres maps lower-case genre names to ids and
// languages maps lower-case English language names to codes.
func Parse(text string, genres map[string]int, languages map[string]string) Intent {
	var it Intent
	s := strings.ToLower(strings.TrimSpace(text))
	s = strings.ReplaceAll(s, "what's", "what is")
	s = reStrip.ReplaceAllString(s, " ")
	s = " " + reSpace.ReplaceAllString(s, " ") + " "
	cut := func(re *regexp.Regexp) {
		s = reSpace.ReplaceAllString(re.ReplaceAllString(s, " "), " ")
	}

	if m := reLibrary.FindStringSubmatch(s); m != nil {
		switch {
		case strings.Contains(m[1], "watchlist"):
			it.Library = "watchlist"
		case strings.Contains(m[1], "rat") || strings.Contains(m[1], "favo"):
			it.Library = "ratings"
		default:
			it.Library = "diary"
		}
		cut(reLibrary)
	}
	if reSuggest.MatchString(s) {
		it.Suggest = true
		cut(reSuggest)
	}
	if m := reLike.FindStringSubmatch(s); m != nil {
		like := strings.TrimSpace(reMovie.ReplaceAllString(reTV.ReplaceAllString(m[1], " "), " "))
		if like != "" {
			it.Like = strings.TrimSpace(reSpace.ReplaceAllString(like, " "))
			cut(reLike)
		}
	}
	if m := rePerson.FindStringSubmatch(s); m != nil {
		name := strings.TrimSpace(m[1])
		words := strings.Fields(name)
		if len(words) > 0 && company[words[0]] {
			cut(rePerson) // "with family": company, not a person
		} else if len(words) > 0 {
			it.Person = strings.TrimSpace(reMovie.ReplaceAllString(reTV.ReplaceAllString(name, " "), " "))
			it.Person = reSpace.ReplaceAllString(it.Person, " ")
			cut(rePerson)
		}
	}
	if m := reDecade.FindStringSubmatch(s); m != nil {
		var start int
		if m[3] != "" { // "90s", "20s": the nearest century
			d := atoi(m[3])
			if d >= 3 {
				start = 1900 + d*10
			} else {
				start = 2000 + d*10
			}
		} else {
			start = atoi(m[1])*100 + atoi(m[2])*10
		}
		it.YearFrom, it.YearTo = start, start+9
		cut(reDecade)
	}
	if m := reYear.FindStringSubmatch(s); m != nil {
		y := atoi(m[2])
		switch m[1] {
		case "before":
			it.YearTo = y - 1
		case "in":
			it.YearFrom, it.YearTo = y, y
		default:
			it.YearFrom = y
		}
		cut(reYear)
	}
	if reThisYear.MatchString(s) {
		y := time.Now().Year()
		it.YearFrom, it.YearTo = y, y
		cut(reThisYear)
	}
	if reOld.MatchString(s) && it.YearFrom == 0 && it.YearTo == 0 {
		it.YearTo = 1999
	}
	cut(reOld)
	if reNew.MatchString(s) && it.YearFrom == 0 && it.YearTo == 0 {
		it.YearFrom = time.Now().Year() - 1
	}
	cut(reNew)
	if m := reMaxMin.FindStringSubmatch(s); m != nil {
		it.MaxMin = minutes(m[1], m[2])
		cut(reMaxMin)
	}
	if m := reMinMin.FindStringSubmatch(s); m != nil {
		it.MinMin = minutes(m[1], m[2])
		cut(reMinMin)
	}
	if reRuntime.MatchString(s) {
		if it.MaxMin == 0 {
			it.Runtime = "short"
		}
		cut(reRuntime)
	} else if reLong.MatchString(s) {
		if it.MinMin == 0 {
			it.Runtime = "long"
		}
		cut(reLong)
	}
	if reHidden.MatchString(s) {
		it.Hidden = true
		cut(reHidden)
	}
	if reTop.MatchString(s) {
		it.Top = true
		cut(reTop)
	}
	if reTV.MatchString(s) {
		it.Kind = "tv"
		if strings.Contains(s, "drama") && !strings.Contains(s, "k-drama") && !strings.Contains(s, "kdrama") {
			// "drama series" is the genre, handled below
		}
		if m := regexp.MustCompile(`\bk-?dramas?\b`).FindString(s); m != "" {
			it.Languages = appendOnce(it.Languages, "ko")
		}
		cut(reTV)
	} else if reMovie.MatchString(s) {
		it.Kind = "movie"
		cut(reMovie)
	}

	// Phrases before words, longest first, so "science fiction" wins over "fiction".
	type token struct {
		text string
		kind string // genre, lang, mood
		val  string
	}
	var tokens []token
	for name := range genres {
		tokens = append(tokens, token{name, "genre", name})
	}
	for alias, name := range genreAliases {
		if _, ok := genres[name]; ok {
			tokens = append(tokens, token{alias, "genre", name})
		}
	}
	tokens = append(tokens, token{"romcom", "genre2", "comedy|romance"}, token{"rom-com", "genre2", "comedy|romance"}, token{"rom com", "genre2", "comedy|romance"})
	for name, code := range languages {
		tokens = append(tokens, token{name, "lang", code})
	}
	for alias, code := range languageAliases {
		tokens = append(tokens, token{alias, "lang", code})
	}
	for word, mood := range moodWords {
		tokens = append(tokens, token{word, "mood", mood})
	}
	sort.Slice(tokens, func(i, j int) bool {
		if len(tokens[i].text) != len(tokens[j].text) {
			return len(tokens[i].text) > len(tokens[j].text)
		}
		return tokens[i].text < tokens[j].text
	})
	// Several tokens can share a text ("anime" is a genre and a language),
	// so a matched text is removed only after all of them have been applied.
	matched := map[string]bool{}
	for _, tk := range tokens {
		needle := " " + tk.text + " "
		if !matched[tk.text] && !strings.Contains(s, needle) {
			continue
		}
		matched[tk.text] = true
		switch tk.kind {
		case "genre":
			it.Genres = appendOnceInt(it.Genres, genres[tk.val])
		case "genre2":
			for _, g := range strings.Split(tk.val, "|") {
				if id, ok := genres[g]; ok {
					it.Genres = appendOnceInt(it.Genres, id)
				}
			}
		case "lang":
			it.Languages = appendOnce(it.Languages, tk.val)
		case "mood":
			it.Moods = appendOnce(it.Moods, tk.val)
		}
		s = strings.ReplaceAll(s, needle, " ")
	}

	// Whatever is left is a title to search for, if nothing else was asked.
	if it.Kind == "" && len(it.Genres) == 0 && len(it.Moods) == 0 && len(it.Languages) == 0 && it.Runtime == "" && it.MaxMin == 0 && it.MinMin == 0 &&
		it.YearFrom == 0 && it.YearTo == 0 && !it.Hidden && !it.Top && it.Like == "" && it.Person == "" && it.Library == "" && !it.Suggest {
		var words []string
		for _, w := range strings.Fields(s) {
			if !fillers[w] {
				words = append(words, w)
			}
		}
		it.Query = strings.Join(words, " ")
	}
	return it
}

func appendOnce(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func appendOnceInt(list []int, v int) []int {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

func (it Intent) empty() bool {
	return it.Kind == "" && len(it.Genres) == 0 && len(it.Moods) == 0 && len(it.Languages) == 0 && it.Runtime == "" && it.MaxMin == 0 && it.MinMin == 0 &&
		it.YearFrom == 0 && it.YearTo == 0 && !it.Hidden && !it.Top && it.Like == "" && it.Person == "" && it.Library == "" && !it.Suggest && it.Query == ""
}

// Merge reads a follow-up in the light of the question before it: words
// that change one thing ("movies instead", "something lighter") keep the
// rest of the earlier ask. A new title, person or library question starts over.
func Merge(previous, next Intent) Intent {
	fresh := next.Like != "" || next.Person != "" || next.Library != "" || next.Query != "" || next.Suggest
	if fresh || previous.empty() {
		return next
	}
	out := previous
	out.Suggest = false
	if next.Kind != "" {
		out.Kind = next.Kind
	}
	if len(next.Genres) > 0 {
		out.Genres = next.Genres
	}
	if len(next.Moods) > 0 {
		out.Moods = next.Moods
		out.Genres = nil // a new mood replaces the old feel
	}
	if len(next.Languages) > 0 {
		out.Languages = next.Languages
	}
	if next.Runtime != "" || next.MaxMin > 0 || next.MinMin > 0 {
		out.Runtime, out.MaxMin, out.MinMin = next.Runtime, next.MaxMin, next.MinMin
	}
	if next.YearFrom != 0 || next.YearTo != 0 {
		out.YearFrom, out.YearTo = next.YearFrom, next.YearTo
	}
	if next.Hidden {
		out.Hidden = true
	}
	if next.Top {
		out.Top = true
	}
	// A follow-up about a title or person keeps that thread.
	out.Like, out.Person, out.Library, out.Query = previous.Like, previous.Person, "", ""
	return out
}

// minutes turns "2 hours", "90 min" or "two hrs" into minutes.
func minutes(n, unit string) int {
	words := map[string]float64{"one": 1, "two": 2, "three": 3, "four": 4}
	v, ok := words[n]
	if !ok {
		whole, frac := 0.0, 0.0
		parts := strings.SplitN(n, ".", 2)
		for _, c := range parts[0] {
			whole = whole*10 + float64(c-'0')
		}
		if len(parts) == 2 {
			scale := 0.1
			for _, c := range parts[1] {
				frac += float64(c-'0') * scale
				scale /= 10
			}
		}
		v = whole + frac
	}
	if strings.HasPrefix(unit, "h") {
		return int(v*60 + 0.5)
	}
	return int(v + 0.5)
}
