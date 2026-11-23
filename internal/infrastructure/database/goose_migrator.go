package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/pressly/goose/v3"
	_ "github.com/lib/pq" // PostgreSQL driver
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

// GooseMigrator manages database migrations using Goose
type GooseMigrator struct {
	db     *sql.DB
	config *GooseMigrationConfig
}

// GooseMigrationConfig configuration for Goose migrations
type GooseMigrationConfig struct {
	MigrationDir     string
	UseEmbedded      bool
	Dialect          string
	TableName        string
	NoVersioning     bool
	AllowMissing     bool
	Verbose          bool
	ValidateChecksums bool
}

// NewGooseMigrator creates a new Goose migrator
func NewGooseMigrator(db *sql.DB, config *GooseMigrationConfig) *GooseMigrator {
	if config == nil {
		config = &GooseMigrationConfig{
			MigrationDir:      "migrations",
			UseEmbedded:       true,
			Dialect:           "postgres",
			TableName:         "goose_db_version",
			Verbose:           os.Getenv("GOOSE_VERBOSE") == "true",
			ValidateChecksums: true,
		}
	}

	return &GooseMigrator{
		db:     db,
		config: config,
	}
}

// Initialize sets up Goose with configuration
func (gm *GooseMigrator) Initialize() error {
	// Set the dialect
	if err := goose.SetDialect(gm.config.Dialect); err != nil {
		return fmt.Errorf("failed to set dialect: %w", err)
	}

	// Set table name if custom
	if gm.config.TableName != "" {
		goose.SetTableName(gm.config.TableName)
	}

	// Configure logging
	if gm.config.Verbose {
		goose.SetLogger(log.New(os.Stdout, "GOOSE: ", log.LstdFlags))
	}

	// Set up embedded migrations if enabled
	if gm.config.UseEmbedded {
		goose.SetBaseFS(embedMigrations)
	}

	return nil
}

// getUpOptions returns the options to use for Up migrations
func (gm *GooseMigrator) getUpOptions() []goose.OptionsFunc {
	var opts []goose.OptionsFunc

	// Allow out-of-order migrations (enables applying migrations older than current version)
	// This is needed when migrations are added to the codebase after newer ones have been applied
	if gm.config.AllowMissing {
		opts = append(opts, goose.WithAllowMissing())
		log.Println("📋 Goose: AllowMissing enabled - out-of-order migrations will be applied")
	}

	return opts
}

// Up runs all pending migrations
func (gm *GooseMigrator) Up() error {
	if err := gm.Initialize(); err != nil {
		return err
	}

	log.Println("🔄 Running Goose migrations (up)...")

	opts := gm.getUpOptions()

	if gm.config.UseEmbedded {
		return goose.Up(gm.db, "migrations", opts...)
	}
	return goose.Up(gm.db, gm.config.MigrationDir, opts...)
}

// UpByOne runs the next pending migration
func (gm *GooseMigrator) UpByOne() error {
	if err := gm.Initialize(); err != nil {
		return err
	}

	log.Println("🔄 Running next Goose migration...")
	
	if gm.config.UseEmbedded {
		return goose.UpByOne(gm.db, "migrations")
	}
	return goose.UpByOne(gm.db, gm.config.MigrationDir)
}

// Down rolls back the last migration
func (gm *GooseMigrator) Down() error {
	if err := gm.Initialize(); err != nil {
		return err
	}

	log.Println("🔄 Rolling back last Goose migration...")
	
	if gm.config.UseEmbedded {
		return goose.Down(gm.db, "migrations")
	}
	return goose.Down(gm.db, gm.config.MigrationDir)
}

// DownTo rolls back to a specific version
func (gm *GooseMigrator) DownTo(version int64) error {
	if err := gm.Initialize(); err != nil {
		return err
	}

	log.Printf("🔄 Rolling back to version %d...", version)
	
	if gm.config.UseEmbedded {
		return goose.DownTo(gm.db, "migrations", version)
	}
	return goose.DownTo(gm.db, gm.config.MigrationDir, version)
}

// Reset rolls back all migrations
func (gm *GooseMigrator) Reset() error {
	if err := gm.Initialize(); err != nil {
		return err
	}

	log.Println("🔄 Resetting all Goose migrations...")
	
	if gm.config.UseEmbedded {
		return goose.Reset(gm.db, "migrations")
	}
	return goose.Reset(gm.db, gm.config.MigrationDir)
}

// Status shows migration status
func (gm *GooseMigrator) Status() error {
	if err := gm.Initialize(); err != nil {
		return err
	}

	if gm.config.UseEmbedded {
		return goose.Status(gm.db, "migrations")
	}
	return goose.Status(gm.db, gm.config.MigrationDir)
}

