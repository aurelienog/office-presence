package sqlite

import (
	"context"
	"errors"

	"testing"
	"time"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
)

func TestUserRepository_Delete(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	user := domain.User{
		ID:           "user-123",
		Username:     "sim",
		Email:        "sim@example.com",
		DisplayName:  "Simon",
		RegisteredAt: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
		UpdatedAt:    time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
	}

	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	if err := repo.Delete(ctx, user.ID); err != nil {
		t.Fatalf("Delete() returned an unexpected error: %v", err)
	}

	_, err := repo.FindByID(ctx, user.ID)

	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("expected ErrNotFound after deletion, got %v", err)
	}
}

func TestUserRepository_Delete_NotFound(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	err := repo.Delete(ctx, "nonexistent-user")

	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
