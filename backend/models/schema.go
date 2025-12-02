package models

import (
	"time"
)

// Schema represents a JSON Schema definition
type Schema struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Schema    string    `json:"schema"` // JSON Schema as string
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`
}

// SchemaInput for creating/updating schemas
type SchemaInput struct {
	Name   string `json:"name" validate:"required"`
	Schema string `json:"schema" validate:"required"`
}
