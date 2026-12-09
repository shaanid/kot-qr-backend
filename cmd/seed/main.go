/**
 * Command seed inserts the default data (roles, admin user).
 * Run it with `make seed`; it is safe to run more than once.
 */
package main

import (
	"context"
	"log"

	"kot-qr-backend/internal/config"
	"kot-qr-backend/internal/database"
	"kot-qr-backend/internal/database/seeders"
)

/**
 * main connects to the database and runs every seeder in one transaction.
 */
func main() {
	/**
	 * Read settings from .env and the environment.
	 */
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	/**
	 * Open the database pool; closed when main returns.
	 */
	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	/**
	 * Run all seeders: all succeed or nothing is written.
	 */
	if err := seeders.Run(ctx, db, seeders.All()...); err != nil {
		log.Fatalf("seed: %v", err)
	}
	log.Println("seeding complete")
}
