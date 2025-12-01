all: roli

roli:
	CGO_ENABLED=0 go build -ldflags '-s -w -extldflags "-static"' -o roli main.go

start-app:
	# Install reflex with 'go install github.com/cespare/reflex@latest'
	# Install godotenv with 'go install github.com/joho/godotenv/cmd/godotenv@latest'
	reflex -s -r '\.go$$' -- godotenv -f .env go run main.go

start-worker:
	reflex -s -r '\.go$$' -- godotenv -f .env go run worker/main.go

start-view:
	# Install reflex with 'go install github.com/cespare/reflex@latest'
	reflex -r '\.qtpl$$' -- templ generate

db-migrate:
	migrate -path migrations -database "postgres://127.0.0.1/roli?sslmode=disable" up

db-seed:
	psql roli < internal/database/seed.sql

db-schema-dump:
	pg_dump --schema-only -O roli | grep -v -E "^\\\\restrict" | grep -v -E "^\\\\unrestrict" > internal/database/schema.sql

sqlc-gen:
	sqlc generate

.PHONY: roli start-app start-view db-migrate db-schema-dump sqlc-gen
