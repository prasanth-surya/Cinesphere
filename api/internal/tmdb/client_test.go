package tmdb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func fake(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New("k").WithBase(srv.URL)
}

func TestDiscoverTVUsesTVFields(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/discover/tv" {
			t.Errorf("path %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("api_key") != "k" || q.Get("with_genres") != "18,35" || q.Get("with_original_language") != "te" || q.Get("first_air_date_year") != "2021" {
			t.Errorf("query %v", q)
		}
		w.Write([]byte(`{"page":1,"total_pages":1,"total_results":1,"results":[{"id":7,"name":"Show","original_name":"Orig","first_air_date":"2021-02-03","original_language":"te","genre_ids":[18]}]}`))
	})
	page, err := c.Discover(context.Background(), "tv", DiscoverParams{Genres: []int{18, 35}, Language: "te", Year: 2021})
	if err != nil {
		t.Fatal(err)
	}
	got := page.Results[0]
	if got.Kind != "tv" || got.Title != "Show" || got.OriginalTitle != "Orig" || got.ReleaseDate != "2021-02-03" {
		t.Errorf("got %+v", got)
	}
}

func TestDetailsFlattensGenres(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":3,"title":"Film","genres":[{"id":28,"name":"Action"},{"id":12,"name":"Adventure"}]}`))
	})
	got, err := c.Details(context.Background(), "movie", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.GenreIDs) != 2 || got.GenreIDs[0] != 28 {
		t.Errorf("genre ids %v", got.GenreIDs)
	}
}

func TestErrorCarriesStatus(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"status_message":"Invalid API key"}`))
	})
	_, err := c.Genres(context.Background(), "movie")
	e, ok := err.(*Error)
	if !ok || e.Status != 401 || e.Message != "Invalid API key" {
		t.Fatalf("err %v", err)
	}
}
