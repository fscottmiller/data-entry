package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var DB *sql.DB

// Path is the on-disk location of the SQLite database, set by InitDB.
var Path string

// ErrNotFound is returned when a schema or object does not exist.
var ErrNotFound = errors.New("not found")

// ErrInvalidImport is returned when import data is incomplete or inconsistent.
var ErrInvalidImport = errors.New("invalid import")

// IsForeignKeyError reports whether SQLite rejected a foreign key violation.
func IsForeignKeyError(err error) bool {
	return sqliteErrorCode(err) == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
}

func sqliteErrorCode(err error) int {
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) {
		return sqliteErr.Code()
	}
	return 0
}

// DatabasePath returns the location of the application's SQLite database.
func DatabasePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(homeDir, ".data-entry-app", "data.db"), nil
}

// InitDB initializes the SQLite database
func InitDB() (*sql.DB, error) {
	path, err := DatabasePath()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	Path = path

	// Open database
	db, err := sql.Open("sqlite", Path+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	// SQLite allows one writer; a single connection serializes access instead of
	// failing concurrent requests with SQLITE_BUSY.
	db.SetMaxOpenConns(1)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Create tables
	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	DB = db
	return db, nil
}

func createTables(db *sql.DB) error {
	schemaTable := `
	CREATE TABLE IF NOT EXISTS schemas (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		schema TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		version INTEGER DEFAULT 1
	);`

	objectsTable := `
	CREATE TABLE IF NOT EXISTS objects (
		id TEXT PRIMARY KEY,
		schema_id TEXT NOT NULL,
		data TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		deleted_at DATETIME,
		version INTEGER DEFAULT 1,
		FOREIGN KEY (schema_id) REFERENCES schemas(id) ON DELETE RESTRICT
	);`

	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_objects_schema_id ON objects(schema_id);`,
		`CREATE INDEX IF NOT EXISTS idx_objects_created_at ON objects(created_at);`,
		`CREATE INDEX IF NOT EXISTS idx_objects_deleted_at ON objects(deleted_at);`,
	}

	// Execute schema creation
	if _, err := db.Exec(schemaTable); err != nil {
		return fmt.Errorf("failed to create schemas table: %w", err)
	}

	if _, err := db.Exec(objectsTable); err != nil {
		return fmt.Errorf("failed to create objects table: %w", err)
	}

	// Create indexes
	for _, idx := range indexes {
		if _, err := db.Exec(idx); err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	return nil
}
