package suggest_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/library"
	"github.com/prasanth-surya/Cinesphere/api/internal/profile"
	"github.com/prasanth-surya/Cinesphere/api/internal/suggest"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

func setup(t *testing.T) (*httptest.Server, *http.Client, *[]string) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	pool.Exec(ctx, `delete from users where email = 's@example.com'`)
	asked := []string{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path+"?"+r.URL.Query().Get("with_original_language")+"&"+r.URL.Query().Get("with_keywords")+"&"+r.URL.Query().Get("vote_average.gte"))
		switch r.URL.Path {
		case "/search/keyword":
			w.Write([]byte(`{"results":[{"id":901,"name":"` + r.URL.Query().Get("query") + `"}]}`))
		case "/discover/movie":
			if r.URL.Query().Get("with_keywords") != "" {
				w.Write([]byte(`{"page":1,"total_pages":0,"total_results":0,"results":[]}`)) // nothing tagged that way
				return
			}
			w.Write([]byte(`{"page":1,"total_pages":1,"total_results":3,"results":[
			  {"id":1,"title":"Seen","original_language":"te","genre_ids":[35],"vote_average":8,"vote_count":500},
			  {"id":2,"title":"Fit","original_language":"te","genre_ids":[35,18],"vote_average":7,"vote_count":500},
			  {"id":3,"title":"Meh","original_language":"en","genre_ids":[16],"vote_average":6,"vote_count":50},
			  {"id":4,"title":"Kid","original_language":"en","genre_ids":[16],"vote_average":5,"vote_count":50},
			  {"id":9705,"title":"Junk","original_language":"te","genre_ids":[35,18],"vote_average":0.8,"vote_count":60}]}`))
		case "/movie/4/release_dates":
			w.Write([]byte(`{"results":[{"iso_3166_1":"IN","release_dates":[{"certification":"U"}]}]}`))
		case "/movie/1":
			w.Write([]byte(`{"id":1,"title":"Seen","genres":[]}`))
		default:
			w.Write([]byte(`{"page":1,"total_pages":1,"total_results":0,"results":[]}`))
		}
	}))
	a := auth.New(pool)
	c := catalog.New(pool, tmdb.New("k").WithBase(upstream.URL))
	p := profile.New(pool, a)
	mux := http.NewServeMux()
	a.Routes(mux, false)
	p.Routes(mux)
	library.New(pool, a, c).Routes(mux)
	suggest.New(pool, a, c, p).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); upstream.Close(); pool.Close() })
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	client.Post(srv.URL+"/api/auth/register", "application/json", strings.NewReader(`{"email":"s@example.com","name":"S","password":"long-enough"}`))
	return srv, client, &asked
}

