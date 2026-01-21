# CRUD Module Template for AI Agents

This template provides comprehensive instructions for AI agents to generate CRUD (Create, Read, Update, Delete) modules in Go Fiber applications.

---

## 1. Overview

This template guides AI agents through creating production-ready CRUD modules following the existing project structure and patterns. The generated modules include:

- **Models** - Data structures with validation
- **Repository** - Database operations layer
- **Handlers** - HTTP request handlers with Swagger annotations
- **Routes** - API endpoint definitions
- **Migrations** - Database schema changes
- **Tests** - Unit tests with mocked dependencies

---

## 2. AI Agent Instructions

When a user requests a new CRUD module, follow these steps:

### Step 1: Gather User Requirements
Ask the user for module details using the prompts in Section 3. Collect information about:
- Resource name and API endpoint
- Data structure and columns
- Table relationships (if any)
- Additional features needed

### Step 2: Analyze and Clarify
Review the user's input and ask clarification questions (Section 4) if any required information is missing or ambiguous.

### Step 3: Design the Module
Plan the following components:

#### 3.1 Model Design
```
internal/models/{resource}.go
├── Resource struct with db/json/validate tags
├── Request models (CreateRequest, UpdateRequest)
├── Response models
└── Validation rules
```

#### 3.2 Repository Design
```
internal/repository/{resource}_repository.go
├── List(queryParams) ([]Resource, error)
├── GetByID(id string) (*Resource, error)
├── Create(resource *Resource) (*Resource, error)
├── Update(id string, resource *Resource) (*Resource, error)
├── Delete(id string) error
└── Count(queryParams) (int64, error)
```

#### 3.3 Handler Design
```
internal/handlers/{resource}.go
├── List(c *fiber.Ctx) error
├── GetByID(c *fiber.Ctx) error
├── Create(c *fiber.Ctx) error
├── Update(c *fiber.Ctx) error
├── Delete(c *fiber.Ctx) error
└── Swagger annotations for each endpoint
```

#### 3.4 Route Design
```
internal/routes/routes.go
├── Add resource routes to apiGroup
└── Register handler methods
```

#### 3.5 Migration Design
```
migrations/{timestamp}_create_{table}_table.up.sql
├── CREATE TABLE statement
├── Primary key definition
├── Column definitions with types and constraints
└── Indexes for frequently queried fields

migrations/{timestamp}_create_{table}_table.down.sql
├── DROP TABLE statement
└── CASCADE options if needed
```

### Step 4: Generate Code
Create all files following the existing project patterns:
- Use `sqlx` for database operations
- Use `go-playground/validator` for request validation
- Use Fiber v2 middleware (CORS, logger, recover)
- Add Swagger annotations for API documentation
- Write unit tests with `testify` and mocking

### Step 5: Verify and Test
- Run `make migrate-up` to apply migrations
- Run `make test` to execute tests
- Run `make swagger-gen` to update documentation
- Verify all endpoints work correctly

---

## 3. User Input Prompts

When requesting a new CRUD module, ask the user the following questions:

### 3.1 Resource Information

**Question:** What is the name of your resource? (e.g., "products", "users", "orders")

**Options:**
- Products
- Users
- Orders
- Categories
- Other (please specify)

---

### 3.2 API Endpoint Path

**Question:** What should be the API endpoint path? (base path will be `/api/`)

**Options:**
- `/api/products`
- `/api/users`
- `/api/orders`
- `/api/categories`
- Custom path: _______________

---

### 3.3 Data Structure

**Question:** What are the columns/fields for this resource?

**Please provide the following for each field:**
1. Field name
2. Data type (string, int, float, bool, time, uuid)
3. Is it required?
4. Maximum length (for strings)
5. Default value (optional)
6. Additional constraints (unique, index, etc.)

**Options:**
- I'll provide all field details
- Use a simple structure (id, name, description, created_at, updated_at)
- Use a structure with relations (please specify relation)
- Other: _______________

---

### 3.4 Table Relationships

**Question:** Does this resource have relationships with other tables?

