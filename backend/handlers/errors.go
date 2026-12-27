package handlers

import (
	"data-entry-app/db"
	"data-entry-app/models"

	"github.com/gofiber/fiber/v2"
)

func databaseError(c *fiber.Ctx, err error, errorCode, message string) error {
	if db.IsForeignKeyError(err) {
		return fiber.NewError(fiber.StatusConflict, "The referenced schema no longer exists")
	}
	return c.Status(fiber.StatusInternalServerError).JSON(models.NewErrorResponse(errorCode, message, nil))
}

// ErrorHandler is the custom error handler for Fiber
func ErrorHandler(c *fiber.Ctx, err error) error {
	// Default to 500
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	// Check if it's a Fiber error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	// Map status codes to error codes
	errorCode := "INTERNAL_ERROR"
	switch code {
	case fiber.StatusBadRequest:
		errorCode = "BAD_REQUEST"
	case fiber.StatusNotFound:
		errorCode = "NOT_FOUND"
	case fiber.StatusUnauthorized:
		errorCode = "UNAUTHORIZED"
	case fiber.StatusForbidden:
		errorCode = "FORBIDDEN"
	case fiber.StatusConflict:
		errorCode = "CONFLICT"
	case fiber.StatusUnprocessableEntity:
		errorCode = "VALIDATION_ERROR"
	}

	return c.Status(code).JSON(models.NewErrorResponse(
		errorCode,
		message,
		nil,
	))
}
