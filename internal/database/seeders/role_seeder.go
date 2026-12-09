package seeders

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// RoleSeeder upserts the roles authorization depends on. Existing rows keep
// their id; only a changed description is updated.
type RoleSeeder struct{}

func (RoleSeeder) Name() string { return "roles" }

func (RoleSeeder) Run(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO roles (name, description) VALUES
			('admin',   'Full application administration'),
			('kitchen', 'Kitchen order and preparation access'),
			('staff',   'Restaurant floor and table session management')
		ON CONFLICT (name) DO UPDATE
		SET description = EXCLUDED.description, updated_at = NOW()
		WHERE roles.description IS DISTINCT FROM EXCLUDED.description`)
	return err
}
