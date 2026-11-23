package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

// GooseStartupCoordinator manages database initialization using Goose migrations
type GooseStartupCoordinator struct {
	sqlDB         *sql.DB
	migrator      *GooseMigrator
	maxWait       time.Duration
	checkInterval time.Duration
}

// NewGooseStartupCoordinator creates a new Goose-based startup coordinator over a
// standard *sql.DB (Goose and all verification queries use only database/sql).
func NewGooseStartupCoordinator(sqlDB *sql.DB, config *GooseMigrationConfig) *GooseStartupCoordinator {
	migrator := NewGooseMigrator(sqlDB, config)

	return &GooseStartupCoordinator{
		sqlDB:         sqlDB,
		migrator:      migrator,
		maxWait:       5 * time.Minute,
		checkInterval: 2 * time.Second,
	}
}

// WaitForDatabase waits for database connection to be available
func (gsc *GooseStartupCoordinator) WaitForDatabase(ctx context.Context) error {
	return gsc.migrator.WaitForDatabase(ctx, gsc.maxWait)
}

// RunMigrations executes Goose migrations
func (gsc *GooseStartupCoordinator) RunMigrations() error {
	log.Println("🔄 Starting Goose migrations...")

	// Run migrations with retry logic
	ctx, cancel := context.WithTimeout(context.Background(), gsc.maxWait)
	defer cancel()

	if err := gsc.migrator.RunMigrationsWithRetry(ctx, 3); err != nil {
		return fmt.Errorf("goose migration failed: %w", err)
	}

	// Get and log migration status
	if status, err := gsc.migrator.GetMigrationStatus(); err == nil {
		log.Printf("✅ Goose migration completed: %v tables in %v schemas",
			status["total_tables"], len(status["schemas"].([]string)))
	}

	return nil
}

// ValidateMigrations validates that all migrations were applied correctly
func (gsc *GooseStartupCoordinator) ValidateMigrations() error {
	log.Println("🔍 Validating migrations...")

	// Validate migration checksums
	if err := gsc.migrator.Validate(); err != nil {
		return fmt.Errorf("migration validation failed: %w", err)
	}

	// Perform health check
	if err := gsc.migrator.HealthCheck(); err != nil {
		return fmt.Errorf("migration health check failed: %w", err)
	}

	// Check that critical tables exist
	if err := gsc.verifyCriticalTables(); err != nil {
		return fmt.Errorf("critical tables verification failed: %w", err)
	}

	log.Println("✅ Migration validation completed")
	return nil
}

// verifyCriticalTables ensures essential tables exist after migration
func (gsc *GooseStartupCoordinator) verifyCriticalTables() error {
	// Critical tables that must exist for the application to function
	// Based on the demo seed data requirements
	criticalTables := []struct {
		schema  string
		table   string
		purpose string
	}{
		// Core infrastructure tables
		{"tenant", "organizations", "Multi-tenancy"},
		{"identity", "users", "Authentication"},
		{"identity", "roles", "Authorization"},
		{"identity", "permissions", "RBAC"},
		{"identity", "role_permissions", "Role-Permission mapping"},
		{"identity", "user_roles", "User-Role mapping"},

		// Optional but important tables (created on demand by GORM if needed)
		// These will be verified but not cause failure if missing
	}

	missing := []string{}

	for _, ct := range criticalTables {
		var exists bool
		query := `SELECT EXISTS (
			SELECT 1 FROM information_schema.tables 
			WHERE table_schema = $1 AND table_name = $2
		)`

		if err := gsc.sqlDB.QueryRow(query, ct.schema, ct.table).Scan(&exists); err != nil {
			return fmt.Errorf("failed to check table %s.%s: %w", ct.schema, ct.table, err)
		}

		if !exists {
			missing = append(missing, fmt.Sprintf("%s.%s (%s)", ct.schema, ct.table, ct.purpose))
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("critical tables missing after migration: %v", missing)
	}

	// Count total tables created
	var totalTables int
	query := `SELECT COUNT(*) FROM information_schema.tables 
		WHERE table_schema NOT IN ('pg_catalog', 'information_schema', 'public')`

	if err := gsc.sqlDB.QueryRow(query).Scan(&totalTables); err == nil {
		log.Printf("📊 Migration created %d tables across schemas", totalTables)
	}

	return nil
}

// WaitForSeedData checks if seed data is present (optional)
func (gsc *GooseStartupCoordinator) WaitForSeedData(ctx context.Context) error {
	log.Println("⏳ Checking for seed data...")

	deadline := time.Now().Add(30 * time.Second)

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			if gsc.hasSeedData() {
				log.Println("✅ Seed data is present")
				return nil
			}
			time.Sleep(gsc.checkInterval)
		}
	}

	// Seed data is optional, so we don't fail
	log.Println("⚠️ No seed data found (this is OK in production)")
	return nil
}

