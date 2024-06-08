// Package stats sums up a person's diary: how much, what kinds, in which
// languages, and what they rated highest.
package stats

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

type Count struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type Month struct {
	Month string `json:"month"` // YYYY-MM
	Count int    `json:"count"`
}

type Rated struct {
	tmdb.Title
	Stars int `json:"stars"`
}

type Summary struct {
	Movies       int     `json:"movies"`
	Shows        int     `json:"shows"`
	Episodes     int     `json:"episodes"`
	Rewatches    int     `json:"rewatches"`
	ThisYear     int     `json:"this_year"`
	ThisMonth    int     `json:"this_month"`
	Ratings      int     `json:"ratings"`
	AverageStars float64 `json:"average_stars"`
	Genres       []Count `json:"genres"`
	Languages    []Count `json:"languages"`
	Decades      []Count `json:"decades"`
	ByMonth      []Month `json:"by_month"`
	HighestRated []Rated `json:"highest_rated"`
	FirstWatched string  `json:"first_watched"`
	DiaryEntries int     `json:"diary_entries"`
}

type Service struct {
	db      *pgxpool.Pool
	auth    *auth.Service
	catalog *catalog.Service
}

func New(db *pgxpool.Pool, a *auth.Service, c *catalog.Service) *Service {
	return &Service{db: db, auth: a, catalog: c}
}

func (s *Service) Summary(ctx context.Context, userID int64, year int) (Summary, error) {
	out := Summary{Genres: []Count{}, Languages: []Count{}, Decades: []Count{}, ByMonth: []Month{}, HighestRated: []Rated{}}
	yearFilter := ` and ($2 = 0 or extract(year from d.watched_on) = $2)`

	err := s.db.QueryRow(ctx,
		`select count(*) filter (where d.kind = 'movie'),
		        count(*) filter (where d.kind = 'tv'),
		        count(*),
		        count(*) - count(distinct (d.kind, d.tmdb_id)),
		        count(*) filter (where extract(year from d.watched_on) = extract(year from current_date)),
		        count(*) filter (where date_trunc('month', d.watched_on) = date_trunc('month', current_date)),
		        coalesce(to_char(min(d.watched_on), 'YYYY-MM-DD'), '')
		 from diary d where d.user_id = $1`+yearFilter, userID, year).
		Scan(&out.Movies, &out.Shows, &out.DiaryEntries, &out.Rewatches, &out.ThisYear, &out.ThisMonth, &out.FirstWatched)
	if err != nil {
		return out, err
	}
	if err := s.db.QueryRow(ctx, `select count(*) from episode_progress where user_id = $1`, userID).Scan(&out.Episodes); err != nil {
		return out, err
	}
	if err := s.db.QueryRow(ctx, `select count(*), coalesce(avg(stars), 0) from ratings where user_id = $1`, userID).Scan(&out.Ratings, &out.AverageStars); err != nil {
		return out, err
	}

	// Genres, languages and decades come from the cached title rows of what
	// was watched; a title never fetched just does not count.
	rows, err := s.db.Query(ctx,
		`select g.name, count(*) from diary d
		 join titles t on t.kind = d.kind and t.tmdb_id = d.tmdb_id
		 join lateral unnest(t.genre_ids) as gid on true
		 join genres g on g.id = gid and g.kind = d.kind
		 where d.user_id = $1`+yearFilter+` group by g.name order by count(*) desc, g.name limit 8`, userID, year)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var c Count
		if err := rows.Scan(&c.Name, &c.Count); err != nil {
			rows.Close()
			return out, err
		}
		c.Key = c.Name
		out.Genres = append(out.Genres, c)
	}
	rows.Close()

	rows, err = s.db.Query(ctx,
		`select t.original_language, coalesce(l.english_name, t.original_language), count(*) from diary d
		 join titles t on t.kind = d.kind and t.tmdb_id = d.tmdb_id
		 left join languages l on l.code = t.original_language
		 where d.user_id = $1`+yearFilter+` group by 1, 2 order by count(*) desc limit 8`, userID, year)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var c Count
		if err := rows.Scan(&c.Key, &c.Name, &c.Count); err != nil {
			rows.Close()
			return out, err
		}
		out.Languages = append(out.Languages, c)
	}
	rows.Close()

	rows, err = s.db.Query(ctx,
		`select (left(t.release_date, 3) || '0s') as decade, count(*) from diary d
		 join titles t on t.kind = d.kind and t.tmdb_id = d.tmdb_id
		 where d.user_id = $1 and length(t.release_date) >= 4`+yearFilter+` group by 1 order by 1`, userID, year)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var c Count
		if err := rows.Scan(&c.Key, &c.Count); err != nil {
			rows.Close()
			return out, err
		}
		c.Name = c.Key
		out.Decades = append(out.Decades, c)
	}
	rows.Close()

	rows, err = s.db.Query(ctx,
		`select to_char(date_trunc('month', watched_on), 'YYYY-MM'), count(*) from diary d
		 where d.user_id = $1 and d.watched_on >= current_date - interval '12 months'`+yearFilter+` group by 1 order by 1`, userID, year)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var m Month
		if err := rows.Scan(&m.Month, &m.Count); err != nil {
			rows.Close()
			return out, err
		}
		out.ByMonth = append(out.ByMonth, m)
	}
	rows.Close()

	// For one year, only what was watched that year counts as its best.
	rows, err = s.db.Query(ctx,
		`select r.kind, r.tmdb_id, r.stars from ratings r
		 where r.user_id = $1 and ($2 = 0 or exists (
		   select 1 from diary d where d.user_id = r.user_id and d.kind = r.kind and d.tmdb_id = r.tmdb_id and extract(year from d.watched_on) = $2))
		 order by r.stars desc, r.rated_at desc limit 6`, userID, year)
	if err != nil {
		return out, err
	}
	type pick struct {
		kind  string
		id    int
		stars int
	}
	picks := []pick{}
	for rows.Next() {
		var p pick
		if err := rows.Scan(&p.kind, &p.id, &p.stars); err != nil {
			rows.Close()
			return out, err
		}
		picks = append(picks, p)
	}
	rows.Close()
	for _, p := range picks {
		if t, err := s.catalog.Title(ctx, p.kind, p.id); err == nil {
			out.HighestRated = append(out.HighestRated, Rated{Title: t, Stars: p.stars})
		}
	}
	return out, nil
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats", s.auth.Require(s.handle))
}

func (s *Service) handle(w http.ResponseWriter, r *http.Request) {
	year := 0
	if y := r.URL.Query().Get("year"); y != "" {
		if t, err := time.Parse("2006", y); err == nil {
			year = t.Year()
		}
	}
	out, err := s.Summary(r.Context(), auth.UserFrom(r.Context()).ID, year)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not add things up")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
