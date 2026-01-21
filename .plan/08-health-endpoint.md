# Health Endpoint

## Implementation

### internal/handlers/health.go

```go
package handlers

import (
    "database/sql"
    "time"

    "github.com/gofiber/fiber/v2"
)

type HealthStatus struct {
    Status    string            `json:"status"`
    Timestamp time.Time         `json:"timestamp"`
    Services  map[string]ServiceHealth `json:"services"`
}

type ServiceHealth struct {
    Status  string `json:"status"`
    Latency string `json:"latency,omitempty"`
    Error   string `json:"error,omitempty"`
}

func HealthCheck(db *sql.DB) fiber.Handler {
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

        status := fiber.Map{
            "status":    overallStatus,
            "timestamp": time.Now().UTC(),
            "services":  services,
        }

        // Return appropriate HTTP status
        if overallStatus == "healthy" {
            return c.JSON(status)
        }
        return c.Status(fiber.StatusServiceUnavailable).JSON(status)
    }
}
```

## Response Examples

### Healthy Response (200 OK)
```json
{
    "status": "healthy",
    "timestamp": "2024-01-15T10:30:00Z",
    "services": {
        "database": {
            "status": "healthy",
            "latency": "1.245ms"
        }
    }
}
```

### Degraded Response (503 Service Unavailable)
```json
{
    "status": "degraded",
    "timestamp": "2024-01-15T10:30:00Z",
    "services": {
        "database": {
            "status": "unhealthy",
            "latency": "5002.123ms",
            "error": "dial tcp: connection refused"
        }
    }
}
```

## Readiness vs Liveness Probes

### Liveness Probe (Is the app alive?)
```go
// Simple liveness check - is the app running?
func LivenessCheck(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{
        "status": "alive",
    })
}
```

### Readiness Probe (Is the app ready to serve traffic?)
```go
// Readiness check - is the app ready to receive traffic?
func ReadinessCheck(db *sql.DB) fiber.Handler {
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
```

## Route Registration

```go
// Add to routes SetupRoutes
app.Get("/health/live", handlers.LivenessCheck)
app.Get("/health/ready", handlers.ReadinessCheck(db))
app.Get("/health", handlers.HealthCheck(db))
```

## Kubernetes Integration

```yaml
# deployment.yaml
livenessProbe:
  httpGet:
    path: /health/live
    port: 3000
  initialDelaySeconds: 10
  periodSeconds: 10

readinessProbe:
  httpGet:
    path: /health/ready
    port: 3000
  initialDelaySeconds: 5
  periodSeconds: 5
```
