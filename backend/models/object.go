package models

import (
	"time"
)

// Object represents a data object
type Object struct {
	ID        string     `json:"id"`
	SchemaID  string     `json:"schema_id"`
	Data      string     `json:"data"` // JSON data as string
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	Version   int        `json:"version"`
}

// ObjectInput for creating/updating objects
type ObjectInput struct {
	SchemaID string `json:"schema_id" validate:"required"`
	Data     string `json:"data" validate:"required"`
}

// ObjectReference represents a reference to an object
type ObjectReference struct {
	ObjectID    string `json:"object_id"`
	Schema      string `json:"schema"`
	FieldPath   string `json:"field_path"`
	DisplayName string `json:"display_name"`
}

// ReferenceList represents the list of references to an object
type ReferenceList struct {
	ObjectID       string            `json:"object_id"`
	ReferenceCount int               `json:"reference_count"`
	References     []ObjectReference `json:"references"`
}

// ExportData is the JSON backup format produced by GET /api/export and accepted by POST /api/import
type ExportData struct {
	Schemas    []Schema  `json:"schemas"`
	Objects    []Object  `json:"objects"`
	ExportedAt time.Time `json:"exported_at"`
}
