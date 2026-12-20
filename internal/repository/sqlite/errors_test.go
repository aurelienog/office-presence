package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/aurelienog/office-presence/internal/repository"
)

func TestMapError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		expectedErr error
	}{
		{
			name:        "nil error",
			err:         nil,
			expectedErr: nil,
		},
		{
			name:        "no rows",
			err:         sql.ErrNoRows,
			expectedErr: repository.ErrNotFound,
		},
		{
			name:        "canceled context",
			err:         context.Canceled,
			expectedErr: context.Canceled,
		},
		{
			name:        "deadline exceeded",
			err:         context.DeadlineExceeded,
			expectedErr: context.DeadlineExceeded,
		},
		{
			name:        "connection closed",
			err:         sql.ErrConnDone,
			expectedErr: repository.ErrUnavailable,
		},
		{
			name:        "unknown error",
			err:         errors.New("unexpected failure"),
			expectedErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapError(tt.err)

			if tt.expectedErr == nil {
				if tt.err == nil {
					if got != nil {
						t.Fatalf("expected nil, got %v", got)
					}
					return
				}

				if !errors.Is(got, tt.err) {
					t.Fatalf("expected original error to be wrapped, got %v", got)
				}
				return
			}

			if !errors.Is(got, tt.expectedErr) {
				t.Errorf("expected error %v, got %v",
					tt.expectedErr, got)
			}
		})
	}
}

func TestMapError_SQLiteUniqueConstraint(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE users (
			username TEXT NOT NULL UNIQUE
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`INSERT INTO users (username) VALUES ('alice')`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`INSERT INTO users (username) VALUES ('alice')`)
	if err == nil {
		t.Fatal("expected unique constraint error")
	}

	got := mapError(err)

	if !errors.Is(got, repository.ErrConflict) {
		t.Errorf("expected ErrConflict, got %v", got)
	}
}

func TestMapError_WrappedSQLiteError(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE users (
			username TEXT NOT NULL UNIQUE
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`INSERT INTO users (username) VALUES ('alice')`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`INSERT INTO users (username) VALUES ('alice')`)
	if err == nil {
		t.Fatal("expected unique constraint error")
	}

	wrappedErr := fmt.Errorf("insert user: %w", err)
	got := mapError(wrappedErr)

	if !errors.Is(got, repository.ErrConflict) {
		t.Errorf("expected ErrConflict, got %v", got)
	}
}

func TestMapError_SQLiteReadOnly(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "readonly.db")

	db, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
		CREATE TABLE users (
			username TEXT NOT NULL
		)
	`)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	readOnlyDB, err := sql.Open(
		"sqlite",
		"file:"+databasePath+"?mode=ro",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer readOnlyDB.Close()

	_, err = readOnlyDB.Exec(
		`INSERT INTO users (username) VALUES ('alice')`,
	)
	if err == nil {
		t.Fatal("expected SQLite read-only error")
	}

	got := mapError(err)

	if !errors.Is(got, repository.ErrUnavailable) {
		t.Errorf("expected ErrUnavailable, got %v", got)
	}
}
