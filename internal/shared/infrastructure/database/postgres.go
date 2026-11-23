package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"maagi/internal/shared/config"

	_ "github.com/lib/pq" // registers the "postgres" sql driver
)

// NewPostgresConnection opens a pooled *sql.DB to the primary database using the
// runtime credentials. It is used by the integration-test factories; production
// app-user access runs on app.PilotPgxPool (pgx), not this handle.
func NewPostgresConnection(cfg *config.Config) (*sql.DB, error) {
	return newPostgresConnectionWithDSN(cfg, cfg.GetDatabaseDSN(), "PostgreSQL database")
}

// NewPostgresConnectionForMigrations opens the connection used by the Goose
// migration runner. Uses GetMigrationDSN() which prefers
// DB_MIGRATION_USER/DB_MIGRATION_PASSWORD (or the Vault
// secret/data/maagi/migration KV path) when set, and otherwise falls back to the
// regular database credentials — preserving the historical behaviour where the
// runtime and migration role were the same.
//
// Phase 2 of dev/prod role parity. Phase 3 (dev) and Phase 5 (staging/prod)
// configure DB_MIGRATION_USER=migration_role to engage the dedicated
// NOLOGIN-by-default role created in Phase 1.
func NewPostgresConnectionForMigrations(cfg *config.Config) (*sql.DB, error) {
	return newPostgresConnectionWithDSN(cfg, cfg.GetMigrationDSN(), "PostgreSQL (migration runner)")
}

func newPostgresConnectionWithDSN(_ *config.Config, dsn, label string) (*sql.DB, error) {
	// Use the pq driver explicitly for proper array support.
	sqlDB, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool.
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("✅ Connected to %s", label)
	return sqlDB, nil
}

// SetupSchemas creates the per-module schemas if they do not already exist. Used
// by the integration-test factories ahead of a migration run.
func SetupSchemas(db *sql.DB) error {
	schemaNames := []string{
		"auth",
		"tenant",
		"property",
		"rental",
		"financial",
		"maintenance",
		"tax",
		"reporting",
		"identity",
	}

	for _, schema := range schemaNames {
		if _, err := db.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schema)); err != nil {
			return fmt.Errorf("failed to create schema %s: %w", schema, err)
		}
	}

	log.Println("✅ Database schemas created successfully")
	return nil
}
