package home

import (
	"context"
	"sync"

	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

// The storytelling styles from onboarding, as the TMDB keywords that mean
// roughly the same thing. Looked up once per process and kept.
var styleWords = map[string][]string{
	"mind-bending":       {"mind-bending", "psychological thriller", "surrealism"},
	"twists":             {"plot twist", "twist ending", "unreliable narrator"},
	"slow-burn":          {"slow burn", "slow cinema", "character study"},
	"emotional":          {"tearjerker", "grief", "family drama"},
	"complex-characters": {"character study", "anti-hero", "moral ambiguity"},
	"realistic":          {"realism", "based on true story", "social realism"},
	"dark":               {"dark comedy", "dystopia", "neo-noir"},
	"nonlinear":          {"nonlinear timeline", "time loop", "time travel"},
	"world-building":     {"epic", "alternate world", "space opera"},
	"visual":             {"visually stunning", "stylized", "animation"},
	"character-driven":   {"character study", "coming of age", "ensemble cast"},
	"fast-paced":         {"heist", "chase", "race against time"},
}

type styleKeywords struct {
	mu   sync.Mutex
	ids  map[string][]int
	tmdb *tmdb.Client
}

func newStyleKeywords(c *tmdb.Client) *styleKeywords {
	return &styleKeywords{ids: map[string][]int{}, tmdb: c}
}

// For returns the keyword ids behind the given styles, resolving any it
// has not seen yet. A style with no known keywords is simply skipped.
func (s *styleKeywords) For(ctx context.Context, styles []string) []int {
	out := []int{}
	for _, style := range styles {
		words, ok := styleWords[style]
		if !ok {
			continue
		}
		s.mu.Lock()
		ids, done := s.ids[style]
		s.mu.Unlock()
		if !done {
			ids, _ = s.tmdb.KeywordIDs(ctx, words...)
			s.mu.Lock()
			s.ids[style] = ids
			s.mu.Unlock()
		}
		out = append(out, ids...)
	}
	return out
}
