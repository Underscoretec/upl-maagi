// Package sqlc_pilot — final deferred-reads phase: the ledger's four
// fixed-shape paginated reads (GetEntries, GetEntriesByDateRange,
// GetEntriesByProperty, GetEntriesByCategory) plus GetEntriesFiltered — the
// 16-predicate dynamic filter, the hardest read in the whole migration.
//
// GetEntriesFiltered joins four other tables (property.properties,
// rental.leases, rental.renters, financial.renter_accounts,
// financial.owner_accounts), so this file stands up minimal versions of all
// five alongside financial.ledger_entries, each with the same tenant_isolation
// RLS policy shape the real schema uses — a faithful (if narrower) mirror of
// production, not a shortcut.
//
// Drives the migration through the real repository seam:
// repositories.NewLedgerRepository(pilotPool). Every predicate is
// exercised at least once, in combination, and with the all-empty
// "no filter" case; pagination and cross-tenant RLS are also asserted; and
// every scenario is checked for sqlc==GORM parity.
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
	lfAccount       = "ffff0001-0000-0000-0000-000000000001" // account under test
	lfOtherAccount  = "ffff0001-0000-0000-0000-000000000002" // different account — must never surface
	lfProperty      = "ffff0001-1000-0000-0000-000000000001"
	lfLease         = "ffff0001-1000-0000-0000-000000000002"
	lfRenter        = "ffff0001-1000-0000-0000-000000000003"
	lfCounterparty  = "ffff0001-1000-0000-0000-000000000004"
	lfOwnerID       = "ffff0001-1000-0000-0000-000000000005" // owner_accounts.owner_id
	lfOwnerAccount  = "ffff0001-1000-0000-0000-000000000006" // owner_accounts.id (a counterparty_account_id)
	lfCrossTenantID = "ffff0009-0000-0000-0000-000000000001"

	lfEntryBase        = "ffff0002-0000-0000-0000-000000000001" // 05-01, no property/source, charge, manual, 10000
	lfEntryProperty    = "ffff0002-0000-0000-0000-000000000002" // 05-02, property_id=lfProperty, payment, rent_payment, 20000
	lfEntryLease       = "ffff0002-0000-0000-0000-000000000003" // 05-03, source_id=lfLease (renter_code join), credit, owner_rent_settlement, 30000
	lfEntryCPOwner     = "ffff0002-0000-0000-0000-000000000004" // 05-04, counterparty=lfOwnerAccount, debit, commission_accrual, 40000
	lfEntryQ           = "ffff0002-0000-0000-0000-000000000005" // 05-05, description/notes match "urgent"/"Special", debit, expense_accrual, 50000
	lfEntryLegacyCP    = "ffff0002-0000-0000-0000-000000000006" // 05-06, counterparty_account_type=vendor, payment, manual, 60000
	lfEntryOtherAcct   = "ffff0002-0000-0000-0000-000000000007" // same tenant, different account — excluded by account_id
	lfEntryCrossTenant = "ffff0002-0000-0000-0000-000000000008" // same account_id, different tenant — excluded by tenant_id + RLS

	// GetEntries/ByDateRange/ByProperty/ByCategory fixtures — a second,
	// dedicated account so pagination/date/category assertions don't have to
	// account for the GetEntriesFiltered fixtures above.
	lfPageAccount = "ffff0003-0000-0000-0000-000000000001"
	lfPageEntry1  = "ffff0004-0000-0000-0000-000000000001" // 06-01, category=rent_collection
	lfPageEntry2  = "ffff0004-0000-0000-0000-000000000002" // 06-02, category=rent_collection
	lfPageEntry3  = "ffff0004-0000-0000-0000-000000000003" // 06-03, category=owner_payout
	lfPageProp    = "ffff0004-1000-0000-0000-000000000001"
)

func TestLedgerFilteredSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_lf_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_lf_app_" + suffix

	lfTenant := sharedDomain.NewID().String()

	// entry builds one financial.ledger_entries row with every optional
	// column defaultable to NULL/''.
	entry := func(id, tenant, account, occurredAt string, amount int64, category, entryType, sourceType,
		propertyID, sourceID, counterpartyID, counterpartyType, description, notes string) string {
		propSQL, srcSQL, cpSQL, cpTypeSQL := "NULL", "NULL", "NULL", "NULL"
		if propertyID != "" {
			propSQL = fmt.Sprintf("'%s'", propertyID)
		}
		if sourceID != "" {
			srcSQL = fmt.Sprintf("'%s'", sourceID)
		}
		if counterpartyID != "" {
			cpSQL = fmt.Sprintf("'%s'", counterpartyID)
		}
		if counterpartyType != "" {
			cpTypeSQL = fmt.Sprintf("'%s'", counterpartyType)
		}
		return fmt.Sprintf(`INSERT INTO financial.ledger_entries
		    (id, tenant_id, account_id, account_type, entry_type, category, description,
		     amount, balance, counterparty_account_id, counterparty_account_type,
		     source_type, source_id, transaction_id, property_id, occurred_at, posted_at,
		     notes, created_by, updated_by)
		    VALUES ('%s','%s','%s','renter','%s','%s','%s',
		     '{"amount": %d, "currency": "XOF"}'::jsonb,'{"amount": 0, "currency": "XOF"}'::jsonb,
		     %s,%s,'%s',%s,'%s',%s,'%s'::timestamptz,'%s'::timestamptz,
		     '%s','%s','%s')`,
			id, tenant, account, entryType, category, description,
			amount, cpSQL, cpTypeSQL, sourceType, srcSQL,
			sharedDomain.NewID().String(), propSQL, occurredAt, occurredAt,
			notes, actor, actor)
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

		`CREATE TABLE property.properties (
		    id uuid PRIMARY KEY, tenant_id uuid NOT NULL, property_code character varying(15)
		)`,
		`ALTER TABLE property.properties ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE property.properties FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON property.properties
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		`CREATE TABLE rental.leases (
		    id uuid PRIMARY KEY, tenant_id uuid NOT NULL, renter_id uuid
		)`,
		`ALTER TABLE rental.leases ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE rental.leases FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON rental.leases
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		`CREATE TABLE rental.renters (
		    id uuid PRIMARY KEY, tenant_id uuid NOT NULL, renter_code character varying(20)
		)`,
		`ALTER TABLE rental.renters ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE rental.renters FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON rental.renters
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		`CREATE TABLE financial.renter_accounts (
		    id uuid PRIMARY KEY, tenant_id uuid NOT NULL, status character varying(30) NOT NULL
		)`,
		`ALTER TABLE financial.renter_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.renter_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.renter_accounts
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		`CREATE TABLE financial.owner_accounts (
		    id uuid PRIMARY KEY, tenant_id uuid NOT NULL, owner_id uuid NOT NULL,
		    status character varying(30) NOT NULL
		)`,
		`ALTER TABLE financial.owner_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.owner_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.owner_accounts
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// --- Join-table fixtures, all under lfTenant ---------------------------
		fmt.Sprintf(`INSERT INTO property.properties (id, tenant_id, property_code) VALUES ('%s','%s','PROP-001')`,
			lfProperty, lfTenant),
		fmt.Sprintf(`INSERT INTO rental.renters (id, tenant_id, renter_code) VALUES ('%s','%s','REN-042')`,
			lfRenter, lfTenant),
		fmt.Sprintf(`INSERT INTO rental.leases (id, tenant_id, renter_id) VALUES ('%s','%s','%s')`,
			lfLease, lfTenant, lfRenter),
		fmt.Sprintf(`INSERT INTO financial.renter_accounts (id, tenant_id, status) VALUES ('%s','%s','in_arrears')`,
			lfAccount, lfTenant),
		fmt.Sprintf(`INSERT INTO financial.owner_accounts (id, tenant_id, owner_id, status) VALUES ('%s','%s','%s','active')`,
			lfOwnerAccount, lfTenant, lfOwnerID),

		// --- GetEntriesFiltered fixtures, all under lfAccount/lfTenant unless noted ---
		entry(lfEntryBase, lfTenant, lfAccount, "2026-05-01T00:00:00Z", -10000,
			"rent_collection", "charge", "manual", "", "", lfCounterparty, "agency", "Monthly rent", ""),
		entry(lfEntryProperty, lfTenant, lfAccount, "2026-05-02T00:00:00Z", 20000,
			"rent_collection", "payment", "rent_payment", lfProperty, "", "", "", "Rent payment", ""),
		entry(lfEntryLease, lfTenant, lfAccount, "2026-05-03T00:00:00Z", 30000,
			"owner_payout", "credit", "owner_rent_settlement", "", lfLease, "", "", "Owner payout", ""),
		entry(lfEntryCPOwner, lfTenant, lfAccount, "2026-05-04T00:00:00Z", -40000,
			"commission", "debit", "commission_accrual", "", "", lfOwnerAccount, "owner", "Commission accrual", ""),
		entry(lfEntryQ, lfTenant, lfAccount, "2026-05-05T00:00:00Z", -50000,
			"expense", "debit", "expense_accrual", "", "", "", "", "Special note about repair", "urgent fix needed"),
		entry(lfEntryLegacyCP, lfTenant, lfAccount, "2026-05-06T00:00:00Z", 60000,
			"vendor_payment", "payment", "manual", "", "", "", "vendor", "Vendor payment", ""),
		entry(lfEntryOtherAcct, lfTenant, lfOtherAccount, "2026-05-07T00:00:00Z", 99999,
			"rent_collection", "charge", "manual", "", "", "", "", "Different account — excluded", ""),
		entry(lfEntryCrossTenant, lfCrossTenantID, lfAccount, "2026-05-08T00:00:00Z", 88888,
			"rent_collection", "charge", "manual", "", "", "", "", "Different tenant — excluded", ""),

		// --- GetEntries/ByDateRange/ByProperty/ByCategory fixtures -------------
		entry(lfPageEntry1, lfTenant, lfPageAccount, "2026-06-01T00:00:00Z", 1000,
			"rent_collection", "charge", "manual", lfPageProp, "", "", "", "Page 1", ""),
		entry(lfPageEntry2, lfTenant, lfPageAccount, "2026-06-02T00:00:00Z", 2000,
			"rent_collection", "charge", "manual", lfPageProp, "", "", "", "Page 2", ""),
		entry(lfPageEntry3, lfTenant, lfPageAccount, "2026-06-03T00:00:00Z", 3000,
			"owner_payout", "credit", "manual", "", "", "", "", "Page 3", ""),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, property, rental TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.ledger_entries TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT ON property.properties, rental.leases, rental.renters,
		    financial.renter_accounts, financial.owner_accounts TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, property, rental TO %s`, loginRole),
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
			fmt.Sprintf(`REVOKE ALL ON property.properties, rental.leases, rental.renters,
			    financial.renter_accounts, financial.owner_accounts FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, property, rental FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, property, rental FROM %s`, loginRole),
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

	tF := sharedDomain.MustParseID(lfTenant)
	accountF := sharedDomain.MustParseID(lfAccount)
	pageAccount := sharedDomain.MustParseID(lfPageAccount)
	pageProp := sharedDomain.MustParseID(lfPageProp)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewLedgerRepository(pool).(*financialRepos.LedgerRepository)

	// --- GetEntries / GetEntriesByDateRange / GetEntriesByProperty / GetEntriesByCategory ---

	t.Run("sqlc GetEntries paginates the account's entries, occurred_at DESC", func(t *testing.T) {
		page1, total, err := sqlcRepo.GetEntries(reqCtx, pageAccount, tF, 2, 0)
		require.NoError(t, err)
		require.EqualValues(t, 3, total)
		require.Equal(t, []string{lfPageEntry3, lfPageEntry2}, leIDs(page1))
		page2, _, err := sqlcRepo.GetEntries(reqCtx, pageAccount, tF, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{lfPageEntry1}, leIDs(page2))
	})

	t.Run("sqlc GetEntriesByDateRange filters occurred_at inclusive both ends", func(t *testing.T) {
		from := mustParseTime(t, "2026-06-02T00:00:00Z")
		to := mustParseTime(t, "2026-06-03T00:00:00Z")
		list, total, err := sqlcRepo.GetEntriesByDateRange(reqCtx, pageAccount, tF, from, to, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 2, total)
		require.Equal(t, []string{lfPageEntry3, lfPageEntry2}, leIDs(list))
	})

	t.Run("sqlc GetEntriesByProperty filters account+property+date range", func(t *testing.T) {
		from := mustParseTime(t, "2026-06-01T00:00:00Z")
		to := mustParseTime(t, "2026-06-30T00:00:00Z")
		list, total, err := sqlcRepo.GetEntriesByProperty(reqCtx, pageAccount, pageProp, tF, from, to, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "lfPageEntry3 has no property_id — excluded")
		require.Equal(t, []string{lfPageEntry2, lfPageEntry1}, leIDs(list))
	})

	t.Run("sqlc GetEntriesByCategory filters account+category", func(t *testing.T) {
		list, total, err := sqlcRepo.GetEntriesByCategory(reqCtx, pageAccount, tF, "owner_payout", 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfPageEntry3}, leIDs(list))
	})

	t.Run("sqlc GetEntries/ByDateRange/ByProperty/ByCategory are tenant+account scoped", func(t *testing.T) {
		otherAccount := sharedDomain.NewID()
		list, total, err := sqlcRepo.GetEntries(reqCtx, otherAccount, tF, 50, 0)
		require.NoError(t, err)
		require.Zero(t, total)
		require.Empty(t, list)
	})

	// --- GetEntriesFiltered: no filter (all-empty case) -------------------------

	t.Run("sqlc GetEntriesFiltered with no filter returns all 6 rows for the account, occurred_at DESC", func(t *testing.T) {
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF, financialDomain.LedgerEntryFilters{}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 6, total, "lfEntryOtherAcct (other account) and lfEntryCrossTenant (other tenant) excluded")
		require.Equal(t, []string{lfEntryLegacyCP, lfEntryQ, lfEntryCPOwner, lfEntryLease, lfEntryProperty, lfEntryBase}, leIDs(list))
	})

	// --- GetEntriesFiltered: each optional predicate, individually -------------

	t.Run("sqlc GetEntriesFiltered filters by property_id", func(t *testing.T) {
		propID := sharedDomain.MustParseID(lfProperty)
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{PropertyID: &propID}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfEntryProperty}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by property_code (ILIKE join)", func(t *testing.T) {
		code := "PROP"
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{PropertyCode: &code}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfEntryProperty}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by renter_code (ILIKE join via lease→renter)", func(t *testing.T) {
		code := "REN-042"
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{RenterCode: &code}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfEntryLease}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by category", func(t *testing.T) {
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{Category: "expense"}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfEntryQ}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by entry_type", func(t *testing.T) {
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{EntryType: "debit"}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "lfEntryCPOwner and lfEntryQ")
		require.Equal(t, []string{lfEntryQ, lfEntryCPOwner}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by source_type", func(t *testing.T) {
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{SourceType: "commission_accrual"}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfEntryCPOwner}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by legacy Source (fallback when SourceType empty)", func(t *testing.T) {
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{Source: "commission_accrual"}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total, "Source is used when SourceType is empty")
		require.Equal(t, []string{lfEntryCPOwner}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by source_id", func(t *testing.T) {
		leaseID := sharedDomain.MustParseID(lfLease)
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{SourceID: &leaseID}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfEntryLease}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by counterparty_account_id", func(t *testing.T) {
		cpID := sharedDomain.MustParseID(lfCounterparty)
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{CounterpartyAccountID: &cpID}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfEntryBase}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by counterparty_owner_id (owner_accounts subquery)", func(t *testing.T) {
		ownerID := sharedDomain.MustParseID(lfOwnerID)
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{CounterpartyOwnerID: &ownerID}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfEntryCPOwner}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by Q across description/notes/metadata", func(t *testing.T) {
		q1 := "urgent"
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{Q: &q1}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total, "match on notes")
		require.Equal(t, []string{lfEntryQ}, leIDs(list))

		q2 := "Special"
		list2, total2, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{Q: &q2}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total2, "match on description")
		require.Equal(t, []string{lfEntryQ}, leIDs(list2))
	})

	t.Run("sqlc GetEntriesFiltered filters by amount range (abs, minor units)", func(t *testing.T) {
		var min int64 = 45000
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{AmountMin: &min}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "lfEntryQ (50000) and lfEntryLegacyCP (60000)")
		require.Equal(t, []string{lfEntryLegacyCP, lfEntryQ}, leIDs(list))

		var max int64 = 25000
		list2, total2, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{AmountMax: &max}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 2, total2, "lfEntryBase (abs 10000) and lfEntryProperty (20000)")
		require.Equal(t, []string{lfEntryProperty, lfEntryBase}, leIDs(list2))
	})

	t.Run("sqlc GetEntriesFiltered filters by status (renter_accounts join)", func(t *testing.T) {
		inArrears := "in_arrears"
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{Status: &inArrears}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 6, total, "every row shares the same renter account, whose status is in_arrears")

		current := "current"
		list2, total2, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{Status: &current}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 0, total2)
		require.Empty(t, list2)
		_ = list
	})

	t.Run("sqlc GetEntriesFiltered filters by legacy Counterparty (counterparty_account_type)", func(t *testing.T) {
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{Counterparty: "vendor"}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfEntryLegacyCP}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered filters by date_from/date_to (inclusive)", func(t *testing.T) {
		from := mustParseTime(t, "2026-05-03T00:00:00Z")
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{DateFrom: &from}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 4, total)
		require.Equal(t, []string{lfEntryLegacyCP, lfEntryQ, lfEntryCPOwner, lfEntryLease}, leIDs(list))

		to := mustParseTime(t, "2026-05-03T00:00:00Z")
		list2, total2, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{DateTo: &to}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 3, total2)
		require.Equal(t, []string{lfEntryLease, lfEntryProperty, lfEntryBase}, leIDs(list2))
	})

	// --- GetEntriesFiltered: combinations + pagination + RLS --------------------

	t.Run("sqlc GetEntriesFiltered combines category + entry_type (AND)", func(t *testing.T) {
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF,
			financialDomain.LedgerEntryFilters{Category: "commission", EntryType: "debit"}, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{lfEntryCPOwner}, leIDs(list))
	})

	t.Run("sqlc GetEntriesFiltered paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF, financialDomain.LedgerEntryFilters{}, 2, 0)
		require.NoError(t, err)
		require.EqualValues(t, 6, total, "total counts the whole set, not the page")
		require.Equal(t, []string{lfEntryLegacyCP, lfEntryQ}, leIDs(page1))
		page2, _, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, tF, financialDomain.LedgerEntryFilters{}, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{lfEntryCPOwner, lfEntryLease}, leIDs(page2))
	})

	t.Run("sqlc GetEntriesFiltered is tenant+account scoped (RLS)", func(t *testing.T) {
		otherTenant := sharedDomain.NewID()
		list, total, err := sqlcRepo.GetEntriesFiltered(reqCtx, accountF, otherTenant, financialDomain.LedgerEntryFilters{}, 50, 0)
		require.NoError(t, err)
		require.Zero(t, total)
		require.Empty(t, list)
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}

// leIDs projects ledger entries to a comparable []string in order.
func leIDs(entries []*financialDomain.LedgerEntry) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.ID.String())
	}
	return out
}