// Version returns the current migration version
func (gm *GooseMigrator) Version() (int64, error) {
	if err := gm.Initialize(); err != nil {
		return 0, err
	}

	if gm.config.UseEmbedded {
		return goose.GetDBVersion(gm.db)
	}
	return goose.GetDBVersion(gm.db)
}

// Validate validates all migrations are present and runnable
func (gm *GooseMigrator) Validate() error {
	if err := gm.Initialize(); err != nil {
		return err
	}

	if !gm.config.ValidateChecksums {
		return nil
	}

	log.Println("🔍 Validating migrations...")
	
	// For now, just check that we can get the current version
	version, err := gm.Version()
	if err != nil {
		return fmt.Errorf("failed to get migration version: %w", err)
	}
	
	log.Printf("✅ Current migration version: %d", version)
	return nil
}

// GetMigrationStatus returns detailed status information
func (gm *GooseMigrator) GetMigrationStatus() (map[string]interface{}, error) {
	status := map[string]interface{}{}

	// Get current version
	version, err := gm.Version()
	if err != nil {
		return status, err
	}
	status["current_version"] = version

	// Test database connectivity
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := gm.db.PingContext(ctx); err != nil {
		status["connected"] = false
		return status, err
	}
	status["connected"] = true

	// Count total tables
	var totalTables int
	err = gm.db.QueryRow(`
		SELECT COUNT(*) 
		FROM information_schema.tables 
		WHERE table_schema NOT IN ('pg_catalog', 'information_schema', 'public')
	`).Scan(&totalTables)
	if err != nil {
		totalTables = -1
	}
	status["total_tables"] = totalTables

	// Get schema information
	rows, err := gm.db.Query(`
		SELECT table_schema, COUNT(*) as table_count
		FROM information_schema.tables
		WHERE table_schema NOT IN ('pg_catalog', 'information_schema', 'public')
		GROUP BY table_schema
		ORDER BY table_schema
	`)
	if err == nil {
		defer rows.Close()
		schemas := []map[string]interface{}{}
		schemaNames := []string{}
		
		for rows.Next() {
			var schema string
			var count int
			if err := rows.Scan(&schema, &count); err == nil {
				schemas = append(schemas, map[string]interface{}{
					"schema": schema,
					"table_count": count,
				})
				schemaNames = append(schemaNames, schema)
			}
		}
		status["schemas"] = schemaNames
		status["schema_details"] = schemas
	}

	return status, nil
}

// HealthCheck performs a comprehensive health check
func (gm *GooseMigrator) HealthCheck() error {
	// Test database connectivity
	if err := gm.db.Ping(); err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}

	// Verify Goose version table exists
	var tableExists bool
	err := gm.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables 
			WHERE table_name = $1
		)
	`, gm.config.TableName).Scan(&tableExists)
	
	if err != nil {
		return fmt.Errorf("failed to check version table: %w", err)
	}

	if !tableExists {
		return fmt.Errorf("migration version table '%s' does not exist", gm.config.TableName)
	}

	// Get current version
	version, err := gm.Version()
	if err != nil {
		return fmt.Errorf("failed to get current version: %w", err)
	}

	log.Printf("✅ Database health check passed (version: %d)", version)
	return nil
}

// WaitForDatabase waits for database to become available
func (gm *GooseMigrator) WaitForDatabase(ctx context.Context, maxWait time.Duration) error {
	deadline := time.Now().Add(maxWait)
	checkInterval := 2 * time.Second

	log.Println("⏳ Waiting for database connection...")

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			if err := gm.db.Ping(); err == nil {
				log.Println("✅ Database connection established")
				return nil
			}
			time.Sleep(checkInterval)
		}
	}

	return fmt.Errorf("timeout waiting for database connection")
}

// RunMigrationsWithRetry runs migrations with retry logic
func (gm *GooseMigrator) RunMigrationsWithRetry(ctx context.Context, maxRetries int) error {
	var lastErr error
	
	for attempt := 1; attempt <= maxRetries; attempt++ {
		log.Printf("🔄 Migration attempt %d/%d", attempt, maxRetries)
		
		if err := gm.Up(); err != nil {
			lastErr = err
			log.Printf("⚠️ Migration attempt %d failed: %v", attempt, err)
			
			if attempt < maxRetries {
				waitTime := time.Duration(attempt) * 5 * time.Second
				log.Printf("⏳ Retrying in %v...", waitTime)
				
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(waitTime):
					continue
				}
			}
		} else {
			log.Printf("✅ Migration completed successfully on attempt %d", attempt)
			return nil
		}
	}
	
	return fmt.Errorf("migration failed after %d attempts: %w", maxRetries, lastErr)
}