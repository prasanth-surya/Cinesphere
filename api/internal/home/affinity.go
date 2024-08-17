package home

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Affinity is what the ratings say about genres: +1 per star above three,
// -1 per star below, summed over everything rated, then squashed so one
// very loved genre does not drown the rest.
type Affinity map[int]float64

func loadAffinity(ctx context.Context, db *pgxpool.Pool, userID int64) Affinity {
	out := Affinity{}
	rows, err := db.Query(ctx,
		`select gid, sum(r.stars - 3) from ratings r
		 join titles t on t.kind = r.kind and t.tmdb_id = r.tmdb_id
		 join lateral unnest(t.genre_ids) as gid on true
		 where r.user_id = $1 group by gid`, userID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var gid int
		var sum float64
		if rows.Scan(&gid, &sum) == nil {
			out[gid] = squash(sum)
		}
	}
	return out
}

// squash maps any total onto -2..2.
func squash(x float64) float64 {
	if x > 4 {
		return 2
	}
	if x < -4 {
		return -2
	}
	return x / 2
}

func (a Affinity) of(genres []int) float64 {
	s := 0.0
	for _, g := range genres {
		s += a[g]
	}
	return s
}