func do(t *testing.T, c *http.Client, method, url, body string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestSuggestUsesProfileAndSkipsWatched(t *testing.T) {
	srv, c, asked := setup(t)
	do(t, c, "PUT", srv.URL+"/api/profile", `{"languages":["te"],"genres":[18],"kinds":["movie"],"moods":[],"time_per_day":"1h"}`)
	do(t, c, "PUT", srv.URL+"/api/watchlist/movie/1/watched", `{"watched":true}`)

	res := do(t, c, "POST", srv.URL+"/api/suggest", `{"mood":"funny","time":"2h","company":"alone"}`)
	if res.StatusCode != 200 {
		t.Fatalf("suggest: %d", res.StatusCode)
	}
	var out suggest.Suggestion
	json.NewDecoder(res.Body).Decode(&out)
	if len(out.Picks) != 3 || out.Picks[0].Title.Title != "Fit" || out.Picks[1].Title.Title != "Meh" || out.Picks[2].Title.Title != "Kid" {
		t.Fatalf("picks %+v", out.Picks)
	}
	if out.Picks[0].Why == "" {
		t.Fatal("no reason given")
	}
	for _, q := range *asked {
		if strings.HasPrefix(q, "/discover/movie") && !strings.HasPrefix(q, "/discover/movie?te&") {
			t.Fatalf("asked without the profile language: %s", q)
		}
	}

	res = do(t, c, "GET", srv.URL+"/api/suggest", "")
	var history []suggest.Suggestion
	json.NewDecoder(res.Body).Decode(&history)
	if len(history) != 1 || history[0].Answers.Mood != "funny" || len(history[0].Picks) != 3 {
		t.Fatalf("history %+v", history)
	}
}

func TestSuggestRefusesBadAnswers(t *testing.T) {
	srv, c, _ := setup(t)
	if res := do(t, c, "POST", srv.URL+"/api/suggest", `{"mood":"angry","time":"1h"}`); res.StatusCode != 400 {
		t.Fatalf("bad mood: %d", res.StatusCode)
	}
	// Time is no longer read, so an odd one is not an error.
	if res := do(t, c, "POST", srv.URL+"/api/suggest", `{"mood":"funny","time":"all night"}`); res.StatusCode != 200 {
		t.Fatalf("stray time: %d", res.StatusCode)
	}
}

func TestMoodBrowsingSkipsWhatWasWatched(t *testing.T) {
	srv, c, _ := setup(t)
	do(t, c, "PUT", srv.URL+"/api/profile", `{"languages":["te"],"genres":[18],"kinds":["movie"],"moods":[],"time_per_day":"1h"}`)
	do(t, c, "PUT", srv.URL+"/api/watchlist/movie/1/watched", `{"watched":true}`)
	res := do(t, c, "GET", srv.URL+"/api/mood/funny", "")
	if res.StatusCode != 200 {
		t.Fatalf("mood: %d", res.StatusCode)
	}
	var page struct {
		Results []struct {
			ID int `json:"id"`
		} `json:"results"`
	}
	json.NewDecoder(res.Body).Decode(&page)
	if len(page.Results) != 4 || page.Results[0].ID == 1 || page.Results[1].ID == 1 || page.Results[2].ID == 1 {
		t.Fatalf("results %+v", page.Results)
	}
	if res := do(t, c, "GET", srv.URL+"/api/mood/angry", ""); res.StatusCode != 404 {
		t.Fatalf("unknown mood: %d", res.StatusCode)
	}
	if res := do(t, &http.Client{}, "GET", srv.URL+"/api/mood/funny", ""); res.StatusCode != 200 {
		t.Fatalf("signed out: %d", res.StatusCode)
	}
}

// The mood list is one list, shared by the profile and the browse.
func TestMoodsAreOneList(t *testing.T) {
	if strings.Join(suggest.Moods, ",") != strings.Join(profile.Moods, ",") {
		t.Fatalf("suggest %v\nprofile %v", suggest.Moods, profile.Moods)
	}
	if len(suggest.Moods) < 12 {
		t.Fatalf("only %d moods", len(suggest.Moods))
	}
	for _, m := range suggest.Moods {
		if len(suggest.MoodGenres[m]) == 0 {
			t.Errorf("mood %q has no genres", m)
		}
	}
}

// A mood with keywords asks for them first; when nothing is tagged that
// way, the genres alone answer rather than an empty page.
func TestMoodKeywordsFallBackToGenres(t *testing.T) {
	srv, c, asked := setup(t)
	res := do(t, c, "GET", srv.URL+"/api/mood/inspiring?kind=movie", "")
	if res.StatusCode != 200 {
		t.Fatalf("status %d", res.StatusCode)
	}
	var page struct {
		Results []struct{ ID int } `json:"results"`
	}
	json.NewDecoder(res.Body).Decode(&page)
	res.Body.Close()
	if len(page.Results) != 5 {
		t.Fatalf("results %+v", page.Results)
	}
	withKeywords, without := false, false
	for _, q := range *asked {
		if strings.HasPrefix(q, "/discover/movie?") {
			if strings.Contains(q, "&901") {
				withKeywords = true
			} else if withKeywords {
				without = true
			}
		}
	}
	if !withKeywords || !without {
		t.Fatalf("asked %v", *asked)
	}
}

// A minimum rating from the slider reaches the catalogue query, and
// drops picks the fake returns below it.
func TestSuggestHonoursAMinimumRating(t *testing.T) {
	srv, c, asked := setup(t)
	do(t, c, "PUT", srv.URL+"/api/profile", `{"languages":["te"],"genres":[18],"kinds":["movie"],"moods":[],"time_per_day":"1h"}`)
	res := do(t, c, "POST", srv.URL+"/api/suggest", `{"mood":"funny","time":"2h","company":"alone","min_rating":7.5}`)
	if res.StatusCode != 200 {
		t.Fatalf("suggest: %d", res.StatusCode)
	}
	var out suggest.Suggestion
	json.NewDecoder(res.Body).Decode(&out)
	res.Body.Close()
	for _, p := range out.Picks {
		if p.VoteAverage < 7.5 {
			t.Fatalf("pick below the floor: %+v", p.Title)
		}
	}
	found := false
	for _, q := range *asked {
		if strings.HasPrefix(q, "/discover/movie?") && strings.HasSuffix(q, "&7.5") {
			found = true
		}
	}
	if !found {
		t.Fatalf("asked %v", *asked)
	}
}

// No fitting title is an empty list, never null: the page reads its length.
func TestSuggestWithNothingFittingIsAnEmptyList(t *testing.T) {
	srv, c, _ := setup(t)
	do(t, c, "PUT", srv.URL+"/api/profile", `{"languages":["te"],"genres":[18],"kinds":["movie"],"moods":[],"time_per_day":"1h"}`)
	res := do(t, c, "POST", srv.URL+"/api/suggest", `{"mood":"funny","time":"2h","company":"alone","min_rating":9.5}`)
	if res.StatusCode != 200 {
		t.Fatalf("suggest: %d", res.StatusCode)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), `"picks":[]`) {
		t.Fatalf("body %s", body)
	}
}

