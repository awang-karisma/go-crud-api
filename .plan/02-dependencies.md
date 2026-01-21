# Dependencies

## Required Go Modules

### Core Framework
- **github.com/gofiber/fiber/v2** - Web framework for Go (v2.x)
  - Fast, zero allocations, extensible
  - Built-in routing, middleware, etc.

### Database
- **github.com/lib/pq** - Pure Go PostgreSQL driver
  - Standard PostgreSQL driver for database/sql
- **github.com/golang-migrate/migrate/v4** - Database migration tool
  - Supports SQL files, multiple databases
- **github.com/jmoiron/sqlx** - Extended database/sql
  - Named queries, struct mapping

### Configuration
- **github.com/joho/godotenv** - Environment variable loader
  - Loads .env file into environment

### Documentation
- **github.com/swaggo/swag/cmd/swag** - Swagger documentation generator
  - Generates Swagger from Go comments
- **github.com/swaggo/fiber-swagger** - Fiber middleware for Swagger
  - Serves Swagger UI at /swagger/index.html

### Validation
- **github.com/go-playground/validator/v10** - Request validation
  - Struct tag-based validation

### Testing
- **github.com/stretchr/testify** - Testing utilities
  - Assertions, mocks, suite
- **github.com/testcontainers/testcontainers-go** - Container-based testing
  - PostgreSQL test containers

### Utilities
- **github.com/google/uuid** - UUID generation
- **github.com/asaskevich/govalidator** - String validation

## Installation Commands

```bash
# Initialize Go module
go mod init github.com/username/crud-api

# Add dependencies
go get github.com/gofiber/fiber/v2@latest
go get github.com/lib/pq@latest
go get github.com/golang-migrate/migrate/v4@latest
go get github.com/jmoiron/sqlx@latest
go get github.com/joho/godotenv@latest
go get github.com/swaggo/swag/cmd/swag@latest
go get github.com/swaggo/fiber-swagger@latest
go get github.com/go-playground/validator/v10@latest
go get github.com/stretchr/testify@latest
go get github.com/google/uuid@latest

# Install swag CLI for swagger generation
go install github.com/swaggo/swag/cmd/swag@latest

# Install golang-migrate CLI
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.1/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/
```

## Version Compatibility

- Go 1.21+
- Fiber v2.x
- golang-migrate v4.x
- PostgreSQL 14+
