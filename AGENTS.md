# AI Agent Prompts - Go Fiber CRUD API

## Implementation Summary

This project has been fully implemented with the following components:

### Implemented Features
- **HTTP Framework**: Fiber v2 with middleware (CORS, logger, recover)
- **Database**: PostgreSQL with sqlx ORM and golang-migrate migrations
- **Configuration**: Environment-based configuration via godotenv
- **Validation**: Request validation using go-playground/validator
- **Documentation**: Swagger UI via fiber-swagger
- **Testing**: Unit tests with testify for all handlers

### Project Structure
```
crud-api/
├── cmd/server/main.go           # Application entry point
├── internal/
│   ├── config/config.go         # Configuration management
│   ├── database/postgres.go     # Database connection
│   ├── handlers/
│   │   ├── crud.go              # CRUD handlers with swagger annotations
│   │   ├── health.go            # Health/liveness/readiness checks
│   │   ├── crud_test.go         # CRUD handler tests
│   │   └── health_test.go       # Health handler tests
│   ├── models/crud.go           # Data models and request/response types
│   ├── repository/crud_repository.go  # Database operations
│   └── routes/routes.go         # Route definitions
├── migrations/
│   ├── 001_create_table.up.sql
│   └── 001_create_table.down.sql
├── docs/                        # Swagger documentation
├── .env.example                 # Environment template
├── go.mod / go.sum              # Go modules
├── Makefile                     # Build and task automation
└── AGENTS.md                    # AI agent prompts
```

### Endpoints Implemented
- **GET** `/health` - Health check with database status
- **GET** `/health/live` - Liveness probe
- **GET** `/health/ready` - Readiness probe
- **GET** `/api/crud-example` - List all items (paginated)
- **POST** `/api/crud-example` - Create new item
- **GET** `/api/crud-example/:id` - Get item by ID
- **PUT** `/api/crud-example/:id` - Update item
- **DELETE** `/api/crud-example/:id` - Delete item
- **GET** `/swagger/index.html` - Swagger UI

## Project Summary

A production-ready Go Fiber REST API with PostgreSQL (Supabase), Swagger documentation, database migrations, and comprehensive testing.

### Quick Start
```bash
# Start development server
make dev

# Run tests
make test

# Generate swagger docs
make swagger-gen

# Run migrations
make migrate-up
```

### Key Endpoints
- **GET** `/health` - Health check with service status
- **GET** `/api/crud-example` - List all items
- **POST** `/api/crud-example` - Create new item
- **GET** `/api/crud-example/:id` - Get item by ID
- **PUT** `/api/crud-example/:id` - Update item
- **DELETE** `/api/crud-example/:id` - Delete item
- **Swagger UI** `/swagger/index.html`

---

## AI Agent Prompts

### 1. Adding New CRUD Endpoints

```
Add a new CRUD resource called "products" to this Go Fiber API.

Requirements:
1. Create model in internal/models/product.go
2. Create repository in internal/repository/product_repository.go
3. Create handler in internal/handlers/product.go
4. Add routes in internal/routes/routes.go
5. Create migration files in migrations/
6. Add swagger annotations to handlers
7. Write unit tests in internal/handlers/product_test.go
8. Update swagger docs (make swagger-gen)

Database schema for products:
- id: UUID (primary key)
- name: VARCHAR(255) NOT NULL
- description: TEXT
- price: DECIMAL(10,2) NOT NULL
- created_at: TIMESTAMP WITH TIME ZONE
- updated_at: TIMESTAMP WITH TIME ZONE
```

### 2. Adding Middleware

```
Add the following middleware to this Go Fiber API:

1. Request logging middleware (log method, path, duration, status)
2. Authentication middleware (Bearer token validation)
3. Rate limiting middleware (100 requests per minute)
4. CORS middleware (allow all origins for development)

Place middleware in internal/middleware/ directory.
```

### 3. Database Changes

```
I need to add a new column "category_id" (UUID) to the crud_example table.

Please:
1. Create new migration file in migrations/
2. Update internal/models/crud.go with the new field
3. Update repository methods if needed
4. Add validation if required
5. Test the migration
```

### 4. Writing Tests

```
Write unit tests for the handlers in internal/handlers/crud.go.

Requirements:
- Use testify for assertions
- Mock repository layer
- Test all success and error cases
- Achieve 90%+ code coverage
- Include table-driven tests where appropriate
```

### 5. Swagger Documentation

```
Update swagger documentation for the CRUD API.

Please:
1. Review all handler annotations
2. Add detailed descriptions for each endpoint
3. Document request/response schemas
4. Add example requests/responses
5. Include error response schemas
```

### 6. Bug Fix Template

```
Fix a bug where [describe the issue].

Expected behavior: [what should happen]
Actual behavior: [what currently happens]
Steps to reproduce: [how to trigger the bug]

The issue is in [file:function/line number if known].
```

### 7. Performance Optimization

```
Profile and optimize the CRUD API for better performance.

Focus on:
1. Database query optimization (add indexes, N+1 queries)
2. Response caching (implement Redis caching)
3. Connection pool tuning
4. Reduce memory allocations

Provide benchmarks before and after.
```

---

## Code Patterns

### Handler Pattern
```go
// Package: internal/handlers
// Naming: {resource}_test.go
// Use testify/mock for testing
```

### Repository Pattern
```go
// Package: internal/repository
// Methods: List, GetByID, Create, Update, Delete
// Use sqlx for query execution
```

### Model Pattern
```go
// Package: internal/models
// Struct tags: json, db, validate
// Separate request/response models
```

### Route Pattern
```go
// Package: internal/routes
// Group routes under /api
// Use fiber.Group() for organization
```

---

## Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| DB_HOST | PostgreSQL host | Yes |
| DB_PORT | PostgreSQL port (5432) | No |
| DB_USER | PostgreSQL user | Yes |
| DB_PASSWORD | PostgreSQL password | Yes |
| DB_NAME | Database name | Yes |
| DB_SSLMODE | SSL mode (require/disable) | No |
| PORT | Application port (3000) | No |
| ENV | Environment (development/production) | No |

---

## Common Tasks

### Running Locally
```bash
cp .env.example .env
# Edit .env with Supabase credentials
make migrate-up
make dev
```

### Running Tests
```bash
make test              # Run all tests
make test-race         # Run with race detector
make test-coverage     # Generate coverage report
```

### Database Operations
```bash
make migrate-up        # Run migrations
make migrate-down      # Rollback migrations
make migrate-create name=create_users_table
```

### Swagger
```bash
make swagger-gen       # Generate docs
# Access at /swagger/index.html
```

---

## Project Structure
```
├── cmd/server/main.go       # Entry point
├── internal/
│   ├── config/              # Configuration
│   ├── database/            # DB connection
│   ├── handlers/            # HTTP handlers
│   ├── middleware/          # Custom middleware
│   ├── models/              # Data models
│   ├── repository/          # DB operations
│   └── routes/              # Route definitions
├── migrations/              # DB migrations
├── docs/                    # Swagger docs
└── .env                     # Environment config
```
