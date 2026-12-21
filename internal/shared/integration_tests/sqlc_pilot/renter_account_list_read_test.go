// Package sqlc_pilot — deferred-reads phase (final): renter_accounts
// paginated list reads (FindAll, FindByStatus, FindByProperty, FindInArrears,
// FindAwaitingRefund, FindOverdueRefunds) and the dynamic FindFiltered.
//
// Where renter_account_read_test.go covers the fixed-shape point reads and
// the aggregates wave, THIS file drives the paginated/dynamic reads through
// the real repository seam (repositories.NewRenterAccountRepository(pilotPool)).
// Each asserts (a) the caller's own rows come back fully mapped, correctly
// ordered, and paginated, and (b) another tenant's rows are invisible (RLS).
package sqlc_pilot

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

const (
	ralAcct1 = "bb110001-0000-0000-0000-000000000001" // tenant A, renter 1, current
	ralAcct2 = "bb110002-0000-0000-0000-000000000001" // tenant A, renter 2, in_arrears
	ralAcct3 = "bb110003-0000-0000-0000-000000000001" // tenant A, renter 3, awaiting_refund, overdue
	ralAcct4 = "bb110004-0000-0000-0000-000000000001" // tenant A, renter 4, awaiting_refund, NOT overdue
	ralAcctB = "bb110005-0000-0000-0000-000000000001" // tenant B, renter B

	ralRenter1 = "bb220001-0000-0000-0000-000000000001"
	ralRenter2 = "bb220002-0000-0000-0000-000000000001"
	ralRenter3 = "bb220003-0000-0000-0000-000000000001"
	ralRenter4 = "bb220004-0000-0000-0000-000000000001"
	ralRenterB = "bb220005-0000-0000-0000-000000000001"

	ralLease1 = "bb330001-0000-0000-0000-000000000001"
	ralLease2 = "bb330002-0000-0000-0000-000000000001"
	ralLease3 = "bb330003-0000-0000-0000-000000000001"
	ralLease4 = "bb330004-0000-0000-0000-000000000001"
	ralLeaseB = "bb330005-0000-0000-0000-000000000001"

	ralOwner = "bb440001-0000-0000-0000-000000000001"

	ralPropA = "bb550001-0000-0000-0000-000000000001" // code PROP-A, on account 1
	ralPropB = "bb550002-0000-0000-0000-000000000001" // code PROP-B, on account 2

	ralDeposit = `{"amount": 0, "currency": "XOF"}`
)

func TestRenterAccountListSQLCReadIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := setupBarePilotDB(t, ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err, "failed to get *sql.DB from gorm")

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	loginRole := "sqlc_ralist_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_ralist_app_" + suffix

	now := time.Now().UTC().Truncate(time.Second)
	openedOldest := now.Add(-40 * 24 * time.Hour)
	opened2nd := now.Add(-30 * 24 * time.Hour)
	opened3rd := now.Add(-20 * 24 * time.Hour)
	openedNewest := now.Add(-10 * 24 * time.Hour)
	updatedOld := now.Add(-10 * 24 * time.Hour)
	updatedNew := now

	ins := func(id, tenant, renter, name, email, lease, property, owner, status,
		balance, settlementDue string, opened, updated time.Time) string {
		settleVal := "NULL"
		if settlementDue != "" {
			settleVal = "'" + settlementDue + "'::timestamptz"
		}
		return fmt.Sprintf(`INSERT INTO financial.renter_accounts
		    (id, tenant_id, renter_id, renter_name, renter_email, renter_phone,
		     lease_id, property_id, owner_id, status, billing_mode,
		     balance, currency, security_deposit_held, settlement_due_date,
		     opened_at, metadata, created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','%s','%s','+221222222',
		            '%s','%s','%s','%s','schedule',
		            '%s'::jsonb,'XOF','%s'::jsonb, %s,
		            '%s'::timestamptz, '{}'::jsonb, NOW(), '%s'::timestamptz, '%s','%s', 1)`,
			id, tenant, renter, name, email,
			lease, property, owner, status,
			balance, ralDeposit, settleVal,
			opened.Format(time.RFC3339), updated.Format(time.RFC3339), actor, actor)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE SCHEMA IF NOT EXISTS property`,
		`CREATE SCHEMA IF NOT EXISTS rental`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.renter_accounts (
		    id                       UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id                UUID NOT NULL,
		    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
		    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
		    created_by               UUID NOT NULL,
		    updated_by               UUID NOT NULL,
		    renter_id                UUID NOT NULL,
		    renter_name              VARCHAR(200),
		    renter_email             VARCHAR(200),
		    renter_phone             VARCHAR(50),
		    lease_id                 UUID NOT NULL,
		    property_id              UUID NOT NULL,
		    unit_id                  UUID,
		    owner_id                 UUID NOT NULL,
		    status                   VARCHAR(30) NOT NULL DEFAULT 'current',
		    balance                  JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    currency                 VARCHAR(3) NOT NULL DEFAULT 'XOF',
		    security_deposit_held    JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    settlement_due_date      TIMESTAMPTZ,
		    settlement_invoice_id    UUID,
		    opened_at                TIMESTAMPTZ NOT NULL DEFAULT now(),
		    closed_at                TIMESTAMPTZ,
		    notes                    TEXT,
		    metadata                 JSONB DEFAULT '{}'::jsonb,
		    version                  INT NOT NULL DEFAULT 1,
		    engagement_id            UUID,
		    billing_mode             VARCHAR(20) NOT NULL DEFAULT 'schedule'
		)`,
		`ALTER TABLE financial.renter_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.renter_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.renter_accounts
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Minimal property.properties / rental.renters — just enough for the
		// FindFiltered property_code/renter_code LEFT JOIN predicates. No RLS:
		// the renter_accounts query joins across them regardless of tenant
		// context, same as the real cross-schema joins in production.
		`CREATE TABLE property.properties (
		    id            UUID PRIMARY KEY,
		    tenant_id     UUID NOT NULL,
		    owner_id      UUID NOT NULL,
		    property_code VARCHAR(50)
		)`,
		`CREATE TABLE rental.renters (
		    id          UUID PRIMARY KEY,
		    tenant_id   UUID NOT NULL,
		    renter_code VARCHAR(50)
		)`,
		fmt.Sprintf(`INSERT INTO property.properties (id, tenant_id, owner_id, property_code)
		    VALUES ('%s','%s','%s','PROP-A')`, ralPropA, tenantA, ralOwner),
		fmt.Sprintf(`INSERT INTO property.properties (id, tenant_id, owner_id, property_code)
		    VALUES ('%s','%s','%s','PROP-B')`, ralPropB, tenantA, ralOwner),
		fmt.Sprintf(`INSERT INTO rental.renters (id, tenant_id, renter_code) VALUES ('%s','%s','RNT-001')`,
			ralRenter1, tenantA),
		fmt.Sprintf(`INSERT INTO rental.renters (id, tenant_id, renter_code) VALUES ('%s','%s','RNT-002')`,
			ralRenter2, tenantA),

		// Tenant A: four accounts spanning status/property/settlement-due/
		// opened/updated/balance so each FindFiltered predicate and each
		// FindByStatus-derived method (FindInArrears, FindAwaitingRefund,
		// FindOverdueRefunds) can be tested in isolation.
		ins(ralAcct1, tenantA, ralRenter1, "Alice Renter", "alice@example.com", ralLease1, ralPropA, ralOwner,
			"current", moneyXOF, "", openedOldest, updatedOld),
		ins(ralAcct2, tenantA, ralRenter2, "Bob Renter", "bob@example.com", ralLease2, ralPropB, ralOwner,
			"in_arrears", moneyBig, "", opened2nd, updatedNew),
		ins(ralAcct3, tenantA, ralRenter3, "Carol Renter", "carol@example.com", ralLease3, ralPropA, ralOwner,
			"awaiting_refund", moneyXOF, now.Add(-5*24*time.Hour).Format(time.RFC3339), opened3rd, updatedNew),
		ins(ralAcct4, tenantA, ralRenter4, "Dave Renter", "dave@example.com", ralLease4, ralPropB, ralOwner,
			"awaiting_refund", moneyXOF, now.Add(20*24*time.Hour).Format(time.RFC3339), openedNewest, updatedNew),
		// Tenant B: cross-tenant negative assertion.
		ins(ralAcctB, tenantB, ralRenterB, "Eve Renter", "eve@example.com", ralLeaseB, ralPropA, ralOwner,
			"current", moneyXOF, "", now, now),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, property, rental TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.renter_accounts TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT ON property.properties, rental.renters TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, property, rental TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	setup = append(setup, partyTitleTables(execRole)...)
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.160q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.renter_accounts FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON property.properties, rental.renters FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, property, rental FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, property, rental FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			partyTitleTablesTeardown(execRole)[0],
			partyTitleTablesTeardown(execRole)[1],
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, execRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole(execRole)
	defer database.SetExecutionRole(prevRole)

	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	pool, err := database.NewPilotPgxPool(ctx, loginDSN)
	require.NoError(t, err, "failed to open pilot pgx pool")
	defer pool.Close()

	tA := sharedDomain.MustParseID(tenantA)
	idPropA := sharedDomain.MustParseID(ralPropA)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewRenterAccountRepository(pool)

	// --- FindAll -----------------------------------------------------------
	t.Run("sqlc FindAll lists the caller's accounts, opened_at DESC, paginated", func(t *testing.T) {
		got, total, err := sqlcRepo.FindAll(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(4), total, "tenant A has four accounts")
		require.Equal(t, []string{ralAcct4, ralAcct3, ralAcct2, ralAcct1}, renterIDStrings(got),
			"ordered by opened_at DESC")
	})

	t.Run("sqlc FindAll is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		got, total, err := sqlcRepo.FindAll(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(4), total)
		for _, a := range got {
			require.Equal(t, tenantA, a.TenantID.String())
		}
	})

	t.Run("sqlc FindAll paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.FindAll(reqCtx, tA, 2, 0)
		require.NoError(t, err)
		require.Equal(t, int64(4), total)
		require.Equal(t, []string{ralAcct4, ralAcct3}, renterIDStrings(page1))
		page2, _, err := sqlcRepo.FindAll(reqCtx, tA, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{ralAcct2, ralAcct1}, renterIDStrings(page2))
	})

	// --- FindByStatus / FindInArrears / FindAwaitingRefund ------------------
	t.Run("sqlc FindByStatus filters by status", func(t *testing.T) {
		got, total, err := sqlcRepo.FindByStatus(reqCtx, financialDomain.RenterAccountStatusCurrent, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Equal(t, []string{ralAcct1}, renterIDStrings(got))
	})

	t.Run("sqlc FindInArrears delegates to FindByStatus", func(t *testing.T) {
		got, total, err := sqlcRepo.FindInArrears(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Equal(t, []string{ralAcct2}, renterIDStrings(got))
	})

	t.Run("sqlc FindAwaitingRefund delegates to FindByStatus", func(t *testing.T) {
		got, total, err := sqlcRepo.FindAwaitingRefund(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total, "accounts 3 and 4 are both awaiting_refund")
		require.ElementsMatch(t, []string{ralAcct3, ralAcct4}, renterIDStrings(got))
	})

	// --- FindByProperty ------------------------------------------------------
	t.Run("sqlc FindByProperty filters by property_id", func(t *testing.T) {
		got, total, err := sqlcRepo.FindByProperty(reqCtx, idPropA, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total, "accounts 1 and 3 are on property A")
		require.ElementsMatch(t, []string{ralAcct1, ralAcct3}, renterIDStrings(got))
	})

	// --- FindOverdueRefunds --------------------------------------------------
	t.Run("sqlc FindOverdueRefunds returns only overdue awaiting_refund accounts", func(t *testing.T) {
		got, total, err := sqlcRepo.FindOverdueRefunds(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), total, "only account 3's settlement_due_date is in the past")
		require.Equal(t, []string{ralAcct3}, renterIDStrings(got))
	})

	// --- FindFiltered: each optional predicate in isolation, then combined -
	str := func(s string) *string { return &s }
	i64 := func(n int64) *int64 { return &n }
	statusPtr := func(s financialDomain.RenterAccountStatus) *financialDomain.RenterAccountStatus { return &s }

	cases := []struct {
		name    string
		filters financialDomain.RenterAccountFilters
		wantIDs []string // order-sensitive; use ElementsMatch cases separately when unordered
	}{
		{"no filters", financialDomain.RenterAccountFilters{}, []string{ralAcct4, ralAcct3, ralAcct2, ralAcct1}},
		{"status only", financialDomain.RenterAccountFilters{Status: statusPtr(financialDomain.RenterAccountStatusCurrent)},
			[]string{ralAcct1}},
		{"property_id only", financialDomain.RenterAccountFilters{PropertyID: &idPropA}, []string{ralAcct3, ralAcct1}},
		{"renter_code only", financialDomain.RenterAccountFilters{RenterCode: str("RNT-001")}, []string{ralAcct1}},
		{"q matches renter_name", financialDomain.RenterAccountFilters{Q: str("bob")}, []string{ralAcct2}},
		{"q matches renter_email", financialDomain.RenterAccountFilters{Q: str("carol@")}, []string{ralAcct3}},
		{"date_from only", financialDomain.RenterAccountFilters{DateFrom: timePtr(now.Add(-5 * 24 * time.Hour))},
			[]string{ralAcct4, ralAcct3, ralAcct2}},
		{"date_to only", financialDomain.RenterAccountFilters{DateTo: timePtr(now.Add(-5 * 24 * time.Hour))},
			[]string{ralAcct1}},
		{"amount_min only", financialDomain.RenterAccountFilters{AmountMin: i64(100000)}, []string{ralAcct2}},
		{"combined status + property_code", financialDomain.RenterAccountFilters{
			Status: statusPtr(financialDomain.RenterAccountStatusAwaitingRefund), PropertyCode: str("PROP-B")},
			[]string{ralAcct4}},
	}
	for _, tc := range cases {
		t.Run("sqlc FindFiltered: "+tc.name, func(t *testing.T) {
			got, total, err := sqlcRepo.FindFiltered(reqCtx, tA, tc.filters, 50, 0)
			require.NoError(t, err)
			require.Equal(t, tc.wantIDs, renterIDStrings(got))
			require.Equal(t, int64(len(tc.wantIDs)), total)
		})
	}

	t.Run("sqlc FindFiltered is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		got, total, err := sqlcRepo.FindFiltered(reqCtx, tA, financialDomain.RenterAccountFilters{}, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(4), total, "tenant B's account must not leak in")
		for _, a := range got {
			require.Equal(t, tenantA, a.TenantID.String())
		}
	})

	t.Run("sqlc FindFiltered paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.FindFiltered(reqCtx, tA, financialDomain.RenterAccountFilters{}, 2, 0)
		require.NoError(t, err)
		require.Equal(t, int64(4), total)
		require.Equal(t, []string{ralAcct4, ralAcct3}, renterIDStrings(page1))
		page2, _, err := sqlcRepo.FindFiltered(reqCtx, tA, financialDomain.RenterAccountFilters{}, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{ralAcct2, ralAcct1}, renterIDStrings(page2))
	})
}

// renterIDStrings projects renter accounts to a comparable []string in order.
func renterIDStrings(accounts []*financialDomain.RenterAccount) []string {
	out := make([]string, 0, len(accounts))
	for _, a := range accounts {
		out = append(out, a.ID.String())
	}
	return out
}
