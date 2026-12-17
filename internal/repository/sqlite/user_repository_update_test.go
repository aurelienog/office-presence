package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
)

func TestUserRepository_Replace(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	registeredAt := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC)

	user := domain.User{
		ID:           "user-123",
		Username:     "aur",
		Email:        "aur@example.com",
		DisplayName:  "Original Name",
		RegisteredAt: registeredAt,
		UpdatedAt:    registeredAt,
	}

	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	updatedUser := domain.User{
		ID:           user.ID,
		Username:     "aur-updated",
		Email:        "updated@example.com",
		DisplayName:  "Updated Name",
		RegisteredAt: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC),
		UpdatedAt:    updatedAt,
	}

	if err := repo.Replace(ctx, updatedUser); err != nil {
		t.Fatalf("Replace() returned an unexpected error: %v", err)
	}

	got, err := repo.FindByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("FindByID() returned an unexpected error: %v", err)
	}

	if got.ID != user.ID {
		t.Errorf("expected ID %q, got %q", user.ID, got.ID)
	}

	if !got.RegisteredAt.Equal(registeredAt) {
		t.Errorf("RegisteredAt was modified: expected %v, got %v",
			registeredAt, got.RegisteredAt)
	}

	if got.Username != updatedUser.Username {
		t.Errorf("expected username %q, got %q",
			updatedUser.Username, got.Username)
	}

	if got.Email != updatedUser.Email {
		t.Errorf("expected email %q, got %q",
			updatedUser.Email, got.Email)
	}

	if got.DisplayName != updatedUser.DisplayName {
		t.Errorf("expected display name %q, got %q",
			updatedUser.DisplayName, got.DisplayName)
	}

	if !got.UpdatedAt.Equal(updatedAt) {
		t.Errorf("expected UpdatedAt %v, got %v",
			updatedAt, got.UpdatedAt)
	}
}

func TestUserRepository_Replace_NotFound(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	user := domain.User{
		ID:          "nonexistent-user",
		Username:    "aur",
		Email:       "aur@example.com",
		DisplayName: "Aurelien",
		UpdatedAt:   time.Now().UTC(),
	}

	err := repo.Replace(ctx, user)

	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUserRepository_Replace_Conflict(t *testing.T) {
	tests := []struct {
		name        string
		updatedUser func(domain.User) domain.User
	}{
		{
			name: "duplicate username",
			updatedUser: func(user domain.User) domain.User {
				user.Username = "user-one"
				return user
			},
		},
		{
			name: "duplicate email",
			updatedUser: func(user domain.User) domain.User {
				user.Email = "one@example.com"
				return user
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestUserRepository(t)
			ctx := context.Background()

			firstUser := domain.User{
				ID:           "user-1",
				Username:     "user-one",
				Email:        "one@example.com",
				DisplayName:  "First User",
				RegisteredAt: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
				UpdatedAt:    time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
			}

			secondUser := domain.User{
				ID:           "user-2",
				Username:     "user-two",
				Email:        "two@example.com",
				DisplayName:  "Second User",
				RegisteredAt: time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC),
				UpdatedAt:    time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC),
			}

			for _, user := range []domain.User{firstUser, secondUser} {
				if err := repo.Create(ctx, user); err != nil {
					t.Fatalf("failed to create user %q: %v", user.ID, err)
				}
			}

			updatedUser := tt.updatedUser(secondUser)
			updatedUser.DisplayName = "Updated Name"
			updatedUser.UpdatedAt = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

			err := repo.Replace(ctx, updatedUser)

			if !errors.Is(err, repository.ErrConflict) {
				t.Fatalf("expected ErrConflict, got %v", err)
			}

			// A failed replacement must leave the original user unchanged.
			got, err := repo.FindByID(ctx, secondUser.ID)
			if err != nil {
				t.Fatalf("FindByID() returned an unexpected error: %v", err)
			}

			if got.Username != secondUser.Username ||
				got.Email != secondUser.Email ||
				got.DisplayName != secondUser.DisplayName {
				t.Errorf("user was modified despite the conflict: got %+v", got)
			}

			if !got.UpdatedAt.Equal(secondUser.UpdatedAt) {
				t.Errorf("UpdatedAt changed despite the conflict: got %v",
					got.UpdatedAt)
			}
		})
	}
}

func TestUserRepository_Patch(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	registeredAt := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC)

	original := domain.User{
		ID:           "user-123",
		Username:     "sim",
		Email:        "sim@example.com",
		DisplayName:  "Simon",
		RegisteredAt: registeredAt,
		UpdatedAt:    registeredAt,
	}

	if err := repo.Create(ctx, original); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	newDisplayName := "Simon Updated"

	patch := repository.UserPatch{
		DisplayName: &newDisplayName,
		UpdatedAt:   updatedAt,
	}

	got, err := repo.Patch(ctx, original.ID, patch)
	if err != nil {
		t.Fatalf("Patch() returned an unexpected error: %v", err)
	}

	// The requested field must be updated.
	if got.DisplayName != newDisplayName {
		t.Errorf("expected display name %q, got %q",
			newDisplayName, got.DisplayName)
	}

	// Fields not included in the patch must remain unchanged.
	if got.ID != original.ID {
		t.Errorf("expected ID %q, got %q", original.ID, got.ID)
	}

	if got.Username != original.Username {
		t.Errorf("expected username %q, got %q",
			original.Username, got.Username)
	}

	if got.Email != original.Email {
		t.Errorf("expected email %q, got %q",
			original.Email, got.Email)
	}

	if !got.RegisteredAt.Equal(original.RegisteredAt) {
		t.Errorf("RegisteredAt was modified: expected %v, got %v",
			original.RegisteredAt, got.RegisteredAt)
	}

	if !got.UpdatedAt.Equal(updatedAt) {
		t.Errorf("expected UpdatedAt %v, got %v",
			updatedAt, got.UpdatedAt)
	}
}

