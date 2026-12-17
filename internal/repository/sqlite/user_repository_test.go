package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
)

func newTestUserRepository(t *testing.T) *UserRepository {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")

	db, err := Open(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close test database: %v", err)
		}
	})

	return NewUserRepository(db)
}

func TestUserRepository_FindByID(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	registeredAt := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 12, 17, 10, 30, 0, 0, time.UTC)

	expected := domain.User{
		ID:           "user-123",
		Username:     "aur",
		Email:        "aur@example.com",
		DisplayName:  "Aurelien",
		RegisteredAt: registeredAt,
		UpdatedAt:    updatedAt,
	}

	if err := repo.Create(ctx, expected); err != nil {
		t.Fatalf("Create() returned an unexpected error: %v", err)
	}

	got, err := repo.FindByID(ctx, expected.ID)
	if err != nil {
		t.Fatalf("FindByID() returned an unexpected error: %v", err)
	}

	if got.ID != expected.ID {
		t.Errorf("expected ID %q, got %q", expected.ID, got.ID)
	}

	if got.Username != expected.Username {
		t.Errorf("expected username %q, got %q", expected.Username, got.Username)
	}

	if got.Email != expected.Email {
		t.Errorf("expected email %q, got %q", expected.Email, got.Email)
	}

	if got.DisplayName != expected.DisplayName {
		t.Errorf("expected display name %q, got %q", expected.DisplayName, got.DisplayName)
	}

	if !got.RegisteredAt.Equal(expected.RegisteredAt) {
		t.Errorf("expected RegisteredAt %v, got %v", expected.RegisteredAt, got.RegisteredAt)
	}

	if !got.UpdatedAt.Equal(expected.UpdatedAt) {
		t.Errorf("expected UpdatedAt %v, got %v", expected.UpdatedAt, got.UpdatedAt)
	}
}

func TestUserRepository_FindByID_NotFound(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	_, err := repo.FindByID(ctx, "nonexistent-user")

	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
