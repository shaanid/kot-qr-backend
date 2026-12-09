/**
 * Package seeders inserts data the application needs (reference data) and,
 * later, optional demo data. Seeders never change the schema, and every seeder
 * must be idempotent so `make seed` can run repeatedly.
 */
package seeders

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

/**
 * Seeder inserts one kind of data inside the transaction it is given.
 */
type Seeder interface {
	Name() string
	Run(ctx context.Context, tx pgx.Tx) error
}

/**
 * All lists the seeders in run order; a seeder must come after its dependencies.
 */
func All() []Seeder {
	return []Seeder{
		RoleSeeder{},
		AdminSeeder{},
	}
}

/**
 * Run executes the seeders in one transaction: all succeed or nothing is written.
 */
func Run(ctx context.Context, db *pgxpool.Pool, seeders ...Seeder) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		for _, s := range seeders {
			log.Printf("seeding: %s", s.Name())
			if err := s.Run(ctx, tx); err != nil {
				return fmt.Errorf("%s: %w", s.Name(), err)
			}
		}
		return nil
	})
}
