package repository

import (
	"context"
	"time"

	"github.com/aurelienog/office-presence/internal/domain"
)

// UserFilter defines the criteria used to list users.
type UserFilter struct {
	Limit  int
	Offset int
}

// UserPatch contains the fields that can be partially updated.
type UserPatch struct {
	Username    *string
	Email       *string
	DisplayName *string
	UpdatedAt   time.Time
}

// UserRepository defines the persistence operations for users.
type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	FindByID(ctx context.Context, id string) (domain.User, error)
	List(ctx context.Context, filter UserFilter) ([]domain.User, int, error)
	Count(ctx context.Context) (int, error)
	Replace(ctx context.Context, user domain.User) (domain.User, error)
	Patch(ctx context.Context, id string, patch UserPatch) (domain.User, error)
	Delete(ctx context.Context, id string) error
}
