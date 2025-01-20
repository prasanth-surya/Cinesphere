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
	pool.Exec(context.Background(), `delete from titles where tmdb_id in (9301, 9302, 9303, 9304, 9305)`)
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/discover/movie":
			w.Write([]byte(`{"page":1,"total_pages":1,"total_results":4,"results":[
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
		case "/movie/9305/release_dates":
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

	type row struct {
		Title, Cert string
		Hidden      bool
	}
	titles := func(mode string) []row {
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
		var out []row
		for _, r := range page.Results {
			out = append(out, row{r.Title, r.Certification, r.Hidden})
		}
		return out
	}
	plain := titles("")
	if len(plain) != 5 || plain[0].Hidden || plain[0].Title != "Grown Up" {
		t.Fatalf("without safe mode: %v", plain)
	}
	// Safe mode keeps every slot; the adult ones are blanked and say why.
	safe := titles("1")
	want := []row{{"", "A", true}, {"For Everyone", "", false}, {"Unrated", "", false}, {"", "", true}, {"For Kids", "", false}}
	if len(safe) != 5 {
		t.Fatalf("safe mode: %v", safe)
	}
	for i := range want {
		if safe[i] != want[i] {
			t.Fatalf("safe mode slot %d: %+v, want %+v", i, safe[i], want[i])
		}
	}
	if calls != 4 {
		t.Fatalf("certificate calls: %d", calls)
	}
	titles("1")
	if calls != 4 {
		t.Fatalf("certificates should be cached, calls: %d", calls)
	}
	// Kids mode keeps only what is certified for children; unrated goes too.
	kids := titles("kids")
	shown := 0
	for _, r := range kids {
		if !r.Hidden {
			shown++
			if r.Title != "For Kids" {
				t.Fatalf("kids mode showed %+v", r)
			}
		}
	}
	if len(kids) != 5 || shown != 1 {
		t.Fatalf("kids mode: %v", kids)
	}
}
