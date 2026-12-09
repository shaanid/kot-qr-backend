package main

import (
	"context"
	"log"

	"kot-software/internal/config"
	"kot-software/internal/database"
	"kot-software/internal/database/seeders"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	if err := seeders.Run(ctx, db, seeders.All()...); err != nil {
		log.Fatalf("seed: %v", err)
	}
	log.Println("seeding complete")
}
