# Unit Tests

## Test Structure

```
/workspaces/src/crud-api/
├── internal/
│   ├── handlers/
│   │   ├── health_test.go
│   │   └── crud_test.go
│   ├── repository/
│   │   └── crud_repository_test.go
│   └── models/
│       └── crud_test.go
├── test/
│   └── integration/
│       └── crud_integration_test.go
├── mocks/
│   ├── mock_repository.go
│   └── mock_database.go
└── testdata/
    ├── fixtures/
    │   └── crud_items.json
    └── requests/
        └── valid_create.json
```

## Test Dependencies

```bash
go get github.com/stretchr/testify@latest
go get github.com/testcontainers/testcontainers-go@latest
go get github.com/google/uuid@latest
```

## Handler Tests

### internal/handlers/crud_test.go

```go
package handlers_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gofiber/fiber/v2"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"

    "github.com/username/crud-api/internal/handlers"
    "github.com/username/crud-api/internal/models"
)

func TestListCrudItems_Success(t *testing.T) {
    // Setup
    app := fiber.New()
    mockRepo := new(MockCrudRepository)
    
    app.Get("/api/crud-example", handlers.ListCrudItems(mockRepo))
    
    // Mock data
    items := []models.CrudItem{
        {ID: "uuid-1", Name: "Item 1", Status: "active"},
        {ID: "uuid-2", Name: "Item 2", Status: "inactive"},
    }
    mockRepo.On("List", mock.Anything, 1, 10).Return(items, 2, nil)
    
    // Execute
    req := httptest.NewRequest("GET", "/api/crud-example?page=1&per_page=10", nil)
    resp, err := app.Test(req)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, http.StatusOK, resp.StatusCode)
    
    var apiResp models.ApiResponse
    json.NewDecoder(resp.Body).Decode(&apiResp)
    assert.True(t, apiResp.Success)
    assert.Len(t, apiResp.Data.([]interface{}), 2)
    mockRepo.AssertExpectations(t)
}

func TestCreateCrudItem_ValidationError(t *testing.T) {
    // Setup
    app := fiber.New()
    mockRepo := new(MockCrudRepository)
    app.Post("/api/crud-example", handlers.CreateCrudItem(mockRepo))
    
    // Invalid request - missing required field
    invalidReq := models.CreateCrudItemRequest{
        Description: "Test description",
        // Name is missing (required)
    }
    body, _ := json.Marshal(invalidReq)
    
    req := httptest.NewRequest("POST", "/api/crud-example", bytes.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    
    resp, err := app.Test(req)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestCreateCrudItem_Success(t *testing.T) {
    // Setup
    app := fiber.New()
    mockRepo := new(MockCrudRepository)
    app.Post("/api/crud-example", handlers.CreateCrudItem(mockRepo))
    
    createReq := models.CreateCrudItemRequest{
        Name:        "Test Item",
        Description: "Test description",
        Status:      "active",
    }
    body, _ := json.Marshal(createReq)
    
    createdItem := models.CrudItem{
        ID:          "uuid-new",
        Name:        createReq.Name,
        Description: createReq.Description,
        Status:      createReq.Status,
    }
    mockRepo.On("Create", mock.Anything, mock.AnythingOfmodels.CrudItem")).Return(&createdItem, nil)
    
    req :=Type("* httptest.NewRequest("POST", "/api/crud-example", bytes.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    
    resp, err := app.Test(req)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, http.StatusCreated, resp.StatusCode)
    mockRepo.AssertExpectations(t)
}

func TestGetCrudItem_NotFound(t *testing.T) {
    // Setup
    app := fiber.New()
    mockRepo := new(MockCrudRepository)
    app.Get("/api/crud-example/:id", handlers.GetCrudItem(mockRepo))
    
    mockRepo.On("GetByID", mock.Anything, "non-existent-id").Return(nil, nil)
    
    req := httptest.NewRequest("GET", "/api/crud-example/non-existent-id", nil)
    resp, err := app.Test(req)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestUpdateCrudItem_Success(t *testing.T) {
    // Setup
    app := fiber.New()
    mockRepo := new(MockCrudRepository)
    app.Put("/api/crud-example/:id", handlers.UpdateCrudItem(mockRepo))
    
    updateReq := models.UpdateCrudItemRequest{
        Name: "Updated Name",
    }
    body, _ := json.Marshal(updateReq)
    
    updatedItem := models.CrudItem{
        ID:     "uuid-1",
        Name:   "Updated Name",
        Status: "active",
    }
    mockRepo.On("Update", mock.Anything, "uuid-1", mock.AnythingOfType("*models.CrudItem")).Return(&updatedItem, nil)
    
    req := httptest.NewRequest("PUT", "/api/crud-example/uuid-1", bytes.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    
    resp, err := app.Test(req)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, http.StatusOK, resp.StatusCode)
    mockRepo.AssertExpectations(t)
}

func TestDeleteCrudItem_Success(t *testing.T) {
    // Setup
    app := fiber.New()
    mockRepo := new(MockCrudRepository)
    app.Delete("/api/crud-example/:id", handlers.DeleteCrudItem(mockRepo))
    
    mockRepo.On("Delete", mock.Anything, "uuid-1").Return(nil)
    
    req := httptest.NewRequest("DELETE", "/api/crud-example/uuid-1", nil)
    resp, err := app.Test(req)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, http.StatusOK, resp.StatusCode)
    mockRepo.AssertExpectations(t)
}
```

## Health Endpoint Test

### internal/handlers/health_test.go

```go
package handlers_test

import (
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gofiber/fiber/v2"
    "github.com/stretchr/testify/assert"
)

func TestHealthCheck(t *testing.T) {
    app := fiber.New()
    app.Get("/health", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{
            "status": "healthy",
        })
    })
    
    req := httptest.NewRequest("GET", "/health", nil)
    resp, err := app.Test(req)
    
    assert.NoError(t, err)
    assert.Equal(t, http.StatusOK, resp.StatusCode)
}
```

## Running Tests

```bash
# Run all tests
go test ./... -v

# Run with coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

# Run specific package
go test ./internal/handlers -v

# Run with race detector
go test -race ./...

# Run integration tests
go test ./test/integration -v
```

## Test Coverage Goal

- **Handlers**: 90%+ coverage
- **Repository**: 85%+ coverage
- **Models**: 95%+ coverage
- **Overall**: 80%+ coverage
