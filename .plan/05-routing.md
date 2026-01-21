# File-Based Routing

## Route Structure

```
/                           # Root
├── /health                 # Health check endpoint
├── /api
│   └── /crud-example
│       ├── GET             # List all items
│       ├── POST            # Create new item
│       └── /:id
│           ├── GET         # Get single item
│           ├── PUT         # Update item
│           └── DELETE      # Delete item
└── /swagger
    └── /index.html         # Swagger UI
```

## Route Implementation

### internal/routes/routes.go

```go
package routes

import (
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/swagger"

    "github.com/username/crud-api/internal/handlers"
    "github.com/username/crud-api/internal/database"
)

func SetupRoutes(app *fiber.App, db *database.DB) {
    // Health check
    app.Get("/health", handlers.HealthCheck)

    // API group
    api := app.Group("/api")

    // CRUD example routes
    crud := api.Group("/crud-example")
    crud.Get("/", handlers.ListCrudItems(db))
    crud.Post("/", handlers.CreateCrudItem(db))
    crud.Get("/:id", handlers.GetCrudItem(db))
    crud.Put("/:id", handlers.UpdateCrudItem(db))
    crud.Delete("/:id", handlers.DeleteCrudItem(db))

    // Swagger documentation
    app.Get("/swagger/*", swagger.HandlerDefault)
}
```

## Handler Signatures

```go
package handlers

import (
    "github.com/gofiber/fiber/v2"
    "github.com/username/crud-api/internal/database"
)

// Health check
func HealthCheck(c *fiber.Ctx) error

// CRUD handlers
func ListCrudItems(db *database.DB) fiber.Handler
func CreateCrudItem(db *database.DB) fiber.Handler
func GetCrudItem(db *database.DB) fiber.Handler
func UpdateCrudItem(db *database.DB) fiber.Handler
func DeleteCrudItem(db *database.DB) fiber.Handler
```

## Request/Response Models

### internal/models/crud.go

```go
package models

import "time"

type CrudItem struct {
    ID          string    `json:"id" db:"id"`
    Name        string    `json:"name" db:"name"`
    Description string    `json:"description,omitempty" db:"description"`
    Status      string    `json:"status" db:"status"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type CreateCrudItemRequest struct {
    Name        string `json:"name" validate:"required,min=1,max=255"`
    Description string `json:"description" validate:"max=1000"`
    Status      string `json:"status" validate:"omitempty,oneof=active inactive pending"`
}

type UpdateCrudItemRequest struct {
    Name        string `json:"name" validate:"omitempty,min=1,max=255"`
    Description string `json:"description" validate:"omitempty,max=1000"`
    Status      string `json:"status" validate:"omitempty,oneof=active inactive pending"`
}

type ApiResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Error   string      `json:"error,omitempty"`
    Meta    *Meta       `json:"meta,omitempty"`
}

type Meta struct {
    Page       int `json:"page"`
    PerPage    int `json:"per_page"`
    Total      int `json:"total"`
    TotalPages int `json:"total_pages"`
}
```
