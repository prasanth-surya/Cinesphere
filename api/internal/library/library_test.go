package library_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/library"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

func setup(t *testing.T) (*httptest.Server, *http.Client) {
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
	pool.Exec(ctx, `delete from users where email = 'l@example.com'`)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/movie/7":
			w.Write([]byte(`{"id":7,"title":"Soon","poster_path":"/x.jpg","genres":[],"release_date":"2099-01-01"}`))
		case "/movie/5":
			w.Write([]byte(`{"id":5,"title":"Film","genres":[]}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"status_message":"nope"}`))
		}
	}))
	a := auth.New(pool)
	c := catalog.New(pool, tmdb.New("k").WithBase(upstream.URL))
	mux := http.NewServeMux()
	a.Routes(mux, false)
	library.New(pool, a, c).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); upstream.Close(); pool.Close() })
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	res, err := client.Post(srv.URL+"/api/auth/register", "application/json", strings.NewReader(`{"email":"l@example.com","name":"L","password":"long-enough"}`))
	if err != nil || res.StatusCode != 201 {
		t.Fatalf("register: %v", err)
	}
	return srv, client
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

func TestWatchlist(t *testing.T) {
	srv, c := setup(t)
	if res := do(t, c, "PUT", srv.URL+"/api/watchlist/movie/5", ""); res.StatusCode != 204 {
		t.Fatalf("add: %d", res.StatusCode)
	}
	if res := do(t, c, "PUT", srv.URL+"/api/watchlist/movie/5", ""); res.StatusCode != 204 {
		t.Fatalf("add twice: %d", res.StatusCode)
	}
	if res := do(t, c, "PUT", srv.URL+"/api/watchlist/movie/999", ""); res.StatusCode != 404 {
		t.Fatalf("add unknown: %d", res.StatusCode)
	}
	var list []library.Entry
	res := do(t, c, "GET", srv.URL+"/api/watchlist", "")
	json.NewDecoder(res.Body).Decode(&list)
	if len(list) != 1 || list[0].Title.Title != "Film" || list[0].WatchedAt != nil {
		t.Fatalf("list %+v", list)
	}
	do(t, c, "PUT", srv.URL+"/api/watchlist/movie/5/watched", `{"watched":true}`)
	res = do(t, c, "GET", srv.URL+"/api/watchlist", "")
	json.NewDecoder(res.Body).Decode(&list)
	if list[0].WatchedAt == nil {
		t.Fatal("not marked watched")
	}
	do(t, c, "DELETE", srv.URL+"/api/watchlist/movie/5", "")
	res = do(t, c, "GET", srv.URL+"/api/watchlist", "")
	json.NewDecoder(res.Body).Decode(&list)
	if len(list) != 0 {
		t.Fatalf("after remove %+v", list)
	}
}

func TestRatings(t *testing.T) {
	srv, c := setup(t)
	if res := do(t, c, "PUT", srv.URL+"/api/ratings/movie/5", `{"stars":6}`); res.StatusCode != 400 {
		t.Fatalf("six stars: %d", res.StatusCode)
	}
	res := do(t, c, "PUT", srv.URL+"/api/ratings/movie/5", `{"stars":4,"note":"good"}`)
	if res.StatusCode != 200 {
		t.Fatalf("rate: %d", res.StatusCode)
	}
	do(t, c, "PUT", srv.URL+"/api/ratings/movie/5", `{"stars":2}`)
	var list []library.Rating
	res = do(t, c, "GET", srv.URL+"/api/ratings", "")
	json.NewDecoder(res.Body).Decode(&list)
	if len(list) != 1 || list[0].Stars != 2 {
		t.Fatalf("ratings %+v", list)
	}
	do(t, c, "DELETE", srv.URL+"/api/ratings/movie/5", "")
	res = do(t, c, "GET", srv.URL+"/api/ratings", "")
	json.NewDecoder(res.Body).Decode(&list)
	if len(list) != 0 {
		t.Fatalf("after unrate %+v", list)
	}
}

// An unreleased title can wait on the watchlist but cannot be rated or watched.
func TestUnreleasedTitlesCannotBeRatedOrWatched(t *testing.T) {
	srv, c := setup(t)
	if res := do(t, c, "PUT", srv.URL+"/api/watchlist/movie/7", ""); res.StatusCode != 204 {
		t.Fatalf("add: %d", res.StatusCode)
	}
	if res := do(t, c, "PUT", srv.URL+"/api/watchlist/movie/7/watched", `{"watched":true}`); res.StatusCode != 409 {
		t.Fatalf("watched: %d", res.StatusCode)
	}
	if res := do(t, c, "PUT", srv.URL+"/api/ratings/movie/7", `{"stars":5,"note":""}`); res.StatusCode != 409 {
		t.Fatalf("rate: %d", res.StatusCode)
	}
}
