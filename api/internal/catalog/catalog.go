// Package catalog is what the app knows about movies and shows: TMDB behind
// a cache in Postgres, plus the lists the browse screen filters by.
package catalog

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

const titleTTL = 24 * time.Hour

var Kinds = []string{"movie", "tv"}

func ValidKind(k string) bool { return k == "movie" || k == "tv" }

type Service struct {
	db      *pgxpool.Pool
	tmdb    *tmdb.Client
	country string

	mu      sync.Mutex
	extras  map[string]cachedExtras
	streams streams
	kwMu    sync.Mutex
	kw      map[string][]int // TMDB keyword ids by word, for the process
}

type cachedExtras struct {
	at time.Time
	v  tmdb.Extras
}

func New(db *pgxpool.Pool, c *tmdb.Client) *Service {
	return &Service{db: db, tmdb: c, country: "IN", extras: map[string]cachedExtras{}, kw: map[string][]int{}}
}

// KeywordIDs turns words into TMDB keyword ids, every spelling of each,
// looking a word up once per process. A word that cannot be looked up
// right now is simply left out.
func (s *Service) KeywordIDs(ctx context.Context, words ...string) []int {
	out := []int{}
	for _, w := range words {
		s.kwMu.Lock()
		ids, ok := s.kw[w]
		s.kwMu.Unlock()
		if !ok {
			var err error
			if ids, err = s.tmdb.KeywordIDs(ctx, w); err != nil {
				continue
			}
			s.kwMu.Lock()
			s.kw[w] = ids
			s.kwMu.Unlock()
		}
		out = append(out, ids...)
	}
	return out
}

// WithCountry sets where "where to watch" and age ratings are read for.
func (s *Service) WithCountry(code string) *Service {
	s.country = code
	return s
}

// Extras are kept in memory for a day; a restart just asks again.
func (s *Service) Extras(ctx context.Context, kind string, id int) (tmdb.Extras, error) {
	ck := fmt.Sprintf("%s:%d", kind, id)
	s.mu.Lock()
	hit, ok := s.extras[ck]
	s.mu.Unlock()
	if ok && time.Since(hit.at) < titleTTL {
		return hit.v, nil
	}
	e, err := s.tmdb.Extras(ctx, kind, id, s.country)
	if err != nil {
		return e, err
	}
	if e.Certification == "" && s.db != nil {
		// No certificate in the details: the same judgement the lists
		// use, which also reads the title's keywords.
		e.Certification = s.certifications(ctx, []tmdb.Title{{Kind: kind, ID: id}})[key(kind, id)]
	}
	s.remember(ctx, e.Similar)
	s.mu.Lock()
	s.extras[ck] = cachedExtras{at: time.Now(), v: e}
	s.mu.Unlock()
	return e, nil
}

func (s *Service) Episodes(ctx context.Context, id, season int) ([]tmdb.Episode, error) {
	return s.tmdb.SeasonEpisodes(ctx, id, season)
}

// Genres returns the genre list for a kind, fetched once and kept.
func (s *Service) Genres(ctx context.Context, kind string) ([]tmdb.Genre, error) {
	rows, err := s.db.Query(ctx, `select id, name from genres where kind = $1 order by name`, kind)
	if err != nil {
		return nil, err
	}
	genres, err := pgx.CollectRows(rows, pgx.RowToStructByPos[tmdb.Genre])
	if err != nil {
		return nil, err
	}
	if len(genres) > 0 {
		return genres, nil
	}
	genres, err = s.tmdb.Genres(ctx, kind)
	if err != nil {
		return nil, err
	}
	for _, g := range genres {
		if _, err := s.db.Exec(ctx, `insert into genres (kind, id, name) values ($1, $2, $3) on conflict do nothing`, kind, g.ID, g.Name); err != nil {
			return nil, err
		}
	}
	return genres, nil
}

