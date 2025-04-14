package assistant_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/prasanth-surya/Cinesphere/api/internal/assistant"
	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/library"
	"github.com/prasanth-surya/Cinesphere/api/internal/profile"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

func titles(prefix string, ids ...int) string {
	parts := []string{}
	for _, id := range ids {
		parts = append(parts, `{"id":`+itoa(id)+`,"title":"`+prefix+itoa(id)+`","poster_path":"/p.jpg","genre_ids":[],"popularity":`+itoa(100-id%50)+`,"vote_count":500}`)
	}
	return `{"page":1,"total_pages":1,"total_results":` + itoa(len(ids)) + `,"results":[` + strings.Join(parts, ",") + `]}`
}

func itoa(n int) string {
	b := []byte{}
	if n == 0 {
		return "0"
	}
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func setup(t *testing.T) (*httptest.Server, *http.Client, *[]url.Values) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	pool.Exec(ctx, `delete from users where email = 'ask@example.com'`)
	pool.Exec(ctx, `insert into genres (kind, id, name) values ('movie', 53, 'Thriller'), ('movie', 28, 'Action'), ('tv', 35, 'Comedy') on conflict do nothing`)
	pool.Exec(ctx, `insert into languages (code, english_name, name) values ('te', 'Telugu', ''), ('en', 'English', 'English'), ('ko', 'Korean', '') on conflict do nothing`)
	asked := []url.Values{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		q.Set("path", r.URL.Path)
		asked = append(asked, q)
		switch {
		case r.URL.Path == "/discover/movie":
			if r.URL.Query().Get("with_original_language") == "en" && r.URL.Query().Get("with_runtime.lte") != "" {
				w.Write([]byte(`{"page":1,"results":[]}`)) // nothing short in English, for the relax test
				return
			}
			w.Write([]byte(titles("D", 7001, 7002, 7003)))
		case r.URL.Path == "/discover/tv":
			w.Write([]byte(titles("T", 7501, 7502)))
		case r.URL.Path == "/search/movie":
			if strings.Contains(r.URL.Query().Get("query"), "inception") {
				w.Write([]byte(titles("S", 27205)))
			} else {
				w.Write([]byte(`{"page":1,"results":[]}`))
			}
		case r.URL.Path == "/search/tv":
			w.Write([]byte(`{"page":1,"results":[]}`))
		case r.URL.Path == "/movie/27205/recommendations":
			w.Write([]byte(titles("R", 7101, 7102)))
		case r.URL.Path == "/search/person":
			w.Write([]byte(`{"results":[{"id":31,"name":"Tom Hanks","known_for_department":"Acting","popularity":50}]}`))
		case r.URL.Path == "/person/31":
			w.Write([]byte(`{"id":31,"name":"Tom Hanks","known_for_department":"Acting","combined_credits":{"cast":[{"id":7201,"title":"Big","media_type":"movie","poster_path":"/p.jpg","genre_ids":[],"popularity":40,"vote_count":900}],"crew":[]}}`))
		case r.URL.Path == "/movie/7001":
			w.Write([]byte(`{"id":7001,"title":"D7001","runtime":95,"genres":[]}`))
		case r.URL.Path == "/movie/7002":
			w.Write([]byte(`{"id":7002,"title":"D7002","runtime":150,"genres":[]}`))
		case r.URL.Path == "/movie/7003":
			w.Write([]byte(`{"id":7003,"title":"D7003","runtime":0,"genres":[]}`))
		case r.URL.Path == "/movie/7301":
			w.Write([]byte(`{"id":7301,"title":"Saved","poster_path":"/p.jpg","genres":[]}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"status_message":"nope"}`))
		}
	}))
	a := auth.New(pool)
	client := tmdb.New("k").WithBase(upstream.URL)
	c := catalog.New(pool, client)
	p := profile.New(pool, a)
	mux := http.NewServeMux()
	a.Routes(mux, false)
	library.New(pool, a, c).Routes(mux)
	assistant.New(pool, a, c, p, client).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); upstream.Close(); pool.Close() })
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar}
	hc.Post(srv.URL+"/api/auth/register", "application/json", strings.NewReader(`{"email":"ask@example.com","name":"Ask","password":"long-enough"}`))
	return srv, hc, &asked
}

