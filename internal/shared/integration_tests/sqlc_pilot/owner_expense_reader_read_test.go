// Package sqlc_pilot — final deferred-reads phase: OwnerExpenseReader.
//
// Drives the migration through the real seam: repositories.NewOwnerExpenseReader
// (gormDB, pilotPool). Unlike the other four repositories in this phase,
// OwnerExpenseReader had no pre-existing pilotPool/sqlc-reader plumbing at all
// — this is its first sqlc read AND its first parity test. ListByOwnerInPeriod,
// called exactly as the owner-statement aggregator calls it, must:
//
//	(a) return approved/paid expenses attributed to the owner — either directly
//	    (bearer_type='owner' AND bearer_id=ownerID) or via a property the owner
//	    owns (property_id IN owner's properties) — within the closed period;
//	(b) exclude non-approved/paid statuses and rows outside the period;
//	(c) scope strictly to the caller's tenant (RLS spans BOTH financial.expenses
//	    AND property.properties, which share the same app.current_tenant()
//	    policy).
//
// The sqlc path is now the sole implementation — the GORM read fallback (and its
// parity subtest) were removed once the pilot pool became mandatory.
package sqlc_pilot

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	ownerAggregator "maagi/internal/modules/owner/application/services/aggregator"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

const (
	oexpOwnerA1    = "3a110001-0000-0000-0000-000000000001" // tenant A, owner O1
	oexpOwnerA2    = "3a110001-0000-0000-0000-000000000002" // tenant A, owner O2 (no direct/linked expenses)
	oexpPropertyA1 = "3a120001-0000-0000-0000-000000000001" // tenant A, owned by O1

	oexpDirect      = "3a130001-0000-0000-0000-000000000001" // owner-direct, approved, in period
	oexpAdvance     = "3a130001-0000-0000-0000-0000000000a1" // owner A1's advance
	oexpRecovery    = "3a130001-0000-0000-0000-0000000000a2" // its recovery on 2026-01-18 (in period)
	oexpViaProperty = "3a130001-0000-0000-0000-000000000002" // property-linked, paid, in period
	oexpDraft       = "3a130001-0000-0000-0000-000000000003" // owner-direct, draft (excluded by status)
	oexpOutOfPeriod = "3a130001-0000-0000-0000-000000000004" // owner-direct, approved, outside period
	oexpNoPropNoOwn = "3a130001-0000-0000-0000-000000000005" // unrelated bearer, no property link (excluded)

	oexpOwnerB = "3a110002-0000-0000-0000-000000000001" // tenant B owner
	oexpB1     = "3a130002-0000-0000-0000-000000000001" // tenant B, must never leak into tenant A's results
)

func TestOwnerExpenseReaderSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_oexp_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_oexp_app_" + suffix

	ins := func(id, tenant, bearerType, bearerExpr, propExpr, status, incurred string) string {
		return fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount, bearer_type, bearer_id,
		     property_id, vendor_name, status, incurred_date, created_at, created_by, updated_by)
		    VALUES ('%s','%s','maintenance','Test expense','%s'::jsonb,'%s'::jsonb,'%s',%s,
		            %s,'Acme Vendor','%s', DATE '%s', NOW(), '%s','%s')`,
			id, tenant, moneyXOF, moneyXOF, bearerType, bearerExpr, propExpr, status, incurred, actor, actor)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE SCHEMA IF NOT EXISTS property`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,

		`CREATE TABLE financial.expenses (
		    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id      UUID NOT NULL,
		    category       VARCHAR(50) NOT NULL,
		    description    TEXT NOT NULL,
		    amount         JSONB NOT NULL,
		    tax_amount     JSONB,
		    total_amount   JSONB NOT NULL,
		    bearer_type    VARCHAR(20) NOT NULL,
		    bearer_id      UUID,
		    property_id    UUID,
		    vendor_id      UUID,
		    vendor_name    VARCHAR(255),
		    status         VARCHAR(20) NOT NULL DEFAULT 'draft',
		    incurred_date  DATE NOT NULL,
		    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		    created_by     UUID NOT NULL,
		    updated_by     UUID NOT NULL,
		    purpose        VARCHAR(30) NOT NULL DEFAULT 'owner_cost',
		    funded_by      VARCHAR(20),
		    channel        VARCHAR(50),
		    channel_detail VARCHAR(100),
		    recipient_name VARCHAR(255)
		)`,
		`ALTER TABLE financial.expenses ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.expenses FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.expenses
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Minimal owner_advances + owner_advance_recoupments: the read also returns
		// advance recoveries in the period (UNION ALL), taken from the owner's
		// share like a cost.
		`CREATE TABLE financial.owner_advances (
		    id             UUID PRIMARY KEY,
		    tenant_id      UUID NOT NULL,
		    owner_id       UUID NOT NULL,
		    property_id    UUID,
		    reason         TEXT NOT NULL,
		    funding_source VARCHAR(20) NOT NULL DEFAULT 'agency_funds'
		)`,
		`CREATE TABLE financial.owner_advance_recoupments (
		    id          UUID PRIMARY KEY,
		    tenant_id   UUID NOT NULL,
		    advance_id  UUID NOT NULL,
		    amount      JSONB NOT NULL,
		    recouped_at TIMESTAMPTZ NOT NULL
		)`,
		// Minimal financial.transactions: the read also returns agency fees charged
		// to the owner (category agency_fee). Left empty here.
		`CREATE TABLE financial.transactions (
		    id               UUID PRIMARY KEY,
		    tenant_id        UUID NOT NULL,
		    category         VARCHAR(50),
		    client_id        UUID,
		    property_id      UUID,
		    description      TEXT,
		    amount           JSONB,
		    status           VARCHAR(20) NOT NULL DEFAULT 'pending',
		    transaction_date DATE
		)`,
		`ALTER TABLE financial.transactions ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.transactions FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.transactions FOR ALL USING (tenant_id = app.current_tenant())`,
		`ALTER TABLE financial.owner_advances ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.owner_advances FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.owner_advances FOR ALL USING (tenant_id = app.current_tenant())`,
		`ALTER TABLE financial.owner_advance_recoupments ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.owner_advance_recoupments FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.owner_advance_recoupments FOR ALL USING (tenant_id = app.current_tenant())`,

		// Minimal owner accounts and ledger legs — only the columns the statement's tax-reserve branch
		// reads (money set aside for the owner's property tax). No legs are seeded: the branch must add
		// nothing to an owner without a tax reserve.
		`CREATE TABLE financial.owner_accounts (
		    id         UUID PRIMARY KEY,
		    tenant_id  UUID NOT NULL,
		    owner_id   UUID NOT NULL
		)`,
		`CREATE TABLE financial.ledger_entries (
		    id           UUID PRIMARY KEY,
		    tenant_id    UUID NOT NULL,
		    account_id   UUID NOT NULL,
		    account_type VARCHAR(20) NOT NULL,
		    owner_bucket VARCHAR(32),
		    category     VARCHAR(50),
		    description  TEXT,
		    amount       JSONB,
		    property_id  UUID,
		    occurred_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`ALTER TABLE financial.owner_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.owner_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.owner_accounts FOR ALL USING (tenant_id = app.current_tenant())`,
		`ALTER TABLE financial.ledger_entries ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.ledger_entries FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.ledger_entries FOR ALL USING (tenant_id = app.current_tenant())`,

		// Minimal property.properties — only the columns the subquery reads —
		// so the cross-schema join (financial.expenses ⋈ property.properties)
		// can be exercised end to end under the same tenant GUC.
		`CREATE TABLE property.properties (
		    id         UUID PRIMARY KEY,
		    tenant_id  UUID NOT NULL,
		    owner_id   UUID NOT NULL
		)`,
		`ALTER TABLE property.properties ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE property.properties FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON property.properties
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		fmt.Sprintf(`INSERT INTO property.properties (id, tenant_id, owner_id) VALUES ('%s','%s','%s')`,
			oexpPropertyA1, tenantA, oexpOwnerA1),
		fmt.Sprintf(`INSERT INTO financial.owner_advances (id, tenant_id, owner_id, reason, funding_source) VALUES ('%s','%s','%s','Avance pour travaux de la villa','trust')`,
			oexpAdvance, tenantA, oexpOwnerA1),
		fmt.Sprintf(`INSERT INTO financial.owner_advance_recoupments (id, tenant_id, advance_id, amount, recouped_at) VALUES ('%s','%s','%s','{"amount": 30000, "currency": "XOF"}', TIMESTAMPTZ '2026-01-18 10:00:00+00')`,
			oexpRecovery, tenantA, oexpAdvance),

		// Tenant A, owner O1 direct expense — approved, in period (Jan 2026).
		ins(oexpDirect, tenantA, "owner", "'"+oexpOwnerA1+"'", "NULL", "approved", "2026-01-15"),
		// Tenant A, property-linked expense (bearer is 'agency', not the owner) — paid, in period.
		ins(oexpViaProperty, tenantA, "agency", "NULL", "'"+oexpPropertyA1+"'", "paid", "2026-01-20"),
		// Tenant A, owner O1 direct — draft (excluded by status).
		ins(oexpDraft, tenantA, "owner", "'"+oexpOwnerA1+"'", "NULL", "draft", "2026-01-10"),
		// Tenant A, owner O1 direct — approved but outside the period (February).
		ins(oexpOutOfPeriod, tenantA, "owner", "'"+oexpOwnerA1+"'", "NULL", "approved", "2026-02-05"),
		// Tenant A, unrelated bearer + no property link — must never match owner O1 or O2.
		ins(oexpNoPropNoOwn, tenantA, "agency", "NULL", "NULL", "approved", "2026-01-12"),
		// Tenant B — must never leak into tenant A's results (RLS spans both tables).
		ins(oexpB1, tenantB, "owner", "'"+oexpOwnerB+"'", "NULL", "approved", "2026-01-18"),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, property TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.expenses, property.properties, financial.owner_advances, financial.owner_advance_recoupments, financial.transactions, financial.owner_accounts, financial.ledger_entries TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, property TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.120q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.expenses, property.properties, financial.transactions FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, property FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, property FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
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
	tB := sharedDomain.MustParseID(tenantB)
	ownerA1 := sharedDomain.MustParseID(oexpOwnerA1)
	ownerA2 := sharedDomain.MustParseID(oexpOwnerA2)
	ownerB := sharedDomain.MustParseID(oexpOwnerB)

	period, err := ownerAggregator.ParsePeriod("2026-01")
	require.NoError(t, err)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcReader := financialRepos.NewOwnerExpenseReader(pool)

	t.Run("sqlc ListByOwnerInPeriod returns direct + property-linked approved/paid rows in period", func(t *testing.T) {
		rows, err := sqlcReader.ListByOwnerInPeriod(reqCtx, tA, ownerA1, period)
		require.NoError(t, err)
		require.Len(t, rows, 3, "direct (approved) + advance recovery + property-linked (paid); excludes draft/out-of-period/unrelated")
		require.Equal(t, oexpDirect, rows[0].ID.String(), "ORDER BY date ASC → the 15th, the 18th, the 20th")
		require.Equal(t, oexpRecovery, rows[1].ID.String(), "the advance recovery on the 18th sits between them")
		require.Equal(t, "advance_recovery", rows[1].Purpose)
		require.Equal(t, int64(30000), rows[1].TotalAmount)
		require.Equal(t, "Advance recovered — Avance pour travaux de la villa", rows[1].Description)
		rows = []ownerAggregator.FinancialExpenseRow{rows[0], rows[2]}
		require.Equal(t, oexpViaProperty, rows[1].ID.String())
		require.NotNil(t, rows[1].PropertyID, "property-linked row carries PropertyID")
		require.Equal(t, oexpPropertyA1, rows[1].PropertyID.String())
		require.Nil(t, rows[0].PropertyID, "owner-direct row has no property_id")
		require.Equal(t, int64(80000), rows[0].TotalAmount)
		require.Equal(t, "approved", rows[0].Status)
		require.Equal(t, "paid", rows[1].Status)
		require.Equal(t, "15/01/2026", rows[0].IncurredDate)
		require.Equal(t, "owner_cost", rows[0].Purpose, "purpose defaults on rows written without one")
		require.Equal(t, "", rows[0].Channel)
	})

	t.Run("sqlc ListByOwnerInPeriod returns nothing for an owner with no matching expenses", func(t *testing.T) {
		rows, err := sqlcReader.ListByOwnerInPeriod(reqCtx, tA, ownerA2, period)
		require.NoError(t, err)
		require.Empty(t, rows)
	})

	t.Run("sqlc ListByOwnerInPeriod is tenant-scoped across BOTH tables (RLS)", func(t *testing.T) {
		rows, err := sqlcReader.ListByOwnerInPeriod(reqCtx, tB, ownerB, period)
		require.NoError(t, err)
		require.Len(t, rows, 1, "tenant B's own row only")
		require.Equal(t, oexpB1, rows[0].ID.String())

		// Tenant A's ownerA1 query must never see tenant B's row even if IDs collided.
		rowsA, err := sqlcReader.ListByOwnerInPeriod(reqCtx, tA, ownerA1, period)
		require.NoError(t, err)
		for _, r := range rowsA {
			require.NotEqual(t, oexpB1, r.ID.String())
		}
	})

	// The GORM parity subtest was removed with the GORM read fallback — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}
