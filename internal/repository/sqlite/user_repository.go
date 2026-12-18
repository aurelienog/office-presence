package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/aurelienog/office-presence/internal/domain"
	"github.com/aurelienog/office-presence/internal/repository"
)

// UserRepository implements repository.UserRepository using SQLite.
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new SQLite user repository.
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Compile-time check that UserRepository implements the interface.
var _ repository.UserRepository = (*UserRepository)(nil)

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (domain.User, error) {
	var user domain.User

	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.DisplayName,
		&user.RegisteredAt,
		&user.UpdatedAt,
	)

	return user, err
}

const userColumns = `
	id,
	username,
	email,
	display_name,
	registered_at,
	updated_at
`

// Create inserts a new user.
func (r *UserRepository) Create(ctx context.Context, user domain.User) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (
			id,
			username,
			email,
			display_name,
			registered_at,
			updated_at
		) VALUES (?, ?, ?, ?, ?, ?)
	`,
		user.ID,
		user.Username,
		user.Email,
		user.DisplayName,
		user.RegisteredAt,
		user.UpdatedAt,
	)

	return mapError(err)
}

// FindByID retrieves a user by ID.
func (r *UserRepository) FindByID(ctx context.Context, id string) (domain.User, error) {
	query := "SELECT " + userColumns + " FROM users WHERE id = ?"

	user, err := scanUser(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return domain.User{}, mapError(err)
	}

	return user, nil
}

// List retrieves a paginated list of users and the total number of users.
func (r *UserRepository) List(
	ctx context.Context,
	filter repository.UserFilter,
) ([]domain.User, int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer tx.Rollback()

	var total int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM users",
	).Scan(&total); err != nil {
		return nil, 0, mapError(err)
	}

	query := "SELECT " + userColumns + `
		FROM users
		ORDER BY registered_at DESC, id ASC
		LIMIT ? OFFSET ?
	`

	rows, err := tx.QueryContext(ctx, query, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer rows.Close()

	users := make([]domain.User, 0)

	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, 0, mapError(err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, mapError(err)
	}

	if err := rows.Close(); err != nil {
		return nil, 0, mapError(err)
	}

	if err := tx.Commit(); err != nil {
		return nil, 0, mapError(err)
	}

	return users, total, nil
}

// Count returns the total number of registered users.
func (r *UserRepository) Count(ctx context.Context) (int, error) {
	var total int

	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM users",
	).Scan(&total)

	if err != nil {
		return 0, mapError(err)
	}

	return total, nil
}

// Replace replaces all editable fields of an existing user.
func (r *UserRepository) Replace(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.User{}, mapError(err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		UPDATE users
		SET username = ?,
			email = ?,
			display_name = ?,
			updated_at = ?
		WHERE id = ?
	`,
		user.Username,
		user.Email,
		user.DisplayName,
		user.UpdatedAt,
		user.ID,
	)
	if err != nil {
		return domain.User{}, mapError(err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return domain.User{}, mapError(err)
	}

	if affected == 0 {
		return domain.User{}, repository.ErrNotFound
	}

	query := "SELECT " + userColumns + " FROM users WHERE id = ?"

	updatedUser, err := scanUser(tx.QueryRowContext(ctx, query, user.ID))
	if err != nil {
		return domain.User{}, mapError(err)
	}

	if err := tx.Commit(); err != nil {
		return domain.User{}, mapError(err)
	}

	return updatedUser, nil
}

// Patch updates only the fields provided in the patch.
func (r *UserRepository) Patch(
	ctx context.Context,
	id string,
	patch repository.UserPatch,
) (domain.User, error) {
	var (
		sets []string
		args []any
	)

	if patch.Username != nil {
		sets = append(sets, "username = ?")
		args = append(args, *patch.Username)
	}

	if patch.Email != nil {
		sets = append(sets, "email = ?")
		args = append(args, *patch.Email)
	}

	if patch.DisplayName != nil {
		sets = append(sets, "display_name = ?")
		args = append(args, *patch.DisplayName)
	}

	if len(sets) == 0 {
		return domain.User{}, fmt.Errorf("patch contains no fields")
	}

	sets = append(sets, "updated_at = ?")
	args = append(args, patch.UpdatedAt)
	args = append(args, id)

	var query strings.Builder
	query.WriteString("UPDATE users SET ")
	query.WriteString(strings.Join(sets, ", "))
	query.WriteString(" WHERE id = ?")

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.User{}, mapError(err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, query.String(), args...)
	if err != nil {
		return domain.User{}, mapError(err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return domain.User{}, mapError(err)
	}

	if affected == 0 {
		return domain.User{}, repository.ErrNotFound
	}

	selectQuery := "SELECT " + userColumns + " FROM users WHERE id = ?"

	user, err := scanUser(tx.QueryRowContext(ctx, selectQuery, id))
	if err != nil {
		return domain.User{}, mapError(err)
	}

	if err := tx.Commit(); err != nil {
		return domain.User{}, mapError(err)
	}

	return user, nil
}

// Delete removes a user by ID.
func (r *UserRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx,
		"DELETE FROM users WHERE id = ?",
		id,
	)

	if err != nil {
		return mapError(err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return mapError(err)
	}

	if affected == 0 {
		return repository.ErrNotFound
	}

	return nil
}
