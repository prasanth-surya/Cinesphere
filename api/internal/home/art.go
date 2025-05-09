package home

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
	"github.com/prasanth-surya/Cinesphere/api/internal/profile"
	"github.com/prasanth-surya/Cinesphere/api/internal/suggest"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

// Art is a backdrop for every tile a person can pick: genres, moods and
// storytelling styles. Built once a day from the most popular titles.
type Art struct {
	Genres   map[string]string `json:"genres"`
	Moods    map[string]string `json:"moods"`
	Styles   map[string]string `json:"styles"`
	Complete bool              `json:"complete"` // false while a burst left holes; the web asks again soon
}

func (s *Service) Art(ctx context.Context) (Art, error) {
	s.artMu.Lock()
	if s.art != nil && time.Since(s.artAt) < 24*time.Hour {
		a := *s.art
		s.artMu.Unlock()
		return a, nil
	}
	s.artMu.Unlock()

	art := Art{Genres: map[string]string{}, Moods: map[string]string{}, Styles: map[string]string{}}
	var mu sync.Mutex
	used := map[string]bool{} // no two tiles get the same frame
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	fetch := func(kind string, into map[string]string, key string, params func() tmdb.DiscoverParams, pick int) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			p := params()
			if len(p.Genres) == 0 && len(p.Keywords) == 0 {
				return
			}
			page, err := s.tmdb.Discover(ctx, kind, p)
			if err != nil {
				// TMDB sometimes refuses a burst; try again after a breath, twice.
				for try := 1; err != nil && try <= 2; try++ {
					time.Sleep(time.Duration(try) * time.Second)
					page, err = s.tmdb.Discover(ctx, kind, p)
				}
				if err != nil {
					return
				}
			}
			var withArt []string
			for _, t := range page.Results {
				if t.BackdropPath != "" {
					withArt = append(withArt, t.BackdropPath)
				}
			}
			if len(withArt) == 0 {
				return
			}
			mu.Lock()
			chosen := withArt[pick%len(withArt)]
			for i := range withArt {
				if c := withArt[(pick+i)%len(withArt)]; !used[c] {
					chosen = c
					break
				}
			}
			used[chosen] = true
			into[key] = chosen
			mu.Unlock()
		}()
	}
	// Movie genres first; the genres only series have come from series.
	seen := map[int]bool{}
	for _, kind := range []string{"movie", "tv"} {
		genres, _ := s.catalog.Genres(ctx, kind)
		for _, g := range genres {
			if seen[g.ID] {
				continue
			}
			seen[g.ID] = true
			id, kind := g.ID, kind
			fetch(kind, art.Genres, strconv.Itoa(id), func() tmdb.DiscoverParams {
				return tmdb.DiscoverParams{Genres: []int{id}, SortBy: "popularity.desc", MinVotes: 300}
			}, id%3)
		}
	}
	for i, mood := range suggest.MoodList {
		mood := mood
		fetch("movie", art.Moods, mood.Key, func() tmdb.DiscoverParams {
			// The picture comes from the mood's defining genre (romance for
			// romantic, not the comedies it also allows) and from a title
			// many people know, not whatever is popular this week.
			p := tmdb.DiscoverParams{Genres: mood.Genres[:1], YearTo: mood.YearTo, SortBy: "vote_count.desc", MinVotes: 1000}
			if len(mood.Keywords) > 0 {
				p.Keywords = s.catalog.KeywordIDs(ctx, mood.Keywords...)
			}
			return p
		}, i)
	}
	for i, style := range profile.Styles {
		style := style
		fetch("movie", art.Styles, style, func() tmdb.DiscoverParams {
			return tmdb.DiscoverParams{Keywords: s.styles.For(ctx, []string{style}), SortBy: "popularity.desc", MinVotes: 300}
		}, i)
	}
	wg.Wait()

	// A full set is good for a day. A set with holes, which happens when
	// TMDB refuses a burst, is tried again a few minutes later.
	at := time.Now()
	art.Complete = len(art.Genres) >= len(seen) && len(art.Moods) >= len(profile.Moods) && len(art.Styles) >= len(profile.Styles)
	if !art.Complete {
		at = at.Add(-24*time.Hour + 3*time.Minute)
	}
	s.artMu.Lock()
	s.art, s.artAt = &art, at
	s.artMu.Unlock()
	return art, nil
}

func (s *Service) handleArt(w http.ResponseWriter, r *http.Request) {
	art, err := s.Art(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "could not load the pictures")
		return
	}
	httpx.JSON(w, http.StatusOK, art)
}
