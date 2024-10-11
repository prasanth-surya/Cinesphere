package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port        int
	DatabaseURL string
	TMDBKey     string
	CookieKey   string
	Country     string
	Dev         bool

	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	AppURL             string
}

func Load() (Config, error) {
	c := Config{
		Port:        8090,
		DatabaseURL: os.Getenv("DATABASE_URL"),
		TMDBKey:     os.Getenv("TMDB_API_KEY"),
		CookieKey:   os.Getenv("COOKIE_KEY"),
		Country:     os.Getenv("COUNTRY"),
		Dev:         os.Getenv("APP_ENV") != "production",

		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
		AppURL:             os.Getenv("APP_URL"),
	}
	if c.AppURL == "" {
		c.AppURL = "http://localhost:4174"
	}
	if c.GoogleRedirectURL == "" {
		c.GoogleRedirectURL = c.AppURL + "/api/auth/google/callback"
	}
	if c.Country == "" {
		c.Country = "IN"
	}
	if p := os.Getenv("PORT"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil {
			return c, fmt.Errorf("PORT: %w", err)
		}
		c.Port = n
	}
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL is required")
	}
	return c, nil
}
