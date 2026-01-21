package repository

import (
	"context"
	"database/sql"
	"fmt"

	"crud-api/internal/database"
	"crud-api/internal/models"
)

// CrudRepository defines the interface for CRUD operations
type CrudRepository interface {
	List(ctx context.Context, page, perPage int) ([]models.CrudItem, int, error)
	GetByID(ctx context.Context, id string) (*models.CrudItem, error)
	Create(ctx context.Context, item *models.CrudItem) (*models.CrudItem, error)
	Update(ctx context.Context, id string, item *models.CrudItem) (*models.CrudItem, error)
	Delete(ctx context.Context, id string) error
}

// crudRepository implements CrudRepository
type crudRepository struct {
	db *database.DB
}

// NewCrudRepository creates a new CrudRepository
func NewCrudRepository(db *database.DB) CrudRepository {
	return &crudRepository{db: db}
}

// List retrieves all items with pagination
func (r *crudRepository) List(ctx context.Context, page, perPage int) ([]models.CrudItem, int, error) {
	offset := (page - 1) * perPage

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) FROM crud_example"
	if err := r.db.GetContext(ctx, &total, countQuery); err != nil {
		return nil, 0, fmt.Errorf("failed to count items: %w", err)
	}

	// Get items
	query := `
		SELECT id, name, description, status, created_at, updated_at
		FROM crud_example
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	var items []models.CrudItem
	if err := r.db.SelectContext(ctx, &items, query, perPage, offset); err != nil {
		return nil, 0, fmt.Errorf("failed to list items: %w", err)
	}

	return items, total, nil
}

// GetByID retrieves an item by its ID
func (r *crudRepository) GetByID(ctx context.Context, id string) (*models.CrudItem, error) {
	query := `
		SELECT id, name, description, status, created_at, updated_at
		FROM crud_example
		WHERE id = $1
	`

	var item models.CrudItem
	if err := r.db.GetContext(ctx, &item, query, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get item: %w", err)
	}

	return &item, nil
}

// Create creates a new item
func (r *crudRepository) Create(ctx context.Context, item *models.CrudItem) (*models.CrudItem, error) {
	query := `
		INSERT INTO crud_example (name, description, status)
		VALUES ($1, $2, $3)
		RETURNING id, name, description, status, created_at, updated_at
	`

	if err := r.db.QueryRowxContext(ctx, query, item.Name, item.Description, item.Status).StructScan(item); err != nil {
		return nil, fmt.Errorf("failed to create item: %w", err)
	}

	return item, nil
}

// Update updates an existing item
func (r *crudRepository) Update(ctx context.Context, id string, item *models.CrudItem) (*models.CrudItem, error) {
	query := `
		UPDATE crud_example
		SET name = COALESCE(NULLIF($1, ''), name),
		    description = COALESCE(NULLIF($2, ''), description),
		    status = COALESCE(NULLIF($3, ''), status),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
		RETURNING id, name, description, status, created_at, updated_at
	`

	if err := r.db.QueryRowxContext(ctx, query, item.Name, item.Description, item.Status, id).StructScan(item); err != nil {
		return nil, fmt.Errorf("failed to update item: %w", err)
	}

	return item, nil
}

// Delete deletes an item by its ID
func (r *crudRepository) Delete(ctx context.Context, id string) error {
	query := "DELETE FROM crud_example WHERE id = $1"

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete item: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
