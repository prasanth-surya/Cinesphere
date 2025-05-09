package catalog_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

// Under safe mode the catalogue pages itself: TMDB's pages are walked in
// order, hidden titles dropped, and each page of ours is exactly twenty,
// with nothing lost between pages.
func TestSafeModePagesExactlyTwentyWithoutLosingTitles(t *testing.T) {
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
	pool.Exec(context.Background(), `delete from titles where tmdb_id between 9400 and 9499`)
	discoverCalls := 0
	// Three TMDB pages of twenty; odd ids are rated A, even ids UA.
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/discover/movie":
			discoverCalls++
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			if page < 1 {
				page = 1
			}
			if page > 3 {
				w.Write([]byte(`{"page":` + strconv.Itoa(page) + `,"total_pages":3,"total_results":60,"results":[]}`))
				return
			}
			out := `{"page":` + strconv.Itoa(page) + `,"total_pages":3,"total_results":60,"results":[`
			for i := 1; i <= 20; i++ {
				id := 9400 + (page-1)*20 + i
				if i > 1 {
					out += ","
				}
				out += fmt.Sprintf(`{"id":%d,"title":"T%d","genre_ids":[]}`, id, id)
			}
			w.Write([]byte(out + `]}`))
		case len(r.URL.Path) > 7 && r.URL.Path[len(r.URL.Path)-14:] == "/release_dates":
			id, _ := strconv.Atoi(r.URL.Path[7 : len(r.URL.Path)-14])
			cert := "UA"
			if id%2 == 1 {
				cert = "A"
			}
			w.Write([]byte(`{"results":[{"iso_3166_1":"IN","release_dates":[{"certification":"` + cert + `"}]}]}`))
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

	get := func(page int) tmdb.Page {
		req, _ := http.NewRequest("GET", srv.URL+"/api/catalog/movie?page="+strconv.Itoa(page), nil)
		req.AddCookie(&http.Cookie{Name: "cs_safe", Value: "1"})
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var p tmdb.Page
		json.NewDecoder(res.Body).Decode(&p)
		return p
	}
	ids := func(p tmdb.Page) []int {
		var out []int
		for _, r := range p.Results {
			out = append(out, r.ID)
		}
		return out
	}
	p1 := get(1)
	if len(p1.Results) != 20 || p1.Page != 1 {
		t.Fatalf("page 1: %d results, page %d", len(p1.Results), p1.Page)
	}
	// Twenty even ids from TMDB pages 1 and 2, in order.
	for i, id := range ids(p1) {
		if id != 9402+2*i {
			t.Fatalf("page 1 slot %d: %d", i, id)
		}
	}
	if p1.TotalPages != 2 || p1.TotalResults != 30 {
		t.Fatalf("page 1 says %d pages, %d results", p1.TotalPages, p1.TotalResults)
	}
	p2 := get(2)
	if len(p2.Results) != 10 || p2.Results[0].ID != 9442 || p2.Results[9].ID != 9460 {
		t.Fatalf("page 2: %v", ids(p2))
	}
	if p2.TotalPages != 2 {
		t.Fatalf("page 2 says %d pages", p2.TotalPages)
	}
	// The walk is remembered: asking again reads nothing new from TMDB.
	before := discoverCalls
	get(1)
	get(2)
	if discoverCalls != before {
		t.Fatalf("pages should be served from memory, %d more TMDB calls", discoverCalls-before)
	}
	if p3 := get(3); len(p3.Results) != 0 {
		t.Fatalf("page 3 should be empty: %v", ids(p3))
	}
}

// A title page's certificate goes through the same judgement as the
// lists: no certificate but telling keywords means adult.
func TestExtrasCertificateUsesKeywords(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	pool, err := db.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	pool.Exec(context.Background(), `delete from titles where tmdb_id = 9510`)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/movie/9510":
			w.Write([]byte(`{"id":9510,"title":"Unrated","genres":[],"release_dates":{"results":[]}}`))
		case "/movie/9510/release_dates":
			w.Write([]byte(`{"results":[]}`))
		case "/movie/9510/keywords":
			w.Write([]byte(`{"keywords":[{"id":1,"name":"softcore"}]}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"status_message":"nope"}`))
		}
	}))
	defer upstream.Close()
	c := catalog.New(pool, tmdb.New("k").WithBase(upstream.URL))
	pool.Exec(context.Background(), `insert into titles (kind, tmdb_id, title) values ('movie', 9510, 'Unrated') on conflict do nothing`)
	e, err := c.Extras(context.Background(), "movie", 9510)
	if err != nil || e.Certification != tmdb.AdultByKeyword {
		t.Fatalf("certification %q err %v", e.Certification, err)
	}
}
