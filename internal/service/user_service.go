package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
	"github.com/google/uuid"
)

type userService struct {
	repo repository.UserRepository
}

// NewUserService creates a user service backed by the given repository.
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

// Register validates the input and creates a new user.
func (s *userService) Register(
	ctx context.Context,
	input RegisterUserInput,
) (domain.User, error) {
	if err := validateUserInput(
		input.Username,
		input.Email,
		input.DisplayName,
	); err != nil {
		return domain.User{}, err
	}

	now := time.Now().UTC()

	user := domain.User{
		ID:           uuid.NewString(),
		Username:     input.Username,
		Email:        input.Email,
		DisplayName:  input.DisplayName,
		RegisteredAt: now,
		UpdatedAt:    now,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return domain.User{}, ErrUserConflict
		}
		if errors.Is(err, repository.ErrUnavailable) {
			return domain.User{}, fmt.Errorf(
				"create user: %w: %v", ErrServiceUnavailable, err,
			)
		}

		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

// List returns a paginated list of users and the total number of registered users.
func (s *userService) List(
	ctx context.Context,
	input ListUsersInput,
) ([]domain.User, int, error) {
	users, total, err := s.repo.List(ctx, repository.UserFilter{
		Limit:  input.Limit,
		Offset: input.Offset,
	})
	if err != nil {
		if errors.Is(err, repository.ErrUnavailable) {
			return nil, 0, fmt.Errorf(
				"list users: %w: %v", ErrServiceUnavailable, err,
			)
		}

		return nil, 0, fmt.Errorf("list users: %w", err)
	}

	return users, total, nil
}

// GetByID returns a user by their ID.
func (s *userService) GetByID(
	ctx context.Context,
	userID string,
) (domain.User, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.User{}, ErrUserNotFound
		}
		if errors.Is(err, repository.ErrUnavailable) {
			return domain.User{}, fmt.Errorf(
				"get user by ID: %w: %v", ErrServiceUnavailable, err,
			)
		}

		return domain.User{}, fmt.Errorf("get user by ID: %w", err)
	}

	return user, nil
}

// Replace replaces a user's editable fields.
func (s *userService) Replace(
	ctx context.Context,
	userID string,
	input ReplaceUserInput,
) (domain.User, error) {
	if err := validateUserInput(
		input.Username,
		input.Email,
		input.DisplayName,
	); err != nil {
		return domain.User{}, err
	}

	user := domain.User{
		ID:          userID,
		Username:    input.Username,
		Email:       input.Email,
		DisplayName: input.DisplayName,
		UpdatedAt:   time.Now().UTC(),
	}

	updatedUser, err := s.repo.Replace(ctx, user)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.User{}, ErrUserNotFound
		}
		if errors.Is(err, repository.ErrConflict) {
			return domain.User{}, ErrUserConflict
		}
		if errors.Is(err, repository.ErrUnavailable) {
			return domain.User{}, fmt.Errorf(
				"replace user: %w: %v", ErrServiceUnavailable, err,
			)
		}

		return domain.User{}, fmt.Errorf("replace user: %w", err)
	}

	return updatedUser, nil
}

// Patch updates only the fields provided in the input.
func (s *userService) Patch(
	ctx context.Context,
	userID string,
	input PatchUserInput,
) (domain.User, error) {
	if input.Username == nil &&
		input.Email == nil &&
		input.DisplayName == nil {
		return domain.User{}, fmt.Errorf(
			"%w: at least one field must be provided",
			ErrInvalidInput,
		)
	}

	if input.Username != nil {
		if err := validateUsername(*input.Username); err != nil {
			return domain.User{}, err
		}
	}

	if input.Email != nil {
		if err := validateEmail(*input.Email); err != nil {
			return domain.User{}, err
		}
	}

	if input.DisplayName != nil {
		if err := validateDisplayName(*input.DisplayName); err != nil {
			return domain.User{}, err
		}
	}

	updatedUser, err := s.repo.Patch(ctx, userID, repository.UserPatch{
		Username:    input.Username,
		Email:       input.Email,
		DisplayName: input.DisplayName,
		UpdatedAt:   time.Now().UTC(),
	})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.User{}, ErrUserNotFound
		}
		if errors.Is(err, repository.ErrConflict) {
			return domain.User{}, ErrUserConflict
		}
		if errors.Is(err, repository.ErrUnavailable) {
			return domain.User{}, fmt.Errorf(
				"patch user: %w: %v", ErrServiceUnavailable, err,
			)
		}

		return domain.User{}, fmt.Errorf("patch user: %w", err)
	}

	return updatedUser, nil
}

// Delete removes a user from the system.
func (s *userService) Delete(
	ctx context.Context,
	userID string,
) error {
	if err := s.repo.Delete(ctx, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrUserNotFound
		}
		if errors.Is(err, repository.ErrUnavailable) {
			return fmt.Errorf(
				"delete user: %w: %v", ErrServiceUnavailable, err,
			)
		}

		return fmt.Errorf("delete user: %w", err)
	}

	return nil
}

// validateUserInput validates all fields required for registration and replacement.
func validateUserInput(username, email, displayName string) error {
	if err := validateUsername(username); err != nil {
		return err
	}

	if err := validateEmail(email); err != nil {
		return err
	}

	if err := validateDisplayName(displayName); err != nil {
		return err
	}

	return nil
}

func validateUsername(username string) error {
	usernameLength := utf8.RuneCountInString(username)

	if usernameLength < 3 ||
		usernameLength > 50 ||
		!usernamePattern.MatchString(username) {
		return fmt.Errorf(
			"%w: username must contain 3 to 50 valid characters",
			ErrInvalidInput,
		)
	}

	return nil
}

func validateEmail(email string) error {
	emailLength := utf8.RuneCountInString(email)

	if emailLength > 254 {
		return fmt.Errorf(
			"%w: email must not exceed 254 characters",
			ErrInvalidInput,
		)
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return fmt.Errorf(
			"%w: email must be a valid email address",
			ErrInvalidInput,
		)
	}

	return nil
}

func validateDisplayName(displayName string) error {
	displayNameLength := utf8.RuneCountInString(displayName)

	if displayNameLength < 1 || displayNameLength > 100 {
		return fmt.Errorf(
			"%w: display name must contain 1 to 100 characters",
			ErrInvalidInput,
		)
	}

	return nil
}

// Compile-time check that userService implements UserService.
var _ UserService = (*userService)(nil)
