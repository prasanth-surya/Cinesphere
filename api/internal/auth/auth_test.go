package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
)

func testServer(t *testing.T) *httptest.Server {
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
	if _, err := pool.Exec(ctx, `delete from users where email in ('ann@example.com', 'a@b.c')`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	auth.New(pool).Routes(mux, false)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() {
		srv.Close()
		pool.Close()
	})
	return srv
}

func post(t *testing.T, c *http.Client, url, body string) *http.Response {
	t.Helper()
	res, err := c.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res
}

func TestRegisterLoginAndMe(t *testing.T) {
	srv := testServer(t)
	jar := newJar()
	c := &http.Client{Jar: jar}

	res := post(t, c, srv.URL+"/api/auth/register", `{"email":"Ann@Example.com","name":"Ann","password":"secret-pass"}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("register: got %d", res.StatusCode)
	}
	me, err := c.Get(srv.URL + "/api/auth/me")
	if err != nil {
		t.Fatal(err)
	}
	me.Body.Close()
	if me.StatusCode != http.StatusOK {
		t.Fatalf("me after register: got %d", me.StatusCode)
	}

	res = post(t, c, srv.URL+"/api/auth/logout", ``)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("logout: got %d", res.StatusCode)
	}
	me, _ = c.Get(srv.URL + "/api/auth/me")
	me.Body.Close()
	if me.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me after logout: got %d", me.StatusCode)
	}

	res = post(t, c, srv.URL+"/api/auth/login", `{"email":"ann@example.com","password":"secret-pass"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("login: got %d", res.StatusCode)
	}
	res = post(t, c, srv.URL+"/api/auth/login", `{"email":"ann@example.com","password":"wrong"}`)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad login: got %d", res.StatusCode)
	}
}

func TestRegisterRefusals(t *testing.T) {
	srv := testServer(t)
	c := &http.Client{}
	if res := post(t, c, srv.URL+"/api/auth/register", `{"email":"a@b.c","name":"A","password":"short"}`); res.StatusCode != http.StatusBadRequest {
		t.Fatalf("weak password: got %d", res.StatusCode)
	}
	post(t, c, srv.URL+"/api/auth/register", `{"email":"a@b.c","name":"A","password":"long-enough"}`)
	if res := post(t, c, srv.URL+"/api/auth/register", `{"email":"A@B.C","name":"B","password":"long-enough"}`); res.StatusCode != http.StatusConflict {
		t.Fatalf("taken email: got %d", res.StatusCode)
	}
}

func TestRenameAndDelete(t *testing.T) {
	srv := testServer(t)
	c := &http.Client{Jar: newJar()}
	post(t, c, srv.URL+"/api/auth/register", `{"email":"ann@example.com","name":"Ann","password":"secret-pass"}`)
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/auth/me", strings.NewReader(`{"name":"  Annie "}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := c.Do(req)
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("rename: %v %v", err, res.StatusCode)
	}
	res.Body.Close()
	del := func(body string) int {
		req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/auth/me", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if code := del(`{"password":"wrong"}`); code != http.StatusUnauthorized {
		t.Fatalf("delete with wrong password: %d", code)
	}
	if code := del(`{"password":"secret-pass"}`); code != http.StatusNoContent {
		t.Fatalf("delete: %d", code)
	}
	if res := post(t, c, srv.URL+"/api/auth/login", `{"email":"ann@example.com","password":"secret-pass"}`); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("login after delete: %d", res.StatusCode)
	}
}

func TestTidyNameCapitalisesLowercaseNames(t *testing.T) {
	cases := map[string]string{
		"prasanth remella": "Prasanth Remella",
		"  ana   b ":       "Ana B",
		"McCoy":            "McCoy",
		"Ana":              "Ana",
		"":                 "",
	}
	for in, want := range cases {
		if got := auth.TidyName(in); got != want {
			t.Errorf("TidyName(%q) = %q, want %q", in, got, want)
		}
	}
}