// Kids mode is applied to the candidates, not to the three picks: the one
// title certified for children ranks fourth and still comes through.
func TestSuggestInKidsModePicksFromWhatIsAllowed(t *testing.T) {
	srv, c, _ := setup(t)
	do(t, c, "PUT", srv.URL+"/api/profile", `{"languages":["te"],"genres":[18],"kinds":["movie"],"moods":[],"time_per_day":"1h"}`)
	u, _ := url.Parse(srv.URL)
	c.Jar.SetCookies(u, []*http.Cookie{{Name: "cs_safe", Value: "kids"}})
	res := do(t, c, "POST", srv.URL+"/api/suggest", `{"mood":"funny","time":"2h","company":"alone"}`)
	if res.StatusCode != 200 {
		t.Fatalf("suggest: %d", res.StatusCode)
	}
	var out suggest.Suggestion
	json.NewDecoder(res.Body).Decode(&out)
	res.Body.Close()
	if len(out.Picks) != 1 || out.Picks[0].Title.Title != "Kid" {
		t.Fatalf("picks %+v", out.Picks)
	}
}

// Asking again with the same answers gives titles not suggested just now;
// once everything has been offered, the best come round again.
func TestAskingAgainRotatesThePicks(t *testing.T) {
	srv, c, _ := setup(t)
	do(t, c, "PUT", srv.URL+"/api/profile", `{"languages":["te"],"genres":[18],"kinds":["movie"],"moods":[],"time_per_day":"1h"}`)
	names := func() []string {
		res := do(t, c, "POST", srv.URL+"/api/suggest", `{"mood":"funny","time":"2h","company":"alone"}`)
		var out suggest.Suggestion
		json.NewDecoder(res.Body).Decode(&out)
		res.Body.Close()
		var ns []string
		for _, p := range out.Picks {
			ns = append(ns, p.Title.Title)
		}
		return ns
	}
	first, second, third := names(), names(), names()
	if strings.Join(first, ",") != "Fit,Seen,Meh" || strings.Join(second, ",") != "Kid" || strings.Join(third, ",") != "Fit,Seen,Meh" {
		t.Fatalf("first %v second %v third %v", first, second, third)
	}
}

