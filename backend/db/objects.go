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
	now := time.Now().UTC()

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
		SELECT id, schema_id, data, created_at, updated_at, version
		FROM objects
		WHERE id = ? AND deleted_at IS NULL
	`

	err := DB.QueryRow(query, id).Scan(
		&object.ID,
		&object.SchemaID,
		&object.Data,
		&object.CreatedAt,
		&object.UpdatedAt,
		&object.Version,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get object: %w", err)
	}

	return object, nil
}

// ListObjects retrieves all objects, optionally filtered by schema
func ListObjects(schemaID string) ([]models.Object, error) {
	query := `
		SELECT id, schema_id, data, created_at, updated_at, version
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

		err := rows.Scan(
			&object.ID,
			&object.SchemaID,
			&object.Data,
			&object.CreatedAt,
			&object.UpdatedAt,
			&object.Version,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan object: %w", err)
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
	object := &models.Object{}
	query := `
		UPDATE objects
		SET schema_id = ?, data = ?, updated_at = ?, version = version + 1
		WHERE id = ? AND deleted_at IS NULL
		RETURNING id, schema_id, data, created_at, updated_at, version
	`

	err := DB.QueryRow(query, input.SchemaID, input.Data, time.Now().UTC(), id).Scan(
		&object.ID,
		&object.SchemaID,
		&object.Data,
		&object.CreatedAt,
		&object.UpdatedAt,
		&object.Version,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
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

	now := time.Now().UTC()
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
		return ErrNotFound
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

// ExportAllData exports all schemas and objects
func ExportAllData() (*models.ExportData, error) {
	schemas, err := ListSchemas()
	if err != nil {
		return nil, fmt.Errorf("failed to export schemas: %w", err)
	}

	objects, err := ListObjects("")
	if err != nil {
		return nil, fmt.Errorf("failed to export objects: %w", err)
	}

	return &models.ExportData{Schemas: schemas, Objects: objects, ExportedAt: time.Now().UTC()}, nil
}

// ImportData atomically imports schemas and objects, skipping rows whose ID already
// exists, and returns how many of each were inserted.
func ImportData(data models.ExportData) (int, int, error) {
	tx, err := DB.Begin()
	if err != nil {
		return 0, 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC()
	orNow := func(t time.Time) time.Time {
		if t.IsZero() {
			return now
		}
		return t.UTC()
	}
	insert := func(query string, args ...any) (int, error) {
		res, err := tx.Exec(query, args...)
		if err != nil {
			return 0, err
		}
		n, err := res.RowsAffected()
		return int(n), err
	}

	schemas := 0
	for _, s := range data.Schemas {
		if s.ID == "" {
			return 0, 0, fmt.Errorf("%w: schema %q has no id", ErrInvalidImport, s.Name)
		}
		n, err := insert(`
			INSERT INTO schemas (id, name, schema, created_at, updated_at, version)
			VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
			s.ID, s.Name, s.Schema, orNow(s.CreatedAt), orNow(s.UpdatedAt), max(s.Version, 1))
		if err != nil {
			return 0, 0, fmt.Errorf("failed to import schema %s: %w", s.ID, err)
		}
		schemas += n
	}

	objects := 0
	for _, o := range data.Objects {
		var schemaExists bool
		if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM schemas WHERE id = ?)`, o.SchemaID).Scan(&schemaExists); err != nil {
			return 0, 0, fmt.Errorf("failed to look up schema %s: %w", o.SchemaID, err)
		}
		if o.ID == "" || !schemaExists || !json.Valid([]byte(o.Data)) {
			return 0, 0, fmt.Errorf("%w: object %q needs an id, an existing schema_id and valid JSON data", ErrInvalidImport, o.ID)
		}
		deletedAt := o.DeletedAt
		if deletedAt != nil {
			utc := deletedAt.UTC()
			deletedAt = &utc
		}
		n, err := insert(`
			INSERT INTO objects (id, schema_id, data, created_at, updated_at, deleted_at, version)
			VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
			o.ID, o.SchemaID, o.Data, orNow(o.CreatedAt), orNow(o.UpdatedAt), deletedAt, max(o.Version, 1))
		if err != nil {
			return 0, 0, fmt.Errorf("failed to import object %s: %w", o.ID, err)
		}
		objects += n
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("failed to commit transaction: %w", err)
	}
	return schemas, objects, nil
}
