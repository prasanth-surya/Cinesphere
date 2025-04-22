package assistant

import (
	"reflect"
	"testing"
)

var testGenres = map[string]int{"action": 28, "comedy": 35, "thriller": 53, "drama": 18, "science fiction": 878, "animation": 16, "horror": 27, "romance": 10749, "family": 10751}
var testLangs = map[string]string{"telugu": "te", "english": "en", "korean": "ko", "hindi": "hi", "tamil": "ta"}

func TestParseReadsWhatPeopleAsk(t *testing.T) {
	cases := []struct {
		in   string
		want Intent
	}{
		{"thrilling telugu movies under 2 hours", Intent{Kind: "movie", Moods: []string{"thrilling"}, Languages: []string{"te"}, MaxMin: 120}},
		{"short comedies", Intent{Genres: []int{35}, Runtime: "short"}},
		{"action films over 3 hours", Intent{Kind: "movie", Genres: []int{28}, MinMin: 180}},
		{"something under 90 min", Intent{MaxMin: 90}},
		{"a funny korean series", Intent{Kind: "tv", Moods: []string{"funny"}, Languages: []string{"ko"}}},
		{"sci-fi films from the 90s", Intent{Kind: "movie", Genres: []int{878}, YearFrom: 1990, YearTo: 1999}},
		{"something like Inception", Intent{Like: "inception"}},
		{"movies with Tom Hanks", Intent{Kind: "movie", Person: "tom hanks"}},
		{"what's on my watchlist", Intent{Library: "watchlist"}},
		{"what should I watch tonight", Intent{Suggest: true}},
		{"hidden gems in hindi", Intent{Hidden: true, Languages: []string{"hi"}}},
		{"romcom", Intent{Genres: []int{35, 10749}}},
		{"anime", Intent{Genres: []int{16}, Languages: []string{"ja"}}},
		{"old action movies", Intent{Kind: "movie", Genres: []int{28}, YearTo: 1999}},
		{"the godfather", Intent{Query: "the godfather"}},
		{"something scary with family", Intent{Moods: []string{"scary"}}},
		{"imdb high rated movies", Intent{Kind: "movie", Top: true}},
		{"top rated telugu movies", Intent{Kind: "movie", Languages: []string{"te"}, Top: true}},
		{"best movies of all time", Intent{Kind: "movie", Top: true}},
		{"highest rated thrillers", Intent{Genres: []int{53}, Top: true}},
		{"my ratings", Intent{Library: "ratings"}},
		{"what have i rated", Intent{Library: "ratings"}},
		{"hi", Intent{Chat: "greet"}},
		{"hello there", Intent{Chat: "greet"}},
		{"thanks", Intent{Chat: "thanks"}},
		{"what can you do", Intent{Chat: "help"}},
		{"who are you", Intent{Chat: "help"}},
		{"zombie movies", Intent{Kind: "movie", Themes: []string{"zombie"}}},
		{"time travel movies", Intent{Kind: "movie", Themes: []string{"time travel"}}},
		{"marvel movies", Intent{Kind: "movie", Themes: []string{"marvel"}}},
		{"movies based on a true story", Intent{Kind: "movie", Themes: []string{"true story"}}},
		{"feel good telugu movies", Intent{Kind: "movie", Languages: []string{"te"}, Moods: []string{"light"}}},
		{"mind blowing movies", Intent{Kind: "movie", Moods: []string{"thoughtful"}}},
		{"dark gritty movies", Intent{Kind: "movie", Moods: []string{"dark"}}},
		{"inspiring telugu movies", Intent{Kind: "movie", Languages: []string{"te"}, Moods: []string{"inspiring"}}},
		{"nostalgic classics", Intent{Moods: []string{"nostalgic"}, YearTo: 1999}},
		{"something weird", Intent{Moods: []string{"weird"}}},
		{"action packed series", Intent{Kind: "tv", Moods: []string{"action"}}},
		{"prabhas movies", Intent{Kind: "movie", Query: "prabhas"}},
		{"batman movies", Intent{Kind: "movie", Query: "batman"}},
		{"hollywood action", Intent{Genres: []int{28}, Languages: []string{"en"}}},
		{"netflix series", Intent{Kind: "tv"}},
		{"tell me about inception", Intent{About: "inception", Ask: "about"}},
		{"is interstellar good", Intent{About: "interstellar", Ask: "rating"}},
		{"rating of rrr", Intent{About: "rrr", Ask: "rating"}},
		{"how long is oppenheimer", Intent{About: "oppenheimer", Ask: "runtime"}},
		{"when was pushpa 2 released", Intent{About: "pushpa 2", Ask: "release"}},
		{"where can i watch dune", Intent{About: "dune", Ask: "where"}},
		{"who directed rrr", Intent{About: "rrr", Ask: "credits"}},
		{"whats trending", Intent{List: "trending"}},
		{"what is the plot of kantara", Intent{About: "kantara", Ask: "about"}},
		{"what is the rating of kantara", Intent{About: "kantara", Ask: "rating"}},
		{"oscar winning movies", Intent{Kind: "movie", Top: true}},
		{"popular movies this week", Intent{Kind: "movie", List: "trending"}},
		{"upcoming movies", Intent{Kind: "movie", List: "upcoming"}},
		{"movies in theatres now", Intent{Kind: "movie", List: "now_playing"}},
	}
	for _, c := range cases {
		got := Parse(c.in, testGenres, testLangs)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Parse(%q)\n got  %+v\n want %+v", c.in, got, c.want)
		}
	}
}

// After "like Inception", a kind change stays on that thread; a new filter
// is a new ask, since recommendations cannot be narrowed by language or mood.
func TestMergeLeavesALikeThreadWhenFiltersChange(t *testing.T) {
	like := Intent{Like: "inception"}
	if got := Merge(like, Intent{Kind: "tv"}); got.Like != "inception" || got.Kind != "tv" {
		t.Errorf("kind change: %+v", got)
	}
	if got := Merge(like, Intent{Kind: "movie", Languages: []string{"te"}}); got.Like != "" || len(got.Languages) != 1 {
		t.Errorf("language: %+v", got)
	}
	if got := Merge(like, Intent{Moods: []string{"light"}}); got.Like != "" || len(got.Moods) != 1 {
		t.Errorf("mood: %+v", got)
	}
	if got := Merge(Intent{Person: "tom hanks"}, Intent{YearFrom: 2020}); got.Person != "" || got.YearFrom != 2020 {
		t.Errorf("person + year: %+v", got)
	}
}
