package db

import (
	"data-entry-app/models"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CreateSchema creates a new schema
func CreateSchema(input models.SchemaInput) (*models.Schema, error) {
	id := uuid.New().String()
	now := time.Now()

	schema := &models.Schema{
		ID:        id,
		Name:      input.Name,
		Schema:    input.Schema,
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
	}

	query := `
		INSERT INTO schemas (id, name, schema, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := DB.Exec(query, schema.ID, schema.Name, schema.Schema, schema.CreatedAt, schema.UpdatedAt, schema.Version)
	if err != nil {
		return nil, fmt.Errorf("failed to insert schema: %w", err)
	}

	return schema, nil
}

// GetSchema retrieves a schema by ID
func GetSchema(id string) (*models.Schema, error) {
	schema := &models.Schema{}

	query := `
		SELECT id, name, schema, created_at, updated_at, version
		FROM schemas
		WHERE id = ?
	`

	err := DB.QueryRow(query, id).Scan(
		&schema.ID,
		&schema.Name,
		&schema.Schema,
		&schema.CreatedAt,
		&schema.UpdatedAt,
		&schema.Version,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("schema not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}

	return schema, nil
}

// GetSchemaByName retrieves a schema by name
func GetSchemaByName(name string) (*models.Schema, error) {
	schema := &models.Schema{}

	query := `
		SELECT id, name, schema, created_at, updated_at, version
		FROM schemas
		WHERE name = ?
	`

	err := DB.QueryRow(query, name).Scan(
		&schema.ID,
		&schema.Name,
		&schema.Schema,
		&schema.CreatedAt,
		&schema.UpdatedAt,
		&schema.Version,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("schema not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get schema: %w", err)
	}

	return schema, nil
}

// ListSchemas retrieves all schemas
func ListSchemas() ([]models.Schema, error) {
	query := `
		SELECT id, name, schema, created_at, updated_at, version
		FROM schemas
		ORDER BY created_at DESC
	`

	rows, err := DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query schemas: %w", err)
	}
	defer rows.Close()

	var schemas []models.Schema
	for rows.Next() {
		var schema models.Schema
		err := rows.Scan(
			&schema.ID,
			&schema.Name,
			&schema.Schema,
			&schema.CreatedAt,
			&schema.UpdatedAt,
			&schema.Version,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan schema: %w", err)
		}
		schemas = append(schemas, schema)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating schemas: %w", err)
	}

	return schemas, nil
}

// UpdateSchema updates an existing schema
func UpdateSchema(id string, input models.SchemaInput) (*models.Schema, error) {
	// Get current schema to increment version
	current, err := GetSchema(id)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	schema := &models.Schema{
		ID:        id,
		Name:      input.Name,
		Schema:    input.Schema,
		CreatedAt: current.CreatedAt,
		UpdatedAt: now,
		Version:   current.Version + 1,
	}

	query := `
		UPDATE schemas
		SET name = ?, schema = ?, updated_at = ?, version = ?
		WHERE id = ?
	`

	_, err = DB.Exec(query, schema.Name, schema.Schema, schema.UpdatedAt, schema.Version, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update schema: %w", err)
	}

	return schema, nil
}

// DeleteSchema deletes a schema
func DeleteSchema(id string) error {
	// Check if there are objects using this schema
	count, err := CountObjectsBySchema(id)
	if err != nil {
		return err
	}

	if count > 0 {
		return fmt.Errorf("cannot delete schema: %d objects are using this schema", count)
	}

	query := `DELETE FROM schemas WHERE id = ?`
	result, err := DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete schema: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("schema not found")
	}

	return nil
}

// CountObjectsBySchema counts objects using a schema
func CountObjectsBySchema(schemaID string) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM objects WHERE schema_id = ? AND deleted_at IS NULL`
	err := DB.QueryRow(query, schemaID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count objects: %w", err)
	}
	return count, nil
}