func ask(t *testing.T, srv *httptest.Server, c *http.Client, text string) assistant.Answer {
	t.Helper()
	res, err := c.Post(srv.URL+"/api/ask", "application/json", strings.NewReader(`{"message":"`+text+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("ask %q: %d", text, res.StatusCode)
	}
	var a assistant.Answer
	if err := json.NewDecoder(res.Body).Decode(&a); err != nil {
		t.Fatal(err)
	}
	return a
}

func last(asked *[]url.Values, path string) url.Values {
	for i := len(*asked) - 1; i >= 0; i-- {
		if (*asked)[i].Get("path") == path {
			return (*asked)[i]
		}
	}
	return nil
}

func TestAskTurnsWordsIntoACatalogueQuery(t *testing.T) {
	srv, c, asked := setup(t)
	a := ask(t, srv, c, "thrilling telugu movies under 2 hours")
	q := last(asked, "/discover/movie")
	if q == nil || !strings.Contains(q.Get("with_genres"), "53") || q.Get("with_original_language") != "te" || q.Get("with_runtime.lte") != "120" {
		t.Fatalf("discover query: %v", q)
	}
	// Of the three, only one is really under two hours; one is 150 minutes and one unknown.
	if len(a.Picks) != 1 || a.Picks[0].ID != 7001 || !strings.Contains(a.Reply, "thrilling") || !strings.Contains(a.Reply, "Telugu") {
		t.Fatalf("answer: %+v", a)
	}
}

func TestAskTopRatedSortsByRating(t *testing.T) {
	srv, c, asked := setup(t)
	a := ask(t, srv, c, "imdb high rated movies")
	q := last(asked, "/discover/movie")
	if q == nil || q.Get("sort_by") != "vote_average.desc" || q.Get("vote_count.gte") == "" {
		t.Fatalf("discover query: %v", q)
	}
	if len(a.Picks) == 0 || !strings.Contains(a.Reply, "highest rated") || a.Intent.Library != "" {
		t.Fatalf("answer: %+v", a)
	}
}

func TestAskFindsSimilarAndPeople(t *testing.T) {
	srv, c, _ := setup(t)
	a := ask(t, srv, c, "something like inception")
	if len(a.Picks) != 2 || a.Picks[0].ID != 7101 || !strings.Contains(a.Reply, "S27205") {
		t.Fatalf("like: %+v", a)
	}
	a = ask(t, srv, c, "movies with tom hanks")
	if len(a.Picks) != 1 || a.Picks[0].Title != "Big" || !strings.Contains(a.Reply, "Tom Hanks") {
		t.Fatalf("person: %+v", a)
	}
}

func TestAskReadsTheWatchlist(t *testing.T) {
	srv, c, _ := setup(t)
	req, _ := http.NewRequest("PUT", srv.URL+"/api/watchlist/movie/7301", nil)
	if res, err := c.Do(req); err != nil || res.StatusCode != 204 {
		t.Fatalf("watchlist add: %v %v", err, res)
	}
	a := ask(t, srv, c, "what's on my watchlist")
	if len(a.Picks) != 1 || a.Picks[0].Title != "Saved" || !strings.Contains(a.Reply, "watchlist") {
		t.Fatalf("watchlist: %+v", a)
	}
	a = ask(t, srv, c, "asdfgh qwerty")
	if len(a.Picks) != 0 || len(a.Chips) == 0 {
		t.Fatalf("nothing found should offer chips: %+v", a)
	}
}

// When every filter together finds nothing, the tightest one is let go and the answer says so.
func TestAskRelaxesFiltersRatherThanAnswerNothing(t *testing.T) {
	srv, c, _ := setup(t)
	a := ask(t, srv, c, "short english thrillers")
	if len(a.Picks) != 3 || !strings.HasPrefix(a.Reply, "Nothing that short") || a.Intent.Runtime != "" {
		t.Fatalf("relaxed: %+v", a)
	}
}

// A follow-up keeps the thread: "movies instead" after a Korean comedy ask stays Korean and funny.
func TestAskFollowUpsKeepTheThread(t *testing.T) {
	srv, c, asked := setup(t)
	first := ask(t, srv, c, "funny korean series")
	body, _ := json.Marshal(map[string]any{"message": "movies instead", "previous": first.Intent})
	res, err := c.Post(srv.URL+"/api/ask", "application/json", strings.NewReader(string(body)))
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("follow-up: %v %v", err, res)
	}
	var a assistant.Answer
	json.NewDecoder(res.Body).Decode(&a)
	res.Body.Close()
	q := last(asked, "/discover/movie")
	if q == nil || !strings.Contains(q.Get("with_genres"), "35") || q.Get("with_original_language") != "ko" {
		t.Fatalf("follow-up query: %v", q)
	}
	if a.Intent.Kind != "movie" || !strings.Contains(a.Reply, "Korean") {
		t.Fatalf("follow-up answer: %+v", a)
	}
}
