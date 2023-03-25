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
			w.Write([]byte(`{"id":5,"title":"Film","original_language":"te","genres":[{"id":28,"name":"Action"}]}`))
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
