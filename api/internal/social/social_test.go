package social_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/social"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

type env struct {
	srv  *httptest.Server
	pool *pgxpool.Pool
	ana  *http.Client // ana@: public, username "ana"
	bob  *http.Client // bob@: private
	anon *http.Client
}

func setup(t *testing.T) env {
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
	pool.Exec(ctx, `delete from users where email in ('ana@example.com', 'bob@example.com')`)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/movie/9101", "/movie/9102":
			w.Write([]byte(`{"id":` + strings.TrimPrefix(r.URL.Path, "/movie/") + `,"title":"Film","poster_path":"/x.jpg","genres":[]}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"status_message":"nope"}`))
		}
	}))
	a := auth.New(pool)
	c := catalog.New(pool, tmdb.New("k").WithBase(upstream.URL))
	mux := http.NewServeMux()
	a.Routes(mux, false)
	social.New(pool, a, c).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); upstream.Close(); pool.Close() })
	signIn := func(email string) *http.Client {
		jar, _ := cookiejar.New(nil)
		hc := &http.Client{Jar: jar}
		hc.Post(srv.URL+"/api/auth/register", "application/json", strings.NewReader(`{"email":"`+email+`","name":"`+strings.ToUpper(email[:3])+`","password":"long-enough"}`))
		return hc
	}
	e := env{srv: srv, pool: pool, ana: signIn("ana@example.com"), bob: signIn("bob@example.com"), anon: &http.Client{}}
	must(t, do(t, e.ana, "PUT", srv.URL+"/api/me/username", `{"username":"Ana"}`), 204)
	must(t, do(t, e.ana, "PUT", srv.URL+"/api/me/visibility", `{"public":true,"share_activity":true,"bio":"films, mostly"}`), 204)
	must(t, do(t, e.bob, "PUT", srv.URL+"/api/me/username", `{"username":"bob"}`), 204)
	return e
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

func must(t *testing.T, res *http.Response, status int) {
	t.Helper()
	if res.StatusCode != status {
		t.Fatalf("%s %s: got %d, want %d", res.Request.Method, res.Request.URL.Path, res.StatusCode, status)
	}
	res.Body.Close()
}

func profile(t *testing.T, res *http.Response) social.Profile {
	t.Helper()
	var p social.Profile
	if err := json.NewDecoder(res.Body).Decode(&p); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return p
}

func TestUsernamesAreValidatedAndUnique(t *testing.T) {
	e := setup(t)
	var me social.Me
	res := do(t, e.ana, "GET", e.srv.URL+"/api/me/social", "")
	json.NewDecoder(res.Body).Decode(&me)
	if me.Username != "ana" || !me.Public || !me.ShareActivity || me.Bio != "films, mostly" {
		t.Fatalf("me: %+v", me)
	}
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/me/username", `{"username":"ana"}`), 409)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/me/username", `{"username":"no spaces"}`), 400)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/me/username", `{"username":"ab"}`), 400)
}

func TestPrivateProfilesStayPrivate(t *testing.T) {
	e := setup(t)
	must(t, do(t, e.anon, "GET", e.srv.URL+"/api/u/bob", ""), 404)
	must(t, do(t, e.ana, "GET", e.srv.URL+"/api/u/bob", ""), 404)
	p := profile(t, do(t, e.bob, "GET", e.srv.URL+"/api/u/bob", ""))
	if !p.Me || p.Public {
		t.Fatalf("owner sees own private profile: %+v", p)
	}
	p = profile(t, do(t, e.anon, "GET", e.srv.URL+"/api/u/ANA", ""))
	if p.Username != "ana" || p.Bio != "films, mostly" || p.Me {
		t.Fatalf("public profile: %+v", p)
	}
}