// hasSeedData checks if basic seed data exists
func (gsc *GooseStartupCoordinator) hasSeedData() bool {
	// Check for at least one permission (basic indicator of seed data)
	var count int64
	err := gsc.sqlDB.QueryRow("SELECT COUNT(*) FROM identity.permissions").Scan(&count)
	return err == nil && count > 0
}

// HealthCheck performs a comprehensive database health check
func (gsc *GooseStartupCoordinator) HealthCheck() error {
	// Use the migrator's health check
	if err := gsc.migrator.HealthCheck(); err != nil {
		return err
	}

	// Additional application-specific health checks
	if err := gsc.testDatabaseOperations(); err != nil {
		return fmt.Errorf("database operation test failed: %w", err)
	}

	return nil
}

// testDatabaseOperations tests basic database operations
func (gsc *GooseStartupCoordinator) testDatabaseOperations() error {
	// Test basic connectivity
	if err := gsc.sqlDB.Ping(); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Test read capability
	var result int
	if err := gsc.sqlDB.QueryRow("SELECT 1").Scan(&result); err != nil {
		return fmt.Errorf("database query failed: %w", err)
	}

	// Test that we can query from each critical schema
	schemas := []string{"tenant", "identity"}
	for _, schema := range schemas {
		var tableCount int
		query := `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = $1`
		if err := gsc.sqlDB.QueryRow(query, schema).Scan(&tableCount); err != nil {
			return fmt.Errorf("failed to query schema %s: %w", schema, err)
		}
		log.Printf("📊 Schema '%s' has %d tables", schema, tableCount)
	}

	return nil
}

// ExecuteStartupSequence runs the complete Goose-based startup sequence
func (gsc *GooseStartupCoordinator) ExecuteStartupSequence(ctx context.Context) error {
	log.Println("🚀 Starting Goose-based database initialization sequence...")

	// Step 1: Wait for database connection
	if err := gsc.WaitForDatabase(ctx); err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}

	// Step 2: Run Goose migrations (this handles infrastructure + tables)
	if err := gsc.RunMigrations(); err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	// Step 3: Validate migrations
	if err := gsc.ValidateMigrations(); err != nil {
		return fmt.Errorf("migration validation failed: %w", err)
	}

	// Step 4: Wait for seed data (optional, non-blocking in production)
	if err := gsc.WaitForSeedData(ctx); err != nil {
		log.Printf("⚠️ Seed data check: %v", err)
		// Don't fail, seed data is optional
	}

	// Step 5: Final health check
	if err := gsc.HealthCheck(); err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	log.Println("✅ Goose-based database initialization completed successfully!")
	return nil
}

// GetStartupStatus returns detailed status information
func (gsc *GooseStartupCoordinator) GetStartupStatus() (map[string]interface{}, error) {
	status, err := gsc.migrator.GetMigrationStatus()
	if err != nil {
		return status, err
	}

	// Add additional status information
	status["startup_method"] = "goose"
	status["seed_data_present"] = gsc.hasSeedData()

	return status, nil
}

// GetMigrationStatus returns migration-specific status
func (gsc *GooseStartupCoordinator) GetMigrationStatus() (map[string]interface{}, error) {
	return gsc.migrator.GetMigrationStatus()
}

// ShowMigrationStatus displays current migration status
func (gsc *GooseStartupCoordinator) ShowMigrationStatus() error {
	log.Println("📊 Migration Status:")
	return gsc.migrator.Status()
}