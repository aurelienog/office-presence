package service

import (
	"context"
	"errors"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
)

type fakeUserRepository struct {
	createFn   func(context.Context, domain.User) error
	findByIDFn func(context.Context, string) (domain.User, error)
	listFn     func(context.Context, repository.UserFilter) ([]domain.User, int, error)
	replaceFn  func(context.Context, domain.User) (domain.User, error)
	patchFn    func(context.Context, string, repository.UserPatch) (domain.User, error)
	deleteFn   func(context.Context, string) error
}

func (f *fakeUserRepository) Create(ctx context.Context, user domain.User) error {
	if f.createFn != nil {
		return f.createFn(ctx, user)
	}
	return errors.New("unexpected Create call")
}

func (f *fakeUserRepository) FindByID(
	ctx context.Context,
	id string,
) (domain.User, error) {
	if f.findByIDFn != nil {
		return f.findByIDFn(ctx, id)
	}
	return domain.User{}, errors.New("unexpected FindByID call")
}

func (f *fakeUserRepository) List(
	ctx context.Context,
	filter repository.UserFilter,
) ([]domain.User, int, error) {
	if f.listFn != nil {
		return f.listFn(ctx, filter)
	}
	return nil, 0, errors.New("unexpected List call")
}

func (f *fakeUserRepository) Count(context.Context) (int, error) {
	return 0, errors.New("unexpected Count call")
}

func (f *fakeUserRepository) Replace(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	if f.replaceFn != nil {
		return f.replaceFn(ctx, user)
	}
	return domain.User{}, errors.New("unexpected Replace call")
}

func (f *fakeUserRepository) Patch(
	ctx context.Context,
	id string,
	patch repository.UserPatch,
) (domain.User, error) {
	if f.patchFn != nil {
		return f.patchFn(ctx, id, patch)
	}
	return domain.User{}, errors.New("unexpected Patch call")
}

func (f *fakeUserRepository) Delete(
	ctx context.Context,
	id string,
) error {
	if f.deleteFn != nil {
		return f.deleteFn(ctx, id)
	}
	return errors.New("unexpected Delete call")
}

var _ repository.UserRepository = (*fakeUserRepository)(nil)
