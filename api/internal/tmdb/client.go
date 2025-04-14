// Package tmdb is a small client for the parts of The Movie Database v3 API
// this app uses: discover, search, details, genres and languages.
package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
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
	// TMDB drops or throttles the odd request; a passing failure is tried
	// again, a plain answer like 404 is final.
	var err2 error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 250 * time.Millisecond):
			}
		}
		var again bool
		again, err2 = c.once(req, out)
		if !again {
			return err2
		}
	}
	return err2
}

// once makes one request; the first value says whether it is worth retrying.
func (c *Client) once(req *http.Request, out any) (bool, error) {
	res, err := c.http.Do(req)
	if err != nil {
		return true, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		var body struct {
			StatusMessage string `json:"status_message"`
		}
		json.NewDecoder(res.Body).Decode(&body)
		passing := res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500
		return passing, &Error{Status: res.StatusCode, Message: body.StatusMessage}
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return true, err // a cut-off body
	}
	return false, nil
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
	Adult            bool    `json:"adult,omitempty"`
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
	Adult            bool    `json:"adult"`
}

func (r rawTitle) title(kind string) Title {
	t := Title{
		ID: r.ID, Kind: kind, Title: r.Title, OriginalTitle: r.OriginalTitle,
		OriginalLanguage: r.OriginalLanguage, Overview: r.Overview,
		PosterPath: r.PosterPath, BackdropPath: r.BackdropPath, ReleaseDate: r.ReleaseDate,
		GenreIDs: r.GenreIDs, Popularity: r.Popularity, VoteAverage: r.VoteAverage, Adult: r.Adult, VoteCount: r.VoteCount,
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
	Genres    []int
	Language  string // original language, iso 639-1
	Year      int
	SortBy    string // popularity.desc (default), vote_average.desc, primary_release_date.desc
	Page      int
	MinVotes  int     // vote_count.gte; 50 when zero
	MaxVotes  int     // vote_count.lte; none when zero
	MinRating float64 // vote_average.gte
	Runtime   string  // short (under 100 min), medium (100-150), long (150+); movies only
	MaxMin    int     // with_runtime.lte, when a question gives a number; movies only
	MinMin    int     // with_runtime.gte
	YearFrom  int
	YearTo    int
	Keywords  []int // any of these TMDB keyword ids
}

func (c *Client) Discover(ctx context.Context, kind string, p DiscoverParams) (Page, error) {
	q := url.Values{}
	q.Set("include_adult", "false")
	minVotes := p.MinVotes
	if minVotes == 0 {
		minVotes = 50
	}
	q.Set("vote_count.gte", fmt.Sprint(minVotes))
	if p.MaxVotes > 0 {
		q.Set("vote_count.lte", fmt.Sprint(p.MaxVotes))
	}
	if len(p.Genres) > 0 {
		// Any of these genres: a comma would mean all of them at once.
		q.Set("with_genres", joinInts(p.Genres, "|"))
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
	if p.MinRating > 0 {
		q.Set("vote_average.gte", fmt.Sprint(p.MinRating))
	}
	if len(p.Keywords) > 0 {
		q.Set("with_keywords", joinInts(p.Keywords, "|"))
	}
	if kind == "movie" {
		switch p.Runtime {
		case "short":
			q.Set("with_runtime.lte", "99")
		case "medium":
			q.Set("with_runtime.gte", "100")
			q.Set("with_runtime.lte", "150")
		case "long":
			q.Set("with_runtime.gte", "151")
		}
		if p.MaxMin > 0 {
			q.Set("with_runtime.lte", strconv.Itoa(p.MaxMin))
		}
		// TMDB stores an unknown runtime as 0, which would pass every
		// "under N" filter; ask for a real one when a ceiling is set.
		if (p.MaxMin > 0 || p.Runtime == "short") && p.MinMin == 0 {
			q.Set("with_runtime.gte", "40")
		}
		if p.MinMin > 0 {
			q.Set("with_runtime.gte", strconv.Itoa(p.MinMin))
		}
	}
	dateField := "primary_release_date"
	if kind == "tv" {
		dateField = "first_air_date"
	}
	if p.YearFrom > 0 {
		q.Set(dateField+".gte", fmt.Sprintf("%d-01-01", p.YearFrom))
	}
	if p.YearTo > 0 {
		q.Set(dateField+".lte", fmt.Sprintf("%d-12-31", p.YearTo))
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

func hasAny(xs []int, wanted ...int) bool {
	for _, x := range xs {
		for _, w := range wanted {
			if x == w {
				return true
			}
		}
	}
	return false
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

type Person struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"` // character for cast, job for crew
	ProfilePath string `json:"profile_path"`
}

type Video struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Site string `json:"site"`
	Type string `json:"type"`
}

type Provider struct {
	Name     string `json:"provider_name"`
	LogoPath string `json:"logo_path"`
}

type Providers struct {
	Link   string     `json:"link"`
	Stream []Provider `json:"stream"`
	Rent   []Provider `json:"rent"`
	Buy    []Provider `json:"buy"`
}

type Season struct {
	Number       int    `json:"season_number"`
	Name         string `json:"name"`
	EpisodeCount int    `json:"episode_count"`
	AirDate      string `json:"air_date"`
	PosterPath   string `json:"poster_path"`
}

type Episode struct {
	Number   int     `json:"episode_number"`
	Name     string  `json:"name"`
	Overview string  `json:"overview"`
	AirDate  string  `json:"air_date"`
	Runtime  int     `json:"runtime"`
	Still    string  `json:"still_path"`
	Vote     float64 `json:"vote_average"`
}

// Extras is everything a title page shows beyond the title itself.
type Extras struct {
	Runtime       int        `json:"runtime"`
	Status        string     `json:"status"`
	Tagline       string     `json:"tagline"`
	Cast          []Person   `json:"cast"`
	Crew          []Person   `json:"crew"`
	Trailer       *Video     `json:"trailer"`
	Similar       []Title    `json:"similar"`
	Providers     *Providers `json:"providers"`
	Seasons       []Season   `json:"seasons"`
	EpisodeCount  int        `json:"episode_count"`
	LastAirDate   string     `json:"last_air_date"`
	Companies     []string   `json:"companies"`
	Certification string     `json:"certification"`
}

// Details with everything appended in one request.
func (c *Client) Extras(ctx context.Context, kind string, id int, country string) (Extras, error) {
	q := url.Values{}
	credits := "credits"
	if kind == "tv" {
		// A show's plain credits list only a few names; the aggregate one
		// covers every season.
		credits = "aggregate_credits"
	}
	q.Set("append_to_response", credits+",videos,recommendations,watch/providers,release_dates,content_ratings")
	var raw struct {
		Runtime        int      `json:"runtime"`
		EpisodeRunTime []int    `json:"episode_run_time"`
		Status         string   `json:"status"`
		Tagline        string   `json:"tagline"`
		NumberOfEps    int      `json:"number_of_episodes"`
		LastAirDate    string   `json:"last_air_date"`
		Seasons        []Season `json:"seasons"`
		Companies      []struct {
			Name string `json:"name"`
		} `json:"production_companies"`
		Credits          rawCredits `json:"credits"`
		AggregateCredits struct {
			Cast []struct {
				ID          int    `json:"id"`
				Name        string `json:"name"`
				ProfilePath string `json:"profile_path"`
				Roles       []struct {
					Character string `json:"character"`
				} `json:"roles"`
			} `json:"cast"`
			Crew []struct {
				ID          int    `json:"id"`
				Name        string `json:"name"`
				ProfilePath string `json:"profile_path"`
				Jobs        []struct {
					Job string `json:"job"`
				} `json:"jobs"`
			} `json:"crew"`
		} `json:"aggregate_credits"`
		CreatedBy []struct {
			ID          int    `json:"id"`
			Name        string `json:"name"`
			ProfilePath string `json:"profile_path"`
		} `json:"created_by"`
		Videos struct {
			Results []Video `json:"results"`
		} `json:"videos"`
		Recommendations rawPage `json:"recommendations"`
		WatchProviders  struct {
			Results map[string]struct {
				Link     string     `json:"link"`
				Flatrate []Provider `json:"flatrate"`
				Rent     []Provider `json:"rent"`
				Buy      []Provider `json:"buy"`
			} `json:"results"`
		} `json:"watch/providers"`
		ReleaseDates struct {
			Results []struct {
				Country string `json:"iso_3166_1"`
				Dates   []struct {
					Certification string `json:"certification"`
				} `json:"release_dates"`
			} `json:"results"`
		} `json:"release_dates"`
		ContentRatings struct {
			Results []struct {
				Country string `json:"iso_3166_1"`
				Rating  string `json:"rating"`
			} `json:"results"`
		} `json:"content_ratings"`
	}
	if err := c.get(ctx, fmt.Sprintf("/%s/%d", kind, id), q, &raw); err != nil {
		return Extras{}, err
	}
	e := Extras{
		Runtime: raw.Runtime, Status: raw.Status, Tagline: raw.Tagline,
		EpisodeCount: raw.NumberOfEps, LastAirDate: raw.LastAirDate,
		Cast: []Person{}, Crew: []Person{}, Similar: []Title{}, Seasons: []Season{}, Companies: []string{},
	}
	if e.Runtime == 0 && len(raw.EpisodeRunTime) > 0 {
		e.Runtime = raw.EpisodeRunTime[0]
	}
	creds := raw.Credits
	for _, p := range raw.AggregateCredits.Cast {
		role := ""
		if len(p.Roles) > 0 {
			role = p.Roles[0].Character
		}
		creds.Cast = append(creds.Cast, rawCast{ID: p.ID, Name: p.Name, Character: role, ProfilePath: p.ProfilePath})
	}
	for _, p := range raw.AggregateCredits.Crew {
		for _, j := range p.Jobs {
			creds.Crew = append(creds.Crew, rawCrew{ID: p.ID, Name: p.Name, Job: j.Job, ProfilePath: p.ProfilePath})
		}
	}
	for _, p := range raw.CreatedBy {
		e.Crew = append(e.Crew, Person{ID: p.ID, Name: p.Name, Role: "Creator", ProfilePath: p.ProfilePath})
	}
	for i, p := range creds.Cast {
		if i == 12 {
			break
		}
		e.Cast = append(e.Cast, Person{ID: p.ID, Name: p.Name, Role: p.Character, ProfilePath: p.ProfilePath})
	}
	for _, p := range creds.Crew {
		switch p.Job {
		case "Director", "Writer", "Screenplay", "Story", "Original Music Composer", "Director of Photography":
			e.Crew = append(e.Crew, Person{ID: p.ID, Name: p.Name, Role: p.Job, ProfilePath: p.ProfilePath})
		}
	}
	for _, v := range raw.Videos.Results {
		if v.Site == "YouTube" && v.Type == "Trailer" {
			v := v
			e.Trailer = &v
			break
		}
	}
	for i, t := range raw.Recommendations.page(kind).Results {
		if i == 12 {
			break
		}
		e.Similar = append(e.Similar, t)
	}
	if p, ok := raw.WatchProviders.Results[country]; ok {
		e.Providers = &Providers{Link: p.Link, Stream: nonNil(p.Flatrate), Rent: nonNil(p.Rent), Buy: nonNil(p.Buy)}
	}
	for _, s := range raw.Seasons {
		if s.Number > 0 {
			e.Seasons = append(e.Seasons, s)
		}
	}
	for _, co := range raw.Companies {
		e.Companies = append(e.Companies, co.Name)
	}
	// The home country's certificate first, then the US, then the UK.
	certs := map[string]string{}
	for _, r := range raw.ReleaseDates.Results {
		for _, d := range r.Dates {
			if d.Certification != "" {
				certs[r.Country] = d.Certification
			}
		}
	}
	for _, r := range raw.ContentRatings.Results {
		if r.Rating != "" {
			certs[r.Country] = r.Rating
		}
	}
	for _, c := range []string{country, "US", "GB"} {
		if certs[c] != "" {
			e.Certification = certs[c]
			break
		}
	}
	return e, nil
}

type rawCast struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Character   string `json:"character"`
	ProfilePath string `json:"profile_path"`
}

type rawCrew struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Job         string `json:"job"`
	ProfilePath string `json:"profile_path"`
}

type rawCredits struct {
	Cast []rawCast `json:"cast"`
	Crew []rawCrew `json:"crew"`
}

func (c *Client) SeasonEpisodes(ctx context.Context, id, season int) ([]Episode, error) {
	var raw struct {
		Episodes []Episode `json:"episodes"`
	}
	if err := c.get(ctx, fmt.Sprintf("/tv/%d/season/%d", id, season), nil, &raw); err != nil {
		return nil, err
	}
	if raw.Episodes == nil {
		raw.Episodes = []Episode{}
	}
	return raw.Episodes, nil
}

func nonNil(p []Provider) []Provider {
	if p == nil {
		return []Provider{}
	}
	return p
}

// Trending this week, movies and tv together or one kind.
func (c *Client) Trending(ctx context.Context, kind string) (Page, error) {
	var raw struct {
		Page         int `json:"page"`
		TotalPages   int `json:"total_pages"`
		TotalResults int `json:"total_results"`
		Results      []struct {
			rawTitle
			MediaType string `json:"media_type"`
		} `json:"results"`
	}
	if err := c.get(ctx, "/trending/"+kind+"/week", nil, &raw); err != nil {
		return Page{}, err
	}
	out := Page{Page: raw.Page, TotalPages: raw.TotalPages, TotalResults: raw.TotalResults, Results: []Title{}}
	for _, r := range raw.Results {
		k := r.MediaType
		if k == "" {
			k = kind
		}
		if k != "movie" && k != "tv" {
			continue
		}
		out.Results = append(out.Results, r.rawTitle.title(k))
	}
	return out, nil
}

// List is one of TMDB's ready lists: now_playing, upcoming, top_rated or
// popular for movies; on_the_air, airing_today, top_rated or popular for tv.
func (c *Client) List(ctx context.Context, kind, list string, region string, page int) (Page, error) {
	q := url.Values{}
	if region != "" {
		q.Set("region", region)
	}
	if page > 0 {
		q.Set("page", fmt.Sprint(page))
	}
	var raw rawPage
	if err := c.get(ctx, "/"+kind+"/"+list, q, &raw); err != nil {
		return Page{}, err
	}
	return raw.page(kind), nil
}

func (c *Client) Recommendations(ctx context.Context, kind string, id int) (Page, error) {
	var raw rawPage
	if err := c.get(ctx, fmt.Sprintf("/%s/%d/recommendations", kind, id), nil, &raw); err != nil {
		return Page{}, err
	}
	return raw.page(kind), nil
}

type PersonHit struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	KnownFor    string  `json:"known_for"` // department
	ProfilePath string  `json:"profile_path"`
	Popularity  float64 `json:"popularity"`
}

