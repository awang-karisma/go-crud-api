# Project Structure

## Directory Layout

```
/workspaces/src/crud-api/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go               # Configuration management
│   ├── database/
│   │   └── postgres.go             # Database connection and pool
│   ├── handlers/
│   │   ├── health.go               # Health check handler
│   │   └── crud.go                 # CRUD example handlers
│   ├── models/
│   │   └── crud.go                 # Data models/entities
│   ├── repository/
│   │   └── crud_repository.go      # Database operations
│   └── routes/
│       └── routes.go               # Route definitions (file-based routing)
├── migrations/
│   ├── 001_create_table.sql        # Up migration
│   └── 001_create_table.down.sql   # Down migration
├── docs/
│   ├── swagger.json                # Generated Swagger docs
│   └── swagger.yaml                # Generated Swagger docs
├── .env                             # Environment variables
├── .env.example                     # Environment template
├── go.mod                           # Go module definition
├── go.sum                           # Go dependencies
├── Makefile                         # Build and task automation
└── README.md                        # Project documentation
```

## Key Design Decisions

- **cmd/**: Application entry points only
- **internal/**: Private application code (not importable externally)
- **internal/**: Separation of concerns - handlers, models, repository, routes
- **migrations/**: Database migration files for golang-migrate
- **docs/**: Auto-generated Swagger documentation
