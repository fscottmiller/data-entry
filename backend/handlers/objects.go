package handlers

import (
	"data-entry-app/db"
	"data-entry-app/models"
	"io"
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
		if err.Error() == "object not found" {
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
	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_REQUEST",
			"Invalid request body",
			nil,
		))
	}

	if err := db.ImportData(data); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"IMPORT_ERROR",
			"Failed to import database: "+err.Error(),
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(map[string]interface{}{
		"imported": true,
	}))
}

// ExportDBFile exports the SQLite database file
func ExportDBFile(c *fiber.Ctx) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"EXPORT_ERROR",
			"Failed to get home directory",
			nil,
		))
	}

	dbPath := homeDir + "/.data-entry-app/data.db"

	// Check if file exists
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"NOT_FOUND",
			"Database file not found",
			nil,
		))
	}

	return c.Download(dbPath, "data-entry-app.db")
}

// ImportDBFile imports a SQLite database file
func ImportDBFile(c *fiber.Ctx) error {
	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_REQUEST",
			"No file uploaded",
			nil,
		))
	}

	// Save to temporary location first
	tempPath := "/tmp/data-entry-import.db"
	if err := c.SaveFile(file, tempPath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"IMPORT_ERROR",
			"Failed to save uploaded file",
			nil,
		))
	}

	// Verify it's a valid SQLite database
	testDB, err := db.DB.Driver().Open(tempPath)
	if err != nil {
		os.Remove(tempPath)
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_FILE",
			"Uploaded file is not a valid SQLite database",
			nil,
		))
	}
	testDB.Close()

	// Copy to actual location
	homeDir, err := os.UserHomeDir()
	if err != nil {
		os.Remove(tempPath)
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"IMPORT_ERROR",
			"Failed to get home directory",
			nil,
		))
	}

	dbPath := homeDir + "/.data-entry-app/data.db"

	// Backup existing database
	backupPath := homeDir + "/.data-entry-app/data.db.backup"
	if _, err := os.Stat(dbPath); err == nil {
		// Copy existing db to backup
		srcFile, err := os.Open(dbPath)
		if err != nil {
			os.Remove(tempPath)
			return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
				"IMPORT_ERROR",
				"Failed to backup existing database",
				nil,
			))
		}
		defer srcFile.Close()

		dstFile, err := os.Create(backupPath)
		if err != nil {
			os.Remove(tempPath)
			return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
				"IMPORT_ERROR",
				"Failed to create backup file",
				nil,
			))
		}
		defer dstFile.Close()

		if _, err := io.Copy(dstFile, srcFile); err != nil {
			os.Remove(tempPath)
			return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
				"IMPORT_ERROR",
				"Failed to backup database",
				nil,
			))
		}
	}

	// Move temp file to actual location
	if err := os.Rename(tempPath, dbPath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"IMPORT_ERROR",
			"Failed to import database file",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(map[string]interface{}{
		"imported": true,
		"message":  "Database imported successfully. Server restart required.",
	}))
}
