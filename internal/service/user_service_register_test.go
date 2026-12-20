package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
	"github.com/google/uuid"
)

func TestUserService_Register(t *testing.T) {
	var savedUser domain.User

	repo := &fakeUserRepository{
		createFn: func(ctx context.Context, user domain.User) error {
			savedUser = user
			return nil
		},
	}

	svc := NewUserService(repo)

	input := RegisterUserInput{
		Username:    "aur",
		Email:       "aur@example.com",
		DisplayName: "Aurelien",
	}

	got, err := svc.Register(context.Background(), input)
	if err != nil {
		t.Fatalf("Register() returned an unexpected error: %v", err)
	}

	if got.ID == "" {
		t.Fatal("Register() returned an empty user ID")
	}

	if _, err := uuid.Parse(got.ID); err != nil {
		t.Errorf("Register() returned an invalid UUID: %v", err)
	}

	if got.Username != input.Username {
		t.Errorf("expected username %q, got %q", input.Username, got.Username)
	}

	if got.Email != input.Email {
		t.Errorf("expected email %q, got %q", input.Email, got.Email)
	}

	if got.DisplayName != input.DisplayName {
		t.Errorf("expected display name %q, got %q", input.DisplayName, got.DisplayName)
	}

	if got.RegisteredAt.IsZero() {
		t.Error("Register() returned an empty RegisteredAt")
	}

	if got.UpdatedAt.IsZero() {
		t.Error("Register() returned an empty UpdatedAt")
	}

	if !got.RegisteredAt.Equal(got.UpdatedAt) {
		t.Errorf("expected RegisteredAt and UpdatedAt to match")
	}

	if savedUser.ID != got.ID {
		t.Errorf("repository received ID %q, expected %q", savedUser.ID, got.ID)
	}

	if savedUser.Username != input.Username {
		t.Errorf("repository received username %q, expected %q", savedUser.Username, input.Username)
	}
}

func TestUserService_Register_InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input RegisterUserInput
	}{
		{
			name: "username too short",
			input: RegisterUserInput{
				Username:    "ab",
				Email:       "aur@example.com",
				DisplayName: "Aurelien",
			},
		},
		{
			name: "username too long",
			input: RegisterUserInput{
				Username:    strings.Repeat("a", 51),
				Email:       "aur@example.com",
				DisplayName: "Aurelien",
			},
		},
		{
			name: "username contains invalid characters",
			input: RegisterUserInput{
				Username:    "aur@123",
				Email:       "aur@example.com",
				DisplayName: "Aurelien",
			},
		},
		{
			name: "invalid email",
			input: RegisterUserInput{
				Username:    "aur",
				Email:       "not-an-email",
				DisplayName: "Aurelien",
			},
		},
		{
			name: "display name is empty",
			input: RegisterUserInput{
				Username:    "aur",
				Email:       "aur@example.com",
				DisplayName: "",
			},
		},
		{
			name: "display name too long",
			input: RegisterUserInput{
				Username:    "aur",
				Email:       "aur@example.com",
				DisplayName: string(make([]byte, 101)),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepository{
				createFn: func(context.Context, domain.User) error {
					t.Fatal("repository Create() should not be called for invalid input")
					return nil
				},
			}

			svc := NewUserService(repo)

			_, err := svc.Register(context.Background(), tt.input)

			if !errors.Is(err, ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestUserService_Register_Conflict(t *testing.T) {
	repo := &fakeUserRepository{
		createFn: func(context.Context, domain.User) error {
			return repository.ErrConflict
		},
	}

	svc := NewUserService(repo)

	input := RegisterUserInput{
		Username:    "aur",
		Email:       "aur@example.com",
		DisplayName: "Aurelien",
	}

	_, err := svc.Register(context.Background(), input)

	if !errors.Is(err, ErrUserConflict) {
		t.Errorf("expected ErrUserConflict, got %v", err)
	}
}

func TestUserService_Register_RepositoryUnavailable(t *testing.T) {
	repo := &fakeUserRepository{
		createFn: func(context.Context, domain.User) error {
			return repository.ErrUnavailable
		},
	}

	svc := NewUserService(repo)

	input := RegisterUserInput{
		Username:    "aur",
		Email:       "aur@example.com",
		DisplayName: "Aurelien",
	}

	_, err := svc.Register(context.Background(), input)

	if !errors.Is(err, ErrServiceUnavailable) {
		t.Errorf("expected ErrServiceUnavailable, got %v", err)
	}
}
