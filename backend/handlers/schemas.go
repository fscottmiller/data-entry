package handlers

import (
	"data-entry-app/db"
	"data-entry-app/models"
	"errors"

	"github.com/gofiber/fiber/v2"
)

// ListSchemas returns all schemas
func ListSchemas(c *fiber.Ctx) error {
	schemas, err := db.ListSchemas()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"DATABASE_ERROR",
			"Failed to retrieve schemas",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(schemas))
}

// GetSchema returns a single schema by ID
func GetSchema(c *fiber.Ctx) error {
	id := c.Params("id")

	schema, err := db.GetSchema(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"NOT_FOUND",
			"Schema not found",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(schema))
}

// CreateSchema creates a new schema
func CreateSchema(c *fiber.Ctx) error {
	var input models.SchemaInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_REQUEST",
			"Invalid request body",
			nil,
		))
	}

	if verr := invalidSchemaInput(input); verr != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_SCHEMA",
			verr.Message,
			[]models.ValidationError{*verr},
		))
	}

	schema, err := db.CreateSchema(input)
	if errors.Is(err, db.ErrConflict) {
		return fiber.NewError(fiber.StatusConflict, db.ErrConflict.Error())
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"DATABASE_ERROR",
			"Failed to create schema",
			nil,
		))
	}

	return c.Status(fiber.StatusCreated).JSON(models.NewSuccessResponse(schema))
}

// UpdateSchema updates an existing schema
func UpdateSchema(c *fiber.Ctx) error {
	id := c.Params("id")

	var input models.SchemaInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_REQUEST",
			"Invalid request body",
			nil,
		))
	}

	if verr := invalidSchemaInput(input); verr != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_SCHEMA",
			verr.Message,
			[]models.ValidationError{*verr},
		))
	}

	// TODO: Implement schema migration logic here
	// For now, just update the schema

	schema, err := db.UpdateSchema(id, input)
	if errors.Is(err, db.ErrConflict) {
		return fiber.NewError(fiber.StatusConflict, db.ErrConflict.Error())
	}
	if errors.Is(err, db.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"NOT_FOUND",
			"Schema not found",
			nil,
		))
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"DATABASE_ERROR",
			"Failed to update schema",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(schema))
}

// DeleteSchema deletes a schema
func DeleteSchema(c *fiber.Ctx) error {
	id := c.Params("id")

	err := db.DeleteSchema(id)
	if err != nil {
		if errors.Is(err, db.ErrSchemaInUse) {
			return fiber.NewError(fiber.StatusConflict, "Cannot delete schema because objects still use it")
		}
		if errors.Is(err, db.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
				"NOT_FOUND",
				"Schema not found",
				nil,
			))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"DATABASE_ERROR",
			"Failed to delete schema",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(map[string]interface{}{
		"deleted": true,
	}))
}

// GetSchemaObjects returns all objects for a schema
func GetSchemaObjects(c *fiber.Ctx) error {
	id := c.Params("id")

	// Verify schema exists
	_, err := db.GetSchema(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"NOT_FOUND",
			"Schema not found",
			nil,
		))
	}

	objects, err := db.GetObjectsBySchema(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"DATABASE_ERROR",
			"Failed to retrieve objects",
			nil,
		))
	}

	return c.JSON(models.NewSuccessResponse(objects))
}
