package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jmoiron/sqlx"
)

// HealthStatus represents the health check response
type HealthStatus struct {
	Status    string                   `json:"status"`
	Timestamp time.Time                `json:"timestamp"`
	Services  map[string]ServiceHealth `json:"services"`
}

// ServiceHealth represents the health of an individual service
type ServiceHealth struct {
	Status  string `json:"status"`
	Latency string `json:"latency,omitempty"`
	Error   string `json:"error,omitempty"`
}

// HealthCheck returns the health status of the application
// @Summary Health check
// @Description Check the health status of the application and its dependencies
// @Tags health
// @Produce json
// @Success 200 {object} HealthStatus
// @Failure 503 {object} HealthStatus
// @Router /health [get]
func HealthCheck(db *sqlx.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		services := make(map[string]ServiceHealth)
		overallStatus := "healthy"

		// Check database connection
		start := time.Now()
		dbErr := db.Ping()
		latency := time.Since(start)

		if dbErr != nil {
			services["database"] = ServiceHealth{
				Status:  "unhealthy",
				Latency: latency.String(),
				Error:   dbErr.Error(),
			}
			overallStatus = "degraded"
		} else {
			services["database"] = ServiceHealth{
				Status:  "healthy",
				Latency: latency.String(),
			}
		}

		status := HealthStatus{
			Status:    overallStatus,
			Timestamp: time.Now().UTC(),
			Services:  services,
		}

		// Return appropriate HTTP status
		if overallStatus == "healthy" {
			return c.JSON(status)
		}
		return c.Status(fiber.StatusServiceUnavailable).JSON(status)
	}
}

// LivenessCheck returns a simple liveness check
// @Summary Liveness check
// @Description Check if the application is alive
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health/live [get]
func LivenessCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "alive",
	})
}

// ReadinessCheck returns a readiness check
// @Summary Readiness check
// @Description Check if the application is ready to receive traffic
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /health/ready [get]
func ReadinessCheck(db *sqlx.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if dbErr := db.Ping(); dbErr != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "not ready",
				"reason": "database connection failed",
			})
		}

		return c.JSON(fiber.Map{
			"status": "ready",
		})
	}
}
