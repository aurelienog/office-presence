package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
)

func TestUserService_Patch(t *testing.T) {
	registeredAt := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)

	expectedUser := domain.User{
		ID:           "user-123",
		Username:     "aur",
		Email:        "aur@example.com",
		DisplayName:  "Updated Name",
		RegisteredAt: registeredAt,
		UpdatedAt:    time.Now().UTC(),
	}

	newDisplayName := "Updated Name"

	repo := &fakeUserRepository{
		patchFn: func(
			ctx context.Context,
			id string,
			patch repository.UserPatch,
		) (domain.User, error) {
			if id != expectedUser.ID {
				t.Errorf("expected ID %q, got %q", expectedUser.ID, id)
			}

			if patch.Username != nil {
				t.Error("expected Username to be nil")
			}
			if patch.Email != nil {
				t.Error("expected Email to be nil")
			}
			if patch.DisplayName == nil {
				t.Fatal("expected DisplayName to be provided")
			}
			if *patch.DisplayName != newDisplayName {
				t.Errorf("expected DisplayName %q, got %q",
					newDisplayName, *patch.DisplayName)
			}
			if patch.UpdatedAt.IsZero() {
				t.Error("expected UpdatedAt to be set")
			}

			return expectedUser, nil
		},
	}

	svc := NewUserService(repo)

	got, err := svc.Patch(context.Background(), expectedUser.ID, PatchUserInput{
		DisplayName: &newDisplayName,
	})
	if err != nil {
		t.Fatalf("Patch() returned an unexpected error: %v", err)
	}

	if got.DisplayName != newDisplayName {
		t.Errorf("expected display name %q, got %q",
			newDisplayName, got.DisplayName)
	}
	if !got.RegisteredAt.Equal(registeredAt) {
		t.Error("RegisteredAt was modified")
	}
}

func TestUserService_Patch_EmptyInput(t *testing.T) {
	repo := &fakeUserRepository{
		patchFn: func(
			context.Context,
			string,
			repository.UserPatch,
		) (domain.User, error) {
			t.Fatal("repository Patch() should not be called for empty input")
			return domain.User{}, nil
		},
	}

	svc := NewUserService(repo)

	_, err := svc.Patch(context.Background(), "user-123", PatchUserInput{})

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestUserService_Patch_InvalidInput(t *testing.T) {
	invalidUsername := "ab"

	repo := &fakeUserRepository{
		patchFn: func(
			context.Context,
			string,
			repository.UserPatch,
		) (domain.User, error) {
			t.Fatal("repository Patch() should not be called for invalid input")
			return domain.User{}, nil
		},
	}

	svc := NewUserService(repo)

	_, err := svc.Patch(context.Background(), "user-123", PatchUserInput{
		Username: &invalidUsername,
	})

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}
func TestUserService_Patch_NotFound(t *testing.T) {
	repo := &fakeUserRepository{
		patchFn: func(
			context.Context,
			string,
			repository.UserPatch,
		) (domain.User, error) {
			return domain.User{}, repository.ErrNotFound
		},
	}

	svc := NewUserService(repo)

	newDisplayName := "Updated Name"

	_, err := svc.Patch(context.Background(), "user-123", PatchUserInput{
		DisplayName: &newDisplayName,
	})

	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}
func TestUserService_Patch_Conflict(t *testing.T) {
	repo := &fakeUserRepository{
		patchFn: func(
			context.Context,
			string,
			repository.UserPatch,
		) (domain.User, error) {
			return domain.User{}, repository.ErrConflict
		},
	}

	svc := NewUserService(repo)

	newUsername := "another-user"

	_, err := svc.Patch(context.Background(), "user-123", PatchUserInput{
		Username: &newUsername,
	})

	if !errors.Is(err, ErrUserConflict) {
		t.Errorf("expected ErrUserConflict, got %v", err)
	}
}
func TestUserService_Patch_RepositoryError(t *testing.T) {
	repoErr := errors.New("database failure")

	repo := &fakeUserRepository{
		patchFn: func(
			context.Context,
			string,
			repository.UserPatch,
		) (domain.User, error) {
			return domain.User{}, repoErr
		},
	}

	svc := NewUserService(repo)

	newDisplayName := "Updated Name"

	_, err := svc.Patch(context.Background(), "user-123", PatchUserInput{
		DisplayName: &newDisplayName,
	})

	if !errors.Is(err, repoErr) {
		t.Errorf("expected repository error to be preserved, got %v", err)
	}
}
func TestUserService_Patch_RepositoryUnavailable(t *testing.T) {
	repo := &fakeUserRepository{
		patchFn: func(
			context.Context,
			string,
			repository.UserPatch,
		) (domain.User, error) {
			return domain.User{}, repository.ErrUnavailable
		},
	}

	svc := NewUserService(repo)

	newDisplayName := "Updated Name"

	_, err := svc.Patch(context.Background(), "user-123", PatchUserInput{
		DisplayName: &newDisplayName,
	})

	if !errors.Is(err, ErrServiceUnavailable) {
		t.Errorf("expected ErrServiceUnavailable, got %v", err)
	}
}
