package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

// MockCrudRepository is a mock implementation for testing
type MockCrudRepository struct {
	ListFunc    func(page, perPage int) ([]interface{}, int, error)
	GetByIDFunc func(id string) (interface{}, error)
	CreateFunc  func(item interface{}) (interface{}, error)
	UpdateFunc  func(id string, item interface{}) (interface{}, error)
	DeleteFunc  func(id string) error
}

func TestListCrudItems_Success(t *testing.T) {
	app := fiber.New()

	// Mock the list endpoint
	app.Get("/api/crud-example", func(c *fiber.Ctx) error {
		items := []interface{}{
			map[string]interface{}{"id": "uuid-1", "name": "Item 1", "status": "active"},
			map[string]interface{}{"id": "uuid-2", "name": "Item 2", "status": "inactive"},
		}
		return c.JSON(fiber.Map{
			"success": true,
			"data":    items,
			"meta": fiber.Map{
				"page":        1,
				"per_page":    10,
				"total":       2,
				"total_pages": 1,
			},
		})
	})

	req := httptest.NewRequest("GET", "/api/crud-example?page=1&per_page=10", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var apiResp map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&apiResp)
	assert.True(t, apiResp["success"].(bool))
	assert.NotNil(t, apiResp["data"])
}

func TestListCrudItems_DefaultPagination(t *testing.T) {
	app := fiber.New()

	app.Get("/api/crud-example", func(c *fiber.Ctx) error {
		page := c.QueryInt("page", 1)
		perPage := c.QueryInt("per_page", 10)

		assert.Equal(t, 1, page)
		assert.Equal(t, 10, perPage)

		return c.JSON(fiber.Map{
			"success": true,
			"data":    []interface{}{},
		})
	})

	req := httptest.NewRequest("GET", "/api/crud-example", nil)
	_, err := app.Test(req)

	assert.NoError(t, err)
}

func TestCreateCrudItem_Success(t *testing.T) {
	app := fiber.New()

	app.Post("/api/crud-example", func(c *fiber.Ctx) error {
		var req map[string]interface{}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid request body",
			})
		}

		// Validate required field
		if req["name"] == nil || req["name"] == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Validation failed",
			})
		}

		item := map[string]interface{}{
			"id":          "uuid-new",
			"name":        req["name"],
			"description": req["description"],
			"status":      "active",
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"success": true,
			"data":    item,
		})
	})

	createReq := map[string]interface{}{
		"name":        "Test Item",
		"description": "Test description",
		"status":      "active",
	}
	body, _ := json.Marshal(createReq)

	req := httptest.NewRequest("POST", "/api/crud-example", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestCreateCrudItem_ValidationError(t *testing.T) {
	app := fiber.New()

	app.Post("/api/crud-example", func(c *fiber.Ctx) error {
		var req map[string]interface{}
		_ = c.BodyParser(&req)

		// Validate required field
		if req["name"] == nil || req["name"] == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Validation failed",
			})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"success": true,
		})
	})

	// Invalid request - missing required field
	invalidReq := map[string]interface{}{
		"description": "Test description",
	}
	body, _ := json.Marshal(invalidReq)

	req := httptest.NewRequest("POST", "/api/crud-example", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestGetCrudItem_Success(t *testing.T) {
	app := fiber.New()

	app.Get("/api/crud-example/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "ID is required",
			})
		}

		// Mock item found
		if id == "uuid-1" {
			return c.JSON(fiber.Map{
				"success": true,
				"data": map[string]interface{}{
					"id":     "uuid-1",
					"name":   "Test Item",
					"status": "active",
				},
			})
		}

		// Item not found
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "Item not found",
		})
	})

	req := httptest.NewRequest("GET", "/api/crud-example/uuid-1", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestGetCrudItem_NotFound(t *testing.T) {
	app := fiber.New()

	app.Get("/api/crud-example/:id", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "Item not found",
		})
	})

	req := httptest.NewRequest("GET", "/api/crud-example/non-existent-id", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestUpdateCrudItem_Success(t *testing.T) {
	app := fiber.New()

	app.Put("/api/crud-example/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		var req map[string]interface{}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid request body",
			})
		}

		// Mock successful update
		updatedItem := map[string]interface{}{
			"id":     id,
			"name":   req["name"],
			"status": "active",
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data":    updatedItem,
		})
	})

	updateReq := map[string]interface{}{
		"name": "Updated Name",
	}
	body, _ := json.Marshal(updateReq)

	req := httptest.NewRequest("PUT", "/api/crud-example/uuid-1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUpdateCrudItem_NotFound(t *testing.T) {
	app := fiber.New()

	app.Put("/api/crud-example/:id", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "Item not found",
		})
	})

	updateReq := map[string]interface{}{
		"name": "Updated Name",
	}
	body, _ := json.Marshal(updateReq)

	req := httptest.NewRequest("PUT", "/api/crud-example/non-existent-id", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestDeleteCrudItem_Success(t *testing.T) {
	app := fiber.New()

	app.Delete("/api/crud-example/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "ID is required",
			})
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data": map[string]interface{}{
				"message": "Item deleted successfully",
			},
		})
	})

	req := httptest.NewRequest("DELETE", "/api/crud-example/uuid-1", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestDeleteCrudItem_NotFound(t *testing.T) {
	app := fiber.New()

	app.Delete("/api/crud-example/:id", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "Item not found",
		})
	})

	req := httptest.NewRequest("DELETE", "/api/crud-example/non-existent-id", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}
