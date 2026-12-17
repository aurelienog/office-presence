package sqlite

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenCreatesDatabaseAndRunsMigrations(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")

	db, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open() returned an error: %v", err)
	}
	defer db.Close()

	// Verify that the database file was created.
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("database file was not created: %v", err)
	}

	// Verify that the users table exists.
	var tableName string
	err = db.QueryRowContext(
		ctx,
		"SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?",
		"users",
	).Scan(&tableName)

	if err != nil {
		t.Fatalf("users table was not created: %v", err)
	}

	if tableName != "users" {
		t.Errorf("expected table name 'users', got %q", tableName)
	}
}

func TestOpenPreservesDataOnReopen(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")

	// First opening: create the database and insert a user.
	db, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("first Open() returned an error: %v", err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO users (
			id, username, email, display_name, registered_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?)
	`,
		"user-123",
		"testuser",
		"test@example.com",
		"Test User",
		"2026-01-01T10:00:00Z",
		"2026-01-01T10:00:00Z",
	)
	if err != nil {
		db.Close()
		t.Fatalf("failed to insert test user: %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("failed to close database: %v", err)
	}

	// Second opening: verify that the existing data is preserved.
	db, err = Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("second Open() returned an error: %v", err)
	}
	defer db.Close()

	var username string
	err = db.QueryRowContext(
		ctx,
		"SELECT username FROM users WHERE id = ?",
		"user-123",
	).Scan(&username)

	if err != nil {
		t.Fatalf("failed to retrieve user after reopening database: %v", err)
	}

	if username != "testuser" {
		t.Errorf("expected username 'testuser', got %q", username)
	}
}
