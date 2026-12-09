package auth

import (
	"context"
	"errors"

	"kot-qr-backend/internal/models"
	"kot-qr-backend/internal/shared"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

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
 * AuthRepository runs the users-table queries used for login, the auth middleware and password changes.
 */
type AuthRepository struct {
	db *pgxpool.Pool
}

/**
 * NewAuthRepository creates an AuthRepository.
 */
func NewAuthRepository(db *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{db: db}
}

/**
 * FindByEmail returns the user with this email (case-insensitive).
 */
func (r *AuthRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	return r.findOne(ctx, selectUser+` WHERE lower(u.email) = lower($1)`, email)
}

/**
 * FindByID returns the user with this id.
 */
func (r *AuthRepository) FindByID(ctx context.Context, id int64) (*models.User, error) {
	return r.findOne(ctx, selectUser+` WHERE u.id = $1`, id)
}

/**
 * UpdatePassword stores a new password hash for the user.
 */
func (r *AuthRepository) UpdatePassword(ctx context.Context, id int64, hash string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, id, hash)
	return err
}

/**
 * findOne runs a query that returns one user, or shared.ErrNotFound.
 */
func (r *AuthRepository) findOne(ctx context.Context, query string, arg any) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(ctx, query, arg).Scan(
		&u.ID, &u.RoleID, &u.Role, &u.Name, &u.Email, &u.PasswordHash,
		&u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
