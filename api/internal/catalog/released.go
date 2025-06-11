package catalog

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/prasanth-surya/Cinesphere/api/internal/httpx"
)

// NotOutError says a title cannot have been watched yet.
type NotOutError struct {
	Title string
	Date  time.Time
}

func (e *NotOutError) Error() string {
	if e.Date.IsZero() {
		return e.Title + " is not out yet"
	}
	return e.Title + " is not out until " + e.Date.Format("2 Jan 2006")
}

// Statuses TMDB gives a title that is still being made.
var unmade = map[string]bool{"Rumored": true, "Planned": true, "In Production": true, "Post Production": true}

// Released checks a title is out before anyone records having seen it.
// A dated title is out once its date has passed. One with no date is
// judged by TMDB's status: a film in post production is not out; an old
// or obscure film with no date and no status is let through, since
// nobody rates those before they are made.
func (s *Service) Released(ctx context.Context, kind string, id int) error {
	t, err := s.Title(ctx, kind, id)
	if err != nil {
		return err
	}
	if t.ReleaseDate == "" {
		if e, err := s.Extras(ctx, kind, id); err == nil && unmade[e.Status] {
			return &NotOutError{Title: t.Title}
		}
		return nil
	}
	day, err := time.Parse("2006-01-02", t.ReleaseDate)
	if err != nil {
		return nil
	}
	if day.After(time.Now()) {
		return &NotOutError{Title: t.Title, Date: day}
	}
	return nil
}

// NotOut answers a request about an unreleased title, and says whether it did.
func NotOut(w http.ResponseWriter, err error) bool {
	var e *NotOutError
	if errors.As(err, &e) {
		httpx.Error(w, http.StatusConflict, e.Error())
		return true
	}
	return false
}
