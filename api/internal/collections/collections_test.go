package collections_test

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
	"github.com/prasanth-surya/Cinesphere/api/internal/collections"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

func setup(t *testing.T) (*httptest.Server, *http.Client, *http.Client) {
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
	pool.Exec(ctx, `delete from users where email in ('c1@example.com', 'c2@example.com')`)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/movie/8001", "/movie/8002":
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
	collections.New(pool, a, c).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { srv.Close(); upstream.Close(); pool.Close() })
	signIn := func(email string) *http.Client {
		jar, _ := cookiejar.New(nil)
		hc := &http.Client{Jar: jar}
		hc.Post(srv.URL+"/api/auth/register", "application/json", strings.NewReader(`{"email":"`+email+`","name":"C","password":"long-enough"}`))
		return hc
	}
	return srv, signIn("c1@example.com"), signIn("c2@example.com")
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

func TestCollectionsAreOwned(t *testing.T) {
	srv, me, other := setup(t)
	res := do(t, me, "POST", srv.URL+"/api/collections", `{"name":"Best Telugu thrillers","description":"","public":false}`)
	if res.StatusCode != 201 {
		t.Fatalf("create: %d", res.StatusCode)
	}
	var c collections.Collection
	json.NewDecoder(res.Body).Decode(&c)
	id := itoa(c.ID)

	if res := do(t, me, "PUT", srv.URL+"/api/collections/"+id+"/items/movie/8001", ""); res.StatusCode != 204 {
		t.Fatalf("add: %d", res.StatusCode)
	}
	do(t, me, "PUT", srv.URL+"/api/collections/"+id+"/items/movie/8002", "")
	if res := do(t, me, "PUT", srv.URL+"/api/collections/"+id+"/items/movie/999", ""); res.StatusCode != 404 {
		t.Fatalf("add unknown title: %d", res.StatusCode)
	}
	if res := do(t, other, "PUT", srv.URL+"/api/collections/"+id+"/items/movie/8001", ""); res.StatusCode != 404 {
		t.Fatalf("other person added: %d", res.StatusCode)
	}
	if res := do(t, other, "GET", srv.URL+"/api/collections/"+id, ""); res.StatusCode != 404 {
		t.Fatalf("private seen by other: %d", res.StatusCode)
	}

	do(t, me, "PUT", srv.URL+"/api/collections/"+id+"/order", `{"order":["movie:8002","movie:8001"]}`)
	var got struct {
		Collection collections.Collection `json:"collection"`
		Items      []collections.Item     `json:"items"`
	}
	res = do(t, me, "GET", srv.URL+"/api/collections/"+id, "")
	json.NewDecoder(res.Body).Decode(&got)
	if got.Collection.Count != 2 || got.Items[0].ID != 8002 || got.Collection.Cover != "/x.jpg" {
		t.Fatalf("got %+v %+v", got.Collection, got.Items)
	}

	do(t, me, "PUT", srv.URL+"/api/collections/"+id, `{"name":"Best Telugu thrillers","description":"Nail-biters","public":true}`)
	if res := do(t, other, "GET", srv.URL+"/api/collections/"+id, ""); res.StatusCode != 200 {
		t.Fatalf("public not readable: %d", res.StatusCode)
	}
	if res := do(t, &http.Client{}, "GET", srv.URL+"/api/collections/"+id, ""); res.StatusCode != 200 {
		t.Fatalf("public not readable signed out: %d", res.StatusCode)
	}

	var ids []int64
	res = do(t, me, "GET", srv.URL+"/api/collections/of/movie/8001", "")
	json.NewDecoder(res.Body).Decode(&ids)
	if len(ids) != 1 || ids[0] != c.ID {
		t.Fatalf("membership %v", ids)
	}
	do(t, me, "DELETE", srv.URL+"/api/collections/"+id+"/items/movie/8001", "")
	var list []collections.Collection
	res = do(t, me, "GET", srv.URL+"/api/collections", "")
	json.NewDecoder(res.Body).Decode(&list)
	if len(list) != 1 || list[0].Count != 1 {
		t.Fatalf("list %+v", list)
	}
	do(t, me, "DELETE", srv.URL+"/api/collections/"+id, "")
	res = do(t, me, "GET", srv.URL+"/api/collections", "")
	json.NewDecoder(res.Body).Decode(&list)
	if len(list) != 0 {
		t.Fatalf("after delete %+v", list)
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
