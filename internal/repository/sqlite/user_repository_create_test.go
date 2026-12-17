package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
)

func TestUserRepository_Create(t *testing.T) {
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
		t.Fatalf("Create() returned an unexpected error: %v", err)
	}

	got, err := repo.FindByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("FindByID() returned an unexpected error: %v", err)
	}

	if got.ID != user.ID {
		t.Errorf("expected ID %q, got %q", user.ID, got.ID)
	}

	if got.Username != user.Username {
		t.Errorf("expected username %q, got %q", user.Username, got.Username)
	}

	if got.Email != user.Email {
		t.Errorf("expected email %q, got %q", user.Email, got.Email)
	}

	if got.DisplayName != user.DisplayName {
		t.Errorf("expected display name %q, got %q", user.DisplayName, got.DisplayName)
	}

	if !got.RegisteredAt.Equal(user.RegisteredAt) {
		t.Errorf("expected RegisteredAt %v, got %v", user.RegisteredAt, got.RegisteredAt)
	}

	if !got.UpdatedAt.Equal(user.UpdatedAt) {
		t.Errorf("expected UpdatedAt %v, got %v", user.UpdatedAt, got.UpdatedAt)
	}
}

func TestUserRepository_Create_Conflict(t *testing.T) {
	tests := []struct {
		name  string
		user2 domain.User
	}{
		{
			name: "duplicate username",
			user2: domain.User{
				ID:           "user-2",
				Username:     "aur",
				Email:        "another@example.com",
				DisplayName:  "Another User",
				RegisteredAt: time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC),
				UpdatedAt:    time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC),
			},
		},
		{
			name: "duplicate email",
			user2: domain.User{
				ID:           "user-2",
				Username:     "another",
				Email:        "aur@example.com",
				DisplayName:  "Another User",
				RegisteredAt: time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC),
				UpdatedAt:    time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestUserRepository(t)
			ctx := context.Background()

			firstUser := domain.User{
				ID:           "user-1",
				Username:     "aur",
				Email:        "aur@example.com",
				DisplayName:  "First User",
				RegisteredAt: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
				UpdatedAt:    time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
			}

			if err := repo.Create(ctx, firstUser); err != nil {
				t.Fatalf("failed to create first user: %v", err)
			}

			err := repo.Create(ctx, tt.user2)

			if !errors.Is(err, repository.ErrConflict) {
				t.Fatalf("expected ErrConflict, got %v", err)
			}
		})
	}
}
