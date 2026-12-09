package seeders

import (
	"context"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

/**
 * Default admin login.
 * Change the password after the first login.
 */
const (
	adminName     = "Administrator"
	adminEmail    = "admin@example.com"
	adminPassword = "password"
)

/**
 * Inserts the admin once.
 * Does nothing if the email already exists.
 */
const insertAdmin = `
	INSERT INTO users (role_id, name, email, password_hash)
	SELECT id, $1, $2, $3 FROM roles WHERE name = 'admin'
	ON CONFLICT (email) DO NOTHING`

/**
 * AdminSeeder creates the default admin account.
 */
type AdminSeeder struct{}

/**
 * Name is the label shown in the seed log.
 */
func (AdminSeeder) Name() string { return "admin user" }

/**
 * Run hashes the password and inserts the admin user.
 */
func (AdminSeeder) Run(ctx context.Context, tx pgx.Tx) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, insertAdmin, adminName, adminEmail, string(hash))
	return err
}
