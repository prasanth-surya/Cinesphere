package tmdb

import (
	"context"
	"fmt"
)

// Certification is a title's age rating, from India first, then the US,
// then the UK, or "" when nobody has rated it.
func (c *Client) Certification(ctx context.Context, kind string, id int) (string, error) {
	byCountry := map[string]string{}
	if kind == "tv" {
		var raw struct {
			Results []struct {
				Country string `json:"iso_3166_1"`
				Rating  string `json:"rating"`
			} `json:"results"`
		}
		if err := c.get(ctx, fmt.Sprintf("/tv/%d/content_ratings", id), nil, &raw); err != nil {
			return "", err
		}
		for _, r := range raw.Results {
			if r.Rating != "" {
				byCountry[r.Country] = r.Rating
			}
		}
	} else {
		var raw struct {
			Results []struct {
				Country string `json:"iso_3166_1"`
				Dates   []struct {
					Certification string `json:"certification"`
				} `json:"release_dates"`
			} `json:"results"`
		}
		if err := c.get(ctx, fmt.Sprintf("/movie/%d/release_dates", id), nil, &raw); err != nil {
			return "", err
		}
		for _, r := range raw.Results {
			for _, d := range r.Dates {
				if d.Certification != "" {
					byCountry[r.Country] = d.Certification
				}
			}
		}
	}
	for _, country := range []string{"IN", "US", "GB"} {
		if v := byCountry[country]; v != "" {
			return v, nil
		}
	}
	return "", nil
}

// AdultRated says whether a certificate means adults only.
func AdultRated(cert string) bool {
	switch cert {
	case "A", "S", "R", "NC-17", "X", "18", "R18", "TV-MA", "NC17":
		return true
	}
	return false
}

// KidRated says whether a certificate means suitable for children on its own.
func KidRated(cert string) bool {
	switch cert {
	case "U", "U/A 7+", "UA 7+", "G", "PG", "TV-Y", "TV-Y7", "TV-G", "TV-PG", "Uc", "0+", "6+", "7+":
		return true
	}
	return false
}
