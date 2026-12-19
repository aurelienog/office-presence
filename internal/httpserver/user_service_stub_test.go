package httpserver

import (
	"context"
	"errors"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/service"
)

type userServiceStub struct {
	register func(
		ctx context.Context,
		input service.RegisterUserInput,
	) (domain.User, error)

	list func(
		ctx context.Context,
		input service.ListUsersInput,
	) ([]domain.User, int, error)

	getByID func(
		ctx context.Context,
		userID string,
	) (domain.User, error)

	replace func(
		ctx context.Context,
		userID string,
		input service.ReplaceUserInput,
	) (domain.User, error)

	patch func(
		ctx context.Context,
		userID string,
		input service.PatchUserInput,
	) (domain.User, error)

	delete func(
		ctx context.Context,
		userID string,
	) error
}

func (stub *userServiceStub) Register(
	ctx context.Context,
	input service.RegisterUserInput,
) (domain.User, error) {
	if stub.register == nil {
		return domain.User{}, errors.New("unexpected Register call")
	}

	return stub.register(ctx, input)
}

func (stub *userServiceStub) List(
	ctx context.Context,
	input service.ListUsersInput,
) ([]domain.User, int, error) {
	if stub.list == nil {
		return nil, 0, errors.New("unexpected List call")
	}

	return stub.list(ctx, input)
}

func (stub *userServiceStub) GetByID(
	ctx context.Context,
	userID string,
) (domain.User, error) {
	if stub.getByID == nil {
		return domain.User{}, errors.New("unexpected GetByID call")
	}

	return stub.getByID(ctx, userID)
}

func (stub *userServiceStub) Replace(
	ctx context.Context,
	userID string,
	input service.ReplaceUserInput,
) (domain.User, error) {
	if stub.replace == nil {
		return domain.User{}, errors.New("unexpected Replace call")
	}

	return stub.replace(ctx, userID, input)
}

func (stub *userServiceStub) Patch(
	ctx context.Context,
	userID string,
	input service.PatchUserInput,
) (domain.User, error) {
	if stub.patch == nil {
		return domain.User{}, errors.New("unexpected Patch call")
	}

	return stub.patch(ctx, userID, input)
}

func (stub *userServiceStub) Delete(
	ctx context.Context,
	userID string,
) error {
	if stub.delete == nil {
		return errors.New("unexpected Delete call")
	}

	return stub.delete(ctx, userID)
}