func TestFollowingCountsAndShowsInFeed(t *testing.T) {
	e := setup(t)
	must(t, do(t, e.ana, "PUT", e.srv.URL+"/api/u/bob/follow", ""), 404) // private
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/u/ana/follow", ""), 204)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/u/ana/follow", ""), 204) // idempotent
	p := profile(t, do(t, e.bob, "GET", e.srv.URL+"/api/u/ana", ""))
	if p.Followers != 1 || !p.FollowedByMe {
		t.Fatalf("after follow: %+v", p)
	}
	var anaID int64
	e.pool.QueryRow(context.Background(), `select id from users where username = 'ana'`).Scan(&anaID)
	e.pool.Exec(context.Background(), `insert into diary (user_id, kind, tmdb_id) values ($1, 'movie', 9101)`, anaID)
	e.pool.Exec(context.Background(), `insert into ratings (user_id, kind, tmdb_id, stars, review, public) values ($1, 'movie', 9102, 4, 'Lovely.', true)`, anaID)
	res := do(t, e.bob, "GET", e.srv.URL+"/api/feed", "")
	var feed []social.FeedItem
	json.NewDecoder(res.Body).Decode(&feed)
	if len(feed) != 2 {
		t.Fatalf("feed: %+v", feed)
	}
	kinds := map[string]bool{}
	for _, it := range feed {
		kinds[it.Kind] = true
		if it.Title == nil || it.Person.Username != "ana" {
			t.Fatalf("feed item: %+v", it)
		}
	}
	if !kinds["watched"] || !kinds["reviewed"] {
		t.Fatalf("feed kinds: %v", kinds)
	}
	must(t, do(t, e.bob, "DELETE", e.srv.URL+"/api/u/ana/follow", ""), 204)
	res = do(t, e.bob, "GET", e.srv.URL+"/api/feed", "")
	feed = nil
	json.NewDecoder(res.Body).Decode(&feed)
	if len(feed) != 0 {
		t.Fatalf("feed after unfollow: %+v", feed)
	}
}

func TestPublicReviewsOnATitleCanBeLiked(t *testing.T) {
	e := setup(t)
	var anaID int64
	e.pool.QueryRow(context.Background(), `select id from users where username = 'ana'`).Scan(&anaID)
	e.pool.Exec(context.Background(), `insert into ratings (user_id, kind, tmdb_id, stars, review, public) values ($1, 'movie', 9102, 4, 'Lovely.', true)`, anaID)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/reviews/ana/movie/9102/like", ""), 204)
	res := do(t, e.bob, "GET", e.srv.URL+"/api/titles/movie/9102/reviews", "")
	var rs []social.Review
	json.NewDecoder(res.Body).Decode(&rs)
	if len(rs) != 1 || rs[0].Likes != 1 || !rs[0].LikedByMe || rs[0].Username != "ana" {
		t.Fatalf("reviews: %+v", rs)
	}
	res = do(t, e.anon, "GET", e.srv.URL+"/api/titles/movie/9102/reviews", "")
	rs = nil
	json.NewDecoder(res.Body).Decode(&rs)
	if len(rs) != 1 || rs[0].LikedByMe {
		t.Fatalf("anon reviews: %+v", rs)
	}
}

func TestBlockingHidesBothWays(t *testing.T) {
	e := setup(t)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/u/ana/follow", ""), 204)
	must(t, do(t, e.ana, "PUT", e.srv.URL+"/api/u/bob/block", ""), 204)
	must(t, do(t, e.bob, "GET", e.srv.URL+"/api/u/ana", ""), 404)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/u/ana/follow", ""), 404)
	p := profile(t, do(t, e.ana, "GET", e.srv.URL+"/api/u/ana", ""))
	if p.Followers != 0 {
		t.Fatalf("block should drop the follow: %+v", p)
	}
	res := do(t, e.bob, "GET", e.srv.URL+"/api/people?q=an", "")
	var people []social.Person
	json.NewDecoder(res.Body).Decode(&people)
	if len(people) != 0 {
		t.Fatalf("blocked person should not be searchable: %+v", people)
	}
	must(t, do(t, e.ana, "DELETE", e.srv.URL+"/api/u/bob/block", ""), 204)
	must(t, do(t, e.bob, "GET", e.srv.URL+"/api/u/ana", ""), 200)
	must(t, do(t, e.bob, "POST", e.srv.URL+"/api/reports", `{"username":"ana","kind":"movie","tmdb_id":9102,"reason":"spam"}`), 204)
}
