package diary_test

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
	"github.com/prasanth-surya/Cinesphere/api/internal/diary"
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
	pool.Exec(ctx, `delete from users where email = 'd@example.com'`)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/movie/7":
			w.Write([]byte(`{"id":7,"title":"Soon","poster_path":"/x.jpg","genres":[],"release_date":"2099-01-01"}`))
		case "/movie/5":
			w.Write([]byte(`{"id":5,"title":"Film","genres":[]}`))
		case "/movie/8":
			w.Write([]byte(`{"id":8,"title":"Someday","poster_path":"/x.jpg","genres":[],"release_date":"","status":"Post Production"}`))
		case "/tv/7":
			w.Write([]byte(`{"id":7,"name":"Show","genres":[]}`))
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
	diary.New(pool, a, c).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); upstream.Close(); pool.Close() })
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	client.Post(srv.URL+"/api/auth/register", "application/json", strings.NewReader(`{"email":"d@example.com","name":"D","password":"long-enough"}`))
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

func TestDiaryAllowsRewatchesAndMarksTheShelf(t *testing.T) {
	srv, c := setup(t)
	if res := do(t, c, "POST", srv.URL+"/api/diary", `{"kind":"movie","tmdb_id":5,"watched_on":"2024-01-05","note":"first time"}`); res.StatusCode != 201 {
		t.Fatalf("log: %d", res.StatusCode)
	}
	if res := do(t, c, "POST", srv.URL+"/api/diary", `{"kind":"movie","tmdb_id":5,"watched_on":"2024-03-09"}`); res.StatusCode != 201 {
		t.Fatalf("rewatch: %d", res.StatusCode)
	}
	if res := do(t, c, "POST", srv.URL+"/api/diary", `{"kind":"movie","tmdb_id":5,"watched_on":"yesterday"}`); res.StatusCode != 400 {
		t.Fatalf("bad date: %d", res.StatusCode)
	}
	if res := do(t, c, "POST", srv.URL+"/api/diary", `{"kind":"movie","tmdb_id":999}`); res.StatusCode != 404 {
		t.Fatalf("unknown title: %d", res.StatusCode)
	}
	var entries []diary.Entry
	res := do(t, c, "GET", srv.URL+"/api/diary", "")
	json.NewDecoder(res.Body).Decode(&entries)
	if len(entries) != 2 || entries[0].WatchedOn != "2024-03-09" || entries[1].Note != "first time" || entries[0].Title.Title != "Film" {
		t.Fatalf("entries %+v", entries)
	}
	var list []library.Entry
	res = do(t, c, "GET", srv.URL+"/api/watchlist", "")
	json.NewDecoder(res.Body).Decode(&list)
	if len(list) != 1 || list[0].WatchedAt == nil {
		t.Fatalf("shelf %+v", list)
	}
	do(t, c, "PUT", srv.URL+"/api/diary/"+itoa(entries[1].ID), `{"note":"with Ana"}`)
	do(t, c, "DELETE", srv.URL+"/api/diary/"+itoa(entries[0].ID), "")
	res = do(t, c, "GET", srv.URL+"/api/diary?year=2024", "")
	json.NewDecoder(res.Body).Decode(&entries)
	if len(entries) != 1 || entries[0].Note != "with Ana" {
		t.Fatalf("after edits %+v", entries)
	}
}

func TestReviewSitsBesideTheRating(t *testing.T) {
	srv, c := setup(t)
	var none *diary.Review
	res := do(t, c, "GET", srv.URL+"/api/reviews/movie/5", "")
	json.NewDecoder(res.Body).Decode(&none)
	if none != nil {
		t.Fatalf("expected no review, got %+v", none)
	}
	res = do(t, c, "PUT", srv.URL+"/api/reviews/movie/5", `{"stars":4,"review":"Slow start, great end.","spoilers":true,"public":false}`)
	if res.StatusCode != 200 {
		t.Fatalf("review: %d", res.StatusCode)
	}
	var rv diary.Review
	res = do(t, c, "GET", srv.URL+"/api/reviews/movie/5", "")
	json.NewDecoder(res.Body).Decode(&rv)
	if rv.Stars != 4 || !rv.Spoilers || rv.Public || rv.Review == "" {
		t.Fatalf("read back %+v", rv)
	}
	var ratings []library.Rating
	res = do(t, c, "GET", srv.URL+"/api/ratings", "")
	json.NewDecoder(res.Body).Decode(&ratings)
	if len(ratings) != 1 || ratings[0].Stars != 4 {
		t.Fatalf("rating %+v", ratings)
	}
}

func TestShowProgress(t *testing.T) {
	srv, c := setup(t)
	if res := do(t, c, "PUT", srv.URL+"/api/shows/7/episodes", `{"episodes":[[1,1],[1,2],[1,3]],"watched":true}`); res.StatusCode != 204 {
		t.Fatalf("episodes: %d", res.StatusCode)
	}
	do(t, c, "PUT", srv.URL+"/api/shows/7/episodes", `{"episodes":[[1,3]],"watched":false}`)
	var p diary.Progress
	res := do(t, c, "GET", srv.URL+"/api/shows/7/progress", "")
	json.NewDecoder(res.Body).Decode(&p)
	if p.Status != "watching" || len(p.Watched) != 2 || p.Watched[1][1] != 2 {
		t.Fatalf("progress %+v", p)
	}
	if res := do(t, c, "PUT", srv.URL+"/api/shows/7/status", `{"status":"finished"}`); res.StatusCode != 400 {
		t.Fatalf("bad status: %d", res.StatusCode)
	}
	do(t, c, "PUT", srv.URL+"/api/shows/7/status", `{"status":"completed"}`)
	res = do(t, c, "GET", srv.URL+"/api/shows/7/progress", "")
	json.NewDecoder(res.Body).Decode(&p)
	if p.Status != "completed" || p.FinishedAt == nil {
		t.Fatalf("completed %+v", p)
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// Nobody has seen a title that is not out yet, so it takes no watch or review.
func TestUnreleasedTitlesCannotBeLoggedOrReviewed(t *testing.T) {
	srv, c := setup(t)
	res := do(t, c, "POST", srv.URL+"/api/diary", `{"kind":"movie","tmdb_id":7,"watched_on":"","note":""}`)
	if res.StatusCode != 409 {
		t.Fatalf("log: %d", res.StatusCode)
	}
	var e struct{ Error string }
	json.NewDecoder(res.Body).Decode(&e)
	res.Body.Close()
	if e.Error != "Soon is not out until 1 Jan 2099" {
		t.Fatalf("message: %q", e.Error)
	}
	res = do(t, c, "PUT", srv.URL+"/api/reviews/movie/7", `{"stars":4,"review":"Early.","spoilers":false,"public":true}`)
	if res.StatusCode != 409 {
		t.Fatalf("review: %d", res.StatusCode)
	}
	res.Body.Close()
	// No date at all, but TMDB says it is still being made.
	res = do(t, c, "POST", srv.URL+"/api/diary", `{"kind":"movie","tmdb_id":8,"watched_on":"","note":""}`)
	json.NewDecoder(res.Body).Decode(&e)
	res.Body.Close()
	if res.StatusCode != 409 || e.Error != "Someday is not out yet" {
		t.Fatalf("undated, in post production: %d %q", res.StatusCode, e.Error)
	}
}