**Options:**
- No relationships (standalone table)
- Belongs to another table (foreign key)
- Has many related records
- Many-to-many relationship
- Please specify: _______________

**If relationships exist, provide:**
- Related table name
- Foreign key column name
- Relationship type (one-to-one, one-to-many, many-to-many)
- On delete cascade behavior

---

### 3.5 Additional Features

**Question:** What additional features do you need?

**Options:**
- [ ] Pagination for list endpoint
- [ ] Filtering for list endpoint
- [ ] Sorting for list endpoint
- [ ] Soft delete (mark as deleted instead of removing)
- [ ] Bulk operations (create multiple, delete multiple)
- [ ] Search functionality
- [ ] Audit logging
- [ ] All of the above
- [ ] Other: _______________

---

### 3.6 Validation Requirements

**Question:** What validation rules are needed?

**Options:**
- Required fields only
- Email format validation
- String length limits
- Numeric range constraints
- Custom validation rules
- All of the above
- Other: _______________

---

### 3.7 Response Format

**Question:** What response format do you prefer?

**Options:**
- Standard JSON response
- Include metadata (total count, page, limit)
- Include error details in responses
- Include request ID for tracing
- All of the above

---

## 4. Clarification Questions

Ask these questions when user input is unclear or missing required information:

### 4.1 Missing Resource Name
> "I need to know the resource name to create the module. What should I call this new CRUD resource? (e.g., 'products', 'services', 'items')"

### 4.2 Missing API Endpoint
> "What should be the API endpoint path for this resource? For example: `/api/products`, `/api/inventory`, etc."

### 4.3 Missing Field Details
> "I need more details about the data structure. Could you provide:
> - Field names and their data types
> - Which fields are required
> - Any specific validation rules
> Or would you like me to suggest a standard structure?"

### 4.4 Unclear Relationship
> "The relationship you described is unclear. Could you clarify:
> - Which table does this resource belong to?
> - Or which tables reference this resource?
> - Should records be deleted when the related record is deleted?"

### 4.5 Missing Pagination Info
> "You mentioned pagination - do you need default values for page number and page size, or should I use the project's standard (page: 1, limit: 10)?"

### 4.6 Missing Soft Delete Preference
> "For the delete operation, should I implement:
> - Hard delete (permanently remove from database)
> - Soft delete (mark as deleted with a timestamp)
> - Or provide both options?"

---

## 5. Example Prompt to Generate CRUD Module

Copy and paste this prompt to generate a new CRUD module:

```
Generate a CRUD module for "{RESOURCE_NAME}" with the following specifications:

**API Endpoint:** {API_ENDPOINT}
**Description:** {DESCRIPTION}

**Data Structure:**
| Field Name | Type | Required | Unique | Additional Constraints |
|------------|------|----------|--------|------------------------|
| id | UUID | Yes | Yes | Primary key |
| name | VARCHAR(255) | Yes | No | - |
| description | TEXT | No | No | - |
| price | DECIMAL(10,2) | Yes | No | - |
| category_id | UUID | No | No | Foreign key to categories |
| created_at | TIMESTAMP | Yes | No | Default: now() |
| updated_at | TIMESTAMP | Yes | No | Auto-update |

**Relationships:**
- Belongs to: categories (category_id)

**Additional Features:**
- [x] Pagination
- [x] Filtering by category_id
- [ ] Soft delete

**Validation Rules:**
- name: required, max 255 characters
- price: required, minimum 0
- description: optional, max 1000 characters

Please create:
1. Model in internal/models/{resource}.go
2. Repository in internal/repository/{resource}_repository.go
3. Handler in internal/handlers/{resource}.go
4. Routes in internal/routes/routes.go
5. Migration files in migrations/
6. Unit tests in internal/handlers/{resource}_test.go
7. Update swagger documentation
```

---

## 6. User Input Form

Use this form to collect user requirements:

