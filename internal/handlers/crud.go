package handlers

import (
	"database/sql"
	"errors"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"crud-api/internal/models"
	"crud-api/internal/repository"
)

var validate = validator.New()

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
func ListCrudItems(repo repository.CrudRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		page, _ := strconv.Atoi(c.Query("page", "1"))
		perPage, _ := strconv.Atoi(c.Query("per_page", "10"))

		if page < 1 {
			page = 1
		}
		if perPage < 1 || perPage > 100 {
			perPage = 10
		}

		items, total, err := repo.List(c.Context(), page, perPage)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
				Success: false,
				Error:   "Failed to list items",
			})
		}

		totalPages := (total + perPage - 1) / perPage

		return c.JSON(models.ApiResponse{
			Success: true,
			Data:    items,
			Meta: &models.Meta{
				Page:       page,
				PerPage:    perPage,
				Total:      total,
				TotalPages: totalPages,
			},
		})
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
func CreateCrudItem(repo repository.CrudRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req models.CreateCrudItemRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
				Success: false,
				Error:   "Invalid request body",
			})
		}

		// Validate request
		if err := validate.Struct(&req); err != nil {
			validationErrors := err.(validator.ValidationErrors)
			return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
				Success: false,
				Error:   "Validation failed",
				Data:    validationErrors,
			})
		}

		// Set default status if not provided
		if req.Status == "" {
			req.Status = "active"
		}

		item := &models.CrudItem{
			Name:        req.Name,
			Description: req.Description,
			Status:      req.Status,
		}

		createdItem, err := repo.Create(c.Context(), item)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
				Success: false,
				Error:   "Failed to create item",
			})
		}

		return c.Status(fiber.StatusCreated).JSON(models.ApiResponse{
			Success: true,
			Data:    createdItem,
		})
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
func GetCrudItem(repo repository.CrudRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
				Success: false,
				Error:   "ID is required",
			})
		}

		item, err := repo.GetByID(c.Context(), id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
				Success: false,
				Error:   "Failed to get item",
			})
		}

		if item == nil {
			return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
				Success: false,
				Error:   "Item not found",
			})
		}

		return c.JSON(models.ApiResponse{
			Success: true,
			Data:    item,
		})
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
func UpdateCrudItem(repo repository.CrudRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
				Success: false,
				Error:   "ID is required",
			})
		}

		var req models.UpdateCrudItemRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
				Success: false,
				Error:   "Invalid request body",
			})
		}

		// Validate request
		if err := validate.Struct(&req); err != nil {
			validationErrors := err.(validator.ValidationErrors)
			return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
				Success: false,
				Error:   "Validation failed",
				Data:    validationErrors,
			})
		}

		// Check if item exists
		existingItem, err := repo.GetByID(c.Context(), id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
				Success: false,
				Error:   "Failed to get item",
			})
		}
		if existingItem == nil {
			return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
				Success: false,
				Error:   "Item not found",
			})
		}

		item := &models.CrudItem{
			Name:        req.Name,
			Description: req.Description,
			Status:      req.Status,
		}

		updatedItem, err := repo.Update(c.Context(), id, item)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
				Success: false,
				Error:   "Failed to update item",
			})
		}

		return c.JSON(models.ApiResponse{
			Success: true,
			Data:    updatedItem,
		})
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
func DeleteCrudItem(repo repository.CrudRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(models.ApiResponse{
				Success: false,
				Error:   "ID is required",
			})
		}

		err := repo.Delete(c.Context(), id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return c.Status(fiber.StatusNotFound).JSON(models.ApiResponse{
					Success: false,
					Error:   "Item not found",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(models.ApiResponse{
				Success: false,
				Error:   "Failed to delete item",
			})
		}

		return c.JSON(models.ApiResponse{
			Success: true,
			Data:    fiber.Map{"message": "Item deleted successfully"},
		})
	}
}
