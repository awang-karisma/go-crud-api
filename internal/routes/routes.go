package routes

import (
	"github.com/gofiber/fiber/v2"

	"crud-api/internal/database"
	"crud-api/internal/handlers"
	"crud-api/internal/repository"
)

// SetupRoutes configures all application routes
func SetupRoutes(app *fiber.App, db *database.DB) {
	// Health check endpoints
	app.Get("/health/live", handlers.LivenessCheck)
	app.Get("/health/ready", handlers.ReadinessCheck(db.DB))
	app.Get("/health", handlers.HealthCheck(db.DB))

	// Create repository
	repo := repository.NewCrudRepository(db)

	// API group
	api := app.Group("/api")

	// CRUD example routes
	crud := api.Group("/crud-example")
	crud.Get("/", handlers.ListCrudItems(repo))
	crud.Post("/", handlers.CreateCrudItem(repo))
	crud.Get("/:id", handlers.GetCrudItem(repo))
	crud.Put("/:id", handlers.UpdateCrudItem(repo))
	crud.Delete("/:id", handlers.DeleteCrudItem(repo))
}
