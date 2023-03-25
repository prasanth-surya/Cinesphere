.PHONY: db api web

db:
	docker compose -f deploy/compose.dev.yml up -d

api:
	cd api && go run ./cmd/server

web:
	cd web && pnpm dev
