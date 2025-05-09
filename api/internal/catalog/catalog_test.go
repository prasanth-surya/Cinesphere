package catalog_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

// A stand-in for TMDB that counts how often each path is asked.
func fakeTMDB(t *testing.T, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/genre/movie/list", "/genre/tv/list":
			w.Write([]byte(`{"genres":[{"id":28,"name":"Action"},{"id":18,"name":"Drama"}]}`))
		case "/configuration/languages":
			w.Write([]byte(`[{"iso_639_1":"te","english_name":"Telugu","name":"తెలుగు"},{"iso_639_1":"xx","english_name":"No Language","name":""}]`))
		case "/discover/movie":
			w.Write([]byte(`{"page":1,"total_pages":1,"total_results":1,"results":[{"id":5,"title":"Film","original_language":"te","genre_ids":[28]}]}`))
		case "/movie/5":
			if r.URL.Query().Get("append_to_response") != "" {
				w.Write([]byte(`{"id":5,"title":"Film","runtime":100,"credits":{"cast":[{"id":1,"name":"Ana","character":"Lead"}]},"recommendations":{"results":[{"id":6,"title":"Next"}]}}`))
				return
			}
			w.Write([]byte(`{"id":5,"title":"Film","original_language":"te","genres":[{"id":28,"name":"Action"}]}`))
		case "/movie/5/release_dates":
			w.Write([]byte(`{"results":[{"iso_3166_1":"US","release_dates":[{"certification":"PG"}]}]}`))
		case "/search/movie":
			w.Write([]byte(`{"page":1,"total_pages":0,"total_results":0,"results":[]}`))
		case "/search/person":
			w.Write([]byte(`{"results":[{"id":1,"name":"Someone","known_for_department":"Acting"}]}`))
		case "/person/1":
			w.Write([]byte(`{"id":1,"name":"Someone","combined_credits":{"cast":[{"id":5,"title":"Film","media_type":"movie","vote_count":100}],"crew":[]}}`))
		case "/tv/7/season/2":
			w.Write([]byte(`{"episodes":[{"episode_number":1,"name":"Pilot"}]}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"status_message":"The resource you requested could not be found."}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func setup(t *testing.T) (*httptest.Server, *atomic.Int32) {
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
	if _, err := pool.Exec(ctx, `truncate genres, languages, titles`); err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	upstream := fakeTMDB(t, &hits)
	mux := http.NewServeMux()
	catalog.New(pool, tmdb.New("k").WithBase(upstream.URL)).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); pool.Close() })
	return srv, &hits
}

func get(t *testing.T, url string, out any) int {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		json.NewDecoder(res.Body).Decode(out)
	}
	return res.StatusCode
}

func TestGenresAndLanguagesAreFetchedOnce(t *testing.T) {
	srv, hits := setup(t)
	var genres map[string][]tmdb.Genre
	get(t, srv.URL+"/api/catalog/genres", &genres)
	get(t, srv.URL+"/api/catalog/genres", &genres)
	if len(genres["movie"]) != 2 || len(genres["tv"]) != 2 {
		t.Fatalf("genres %v", genres)
	}
	var langs []tmdb.Language
	get(t, srv.URL+"/api/catalog/languages", &langs)
	get(t, srv.URL+"/api/catalog/languages", &langs)
	if len(langs) != 1 || langs[0].EnglishName != "Telugu" {
		t.Fatalf("languages %v", langs)
	}
	if hits.Load() != 3 {
		t.Fatalf("upstream asked %d times, want 3", hits.Load())
	}
}

func TestBrowseCachesTitles(t *testing.T) {
	srv, hits := setup(t)
	var page tmdb.Page
	if code := get(t, srv.URL+"/api/catalog/movie?genres=28&language=te&sort=popular", &page); code != 200 {
		t.Fatalf("browse: %d", code)
	}
	if len(page.Results) != 1 || page.Results[0].Kind != "movie" {
		t.Fatalf("page %+v", page)
	}
	var title tmdb.Title
	get(t, srv.URL+"/api/catalog/movie/5", &title)
	if title.Title != "Film" || hits.Load() != 1 {
		t.Fatalf("title %+v after %d upstream calls", title, hits.Load())
	}
}

func TestRefusals(t *testing.T) {
	srv, _ := setup(t)
	if code := get(t, srv.URL+"/api/catalog/book", nil); code != 404 {
		t.Errorf("unknown kind: %d", code)
	}
	if code := get(t, srv.URL+"/api/catalog/movie?sort=weird", nil); code != 400 {
		t.Errorf("bad sort: %d", code)
	}
	if code := get(t, srv.URL+"/api/catalog/movie/search", nil); code != 400 {
		t.Errorf("empty search: %d", code)
	}
	if code := get(t, srv.URL+"/api/catalog/movie/999", nil); code != 404 {
		t.Errorf("missing title: %d", code)
	}
}

func TestExtrasAndEpisodes(t *testing.T) {
	srv, hits := setup(t)
	var e tmdb.Extras
	if code := get(t, srv.URL+"/api/catalog/movie/5/extras", &e); code != 200 {
		t.Fatalf("extras: %d", code)
	}
	if e.Runtime != 100 || len(e.Cast) != 1 || len(e.Similar) != 1 {
		t.Fatalf("extras %+v", e)
	}
	// The details carry no certificate, so it is looked up once (and kept).
	get(t, srv.URL+"/api/catalog/movie/5/extras", &e)
	if hits.Load() != 2 || e.Certification != "PG" {
		t.Fatalf("extras asked upstream %d times, certificate %q", hits.Load(), e.Certification)
	}
	var title tmdb.Title
	get(t, srv.URL+"/api/catalog/movie/6", &title)
	if title.Title != "Next" || hits.Load() != 2 {
		t.Fatalf("similar title not cached: %+v after %d calls", title, hits.Load())
	}
	var eps []tmdb.Episode
	if code := get(t, srv.URL+"/api/catalog/tv/7/season/2", &eps); code != 200 || len(eps) != 1 || eps[0].Name != "Pilot" {
		t.Fatalf("season: %d %+v", code, eps)
	}
	if code := get(t, srv.URL+"/api/catalog/tv/7/season/0", nil); code != 404 {
		t.Fatalf("season 0: %d", code)
	}
}

func TestPeopleRoutesDoNotClashWithKinds(t *testing.T) {
	srv, _ := setup(t)
	var people []tmdb.PersonHit
	if code := get(t, srv.URL+"/api/people/search?q=some", &people); code != 200 || len(people) != 1 {
		t.Fatalf("people search: %d %+v", code, people)
	}
	var person tmdb.PersonDetails
	if code := get(t, srv.URL+"/api/people/1", &person); code != 200 || len(person.Cast) != 1 {
		t.Fatalf("person: %d %+v", code, person)
	}
	if code := get(t, srv.URL+"/api/catalog/movie/search?q=x", nil); code != 200 {
		t.Fatalf("title search still works: %d", code)
	}
}

// Keyword ids are looked up once per word and kept for the process.
func TestKeywordIDsAreLookedUpOnce(t *testing.T) {
	var hits atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/search/keyword" {
			w.WriteHeader(404)
			return
		}
		w.Write([]byte(`{"results":[{"id":11,"name":"` + r.URL.Query().Get("query") + `"},{"id":12,"name":"` + r.URL.Query().Get("query") + ` story"}]}`))
	}))
	t.Cleanup(upstream.Close)
	c := catalog.New(nil, tmdb.New("k").WithBase(upstream.URL))
	ctx := context.Background()
	first := c.KeywordIDs(ctx, "heist", "underdog")
	second := c.KeywordIDs(ctx, "underdog", "heist")
	if len(first) != 2 || len(second) != 2 || hits.Load() != 2 {
		t.Fatalf("first %v second %v hits %d", first, second, hits.Load())
	}
}

// The bar's menus open TMDB's ready lists: now playing, upcoming, top rated
// and so on, each the right one for its kind.
func TestReadyListsComeFromTMDB(t *testing.T) {
	var asked []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path+"?region="+r.URL.Query().Get("region")+"&page="+r.URL.Query().Get("page"))
		switch r.URL.Path {
		case "/movie/now_playing", "/tv/airing_today", "/movie/top_rated":
			w.Write([]byte(`{"page":1,"total_pages":2,"total_results":40,"results":[{"id":9601,"title":"Out now","name":"Out now","genre_ids":[]}]}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"status_message":"nope"}`))
		}
	}))
	t.Cleanup(upstream.Close)
	c := catalog.New(nil, tmdb.New("k").WithBase(upstream.URL))
	mux := http.NewServeMux()
	c.Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	get := func(path string) (int, tmdb.Page) {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var p tmdb.Page
		json.NewDecoder(res.Body).Decode(&p)
		return res.StatusCode, p
	}
	status, page := get("/api/lists/movie/now_playing?page=2")
	if status != 200 || len(page.Results) != 1 || page.Results[0].Title != "Out now" || page.Results[0].Kind != "movie" {
		t.Fatalf("now playing: %d %+v", status, page)
	}
	if len(asked) == 0 || asked[len(asked)-1] != "/movie/now_playing?region=IN&page=2" {
		t.Fatalf("asked %v", asked)
	}
	if status, _ := get("/api/lists/tv/airing_today"); status != 200 {
		t.Fatalf("airing today on tv: %d", status)
	}
	if status, _ := get("/api/lists/movie/airing_today"); status != 404 {
		t.Fatalf("airing today is not a movie list: %d", status)
	}
	if status, _ := get("/api/lists/movie/best"); status != 404 {
		t.Fatalf("unknown list: %d", status)
	}
}

// Sorting by rating needs enough votes behind each score, or a 9.3 from a
// hundred people outranks the classics.
func TestRatingSortNeedsVotes(t *testing.T) {
	var floors []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		floors = append(floors, r.URL.Query().Get("vote_count.gte"))
		w.Write([]byte(`{"page":1,"total_pages":1,"total_results":0,"results":[]}`))
	}))
	t.Cleanup(upstream.Close)
	c := catalog.New(nil, tmdb.New("k").WithBase(upstream.URL))
	mux := http.NewServeMux()
	c.Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	for _, q := range []string{"sort=rating", "sort=popular", "sort=rating&reach=hidden"} {
		res, err := http.Get(srv.URL + "/api/catalog/movie?" + q)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
	}
	if len(floors) != 3 || floors[0] != "300" || floors[1] != "50" || floors[2] != "150" {
		t.Fatalf("vote floors %v", floors)
	}
}
