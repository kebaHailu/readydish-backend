package initiator

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	DB     *pgxpool.Pool
	config *DatabaseConfig
	logger Logger
}

type Logger interface {
	Info(msg string)
	Error(msg string)
	Fatal(msg string)
}

func NewPostgres(config *Config, logger Logger) (*Postgres, error) {
	if logger == nil {
		return nil, fmt.Errorf("logger cannot be nil")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Parse connection string
	poolConfig, err := pgxpool.ParseConfig(config.Database.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Set connection pool settings
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = 5 * time.Minute
	poolConfig.MaxConnIdleTime = 1 * time.Minute
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	// Create connection pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test the connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info(fmt.Sprintf("Successfully connected to PostgreSQL database: %s", config.Database.DBName))

	return &Postgres{
		DB:     pool,
		config: &config.Database,
		logger: logger,
	}, nil
}

func (p *Postgres) Close() error {
	if p.DB != nil {
		p.DB.Close()
		p.logger.Info("PostgreSQL connection pool closed")
	}
	return nil
}

// HealthCheck performs a health check on the database connection
func (p *Postgres) HealthCheck(ctx context.Context) error {
	return p.DB.Ping(ctx)
}
