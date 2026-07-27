.PHONY: generate build run clean db-up db-down migrate-up migrate-down

# Database URL
DB_URL ?= postgres://postgres:postgres@localhost:5432/transactiondb?sslmode=disable

# Generate code from OpenAPI spec and SQL queries
generate:
	@echo "Generating oapi-codegen..."
	oapi-codegen -config api/generate.yaml api/openapi.yaml
	@echo "Generating sqlc..."
	sqlc generate -f script/sqlc.yaml
	@echo "Code generation complete!"

# Build the application
build: generate
	go build -o bin/api main.go

# Run the application
run: build
	./bin/api

# Start PostgreSQL with Docker
db-up:
	docker run -d --name transaction-postgres \
		-e POSTGRES_DB=transactiondb \
		-e POSTGRES_USER=postgres \
		-e POSTGRES_PASSWORD=postgres \
		-p 5432:5432 \
		postgres:16-alpine

# Stop PostgreSQL
db-down:
	docker stop transaction-postgres || true
	docker rm transaction-postgres || true

# Run migrations up
migrate-up:
	migrate -path db/migrations -database "$(DB_URL)" up

# Rollback migrations
migrate-down:
	migrate -path db/migrations -database "$(DB_URL)" down

# Create new migration
migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir db/migrations -seq $$name

# Clean generated files and binary
clean:
	rm -rf bin/
	rm -rf internal/api/
	rm -rf internal/db/

# Install required tools
install-tools:
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest