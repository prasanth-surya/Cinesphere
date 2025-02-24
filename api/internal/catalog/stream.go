package catalog

import (
	"context"
	"sync"
	"time"

	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

const (
	pageSize     = 20
	streamTTL    = 15 * time.Minute
	readsPerCall = 12 // TMDB pages one request may walk before answering
)

// A stream is one list under one mode, walked from TMDB page by page
// with the hidden titles dropped, so our own pages can be cut exactly.
type stream struct {
	mu      sync.Mutex
	at      time.Time
	items   []tmdb.Title
	next    int // next TMDB page to read
	seen    int // TMDB pages read so far
	total   int // TMDB's total_results, for the estimate
	tmdbMax int // TMDB's total_pages
	done    bool
}

type streams struct {
	mu sync.Mutex
	m  map[string]*stream
}

func (ss *streams) get(key string) *stream {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	if ss.m == nil {
		ss.m = map[string]*stream{}
	}
	if len(ss.m) > 300 {
		for k, s := range ss.m {
			if time.Since(s.at) > streamTTL {
				delete(ss.m, k)
			}
		}
	}
	s, ok := ss.m[key]
	if !ok || time.Since(s.at) > streamTTL {
		s = &stream{next: 1}
		ss.m[key] = s
	}
	s.at = time.Now()
	return s
}

// Paged serves page n of a list under the given mode. With nothing to
// hide it is TMDB's own page. Otherwise it walks TMDB's pages in order,
// keeps what the mode allows, and cuts exact pages of twenty, remembering
// the walk for a while so the next page costs little.
func (s *Service) Paged(ctx context.Context, mode Mode, key string, n int, fetch func(page int) (tmdb.Page, error)) (tmdb.Page, error) {
	if n < 1 {
		n = 1
	}
	if mode == Everything {
		return fetch(n)
	}
	st := s.streams.get(key + "|" + modeName(mode))
	st.mu.Lock()
	defer st.mu.Unlock()
	need := n * pageSize
	for reads := 0; len(st.items) < need && !st.done && reads < readsPerCall; reads++ {
		page, err := fetch(st.next)
		if err != nil {
			if st.seen == 0 {
				return page, err
			}
			break
		}
		st.seen++
		st.next++
		st.total, st.tmdbMax = page.TotalResults, page.TotalPages
		st.items = append(st.items, s.Filter(ctx, mode, page.Results)...)
		if len(page.Results) == 0 || st.next > page.TotalPages {
			st.done = true
		}
	}
	out := tmdb.Page{Page: n, Results: []tmdb.Title{}}
	from := (n - 1) * pageSize
	if from < len(st.items) {
		to := min(from+pageSize, len(st.items))
		out.Results = append(out.Results, st.items[from:to]...)
	}
	// How many pages there are: exact once the walk is over, otherwise
	// TMDB's total scaled by how much has survived so far.
	if st.done {
		out.TotalResults = len(st.items)
	} else if st.seen > 0 {
		out.TotalResults = int(float64(st.total) * float64(len(st.items)) / float64(st.seen*pageSize))
		if out.TotalResults < len(st.items) {
			out.TotalResults = len(st.items)
		}
	}
	out.TotalPages = (out.TotalResults + pageSize - 1) / pageSize
	if out.TotalPages < n && len(out.Results) > 0 {
		out.TotalPages = n
	}
	return out, nil
}

func modeName(m Mode) string {
	switch m {
	case SafeOnly:
		return "safe"
	case KidsOnly:
		return "kids"
	}
	return "all"
}
