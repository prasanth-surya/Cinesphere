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
	pool.Exec(context.Background(), `delete from titles where tmdb_id in (9301, 9302, 9303, 9304, 9305, 9306)`)
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/discover/movie":
			if r.URL.Query().Get("page") == "2" {
				w.Write([]byte(`{"page":2,"total_pages":2,"total_results":6,"results":[{"id":9306,"title":"Second Page","genre_ids":[]}]}`))
				return
			}
			w.Write([]byte(`{"page":1,"total_pages":2,"total_results":6,"results":[
			  {"id":9301,"title":"Grown Up","genre_ids":[]},
			  {"id":9302,"title":"For Everyone","genre_ids":[]},
			  {"id":9303,"title":"Unrated","genre_ids":[]},
			  {"id":9304,"title":"Flagged","genre_ids":[],"adult":true},
			  {"id":9305,"title":"For Kids","genre_ids":[]}]}`))
		case "/movie/9301/release_dates":
			calls++
			w.Write([]byte(`{"results":[{"iso_3166_1":"US","release_dates":[{"certification":"R"}]},{"iso_3166_1":"IN","release_dates":[{"certification":""},{"certification":"A"}]}]}`))
		case "/movie/9302/release_dates":
			calls++
			w.Write([]byte(`{"results":[{"iso_3166_1":"IN","release_dates":[{"certification":"UA"}]}]}`))
		case "/movie/9303/release_dates":
			calls++
			w.Write([]byte(`{"results":[]}`))
		case "/movie/9305/release_dates", "/movie/9306/release_dates":
			calls++
			w.Write([]byte(`{"results":[{"iso_3166_1":"IN","release_dates":[{"certification":"U"}]}]}`))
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

	titles := func(mode string) ([]string, int) {
		req, _ := http.NewRequest("GET", srv.URL+"/api/catalog/movie", nil)
		if mode != "" {
			req.AddCookie(&http.Cookie{Name: "cs_safe", Value: mode})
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
		return names, page.TotalPages
	}
	if got, pages := titles(""); len(got) != 5 || pages != 2 {
		t.Fatalf("without safe mode: %v (%d pages)", got, pages)
	}
	// Safe mode reads two TMDB pages for one of ours, so the page stays full.
	got, pages := titles("1")
	want := []string{"For Everyone", "Unrated", "For Kids", "Second Page"}
	if len(got) != len(want) || pages != 1 {
		t.Fatalf("safe mode: %v (%d pages)", got, pages)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("safe mode: %v, want %v", got, want)
		}
	}
	if calls != 5 {
		t.Fatalf("certificate calls: %d", calls)
	}
	titles("1")
	if calls != 5 {
		t.Fatalf("certificates should be cached, calls: %d", calls)
	}
	// Kids mode keeps only what is certified for children; unrated goes too.
	if got, _ := titles("kids"); len(got) != 2 || got[0] != "For Kids" || got[1] != "Second Page" {
		t.Fatalf("kids mode: %v", got)
	}
}
