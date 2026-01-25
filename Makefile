.PHONY: all build test test-coverage test-race lint migrate-up migrate-down migrate-create run dev swagger-gen clean pre-commit-install lint-install hooks-install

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
	$(shell go env GOPATH)/bin/golangci-lint run ./...

# Database
migrate-up:
	go run ./cmd/server

migrate-down:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate -path migrations -database "$$DATABASE_URL" down

migrate-create:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate create -ext sql -dir migrations -seq $(name)

# Run
run: build
	./bin/server

dev:
	air -c .air.toml
# Swagger
swagger-gen:
	swag init -g ./cmd/server/main.go -o docs/

# Clean
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Pre-commit hook
pre-commit-install:
	-cp scripts/pre-commit .git/hooks/pre-commit
	chmod +x .git/hooks/pre-commit
	echo "Pre-commit hook installed!"

# Git hooks
hooks-install:
	chmod +x scripts/*
	-cp scripts/post-checkout .git/hooks/post-checkout
	-cp scripts/pre-commit .git/hooks/pre-commit
	echo "Git hooks installed!"
