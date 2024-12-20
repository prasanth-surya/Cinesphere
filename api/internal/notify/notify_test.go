package notify_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/library"
	"github.com/prasanth-surya/Cinesphere/api/internal/notify"
	"github.com/prasanth-surya/Cinesphere/api/internal/social"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

type env struct {
	srv  *httptest.Server
	pool *pgxpool.Pool
	ana  *http.Client // public, username ana
	bob  *http.Client // username bob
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
	pool.Exec(ctx, `delete from users where email in ('n-ana@example.com', 'n-bob@example.com')`)
	pool.Exec(ctx, `delete from titles where tmdb_id in (9201, 9202)`)
	recent := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/movie/9201":
			w.Write([]byte(`{"id":9201,"title":"Out Now","poster_path":"/x.jpg","genres":[],"release_date":"` + recent + `"}`))
		case "/movie/9202":
			w.Write([]byte(`{"id":9202,"title":"Someday","poster_path":"/x.jpg","genres":[],"release_date":"2099-01-01"}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"status_message":"nope"}`))
		}
	}))
	a := auth.New(pool)
	c := catalog.New(pool, tmdb.New("k").WithBase(upstream.URL))
	n := notify.New(pool, a, c)
	mux := http.NewServeMux()
	a.Routes(mux, false)
	n.Routes(mux)
	library.New(pool, a, c).Routes(mux)
	social.New(pool, a, c).WithNotifier(n).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); upstream.Close(); pool.Close() })
	signIn := func(email, name string) *http.Client {
		jar, _ := cookiejar.New(nil)
		hc := &http.Client{Jar: jar}
		hc.Post(srv.URL+"/api/auth/register", "application/json", strings.NewReader(`{"email":"`+email+`","name":"`+name+`","password":"long-enough"}`))
		return hc
	}
	e := env{srv: srv, pool: pool, ana: signIn("n-ana@example.com", "Ana"), bob: signIn("n-bob@example.com", "Bob")}
	must(t, do(t, e.ana, "PUT", srv.URL+"/api/me/username", `{"username":"nana"}`), 204)
	must(t, do(t, e.ana, "PUT", srv.URL+"/api/me/visibility", `{"public":true,"share_activity":true,"bio":""}`), 204)
	must(t, do(t, e.bob, "PUT", srv.URL+"/api/me/username", `{"username":"nbob"}`), 204)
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

func list(t *testing.T, c *http.Client, url string) []notify.Notification {
	t.Helper()
	res := do(t, c, "GET", url+"/api/notifications", "")
	var out []notify.Notification
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return out
}

func unread(t *testing.T, c *http.Client, url string) int {
	t.Helper()
	res := do(t, c, "GET", url+"/api/notifications/unread", "")
	var out struct{ Count int }
	json.NewDecoder(res.Body).Decode(&out)
	res.Body.Close()
	return out.Count
}

func TestFollowAndLikeNotifyOnce(t *testing.T) {
	e := setup(t)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/u/nana/follow", ""), 204)
	must(t, do(t, e.bob, "DELETE", e.srv.URL+"/api/u/nana/follow", ""), 204)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/u/nana/follow", ""), 204)
	var anaID int64
	e.pool.QueryRow(context.Background(), `select id from users where username = 'nana'`).Scan(&anaID)
	e.pool.Exec(context.Background(), `insert into ratings (user_id, kind, tmdb_id, stars, review, public) values ($1, 'movie', 9202, 4, 'Fine.', true)`, anaID)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/reviews/nana/movie/9202/like", ""), 204)
	if n := unread(t, e.ana, e.srv.URL); n != 2 {
		t.Fatalf("unread: %d", n)
	}
	items := list(t, e.ana, e.srv.URL)
	if len(items) != 2 {
		t.Fatalf("items: %+v", items)
	}
	if items[0].Text != "Bob liked your review of Someday" || items[0].Link != "/title/movie/9202" {
		t.Fatalf("like: %+v", items[0])
	}
	if items[1].Text != "Bob started following you" || items[1].Link != "/u/nbob" {
		t.Fatalf("follow: %+v", items[1])
	}
	must(t, do(t, e.ana, "PUT", e.srv.URL+"/api/notifications/read", ""), 204)
	if n := unread(t, e.ana, e.srv.URL); n != 0 {
		t.Fatalf("unread after read: %d", n)
	}
	if n := unread(t, e.bob, e.srv.URL); n != 0 {
		t.Fatalf("bob should have nothing: %d", n)
	}
}

func TestWatchlistReleaseNotifies(t *testing.T) {
	e := setup(t)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/watchlist/movie/9201", ""), 204)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/watchlist/movie/9202", ""), 204)
	items := list(t, e.bob, e.srv.URL)
	if len(items) != 1 || items[0].Text != "Out Now is out now" || items[0].Link != "/title/movie/9201" {
		t.Fatalf("release: %+v", items)
	}
	if again := list(t, e.bob, e.srv.URL); len(again) != 1 {
		t.Fatalf("release repeated: %+v", again)
	}
}

func TestSocialNotificationsCanBeSwitchedOff(t *testing.T) {
	e := setup(t)
	must(t, do(t, e.ana, "PUT", e.srv.URL+"/api/notifications/settings", `{"social":false,"releases":true}`), 204)
	must(t, do(t, e.bob, "PUT", e.srv.URL+"/api/u/nana/follow", ""), 204)
	if n := unread(t, e.ana, e.srv.URL); n != 0 {
		t.Fatalf("social off but notified: %d", n)
	}
	res := do(t, e.ana, "GET", e.srv.URL+"/api/notifications/settings", "")
	var s notify.Settings
	json.NewDecoder(res.Body).Decode(&s)
	if s.Social || !s.Releases {
		t.Fatalf("settings: %+v", s)
	}
}
