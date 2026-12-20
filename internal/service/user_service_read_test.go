package service

import (
	"context"
	"errors"
	"testing"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
)

func TestUserService_List(t *testing.T) {
	expectedUsers := []domain.User{
		{
			ID:       "user-1",
			Username: "aur",
			Email:    "aur@example.com",
		},
		{
			ID:       "user-2",
			Username: "sim",
			Email:    "sim@example.com",
		},
	}

	repo := &fakeUserRepository{
		listFn: func(
			ctx context.Context,
			filter repository.UserFilter,
		) ([]domain.User, int, error) {
			if filter.Limit != 10 {
				t.Errorf("expected limit 10, got %d", filter.Limit)
			}
			if filter.Offset != 5 {
				t.Errorf("expected offset 5, got %d", filter.Offset)
			}

			return expectedUsers, 12, nil
		},
	}

	svc := NewUserService(repo)

	users, total, err := svc.List(context.Background(), ListUsersInput{
		Limit:  10,
		Offset: 5,
	})
	if err != nil {
		t.Fatalf("List() returned an unexpected error: %v", err)
	}

	if len(users) != len(expectedUsers) {
		t.Fatalf("expected %d users, got %d", len(expectedUsers), len(users))
	}

	if total != 12 {
		t.Errorf("expected total 12, got %d", total)
	}

	if users[0].ID != expectedUsers[0].ID {
		t.Errorf("expected first user ID %q, got %q",
			expectedUsers[0].ID, users[0].ID)
	}
}

func TestUserService_List_RepositoryError(t *testing.T) {
	repoErr := errors.New("database failure")

	repo := &fakeUserRepository{
		listFn: func(
			context.Context,
			repository.UserFilter,
		) ([]domain.User, int, error) {
			return nil, 0, repoErr
		},
	}

	svc := NewUserService(repo)

	_, _, err := svc.List(context.Background(), ListUsersInput{
		Limit:  10,
		Offset: 0,
	})

	if !errors.Is(err, repoErr) {
		t.Errorf("expected repository error to be preserved, got %v", err)
	}
}

func TestUserService_GetByID(t *testing.T) {
	expectedUser := domain.User{
		ID:          "user-123",
		Username:    "aur",
		Email:       "aur@example.com",
		DisplayName: "Aurelien",
	}

	repo := &fakeUserRepository{
		findByIDFn: func(
			ctx context.Context,
			id string,
		) (domain.User, error) {
			if id != expectedUser.ID {
				t.Errorf("expected ID %q, got %q", expectedUser.ID, id)
			}
			return expectedUser, nil
		},
	}

	svc := NewUserService(repo)

	got, err := svc.GetByID(context.Background(), expectedUser.ID)
	if err != nil {
		t.Fatalf("GetByID() returned an unexpected error: %v", err)
	}

	if got.ID != expectedUser.ID {
		t.Errorf("expected user ID %q, got %q", expectedUser.ID, got.ID)
	}

	if got.Username != expectedUser.Username {
		t.Errorf("expected username %q, got %q",
			expectedUser.Username, got.Username)
	}
}

func TestUserService_GetByID_NotFound(t *testing.T) {
	repo := &fakeUserRepository{
		findByIDFn: func(
			context.Context,
			string,
		) (domain.User, error) {
			return domain.User{}, repository.ErrNotFound
		},
	}

	svc := NewUserService(repo)

	_, err := svc.GetByID(context.Background(), "nonexistent-user")

	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

func TestUserService_GetByID_RepositoryError(t *testing.T) {
	repoErr := errors.New("database failure")

	repo := &fakeUserRepository{
		findByIDFn: func(
			context.Context,
			string,
		) (domain.User, error) {
			return domain.User{}, repoErr
		},
	}

	svc := NewUserService(repo)

	_, err := svc.GetByID(context.Background(), "user-123")

	if !errors.Is(err, repoErr) {
		t.Errorf("expected repository error to be preserved, got %v", err)
	}
}
func TestUserService_List_RepositoryUnavailable(t *testing.T) {
	repo := &fakeUserRepository{
		listFn: func(
			context.Context,
			repository.UserFilter,
		) ([]domain.User, int, error) {
			return nil, 0, repository.ErrUnavailable
		},
	}

	svc := NewUserService(repo)

	_, _, err := svc.List(context.Background(), ListUsersInput{
		Limit:  10,
		Offset: 0,
	})

	if !errors.Is(err, ErrServiceUnavailable) {
		t.Errorf("expected ErrServiceUnavailable, got %v", err)
	}
}

func TestUserService_GetByID_RepositoryUnavailable(t *testing.T) {
	repo := &fakeUserRepository{
		findByIDFn: func(
			context.Context,
			string,
		) (domain.User, error) {
			return domain.User{}, repository.ErrUnavailable
		},
	}

	svc := NewUserService(repo)

	_, err := svc.GetByID(context.Background(), "user-123")

	if !errors.Is(err, ErrServiceUnavailable) {
		t.Errorf("expected ErrServiceUnavailable, got %v", err)
	}
}
