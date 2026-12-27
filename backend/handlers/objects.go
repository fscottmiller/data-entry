package handlers

import (
	"data-entry-app/db"
	"data-entry-app/models"
	"encoding/json"
	"errors"
	"os"

	"github.com/gofiber/fiber/v2"
)

// ListObjects returns all objects, optionally filtered by schema
func ListObjects(c *fiber.Ctx) error {
	schemaID := c.Query("schema_id", "")

	objects, err := db.ListObjects(schemaID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"DATABASE_ERROR",
			"Failed to retrieve objects",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(objects))
}

// GetObject returns a single object by ID
func GetObject(c *fiber.Ctx) error {
	id := c.Params("id")

	object, err := db.GetObject(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"NOT_FOUND",
			"Object not found",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(object))
}

// CreateObject creates a new object
func CreateObject(c *fiber.Ctx) error {
	var input models.ObjectInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_REQUEST",
			"Invalid request body",
			nil,
		))
	}

	// Verify schema exists
	schema, err := db.GetSchema(input.SchemaID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"SCHEMA_NOT_FOUND",
			"Schema not found",
			nil,
		))
	}

	// Validate data against schema
	validationErrors, err := validateAgainstSchema(schema.Schema, input.Data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Failed to validate data",
			nil,
		))
	}

	if len(validationErrors) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(models.NewErrorResponse(
			"VALIDATION_FAILED",
			"Data does not match schema",
			validationErrors,
		))
	}

	object, err := db.CreateObject(input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"DATABASE_ERROR",
			"Failed to create object",
			nil,
		))
	}

	return c.Status(fiber.StatusCreated).JSON(models.NewSuccessResponse(object))
}

// UpdateObject updates an existing object
func UpdateObject(c *fiber.Ctx) error {
	id := c.Params("id")

	var input models.ObjectInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_REQUEST",
			"Invalid request body",
			nil,
		))
	}

	// Verify schema exists
	schema, err := db.GetSchema(input.SchemaID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"SCHEMA_NOT_FOUND",
			"Schema not found",
			nil,
		))
	}

	// Validate data against schema
	validationErrors, err := validateAgainstSchema(schema.Schema, input.Data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Failed to validate data",
			nil,
		))
	}

	if len(validationErrors) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(models.NewErrorResponse(
			"VALIDATION_FAILED",
			"Data does not match schema",
			validationErrors,
		))
	}

	object, err := db.UpdateObject(id, input)
	if errors.Is(err, db.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"NOT_FOUND",
			"Object not found",
			nil,
		))
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"DATABASE_ERROR",
			"Failed to update object",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(object))
}

// DeleteObject deletes an object
func DeleteObject(c *fiber.Ctx) error {
	id := c.Params("id")

	err := db.DeleteObject(id)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
				"NOT_FOUND",
				"Object not found",
				nil,
			))
		}
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"DELETE_FAILED",
			err.Error(),
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(map[string]interface{}{
		"deleted": true,
	}))
}

// GetObjectReferences returns all objects that reference this object
func GetObjectReferences(c *fiber.Ctx) error {
	id := c.Params("id")

	// Verify object exists
	_, err := db.GetObject(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"NOT_FOUND",
			"Object not found",
			nil,
		))
	}

	references, err := db.FindObjectReferences(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"DATABASE_ERROR",
			"Failed to find references",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(references))
}

// ExportDatabase exports all data as JSON
func ExportDatabase(c *fiber.Ctx) error {
	data, err := db.ExportAllData()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"EXPORT_ERROR",
			"Failed to export database",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(data))
}

// ImportDatabase imports data from JSON
func ImportDatabase(c *fiber.Ctx) error {
	// Accept both the raw payload and the response envelope written by GET /api/export.
	var body struct {
		models.ExportData
		Data *models.ExportData `json:"data"`
	}
	if err := json.Unmarshal(c.Body(), &body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_REQUEST",
			"Invalid request body",
			nil,
		))
	}
	data := body.ExportData
	if body.Data != nil {
		data = *body.Data
	}

	for _, s := range data.Schemas {
		if verr := invalidSchemaInput(models.SchemaInput{Name: s.Name, Schema: s.Schema}); verr != nil {
			return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
				"INVALID_IMPORT",
				"Schema "+s.ID+": "+verr.Message,
				nil,
			))
		}
	}

	schemas, objects, err := db.ImportData(data)
	if errors.Is(err, db.ErrInvalidImport) {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_IMPORT",
			err.Error(),
			nil,
		))
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"IMPORT_ERROR",
			"Failed to import database",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(map[string]interface{}{
		"imported": true,
		"schemas":  schemas,
		"objects":  objects,
	}))
}

// ExportDBFile exports the SQLite database file
func ExportDBFile(c *fiber.Ctx) error {
	// Check if file exists
	if _, err := os.Stat(db.Path); os.IsNotExist(err) {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"NOT_FOUND",
			"Database file not found",
			nil,
		))
	}

	return c.Download(db.Path, "data-entry-app.db")
}
