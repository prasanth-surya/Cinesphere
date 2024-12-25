package home_test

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
	"github.com/prasanth-surya/Cinesphere/api/internal/feedback"
	"github.com/prasanth-surya/Cinesphere/api/internal/home"
	"github.com/prasanth-surya/Cinesphere/api/internal/library"
	"github.com/prasanth-surya/Cinesphere/api/internal/profile"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

func titles(prefix string, n int, lang string, genre int, votes int) string {
	parts := []string{}
	for i := 1; i <= n; i++ {
		parts = append(parts, `{"id":`+itoa(i)+`,"title":"`+prefix+itoa(i)+`","poster_path":"/p.jpg","backdrop_path":"/b.jpg","original_language":"`+lang+`","genre_ids":[`+itoa(genre)+`],"vote_average":7.5,"vote_count":`+itoa(votes)+`}`)
	}
	return `{"page":1,"total_pages":1,"total_results":` + itoa(n) + `,"results":[` + strings.Join(parts, ",") + `]}`
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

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
	pool.Exec(ctx, `delete from users where email = 'h@example.com'`)
	asked := []string{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		switch {
		case r.URL.Path == "/trending/all/week":
			w.Write([]byte(`{"page":1,"results":[{"id":101,"title":"T1","media_type":"movie","poster_path":"/p.jpg"},{"id":102,"name":"T2","media_type":"tv","poster_path":"/p.jpg"},{"id":103,"title":"T3","media_type":"movie","poster_path":"/p.jpg"},{"id":104,"title":"T4","media_type":"movie","poster_path":"/p.jpg","genre_ids":[27]},{"id":105,"title":"T5","media_type":"movie","poster_path":"/p.jpg"}]}`))
		case r.URL.Path == "/search/keyword":
			w.Write([]byte(`{"results":[{"id":9715,"name":"` + r.URL.Query().Get("query") + `"},{"id":1,"name":"other"}]}`))
		case r.URL.Path == "/discover/movie" && r.URL.Query().Get("with_keywords") != "":
			w.Write([]byte(titles("K", 5, "te", 18, 500)))
		case r.URL.Path == "/discover/movie":
			// Two dramas and two comedies, same votes, so only taste can order them.
			w.Write([]byte(`{"page":1,"results":[
			  {"id":11,"title":"Drama1","poster_path":"/p.jpg","backdrop_path":"/b.jpg","original_language":"te","genre_ids":[18],"vote_average":7,"vote_count":500},
			  {"id":12,"title":"Comedy1","poster_path":"/p.jpg","backdrop_path":"/b.jpg","original_language":"te","genre_ids":[35],"vote_average":7,"vote_count":500},
			  {"id":13,"title":"Drama2","poster_path":"/p.jpg","backdrop_path":"/b.jpg","original_language":"te","genre_ids":[18],"vote_average":7,"vote_count":500},
			  {"id":14,"title":"Comedy2","poster_path":"/p.jpg","backdrop_path":"/b.jpg","original_language":"te","genre_ids":[35],"vote_average":7,"vote_count":500},
			  {"id":15,"title":"Drama3","poster_path":"/p.jpg","backdrop_path":"/b.jpg","original_language":"te","genre_ids":[18],"vote_average":7,"vote_count":500},
			  {"id":16,"title":"Comedy3","poster_path":"/p.jpg","backdrop_path":"/b.jpg","original_language":"te","genre_ids":[35],"vote_average":7,"vote_count":500}]}`))
		case r.URL.Path == "/movie/9003":
			w.Write([]byte(`{"id":9003,"title":"Loved comedy","poster_path":"/p.jpg","genres":[{"id":35,"name":"Comedy"}]}`))
		case r.URL.Path == "/discover/tv":
			w.Write([]byte(titles("S", 5, "te", 18, 500)))
		case r.URL.Path == "/tv/9002":
			w.Write([]byte(`{"id":9002,"name":"Ongoing","poster_path":"/p.jpg","genres":[]}`))
		case r.URL.Path == "/movie/9001":
			// An id no other test package caches in the shared titles table.
			w.Write([]byte(`{"id":9001,"title":"Loved","poster_path":"/p.jpg","genres":[]}`))
		case strings.HasSuffix(r.URL.Path, "/recommendations"):
			w.Write([]byte(titles("R", 5, "te", 18, 500)))
		default:
			w.Write([]byte(`{"page":1,"results":[]}`))
		}
	}))
	a := auth.New(pool)
	client := tmdb.New("k").WithBase(upstream.URL)
	c := catalog.New(pool, client)
	p := profile.New(pool, a)
	mux := http.NewServeMux()
	a.Routes(mux, false)
	p.Routes(mux)
	library.New(pool, a, c).Routes(mux)
	feedback.New(pool, a).Routes(mux)
	diary.New(pool, a, c).Routes(mux)
	home.New(pool, a, c, p, client, "IN").Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); upstream.Close(); pool.Close() })
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar}
	hc.Post(srv.URL+"/api/auth/register", "application/json", strings.NewReader(`{"email":"h@example.com","name":"H","password":"long-enough"}`))
	return srv, hc, &asked
}

func rows(t *testing.T, c *http.Client, url string) home.Page {
	t.Helper()
	res, err := c.Get(url + "/api/home")
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("home: %v %v", err, res)
	}
	var page home.Page
	json.NewDecoder(res.Body).Decode(&page)
	return page
}

