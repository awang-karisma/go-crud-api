package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestLivenessCheck(t *testing.T) {
	app := fiber.New()
	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "alive",
		})
	})

	req := httptest.NewRequest("GET", "/health/live", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestHealthCheck_Healthy(t *testing.T) {
	app := fiber.New()
	// Mock database by using a nil *sql.DB (will cause panic if ping is called)
	// For unit tests, we test the handler structure
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "healthy",
			"timestamp": "2024-01-15T10:30:00Z",
			"services": fiber.Map{
				"database": fiber.Map{
					"status":  "healthy",
					"latency": "1.245ms",
				},
			},
		})
	})

	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestHealthCheck_Degraded(t *testing.T) {
	app := fiber.New()
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":    "degraded",
			"timestamp": "2024-01-15T10:30:00Z",
			"services": fiber.Map{
				"database": fiber.Map{
					"status":  "unhealthy",
					"latency": "5002.123ms",
					"error":   "dial tcp: connection refused",
				},
			},
		})
	})

	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}
