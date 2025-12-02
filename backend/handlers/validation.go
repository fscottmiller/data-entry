package handlers

import (
	"bytes"
	"data-entry-app/db"
	"data-entry-app/models"
	"encoding/json"

	"github.com/gofiber/fiber/v2"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

// ValidateRequest represents a validation request
type ValidateRequest struct {
	SchemaID string `json:"schema_id"`
	Data     string `json:"data"`
}

// ValidateObject validates data against a schema
func ValidateObject(c *fiber.Ctx) error {
	var req ValidateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.NewErrorResponse(
			"INVALID_REQUEST",
			"Invalid request body",
			nil,
		))
	}

	// Get schema
	schema, err := db.GetSchema(req.SchemaID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.NewErrorResponse(
			"SCHEMA_NOT_FOUND",
			"Schema not found",
			nil,
		))
	}

	// Validate data
	validationErrors, err := validateAgainstSchema(schema.Schema, req.Data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(
			"VALIDATION_ERROR",
			err.Error(),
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

	return c.JSON(models.NewSuccessResponse(map[string]interface{}{
		"valid": true,
	}))
}

// validateAgainstSchema validates JSON data against a JSON Schema
func validateAgainstSchema(schemaStr, dataStr string) ([]models.ValidationError, error) {
	// Parse schema
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("schema.json", bytes.NewReader([]byte(schemaStr))); err != nil {
		return nil, err
	}

	schema, err := compiler.Compile("schema.json")
	if err != nil {
		return nil, err
	}

	// Parse data
	var data interface{}
	if err := json.Unmarshal([]byte(dataStr), &data); err != nil {
		return []models.ValidationError{
			{
				Field:   "data",
				Message: "Invalid JSON: " + err.Error(),
			},
		}, nil
	}

	// Validate
	if err := schema.Validate(data); err != nil {
		// Convert validation errors to our format
		if ve, ok := err.(*jsonschema.ValidationError); ok {
			return convertValidationErrors(ve), nil
		}
		return []models.ValidationError{
			{
				Field:   "data",
				Message: err.Error(),
			},
		}, nil
	}

	return nil, nil
}

// convertValidationErrors converts jsonschema validation errors to our format
func convertValidationErrors(ve *jsonschema.ValidationError) []models.ValidationError {
	var errors []models.ValidationError

	// Add the main error
	errors = append(errors, models.ValidationError{
		Field:   ve.InstanceLocation,
		Message: ve.Message,
	})

	// Add nested errors
	for _, cause := range ve.Causes {
		errors = append(errors, convertValidationErrors(cause)...)
	}

	return errors
}
