.PHONY: all build test test-coverage test-race lint migrate-up migrate-down migrate-create run dev swagger-gen clean

# Build
build:
	go build -o bin/server ./cmd/server

# Test
test:
	go test ./... -v -coverprofile=coverage.out

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-race:
	go test -race ./...

# Lint
lint:
	golangci-lint run ./...

# Database
migrate-up:
	migrate -path migrations -database "$$DATABASE_URL" up

migrate-down:
	migrate -path migrations -database "$$DATABASE_URL" down

migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

# Run
run: build
	./bin/server

dev:
	air

# Swagger
swagger-gen:
	swag init

# Clean
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html
