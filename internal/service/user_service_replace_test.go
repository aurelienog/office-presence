package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
)

func TestUserService_Replace(t *testing.T) {
	registeredAt := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Now().UTC()

	expectedUser := domain.User{
		ID:           "user-123",
		Username:     "aur-updated",
		Email:        "updated@example.com",
		DisplayName:  "Updated Name",
		RegisteredAt: registeredAt,
		UpdatedAt:    updatedAt,
	}

	repo := &fakeUserRepository{
		replaceFn: func(
			ctx context.Context,
			user domain.User,
		) (domain.User, error) {
			if user.ID != expectedUser.ID {
				t.Errorf("expected ID %q, got %q", expectedUser.ID, user.ID)
			}
			if user.Username != expectedUser.Username {
				t.Errorf("expected username %q, got %q",
					expectedUser.Username, user.Username)
			}
			if user.Email != expectedUser.Email {
				t.Errorf("expected email %q, got %q",
					expectedUser.Email, user.Email)
			}
			if user.DisplayName != expectedUser.DisplayName {
				t.Errorf("expected display name %q, got %q",
					expectedUser.DisplayName, user.DisplayName)
			}
			if user.UpdatedAt.IsZero() {
				t.Error("expected UpdatedAt to be set")
			}

			if !user.RegisteredAt.IsZero() {
				t.Errorf("expected RegisteredAt to be zero before repository lookup, got %v",
					user.RegisteredAt)
			}

			return expectedUser, nil
		},
	}

	svc := NewUserService(repo)

	got, err := svc.Replace(context.Background(), expectedUser.ID, ReplaceUserInput{
		Username:    expectedUser.Username,
		Email:       expectedUser.Email,
		DisplayName: expectedUser.DisplayName,
	})
	if err != nil {
		t.Fatalf("Replace() returned an unexpected error: %v", err)
	}

	if got.ID != expectedUser.ID {
		t.Errorf("expected ID %q, got %q", expectedUser.ID, got.ID)
	}
	if got.RegisteredAt != expectedUser.RegisteredAt {
		t.Errorf("RegisteredAt was modified")
	}
	if got.Username != expectedUser.Username {
		t.Errorf("expected username %q, got %q",
			expectedUser.Username, got.Username)
	}
	if got.Email != expectedUser.Email {
		t.Errorf("expected email %q, got %q",
			expectedUser.Email, got.Email)
	}
	if got.DisplayName != expectedUser.DisplayName {
		t.Errorf("expected display name %q, got %q",
			expectedUser.DisplayName, got.DisplayName)
	}
}

func TestUserService_Replace_NotFound(t *testing.T) {
	repo := &fakeUserRepository{
		replaceFn: func(
			context.Context,
			domain.User,
		) (domain.User, error) {
			return domain.User{}, repository.ErrNotFound
		},
	}

	svc := NewUserService(repo)

	_, err := svc.Replace(context.Background(), "user-123", ReplaceUserInput{
		Username:    "aur",
		Email:       "aur@example.com",
		DisplayName: "Aurelien",
	})

	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

func TestUserService_Replace_Conflict(t *testing.T) {
	repo := &fakeUserRepository{
		replaceFn: func(
			context.Context,
			domain.User,
		) (domain.User, error) {
			return domain.User{}, repository.ErrConflict
		},
	}

	svc := NewUserService(repo)

	_, err := svc.Replace(context.Background(), "user-123", ReplaceUserInput{
		Username:    "aur",
		Email:       "aur@example.com",
		DisplayName: "Aurelien",
	})

	if !errors.Is(err, ErrUserConflict) {
		t.Errorf("expected ErrUserConflict, got %v", err)
	}
}

func TestUserService_Replace_RepositoryError(t *testing.T) {
	repoErr := errors.New("database failure")

	repo := &fakeUserRepository{
		replaceFn: func(
			context.Context,
			domain.User,
		) (domain.User, error) {
			return domain.User{}, repoErr
		},
	}

	svc := NewUserService(repo)

	_, err := svc.Replace(context.Background(), "user-123", ReplaceUserInput{
		Username:    "aur",
		Email:       "aur@example.com",
		DisplayName: "Aurelien",
	})

	if !errors.Is(err, repoErr) {
		t.Errorf("expected repository error to be preserved, got %v", err)
	}
}

func TestUserService_Replace_InvalidInput(t *testing.T) {
	repo := &fakeUserRepository{
		replaceFn: func(
			context.Context,
			domain.User,
		) (domain.User, error) {
			t.Fatal("repository Replace() should not be called for invalid input")
			return domain.User{}, nil
		},
	}

	svc := NewUserService(repo)

	_, err := svc.Replace(context.Background(), "user-123", ReplaceUserInput{
		Username:    "ab",
		Email:       "aur@example.com",
		DisplayName: "Aurelien",
	})

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestUserService_Replace_RepositoryUnavailable(t *testing.T) {
	repo := &fakeUserRepository{
		replaceFn: func(
			context.Context,
			domain.User,
		) (domain.User, error) {
			return domain.User{}, repository.ErrUnavailable
		},
	}

	svc := NewUserService(repo)

	_, err := svc.Replace(context.Background(), "user-123", ReplaceUserInput{
		Username:    "aur",
		Email:       "aur@example.com",
		DisplayName: "Aurelien",
	})

	if !errors.Is(err, ErrServiceUnavailable) {
		t.Errorf("expected ErrServiceUnavailable, got %v", err)
	}
}