func keys(p home.Page) []string {
	out := []string{}
	for _, r := range p.Rows {
		out = append(out, r.Key)
	}
	return out
}

func TestSignedOutHomeHasOnlyPublicRows(t *testing.T) {
	srv, _, _ := setup(t)
	page := rows(t, &http.Client{}, srv.URL)
	if strings.Join(keys(page), ",") != "trending" {
		t.Fatalf("rows %v", keys(page))
	}
	if page.Random == nil {
		t.Fatal("no random pick")
	}
}

func TestOnboardedHomeIsPersonal(t *testing.T) {
	srv, c, asked := setup(t)
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/profile", strings.NewReader(
		`{"languages":["te"],"genres":[18],"kinds":["movie","tv"],"moods":[],"time_per_day":"1h","avoid_genres":[27],"favourites":[{"kind":"movie","tmdb_id":9001}]}`))
	req.Header.Set("Content-Type", "application/json")
	c.Do(req)
	c.Do(mustReq(http.MethodPut, srv.URL+"/api/watchlist/movie/1/watched", `{"watched":true}`))

	page := rows(t, c, srv.URL)
	got := strings.Join(keys(page), ",")
	if got != "made-for-you,because,hidden-gems,trending,recent" {
		t.Fatalf("rows %s", got)
	}
	for _, r := range page.Rows {
		if r.Key == "made-for-you" {
			for _, title := range r.Titles {
				if title.ID == 1 && title.Kind == "movie" {
					t.Fatal("a watched title came back in Made for you")
				}
			}
		}
		if r.Key == "trending" && len(r.Titles) != 4 {
			t.Fatalf("avoided genre not dropped from trending: %d", len(r.Titles))
		}
		if r.Key == "because" && !strings.HasPrefix(r.Title, "Because you loved Loved") {
			t.Fatalf("because row %q", r.Title)
		}
	}
	discover := 0
	for _, a := range *asked {
		if strings.HasPrefix(a, "/discover/") {
			discover++
		}
	}
	if discover < 2 {
		t.Fatalf("expected a discover call per kind, got %d", discover)
	}
}

func mustReq(method, url, body string) *http.Request {
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestHiddenTitlesLeaveTheRows(t *testing.T) {
	srv, c, _ := setup(t)
	c.Do(mustReq(http.MethodPut, srv.URL+"/api/feedback/movie/101", `{"verdict":"hide"}`))
	page := rows(t, c, srv.URL)
	for _, r := range page.Rows {
		for _, title := range r.Titles {
			if title.Kind == "movie" && title.ID == 101 {
				t.Fatal("a hidden title came back")
			}
		}
	}
}

func TestContinueWatchingComesFirst(t *testing.T) {
	srv, c, _ := setup(t)
	c.Do(mustReq(http.MethodPut, srv.URL+"/api/shows/9002/episodes", `{"episodes":[[1,1]],"watched":true}`))
	page := rows(t, c, srv.URL)
	if len(page.Rows) == 0 || page.Rows[0].Key != "continue" || page.Rows[0].Titles[0].Title != "Ongoing" {
		t.Fatalf("rows %v", keys(page))
	}
}

func TestStylesBecomeAKeywordRow(t *testing.T) {
	srv, c, asked := setup(t)
	c.Do(mustReq(http.MethodPut, srv.URL+"/api/profile", `{"languages":["te"],"genres":[18],"kinds":["movie"],"moods":[],"time_per_day":"1h","styles":["slow-burn","twists"]}`))
	page := rows(t, c, srv.URL)
	var story *home.Row
	for i := range page.Rows {
		if page.Rows[i].Key == "story" {
			story = &page.Rows[i]
		}
	}
	if story == nil || len(story.Titles) < 4 || story.Reason != "You said you like slow burns and full of twists" {
		t.Fatalf("story row %+v", story)
	}
	keywordLookups := 0
	for _, a := range *asked {
		if a == "/search/keyword" {
			keywordLookups++
		}
	}
	if keywordLookups != 6 {
		t.Fatalf("keyword lookups %d, want one per word", keywordLookups)
	}
	rows(t, c, srv.URL)
	again := 0
	for _, a := range *asked {
		if a == "/search/keyword" {
			again++
		}
	}
	if again != 6 {
		t.Fatalf("keywords looked up again: %d", again)
	}
}

func TestRatingsPullTheirGenresUp(t *testing.T) {
	srv, c, _ := setup(t)
	c.Do(mustReq(http.MethodPut, srv.URL+"/api/profile", `{"languages":["te"],"genres":[],"kinds":["movie"],"moods":[],"time_per_day":"1h"}`))
	// A five-star comedy says more than the empty genre list.
	c.Do(mustReq(http.MethodPut, srv.URL+"/api/ratings/movie/9003", `{"stars":5}`))
	page := rows(t, c, srv.URL)
	for _, r := range page.Rows {
		if r.Key == "made-for-you" {
			if r.Titles[0].GenreIDs[0] != 35 || r.Titles[1].GenreIDs[0] != 35 {
				t.Fatalf("comedies should lead: %v %v", r.Titles[0].Title, r.Titles[1].Title)
			}
			return
		}
	}
	t.Fatal("no made-for-you row")
}
