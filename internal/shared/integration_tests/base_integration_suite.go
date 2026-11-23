package integration_tests

// BaseIntegrationTestSuite is a thin, GORM-free adapter over the shared migrate-once
// Testbed (see testbed.go). It preserves the long-standing API — SetupSuite /
// SetupTest / TearDownSuite, SetupTestDatabase(ctx) -> *TestDBContainer, and the
// container's Terminate/Teardown/Cleanup/Migrate helpers — but each "container" is
// now a fast, already-migrated clone of the shared template rather than a
// per-suite throwaway postgres container that the consumer migrates itself.
//
// Why this shape: dozens of existing testify suites + standalone tests call
// SetupTestDatabase(ctx) directly (no *testing.T) and tear down explicitly, so the
// clone lifecycle is owned by the returned *TestDBContainer (Terminate / Teardown),
// not by t.Cleanup. The underlying Testbed is created lazily on first use (sync.Once)
// so mixed unit+integration packages don't start a container during `-short` runs,
// and in `make test-integration` (shared mode) it attaches to the suite-wide
// container instead of starting its own.

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"

	"maagi/internal/shared/domain"
)

// BaseIntegrationTestSuite provides common test-database setup for all modules.
type BaseIntegrationTestSuite struct {
	TestDB   *TestDBContainer
	TenantID domain.ID
	UserID   domain.ID
	Ctx      context.Context

	// Shared test IDs for consistent testing across all test methods
	SharedOwnerID  domain.ID
	SharedAgentID  domain.ID
	SharedViewerID domain.ID
}

// TestDBContainer holds a per-test clone of the migrated template: a database/sql
// handle, its DSN (for opening a pgx pool), and a Container whose Terminate drops
// the clone (the shared testbed container itself is NOT terminated here).
type TestDBContainer struct {
	Container cloneContainer
	SQL       *sql.DB
	DSN       string
}

// cloneContainer preserves the `testDB.Container.Terminate(ctx)` cleanup shape used
// by existing tests. Terminate drops this clone database (idempotent); it never
// touches the shared testbed container.
type cloneContainer struct {
	drop func()
}

func (c cloneContainer) Terminate(_ context.Context) error {
	if c.drop != nil {
		c.drop()
	}
	return nil
}

// sharedTestbed is the lazily-created, package-global migrate-once harness. It is
// intentionally never Close()d: in shared mode (make test-integration) the make
// target owns + reaps the container; in owned mode (direct `go test ./pkg`) the
// container is reaped by label after the run. Lazy init means `-short` unit runs in
// mixed packages never start a container.
var (
	sharedTestbed     *Testbed
	sharedTestbedErr  error
	sharedTestbedOnce sync.Once
)

func getSharedTestbed() (*Testbed, error) {
	sharedTestbedOnce.Do(func() {
		sharedTestbed, sharedTestbedErr = NewTestbed(context.Background())
	})
	return sharedTestbed, sharedTestbedErr
}

// SetupTestDatabase returns a fresh, already-migrated clone of the shared template.
// The ctx arg is retained for API compatibility; clone creation uses its own ctx.
func SetupTestDatabase(_ context.Context) (*TestDBContainer, error) {
	tb, err := getSharedTestbed()
	if err != nil {
		return nil, fmt.Errorf("failed to init shared testbed: %w", err)
	}
	sqlDB, dsn, drop, err := tb.NewMigratedCloneDB()
	if err != nil {
		return nil, err
	}
	return &TestDBContainer{
		Container: cloneContainer{drop: drop},
		SQL:       sqlDB,
		DSN:       dsn,
	}, nil
}

// SetupBareTestDatabase returns a fresh EMPTY clone (no migrations) for tests that
// provision only the minimal schema they exercise (e.g. the RLS-policy tests that
// CREATE their own tables). Teardown is via the returned container / Teardown.
func SetupBareTestDatabase(_ context.Context) (*TestDBContainer, error) {
	tb, err := getSharedTestbed()
	if err != nil {
		return nil, fmt.Errorf("failed to init shared testbed: %w", err)
	}
	sqlDB, dsn, drop, err := tb.NewBareCloneDB()
	if err != nil {
		return nil, err
	}
	return &TestDBContainer{
		Container: cloneContainer{drop: drop},
		SQL:       sqlDB,
		DSN:       dsn,
	}, nil
}

