package db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Backup creates a verified SQLite snapshot, including committed WAL data, and
// atomically replaces destination. The destination must not be open.
func Backup(ctx context.Context, source, destination string) error {
	return snapshot(ctx, source, destination, false)
}

// Restore atomically replaces destination with a verified copy of backup.
// Close all SQLite connections to destination before restoring.
func Restore(ctx context.Context, backup, destination string) error {
	return snapshot(ctx, backup, destination, true)
}

func snapshot(ctx context.Context, source, destination string, verifySource bool) error {
	destination, err := filepath.Abs(destination)
	if err != nil {
		return fmt.Errorf("resolve destination: %w", err)
	}
	sourceInfo, err := os.Stat(source)
	if err != nil {
		return fmt.Errorf("stat source: %w", err)
	}
	if !sourceInfo.Mode().IsRegular() || sourceInfo.Size() == 0 {
		return fmt.Errorf("source is not a non-empty SQLite file: %s", source)
	}
	if info, err := os.Lstat(destination); err == nil {
		if !info.Mode().IsRegular() || os.SameFile(sourceInfo, info) {
			return fmt.Errorf("destination must be a separate regular file: %s", destination)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("stat destination: %w", err)
	}
	for _, suffix := range []string{"-journal", "-wal", "-shm"} {
		path := destination + suffix
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("destination has a SQLite sidecar: %s", path)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("stat destination sidecar: %w", err)
		}
	}

	database, err := openReadOnly(source)
	if err != nil {
		return err
	}
	defer database.Close()
	if verifySource {
		if err := checkIntegrity(ctx, database); err != nil {
			return fmt.Errorf("verify backup: %w", err)
		}
	}

	staged, err := os.CreateTemp(filepath.Dir(destination), ".sqlite-snapshot-*")
	if err != nil {
		return fmt.Errorf("stage snapshot: %w", err)
	}
	defer os.Remove(staged.Name())
	if err := staged.Close(); err != nil {
		return fmt.Errorf("close staged file: %w", err)
	}
	if _, err := database.ExecContext(ctx, "VACUUM INTO ?", staged.Name()); err != nil {
		return fmt.Errorf("create snapshot: %w", err)
	}

	if err := verifySnapshot(ctx, staged.Name()); err != nil {
		return fmt.Errorf("verify snapshot: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(staged.Name(), destination); err != nil {
		return fmt.Errorf("publish snapshot: %w", err)
	}
	return nil
}

func openReadOnly(path string) (*sql.DB, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve SQLite path: %w", err)
	}
	return sql.Open("sqlite", readOnlyURI(filepath.ToSlash(absolute)))
}

func readOnlyURI(slashPath string) string {
	if !strings.HasPrefix(slashPath, "/") {
		slashPath = "/" + slashPath
	}
	uri := url.URL{Scheme: "file", Path: slashPath, RawQuery: "mode=ro&_pragma=busy_timeout(5000)"}
	return uri.String()
}

func verifySnapshot(ctx context.Context, path string) error {
	// VACUUM INTO does not sync its output before returning.
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	database, err := openReadOnly(path)
	if err != nil {
		return err
	}
	defer database.Close()
	if err := checkIntegrity(ctx, database); err != nil {
		return err
	}
	return file.Sync()
}

func checkIntegrity(ctx context.Context, database *sql.DB) error {
	var result string
	if err := database.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("SQLite integrity check failed: %s", result)
	}
	return nil
}
