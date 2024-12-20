package catalog

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

const certTTL = 30 * 24 * time.Hour

// SafeMode is on when the person switched it on in the top bar.
func SafeMode(r *http.Request) bool {
	c, err := r.Cookie("cs_safe")
	return err == nil && c.Value == "1"
}

// Safe drops titles rated for adults, or flagged adult by TMDB, and keeps
// the rest, including titles nobody has rated. Certificates are read once
// per title and kept for a month.
func (s *Service) Safe(ctx context.Context, titles []tmdb.Title) []tmdb.Title {
	if len(titles) == 0 {
		return titles
	}
	certs := s.certifications(ctx, titles)
	out := make([]tmdb.Title, 0, len(titles))
	for _, t := range titles {
		if t.Adult || tmdb.AdultRated(certs[key(t.Kind, t.ID)]) {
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
