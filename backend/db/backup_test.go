package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadOnlyURI(t *testing.T) {
	const query = "?mode=ro&_pragma=busy_timeout(5000)"
	for path, want := range map[string]string{
		"/dir/source #1.db":   "file:///dir/source%20%231.db",
		"C:/dir/source #1.db": "file:///C:/dir/source%20%231.db",
	} {
		if got := readOnlyURI(path); got != want+query {
			t.Errorf("readOnlyURI(%q) = %q, want %q", path, got, want+query)
		}
	}
}

func TestBackupAndRestore(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source #1.db")
	backup := filepath.Join(dir, "backup.db")
	destination := filepath.Join(dir, "restore.db")
	database := testDatabase(t, source)
	execSQL(t, database, "PRAGMA journal_mode = WAL")
	execSQL(t, database, "CREATE TABLE entries (value TEXT)")
	execSQL(t, database, "INSERT INTO entries VALUES ('backed up')")
	if _, err := os.Stat(source + "-wal"); err != nil {
		t.Fatal(err)
	}
	if err := Backup(t.Context(), source, backup); err != nil {
		t.Fatal(err)
	}
	execSQL(t, database, "UPDATE entries SET value = 'after backup'")
	baseline := testDatabase(t, destination)
	execSQL(t, baseline, "CREATE TABLE entries (value TEXT)")
	execSQL(t, baseline, "INSERT INTO entries VALUES ('old destination')")
	if err := baseline.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(destination)
	if err != nil {
		t.Fatal(err)
	}
	if err := Restore(t.Context(), backup, destination); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(destination)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(before, after) {
		t.Fatal("restore modified destination in place")
	}
	for _, name := range []string{backup, destination} {
		var value string
		if err := testDatabase(t, name).QueryRow("SELECT value FROM entries").Scan(&value); err != nil {
			t.Fatal(err)
		}
		if value != "backed up" {
			t.Errorf("%s: got %q, want the backed-up value", name, value)
		}
	}
}

func TestBackupEmptyDatabase(t *testing.T) {
	dir := t.TempDir()
	source, backup := filepath.Join(dir, "empty.db"), filepath.Join(dir, "backup.db")
	execSQL(t, testDatabase(t, source), "VACUUM")
	if err := Backup(t.Context(), source, backup); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := testDatabase(t, backup).QueryRow("SELECT count(*) FROM sqlite_schema").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("empty database snapshot has %d schema entries", count)
	}
}

func TestSnapshotFailuresPreserveDestination(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.db")
	execSQL(t, testDatabase(t, valid), "VACUUM")
	invalid := filepath.Join(dir, "invalid.db")
	if err := os.WriteFile(invalid, []byte("not SQLite"), 0600); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(dir, "truncated.db")
	if err := os.WriteFile(empty, nil, 0600); err != nil {
		t.Fatal(err)
	}
	corrupt := filepath.Join(dir, "corrupt.db")
	database := testDatabase(t, corrupt)
	execSQL(t, database, "CREATE TABLE entries (value INTEGER)")
	execSQL(t, database, "INSERT INTO entries VALUES (0)")
	execSQL(t, database, "CREATE INDEX entries_value ON entries(value) WHERE value > 0")
	execSQL(t, database, "PRAGMA writable_schema = ON")
	execSQL(t, database, "UPDATE sqlite_schema SET sql = 'CREATE INDEX entries_value ON entries(value)' WHERE name = 'entries_value'")
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	for _, tc := range []struct {
		name, source, want string
		snapshot           func(context.Context, string, string) error
		ctx                context.Context
		sidecar            bool
	}{
		{"missing backup", filepath.Join(dir, "missing.db"), "stat source", Restore, t.Context(), false},
		{"zero-byte backup", empty, "non-empty SQLite file", Restore, t.Context(), false},
		{"invalid source", invalid, "create snapshot", Backup, t.Context(), false},
		{"failed integrity check", corrupt, "SQLite integrity check failed", Restore, t.Context(), false},
		{"destination sidecar", valid, "destination has a SQLite sidecar", Restore, t.Context(), true},
		{"canceled backup", valid, "context canceled", Backup, canceled, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			targetDir := t.TempDir()
			destination := filepath.Join(targetDir, "destination.db")
			const original = "original destination"
			if err := os.WriteFile(destination, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			if tc.sidecar {
				if err := os.WriteFile(destination+"-wal", nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := tc.snapshot(tc.ctx, tc.source, destination); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want %q", err, tc.want)
			}
			if got, err := os.ReadFile(destination); err != nil || string(got) != original {
				t.Errorf("destination changed (read error: %v)", err)
			}
			if staged, err := filepath.Glob(filepath.Join(targetDir, ".sqlite-snapshot-*")); err != nil || len(staged) != 0 {
				t.Errorf("staging files left behind: %v, %v", staged, err)
			}
		})
	}
}

func testDatabase(t *testing.T, path string) *sql.DB {
	t.Helper()
	database, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	database.SetMaxOpenConns(1)
	t.Cleanup(func() { database.Close() })
	return database
}

func execSQL(t *testing.T, database *sql.DB, query string) {
	t.Helper()
	if _, err := database.Exec(query); err != nil {
		t.Fatal(err)
	}
}
