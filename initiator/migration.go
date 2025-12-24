package initiator

import (
	"context"
	"readydish-backend/internal/storage/migration"
	"readydish-backend/platform/logger"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RunMigrations(db *pgxpool.Pool, appLogger *logger.Logger) error {
	ctx := context.Background()
	migrator := migration.NewMigration(db)

	appLogger.Info("Running database migrations...")

	if err := migrator.RunMigrations(ctx); err != nil {
		return err
	}

	appLogger.Info("Database migrations completed successfully")
	return nil
}
