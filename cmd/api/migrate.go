package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	migrationDatabase "maagi/internal/infrastructure/database"
	"maagi/internal/infrastructure/seed"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// migrateDSN builds the PostgreSQL DSN for the migration connection.
// It checks DB_MIGRATION_USER / DB_MIGRATION_PASSWORD first (Phase 8.3 readiness),
// falling back to DB_USER / DB_PASSWORD if not set.
func migrateDSN() string {
	user := os.Getenv("DB_MIGRATION_USER")
	if user == "" {
		user = getEnvDefault("DB_USER", "maagi_user")
	}
	password := os.Getenv("DB_MIGRATION_PASSWORD")
	if password == "" {
		password = getEnvDefault("DB_PASSWORD", "maagi_password")
	}
	host := getEnvDefault("DB_HOST", "localhost")
	port := getEnvDefault("DB_PORT", "5432")
	name := getEnvDefault("DB_NAME", "maagi_db")
	sslmode := getEnvDefault("DB_SSL_MODE", "disable")

	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, name, sslmode)
}

func getEnvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// runMigrate handles the "migrate" subcommand.
// It loads only DB config (no Vault, NATS, Redis, gRPC), connects to PostgreSQL,
// and runs the requested Goose operation. Exits with code 0 on success, 1 on failure.
//
// Usage:
//
//	./main migrate up       — apply all pending migrations
//	./main migrate down     — roll back the last migration
//	./main migrate status   — show migration status
//	./main migrate version  — print current migration version
func runMigrate(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: main migrate <up|down|status|version>")
		return 1
	}

	command := args[0]
	if !isValidMigrateCommand(command) {
		fmt.Fprintf(os.Stderr, "Unknown migrate command: %q\nValid commands: up, down, status, version\n", command)
		return 1
	}

	// Load .env if present (same as main API startup)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dsn := migrateDSN()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open database connection: %v\n", err)
		return 1
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to database: %v\n", err)
		return 1
	}

	migrator := migrationDatabase.NewGooseMigrator(db, &migrationDatabase.GooseMigrationConfig{
		MigrationDir:      "migrations",
		UseEmbedded:       true,
		Dialect:           "postgres",
		TableName:         "goose_db_version",
		Verbose:           true,
		AllowMissing:      true,
		ValidateChecksums: true,
	})

	return executeMigrateCommand(migrator, db, command)
}

func isValidMigrateCommand(cmd string) bool {
	switch cmd {
	case "up", "down", "status", "version":
		return true
	default:
		return false
	}
}

func executeMigrateCommand(migrator *migrationDatabase.GooseMigrator, db *sql.DB, command string) int {
	var err error

	switch command {
	case "up":
		err = migrator.Up()
	case "down":
		err = migrator.Down()
	case "status":
		err = migrator.Status()
	case "version":
		var v int64
		v, err = migrator.Version()
		if err == nil {
			fmt.Printf("Current migration version: %d\n", v)
		}
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Migration %s failed: %v\n", command, err)
		return 1
	}

	// After a successful `up`, seed platform reference data. On envs that run
	// migrations at app startup (dev/staging, SKIP_STARTUP_MIGRATION unset) the
	// API process seeds right after goose. But prod runs `main migrate up` as a
	// one-shot with the serving containers at SKIP_STARTUP_MIGRATION=true — so
	// this is the ONLY place the seeders run in prod. Idempotent (safe to repeat;
	// a no-op over the rows the migration INSERTs already seed today, and the sole
	// source once the baseline cutover archives those migrations). Reads
	// configs/reference relative to the working directory — present in the backend
	// image the `migrate up` one-shot runs from.
	if command == "up" {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if err := seed.NewReferenceSeeder(db, "configs/reference").SeedAll(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Reference data seeding failed: %v\n", err)
			return 1
		}
	}

	return 0
}