// SetupSuite sets up the integration test suite against a migrated clone.
func (suite *BaseIntegrationTestSuite) SetupSuite(t *testing.T, schemaName string) {
	suite.Ctx = context.Background()

	testDB, err := SetupTestDatabase(suite.Ctx)
	if err != nil {
		t.Fatalf("Failed to setup test database: %v", err)
	}
	suite.TestDB = testDB

	// The clone is already fully migrated (goose), so the schema exists; this is a
	// harmless belt-and-braces ensure for suites that pass a custom schema name.
	if err := suite.CreateSchema(schemaName); err != nil {
		t.Fatalf("Failed to ensure schema %s: %v", schemaName, err)
	}

	suite.TenantID = domain.NewID()
	suite.UserID = domain.NewID()
	suite.SharedOwnerID = domain.NewID()
	suite.SharedAgentID = domain.NewID()
	suite.SharedViewerID = domain.NewID()
}

// CreateSchema ensures the module-specific schema exists (idempotent).
func (suite *BaseIntegrationTestSuite) CreateSchema(schemaName string) error {
	if schemaName == "" {
		return nil
	}
	_, err := suite.TestDB.SQL.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schemaName))
	return err
}

// TearDownSuite drops the suite's clone database.
func (suite *BaseIntegrationTestSuite) TearDownSuite(t *testing.T) {
	if suite.TestDB != nil {
		if err := suite.TestDB.TeardownTestDatabase(suite.Ctx); err != nil {
			t.Logf("Failed to teardown test database: %v", err)
		}
	}
}

// SetupTest truncates the listed tables before each test for a clean state.
func (suite *BaseIntegrationTestSuite) SetupTest(_ *testing.T, tablesToClean []string) {
	for _, table := range tablesToClean {
		if _, err := suite.TestDB.SQL.Exec(fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", table)); err != nil {
			// Ignore error if table doesn't exist.
			continue
		}
	}
}

// TeardownTestDatabase drops the clone database (closing its pool first). It does
// NOT terminate the shared testbed container.
func (tc *TestDBContainer) TeardownTestDatabase(_ context.Context) error {
	tc.Container.Terminate(context.Background())
	return nil
}

// CleanupTestDatabase truncates the listed tables (schema-qualified) for a clean state.
func (tc *TestDBContainer) CleanupTestDatabase(schemaName string, tables []string) error {
	for _, table := range tables {
		fullTableName := fmt.Sprintf("%s.%s", schemaName, table)
		if _, err := tc.SQL.Exec(fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", fullTableName)); err != nil {
			// Ignore error if table doesn't exist.
			continue
		}
	}
	return nil
}

// SeedTenantOrg inserts a minimal tenant.organizations row so that FKs referencing
// tenant_id (fk_*_tenant, etc.) resolve. Idempotent. The clone has the real
// (FK-enforcing) prod schema, so tests must seed valid parents rather than drop the
// constraints — that is the whole point of running against the migrated clone.
// Standalone (takes *sql.DB) so suites that don't embed BaseIntegrationTestSuite can call it.
func SeedTenantOrg(t *testing.T, db *sql.DB, id domain.ID) {
	t.Helper()
	s := id.String()
	_, err := db.Exec(`
		INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		VALUES ($1, $1, $2, $3, 'independent_agency', 'active',
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $1, $1, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING`,
		s, "Org "+s, "org-"+s)
	if err != nil {
		t.Fatalf("SeedTenantOrg(%s): %v", s, err)
	}
}

// SeedUser inserts a minimal identity.users row so that FKs referencing a
// user id (created_by/listed_by/user_id, etc.) resolve. Idempotent. Seed the owning
// tenant org first (SeedTenantOrg) if the users table FK-references it. Standalone.
func SeedUser(t *testing.T, db *sql.DB, userID, tenantID domain.ID) {
	t.Helper()
	uid := userID.String()
	_, err := db.Exec(`
		INSERT INTO identity.users (id, tenant_id, email, password_hash, status)
		VALUES ($1, $2, $3, 'x', 'active')
		ON CONFLICT (id) DO NOTHING`,
		uid, tenantID.String(), "seed-"+uid+"@test.local")
	if err != nil {
		t.Fatalf("SeedUser(%s): %v", uid, err)
	}
}