func (c *Client) SearchPeople(ctx context.Context, query string) ([]PersonHit, error) {
	q := url.Values{}
	q.Set("query", query)
	q.Set("include_adult", "false")
	var raw struct {
		Results []struct {
			ID                 int     `json:"id"`
			Name               string  `json:"name"`
			KnownForDepartment string  `json:"known_for_department"`
			ProfilePath        string  `json:"profile_path"`
			Popularity         float64 `json:"popularity"`
		} `json:"results"`
	}
	if err := c.get(ctx, "/search/person", q, &raw); err != nil {
		return nil, err
	}
	out := []PersonHit{}
	for _, r := range raw.Results {
		out = append(out, PersonHit{ID: r.ID, Name: r.Name, KnownFor: r.KnownForDepartment, ProfilePath: r.ProfilePath, Popularity: r.Popularity})
	}
	return out, nil
}

type PersonDetails struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	Biography    string  `json:"biography"`
	Birthday     string  `json:"birthday"`
	Deathday     string  `json:"deathday"`
	PlaceOfBirth string  `json:"place_of_birth"`
	KnownFor     string  `json:"known_for"`
	ProfilePath  string  `json:"profile_path"`
	Cast         []Title `json:"cast"` // acted in, best known first
	Crew         []Title `json:"crew"` // directed or wrote
}

