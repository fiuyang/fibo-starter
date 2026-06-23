package seeder

import (
	"context"
	"fibo/internal/repository"
	"fibo/pkg/logger"
)

func RunSeeders(ctx context.Context, repo repository.Querier, log logger.ILogger) error {
	log.Info("Running seeders...")
	if err := SeedUsers(ctx, repo, log); err != nil {
		log.Error("Failed to seed users", "error", err)
		return err
	}

	log.Info("Seeders completed successfully")
	return nil
}
