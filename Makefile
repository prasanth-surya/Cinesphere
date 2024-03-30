.PHONY: db api web test

db:
	docker compose -f deploy/compose.dev.yml up -d

api:
	cd api && go run ./cmd/server

web:
	cd web && pnpm dev

test:
	cd api && TEST_DATABASE_URL='postgres://cinesphere:cinesphere@127.0.0.1:5434/cinesphere_test?sslmode=disable' go test -p 1 ./...
	cd web && pnpm build
