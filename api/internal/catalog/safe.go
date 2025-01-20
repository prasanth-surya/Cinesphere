package catalog

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

const certTTL = 30 * 24 * time.Hour

// Mode is how strict the person asked the catalogue to be.
type Mode int

const (
	Everything Mode = iota
	SafeOnly        // hide what is rated for adults
	KidsOnly        // show only what is certified for children
)

// SafeMode reads the switch from the cookie: "1" is safe, "kids" is kids.
func SafeMode(r *http.Request) bool { return Level(r) != Everything }

func Level(r *http.Request) Mode {
	c, err := r.Cookie("cs_safe")
	if err != nil {
		return Everything
	}
	switch c.Value {
	case "1":
		return SafeOnly
	case "kids":
		return KidsOnly
	}
	return Everything
}

// Safe applies the strictest mode the request asked for. Safe drops titles
// rated for adults or flagged adult, keeping the unrated; kids keeps only
// titles certified for children. Certificates are read once per title and
// kept for a month.
func (s *Service) Safe(ctx context.Context, titles []tmdb.Title) []tmdb.Title {
	return s.Filter(ctx, SafeOnly, titles)
}

func (s *Service) Filter(ctx context.Context, mode Mode, titles []tmdb.Title) []tmdb.Title {
	if len(titles) == 0 || mode == Everything {
		return titles
	}
	certs := s.certifications(ctx, titles)
	out := make([]tmdb.Title, 0, len(titles))
	for _, t := range titles {
		cert := certs[key(t.Kind, t.ID)]
		if t.Adult {
			continue
		}
		if mode == KidsOnly && !tmdb.KidRated(cert) {
			continue
		}
		if mode == SafeOnly && tmdb.AdultRated(cert) {
			continue
		}
		out = append(out, t)
	}
	return out
}

func key(kind string, id int) string { return kind + ":" + itoa(id) }

func (s *Service) certifications(ctx context.Context, titles []tmdb.Title) map[string]string {
	certs := map[string]string{}
	var missing []tmdb.Title
	for _, t := range titles {
		var cert string
		var at *time.Time
		err := s.db.QueryRow(ctx, `select certification, cert_at from titles where kind = $1 and tmdb_id = $2`, t.Kind, t.ID).Scan(&cert, &at)
		if err == nil && at != nil && time.Since(*at) < certTTL {
			certs[key(t.Kind, t.ID)] = cert
			continue
		}
		missing = append(missing, t)
	}
	if len(missing) == 0 {
		return certs
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	for _, t := range missing {
		wg.Add(1)
		go func(t tmdb.Title) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			cert, err := s.tmdb.Certification(ctx, t.Kind, t.ID)
			if err != nil {
				return
			}
			s.db.Exec(ctx, `update titles set certification = $3, cert_at = now() where kind = $1 and tmdb_id = $2`, t.Kind, t.ID, cert)
			mu.Lock()
			certs[key(t.Kind, t.ID)] = cert
			mu.Unlock()
		}(t)
	}
	wg.Wait()
	return certs
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// Mark is Filter for paged lists: a title the mode hides stays in its
// slot, blanked, with the certificate that hid it, so a page keeps its
// shape and says why a slot is empty. The count of hidden slots comes back too.
func (s *Service) Mark(ctx context.Context, mode Mode, titles []tmdb.Title) ([]tmdb.Title, int) {
	if len(titles) == 0 || mode == Everything {
		return titles, 0
	}
	certs := s.certifications(ctx, titles)
	out := make([]tmdb.Title, 0, len(titles))
	hidden := 0
	for _, t := range titles {
		cert := certs[key(t.Kind, t.ID)]
		hide := t.Adult || (mode == KidsOnly && !tmdb.KidRated(cert)) || (mode == SafeOnly && tmdb.AdultRated(cert))
		if hide {
			hidden++
			t = tmdb.Title{ID: t.ID, Kind: t.Kind, Hidden: true, Certification: cert}
		}
		out = append(out, t)
	}
	return out, hidden
}
