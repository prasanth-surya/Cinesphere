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
		if q.Get("api_key") != "k" || q.Get("with_genres") != "18|35" || q.Get("with_original_language") != "te" || q.Get("first_air_date_year") != "2021" {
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

func TestExtrasPicksTheUsefulParts(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/movie/9" || r.URL.Query().Get("append_to_response") == "" {
			t.Errorf("request %s", r.URL)
		}
		w.Write([]byte(`{"id":9,"title":"Film","runtime":121,"status":"Released","tagline":"Go.",
		 "production_companies":[{"name":"Studio"}],
		 "credits":{"cast":[{"id":1,"name":"Ana","character":"Lead"}],"crew":[{"id":2,"name":"Bo","job":"Director"},{"id":3,"name":"Cy","job":"Gaffer"}]},
		 "videos":{"results":[{"key":"x","site":"Vimeo","type":"Trailer"},{"key":"y","site":"YouTube","type":"Trailer","name":"Official"}]},
		 "recommendations":{"results":[{"id":10,"title":"Other"}]},
		 "watch/providers":{"results":{"IN":{"link":"l","flatrate":[{"provider_name":"Hotstar"}]},"US":{"link":"u"}}},
		 "release_dates":{"results":[{"iso_3166_1":"IN","release_dates":[{"certification":"UA"}]}]}}`))
	})
	e, err := c.Extras(context.Background(), "movie", 9, "IN")
	if err != nil {
		t.Fatal(err)
	}
	if e.Runtime != 121 || len(e.Cast) != 1 || len(e.Crew) != 1 || e.Crew[0].Role != "Director" {
		t.Errorf("extras %+v", e)
	}
	if e.Trailer == nil || e.Trailer.Key != "y" {
		t.Errorf("trailer %+v", e.Trailer)
	}
	if len(e.Similar) != 1 || e.Similar[0].Kind != "movie" {
		t.Errorf("similar %+v", e.Similar)
	}
	if e.Providers == nil || len(e.Providers.Stream) != 1 || e.Providers.Stream[0].Name != "Hotstar" || len(e.Providers.Rent) != 0 {
		t.Errorf("providers %+v", e.Providers)
	}
	if e.Certification != "UA" || e.Companies[0] != "Studio" {
		t.Errorf("cert %q companies %v", e.Certification, e.Companies)
	}
}

func TestExtrasForTV(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("append_to_response")[:17] != "aggregate_credits" {
			t.Errorf("tv should ask for aggregate credits: %s", r.URL.Query().Get("append_to_response"))
		}
		w.Write([]byte(`{"id":4,"name":"Show","episode_run_time":[45],"status":"Ended","number_of_episodes":20,"last_air_date":"2020-01-01",
		 "created_by":[{"id":9,"name":"Maker"}],
		 "aggregate_credits":{"cast":[{"id":1,"name":"Ana","roles":[{"character":"Jo"}]},{"id":2,"name":"Bo","roles":[]}],"crew":[{"id":3,"name":"Cy","jobs":[{"job":"Writer"},{"job":"Gaffer"}]}]},
		 "seasons":[{"season_number":0,"name":"Specials"},{"season_number":1,"name":"Season 1","episode_count":10}],
		 "content_ratings":{"results":[{"iso_3166_1":"IN","rating":"16+"}]}}`))
	})
	e, err := c.Extras(context.Background(), "tv", 4, "IN")
	if err != nil {
		t.Fatal(err)
	}
	if e.Runtime != 45 || e.EpisodeCount != 20 || len(e.Seasons) != 1 || e.Seasons[0].Number != 1 || e.Certification != "16+" {
		t.Errorf("extras %+v", e)
	}
	if len(e.Cast) != 2 || e.Cast[0].Role != "Jo" || len(e.Crew) != 2 || e.Crew[0].Role != "Creator" || e.Crew[1].Role != "Writer" {
		t.Errorf("credits %+v %+v", e.Cast, e.Crew)
	}
}

func TestTrendingKeepsOnlyMoviesAndShows(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/trending/all/week" {
			t.Errorf("path %s", r.URL.Path)
		}
		w.Write([]byte(`{"page":1,"results":[{"id":1,"title":"Film","media_type":"movie"},{"id":2,"name":"Show","media_type":"tv"},{"id":3,"name":"Someone","media_type":"person"}]}`))
	})
	page, err := c.Trending(context.Background(), "all")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Results) != 2 || page.Results[1].Kind != "tv" || page.Results[1].Title != "Show" {
		t.Errorf("results %+v", page.Results)
	}
}