// A score under five with votes behind it is a joke vote or a dud; Tonight
// never offers one, however well it fits.
func TestSuggestSkipsJunkScores(t *testing.T) {
	srv, c, _ := setup(t)
	do(t, c, "PUT", srv.URL+"/api/profile", `{"languages":["te"],"genres":[18,35],"kinds":["movie"],"moods":[],"time_per_day":"1h"}`)
	for _, id := range []string{"1", "2", "3"} {
		do(t, c, "PUT", srv.URL+"/api/watchlist/movie/"+id+"/watched", `{"watched":true}`)
	}
	res := do(t, c, "POST", srv.URL+"/api/suggest", `{"mood":"funny","time":"2h","company":"alone"}`)
	var out suggest.Suggestion
	json.NewDecoder(res.Body).Decode(&out)
	res.Body.Close()
	if len(out.Picks) != 1 || out.Picks[0].Title.Title != "Kid" {
		t.Fatalf("picks %+v", out.Picks)
	}
}

// Time is no longer asked: an ask without it is fine and looks at both
// movies and series, with the profile's kinds still narrowing it.
func TestSuggestNeedsNoTime(t *testing.T) {
	srv, c, asked := setup(t)
	do(t, c, "PUT", srv.URL+"/api/profile", `{"languages":["te"],"genres":[18],"kinds":["movie","tv"],"moods":[],"time_per_day":"1h"}`)
	res := do(t, c, "POST", srv.URL+"/api/suggest", `{"mood":"funny","company":"alone"}`)
	if res.StatusCode != 200 {
		t.Fatalf("suggest without time: %d", res.StatusCode)
	}
	res.Body.Close()
	movie, tv := false, false
	for _, q := range *asked {
		movie = movie || strings.HasPrefix(q, "/discover/movie?")
		tv = tv || strings.HasPrefix(q, "/discover/tv?")
	}
	if !movie || !tv {
		t.Fatalf("asked %v", *asked)
	}
}

// Kids mode has no scary, dark or weird: the questions leave them out,
// the mood page refuses them, and an ask for one is a bad answer.
func TestKidsModeHidesGrownUpMoods(t *testing.T) {
	srv, c, _ := setup(t)
	u, _ := url.Parse(srv.URL)
	c.Jar.SetCookies(u, []*http.Cookie{{Name: "cs_safe", Value: "kids"}})
	res := do(t, c, "GET", srv.URL+"/api/suggest/questions", "")
	var q struct {
		Moods   []string `json:"moods"`
		Company []string `json:"company"`
	}
	json.NewDecoder(res.Body).Decode(&q)
	res.Body.Close()
	for _, m := range q.Moods {
		if m == "scary" || m == "dark" || m == "weird" {
			t.Fatalf("kids questions offer %q: %v", m, q.Moods)
		}
	}
	if strings.Join(q.Company, ",") != "alone,family,friends" {
		t.Fatalf("kids company: %v", q.Company)
	}
	if len(q.Moods) < 10 {
		t.Fatalf("too few moods left: %v", q.Moods)
	}
	if res := do(t, c, "GET", srv.URL+"/api/mood/scary", ""); res.StatusCode != 404 {
		t.Fatalf("scary in kids mode: %d", res.StatusCode)
	}
	if res := do(t, c, "POST", srv.URL+"/api/suggest", `{"mood":"dark","company":"family"}`); res.StatusCode != 400 {
		t.Fatalf("dark ask in kids mode: %d", res.StatusCode)
	}
	if res := do(t, c, "GET", srv.URL+"/api/mood/funny", ""); res.StatusCode != 200 {
		t.Fatalf("funny in kids mode: %d", res.StatusCode)
	}
}
