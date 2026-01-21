# Swagger Documentation (swag)

## Swagger Setup

### 1. Initialize Swagger

```bash
swag init
```

This generates:
- `docs/swagger.json`
- `docs/swagger.yaml`
- `docs/docs.go`

### 2. Swagger Configuration

Add swagger annotations to main.go:

```go
// @title CRUD API Documentation
// @description This is a sample CRUD API server with Swagger documentation
// @version 1.0
// @host localhost:3000
// @BasePath /
// @schemes http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
    // ...
}
```

## Swagger Annotations

### Handler Annotations Example

```go
// ListCrudItems handles GET /api/crud-example
// @Summary List all CRUD items
// @Description Retrieve a paginated list of all crud-example items
// @Tags crud-example
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(10)
// @Success 200 {object} models.ApiResponse
// @Failure 500 {object} models.ApiResponse
// @Router /api/crud-example [get]
func ListCrudItems(db *database.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        // Handler implementation
    }
}

// CreateCrudItem handles POST /api/crud-example
// @Summary Create a new CRUD item
// @Description Create a new item in the crud-example collection
// @Tags crud-example
// @Accept json
// @Produce json
// @Param item body models.CreateCrudItemRequest true "Item to create"
// @Success 201 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Failure 500 {object} models.ApiResponse
// @Router /api/crud-example [post]
func CreateCrudItem(db *database.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        // Handler implementation
    }
}

// GetCrudItem handles GET /api/crud-example/:id
// @Summary Get a CRUD item by ID
// @Description Retrieve a single crud-example item by its ID
// @Tags crud-example
// @Accept json
// @Produce json
// @Param id path string true "Item ID"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Failure 500 {object} models.ApiResponse
// @Router /api/crud-example/{id} [get]
func GetCrudItem(db *database.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        // Handler implementation
    }
}

// UpdateCrudItem handles PUT /api/crud-example/:id
// @Summary Update a CRUD item
// @Description Update an existing crud-example item
// @Tags crud-example
// @Accept json
// @Produce json
// @Param id path string true "Item ID"
// @Param item body models.UpdateCrudItemRequest true "Item data to update"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Failure 500 {object} models.ApiResponse
// @Router /api/crud-example/{id} [put]
func UpdateCrudItem(db *database.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        // Handler implementation
    }
}

// DeleteCrudItem handles DELETE /api/crud-example/:id
// @Summary Delete a CRUD item
// @Description Delete a crud-example item by its ID
// @Tags crud-example
// @Accept json
// @Produce json
// @Param id path string true "Item ID"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Failure 500 {object} models.ApiResponse
// @Router /api/crud-example/{id} [delete]
func DeleteCrudItem(db *database.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        // Handler implementation
    }
}
```

## Swagger UI Access

- **URL**: `http://localhost:3000/swagger/index.html`
- **Endpoint**: `http://localhost:3000/swagger/doc.json`

## Generate Documentation

```bash
# Generate swagger docs
swag init

# Watch and regenerate (using air for live reload)
air

# Or manually after code changes
swag init -g cmd/server/main.go
```

## Makefile Commands

```makefile
swagger-gen:
    swag init

swagger-serve:
    @echo "Swagger UI available at http://localhost:3000/swagger/index.html"
```
