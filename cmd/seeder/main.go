package main

import (
	"context"
	"fibo/database"
	"fibo/database/migrations"
	"fibo/database/seeder"
	"fibo/internal/config"
	"fibo/internal/repository"
	"fibo/pkg/logger"
	"github.com/joho/godotenv"
	"log"
	"os"
)

func main() {
	envFile := ".env"
	if len(os.Args) > 1 {
		envFile = os.Args[1]
	}

	err := godotenv.Load(envFile)
	if err != nil {
		log.Printf("Warning: Error loading %s file: %v", envFile, err)
	}

	cfg := config.Load()

	ctx := context.Background()

	logging := logger.New(cfg)

	db, err := database.NewDatabase(cfg, logging, migrations.FS)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	pool := db.GetPool()
	repo := repository.New(pool)

	if err := seeder.RunSeeders(ctx, repo, logging); err != nil {
		log.Fatalf("Seeding failed: %v", err)
	}

	log.Println("Seeding completed successfully.")
}