func (s *Service) Languages(ctx context.Context) ([]tmdb.Language, error) {
	rows, err := s.db.Query(ctx, `select code, english_name, name from languages order by english_name`)
	if err != nil {
		return nil, err
	}
	langs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[tmdb.Language])
	if err != nil {
		return nil, err
	}
	if len(langs) > 0 {
		return langs, nil
	}
	langs, err = s.tmdb.Languages(ctx)
	if err != nil {
		return nil, err
	}
	for _, l := range langs {
		if l.EnglishName == "" || l.EnglishName == "No Language" {
			continue
		}
		if _, err := s.db.Exec(ctx, `insert into languages (code, english_name, name) values ($1, $2, $3) on conflict do nothing`, l.Code, l.EnglishName, l.Name); err != nil {
			return nil, err
		}
	}
	return langs, nil
}

func (s *Service) Browse(ctx context.Context, kind string, p tmdb.DiscoverParams) (tmdb.Page, error) {
	page, err := s.tmdb.Discover(ctx, kind, p)
	if err != nil {
		return page, err
	}
	s.remember(ctx, page.Results)
	return page, nil
}

func (s *Service) Search(ctx context.Context, kind, query string, page int) (tmdb.Page, error) {
	res, err := s.tmdb.Search(ctx, kind, query, page)
	if err != nil {
		return res, err
	}
	s.remember(ctx, res.Results)
	return res, nil
}

// Title serves from the cache while it is fresh, else asks TMDB.
func (s *Service) Title(ctx context.Context, kind string, id int) (tmdb.Title, error) {
	var t tmdb.Title
	var fetched time.Time
	err := s.db.QueryRow(ctx,
		`select kind, tmdb_id, title, original_title, original_language, overview, poster_path, backdrop_path,
		        release_date, genre_ids, popularity, vote_average, vote_count, fetched_at
		 from titles where kind = $1 and tmdb_id = $2`, kind, id).
		Scan(&t.Kind, &t.ID, &t.Title, &t.OriginalTitle, &t.OriginalLanguage, &t.Overview, &t.PosterPath, &t.BackdropPath,
			&t.ReleaseDate, &t.GenreIDs, &t.Popularity, &t.VoteAverage, &t.VoteCount, &fetched)
	if err == nil && time.Since(fetched) < titleTTL {
		return t, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return t, err
	}
	t, err = s.tmdb.Details(ctx, kind, id)
	if err != nil {
		return t, err
	}
	s.remember(ctx, []tmdb.Title{t})
	return t, nil
}

// Titles reads cached rows for the given ids; anything missing is fetched.
func (s *Service) Titles(ctx context.Context, kind string, ids []int) ([]tmdb.Title, error) {
	out := make([]tmdb.Title, 0, len(ids))
	for _, id := range ids {
		t, err := s.Title(ctx, kind, id)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func (s *Service) remember(ctx context.Context, titles []tmdb.Title) {
	if s.db == nil {
		return
	}
	for _, t := range titles {
		s.db.Exec(ctx,
			`insert into titles (kind, tmdb_id, title, original_title, original_language, overview, poster_path, backdrop_path,
			                     release_date, genre_ids, popularity, vote_average, vote_count, fetched_at)
			 values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, now())
			 on conflict (kind, tmdb_id) do update set
			   title = excluded.title, original_title = excluded.original_title, original_language = excluded.original_language,
			   overview = excluded.overview, poster_path = excluded.poster_path, backdrop_path = excluded.backdrop_path,
			   release_date = excluded.release_date, genre_ids = excluded.genre_ids, popularity = excluded.popularity,
			   vote_average = excluded.vote_average, vote_count = excluded.vote_count, fetched_at = now()`,
			t.Kind, t.ID, t.Title, t.OriginalTitle, t.OriginalLanguage, t.Overview, t.PosterPath, t.BackdropPath,
			t.ReleaseDate, t.GenreIDs, t.Popularity, t.VoteAverage, t.VoteCount)
	}
}
