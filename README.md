# Cinesphere

Find something to watch. Movies, series and TV shows in any language,
filtered by genre, with a watchlist, ratings and a quick "what should I
watch tonight" that asks three questions and picks a few for you.

Titles, posters and genres come from [TMDB](https://www.themoviedb.org/).

## Running it

You need Go 1.26, Node 22 with pnpm, Docker, and a free TMDB API key.

```sh
make db                       # Postgres in Docker on port 5434
cp api/.env.example api/.env  # then put your TMDB key in it
make api                      # http://localhost:8090
cd web && pnpm install && cd ..
make web                      # http://localhost:4174
```

The web dev server proxies `/api` to the Go server.

## Tests

```sh
cd api && TEST_DATABASE_URL='postgres://cinesphere:cinesphere@127.0.0.1:5434/cinesphere_test?sslmode=disable' go test -p 1 ./...
cd web && pnpm build
```

The API tests use a database of their own (`cinesphere_test`, made by
`make db`) and a fake TMDB, so no key is needed; `-p 1` keeps the packages
from treading on each other's rows.

## Layout

- `api/` Go service: sign in, catalogue (TMDB behind a Postgres cache),
  profile from onboarding, watchlist, ratings, suggestions.
- `web/` React app (Vite): browse and search, title pages, onboarding,
  watchlist, "tonight".
- `deploy/` Docker Compose for the dev database.
