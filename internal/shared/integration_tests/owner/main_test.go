//go:build integration

// Package owner holds testcontainer-backed behavioral suites for the raw-pgx
// owner leaf repositories converted in Phase 1 of the owner GORM-exit:
// property_owner, owner_group, financial-account (bank), and management
// agreement. Each suite clones a freshly Goose-migrated database (real schema,
// not hand-rolled) and runs under SET LOCAL ROLE app_user so RLS on the
// RLS-forced tables (management_agreements, agreement_templates) is genuinely
// enforced. The headline tests are exhaustive round-trips that gate
// schema/mapper completeness — a dropped column or mis-mapped field fails.
package owner

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("owner integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

type fixture struct {
	pool *pgxpool.Pool
	tenA shared.ID
	tenB shared.ID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })
	return &fixture{pool: pool, tenA: shared.NewID(), tenB: shared.NewID()}
}

func ctxFor(tenant shared.ID) context.Context {
	return database.ContextWithTenant(context.Background(), tenant.String())
}

// seedTenant inserts a tenant.organizations row via a direct superuser Exec
// (bypasses RLS — no InTenantTx needed).
func seedTenant(t *testing.T, f *fixture, tenant shared.ID) {
	t.Helper()
	_, err := f.pool.Exec(context.Background(),
		`INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		 VALUES ($1, $1, $2, $3, 'independent_agency', 'active',
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $1, $1, NOW(), NOW())
		 ON CONFLICT (id) DO NOTHING`,
		tenant.UUID(), "Org "+tenant.String(), "org-"+tenant.String())
	require.NoError(t, err)
}

// seedOwner inserts an owner.owners row (parent FK for property_owners,
// owner_financial_accounts, management_agreements, and the group-member
// enrichment join). Optional name/email drive the enrichment assertions.
func seedOwner(t *testing.T, f *fixture, tenant shared.ID, first, last, company, email, ownerType string) shared.ID {
	t.Helper()
	oid := shared.NewID()
	if email == "" {
		email = "owner-" + oid.String() + "@test.local"
	}
	if ownerType == "" {
		ownerType = "individual"
	}
	// tax_management_preference must be one of owner/agency/exempt (the column
	// default 'agency_managed' violates its own check constraint), so set it.
	_, err := f.pool.Exec(context.Background(),
		`INSERT INTO owner.owners
			(id, tenant_id, owner_type, first_name, last_name, company_name, email,
			 tax_management_preference, created_by, version)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,'agency',$1,0)`,
		oid.UUID(), tenant.UUID(), ownerType,
		nullStr(first), nullStr(last), nullStr(company), email)
	require.NoError(t, err)
	return oid
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func ts(s string) time.Time {
	v, _ := time.Parse(time.RFC3339, s)
	return v.UTC().Truncate(time.Microsecond)
}
func tp(s string) *time.Time { v := ts(s); return &v }
func fp(v float64) *float64  { return &v }
func ip(v int) *int          { return &v }
