// Package sqlc_pilot — Phase-1 read migration + aggregates wave: ledger_entries.
//
// Drives the migration through the real repository seam:
// repositories.NewLedgerRepository(pilotPool).
//
// Phase 1 fixed-shape reads — GetLatestEntry and GetEntriesByTransactionID —
// called exactly as the services call them, must:
//
//	(a) return the caller's own entries, fully mapped (Money amount/balance,
//	    leg_index, nullable audit/UUID columns, jsonb metadata);
//	(b) GetLatestEntry: the single most-recently-posted entry for the account;
//	(c) GetEntriesByTransactionID: every leg of a transaction, ordered
//	    leg_index ASC (NULLs last) then posted_at ASC;
//	(d) not-found parity: GetLatestEntry returns (nil, nil) when no entries
//	    exist for the account (RLS hides another tenant's rows, same as "no
//	    entries yet"), and GetEntriesByTransactionID returns an empty (not nil)
//	    slice when nothing matches; and
//	(e) parity: the GORM-backed repository (pilotPool == nil) resolves the same
//	    fixtures to the same field values.
//
// Aggregates wave — SumBySource, SumOwnerExpensesByPeriod,
// GetUnbalancedTransactions — must additionally:
//
//	(f) SumBySource: sum only the entries matching the (source_type, source_id,
//	    tenant_id) triple, zero when nothing matches;
//	(g) SumOwnerExpensesByPeriod: sum only owner-debit accrual/void-credit
//	    entries inside the period, excluding renter-bearer accruals and
//	    entries outside the window, sign-flipped to a non-negative magnitude;
//	(h) GetUnbalancedTransactions: read financial.transaction_reconciliation
//	    (a plain GROUP BY view over ledger_entries), excluding balanced
//	    transactions, ordered first_posted_at DESC, with correct pagination
//	    and total count; and
//	(i) all three stay tenant-isolated under RLS.
//
// Every other method on LedgerRepository (GetEntries, GetEntriesByDateRange,
// GetEntriesByProperty, GetEntriesByCategory, GetEntriesFiltered) is
// intentionally NOT exercised here — they stay on GORM (paginated/dynamic-
// filter shapes), so the repository seam still routes them through the GORM
// path.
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
	ledgerAAccount  = "eeee0001-0000-0000-0000-000000000001" // tenant A, account under test
	ledgerATxn      = "eeee0001-0000-0000-0000-000000000002" // tenant A, transaction grouping id
	ledgerAEntry1   = "eeee0001-0000-0000-0000-000000000003" // tenant A, leg_index 0 (oldest posted_at)
	ledgerAEntry2   = "eeee0001-0000-0000-0000-000000000004" // tenant A, leg_index 1 (latest posted_at)
	ledgerAOther    = "eeee0001-0000-0000-0000-000000000005" // tenant A, different account (excluded)
	ledgerBEntry    = "eeee0002-0000-0000-0000-000000000001" // tenant B (cross-tenant negative assertion)
	ledgerBAccount  = "eeee0002-0000-0000-0000-000000000002"
	ledgerCounterID = "eeee0001-1000-0000-0000-000000000001"
	ledgerPropID    = "eeee0001-1000-0000-0000-000000000002"
	ledgerEmptyTxn  = "eeee0001-0000-0000-0000-000000000009" // no entries — empty-slice assertion

	// SumBySource fixtures.
	ledgerSumSourceType = "owner_rent_settlement"
	ledgerSumSourceID   = "eeee0001-2000-0000-0000-000000000001"
	ledgerSumAccountA   = "eeee0001-3000-0000-0000-000000000001"

	// SumOwnerExpensesByPeriod fixtures.
	ledgerOwnerExpenseAccount = "eeee0001-4000-0000-0000-000000000001"

	// GetUnbalancedTransactions fixtures.
	ledgerTxnOld        = "eeee0001-5000-0000-0000-000000000001" // isolated tenant, net -84000, posted 2026-01-10 (oldest)
	ledgerTxnBalanced   = "eeee0001-5000-0000-0000-000000000002" // isolated tenant, net 0 — must be excluded
	ledgerTxnUnbalanced = "eeee0001-5000-0000-0000-000000000003" // isolated tenant, net 7000, posted 2026-03-01 (newest)
)

func TestLedgerSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_ledger_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_ledger_app_" + suffix

	// A freshly-minted, fixture-file-exclusive tenant for the
	// GetUnbalancedTransactions ordering/pagination assertions — isolates
	// them from every OTHER transaction already present in this file (each
	// of which is, incidentally, its own "unbalanced" single/two-leg
	// transaction per the view's definition), so the expected total count is
	// exact instead of "whatever this file happens to also contain".
	ledgerUnbalTenant := sharedDomain.NewID().String()

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		// Column order/types mirror financial.ledger_entries exactly (schema.sql) —
		// the generated Scan() reads SELECT * positionally, so the test table must
		// match the real table's column list and order.
		`CREATE TABLE financial.ledger_entries (
		    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    created_at timestamptz DEFAULT now() NOT NULL,
		    updated_at timestamptz DEFAULT now() NOT NULL,
		    created_by uuid NOT NULL,
		    updated_by uuid NOT NULL,
		    account_id uuid NOT NULL,
		    account_type character varying(20) NOT NULL,
		    entry_type character varying(20) NOT NULL,
		    category character varying(50),
		    description text NOT NULL,
		    amount jsonb NOT NULL,
		    balance jsonb NOT NULL,
		    counterparty_account_id uuid,
		    counterparty_account_type character varying(20),
		    source_type character varying(50),
		    source_id uuid,
		    transaction_id uuid NOT NULL,
		    property_id uuid,
		    occurred_at timestamptz NOT NULL,
		    posted_at timestamptz DEFAULT now() NOT NULL,
		    posted_by uuid,
		    notes text,
		    version integer DEFAULT 1 NOT NULL,
		    engagement_id uuid,
		    leg_index smallint,
		    metadata jsonb,
		    agency_bucket character varying(32),
		    owner_bucket character varying(32)
		)`,
		`ALTER TABLE financial.ledger_entries ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.ledger_entries FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.ledger_entries
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// financial.transaction_reconciliation — mirrors schema.sql's VIEW
		// exactly (a plain GROUP BY over ledger_entries). RLS on the
		// underlying table is enforced for the querying role even through the
		// view (standard, non-security-definer Postgres view semantics).
		`CREATE VIEW financial.transaction_reconciliation AS
		    SELECT transaction_id,
		           tenant_id,
		           count(*) AS entry_count,
		           sum(((amount ->> 'amount'::text))::numeric) AS net_amount,
		           CASE
		               WHEN sum(((amount ->> 'amount'::text))::numeric) = (0)::numeric THEN 'balanced'::text
		               ELSE 'unbalanced'::text
		           END AS status,
		           min(posted_at) AS first_posted_at
		    FROM financial.ledger_entries
		    GROUP BY transaction_id, tenant_id`,

		// Tenant A, leg_index 0, posted earlier — exercises every mapped field.
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, counterparty_account_id, counterparty_account_type,
		     source_type, source_id, transaction_id, property_id, occurred_at, posted_at,
		     posted_by, notes, engagement_id, leg_index, metadata, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','rent_collection','Owner rent leg',
		     '{"amount": -92000, "currency": "XOF"}','{"amount": 100000, "currency": "XOF"}',
		     '%s','agency',
		     'owner_rent_collection','%s','%s','%s','2026-01-10T00:00:00Z','2026-01-10T08:00:00Z',
		     '%s','First leg','%s',0,'{"payment_method":"cash"}'::jsonb,'%s','%s')`,
			ledgerAEntry1, tenantA, ledgerAAccount, ledgerCounterID,
			ledgerCounterID, ledgerATxn, ledgerPropID,
			actor, ledgerCounterID, actor, actor),

		// Tenant A, leg_index 1, same transaction, posted later — GetLatestEntry
		// must return THIS one for the account.
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, transaction_id, occurred_at, posted_at, leg_index,
		     created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','credit','rent_collection','Owner rent leg 2',
		     '{"amount": 8000, "currency": "XOF"}','{"amount": 108000, "currency": "XOF"}',
		     '%s','2026-01-10T00:00:00Z','2026-01-10T09:00:00Z',1,'%s','%s')`,
			ledgerAEntry2, tenantA, ledgerAAccount, ledgerATxn, actor, actor),

		// Tenant A, different account — must never surface in the account-scoped reads.
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','renter','charge','rent_charge','Different account',
		     '{"amount": 50000, "currency": "XOF"}','{"amount": 50000, "currency": "XOF"}',
		     '%s','2026-01-11T00:00:00Z','2026-01-11T00:00:00Z','%s','%s')`,
			ledgerAOther, tenantA, ledgerCounterID, sharedDomain.NewID().String(), actor, actor),

		// Tenant B, for the cross-tenant negative assertion.
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','rent_collection','Tenant B row',
		     '{"amount": -1000, "currency": "XOF"}','{"amount": 1000, "currency": "XOF"}',
		     '%s','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','%s','%s')`,
			ledgerBEntry, tenantB, ledgerBAccount, sharedDomain.NewID().String(), actor, actor),

		// --- SumBySource fixtures: tenant A, two entries sharing the same
		// (source_type, source_id) — sum = -50000+20000 = -30000. A tenant B
		// entry with the SAME source_type/source_id must not be summed in.
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, source_type, source_id, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','rent_collection','Sum source leg 1',
		     '{"amount": -50000, "currency": "XOF"}','{"amount": -50000, "currency": "XOF"}',
		     '%s','%s','%s','2026-04-01T00:00:00Z','2026-04-01T00:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), tenantA, ledgerSumAccountA,
			ledgerSumSourceType, ledgerSumSourceID, sharedDomain.NewID().String(), actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, source_type, source_id, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','credit','rent_collection','Sum source leg 2',
		     '{"amount": 20000, "currency": "XOF"}','{"amount": -30000, "currency": "XOF"}',
		     '%s','%s','%s','2026-04-02T00:00:00Z','2026-04-02T00:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), tenantA, ledgerSumAccountA,
			ledgerSumSourceType, ledgerSumSourceID, sharedDomain.NewID().String(), actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, source_type, source_id, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','rent_collection','Tenant B, same source pair',
		     '{"amount": 999999, "currency": "XOF"}','{"amount": 999999, "currency": "XOF"}',
		     '%s','%s','%s','2026-04-01T00:00:00Z','2026-04-01T00:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), tenantB, ledgerSumAccountA,
			ledgerSumSourceType, ledgerSumSourceID, sharedDomain.NewID().String(), actor, actor),

		// --- SumOwnerExpensesByPeriod fixtures: tenant A, owner account.
		// Period under test: [2026-05-01, 2026-05-31].
		//   - expense_accrual/debit inside period:   -15000 (counted)
		//   - expense_void/credit inside period:      +5000 (counted; nets the accrual)
		//   - expense_accrual/credit (renter-bearer):  +99999 (excluded: wrong entry_type)
		//   - expense_accrual/debit OUTSIDE period:   -77777 (excluded: occurred_at)
		// Expected sum = |-15000+5000| = 10000.
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, source_type, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','expense','Owner-borne accrual',
		     '{"amount": -15000, "currency": "XOF"}','{"amount": -15000, "currency": "XOF"}',
		     'expense_accrual','%s','2026-05-10T00:00:00Z','2026-05-10T00:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), tenantA, ledgerOwnerExpenseAccount,
			sharedDomain.NewID().String(), actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, source_type, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','credit','expense','Expense void reversal',
		     '{"amount": 5000, "currency": "XOF"}','{"amount": -10000, "currency": "XOF"}',
		     'expense_void','%s','2026-05-15T00:00:00Z','2026-05-15T00:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), tenantA, ledgerOwnerExpenseAccount,
			sharedDomain.NewID().String(), actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, source_type, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','credit','expense','Renter-bearer accrual (excluded)',
		     '{"amount": 99999, "currency": "XOF"}','{"amount": 89999, "currency": "XOF"}',
		     'expense_accrual','%s','2026-05-12T00:00:00Z','2026-05-12T00:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), tenantA, ledgerOwnerExpenseAccount,
			sharedDomain.NewID().String(), actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, source_type, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','expense','Outside the period (excluded)',
		     '{"amount": -77777, "currency": "XOF"}','{"amount": -87777, "currency": "XOF"}',
		     'expense_accrual','%s','2026-06-15T00:00:00Z','2026-06-15T00:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), tenantA, ledgerOwnerExpenseAccount,
			sharedDomain.NewID().String(), actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, source_type, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','expense','Tenant B, same account id (excluded by RLS+tenant_id)',
		     '{"amount": -55555, "currency": "XOF"}','{"amount": -55555, "currency": "XOF"}',
		     'expense_accrual','%s','2026-05-20T00:00:00Z','2026-05-20T00:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), tenantB, ledgerOwnerExpenseAccount,
			sharedDomain.NewID().String(), actor, actor),

		// --- GetUnbalancedTransactions fixtures: a fresh, isolated tenant
		// (ledgerUnbalTenant) so the expected total/order/pagination are exact
		// — every OTHER ledger entry already in this file is, incidentally,
		// its own single/two-leg "unbalanced" transaction too (the view has
		// no concept of "test fixture noise"), so sharing tenant A here would
		// make the total depend on everything else in the file.
		//   - ledgerTxnOld:        two legs netting to -84000, posted 2026-01-10 (oldest).
		//   - ledgerTxnBalanced:   two legs netting to 0 — must be excluded.
		//   - ledgerTxnUnbalanced: two legs netting to 7000, posted 2026-03-01
		//     (newest) — must sort before ledgerTxnOld (first_posted_at DESC).
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','rent_collection','Old unbalanced leg 1',
		     '{"amount": -92000, "currency": "XOF"}','{"amount": -92000, "currency": "XOF"}',
		     '%s','2026-01-10T00:00:00Z','2026-01-10T08:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), ledgerUnbalTenant, sharedDomain.NewID().String(), ledgerTxnOld, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','credit','rent_collection','Old unbalanced leg 2',
		     '{"amount": 8000, "currency": "XOF"}','{"amount": -84000, "currency": "XOF"}',
		     '%s','2026-01-10T00:00:00Z','2026-01-10T09:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), ledgerUnbalTenant, sharedDomain.NewID().String(), ledgerTxnOld, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','rent_collection','Balanced leg 1',
		     '{"amount": 1000, "currency": "XOF"}','{"amount": 1000, "currency": "XOF"}',
		     '%s','2026-02-01T00:00:00Z','2026-02-01T00:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), ledgerUnbalTenant, sharedDomain.NewID().String(), ledgerTxnBalanced, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','credit','rent_collection','Balanced leg 2',
		     '{"amount": -1000, "currency": "XOF"}','{"amount": 0, "currency": "XOF"}',
		     '%s','2026-02-01T00:00:00Z','2026-02-01T01:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), ledgerUnbalTenant, sharedDomain.NewID().String(), ledgerTxnBalanced, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','rent_collection','Unbalanced leg 1',
		     '{"amount": 5000, "currency": "XOF"}','{"amount": 5000, "currency": "XOF"}',
		     '%s','2026-03-01T00:00:00Z','2026-03-01T00:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), ledgerUnbalTenant, sharedDomain.NewID().String(), ledgerTxnUnbalanced, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, transaction_id, occurred_at, posted_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','owner','debit','rent_collection','Unbalanced leg 2',
		     '{"amount": 2000, "currency": "XOF"}','{"amount": 7000, "currency": "XOF"}',
		     '%s','2026-03-01T00:00:00Z','2026-03-01T01:00:00Z','%s','%s')`,
			sharedDomain.NewID().String(), ledgerUnbalTenant, sharedDomain.NewID().String(), ledgerTxnUnbalanced, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.ledger_entries TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT ON financial.transaction_reconciliation TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.90q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.ledger_entries FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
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
	accountA := sharedDomain.MustParseID(ledgerAAccount)
	accountB := sharedDomain.MustParseID(ledgerBAccount)
	txnA := sharedDomain.MustParseID(ledgerATxn)
	emptyTxn := sharedDomain.MustParseID(ledgerEmptyTxn)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	// SumBySource/SumOwnerExpensesByPeriod/GetUnbalancedTransactions live on
	// the concrete repository, not the domain.LedgerRepository interface (see
	// the reconciliation service's own type-assertion precedent in
	// cmd/api/bootstrap/modules/financial.go) — assert to the concrete type.
	sqlcRepo := financialRepos.NewLedgerRepository(pool).(*financialRepos.LedgerRepository)

	t.Run("sqlc GetLatestEntry returns the most recently posted entry for the account", func(t *testing.T) {
		entry, err := sqlcRepo.GetLatestEntry(reqCtx, accountA, tA)
		require.NoError(t, err)
		require.NotNil(t, entry)
		require.Equal(t, ledgerAEntry2, entry.ID.String(), "posted_at 09:00 beats 08:00")
		require.Equal(t, tenantA, entry.TenantID.String())
		require.Equal(t, financialDomain.AccountTypeOwner, entry.AccountType)
		require.Equal(t, financialDomain.LedgerEntryTypeCredit, entry.EntryType)
		require.Equal(t, int64(8000), entry.Amount.Amount, "amount Money JSONB must decode")
		require.Equal(t, "XOF", entry.Amount.Currency)
		require.Equal(t, int64(108000), entry.Balance.Amount, "balance Money JSONB must decode")
		require.NotNil(t, entry.LegIndex)
		require.EqualValues(t, 1, *entry.LegIndex)
		require.Equal(t, actor, entry.CreatedBy.String())
	})

	t.Run("sqlc GetLatestEntry returns (nil, nil) when the account has no entries", func(t *testing.T) {
		entry, err := sqlcRepo.GetLatestEntry(reqCtx, sharedDomain.NewID(), tA)
		require.NoError(t, err)
		require.Nil(t, entry)
	})

	t.Run("sqlc GetEntriesByTransactionID returns every leg ordered leg_index ASC then posted_at ASC", func(t *testing.T) {
		entries, err := sqlcRepo.GetEntriesByTransactionID(reqCtx, txnA, tA)
		require.NoError(t, err)
		require.Len(t, entries, 2)
		require.Equal(t, ledgerAEntry1, entries[0].ID.String(), "leg_index 0 first")
		require.Equal(t, ledgerAEntry2, entries[1].ID.String(), "leg_index 1 second")
		e0 := entries[0]
		require.Equal(t, financialDomain.AccountTypeOwner, e0.AccountType)
		require.Equal(t, "rent_collection", e0.Category)
		require.Equal(t, "Owner rent leg", e0.Description)
		require.Equal(t, int64(-92000), e0.Amount.Amount)
		require.NotNil(t, e0.CounterpartyAccountID)
		require.Equal(t, ledgerCounterID, e0.CounterpartyAccountID.String())
		require.NotNil(t, e0.CounterpartyAccountType)
		require.Equal(t, financialDomain.AccountTypeAgency, *e0.CounterpartyAccountType)
		require.Equal(t, "owner_rent_collection", e0.SourceType)
		require.NotNil(t, e0.SourceID)
		require.Equal(t, ledgerCounterID, e0.SourceID.String())
		require.NotNil(t, e0.PropertyID)
		require.Equal(t, ledgerPropID, e0.PropertyID.String())
		require.Equal(t, "First leg", e0.Notes)
		require.NotNil(t, e0.LegIndex)
		require.EqualValues(t, 0, *e0.LegIndex)
		require.Equal(t, actor, e0.PostedBy.String(), "posted_by column is the 'actor' fixture, not the counterparty id")
		require.JSONEq(t, `{"payment_method":"cash"}`, string(e0.Metadata))
	})

	t.Run("sqlc GetEntriesByTransactionID returns an empty (not nil) slice for an unknown transaction", func(t *testing.T) {
		entries, err := sqlcRepo.GetEntriesByTransactionID(reqCtx, emptyTxn, tA)
		require.NoError(t, err)
		require.NotNil(t, entries)
		require.Empty(t, entries)
	})

	t.Run("sqlc GetLatestEntry cannot see another tenant's account (RLS -> no entries)", func(t *testing.T) {
		entry, err := sqlcRepo.GetLatestEntry(reqCtx, accountB, tA)
		require.NoError(t, err, "RLS hides tenant B's row; GetLatestEntry treats it as no entries yet")
		require.Nil(t, entry)
	})

	t.Run("sqlc SumBySource sums only entries matching the source pair, tenant-scoped", func(t *testing.T) {
		sum, err := sqlcRepo.SumBySource(reqCtx, ledgerSumSourceType, sharedDomain.MustParseID(ledgerSumSourceID), tA)
		require.NoError(t, err)
		require.Equal(t, int64(-30000), sum.Amount, "-50000+20000, tenant B's 999999 row excluded")
		require.Equal(t, "XOF", sum.Currency)
	})

	t.Run("sqlc SumBySource returns zero when nothing matches", func(t *testing.T) {
		sum, err := sqlcRepo.SumBySource(reqCtx, "no_such_source", sharedDomain.NewID(), tA)
		require.NoError(t, err)
		require.Equal(t, int64(0), sum.Amount)
	})

	t.Run("sqlc SumOwnerExpensesByPeriod nets accrual/void, excludes wrong entry_type and out-of-period rows", func(t *testing.T) {
		periodStart := mustParseTime(t, "2026-05-01T00:00:00Z")
		periodEnd := mustParseTime(t, "2026-05-31T23:59:59Z")
		sum, err := sqlcRepo.SumOwnerExpensesByPeriod(reqCtx, sharedDomain.MustParseID(ledgerOwnerExpenseAccount), tA, periodStart, periodEnd)
		require.NoError(t, err)
		require.Equal(t, int64(10000), sum.Amount, "|-15000+5000| = 10000; excludes the 99999 renter-bearer row and the 77777 out-of-period row")
		require.Equal(t, "XOF", sum.Currency)
	})

	t.Run("sqlc SumOwnerExpensesByPeriod defaults to XOF and zero when nothing matches", func(t *testing.T) {
		sum, err := sqlcRepo.SumOwnerExpensesByPeriod(reqCtx, sharedDomain.NewID(), tA,
			mustParseTime(t, "2020-01-01T00:00:00Z"), mustParseTime(t, "2020-01-31T00:00:00Z"))
		require.NoError(t, err)
		require.Equal(t, int64(0), sum.Amount)
		require.Equal(t, "XOF", sum.Currency)
	})

	tUnbal := sharedDomain.MustParseID(ledgerUnbalTenant)

	t.Run("sqlc GetUnbalancedTransactions excludes balanced transactions, orders first_posted_at DESC, paginates and counts", func(t *testing.T) {
		results, total, err := sqlcRepo.GetUnbalancedTransactions(reqCtx, tUnbal, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "ledgerTxnOld and ledgerTxnUnbalanced; ledgerTxnBalanced excluded")
		require.Len(t, results, 2)
		require.Equal(t, ledgerTxnUnbalanced, results[0].TransactionID.String(), "posted 2026-03-01, sorts before ledgerTxnOld (2026-01-10)")
		require.Equal(t, int64(7000), results[0].NetAmount)
		require.Equal(t, 2, results[0].EntryCount)
		require.Equal(t, ledgerTxnOld, results[1].TransactionID.String())
		require.Equal(t, int64(-84000), results[1].NetAmount)
		require.Equal(t, 2, results[1].EntryCount)

		page1, total1, err := sqlcRepo.GetUnbalancedTransactions(reqCtx, tUnbal, 1, 0)
		require.NoError(t, err)
		require.EqualValues(t, 2, total1, "total count is independent of LIMIT")
		require.Len(t, page1, 1)
		require.Equal(t, ledgerTxnUnbalanced, page1[0].TransactionID.String())

		page2, _, err := sqlcRepo.GetUnbalancedTransactions(reqCtx, tUnbal, 1, 1)
		require.NoError(t, err)
		require.Len(t, page2, 1)
		require.Equal(t, ledgerTxnOld, page2[0].TransactionID.String())
	})

	t.Run("sqlc GetUnbalancedTransactions is tenant-isolated: another tenant never sees ledgerUnbalTenant's rows", func(t *testing.T) {
		results, _, err := sqlcRepo.GetUnbalancedTransactions(reqCtx, tA, 500, 0)
		require.NoError(t, err)
		for _, r := range results {
			require.NotEqual(t, ledgerTxnOld, r.TransactionID.String(), "RLS + tenant_id predicate must hide the isolated tenant's transaction from tenant A")
			require.NotEqual(t, ledgerTxnUnbalanced, r.TransactionID.String())
		}
	})

	// The GORM parity subtest was removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}

// mustParseTime parses an RFC3339 timestamp, failing the test on error.
func mustParseTime(t *testing.T, s string) time.Time {
	t.Helper()
	ts, err := time.Parse(time.RFC3339, s)
	require.NoError(t, err)
	return ts
}
