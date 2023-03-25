// Package tmdb is a small client for the parts of The Movie Database v3 API
// this app uses: discover, search, details, genres and languages.
package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const defaultBase = "https://api.themoviedb.org/3"

type Client struct {
	key  string
	base string
	http *http.Client
}

func New(key string) *Client {
	return &Client{key: key, base: defaultBase, http: &http.Client{Timeout: 10 * time.Second}}
}

// WithBase points the client somewhere else, for tests.
func (c *Client) WithBase(base string) *Client {
	c.base = base
	return c
}

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("tmdb: %d %s", e.Status, e.Message) }

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	if q == nil {
		q = url.Values{}
	}
	q.Set("api_key", c.key)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		var body struct {
			StatusMessage string `json:"status_message"`
		}
		json.NewDecoder(res.Body).Decode(&body)
		return &Error{Status: res.StatusCode, Message: body.StatusMessage}
	}
	return json.NewDecoder(res.Body).Decode(out)
}

type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (c *Client) Genres(ctx context.Context, kind string) ([]Genre, error) {
	var out struct {
		Genres []Genre `json:"genres"`
	}
	err := c.get(ctx, "/genre/"+kind+"/list", nil, &out)
	return out.Genres, err
}

type Language struct {
	Code        string `json:"iso_639_1"`
	EnglishName string `json:"english_name"`
	Name        string `json:"name"`
}

func (c *Client) Languages(ctx context.Context) ([]Language, error) {
	var out []Language
	err := c.get(ctx, "/configuration/languages", nil, &out)
	return out, err
}

// Title is one movie or tv result, normalised so the rest of the app does
// not care which it was.
type Title struct {
	ID               int     `json:"id"`
	Kind             string  `json:"kind"`
	Title            string  `json:"title"`
	OriginalTitle    string  `json:"original_title"`
	OriginalLanguage string  `json:"original_language"`
	Overview         string  `json:"overview"`
	PosterPath       string  `json:"poster_path"`
	BackdropPath     string  `json:"backdrop_path"`
	ReleaseDate      string  `json:"release_date"`
	GenreIDs         []int   `json:"genre_ids"`
	Popularity       float64 `json:"popularity"`
	VoteAverage      float64 `json:"vote_average"`
	VoteCount        int     `json:"vote_count"`
}

type Page struct {
	Page         int     `json:"page"`
	TotalPages   int     `json:"total_pages"`
	TotalResults int     `json:"total_results"`
	Results      []Title `json:"results"`
}

type rawTitle struct {
	ID               int     `json:"id"`
	Title            string  `json:"title"`
	Name             string  `json:"name"`
	OriginalTitle    string  `json:"original_title"`
	OriginalName     string  `json:"original_name"`
	OriginalLanguage string  `json:"original_language"`
	Overview         string  `json:"overview"`
	PosterPath       string  `json:"poster_path"`
	BackdropPath     string  `json:"backdrop_path"`
	ReleaseDate      string  `json:"release_date"`
	FirstAirDate     string  `json:"first_air_date"`
	GenreIDs         []int   `json:"genre_ids"`
	Popularity       float64 `json:"popularity"`
	VoteAverage      float64 `json:"vote_average"`
	VoteCount        int     `json:"vote_count"`
}

func (r rawTitle) title(kind string) Title {
	t := Title{
		ID: r.ID, Kind: kind, Title: r.Title, OriginalTitle: r.OriginalTitle,
		OriginalLanguage: r.OriginalLanguage, Overview: r.Overview,
		PosterPath: r.PosterPath, BackdropPath: r.BackdropPath, ReleaseDate: r.ReleaseDate,
		GenreIDs: r.GenreIDs, Popularity: r.Popularity, VoteAverage: r.VoteAverage, VoteCount: r.VoteCount,
	}
	if kind == "tv" {
		t.Title, t.OriginalTitle, t.ReleaseDate = r.Name, r.OriginalName, r.FirstAirDate
	}
	if t.GenreIDs == nil {
		t.GenreIDs = []int{}
	}
	return t
}

type rawPage struct {
	Page         int        `json:"page"`
	TotalPages   int        `json:"total_pages"`
	TotalResults int        `json:"total_results"`
	Results      []rawTitle `json:"results"`
}

func (p rawPage) page(kind string) Page {
	out := Page{Page: p.Page, TotalPages: p.TotalPages, TotalResults: p.TotalResults, Results: []Title{}}
	for _, r := range p.Results {
		out.Results = append(out.Results, r.title(kind))
	}
	return out
}

// DiscoverParams map onto /discover/{movie,tv}.
type DiscoverParams struct {
	Genres   []int
	Language string // original language, iso 639-1
	Year     int
	SortBy   string // popularity.desc (default), vote_average.desc, primary_release_date.desc
	Page     int
}

func (c *Client) Discover(ctx context.Context, kind string, p DiscoverParams) (Page, error) {
	q := url.Values{}
	q.Set("include_adult", "false")
	q.Set("vote_count.gte", "50")
	if len(p.Genres) > 0 {
		q.Set("with_genres", joinInts(p.Genres, ","))
	}
	if p.Language != "" {
		q.Set("with_original_language", p.Language)
	}
	if p.Year > 0 {
		if kind == "tv" {
			q.Set("first_air_date_year", fmt.Sprint(p.Year))
		} else {
			q.Set("primary_release_year", fmt.Sprint(p.Year))
		}
	}
	sort := p.SortBy
	if sort == "" {
		sort = "popularity.desc"
	}
	if kind == "tv" && sort == "primary_release_date.desc" {
		sort = "first_air_date.desc"
	}
	q.Set("sort_by", sort)
	if p.Page > 0 {
		q.Set("page", fmt.Sprint(p.Page))
	}
	var raw rawPage
	if err := c.get(ctx, "/discover/"+kind, q, &raw); err != nil {
		return Page{}, err
	}
	return raw.page(kind), nil
}

func (c *Client) Search(ctx context.Context, kind, query string, page int) (Page, error) {
	q := url.Values{}
	q.Set("query", query)
	q.Set("include_adult", "false")
	if page > 0 {
		q.Set("page", fmt.Sprint(page))
	}
	var raw rawPage
	if err := c.get(ctx, "/search/"+kind, q, &raw); err != nil {
		return Page{}, err
	}
	return raw.page(kind), nil
}

func (c *Client) Details(ctx context.Context, kind string, id int) (Title, error) {
	var raw struct {
		rawTitle
		Genres []Genre `json:"genres"`
	}
	if err := c.get(ctx, fmt.Sprintf("/%s/%d", kind, id), nil, &raw); err != nil {
		return Title{}, err
	}
	for _, g := range raw.Genres {
		raw.GenreIDs = append(raw.GenreIDs, g.ID)
	}
	return raw.rawTitle.title(kind), nil
}

func joinInts(xs []int, sep string) string {
	s := ""
	for i, x := range xs {
		if i > 0 {
			s += sep
		}
		s += fmt.Sprint(x)
	}
	return s
}
