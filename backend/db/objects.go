package db

import (
	"data-entry-app/models"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CreateObject creates a new object
func CreateObject(input models.ObjectInput) (*models.Object, error) {
	id := uuid.New().String()
	now := time.Now()

	object := &models.Object{
		ID:        id,
		SchemaID:  input.SchemaID,
		Data:      input.Data,
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
	}

	query := `
		INSERT INTO objects (id, schema_id, data, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := DB.Exec(query, object.ID, object.SchemaID, object.Data, object.CreatedAt, object.UpdatedAt, object.Version)
	if err != nil {
		return nil, fmt.Errorf("failed to insert object: %w", err)
	}

	return object, nil
}

// GetObject retrieves an object by ID
func GetObject(id string) (*models.Object, error) {
	object := &models.Object{}

	query := `
		SELECT id, schema_id, data, created_at, updated_at, deleted_at, version
		FROM objects
		WHERE id = ? AND deleted_at IS NULL
	`

	var deletedAt sql.NullTime
	err := DB.QueryRow(query, id).Scan(
		&object.ID,
		&object.SchemaID,
		&object.Data,
		&object.CreatedAt,
		&object.UpdatedAt,
		&deletedAt,
		&object.Version,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("object not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get object: %w", err)
	}

	if deletedAt.Valid {
		object.DeletedAt = &deletedAt.Time
	}

	return object, nil
}

// ListObjects retrieves all objects, optionally filtered by schema
func ListObjects(schemaID string) ([]models.Object, error) {
	query := `
		SELECT id, schema_id, data, created_at, updated_at, deleted_at, version
		FROM objects
		WHERE deleted_at IS NULL
	`
	args := []interface{}{}

	if schemaID != "" {
		query += ` AND schema_id = ?`
		args = append(args, schemaID)
	}

	query += ` ORDER BY created_at DESC`

	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query objects: %w", err)
	}
	defer rows.Close()

	var objects []models.Object
	for rows.Next() {
		var object models.Object
		var deletedAt sql.NullTime

		err := rows.Scan(
			&object.ID,
			&object.SchemaID,
			&object.Data,
			&object.CreatedAt,
			&object.UpdatedAt,
			&deletedAt,
			&object.Version,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan object: %w", err)
		}

		if deletedAt.Valid {
			object.DeletedAt = &deletedAt.Time
		}

		objects = append(objects, object)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating objects: %w", err)
	}

	return objects, nil
}

// UpdateObject updates an existing object
func UpdateObject(id string, input models.ObjectInput) (*models.Object, error) {
	// Get current object to increment version
	current, err := GetObject(id)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	object := &models.Object{
		ID:        id,
		SchemaID:  input.SchemaID,
		Data:      input.Data,
		CreatedAt: current.CreatedAt,
		UpdatedAt: now,
		Version:   current.Version + 1,
	}

	query := `
		UPDATE objects
		SET schema_id = ?, data = ?, updated_at = ?, version = ?
		WHERE id = ? AND deleted_at IS NULL
	`

	_, err = DB.Exec(query, object.SchemaID, object.Data, object.UpdatedAt, object.Version, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update object: %w", err)
	}

	return object, nil
}

// DeleteObject soft deletes an object
func DeleteObject(id string) error {
	// Check for references first
	refs, err := FindObjectReferences(id)
	if err != nil {
		return err
	}

	if len(refs.References) > 0 {
		return fmt.Errorf("cannot delete object: %d objects reference this object", refs.ReferenceCount)
	}

	now := time.Now()
	query := `UPDATE objects SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`
	result, err := DB.Exec(query, now, id)
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("object not found")
	}

	return nil
}

// FindObjectReferences finds all objects that reference the given object ID
func FindObjectReferences(objectID string) (*models.ReferenceList, error) {
	// Get all objects
	allObjects, err := ListObjects("")
	if err != nil {
		return nil, err
	}

	var references []models.ObjectReference

	// Search for the object ID in all objects' data
	for _, obj := range allObjects {
		if obj.ID == objectID {
			continue // Skip self
		}

		// Parse the JSON data
		var data interface{}
		if err := json.Unmarshal([]byte(obj.Data), &data); err != nil {
			continue
		}

		// Search for references in the data
		paths := findIDInJSON(data, objectID, "")
		for _, path := range paths {
			// Get schema info for display
			schema, err := GetSchema(obj.SchemaID)
			displayName := obj.ID
			if err == nil {
				// Try to extract a display name from the data
				var dataMap map[string]interface{}
				if err := json.Unmarshal([]byte(obj.Data), &dataMap); err == nil {
					if name, ok := dataMap["name"].(string); ok {
						displayName = name
					} else if title, ok := dataMap["title"].(string); ok {
						displayName = title
					}
				}
			}

			schemaName := "Unknown"
			if schema != nil {
				schemaName = schema.Name
			}

			references = append(references, models.ObjectReference{
				ObjectID:    obj.ID,
				Schema:      schemaName,
				FieldPath:   path,
				DisplayName: displayName,
			})
		}
	}

	return &models.ReferenceList{
		ObjectID:       objectID,
		ReferenceCount: len(references),
		References:     references,
	}, nil
}

// findIDInJSON recursively searches for an ID in JSON data
func findIDInJSON(data interface{}, targetID, currentPath string) []string {
	var paths []string

	switch v := data.(type) {
	case string:
		if v == targetID {
			paths = append(paths, currentPath)
		}
	case map[string]interface{}:
		for key, value := range v {
			newPath := key
			if currentPath != "" {
				newPath = currentPath + "." + key
			}
			paths = append(paths, findIDInJSON(value, targetID, newPath)...)
		}
	case []interface{}:
		for i, value := range v {
			newPath := fmt.Sprintf("%s[%d]", currentPath, i)
			if currentPath == "" {
				newPath = fmt.Sprintf("[%d]", i)
			}
			paths = append(paths, findIDInJSON(value, targetID, newPath)...)
		}
	}

	return paths
}

// GetObjectsBySchema retrieves all objects for a specific schema
func GetObjectsBySchema(schemaID string) ([]models.Object, error) {
	return ListObjects(schemaID)
}

// ExportAllData exports all schemas and objects as JSON
func ExportAllData() (map[string]interface{}, error) {
	schemas, err := ListSchemas()
	if err != nil {
		return nil, fmt.Errorf("failed to export schemas: %w", err)
	}

	objects, err := ListObjects("")
	if err != nil {
		return nil, fmt.Errorf("failed to export objects: %w", err)
	}

	export := map[string]interface{}{
		"schemas": schemas,
		"objects": objects,
		"exported_at": time.Now(),
	}

	return export, nil
}

// ImportData imports schemas and objects from JSON
func ImportData(data map[string]interface{}) error {
	// Start transaction
	tx, err := DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Import schemas
	if schemasData, ok := data["schemas"].([]interface{}); ok {
		for _, schemaData := range schemasData {
			schemaMap, ok := schemaData.(map[string]interface{})
			if !ok {
				continue
			}

			// Check if schema already exists
			if id, ok := schemaMap["id"].(string); ok {
				existing, _ := GetSchema(id)
				if existing != nil {
					continue // Skip if already exists
				}
			}

			// Insert schema
			query := `
				INSERT INTO schemas (id, name, schema, created_at, updated_at, version)
				VALUES (?, ?, ?, ?, ?, ?)
			`
			_, err := tx.Exec(query,
				schemaMap["id"],
				schemaMap["name"],
				schemaMap["schema"],
				schemaMap["created_at"],
				schemaMap["updated_at"],
				schemaMap["version"],
			)
			if err != nil {
				return fmt.Errorf("failed to import schema: %w", err)
			}
		}
	}

	// Import objects
	if objectsData, ok := data["objects"].([]interface{}); ok {
		for _, objectData := range objectsData {
			objectMap, ok := objectData.(map[string]interface{})
			if !ok {
				continue
			}

			// Check if object already exists
			if id, ok := objectMap["id"].(string); ok {
				existing, _ := GetObject(id)
				if existing != nil {
					continue // Skip if already exists
				}
			}

			// Insert object
			query := `
				INSERT INTO objects (id, schema_id, data, created_at, updated_at, deleted_at, version)
				VALUES (?, ?, ?, ?, ?, ?, ?)
			`
			_, err := tx.Exec(query,
				objectMap["id"],
				objectMap["schema_id"],
				objectMap["data"],
				objectMap["created_at"],
				objectMap["updated_at"],
				objectMap["deleted_at"],
				objectMap["version"],
			)
			if err != nil {
				return fmt.Errorf("failed to import object: %w", err)
			}
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// ValidateObjectData validates that the object data is valid JSON
func ValidateObjectData(data string) error {
	var js json.RawMessage
	if err := json.Unmarshal([]byte(data), &js); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return nil
}

// SearchObjectsInData searches for objects containing specific text in their data
func SearchObjectsInData(searchTerm string) ([]models.Object, error) {
	query := `
		SELECT id, schema_id, data, created_at, updated_at, deleted_at, version
		FROM objects
		WHERE deleted_at IS NULL AND data LIKE ?
		ORDER BY created_at DESC
	`

	rows, err := DB.Query(query, "%"+searchTerm+"%")
	if err != nil {
		return nil, fmt.Errorf("failed to search objects: %w", err)
	}
	defer rows.Close()

	var objects []models.Object
	for rows.Next() {
		var object models.Object
		var deletedAt sql.NullTime

		err := rows.Scan(
			&object.ID,
			&object.SchemaID,
			&object.Data,
			&object.CreatedAt,
			&object.UpdatedAt,
			&deletedAt,
			&object.Version,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan object: %w", err)
		}

		if deletedAt.Valid {
			object.DeletedAt = &deletedAt.Time
		}

		objects = append(objects, object)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating objects: %w", err)
	}

	return objects, nil
}