```
=== CRUD Module Request Form ===

RESOURCE NAME:
[_________________________________]

API ENDPOINT PATH:
[_________________________________]

DESCRIPTION (optional):
[_________________________________]

DATA STRUCTURE:
Please list each field with:
- Field name
- Data type
- Required? (Yes/No)
- Unique? (Yes/No)
- Default value (if any)
- Additional notes

[_________________________________]
[_________________________________]
[_________________________________]

TABLE RELATIONSHIPS:
[ ] No relationships
[ ] Belongs to: _______________
[ ] Has many: _______________
[ ] Many-to-many: _______________
[ ] Other: _______________

ADDITIONAL FEATURES:
[ ] Pagination
[ ] Filtering
[ ] Sorting
[ ] Soft delete
[ ] Bulk operations
[ ] Search
[ ] All of the above
[ ] Other: _______________

VALIDATION REQUIREMENTS:
[ ] Basic (required fields)
[ ] Email format
[ ] String length
[ ] Numeric range
[ ] Custom rules: _______________
[ ] All of the above

SPECIAL INSTRUCTIONS:
[_________________________________]
[_________________________________]

Please provide any additional information that would help create this module.
```

---

## 7. Generated File Structure

When completed, the CRUD module will create the following structure:

```
crud-api/
├── internal/
│   ├── models/
│   │   └── {resource}.go          # Data models and DTOs
│   ├── repository/
│   │   └── {resource}_repository.go # Database operations
│   ├── handlers/
│   │   ├── {resource}.go          # HTTP handlers
│   │   └── {resource}_test.go     # Unit tests
│   └── routes/
│       └── routes.go              # Updated with new routes
├── migrations/
│   ├── {timestamp}_create_{table}.up.sql
│   └── {timestamp}_create_{table}.down.sql
└── docs/
    ├── docs.go
    ├── swagger.json
    └── swagger.yaml               # Updated documentation
```

---

## 8. Implementation Checklist

Use this checklist to ensure complete CRUD module generation:

- [ ] Gather all required information from user
- [ ] Clarify any ambiguities before proceeding
- [ ] Create migration files (up and down)
- [ ] Create model with proper tags (json, db, validate)
- [ ] Create repository with all CRUD operations
- [ ] Create handlers with proper error handling
- [ ] Add Swagger annotations to handlers
- [ ] Register routes in routes.go
- [ ] Write unit tests with mocked repository
- [ ] Run database migrations
- [ ] Execute tests and ensure all pass
- [ ] Generate Swagger documentation
- [ ] Verify API endpoints work correctly

---

## 9. Code Patterns

### Model Pattern
```go
package models

import (
    "time"

    "github.com/google/uuid"
    "github.com/lib/pq"
)

type Resource struct {
    ID          uuid.UUID    `json:"id" db:"id"`
    Name        string       `json:"name" db:"name" validate:"required,max=255"`
    Description string       `json:"description" db:"description" validate:"max=1000"`
    Price       float64      `json:"price" db:"price" validate:"required,min=0"`
    CategoryID  *uuid.UUID   `json:"category_id,omitempty" db:"category_id"`
    CreatedAt   time.Time    `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time    `json:"updated_at" db:"updated_at"`
    DeletedAt   *time.Time   `json:"deleted_at,omitempty" db:"deleted_at"`
}

// Request/Response DTOs
type CreateResourceRequest struct {
    Name        string  `json:"name" validate:"required,max=255"`
    Description string  `json:"description" validate:"max=1000"`
    Price       float64 `json:"price" validate:"required,min=0"`
    CategoryID  *string `json:"category_id,omitempty"`
}

type UpdateResourceRequest struct {
    Name        *string  `json:"name,omitempty" validate:"omitempty,max=255"`
    Description *string  `json:"description,omitempty" validate:"omitempty,max=1000"`
    Price       *float64 `json:"price,omitempty" validate:"omitempty,min=0"`
    CategoryID  *string  `json:"category_id,omitempty"`
}
```

### Repository Pattern
```go
package repository

import (
    "context"
    "database/sql"
    "fmt"
    "strings"

    "github.com/google/uuid"
    "github.com/lib/pq"
    "github.com/sqlc-dev/crud-api/internal/models"
)

type ResourceRepository struct {
    db *sql.DB
}

