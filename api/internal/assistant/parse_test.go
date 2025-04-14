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
	}
	for _, c := range cases {
		got := Parse(c.in, testGenres, testLangs)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Parse(%q)\n got  %+v\n want %+v", c.in, got, c.want)
		}
	}
}