func TestPersonKeepsKnownWorkOnly(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":1,"name":"Nolan","known_for_department":"Directing","combined_credits":{
		 "cast":[{"id":5,"title":"Cameo","media_type":"movie","vote_count":3},{"id":9,"name":"Chat","media_type":"tv","vote_count":500,"genre_ids":[10767]}],
		 "crew":[{"id":6,"title":"Big","media_type":"movie","job":"Director","vote_count":900},{"id":6,"title":"Big","media_type":"movie","job":"Writer","vote_count":900},{"id":7,"title":"Small","media_type":"movie","job":"Producer","vote_count":900},{"id":8,"name":"Show","media_type":"tv","job":"Creator","vote_count":50}]}}`))
	})
	p, err := c.Person(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Cast) != 0 || len(p.Crew) != 2 || p.Crew[0].Title != "Big" || p.Crew[1].Kind != "tv" {
		t.Errorf("person %+v", p)
	}
}

func TestDiscoverFilters(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("vote_average.gte") != "7" || q.Get("with_runtime.gte") != "151" || q.Get("primary_release_date.gte") != "1990-01-01" || q.Get("primary_release_date.lte") != "1999-12-31" || q.Get("vote_count.lte") != "3000" {
			t.Errorf("query %v", q)
		}
		w.Write([]byte(`{"page":1,"results":[]}`))
	})
	if _, err := c.Discover(context.Background(), "movie", DiscoverParams{MinRating: 7, Runtime: "long", YearFrom: 1990, YearTo: 1999, MaxVotes: 3000}); err != nil {
		t.Fatal(err)
	}
}

func TestGetRetriesPassingFailures(t *testing.T) {
	calls := 0
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Write([]byte(`{"id":3,"title":"Film","genres":[]}`))
	})
	got, err := c.Details(context.Background(), "movie", 3)
	if err != nil || got.Title != "Film" || calls != 3 {
		t.Fatalf("got %+v err %v after %d calls", got, err, calls)
	}
	calls = 0
	c = fake(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"status_message":"nope"}`))
	})
	if _, err := c.Details(context.Background(), "movie", 3); err == nil || calls != 1 {
		t.Fatalf("a missing title is final: err %v after %d calls", err, calls)
	}
}

func TestKeywordIDsCollectsEverySpelling(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"results":[{"id":1,"name":"feel good"},{"id":2,"name":"feel good music"},{"id":3,"name":"feelgood"},{"id":4,"name":"feel-good"}]}`))
	})
	ids, err := c.KeywordIDs(context.Background(), "feel good")
	if err != nil || len(ids) != 3 || ids[0] != 1 || ids[1] != 3 || ids[2] != 4 {
		t.Fatalf("ids %v err %v", ids, err)
	}
}

// A title nobody has certified is judged by its keywords: softcore, nudity
// and the like count as adult; anything else stays unrated.
func TestCertificationFallsBackToKeywords(t *testing.T) {
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/movie/7/release_dates", "/movie/8/release_dates":
			w.Write([]byte(`{"results":[{"iso_3166_1":"FR","release_dates":[{"certification":""}]}]}`))
		case "/movie/7/keywords":
			w.Write([]byte(`{"keywords":[{"id":1,"name":"photography"},{"id":2,"name":"softcore"}]}`))
		case "/movie/8/keywords":
			w.Write([]byte(`{"keywords":[{"id":3,"name":"photography"}]}`))
		case "/movie/9/release_dates":
			w.Write([]byte(`{"results":[{"iso_3166_1":"US","release_dates":[{"certification":"PG"}]}]}`))
		case "/tv/5/content_ratings":
			w.Write([]byte(`{"results":[]}`))
		case "/tv/5/keywords":
			w.Write([]byte(`{"results":[{"id":4,"name":"erotic thriller"}]}`))
		default:
			t.Errorf("unexpected %s", r.URL.Path)
			w.WriteHeader(404)
		}
	})
	ctx := context.Background()
	if cert, err := c.Certification(ctx, "movie", 7); err != nil || !AdultRated(cert) || KidRated(cert) {
		t.Fatalf("softcore keyword: %q %v", cert, err)
	}
	if cert, err := c.Certification(ctx, "movie", 8); err != nil || cert != "" {
		t.Fatalf("harmless keywords: %q %v", cert, err)
	}
	if cert, err := c.Certification(ctx, "movie", 9); err != nil || cert != "PG" {
		t.Fatalf("a rated title needs no keywords: %q %v", cert, err)
	}
	if cert, err := c.Certification(ctx, "tv", 5); err != nil || !AdultRated(cert) {
		t.Fatalf("tv keyword: %q %v", cert, err)
	}
}