func NewResourceRepository(db *sql.DB) *ResourceRepository {
    return &ResourceRepository{db: db}
}

func (r *ResourceRepository) List(ctx context.Context, limit, offset int) ([]models.Resource, error) {
    query := `
        SELECT id, name, description, price, category_id, created_at, updated_at
        FROM resources
        WHERE deleted_at IS NULL
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `
    // Implementation...
}

func (r *ResourceRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Resource, error) {
    query := `
        SELECT id, name, description, price, category_id, created_at, updated_at
        FROM resources
        WHERE id = $1 AND deleted_at IS NULL
    `
    // Implementation...
}

func (r *ResourceRepository) Create(ctx context.Context, resource *models.Resource) (*models.Resource, error) {
    query := `
        INSERT INTO resources (name, description, price, category_id, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id, name, description, price, category_id, created_at, updated_at
    `
    // Implementation...
}

func (r *ResourceRepository) Update(ctx context.Context, id uuid.UUID, resource *models.Resource) (*models.Resource, error) {
    query := `
        UPDATE resources
        SET name = $1, description = $2, price = $3, category_id = $4, updated_at = $5
        WHERE id = $6 AND deleted_at IS NULL
        RETURNING id, name, description, price, category_id, created_at, updated_at
    `
    // Implementation...
}

func (r *ResourceRepository) Delete(ctx context.Context, id uuid.UUID) error {
    query := `UPDATE resources SET deleted_at = $1 WHERE id = $2`
    // Implementation...
}
```

### Handler Pattern
```go
package handlers

import (
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"
    "github.com/lib/pq"
    "github.com/sqlc-dev/crud-api/internal/models"
    "github.com/sqlc-dev/crud-api/internal/repository"
    "github.com/sqlc-dev/crud-api/internal/validators"
)

// ResourceHandler handles HTTP requests for resources
type ResourceHandler struct {
    repo *repository.ResourceRepository
}

// NewResourceHandler creates a new ResourceHandler
func NewResourceHandler(repo *repository.ResourceRepository) *ResourceHandler {
    return &ResourceHandler{repo: repo}
}

// List handles GET /api/resources
// @Summary List all resources
// @Description Get a paginated list of resources
// @Tags resources
// @Accept json
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} ListResourceResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/resources [get]
func (h *ResourceHandler) List(c *fiber.Ctx) error {
    // Implementation...
}

// GetByID handles GET /api/resources/:id
// @Summary Get resource by ID
// @Description Get a single resource by its ID
// @Tags resources
// @Accept json
// @Produce json
// @Param id path string true "Resource ID"
// @Success 200 {object} models.Resource
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/resources/{id} [get]
func (h *ResourceHandler) GetByID(c *fiber.Ctx) error {
    // Implementation...
}

// Create handles POST /api/resources
// @Summary Create new resource
// @Description Create a new resource
// @Tags resources
// @Accept json
// @Produce json
// @Param resource body CreateResourceRequest true "Resource data"
// @Success 201 {object} models.Resource
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/resources [post]
func (h *ResourceHandler) Create(c *fiber.Ctx) error {
    // Implementation...
}

// Update handles PUT /api/resources/:id
// @Summary Update resource
// @Description Update an existing resource
// @Tags resources
// @Accept json
// @Produce json
// @Param id path string true "Resource ID"
// @Param resource body UpdateResourceRequest true "Resource data"
// @Success 200 {object} models.Resource
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/resources/{id} [put]
func (h *ResourceHandler) Update(c *fiber.Ctx) error {
    // Implementation...
}