func TestUserRepository_Patch_MultipleFields(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	registeredAt := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

	original := domain.User{
		ID:           "user-123",
		Username:     "sim",
		Email:        "sim@example.com",
		DisplayName:  "Simon",
		RegisteredAt: registeredAt,
		UpdatedAt:    registeredAt,
	}

	if err := repo.Create(ctx, original); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	newUsername := "simon"
	newEmail := "simon@example.com"
	newDisplayName := "Simon Updated"

	patch := repository.UserPatch{
		Username:    &newUsername,
		Email:       &newEmail,
		DisplayName: &newDisplayName,
		UpdatedAt:   updatedAt,
	}

	got, err := repo.Patch(ctx, original.ID, patch)
	if err != nil {
		t.Fatalf("Patch() returned an unexpected error: %v", err)
	}

	if got.ID != original.ID {
		t.Errorf("expected ID %q, got %q", original.ID, got.ID)
	}

	if got.Username != newUsername {
		t.Errorf("expected username %q, got %q", newUsername, got.Username)
	}

	if got.Email != newEmail {
		t.Errorf("expected email %q, got %q", newEmail, got.Email)
	}

	if got.DisplayName != newDisplayName {
		t.Errorf("expected display name %q, got %q",
			newDisplayName, got.DisplayName)
	}

	if !got.RegisteredAt.Equal(registeredAt) {
		t.Errorf("RegisteredAt was modified: expected %v, got %v",
			registeredAt, got.RegisteredAt)
	}

	if !got.UpdatedAt.Equal(updatedAt) {
		t.Errorf("expected UpdatedAt %v, got %v", updatedAt, got.UpdatedAt)
	}
}

func TestUserRepository_Patch_NotFound(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	newDisplayName := "Updated Name"

	patch := repository.UserPatch{
		DisplayName: &newDisplayName,
		UpdatedAt:   time.Now().UTC(),
	}

	_, err := repo.Patch(ctx, "nonexistent-user", patch)

	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUserRepository_Patch_Empty(t *testing.T) {
	repo := newTestUserRepository(t)
	ctx := context.Background()

	user := domain.User{
		ID:           "user-123",
		Username:     "sim",
		Email:        "sim@example.com",
		DisplayName:  "Simon",
		RegisteredAt: time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	patch := repository.UserPatch{
		UpdatedAt: time.Now().UTC(),
	}

	_, err := repo.Patch(ctx, user.ID, patch)

	if err == nil {
		t.Fatal("expected an error for an empty patch")
	}
}

func TestUserRepository_Patch_Conflict(t *testing.T) {
	tests := []struct {
		name  string
		patch func() repository.UserPatch
	}{
		{
			name: "duplicate username",
			patch: func() repository.UserPatch {
				username := "user-one"
				return repository.UserPatch{
					Username: &username,
				}
			},
		},
		{
			name: "duplicate email",
			patch: func() repository.UserPatch {
				email := "one@example.com"
				return repository.UserPatch{
					Email: &email,
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestUserRepository(t)
			ctx := context.Background()

			firstUser := domain.User{
				ID:           "user-1",
				Username:     "user-one",
				Email:        "one@example.com",
				DisplayName:  "First User",
				RegisteredAt: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
				UpdatedAt:    time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
			}

			secondUser := domain.User{
				ID:           "user-2",
				Username:     "user-two",
				Email:        "two@example.com",
				DisplayName:  "Second User",
				RegisteredAt: time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC),
				UpdatedAt:    time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC),
			}

			for _, user := range []domain.User{firstUser, secondUser} {
				if err := repo.Create(ctx, user); err != nil {
					t.Fatalf("failed to create user %q: %v", user.ID, err)
				}
			}

			patch := tt.patch()
			patch.UpdatedAt = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

			_, err := repo.Patch(ctx, secondUser.ID, patch)

			if !errors.Is(err, repository.ErrConflict) {
				t.Fatalf("expected ErrConflict, got %v", err)
			}

			// A failed patch must leave the original user unchanged.
			got, err := repo.FindByID(ctx, secondUser.ID)
			if err != nil {
				t.Fatalf("FindByID() returned an unexpected error: %v", err)
			}

			if got.Username != secondUser.Username ||
				got.Email != secondUser.Email ||
				got.DisplayName != secondUser.DisplayName {
				t.Errorf("user was modified despite the conflict: got %+v", got)
			}

			if !got.UpdatedAt.Equal(secondUser.UpdatedAt) {
				t.Errorf("UpdatedAt changed despite the conflict: got %v",
					got.UpdatedAt)
			}
		})
	}
}
