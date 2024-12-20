package catalog_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

// Safe mode hides what is rated for adults and keeps the unrated.
func TestSafeModeHidesAdultRatedTitles(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	pool, err := db.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	pool.Exec(context.Background(), `delete from titles where tmdb_id in (9301, 9302, 9303, 9304)`)
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/discover/movie":
			w.Write([]byte(`{"page":1,"total_pages":1,"total_results":4,"results":[
			  {"id":9301,"title":"Grown Up","genre_ids":[]},
			  {"id":9302,"title":"For Everyone","genre_ids":[]},
			  {"id":9303,"title":"Unrated","genre_ids":[]},
			  {"id":9304,"title":"Flagged","genre_ids":[],"adult":true}]}`))
		case "/movie/9301/release_dates":
			calls++
			w.Write([]byte(`{"results":[{"iso_3166_1":"US","release_dates":[{"certification":"R"}]},{"iso_3166_1":"IN","release_dates":[{"certification":""},{"certification":"A"}]}]}`))
		case "/movie/9302/release_dates":
			calls++
			w.Write([]byte(`{"results":[{"iso_3166_1":"IN","release_dates":[{"certification":"UA"}]}]}`))
		case "/movie/9303/release_dates":
			calls++
			w.Write([]byte(`{"results":[]}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"status_message":"nope"}`))
		}
	}))
	defer upstream.Close()
	c := catalog.New(pool, tmdb.New("k").WithBase(upstream.URL))
	mux := http.NewServeMux()
	c.Routes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	titles := func(safe bool) []string {
		req, _ := http.NewRequest("GET", srv.URL+"/api/catalog/movie", nil)
		if safe {
			req.AddCookie(&http.Cookie{Name: "cs_safe", Value: "1"})
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var page tmdb.Page
		json.NewDecoder(res.Body).Decode(&page)
		var names []string
		for _, r := range page.Results {
			names = append(names, r.Title)
		}
		return names
	}
	if got := titles(false); len(got) != 4 {
		t.Fatalf("without safe mode: %v", got)
	}
	got := titles(true)
	if len(got) != 2 || got[0] != "For Everyone" || got[1] != "Unrated" {
		t.Fatalf("safe mode: %v", got)
	}
	if calls != 3 {
		t.Fatalf("certificate calls: %d", calls)
	}
	titles(true)
	if calls != 3 {
		t.Fatalf("certificates should be cached, calls: %d", calls)
	}
}
