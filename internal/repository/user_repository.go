package repository

import (
	"context"
	"errors"

	"kot-software/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

/**
 * ErrNotFound is returned when no row matches.
 */
var ErrNotFound = errors.New("not found")

/**
 * selectUser loads a user together with its role name.
 * A WHERE clause is appended by each caller.
 */
const selectUser = `
	SELECT u.id, u.role_id, r.name, u.name, u.email, u.password_hash,
	       u.is_active, u.created_at, u.updated_at
	FROM users u
	JOIN roles r ON r.id = u.role_id`

/**
 * UserRepository runs the SQL queries for the users table.
 */
type UserRepository struct {
	db *pgxpool.Pool
}

/**
 * NewUserRepository creates a UserRepository.
 */
func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

/**
 * FindByEmail returns the user with this email (case-insensitive).
 */
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	return r.findOne(ctx, selectUser+` WHERE lower(u.email) = lower($1)`, email)
}

/**
 * FindByID returns the user with this id.
 */
func (r *UserRepository) FindByID(ctx context.Context, id int64) (*models.User, error) {
	return r.findOne(ctx, selectUser+` WHERE u.id = $1`, id)
}

/**
 * UpdatePassword stores a new password hash for the user.
 */
func (r *UserRepository) UpdatePassword(ctx context.Context, id int64, hash string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, id, hash)
	return err
}

/**
 * findOne runs a query that returns one user, or ErrNotFound.
 */
func (r *UserRepository) findOne(ctx context.Context, query string, arg any) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(ctx, query, arg).Scan(
		&u.ID, &u.RoleID, &u.Role, &u.Name, &u.Email, &u.PasswordHash,
		&u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
