package migration

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Migration struct {
	db *pgxpool.Pool
}

func NewMigration(db *pgxpool.Pool) *Migration {
	return &Migration{db: db}
}

func (m *Migration) RunMigrations(ctx context.Context) error {
	// Create migrations table if it doesn't exist
	if err := m.createMigrationsTable(ctx); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get all migrations
	migrations := m.getMigrations()

	// Run each migration
	for _, migration := range migrations {
		// Check if migration already ran
		hasRun, err := m.hasMigrationRun(ctx, migration.Name)
		if err != nil {
			return fmt.Errorf("failed to check migration status: %w", err)
		}

		if hasRun {
			continue
		}

		// Run migration
		if err := m.runMigration(ctx, migration); err != nil {
			return fmt.Errorf("failed to run migration %s: %w", migration.Name, err)
		}

		// Mark migration as run
		if err := m.markMigrationRun(ctx, migration.Name); err != nil {
			return fmt.Errorf("failed to mark migration as run: %w", err)
		}
	}

	return nil
}

func (m *Migration) createMigrationsTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) UNIQUE NOT NULL,
			executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`
	_, err := m.db.Exec(ctx, query)
	return err
}

func (m *Migration) hasMigrationRun(ctx context.Context, name string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM schema_migrations WHERE name = $1`
	err := m.db.QueryRow(ctx, query, name).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (m *Migration) markMigrationRun(ctx context.Context, name string) error {
	query := `INSERT INTO schema_migrations (name) VALUES ($1)`
	_, err := m.db.Exec(ctx, query, name)
	return err
}

func (m *Migration) runMigration(ctx context.Context, migration MigrationSQL) error {
	// Execute migration in a transaction
	tx, err := m.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, migration.SQL)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

type MigrationSQL struct {
	Name string
	SQL  string
}

func (m *Migration) getMigrations() []MigrationSQL {
	return []MigrationSQL{
		{
			Name: "001_create_users_table",
			SQL: `
				CREATE TABLE IF NOT EXISTS users (
					id VARCHAR(255) PRIMARY KEY,
					name VARCHAR(255) NOT NULL,
					email VARCHAR(255) UNIQUE NOT NULL,
					password VARCHAR(255) NOT NULL,
					role VARCHAR(50) NOT NULL DEFAULT 'customer',
					created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
				);
				CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
			`,
		},
		{
			Name: "002_create_password_resets_table",
			SQL: `
				CREATE TABLE IF NOT EXISTS password_resets (
					id VARCHAR(255) PRIMARY KEY,
					user_id VARCHAR(255) NOT NULL,
					token VARCHAR(255) UNIQUE NOT NULL,
					expires_at TIMESTAMP NOT NULL,
					used BOOLEAN NOT NULL DEFAULT FALSE,
					created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
					FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_password_resets_token ON password_resets(token);
				CREATE INDEX IF NOT EXISTS idx_password_resets_user_id ON password_resets(user_id);
			`,
		},
		{
			Name: "003_create_dishes_table",
			SQL: `
				CREATE TABLE IF NOT EXISTS dishes (
					id VARCHAR(255) PRIMARY KEY,
					name VARCHAR(255) NOT NULL,
					description TEXT,
					price DECIMAL(10, 2) NOT NULL,
					image_url TEXT,
					is_available BOOLEAN NOT NULL DEFAULT TRUE,
					created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
				);
				CREATE INDEX IF NOT EXISTS idx_dishes_is_available ON dishes(is_available);
			`,
		},
		{
			Name: "004_create_orders_table",
			SQL: `
				CREATE TABLE IF NOT EXISTS orders (
					id VARCHAR(255) PRIMARY KEY,
					user_id VARCHAR(255) NOT NULL,
					total_amount DECIMAL(10, 2) NOT NULL,
					status VARCHAR(50) NOT NULL DEFAULT 'placed',
					delivery_address JSONB NOT NULL,
					created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
					FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
				CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
				CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);
			`,
		},
		{
			Name: "005_create_order_items_table",
			SQL: `
				CREATE TABLE IF NOT EXISTS order_items (
					id VARCHAR(255) PRIMARY KEY,
					order_id VARCHAR(255) NOT NULL,
					dish_id VARCHAR(255) NOT NULL,
					dish_name VARCHAR(255) NOT NULL,
					quantity INTEGER NOT NULL,
					price DECIMAL(10, 2) NOT NULL,
					created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
					FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
			`,
		},
		{
			Name: "006_create_cart_table",
			SQL: `
				CREATE TABLE IF NOT EXISTS cart (
					user_id VARCHAR(255) NOT NULL,
					dish_id VARCHAR(255) NOT NULL,
					quantity INTEGER NOT NULL DEFAULT 1,
					PRIMARY KEY (user_id, dish_id),
					FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_cart_user_id ON cart(user_id);
			`,
		},
	}
}