func (c *Client) Person(ctx context.Context, id int) (PersonDetails, error) {
	q := url.Values{}
	q.Set("append_to_response", "combined_credits")
	var raw struct {
		ID                 int    `json:"id"`
		Name               string `json:"name"`
		Biography          string `json:"biography"`
		Birthday           string `json:"birthday"`
		Deathday           string `json:"deathday"`
		PlaceOfBirth       string `json:"place_of_birth"`
		KnownForDepartment string `json:"known_for_department"`
		ProfilePath        string `json:"profile_path"`
		CombinedCredits    struct {
			Cast []struct {
				rawTitle
				MediaType string `json:"media_type"`
			} `json:"cast"`
			Crew []struct {
				rawTitle
				MediaType string `json:"media_type"`
				Job       string `json:"job"`
			} `json:"crew"`
		} `json:"combined_credits"`
	}
	if err := c.get(ctx, fmt.Sprintf("/person/%d", id), q, &raw); err != nil {
		return PersonDetails{}, err
	}
	p := PersonDetails{ID: raw.ID, Name: raw.Name, Biography: raw.Biography, Birthday: raw.Birthday, Deathday: raw.Deathday,
		PlaceOfBirth: raw.PlaceOfBirth, KnownFor: raw.KnownForDepartment, ProfilePath: raw.ProfilePath, Cast: []Title{}, Crew: []Title{}}
	seen := map[string]bool{}
	for _, r := range raw.CombinedCredits.Cast {
		if (r.MediaType != "movie" && r.MediaType != "tv") || r.VoteCount < 20 {
			continue
		}
		t := r.rawTitle.title(r.MediaType)
		// A chat-show visit is not a role.
		if hasAny(t.GenreIDs, 10767, 10763) {
			continue
		}
		k := t.Kind + ":" + fmt.Sprint(t.ID)
		if seen[k] {
			continue
		}
		seen[k] = true
		p.Cast = append(p.Cast, t)
	}
	seen = map[string]bool{}
	for _, r := range raw.CombinedCredits.Crew {
		if (r.MediaType != "movie" && r.MediaType != "tv") || r.VoteCount < 20 {
			continue
		}
		if r.Job != "Director" && r.Job != "Writer" && r.Job != "Screenplay" && r.Job != "Creator" {
			continue
		}
		t := r.rawTitle.title(r.MediaType)
		k := t.Kind + ":" + fmt.Sprint(t.ID)
		if seen[k] {
			continue
		}
		seen[k] = true
		p.Crew = append(p.Crew, t)
	}
	byVotes := func(xs []Title) {
		sort.SliceStable(xs, func(i, j int) bool { return xs[i].VoteCount > xs[j].VoteCount })
	}
	byVotes(p.Cast)
	byVotes(p.Crew)
	if len(p.Cast) > 40 {
		p.Cast = p.Cast[:40]
	}
	if len(p.Crew) > 40 {
		p.Crew = p.Crew[:40]
	}
	return p, nil
}

// KeywordIDs looks up TMDB's keyword ids for a few words; the ids are what
// discover filters on. TMDB holds the same keyword under several spellings
// ("feel good", "feel-good", "feelgood"), each tagging different titles,
// so every spelling is kept.
func (c *Client) KeywordIDs(ctx context.Context, words ...string) ([]int, error) {
	ids := []int{}
	for _, w := range words {
		q := url.Values{}
		q.Set("query", w)
		var raw struct {
			Results []struct {
				ID   int    `json:"id"`
				Name string `json:"name"`
			} `json:"results"`
		}
		if err := c.get(ctx, "/search/keyword", q, &raw); err != nil {
			return nil, err
		}
		want := plainWord(w)
		for _, r := range raw.Results {
			if plainWord(r.Name) == want {
				ids = append(ids, r.ID)
			}
		}
	}
	return ids, nil
}

// plainWord is a keyword with only its letters and digits, lower-cased.
func plainWord(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}