// SeedTenantOrg / SeedUser methods delegate to the standalone funcs for suites that
// embed BaseIntegrationTestSuite (so existing suite.SeedTenantOrg(...) call sites work).
func (suite *BaseIntegrationTestSuite) SeedTenantOrg(t *testing.T, id domain.ID) {
	SeedTenantOrg(t, suite.TestDB.SQL, id)
}

func (suite *BaseIntegrationTestSuite) SeedUser(t *testing.T, userID, tenantID domain.ID) {
	SeedUser(t, suite.TestDB.SQL, userID, tenantID)
}

// SeedRenter inserts a minimal rental.renters row so FKs referencing a renter id
// resolve. Idempotent. Standalone (takes *sql.DB) so suites that don't embed
// BaseIntegrationTestSuite (e.g. rental's own IntegrationTestSuite) can call it.
func SeedRenter(t *testing.T, db *sql.DB, renterID, tenantID domain.ID) {
	t.Helper()
	rid := renterID.String()
	_, err := db.Exec(`
		INSERT INTO rental.renters (id, tenant_id, email, phone, created_by)
		VALUES ($1, $2, $3, '+221770000000', $2)
		ON CONFLICT (id) DO NOTHING`,
		rid, tenantID.String(), "renter-"+rid+"@test.local")
	if err != nil {
		t.Fatalf("SeedRenter(%s): %v", rid, err)
	}
}

// SeedLease inserts a minimal rental.leases row so FKs referencing a lease id
// (rent_payments, lease_party_events, lease_amendments, lease_transfers, etc.)
// resolve. Idempotent. renter_id/unit_id/engagement_id are left NULL (all nullable).
// Standalone (takes *sql.DB) for suites that don't embed BaseIntegrationTestSuite.
func SeedLease(t *testing.T, db *sql.DB, leaseID, tenantID domain.ID) {
	t.Helper()
	lid := leaseID.String()
	_, err := db.Exec(`
		INSERT INTO rental.leases
			(id, tenant_id, lease_number, property_id, lease_type, start_date, end_date,
			 created_by, monthly_rent, security_deposit)
		VALUES ($1, $2, $3, gen_random_uuid(), 'residential', CURRENT_DATE, CURRENT_DATE + 365,
			 $2, '{"amount":100000,"currency":"XOF"}'::jsonb, '{"amount":100000,"currency":"XOF"}'::jsonb)
		ON CONFLICT (id) DO NOTHING`,
		lid, tenantID.String(), "SEED-"+lid[:8])
	if err != nil {
		t.Fatalf("SeedLease(%s): %v", lid, err)
	}
}

// SeedRentPayment inserts a minimal rental.rent_payments row so FKs referencing a
// rent_payment id (rent_payment_events.rent_payment_id) resolve. The caller must
// SeedLease(leaseID) first (rent_payments.lease_id FK). Idempotent. Standalone.
func SeedRentPayment(t *testing.T, db *sql.DB, paymentID, leaseID, tenantID domain.ID) {
	t.Helper()
	pid := paymentID.String()
	_, err := db.Exec(`
		INSERT INTO rental.rent_payments (id, lease_id, tenant_id, due_date, created_by, updated_by)
		VALUES ($1, $2, $3, CURRENT_DATE, $3, $3)
		ON CONFLICT (id) DO NOTHING`,
		pid, leaseID.String(), tenantID.String())
	if err != nil {
		t.Fatalf("SeedRentPayment(%s): %v", pid, err)
	}
}

// MigrateTestDatabase is retained for API compatibility. The clone is already fully
// goose-migrated, so this only ensures the schema exists; the models argument (the
// former GORM AutoMigrate target) is ignored.
func (tc *TestDBContainer) MigrateTestDatabase(schemaName string, _ ...interface{}) error {
	if _, err := tc.SQL.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schemaName)); err != nil {
		return fmt.Errorf("failed to ensure schema %s: %w", schemaName, err)
	}
	return nil
}
