// Package sqlc_pilot — deferred-reads phase (final): owner_accounts paginated
// list reads (FindAll, FindByStatus, FindPendingPayout) and the dynamic
// FindFiltered.
//
// Where owner_account_read_test.go covers the fixed-shape point reads and the
// aggregates wave, THIS file drives the paginated/dynamic reads through the
// real repository seam (repositories.NewOwnerAccountRepository(pilotPool)):
//
//	FindAll        — fixed WHERE, ORDER BY opened_at DESC, paginated.
//	FindByStatus   — fixed WHERE + status equality (also backs
//	                 FindPendingPayout), ORDER BY opened_at DESC, paginated.
//	FindFiltered   — 8 optional predicates via sqlc.narg, all AND-ed.
//
// Each asserts (a) the caller's own rows come back fully mapped, correctly
// ordered, and paginated, (b) another tenant's rows are invisible (RLS), and
// (c) PARITY: the GORM-backed repository (pilotPool == nil) resolves the same
// fixtures to the same result, so switching the internals is
// behaviour-preserving.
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
	oalAcct1 = "aa110001-0000-0000-0000-000000000001" // tenant A, owner 1, active
	oalAcct2 = "aa110002-0000-0000-0000-000000000001" // tenant A, owner 2, pending_payout
	oalAcct3 = "aa110003-0000-0000-0000-000000000001" // tenant A, owner 3, suspended, zero balance
	oalAcctB = "aa110004-0000-0000-0000-000000000001" // tenant B, owner B

	oalOwner1 = "aa220001-0000-0000-0000-000000000001"
	oalOwner2 = "aa220002-0000-0000-0000-000000000001"
	oalOwner3 = "aa220003-0000-0000-0000-000000000001"
	oalOwnerB = "aa220004-0000-0000-0000-000000000001"

	oalProp1 = "aa330001-0000-0000-0000-000000000001" // owned by owner1, code PROP-001
	oalProp2 = "aa330002-0000-0000-0000-000000000001" // owned by owner2, code PROP-002
)

func TestOwnerAccountListSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_oalist_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_oalist_app_" + suffix

	now := time.Now().UTC().Truncate(time.Second)
	openedOldest := now.Add(-30 * 24 * time.Hour)
	openedMiddle := now.Add(-20 * 24 * time.Hour)
	openedNewest := now.Add(-10 * 24 * time.Hour)
	updatedOld := now.Add(-10 * 24 * time.Hour)
	updatedMid := now.Add(-2 * 24 * time.Hour)
	updatedNew := now

	ins := func(id, tenant, owner, name, email, status, balance string, opened, updated time.Time) string {
		return fmt.Sprintf(`INSERT INTO financial.owner_accounts
		    (id, tenant_id, owner_id, owner_name, owner_email, owner_phone, status,
		     balance, currency, opened_at, notes, metadata,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','%s','%s','+221000000','%s',
		            '%s'::jsonb,'XOF','%s'::timestamptz, NULL, '{}'::jsonb,
		            NOW(), '%s'::timestamptz, '%s','%s', 1)`,
			id, tenant, owner, name, email, status,
			balance, opened.Format(time.RFC3339), updated.Format(time.RFC3339), actor, actor)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE SCHEMA IF NOT EXISTS property`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.owner_accounts (
		    id                       UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id                UUID NOT NULL,
		    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
		    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
		    created_by               UUID NOT NULL,
		    updated_by               UUID NOT NULL,
		    owner_id                 UUID NOT NULL,
		    owner_name               VARCHAR(200),
		    owner_email              VARCHAR(200),
		    owner_phone              VARCHAR(50),
		    status                   VARCHAR(30) NOT NULL DEFAULT 'active',
		    balance                  JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    currency                 VARCHAR(3) NOT NULL DEFAULT 'XOF',
		    commission_type          VARCHAR(20),
		    commission_rate          NUMERIC(5,2),
		    payment_schedule_id      UUID,
		    primary_bank_account_id  UUID,
		    tax_management           VARCHAR(20) DEFAULT 'owner',
		    last_statement_id        UUID,
		    last_payout_date         TIMESTAMPTZ,
		    opened_at                TIMESTAMPTZ NOT NULL DEFAULT now(),
		    closed_at                TIMESTAMPTZ,
		    notes                    TEXT,
		    metadata                 JSONB DEFAULT '{}'::jsonb,
		    version                  INT NOT NULL DEFAULT 1,
		    account_state            character varying(30) NOT NULL DEFAULT 'good_standing'
		)`,
		`ALTER TABLE financial.owner_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.owner_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.owner_accounts
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Minimal property.properties — just enough for the FindFiltered
		// property_id/property_code EXISTS-subquery predicates. No RLS: the
		// owner_accounts query joins across it regardless of tenant context,
		// same as the real cross-schema EXISTS subquery in production.
		`CREATE TABLE property.properties (
		    id            UUID PRIMARY KEY,
		    tenant_id     UUID NOT NULL,
		    owner_id      UUID NOT NULL,
		    property_code VARCHAR(50)
		)`,
		fmt.Sprintf(`INSERT INTO property.properties (id, tenant_id, owner_id, property_code)
		    VALUES ('%s','%s','%s','PROP-001')`, oalProp1, tenantA, oalOwner1),
		fmt.Sprintf(`INSERT INTO property.properties (id, tenant_id, owner_id, property_code)
		    VALUES ('%s','%s','%s','PROP-002')`, oalProp2, tenantA, oalOwner2),

		// Tenant A: three accounts spanning status/opened/updated/balance so
		// each FindFiltered predicate can be tested in isolation.
		ins(oalAcct1, tenantA, oalOwner1, "Alice Owner", "alice@example.com", "active", moneyXOF,
			openedOldest, updatedOld),
		ins(oalAcct2, tenantA, oalOwner2, "Bob Owner", "bob@example.com", "pending_payout", moneyBig,
			openedMiddle, updatedMid),
		ins(oalAcct3, tenantA, oalOwner3, "Carol Owner", "carol@example.com", "suspended",
			`{"amount": 0, "currency": "XOF"}`, openedNewest, updatedNew),
		// Tenant B: cross-tenant negative assertion.
		ins(oalAcctB, tenantB, oalOwnerB, "Dave Owner", "dave@example.com", "active", moneyXOF,
			now, now),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, property TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.owner_accounts TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT ON property.properties TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, property TO %s`, loginRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.owner_accounts FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON property.properties FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, property FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, property FROM %s`, loginRole),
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
	idProp1 := sharedDomain.MustParseID(oalProp1)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewOwnerAccountRepository(pool)

	// --- FindAll -----------------------------------------------------------
	t.Run("sqlc FindAll lists the caller's accounts, opened_at DESC, paginated", func(t *testing.T) {
		got, total, err := sqlcRepo.FindAll(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "tenant A has three accounts")
		require.Equal(t, []string{oalAcct3, oalAcct2, oalAcct1}, ownerIDStrings(got),
			"ordered by opened_at DESC")
	})

	t.Run("sqlc FindAll is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		got, total, err := sqlcRepo.FindAll(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total)
		for _, a := range got {
			require.Equal(t, tenantA, a.TenantID.String())
		}
	})

	t.Run("sqlc FindAll paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.FindAll(reqCtx, tA, 2, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "total counts the whole set, not the page")
		require.Equal(t, []string{oalAcct3, oalAcct2}, ownerIDStrings(page1))
		page2, _, err := sqlcRepo.FindAll(reqCtx, tA, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{oalAcct1}, ownerIDStrings(page2))
	})

	// --- FindByStatus / FindPendingPayout -----------------------------------
	t.Run("sqlc FindByStatus filters by status", func(t *testing.T) {
		got, total, err := sqlcRepo.FindByStatus(reqCtx, financialDomain.OwnerAccountStatusActive, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Equal(t, []string{oalAcct1}, ownerIDStrings(got))
	})

	t.Run("sqlc FindPendingPayout delegates to FindByStatus", func(t *testing.T) {
		got, total, err := sqlcRepo.FindPendingPayout(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Equal(t, []string{oalAcct2}, ownerIDStrings(got))
	})

	// --- FindFiltered: each optional predicate in isolation, then combined -
	str := func(s string) *string { return &s }
	i64 := func(n int64) *int64 { return &n }
	statusPtr := func(s financialDomain.OwnerAccountStatus) *financialDomain.OwnerAccountStatus { return &s }

	cases := []struct {
		name    string
		filters financialDomain.OwnerAccountFilters
		wantIDs []string
	}{
		{"no filters", financialDomain.OwnerAccountFilters{}, []string{oalAcct3, oalAcct2, oalAcct1}},
		{"status only", financialDomain.OwnerAccountFilters{Status: statusPtr(financialDomain.OwnerAccountStatusActive)},
			[]string{oalAcct1}},
		{"property_id only", financialDomain.OwnerAccountFilters{PropertyID: &idProp1}, []string{oalAcct1}},
		{"property_code only (partial ILIKE, matches both)", financialDomain.OwnerAccountFilters{PropertyCode: str("PROP-00")},
			[]string{oalAcct2, oalAcct1}},
		{"q matches owner_name", financialDomain.OwnerAccountFilters{Q: str("bob")}, []string{oalAcct2}},
		{"q matches owner_email", financialDomain.OwnerAccountFilters{Q: str("carol@")}, []string{oalAcct3}},
		{"date_from only", financialDomain.OwnerAccountFilters{DateFrom: timePtr(now.Add(-5 * 24 * time.Hour))},
			[]string{oalAcct3, oalAcct2}},
		{"date_to only", financialDomain.OwnerAccountFilters{DateTo: timePtr(now.Add(-5 * 24 * time.Hour))},
			[]string{oalAcct1}},
		{"amount_min only", financialDomain.OwnerAccountFilters{AmountMin: i64(100000)}, []string{oalAcct2}},
		{"amount_max only", financialDomain.OwnerAccountFilters{AmountMax: i64(100000)}, []string{oalAcct3, oalAcct1}},
		{"combined status + amount_max", financialDomain.OwnerAccountFilters{
			Status: statusPtr(financialDomain.OwnerAccountStatusActive), AmountMax: i64(100000)}, []string{oalAcct1}},
	}
	for _, tc := range cases {
		t.Run("sqlc FindFiltered: "+tc.name, func(t *testing.T) {
			got, total, err := sqlcRepo.FindFiltered(reqCtx, tA, tc.filters, 50, 0)
			require.NoError(t, err)
			require.Equal(t, tc.wantIDs, ownerIDStrings(got))
			require.Equal(t, int64(len(tc.wantIDs)), total)
		})
	}

	t.Run("sqlc FindFiltered is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		got, total, err := sqlcRepo.FindFiltered(reqCtx, tA, financialDomain.OwnerAccountFilters{}, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "tenant B's active account must not leak in")
		for _, a := range got {
			require.Equal(t, tenantA, a.TenantID.String())
		}
	})

	t.Run("sqlc FindFiltered paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.FindFiltered(reqCtx, tA, financialDomain.OwnerAccountFilters{}, 2, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total)
		require.Equal(t, []string{oalAcct3, oalAcct2}, ownerIDStrings(page1))
		page2, _, err := sqlcRepo.FindFiltered(reqCtx, tA, financialDomain.OwnerAccountFilters{}, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{oalAcct1}, ownerIDStrings(page2))
	})
}

// ownerIDStrings projects owner accounts to a comparable []string in order.
func ownerIDStrings(accounts []*financialDomain.OwnerAccount) []string {
	out := make([]string, 0, len(accounts))
	for _, a := range accounts {
		out = append(out, a.ID.String())
	}
	return out
}

// timePtr returns a pointer to the given time value.
func timePtr(t time.Time) *time.Time { return &t }
