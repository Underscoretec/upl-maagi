// Package seed loads platform reference/system data — the rows a fresh
// environment needs to function (permission catalog, country profiles, plans,
// system templates, schedule/workflow definitions, the system tenant) — from
// declarative files under configs/reference into the database.
//
// This data lives in Goose migration INSERTs today. As the migration baseline
// collapses those migrations into a schema-only snapshot, the INSERTs are lost;
// these idempotent startup seeders become the sole source of the reference data.
// Running them on an already-seeded DB is a no-op (each domain upserts by its
// natural key), so they are safe on every startup.
//
// Demo/sample data is intentionally NOT seeded here — it simply drops out of
// fresh environments (see the baseline cutover runbook).
package seed

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

// ReferenceSeeder upserts the platform reference data from disk into the DB.
//
// It runs over a migration/superuser *sql.DB (same connection the Goose startup
// uses) because the reference tables are GLOBAL (tenant_id IS NULL) and the
// write must not be RLS-scoped to a tenant.
type ReferenceSeeder struct {
	db  *sql.DB
	dir string
}

// NewReferenceSeeder returns a seeder reading from dir (default
// "configs/reference", resolved relative to the process working directory, the
// same convention as configs/features and configs/roles).
func NewReferenceSeeder(db *sql.DB, dir string) *ReferenceSeeder {
	if dir == "" {
		dir = "configs/reference"
	}
	return &ReferenceSeeder{db: db, dir: dir}
}

// SeedAll runs every reference-data domain seeder in dependency order. Each
// domain is idempotent and a domain whose source file is absent is skipped with
// a warning (so a partial rollout — a file not yet shipped — never fails boot).
func (s *ReferenceSeeder) SeedAll(ctx context.Context) error {
	log.Println("🌱 Seeding platform reference data...")

	if n, err := s.seedPermissions(ctx); err != nil {
		return fmt.Errorf("seed permissions: %w", err)
	} else {
		log.Printf("🌱 reference seed: permissions catalog (%d global rows)", n)
	}

	if n, err := s.seedPlans(ctx); err != nil {
		return fmt.Errorf("seed plans: %w", err)
	} else {
		log.Printf("🌱 reference seed: plan catalog (%d plans)", n)
	}

	if n, err := s.seedScheduleDefinitions(ctx); err != nil {
		return fmt.Errorf("seed schedule definitions: %w", err)
	} else {
		log.Printf("🌱 reference seed: schedule definitions (%d rows)", n)
	}

	if _, err := s.seedCountryProfiles(ctx); err != nil {
		return fmt.Errorf("seed country profiles: %w", err)
	} // logs its own inserted/present breakdown (seed-once)

	if _, err := s.seedBankCatalog(ctx); err != nil {
		return fmt.Errorf("seed bank catalog: %w", err)
	} // logs its own inserted/present breakdown (seed-once)

	if n, err := s.seedWorkflowDefinitions(ctx); err != nil {
		return fmt.Errorf("seed workflow definitions: %w", err)
	} else {
		log.Printf("🌱 reference seed: workflow definitions (%d rows)", n)
	}

	// Role catalog FK-depends on plans (plan_type → plans.code); plans seeded above.
	if _, err := s.seedRoleCatalog(ctx); err != nil {
		return fmt.Errorf("seed role catalog: %w", err)
	} // logs its own inserted/present breakdown (seed-once)

	// System tenant FK-depends on the global permission catalog (role_permissions
	// reference global permission slugs) — seeded above. Must precede document
	// templates (their system-tenant rows reference the system org).
	if _, err := s.seedSystemTenant(ctx); err != nil {
		return fmt.Errorf("seed system tenant: %w", err)
	} else {
		log.Println("🌱 reference seed: system tenant (org + users + roles + grants, seed-once)")
	}

	// Document templates: system-scoped rows reference the system org — seed after it.
	if _, err := s.seedDocumentTemplates(ctx); err != nil {
		return fmt.Errorf("seed document templates: %w", err)
	} // logs its own inserted/present breakdown (seed-once)

	log.Println("✅ Reference data seeding completed")
	return nil
}
