// Package sqlc_pilot — Phase-1 read migration: expenses.
//
// Drives repositories.NewExpenseRepository(gormDB, pilotPool) through its two
// migrated fixed-shape reads: GetByID (single row) and GetByStatementPeriod
// (fixed filter: bearer + tenant + bearer_type + incurred_date range + a
// hardcoded approved/paid status pair — NOT List's caller-supplied
// ExpenseFilter). Both take an explicit tenantID parameter and both queries
// also carry a tenant_id predicate — the same belt-and-suspenders posture as
// the GORM path's explicit "AND tenant_id = ?" filters, on top of RLS.
//
// Asserts the sqlc path maps the row correctly (Money amount/total_amount,
// nullable Money tax_amount, DATE incurred_date/due_date/paid_date, the
// receipts jsonb array, audit fields), honours RLS (cross-tenant GetByID → the
// expense_not_found DomainError), reproduces GetByStatementPeriod's fixed
// status/date/bearer filtering with ORDER BY incurred_date ASC, and matches
// the GORM path (parity).
//
// Also covers the aggregates wave: TotalByCategory, TotalByStatus,
// TotalByBearer, MonthlyTrend, TopVendors, PendingApprovalTotal,
// TotalByPropertyAndPeriod, CountByStatus — each asserted against a concrete
// expected value AND for sqlc==GORM parity on the same fixtures, plus a
// cross-tenant RLS check (tenant B fixtures must never surface in tenant A's
// aggregates). List and GetByPropertyID/GetByVendorID (paginated) are
// deliberately NOT exercised here — they stay on GORM (dynamic filter /
// pagination shapes, out of scope for this wave).
package sqlc_pilot

import (
	"context"
	"errors"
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
	expA1 = "eeee0001-0000-0000-0000-000000000001" // tenant A, full-field row (GetByID)
	expA2 = "eeee0001-0000-0000-0000-000000000002" // tenant A, all-NULL optionals (GetByID)
	expB1 = "eeee0002-0000-0000-0000-000000000001" // tenant B (cross-tenant negative assertion)

	expOwner      = "eeee0001-1000-0000-0000-000000000001" // bearer for the statement-period reads
	expOtherOwner = "eeee0001-1000-0000-0000-000000000002" // different bearer — excluded from the period read
	expProperty   = "eeee0001-1000-0000-0000-000000000003" // property_id on expA1 — distinct from expOwner so expA1
	expUnit       = "eeee0001-1000-0000-0000-000000000004" // doesn't accidentally satisfy the statement-period filter
	expLease      = "eeee0001-1000-0000-0000-000000000005"
	expSourceRef  = "eeee0001-1000-0000-0000-000000000006"
	expVendor     = "eeee0001-1000-0000-0000-000000000007"
	expApprover   = "eeee0001-1000-0000-0000-000000000008"
	expAccrualTxn = "eeee0001-1000-0000-0000-000000000009"
	expPaymentTxn = "eeee0001-1000-0000-0000-00000000000a"
	expReceipt1   = "eeee0001-2000-0000-0000-000000000001"
	expReceipt2   = "eeee0001-2000-0000-0000-000000000002"

	// GetByStatementPeriod fixtures — bearer expOwner, tenant A, period [2026-03-01, 2026-03-31].
	expStmtPaid      = "eeee0003-0000-0000-0000-000000000001" // 2026-03-05, paid → included
	expStmtApproved  = "eeee0003-0000-0000-0000-000000000002" // 2026-03-10, approved → included
	expStmtDraft     = "eeee0003-0000-0000-0000-000000000003" // 2026-03-15, draft → excluded (status)
	expStmtOutOfDate = "eeee0003-0000-0000-0000-000000000004" // 2026-04-01, approved → excluded (date range)
	expStmtOtherBear = "eeee0003-0000-0000-0000-000000000005" // 2026-03-20, approved, other bearer → excluded

	// Aggregates wave fixtures — window [2026-06-01, 2026-06-30], tenant A
	// unless noted. aggProperty/aggVendor1/aggVendor2 are grouping keys, not
	// expense rows themselves.
	aggProperty = "eeee0004-1000-0000-0000-000000000001"
	aggVendor1  = "eeee0004-1000-0000-0000-000000000002" // "Vendor One" — 2 rows, 15000 total
	aggVendor2  = "eeee0004-1000-0000-0000-000000000003" // "Vendor Two" — 1 row, 7000 total

	aggAppr1        = "eeee0004-0000-0000-0000-000000000001" // 06-05, repair/approved/owner, aggProperty, aggVendor1, 10000
	aggAppr2        = "eeee0004-0000-0000-0000-000000000002" // 06-10, repair/approved/owner, aggProperty, aggVendor1, 5000
	aggPaid1        = "eeee0004-0000-0000-0000-000000000003" // 06-15, utilities/paid/agency, aggVendor2, 7000
	aggPending1     = "eeee0004-0000-0000-0000-000000000004" // 06-20, maintenance/pending_approval/renter, 3000
	aggPending2     = "eeee0004-0000-0000-0000-000000000005" // 06-21, maintenance/pending_approval/owner, 2000
	aggVoided1      = "eeee0004-0000-0000-0000-000000000006" // 06-06, repair/voided/owner, aggProperty, aggVendor1, 99999 — must be excluded everywhere except TotalByStatus/CountByStatus
	aggOutOfRange   = "eeee0004-0000-0000-0000-000000000007" // 07-05, repair/approved/owner, 42000 — outside the [06-01,06-30] window
	aggTenantBInWin = "eeee0004-0000-0000-0000-000000000008" // tenant B, 06-10, repair/approved — must never surface in tenant A's aggregates
	aggTenantBPend  = "eeee0004-0000-0000-0000-000000000009" // tenant B, 06-21, pending_approval, 999999 — must never surface in tenant A's PendingApprovalTotal

	// MonthlyTrend fixtures — dated relative to CURRENT_DATE (not a fixed
	// 2026 literal) so the "last 1 month" window always contains them
	// regardless of when the suite runs, and never overlaps the fixed
	// 2026-06 window above.
	aggThisMonth1      = "eeee0004-0000-0000-0000-00000000000a" // this month + 5d, approved, 8000
	aggThisMonth2      = "eeee0004-0000-0000-0000-00000000000b" // this month +10d, paid, 2000
	aggThisMonthVoided = "eeee0004-0000-0000-0000-00000000000c" // this month +12d, voided, 50000 — must be excluded

	aggNoMatchProperty = "eeee0004-9999-0000-0000-000000000001" // no expense references this property — zero-result case

	// List fixtures — an isolated "travel" category so List's no-filter-within-
	// category total is exact regardless of how many other rows this file seeds.
	expListA        = "eeee0005-0000-0000-0000-000000000001" // 08-01, approved, owner, has property/vendor/source, 20000
	expListB        = "eeee0005-0000-0000-0000-000000000002" // 08-05, pending_approval, renter, manual, 5000
	expListC        = "eeee0005-0000-0000-0000-000000000003" // 08-10, rejected, owner, manual, 100000
	expListBearerX  = "eeee0005-1000-0000-0000-000000000001" // bearer shared by expListA/expListC
	expListProperty = "eeee0005-1000-0000-0000-000000000002"
	expListVendor   = "eeee0005-1000-0000-0000-000000000003"
	expListSource   = "eeee0005-1000-0000-0000-000000000004"
)

func TestExpenseSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_exp_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_exp_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE SCHEMA IF NOT EXISTS messaging`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		// Phase B (Bundle 3) writes: SaveEventOnTx inserts into
		// messaging.event_outbox atomically with the expense row — minimal
		// column set mirrors the real migration (see outbox_pgx_writer_test.go
		// for the same shape).
		`CREATE TABLE messaging.event_outbox (
		    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		    tenant_id          uuid NOT NULL,
		    aggregate_type     varchar(255) NOT NULL,
		    aggregate_id       uuid NOT NULL,
		    event_type         varchar(255) NOT NULL,
		    event_version      int NOT NULL DEFAULT 1,
		    payload            jsonb NOT NULL,
		    metadata           jsonb DEFAULT '{}',
		    created_at         timestamp NOT NULL DEFAULT now(),
		    published_at       timestamp NULL,
		    published_attempts int NOT NULL DEFAULT 0,
		    last_error         text NULL,
		    status             varchar(32) NOT NULL DEFAULT 'pending',
		    dead_lettered_at   timestamp NULL,
		    discard_reason     text NULL,
		    discarded_by       uuid NULL,
		    discarded_at       timestamp NULL
		)`,
		// Column list mirrors financial.expenses (schema.sql). sqlc's generated
		// query expands SELECT * into an explicit column list keyed by name, so
		// only the names/types need to match — not the physical column order.
		`CREATE TABLE financial.expenses (
		    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    category character varying(50) NOT NULL,
		    subcategory character varying(100),
		    description text NOT NULL,
		    reference character varying(255),
		    amount jsonb NOT NULL,
		    tax_amount jsonb,
		    total_amount jsonb NOT NULL,
		    bearer_type character varying(20) NOT NULL,
		    bearer_id uuid,
		    property_id uuid,
		    unit_id uuid,
		    lease_id uuid,
		    source_type character varying(20) NOT NULL DEFAULT 'manual',
		    source_id uuid,
		    vendor_id uuid,
		    vendor_name character varying(255),
		    status character varying(20) NOT NULL DEFAULT 'draft',
		    incurred_date date NOT NULL,
		    due_date date,
		    paid_date date,
		    approved_by uuid,
		    approved_at timestamptz,
		    rejected_by uuid,
		    rejected_at timestamptz,
		    rejection_note text,
		    accrual_transaction_id uuid,
		    payment_transaction_id uuid,
		    void_transaction_id uuid,
		    receipts jsonb NOT NULL DEFAULT '[]'::jsonb,
		    recurring_schedule_id uuid,
		    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
		    created_at timestamptz NOT NULL DEFAULT now(),
		    updated_at timestamptz NOT NULL DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid,
		    version integer NOT NULL DEFAULT 1,
		    purpose character varying(30) NOT NULL DEFAULT 'owner_cost',
		    funded_by character varying(20),
		    channel character varying(50),
		    channel_detail character varying(100),
		    payment_reference character varying(255),
		    recipient_type character varying(20),
		    recipient_name character varying(255),
		    CONSTRAINT chk_expenses_purpose CHECK (purpose IN ('owner_cost', 'paid_on_owner_behalf', 'renter_refund',
		        'reserve_held', 'rent_received_by_owner', 'agency_cost', 'renter_charge')),
		    CONSTRAINT chk_expenses_funded_by CHECK (funded_by IS NULL OR funded_by IN ('owner_funds', 'agency_advance', 'agency_loan')),
		    CONSTRAINT chk_expenses_recipient_type CHECK (recipient_type IS NULL OR recipient_type IN ('owner', 'third_party', 'vendor', 'renter'))
		)`,
		`ALTER TABLE financial.expenses ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.expenses FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.expenses
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, fully-populated row — exercises every mapped field.
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, subcategory, description, reference,
		     amount, tax_amount, total_amount, bearer_type, bearer_id,
		     property_id, unit_id, lease_id, source_type, source_id, vendor_id, vendor_name,
		     status, incurred_date, due_date, paid_date,
		     approved_by, approved_at, accrual_transaction_id, payment_transaction_id,
		     receipts, metadata, created_by, updated_by)
		    VALUES ('%s','%s','maintenance','Plumbing','Fix broken pipe','INV-REF-1',
		            '{"amount": 12000, "currency": "XOF"}'::jsonb, '{"amount": 1200, "currency": "XOF"}'::jsonb,
		            '{"amount": 13200, "currency": "XOF"}'::jsonb, 'owner','%s',
		            '%s','%s','%s','work_order','%s','%s','Acme Plumbing',
		            'approved', DATE '2026-01-01', DATE '2026-01-15', NULL,
		            '%s','2026-01-02T09:00:00Z','%s','%s',
		            '["%s","%s"]'::jsonb, '{"note":"full"}'::jsonb, '%s','%s')`,
			expA1, tenantA, expOwner,
			expProperty, expUnit, expLease, expSourceRef, expVendor,
			expApprover, expAccrualTxn, expPaymentTxn,
			expReceipt1, expReceipt2, actor, actor),

		// Tenant A, minimal row — every nullable column left NULL/default.
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description,
		     amount, total_amount, bearer_type, source_type, status, incurred_date,
		     created_by, updated_by)
		    VALUES ('%s','%s','office_supplies','Printer paper',
		            '{"amount": 500, "currency": "XOF"}'::jsonb, '{"amount": 500, "currency": "XOF"}'::jsonb,
		            'agency','manual','draft', DATE '2026-03-20', '%s','%s')`,
			expA2, tenantA, actor, actor),

		// Tenant B — cross-tenant negative assertion.
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description,
		     amount, total_amount, bearer_type, source_type, status, incurred_date,
		     created_by, updated_by)
		    VALUES ('%s','%s','office_supplies','Tenant B expense',
		            '{"amount": 900, "currency": "XOF"}'::jsonb, '{"amount": 900, "currency": "XOF"}'::jsonb,
		            'agency','manual','draft', DATE '2026-03-20', '%s','%s')`,
			expB1, tenantB, actor, actor),

		// GetByStatementPeriod fixtures: bearer expOwner, tenant A, period [03-01, 03-31].
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, bearer_id, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','repair','Paid within period','{"amount": 1000, "currency": "XOF"}'::jsonb,
		            '{"amount": 1000, "currency": "XOF"}'::jsonb,'owner','%s','manual','paid',
		            DATE '2026-03-05', '%s','%s')`,
			expStmtPaid, tenantA, expOwner, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, bearer_id, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','repair','Approved within period','{"amount": 2000, "currency": "XOF"}'::jsonb,
		            '{"amount": 2000, "currency": "XOF"}'::jsonb,'owner','%s','manual','approved',
		            DATE '2026-03-10', '%s','%s')`,
			expStmtApproved, tenantA, expOwner, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, bearer_id, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','repair','Draft within period — excluded by status','{"amount": 3000, "currency": "XOF"}'::jsonb,
		            '{"amount": 3000, "currency": "XOF"}'::jsonb,'owner','%s','manual','draft',
		            DATE '2026-03-15', '%s','%s')`,
			expStmtDraft, tenantA, expOwner, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, bearer_id, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','repair','Out of range — excluded by date','{"amount": 4000, "currency": "XOF"}'::jsonb,
		            '{"amount": 4000, "currency": "XOF"}'::jsonb,'owner','%s','manual','approved',
		            DATE '2026-04-01', '%s','%s')`,
			expStmtOutOfDate, tenantA, expOwner, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, bearer_id, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','repair','Different bearer — excluded','{"amount": 5000, "currency": "XOF"}'::jsonb,
		            '{"amount": 5000, "currency": "XOF"}'::jsonb,'owner','%s','manual','approved',
		            DATE '2026-03-20', '%s','%s')`,
			expStmtOtherBear, tenantA, expOtherOwner, actor, actor),

		// --- Aggregates wave fixtures ---------------------------------------

		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, property_id, source_type, vendor_id, vendor_name,
		     status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','repair','Agg approved 1','{"amount": 10000, "currency": "XOF"}'::jsonb,
		            '{"amount": 10000, "currency": "XOF"}'::jsonb,'owner','%s','manual','%s','Vendor One',
		            'approved', DATE '2026-06-05', '%s','%s')`,
			aggAppr1, tenantA, aggProperty, aggVendor1, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, property_id, source_type, vendor_id, vendor_name,
		     status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','repair','Agg approved 2','{"amount": 5000, "currency": "XOF"}'::jsonb,
		            '{"amount": 5000, "currency": "XOF"}'::jsonb,'owner','%s','manual','%s','Vendor One',
		            'approved', DATE '2026-06-10', '%s','%s')`,
			aggAppr2, tenantA, aggProperty, aggVendor1, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, source_type, vendor_id, vendor_name,
		     status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','utilities','Agg paid 1','{"amount": 7000, "currency": "XOF"}'::jsonb,
		            '{"amount": 7000, "currency": "XOF"}'::jsonb,'agency','manual','%s','Vendor Two',
		            'paid', DATE '2026-06-15', '%s','%s')`,
			aggPaid1, tenantA, aggVendor2, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','maintenance','Agg pending 1','{"amount": 3000, "currency": "XOF"}'::jsonb,
		            '{"amount": 3000, "currency": "XOF"}'::jsonb,'renter','manual',
		            'pending_approval', DATE '2026-06-20', '%s','%s')`,
			aggPending1, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','maintenance','Agg pending 2','{"amount": 2000, "currency": "XOF"}'::jsonb,
		            '{"amount": 2000, "currency": "XOF"}'::jsonb,'owner','manual',
		            'pending_approval', DATE '2026-06-21', '%s','%s')`,
			aggPending2, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, property_id, source_type, vendor_id, vendor_name,
		     status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','repair','Agg voided (must be excluded)','{"amount": 99999, "currency": "XOF"}'::jsonb,
		            '{"amount": 99999, "currency": "XOF"}'::jsonb,'owner','%s','manual','%s','Vendor One',
		            'voided', DATE '2026-06-06', '%s','%s')`,
			aggVoided1, tenantA, aggProperty, aggVendor1, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','repair','Agg out of window range','{"amount": 42000, "currency": "XOF"}'::jsonb,
		            '{"amount": 42000, "currency": "XOF"}'::jsonb,'owner','manual',
		            'approved', DATE '2026-07-05', '%s','%s')`,
			aggOutOfRange, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','repair','Tenant B — must not leak into tenant A aggregates','{"amount": 123456, "currency": "XOF"}'::jsonb,
		            '{"amount": 123456, "currency": "XOF"}'::jsonb,'owner','manual',
		            'approved', DATE '2026-06-10', '%s','%s')`,
			aggTenantBInWin, tenantB, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','maintenance','Tenant B pending — must not leak into tenant A PendingApprovalTotal','{"amount": 999999, "currency": "XOF"}'::jsonb,
		            '{"amount": 999999, "currency": "XOF"}'::jsonb,'owner','manual',
		            'pending_approval', DATE '2026-06-21', '%s','%s')`,
			aggTenantBPend, tenantB, actor, actor),

		// MonthlyTrend fixtures — dated off CURRENT_DATE so they always land
		// in "this month" regardless of when the suite runs.
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','software_subscription','Agg this month 1','{"amount": 8000, "currency": "XOF"}'::jsonb,
		            '{"amount": 8000, "currency": "XOF"}'::jsonb,'agency','manual',
		            'approved', (DATE_TRUNC('month', CURRENT_DATE) + INTERVAL '5 days')::date, '%s','%s')`,
			aggThisMonth1, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','software_subscription','Agg this month 2','{"amount": 2000, "currency": "XOF"}'::jsonb,
		            '{"amount": 2000, "currency": "XOF"}'::jsonb,'agency','manual',
		            'paid', (DATE_TRUNC('month', CURRENT_DATE) + INTERVAL '10 days')::date, '%s','%s')`,
			aggThisMonth2, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, amount, total_amount,
		     bearer_type, source_type, status, incurred_date, created_by, updated_by)
		    VALUES ('%s','%s','software_subscription','Agg this month voided (must be excluded)','{"amount": 50000, "currency": "XOF"}'::jsonb,
		            '{"amount": 50000, "currency": "XOF"}'::jsonb,'agency','manual',
		            'voided', (DATE_TRUNC('month', CURRENT_DATE) + INTERVAL '12 days')::date, '%s','%s')`,
			aggThisMonthVoided, tenantA, actor, actor),

		// --- List fixtures: isolated "travel" category ----------------------
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, reference, amount, total_amount,
		     bearer_type, bearer_id, property_id, vendor_id, source_type, source_id,
		     status, incurred_date, created_at, created_by, updated_by)
		    VALUES ('%s','%s','travel','Business trip','TRV-1','{"amount": 20000, "currency": "XOF"}'::jsonb,
		            '{"amount": 20000, "currency": "XOF"}'::jsonb,'owner','%s','%s','%s','recurring','%s',
		            'approved', DATE '2026-08-01', '2026-08-01T00:00:00Z'::timestamptz, '%s','%s')`,
			expListA, tenantA, expListBearerX, expListProperty, expListVendor, expListSource, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, reference, amount, total_amount,
		     bearer_type, source_type, status, incurred_date, created_at, created_by, updated_by)
		    VALUES ('%s','%s','travel','Local travel','TRV-2','{"amount": 5000, "currency": "XOF"}'::jsonb,
		            '{"amount": 5000, "currency": "XOF"}'::jsonb,'renter','manual',
		            'pending_approval', DATE '2026-08-05', '2026-08-05T00:00:00Z'::timestamptz, '%s','%s')`,
			expListB, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.expenses
		    (id, tenant_id, category, description, reference, amount, total_amount,
		     bearer_type, bearer_id, source_type, status, incurred_date, created_at, created_by, updated_by)
		    VALUES ('%s','%s','travel','Big trip','TRV-3','{"amount": 100000, "currency": "XOF"}'::jsonb,
		            '{"amount": 100000, "currency": "XOF"}'::jsonb,'owner','%s','manual',
		            'rejected', DATE '2026-08-10', '2026-08-10T00:00:00Z'::timestamptz, '%s','%s')`,
			expListC, tenantA, expListBearerX, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, messaging TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.expenses TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT ON messaging.event_outbox TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial, messaging TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.90q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.expenses FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON messaging.event_outbox FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, messaging FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial, messaging FROM %s`, loginRole),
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
	idA1 := sharedDomain.MustParseID(expA1)
	idA2 := sharedDomain.MustParseID(expA2)
	idB1 := sharedDomain.MustParseID(expB1)
	ownerID := sharedDomain.MustParseID(expOwner)

	tB := sharedDomain.MustParseID(tenantB)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewExpenseRepository(pool)

	t.Run("sqlc GetByID returns the caller's fully-mapped expense", func(t *testing.T) {
		e, err := sqlcRepo.GetByID(reqCtx, idA1, tA)
		require.NoError(t, err)
		require.NotNil(t, e)
		require.Equal(t, expA1, e.ID.String())
		require.Equal(t, tenantA, e.TenantID.String())
		require.Equal(t, financialDomain.ExpenseCategory("maintenance"), e.Category)
		require.Equal(t, "Plumbing", e.Subcategory)
		require.Equal(t, "Fix broken pipe", e.Description)
		require.Equal(t, "INV-REF-1", e.Reference)

		// Money amount/total_amount (NOT NULL jsonb) must decode.
		require.Equal(t, int64(12000), e.Amount.Amount)
		require.Equal(t, "XOF", e.Amount.Currency)
		require.Equal(t, int64(13200), e.TotalAmount.Amount)

		// Nullable Money tax_amount present ⇒ non-nil pointer.
		require.NotNil(t, e.TaxAmount, "tax_amount jsonb present ⇒ *Money non-nil")
		require.Equal(t, int64(1200), e.TaxAmount.Amount)

		require.Equal(t, financialDomain.ExpenseBearerType("owner"), e.BearerType)
		require.NotNil(t, e.BearerID)
		require.Equal(t, expOwner, e.BearerID.String())
		require.NotNil(t, e.PropertyID)
		require.Equal(t, expProperty, e.PropertyID.String())
		require.NotNil(t, e.UnitID)
		require.Equal(t, expUnit, e.UnitID.String())
		require.NotNil(t, e.LeaseID)
		require.Equal(t, expLease, e.LeaseID.String())
		require.Equal(t, financialDomain.ExpenseSourceType("work_order"), e.SourceType)
		require.NotNil(t, e.SourceID)
		require.Equal(t, expSourceRef, e.SourceID.String())
		require.NotNil(t, e.VendorID)
		require.Equal(t, expVendor, e.VendorID.String())
		require.Equal(t, "Acme Plumbing", e.VendorName)
		require.Equal(t, financialDomain.ExpenseStatus("approved"), e.Status)

		// DATE columns. incurred_date is deliberately OUTSIDE the
		// GetByStatementPeriod fixtures' [2026-03-01, 2026-03-31] window even
		// though this row shares bearer expOwner, so it can't accidentally
		// satisfy that query too.
		require.Equal(t, "2026-01-01", e.IncurredDate.Format("2006-01-02"))
		require.NotNil(t, e.DueDate)
		require.Equal(t, "2026-01-15", e.DueDate.Format("2006-01-02"))
		require.Nil(t, e.PaidDate, "NULL paid_date ⇒ nil")

		require.NotNil(t, e.ApprovedBy)
		require.Equal(t, expApprover, e.ApprovedBy.String())
		require.NotNil(t, e.ApprovedAt)
		require.Nil(t, e.RejectedBy)
		require.Nil(t, e.RejectedAt)
		require.Equal(t, "", e.RejectionNote)

		require.NotNil(t, e.AccrualTransactionID)
		require.Equal(t, expAccrualTxn, e.AccrualTransactionID.String())
		require.NotNil(t, e.PaymentTransactionID)
		require.Equal(t, expPaymentTxn, e.PaymentTransactionID.String())
		require.Nil(t, e.VoidTransactionID)

		// receipts jsonb array must decode via decodeExpenseReceipts.
		require.Len(t, e.Receipts, 2)
		require.Equal(t, expReceipt1, e.Receipts[0].String())
		require.Equal(t, expReceipt2, e.Receipts[1].String())

		require.Nil(t, e.RecurringScheduleID)
		require.NotNil(t, e.Metadata)
		require.Equal(t, actor, e.CreatedBy.String())
		require.Equal(t, actor, e.UpdatedBy.String())
	})

	t.Run("sqlc GetByID maps SQL NULLs to nil/zero (minimal row)", func(t *testing.T) {
		e, err := sqlcRepo.GetByID(reqCtx, idA2, tA)
		require.NoError(t, err)
		require.NotNil(t, e)
		require.Nil(t, e.TaxAmount, "NULL tax_amount ⇒ nil *Money")
		require.Nil(t, e.BearerID)
		require.Nil(t, e.PropertyID)
		require.Nil(t, e.UnitID)
		require.Nil(t, e.LeaseID)
		require.Nil(t, e.SourceID)
		require.Nil(t, e.VendorID)
		require.Equal(t, "", e.VendorName)
		require.Nil(t, e.DueDate)
		require.Nil(t, e.PaidDate)
		require.Nil(t, e.ApprovedBy)
		require.Nil(t, e.ApprovedAt)
		require.Empty(t, e.Receipts, "default '[]' ⇒ empty (non-nil) slice")
		require.NotNil(t, e.Metadata)
	})

	t.Run("sqlc GetByID cannot see another tenant's expense (RLS → not found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB1, tA)
		require.Error(t, err, "RLS + tenant_id predicate hide tenant B's row → the GORM path's not-found sentinel")
		require.Nil(t, got)
		var de *sharedDomain.DomainError
		require.True(t, errors.As(err, &de), "must be a DomainError")
		require.Equal(t, "expense_not_found", de.Type)
	})

	t.Run("sqlc GetByStatementPeriod returns approved+paid rows for the bearer within range, oldest first", func(t *testing.T) {
		list, err := sqlcRepo.GetByStatementPeriod(
			reqCtx, ownerID, tA, financialDomain.ExpenseBearerOwner,
			time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC),
		)
		require.NoError(t, err)
		require.Len(t, list, 2, "draft (status), out-of-range (date), and other-bearer rows must be excluded")
		require.Equal(t, expStmtPaid, list[0].ID.String(), "incurred_date ASC → 03-05 (paid) first")
		require.Equal(t, expStmtApproved, list[1].ID.String(), "03-10 (approved) second")
		require.Equal(t, int64(1000), list[0].Amount.Amount)
	})

	t.Run("sqlc GetByStatementPeriod returns empty for a bearer with no matching rows", func(t *testing.T) {
		otherID := sharedDomain.MustParseID(expOtherOwner)
		list, err := sqlcRepo.GetByStatementPeriod(
			reqCtx, otherID, tA, financialDomain.ExpenseBearerAgency,
			time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC),
		)
		require.NoError(t, err)
		require.Empty(t, list, "expOtherOwner's row on this bearer_type doesn't exist")
	})

	// --- Aggregates wave: TotalByCategory, TotalByStatus, TotalByBearer, ---
	// --- MonthlyTrend, TopVendors, PendingApprovalTotal,                 ---
	// --- TotalByPropertyAndPeriod, CountByStatus                        ---
	//
	// Window fixtures live at [2026-06-01, 2026-06-30] (aggAppr1/2, aggPaid1,
	// aggPending1/2, aggVoided1, aggOutOfRange, aggTenantBInWin/aggTenantBPend);
	// MonthlyTrend fixtures (aggThisMonth1/2/aggThisMonthVoided) are dated off
	// CURRENT_DATE instead, since MonthlyTrend computes its own window from
	// NOW() rather than taking caller-supplied bounds.
	aggFrom := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	aggTo := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)

	t.Run("sqlc TotalByCategory sums per category within the window, excluding voided", func(t *testing.T) {
		sqlcTotals, err := sqlcRepo.TotalByCategory(reqCtx, tA, aggFrom, aggTo)
		require.NoError(t, err)
		require.Equal(t, int64(15000), sqlcTotals[financialDomain.ExpenseCategory("repair")], "10000+5000, voided 99999 excluded")
		require.Equal(t, int64(5000), sqlcTotals[financialDomain.ExpenseCategory("maintenance")], "3000+2000 (pending rows still count — only voided is excluded)")
		require.Equal(t, int64(7000), sqlcTotals[financialDomain.ExpenseCategory("utilities")])

		tenantBTotals, err := sqlcRepo.TotalByCategory(database.ContextWithUserRole(ctx, "agency_admin"), tB, aggFrom, aggTo)
		require.NoError(t, err)
		require.Equal(t,
			map[financialDomain.ExpenseCategory]int64{"repair": 123456, "maintenance": 999999},
			tenantBTotals,
			"tenant B sees only its own two in-window rows (aggTenantBInWin, aggTenantBPend) — none of tenant A's 15000/5000/7000 leak in",
		)
	})

	t.Run("sqlc TotalByStatus sums per status within the window, INCLUDING voided", func(t *testing.T) {
		sqlcTotals, err := sqlcRepo.TotalByStatus(reqCtx, tA, aggFrom, aggTo)
		require.NoError(t, err)
		require.Equal(t, int64(15000), sqlcTotals[financialDomain.ExpenseStatus("approved")])
		require.Equal(t, int64(7000), sqlcTotals[financialDomain.ExpenseStatus("paid")])
		require.Equal(t, int64(5000), sqlcTotals[financialDomain.ExpenseStatus("pending_approval")])
		require.Equal(t, int64(99999), sqlcTotals[financialDomain.ExpenseStatus("voided")], "unlike TotalByCategory, voided is NOT excluded here")
	})

	t.Run("sqlc TotalByBearer sums per bearer_type within the window, excluding voided", func(t *testing.T) {
		sqlcTotals, err := sqlcRepo.TotalByBearer(reqCtx, tA, aggFrom, aggTo)
		require.NoError(t, err)
		require.Equal(t, int64(17000), sqlcTotals[financialDomain.ExpenseBearerType("owner")], "10000+5000+2000, voided owner row excluded")
		require.Equal(t, int64(7000), sqlcTotals[financialDomain.ExpenseBearerType("agency")])
		require.Equal(t, int64(3000), sqlcTotals[financialDomain.ExpenseBearerType("renter")])
	})

	t.Run("sqlc TopVendors ranks by total spend within the window, excluding voided and NULL vendor_id", func(t *testing.T) {
		sqlcEntries, err := sqlcRepo.TopVendors(reqCtx, tA, 10, aggFrom, aggTo)
		require.NoError(t, err)
		require.Len(t, sqlcEntries, 2, "vendor1 + vendor2 — aggPending1/2 (no vendor_id) excluded")
		require.Equal(t, aggVendor1, sqlcEntries[0].VendorID.String(), "vendor1 (15000) ranks above vendor2 (7000)")
		require.Equal(t, "Vendor One", sqlcEntries[0].VendorName)
		require.Equal(t, int64(15000), sqlcEntries[0].TotalAmount.Amount, "10000+5000, voided 99999 excluded")
		require.Equal(t, int64(2), sqlcEntries[0].Count)
		require.Equal(t, aggVendor2, sqlcEntries[1].VendorID.String())
		require.Equal(t, int64(7000), sqlcEntries[1].TotalAmount.Amount)
		require.Equal(t, int64(1), sqlcEntries[1].Count)
	})

	t.Run("sqlc PendingApprovalTotal counts+sums pending_approval across all time, scoped to tenant", func(t *testing.T) {
		sqlcCount, sqlcTotal, err := sqlcRepo.PendingApprovalTotal(reqCtx, tA)
		require.NoError(t, err)
		// +1/+5000 from expListB, the List "travel" pending_approval fixture added
		// below for the final deferred-reads phase.
		require.Equal(t, int64(3), sqlcCount)
		require.Equal(t, int64(10000), sqlcTotal, "3000+2000+5000; tenant B's 999999 pending row must not leak in")
	})

	t.Run("sqlc TotalByPropertyAndPeriod sums for one property within the window, excluding voided", func(t *testing.T) {
		propID := sharedDomain.MustParseID(aggProperty)
		sqlcTotal, sqlcCurrency, err := sqlcRepo.TotalByPropertyAndPeriod(reqCtx, propID, tA, aggFrom, aggTo)
		require.NoError(t, err)
		require.Equal(t, int64(15000), sqlcTotal, "10000+5000, voided 99999 excluded despite same property")
		require.Equal(t, "XOF", sqlcCurrency)
	})

	t.Run("sqlc TotalByPropertyAndPeriod returns zero/XOF when no expense matches", func(t *testing.T) {
		noMatchID := sharedDomain.MustParseID(aggNoMatchProperty)
		total, currency, err := sqlcRepo.TotalByPropertyAndPeriod(reqCtx, noMatchID, tA, aggFrom, aggTo)
		require.NoError(t, err)
		require.Equal(t, int64(0), total, "ungrouped SUM over zero rows is SQL NULL; COALESCE must bring it to 0, not panic pgx's Scan")
		require.Equal(t, "XOF", currency)
	})

	t.Run("sqlc CountByStatus counts every tenant-A row regardless of date, matching GORM", func(t *testing.T) {
		sqlcCounts, err := sqlcRepo.CountByStatus(reqCtx, tA)
		require.NoError(t, err)
		// +1 approved/+1 pending_approval/+1 rejected from the List "travel" fixtures
		// (expListA/expListB/expListC) added below for the final deferred-reads phase.
		require.Equal(t, int64(9), sqlcCounts[financialDomain.ExpenseStatus("approved")])
		require.Equal(t, int64(2), sqlcCounts[financialDomain.ExpenseStatus("draft")])
		require.Equal(t, int64(3), sqlcCounts[financialDomain.ExpenseStatus("paid")])
		require.Equal(t, int64(3), sqlcCounts[financialDomain.ExpenseStatus("pending_approval")])
		require.Equal(t, int64(1), sqlcCounts[financialDomain.ExpenseStatus("rejected")])
		require.Equal(t, int64(2), sqlcCounts[financialDomain.ExpenseStatus("voided")])
	})

	t.Run("sqlc MonthlyTrend buckets the current month, excluding voided, matching GORM", func(t *testing.T) {
		sqlcTrend, err := sqlcRepo.MonthlyTrend(reqCtx, tA, 1)
		require.NoError(t, err)
		require.Len(t, sqlcTrend, 1, "months=1 → only the current calendar month bucket")
		point := sqlcTrend[0]
		require.Equal(t, time.Now().UTC().Format("2006-01"), point.Month)
		require.Equal(t, int64(10000), point.TotalAmount.Amount, "8000+2000, voided 50000 excluded")
		require.Equal(t, "XOF", point.TotalAmount.Currency)
		require.Equal(t, int64(2), point.Count)
	})

	// --- List: final deferred-reads phase (13 optional predicates + pagination) -
	// Scoped to category=travel throughout so the expected totals are exact
	// regardless of any other fixture this file seeds elsewhere.
	travel := financialDomain.ExpenseCategory("travel")

	t.Run("sqlc List with only the category filter returns the isolated travel rows, incurred_date DESC", func(t *testing.T) {
		list, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.ExpenseFilter{Category: &travel}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 3, total)
		require.Equal(t, []string{expListC, expListB, expListA}, expIDs(list))
	})

	t.Run("sqlc List filters by bearer_type within category", func(t *testing.T) {
		bt := financialDomain.ExpenseBearerOwner
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, BearerType: &bt}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "expListA and expListC are owner-borne")
		require.Equal(t, []string{expListC, expListA}, expIDs(list))
	})

	t.Run("sqlc List filters by bearer_id within category", func(t *testing.T) {
		bearer := sharedDomain.MustParseID(expListBearerX)
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, BearerID: &bearer}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total)
		require.Equal(t, []string{expListC, expListA}, expIDs(list))
	})

	t.Run("sqlc List filters by property_id within category", func(t *testing.T) {
		propID := sharedDomain.MustParseID(expListProperty)
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, PropertyID: &propID}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{expListA}, expIDs(list))
	})

	t.Run("sqlc List filters by vendor_id within category", func(t *testing.T) {
		vendID := sharedDomain.MustParseID(expListVendor)
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, VendorID: &vendID}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{expListA}, expIDs(list))
	})

	t.Run("sqlc List filters by status within category", func(t *testing.T) {
		st := financialDomain.ExpenseStatusRejected
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, Status: &st}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{expListC}, expIDs(list))
	})

	t.Run("sqlc List filters by source_type + source_id within category", func(t *testing.T) {
		srcType := financialDomain.ExpenseSourceRecurring
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, SourceType: &srcType}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{expListA}, expIDs(list))

		srcID := sharedDomain.MustParseID(expListSource)
		list2, total2, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, SourceID: &srcID}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total2)
		require.Equal(t, []string{expListA}, expIDs(list2))
	})

	t.Run("sqlc List filters by incurred date range within category (inclusive)", func(t *testing.T) {
		from := time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, IncurredFrom: &from}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "expListB (08-05) and expListC (08-10)")
		require.Equal(t, []string{expListC, expListB}, expIDs(list))

		to := time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)
		list2, total2, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, IncurredTo: &to}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total2, "expListA (08-01) and expListB (08-05)")
		require.Equal(t, []string{expListB, expListA}, expIDs(list2))
	})

	t.Run("sqlc List filters by min/max amount within category (currency-aware conversion)", func(t *testing.T) {
		min := 10000.0 // major units; XOF exponent=0 → minor units == major units
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, MinAmount: &min}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "expListA (20000) and expListC (100000)")
		require.Equal(t, []string{expListC, expListA}, expIDs(list))

		max := 10000.0
		list2, total2, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, MaxAmount: &max}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total2, "only expListB (5000)")
		require.Equal(t, []string{expListB}, expIDs(list2))
	})

	t.Run("sqlc List filters by search across description/reference within category", func(t *testing.T) {
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, Search: "big"}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total, "case-insensitive match on description")
		require.Equal(t, []string{expListC}, expIDs(list))

		list2, total2, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.ExpenseFilter{Category: &travel, Search: "TRV-2"}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total2, "match on reference")
		require.Equal(t, []string{expListB}, expIDs(list2))
	})

	t.Run("sqlc List paginates within category", func(t *testing.T) {
		page1, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.ExpenseFilter{Category: &travel}, 1, 2)
		require.NoError(t, err)
		require.EqualValues(t, 3, total, "total counts the whole set, not the page")
		require.Equal(t, []string{expListC, expListB}, expIDs(page1))
		page2, _, err := sqlcRepo.List(reqCtx, tA, financialDomain.ExpenseFilter{Category: &travel}, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{expListA}, expIDs(page2))
	})

	t.Run("sqlc List is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		list, _, err := sqlcRepo.List(reqCtx, tA, financialDomain.ExpenseFilter{Category: &travel}, 1, 50)
		require.NoError(t, err)
		for _, e := range list {
			require.Equal(t, tenantA, e.TenantID.String(), "no tenant-B row may leak in")
		}
	})

	// --- Writes (Phase B, Bundle 3): Create + Update over the same RLS-fenced
	// pool ---------------------------------------------------------------------
	// execRole already holds INSERT/UPDATE/DELETE on financial.expenses (see the
	// setup grants above), so the write path is exercised on the SAME
	// container/schema/pool as the reads — no second testcontainer needed.
	// GORM-vs-pgx parity coverage was removed with the GORM implementation;
	// there is nothing left to compare against.

	t.Run("sqlc Create persists a fully-mapped row with its event, tenant-scoped (RLS)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		e, err := financialDomain.NewExpense(
			newTenant, createdBy,
			financialDomain.CategoryMaintenance, "Write path test expense",
			sharedDomain.Money{Amount: 12345, Currency: "XOF"},
			financialDomain.ExpenseBearerAgency,
			financialDomain.ExpenseSourceManual,
			time.Now().UTC().Add(-time.Hour),
		)
		require.NoError(t, err)

		require.NoError(t, sqlcRepo.Create(reqCtx, e, e.GetEvents()), "pgx Create must succeed")

		got, err := sqlcRepo.GetByID(reqCtx, e.ID, newTenant)
		require.NoError(t, err, "the written row must be readable back by its own tenant")
		require.Equal(t, e.ID.String(), got.ID.String())
		require.Equal(t, newTenant.String(), got.TenantID.String())
		require.Equal(t, financialDomain.CategoryMaintenance, got.Category)
		require.Equal(t, financialDomain.ExpenseStatusDraft, got.Status)
		require.Equal(t, int64(12345), got.Amount.Amount)
		require.Equal(t, "XOF", got.Amount.Currency)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())
		require.Empty(t, got.Receipts)

		// The ExpenseCreatedEvent must have landed in the outbox atomically
		// with the row (same pgx transaction — SaveEventOnTx).
		var outboxCount int
		adminErr := adminDB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = $1`, e.ID.String(),
		).Scan(&outboxCount)
		require.NoError(t, adminErr)
		require.Equal(t, 1, outboxCount, "ExpenseCreatedEvent must be persisted to the outbox atomically with the row")

		// RLS: another tenant must not see the just-written row.
		_, err = sqlcRepo.GetByID(reqCtx, e.ID, sharedDomain.NewID())
		require.Error(t, err, "a different tenant must not read the written row (RLS)")
	})

	t.Run("sqlc Update persists a status transition and stamps updated_at, readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		e, err := financialDomain.NewExpense(
			newTenant, createdBy,
			financialDomain.CategoryOfficeSupplies, "Update path test expense",
			sharedDomain.Money{Amount: 5000, Currency: "XOF"},
			financialDomain.ExpenseBearerAgency,
			financialDomain.ExpenseSourceManual,
			time.Now().UTC().Add(-time.Hour),
		)
		require.NoError(t, err)
		require.NoError(t, sqlcRepo.Create(reqCtx, e, e.GetEvents()))

		loaded, err := sqlcRepo.GetByID(reqCtx, e.ID, newTenant)
		require.NoError(t, err)
		beforeUpdatedAt := loaded.UpdatedAt

		require.NoError(t, loaded.Submit())
		require.NoError(t, sqlcRepo.Update(reqCtx, loaded, loaded.GetEvents()), "pgx Update must succeed")

		updated, err := sqlcRepo.GetByID(reqCtx, e.ID, newTenant)
		require.NoError(t, err)
		require.Equal(t, financialDomain.ExpenseStatusPendingApproval, updated.Status)
		require.True(t, updated.UpdatedAt.After(beforeUpdatedAt) || updated.UpdatedAt.Equal(beforeUpdatedAt),
			"updated_at must be stamped to now() by the pgx writer (GORM's autoUpdateTime equivalent)")

		var outboxCount int
		adminErr := adminDB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = $1 AND event_type = 'expense.submitted'`,
			e.ID.String(),
		).Scan(&outboxCount)
		require.NoError(t, adminErr)
		require.Equal(t, 1, outboxCount, "ExpenseSubmittedEvent must be persisted to the outbox atomically with the row")
	})

	t.Run("sqlc Create and Update round-trip the statement-line attributes", func(t *testing.T) {
		newTenant := sharedDomain.NewID()

		e, err := financialDomain.NewExpense(
			newTenant, sharedDomain.NewID(),
			financialDomain.CategoryGardening, "Avance (Travaux de jardinage)",
			sharedDomain.Money{Amount: 117500, Currency: "XOF"},
			financialDomain.ExpenseBearerOwner,
			financialDomain.ExpenseSourceImport,
			time.Now().UTC().Add(-time.Hour),
		)
		require.NoError(t, err)
		require.NoError(t, e.SetLineAttributes(financialDomain.LineAttributes{
			FundedBy: financialDomain.FundedByAgencyAdvance, Channel: "mobile_money", ChannelDetail: "Wave",
			PaymentReference: "WV-1", RecipientType: financialDomain.RecipientVendor, RecipientName: "Jardinier",
		}))
		require.NoError(t, sqlcRepo.Create(reqCtx, e, e.GetEvents()))

		got, err := sqlcRepo.GetByID(reqCtx, e.ID, newTenant)
		require.NoError(t, err)
		require.Equal(t, e.LineAttributes(), got.LineAttributes())
		require.Equal(t, financialDomain.PurposeOwnerCost, got.Purpose)

		require.NoError(t, got.SetLineAttributes(financialDomain.LineAttributes{
			Purpose: financialDomain.PurposeRenterRefund, RecipientType: financialDomain.RecipientRenter,
			RecipientName: "Mme IRIE LOU", Channel: "cash",
		}))
		require.NoError(t, sqlcRepo.Update(reqCtx, got, nil))

		updated, err := sqlcRepo.GetByID(reqCtx, e.ID, newTenant)
		require.NoError(t, err)
		require.Equal(t, financialDomain.PurposeRenterRefund, updated.Purpose)
		require.Equal(t, financialDomain.FundedByOwnerFunds, updated.FundedBy)
		require.Equal(t, financialDomain.RecipientRenter, updated.RecipientType)
		require.Equal(t, "", updated.PaymentReference)
	})

	t.Run("sqlc Update on an unknown id/tenant returns expense_not_found_or_stale and saves no event", func(t *testing.T) {
		ghost, err := financialDomain.NewExpense(
			sharedDomain.NewID(), sharedDomain.NewID(),
			financialDomain.CategoryOther, "Never persisted",
			sharedDomain.Money{Amount: 1, Currency: "XOF"},
			financialDomain.ExpenseBearerAgency,
			financialDomain.ExpenseSourceManual,
			time.Now().UTC().Add(-time.Hour),
		)
		require.NoError(t, err)
		require.NoError(t, ghost.Submit())

		err = sqlcRepo.Update(reqCtx, ghost, ghost.GetEvents())
		require.Error(t, err)
		var de *sharedDomain.DomainError
		require.True(t, errors.As(err, &de))
		require.Equal(t, "expense_not_found_or_stale", de.Type)

		var outboxCount int
		adminErr := adminDB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = $1`, ghost.ID.String(),
		).Scan(&outboxCount)
		require.NoError(t, adminErr)
		require.Equal(t, 0, outboxCount, "no event may be saved for an update that matched zero rows")
	})

	t.Run("sqlc Delete removes the row, subsequent GetByID returns expense_not_found", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		e, err := financialDomain.NewExpense(
			newTenant, createdBy,
			financialDomain.CategoryOther, "Delete path test expense",
			sharedDomain.Money{Amount: 100, Currency: "XOF"},
			financialDomain.ExpenseBearerAgency,
			financialDomain.ExpenseSourceManual,
			time.Now().UTC().Add(-time.Hour),
		)
		require.NoError(t, err)
		require.NoError(t, sqlcRepo.Create(reqCtx, e, e.GetEvents()))

		require.NoError(t, sqlcRepo.Delete(reqCtx, e.ID, newTenant))

		_, err = sqlcRepo.GetByID(reqCtx, e.ID, newTenant)
		require.Error(t, err)
		var de *sharedDomain.DomainError
		require.True(t, errors.As(err, &de))
		require.Equal(t, "expense_not_found", de.Type)
	})
}

// expIDs projects expenses to a comparable []string in order.
func expIDs(list []*financialDomain.Expense) []string {
	out := make([]string, 0, len(list))
	for _, e := range list {
		out = append(out, e.ID.String())
	}
	return out
}
