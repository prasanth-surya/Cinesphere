package stats_test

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
	"github.com/prasanth-surya/Cinesphere/api/internal/stats"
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
	pool.Exec(ctx, `delete from users where email = 'st@example.com'`)
	pool.Exec(ctx, `insert into genres (kind, id, name) values ('movie', 18, 'Drama'), ('movie', 53, 'Thriller'), ('tv', 18, 'Drama') on conflict do nothing`)
	pool.Exec(ctx, `insert into languages (code, english_name, name) values ('te', 'Telugu', 'తెలుగు'), ('en', 'English', 'English') on conflict do nothing`)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/movie/8101":
			w.Write([]byte(`{"id":8101,"title":"Old","release_date":"1994-03-01","original_language":"te","genres":[{"id":18,"name":"Drama"},{"id":53,"name":"Thriller"}]}`))
		case "/movie/8102":
			w.Write([]byte(`{"id":8102,"title":"New","release_date":"2021-03-01","original_language":"en","genres":[{"id":18,"name":"Drama"}]}`))
		case "/tv/8103":
			w.Write([]byte(`{"id":8103,"name":"Show","first_air_date":"2019-01-01","original_language":"te","genres":[{"id":18,"name":"Drama"}]}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"status_message":"nope"}`))
		}
	}))
	a := auth.New(pool)
	c := catalog.New(pool, tmdb.New("k").WithBase(upstream.URL))
	mux := http.NewServeMux()
	a.Routes(mux, false)
	diary.New(pool, a, c).Routes(mux)
	stats.New(pool, a, c).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); upstream.Close(); pool.Close() })
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar}
	hc.Post(srv.URL+"/api/auth/register", "application/json", strings.NewReader(`{"email":"st@example.com","name":"S","password":"long-enough"}`))
	return srv, hc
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

func TestSummaryAddsUpTheDiary(t *testing.T) {
	srv, c := setup(t)
	do(t, c, "POST", srv.URL+"/api/diary", `{"kind":"movie","tmdb_id":8101,"watched_on":"2024-01-05"}`)
	do(t, c, "POST", srv.URL+"/api/diary", `{"kind":"movie","tmdb_id":8101,"watched_on":"2024-02-05"}`)
	do(t, c, "POST", srv.URL+"/api/diary", `{"kind":"movie","tmdb_id":8102,"watched_on":"2023-12-25"}`)
	do(t, c, "POST", srv.URL+"/api/diary", `{"kind":"tv","tmdb_id":8103,"watched_on":"2024-03-01"}`)
	do(t, c, "PUT", srv.URL+"/api/reviews/movie/8101", `{"stars":5,"review":"","spoilers":false,"public":false}`)
	do(t, c, "PUT", srv.URL+"/api/reviews/movie/8102", `{"stars":3,"review":"","spoilers":false,"public":false}`)
	do(t, c, "PUT", srv.URL+"/api/shows/8103/episodes", `{"episodes":[[1,1],[1,2]],"watched":true}`)

	var s stats.Summary
	res := do(t, c, "GET", srv.URL+"/api/stats", "")
	if res.StatusCode != 200 {
		t.Fatalf("stats: %d", res.StatusCode)
	}
	json.NewDecoder(res.Body).Decode(&s)
	if s.Movies != 3 || s.Shows != 1 || s.Rewatches != 1 || s.Episodes != 2 || s.Ratings != 2 || s.AverageStars != 4 {
		t.Fatalf("totals %+v", s)
	}
	if len(s.Genres) == 0 || s.Genres[0].Name != "Drama" || s.Genres[0].Count != 4 {
		t.Fatalf("genres %+v", s.Genres)
	}
	if len(s.Languages) != 2 || s.Languages[0].Name != "Telugu" || s.Languages[0].Count != 3 {
		t.Fatalf("languages %+v", s.Languages)
	}
	if len(s.Decades) != 3 || s.Decades[0].Key != "1990s" {
		t.Fatalf("decades %+v", s.Decades)
	}
	if len(s.HighestRated) != 2 || s.HighestRated[0].Stars != 5 || s.HighestRated[0].Title.Title != "Old" {
		t.Fatalf("highest %+v", s.HighestRated)
	}
	if s.FirstWatched != "2023-12-25" {
		t.Fatalf("first %q", s.FirstWatched)
	}

	res = do(t, c, "GET", srv.URL+"/api/stats?year=2024", "")
	json.NewDecoder(res.Body).Decode(&s)
	if s.Movies != 2 || s.Shows != 1 || s.DiaryEntries != 3 {
		t.Fatalf("2024 %+v", s)
	}
	if len(s.HighestRated) != 1 || s.HighestRated[0].Title.Title != "Old" {
		t.Fatalf("2024 highest rated should be what was watched in 2024: %+v", s.HighestRated)
	}
}
