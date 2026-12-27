package main

import (
	"data-entry-app/db"
	"path/filepath"
	"strings"
	"testing"
)

func TestDatabaseCommands(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	database, err := db.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	if _, err := database.Exec("INSERT INTO schemas (id, name, schema) VALUES ('test', 'Original', '{}')"); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	backup := filepath.Join(t.TempDir(), "backup.db")
	if err := runDatabaseCommand(t.Context(), []string{"backup", backup}); err != nil {
		t.Fatal(err)
	}

	freshHome := t.TempDir()
	t.Setenv("HOME", freshHome)
	t.Setenv("USERPROFILE", freshHome)
	if err := runDatabaseCommand(t.Context(), []string{"restore", backup}); err != nil {
		t.Fatal(err)
	}
	restored, err := db.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	var name string
	if err := restored.QueryRow("SELECT name FROM schemas WHERE id = 'test'").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Original" {
		t.Errorf("restored schema name = %q, want Original", name)
	}
}

func TestDatabaseCommandUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"backup"}, {"backup", ""}, {"restore", "backup.db", "extra"}, {"unknown", "backup.db"}} {
		if err := runDatabaseCommand(t.Context(), args); err == nil || !strings.Contains(err.Error(), "usage: data-entry-app backup <dest> | data-entry-app restore <src>") {
			t.Errorf("runDatabaseCommand(%q) = %v, want usage error", args, err)
		}
	}
}
