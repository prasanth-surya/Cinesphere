package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/prasanth-surya/Cinesphere/api/internal/assistant"
	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/collections"
	"github.com/prasanth-surya/Cinesphere/api/internal/config"
	"github.com/prasanth-surya/Cinesphere/api/internal/db"
	"github.com/prasanth-surya/Cinesphere/api/internal/diary"
	"github.com/prasanth-surya/Cinesphere/api/internal/feedback"
	"github.com/prasanth-surya/Cinesphere/api/internal/home"
	"github.com/prasanth-surya/Cinesphere/api/internal/library"
	"github.com/prasanth-surya/Cinesphere/api/internal/notify"
	"github.com/prasanth-surya/Cinesphere/api/internal/profile"
	"github.com/prasanth-surya/Cinesphere/api/internal/social"
	"github.com/prasanth-surya/Cinesphere/api/internal/stats"
	"github.com/prasanth-surya/Cinesphere/api/internal/suggest"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	authSvc := auth.New(pool)
	authSvc.Routes(mux, !cfg.Dev)
	authSvc.GoogleRoutes(mux, &auth.Google{
		ClientID: cfg.GoogleClientID, ClientSecret: cfg.GoogleClientSecret,
		RedirectURL: cfg.GoogleRedirectURL, AppURL: cfg.AppURL,
	}, !cfg.Dev)
	client := tmdb.New(cfg.TMDBKey)
	cat := catalog.New(pool, client).WithCountry(cfg.Country)
	cat.Routes(mux)
	prof := profile.New(pool, authSvc)
	prof.Routes(mux)
	library.New(pool, authSvc, cat).Routes(mux)
	diary.New(pool, authSvc, cat).Routes(mux)
	collections.New(pool, authSvc, cat).Routes(mux)
	stats.New(pool, authSvc, cat).Routes(mux)
	feedback.New(pool, authSvc).Routes(mux)
	notifier := notify.New(pool, authSvc, cat)
	notifier.Routes(mux)
	social.New(pool, authSvc, cat).WithNotifier(notifier).Routes(mux)
	suggest.New(pool, authSvc, cat, prof).Routes(mux)
	assistant.New(pool, authSvc, cat, prof, client).Routes(mux)
	homeSvc := home.New(pool, authSvc, cat, prof, client, cfg.Country)
	homeSvc.Routes(mux)
	if cfg.TMDBKey != "" {
		go homeSvc.Art(ctx) // warm the tile pictures so onboarding never waits
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	addr := ":" + strconv.Itoa(cfg.Port)
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
