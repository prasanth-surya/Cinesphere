package profile_test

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
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/profile"
)

func signedIn(t *testing.T) (*httptest.Server, *http.Client) {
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
	pool.Exec(ctx, `delete from users where email = 'p@example.com'`)
	a := auth.New(pool)
	mux := http.NewServeMux()
	a.Routes(mux, false)
	profile.New(pool, a).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); pool.Close() })
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	res, err := c.Post(srv.URL+"/api/auth/register", "application/json", strings.NewReader(`{"email":"p@example.com","name":"P","password":"long-enough"}`))
	if err != nil || res.StatusCode != 201 {
		t.Fatalf("register: %v %v", err, res)
	}
	return srv, c
}

func TestProfileRoundTrip(t *testing.T) {
	srv, c := signedIn(t)
	var p profile.Profile
	res, _ := c.Get(srv.URL + "/api/profile")
	json.NewDecoder(res.Body).Decode(&p)
	if p.OnboardedAt != nil || len(p.Languages) != 0 {
		t.Fatalf("fresh profile %+v", p)
	}

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/profile", strings.NewReader(
		`{"languages":["te","en","te"],"genres":[18,35],"kinds":["movie","book"],"moods":["funny","bouncy"],"time_per_day":"1h"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := c.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("save: %v %v", err, res.StatusCode)
	}
	json.NewDecoder(res.Body).Decode(&p)
	if len(p.Languages) != 2 || len(p.Kinds) != 1 || len(p.Moods) != 1 || p.TimePerDay != "1h" || p.OnboardedAt == nil {
		t.Fatalf("saved profile %+v", p)
	}
}

func TestProfileNeedsSignIn(t *testing.T) {
	srv, _ := signedIn(t)
	res, _ := http.Get(srv.URL + "/api/profile")
	if res.StatusCode != 401 {
		t.Fatalf("got %d", res.StatusCode)
	}
	res, _ = http.Get(srv.URL + "/api/onboarding")
	if res.StatusCode != 200 {
		t.Fatalf("options: %d", res.StatusCode)
	}
}

func TestProfileKeepsTheRestOfTheAnswers(t *testing.T) {
	srv, c := signedIn(t)
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/profile", strings.NewReader(
		`{"languages":["te"],"genres":[18,27,35],"kinds":["movie"],"moods":[],"time_per_day":"1h",
		  "styles":["slow-burn","weird","twists"],"runtime":"long","era":"any","reach":"hidden","audio":"original","show_status":"nope",
		  "avoid_genres":[27],"favourites":[{"kind":"movie","tmdb_id":5},{"kind":"book","tmdb_id":6},{"kind":"tv","tmdb_id":0}]}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := c.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("save: %v %v", err, res.StatusCode)
	}
	var p profile.Profile
	json.NewDecoder(res.Body).Decode(&p)
	if len(p.Styles) != 2 || p.Runtime != "long" || p.Reach != "hidden" || p.ShowStatus != "" {
		t.Fatalf("saved %+v", p)
	}
	if len(p.Genres) != 2 || len(p.AvoidGenres) != 1 {
		t.Fatalf("avoided genre still wanted: %+v", p)
	}
	if len(p.Favourites) != 1 || p.Favourites[0].TmdbID != 5 {
		t.Fatalf("favourites %+v", p.Favourites)
	}
	res, _ = c.Get(srv.URL + "/api/profile")
	json.NewDecoder(res.Body).Decode(&p)
	if len(p.Favourites) != 1 || p.Era != "any" {
		t.Fatalf("read back %+v", p)
	}
}