// Delete handles DELETE /api/resources/:id
// @Summary Delete resource
// @Description Delete a resource (soft delete)
// @Tags resources
// @Accept json
// @Produce json
// @Param id path string true "Resource ID"
// @Success 204
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/resources/{id} [delete]
func (h *ResourceHandler) Delete(c *fiber.Ctx) error {
    // Implementation...
}
```

---

## 10. Error Handling Pattern

All handlers should follow this error handling pattern:

```go
func (h *ResourceHandler) Handler(c *fiber.Ctx) error {
    // Parse and validate request
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
            Error:   "Invalid request body",
            Details: err.Error(),
        })
    }

    // Validate input
    if err := validator.Validate(req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
            Error:   "Validation failed",
            Details: err.Error(),
        })
    }

    // Perform database operation
    result, err := h.repo.Operation(c.Context(), req)
    if err != nil {
        if err == sql.ErrNoRows {
            return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{
                Error: "Resource not found",
            })
        }
        return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
            Error:   "Internal server error",
            Details: err.Error(),
        })
    }

    return c.Status(fiber.StatusOK).JSON(result)
}
```

---

## 11. Testing Pattern

Unit tests should follow this pattern:

```go
package handlers_test

import (
    "bytes"
    "encoding/json"
    "testing"

    "github.com/gofiber/fiber/v2"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

// MockResourceRepository is a mock implementation of ResourceRepository
type MockResourceRepository struct {
    mock.Mock
}

func (m *MockResourceRepository) List(ctx context.Context, limit, offset int) ([]models.Resource, error) {
    args := m.Called(ctx, limit, offset)
    return args.Get(0).([]models.Resource), args.Error(1)
}

func (m *MockResourceRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Resource, error) {
    args := m.Called(ctx, id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*models.Resource), args.Error(1)
}

func TestResourceHandler_List(t *testing.T) {
    // Setup test app and handler
    app := fiber.New()
    mockRepo := new(MockResourceRepository)
    handler := handlers.NewResourceHandler(mockRepo)
    app.Get("/api/resources", handler.List)

    // Test successful list
    mockRepo.On("List", mock.Anything, 10, 0).Return([]models.Resource{}, nil)

    // Execute request
    req, _ := http.NewRequest("GET", "/api/resources", nil)
    resp, err := app.Test(req)

    // Assertions
    assert.NoError(t, err)
    assert.Equal(t, fiber.StatusOK, resp.StatusCode)
    mockRepo.AssertExpectations(t)
}
```

---

## 12. Quick Start Examples

### Example 1: Simple Product Resource
```
Generate a CRUD module for "products" with:
- Endpoint: /api/products
- Fields: id (UUID), name (string), price (decimal), created_at, updated_at
- No relationships
- Pagination enabled
```

### Example 2: User Resource with Relationships
```
Generate a CRUD module for "users" with:
- Endpoint: /api/users
- Fields: id (UUID), email (string, unique), name (string), role (enum), department_id (FK), created_at, updated_at
- Belongs to: departments
- Soft delete enabled
```

### Example 3: Order Resource with Validation
```
Generate a CRUD module for "orders" with:
- Endpoint: /api/orders
- Fields: id (UUID), customer_id (FK), status (enum: pending, paid, shipped, delivered), total_amount (decimal), created_at, updated_at
- Belongs to: customers
- Has many: order_items
- Custom validation: total_amount must be positive
```

---

## 13. Troubleshooting Common Issues

### Issue: Missing Migration Files
**Solution:** Ensure both up and down migrations are created and tested.

### Issue: Validation Not Working
**Solution:** Verify struct tags include `validate` and validator is initialized in handler.

### Issue: Database Connections Failing
**Solution:** Check database configuration in `.env` and ensure sqlx.DB is properly injected.

### Issue: Swagger Not Updating
**Solution:** Run `make swagger-gen` after adding or modifying handlers.

### Issue: Tests Failing with Mock Errors
**Solution:** Ensure mock expectations are set before executing requests and assertions match expected types.

---

## 14. Best Practices

1. **Always use UUIDs** for primary keys
2. **Include audit timestamps** (created_at, updated_at)
3. **Implement soft delete** for important data
4. **Add pagination** for list endpoints
5. **Use proper HTTP status codes** (200, 201, 400, 404, 500)
6. **Validate all inputs** before database operations
7. **Write comprehensive tests** with high coverage
8. **Document all endpoints** with Swagger annotations
9. **Use transactions** for multi-operation requests
10. **Handle errors gracefully** with meaningful messages

---

This template provides a comprehensive guide for AI agents to generate production-ready CRUD modules. Adjust based on specific project requirements and patterns.
