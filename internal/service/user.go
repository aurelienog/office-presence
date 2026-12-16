package service

import (
	"context"

	"github.com/aurelienog/office-presence/internal/domain"
)

type RegisterUserInput struct {
	Username    string
	Email       string
	DisplayName string
}

type ReplaceUserInput struct {
	Username    string
	Email       string
	DisplayName string
}

type PatchUserInput struct {
	Username    *string
	Email       *string
	DisplayName *string
}

type ListUsersInput struct {
	Limit  int
	Offset int
}

type UserService interface {
	Register(ctx context.Context, input RegisterUserInput) (domain.User, error)
	List(ctx context.Context, input ListUsersInput) ([]domain.User, int, error)
	GetByID(ctx context.Context, userID string) (domain.User, error)
	Replace(ctx context.Context, userID string, input ReplaceUserInput) (domain.User, error)
	Patch(ctx context.Context, userID string, input PatchUserInput) (domain.User, error)
	Delete(ctx context.Context, userID string) error
}
