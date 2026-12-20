package service

import (
	"context"
	"errors"
	"testing"

	"github.com/aurelienog/office-presence/internal/repository"
)

func TestUserService_Delete(t *testing.T) {
	expectedID := "user-123"

	repo := &fakeUserRepository{
		deleteFn: func(ctx context.Context, id string) error {
			if id != expectedID {
				t.Errorf("expected ID %q, got %q", expectedID, id)
			}
			return nil
		},
	}

	svc := NewUserService(repo)

	err := svc.Delete(context.Background(), expectedID)
	if err != nil {
		t.Fatalf("Delete() returned an unexpected error: %v", err)
	}
}
func TestUserService_Delete_NotFound(t *testing.T) {
	repo := &fakeUserRepository{
		deleteFn: func(context.Context, string) error {
			return repository.ErrNotFound
		},
	}

	svc := NewUserService(repo)

	err := svc.Delete(context.Background(), "user-123")

	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}
func TestUserService_Delete_RepositoryError(t *testing.T) {
	repoErr := errors.New("database failure")

	repo := &fakeUserRepository{
		deleteFn: func(context.Context, string) error {
			return repoErr
		},
	}

	svc := NewUserService(repo)

	err := svc.Delete(context.Background(), "user-123")

	if !errors.Is(err, repoErr) {
		t.Errorf("expected repository error to be preserved, got %v", err)
	}
}

func TestUserService_Delete_RepositoryUnavailable(t *testing.T) {
	repo := &fakeUserRepository{
		deleteFn: func(context.Context, string) error {
			return repository.ErrUnavailable
		},
	}

	svc := NewUserService(repo)

	err := svc.Delete(context.Background(), "user-123")

	if !errors.Is(err, ErrServiceUnavailable) {
		t.Errorf("expected ErrServiceUnavailable, got %v", err)
	}
}
