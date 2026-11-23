package integration_tests

// Shared post-cutover schema-prep for integration setups that spin their OWN bare
// postgres container (instead of cloning the migrate-once Testbed template). After
// the migration-baseline cutover the embedded Goose stack is a schema-only baseline
// that assumes the app roles + extensions pre-exist and carries no reference rows,
// so a bare container needs: (1) the superuser bootstrap, (2) goose up (the
// baseline), (3) the reference-data seeders — exactly what the app does on a fresh
// env. Centralised here so every such setup stays in lock-step with testbed.go.
//
// No `//go:build integration` tag on purpose (mirrors testbed.go): it must compile
// in both tagged and untagged builds.

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	appdb "maagi/internal/infrastructure/database"
	"maagi/internal/infrastructure/seed"
)

// BootstrapRolesExtensionsSQL returns the superuser bootstrap the baseline assumes
// pre-exists: the app roles (attributes matching the archived role-creating
// migrations), migration_role's database/public grants, the cluster-level role
// MEMBERSHIPS (NOT captured by pg_dump → absent from the baseline; required for
// maagi_app to SET ROLE app_user/app_readonly), and the extensions. Idempotent.
// scripts/dev-bootstrap-db.sh (make dev-bootstrap-db) runs the same bootstrap on a
// fresh dev database: keep the two in step.
// dbName is the database migration_role is granted CONNECT/CREATE on.
func BootstrapRolesExtensionsSQL(dbName string) string {
	return `
DO $$ BEGIN CREATE ROLE migration_role LOGIN NOINHERIT BYPASSRLS PASSWORD 'migration'; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE ROLE app_user     NOLOGIN NOBYPASSRLS; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE ROLE app_readonly NOLOGIN NOBYPASSRLS; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE ROLE maagi_app    LOGIN PASSWORD 'maagi_password' NOSUPERUSER NOCREATEDB NOCREATEROLE; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
GRANT CREATE, CONNECT ON DATABASE ` + dbName + ` TO migration_role;
GRANT CREATE, USAGE ON SCHEMA public TO migration_role;
GRANT app_user     TO maagi_app      WITH INHERIT FALSE, SET TRUE;
GRANT app_readonly TO maagi_app      WITH INHERIT FALSE, SET TRUE;
GRANT app_user     TO migration_role WITH INHERIT FALSE, SET TRUE;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS btree_gin   WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS pg_trgm     WITH SCHEMA public;
`
}

// PrepareFreshSchema brings a BARE database to the full post-cutover app state:
// superuser bootstrap → the embedded Goose baseline → the reference-data seeders —
// the same sequence the app runs (migrate + seed). db must be a superuser
// connection to a fresh database named dbName. Restores exactly what the 543
// pre-baseline migrations used to provide (schema + seeded reference data), so
// setups that call it behave as before the cutover.
func PrepareFreshSchema(ctx context.Context, db *sql.DB, dbName string) error {
	if _, err := db.ExecContext(ctx, BootstrapRolesExtensionsSQL(dbName)); err != nil {
		return fmt.Errorf("bootstrap roles/extensions: %w", err)
	}
	if err := appdb.NewGooseMigrator(db, nil).Up(); err != nil {
		return fmt.Errorf("run embedded Goose migrations: %w", err)
	}
	// Keep the seeded sysadmin login-capable for tests that use it (matches the old
	// migration seed) unless the caller set a bootstrap password explicitly.
	if os.Getenv("SYSADMIN_BOOTSTRAP_PASSWORD") == "" {
		_ = os.Setenv("SYSADMIN_BOOTSTRAP_PASSWORD", "password123")
	}
	refDir, err := repoRelPath("configs", "reference")
	if err != nil {
		return fmt.Errorf("locate configs/reference: %w", err)
	}
	if err := seed.NewReferenceSeeder(db, refDir).SeedAll(ctx); err != nil {
		return fmt.Errorf("seed reference data: %w", err)
	}
	return nil
}
