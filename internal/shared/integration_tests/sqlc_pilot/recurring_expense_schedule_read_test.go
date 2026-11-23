// Package sqlc_pilot — recurring_expense_schedules (RecurringExpenseScheduleRepository,
// GORM removed entirely — Phase B).
//
// Drives repositories.NewRecurringExpenseScheduleRepository(pilotPool)
// through its reads, which have DIFFERENT tenancy postures:
//
//	GetByID           — tenant-scoped (RunInTenantTx): returns the caller's own
//	                    schedule fully mapped (Money amount, nullable Money
//	                    tax_amount, DATE start/end, audit); a cross-tenant id is
//	                    hidden by RLS → NotFound, matching the GORM path.
//	GetDueForGeneration — the cross-tenant scheduler sweep (RunInSystemTx /
//	                    plain GORM connection): active schedules whose
//	                    next_generation_date has arrived, oldest first, across
//	                    all tenants; excludes non-active and not-yet-due rows;
//	                    honours limit.
//
// RLS fix for the sweep: financial.recurring_expense_schedules has FORCE ROW
// LEVEL SECURITY with a strict tenant_isolation policy and no NULL-tenant escape.
// Under RunInSystemTx / RunInSystemContext (no tenant GUC) the policy sees NULL
// and would return zero rows for any execution role that does not bypass RLS —
// the pre-existing prod limitation (docs/proposals/architecture/gorm-exit/gorm-to-sqlc-drift-backlog.md
// item 4). Both GetDueForGeneration read paths are routed through the
// financial.list_due_recurring_expense_schedules SECURITY DEFINER function
// (migration 20260907185609), which bypasses RLS at the function-call boundary
// regardless of the caller's role. This test proves the fix under THREE
// execution postures:
//
//   - execRole (NOBYPASSRLS, SET LOCAL ROLE via RunInSystemTx/sqlc): the sweep
//     now sees cross-tenant rows, where a bare RLS-scoped query would not.
//   - sysRole (BYPASSRLS): sanity baseline, matches dev's superuser posture.
//   - noGrantRole (a plain LOGIN role with EXECUTE on the function but NO
//     direct table grants — reproducing prod's "maagi_app pool cannot even
//     reach the table after the direct-grant revoke" scenario), connected to
//     directly via its own pgx pool with executionRole cleared (no SET LOCAL
//     ROLE — the connection's own role IS the constrained one): it still sees
//     cross-tenant rows via the function, while a raw SELECT against the
//     table from the same role is denied outright.
//
// Create/GetByID/Update/Delete (Phase B write path) are exercised further
// down — GORM-vs-pgx parity coverage was removed with the GORM
// implementation; there is nothing left to compare against.
package sqlc_pilot

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

const (
	resA1 = "dddd0001-0000-0000-0000-000000000001" // tenant A, active, due T-2h, full fields
	resA2 = "dddd0001-0000-0000-0000-000000000002" // tenant A, active, NOT due (T+24h), all-NULL optionals
	resA3 = "dddd0001-0000-0000-0000-000000000003" // tenant A, paused, due T-1h (excluded by status)
	resB1 = "dddd0002-0000-0000-0000-000000000001" // tenant B, active, due exactly at T (<= boundary)

	resProperty = "0000000d-0000-0000-0000-0000000000d1"
	resSweepNow = "2026-06-01T12:00:00Z"

	// Final deferred-reads phase: List's dynamic-filter fixtures. All three are
	// tenant A, with a next_generation_date far past resSweepNow so none of
	// them are picked up by the GetDueForGeneration sweep assertions above —
	// only List's filter combinations exercise them.
	resListLandscaping = "dddd0001-0000-0000-0000-000000000004" // active, quarterly, vendor=resListVendor
	resListPestControl = "dddd0001-0000-0000-0000-000000000005" // paused, annually, property=resListProperty
	resListSearchTerm  = "dddd0001-0000-0000-0000-000000000006" // completed, monthly, name contains "Zephyr"

	resListVendor   = "0000000d-0000-0000-0000-0000000000e1"
	resListProperty = "0000000d-0000-0000-0000-0000000000e2"
)

func TestRecurringExpenseScheduleSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_res_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_res_app_" + suffix // NOBYPASSRLS: tenant-scoped reads
	sysRole := "sqlc_res_sys_" + suffix  // BYPASSRLS: cross-tenant sweep

	// noGrantRole: a plain LOGIN role reproducing prod's "maagi_app pool cannot
	// even reach the table after the direct-grant revoke" scenario — it gets
	// EXECUTE on the SECURITY DEFINER function but NO direct grant on
	// financial.recurring_expense_schedules at all. The GORM path
	// (pilotPool=nil) connects directly as this role, with no SET ROLE / tx
	// wrapping, exactly like repositories.getDueForGenerationGORM's r.db pool.
	noGrantRole := "sqlc_res_gorm_" + suffix
	noGrantPwd := "pwd_" + noGrantRole

	// ins builds a full INSERT. taxExpr/endExpr/propExpr are raw SQL fragments so
	// each row can supply a value or NULL for the nullable columns.
	ins := func(id, tenant, status, nextGen, taxExpr, endExpr, propExpr string) string {
		return fmt.Sprintf(`INSERT INTO financial.recurring_expense_schedules
		    (id, tenant_id, name, description, category, bearer_type, property_id,
		     amount, tax_amount, frequency, start_date, end_date, next_generation_date,
		     auto_approve, status, failure_count, generated_count, metadata,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','Monthly fire insurance','Fire insurance premium',
		            'insurance','agency', %s,
		            '%s'::jsonb, %s, 'monthly', DATE '2026-01-01', %s, '%s'::timestamptz,
		            true, '%s', 0, 0, '{"source":"test"}'::jsonb,
		            NOW(), NOW(), '%s','%s', 1)`,
			id, tenant, propExpr, moneyXOF, taxExpr, endExpr, nextGen, status, actor, actor)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.recurring_expense_schedules (
		    id                        UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id                 UUID NOT NULL,
		    name                      VARCHAR(255) NOT NULL,
		    description               TEXT NOT NULL,
		    category                  VARCHAR(50) NOT NULL,
		    bearer_type               VARCHAR(20) NOT NULL,
		    bearer_id                 UUID,
		    property_id               UUID,
		    vendor_id                 UUID,
		    amount                    JSONB NOT NULL,
		    tax_amount                JSONB,
		    frequency                 VARCHAR(20) NOT NULL,
		    start_date                DATE NOT NULL,
		    end_date                  DATE,
		    next_generation_date      TIMESTAMPTZ NOT NULL,
		    last_generated_at         TIMESTAMPTZ,
		    last_generated_expense_id UUID,
		    auto_approve              BOOLEAN NOT NULL DEFAULT false,
		    status                    VARCHAR(20) NOT NULL DEFAULT 'active',
		    failure_count             INTEGER NOT NULL DEFAULT 0,
		    last_failure_at           TIMESTAMPTZ,
		    last_failure_reason       TEXT,
		    paused_at                 TIMESTAMPTZ,
		    paused_reason             TEXT,
		    generated_count           INTEGER NOT NULL DEFAULT 0,
		    metadata                  JSONB NOT NULL DEFAULT '{}'::jsonb,
		    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		    created_by                UUID NOT NULL,
		    updated_by                UUID NOT NULL,
		    version                   INTEGER NOT NULL DEFAULT 1
		)`,
		`ALTER TABLE financial.recurring_expense_schedules ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.recurring_expense_schedules FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.recurring_expense_schedules
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// The fix under test: a SECURITY DEFINER function mirroring
		// migration 20260907185609 (financial.list_due_recurring_expense_schedules).
		// Owned by the container superuser (testuser), it bypasses RLS at the
		// function-call boundary for ANY caller with EXECUTE, independent of
		// BYPASSRLS or direct table grants.
		`CREATE OR REPLACE FUNCTION financial.list_due_recurring_expense_schedules(
		    p_as_of TIMESTAMPTZ, p_limit INTEGER
		) RETURNS SETOF financial.recurring_expense_schedules
		    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, financial
		    AS $$
		    SELECT * FROM financial.recurring_expense_schedules
		    WHERE status = 'active' AND next_generation_date <= p_as_of
		    ORDER BY next_generation_date ASC
		    LIMIT p_limit;
		    $$`,

		// Tenant A: full-field due row, a not-yet-due row, a paused (excluded) row.
		ins(resA1, tenantA, "active", "2026-06-01T10:00:00Z",
			`'`+moneyBig+`'::jsonb`, `DATE '2026-12-31'`, `'`+resProperty+`'`),
		ins(resA2, tenantA, "active", "2026-06-02T12:00:00Z", `NULL`, `NULL`, `NULL`),
		ins(resA3, tenantA, "paused", "2026-06-01T11:00:00Z", `NULL`, `NULL`, `NULL`),
		// Tenant B: a due row exactly at the boundary, for the cross-tenant sweep.
		ins(resB1, tenantB, "active", "2026-06-01T12:00:00Z", `NULL`, `NULL`, `NULL`),

		// Final deferred-reads phase: List's dynamic-filter fixtures (tenant A).
		// next_generation_date is 2027-01-01 — well past resSweepNow — so none
		// of these are ever picked up by the GetDueForGeneration assertions.
		fmt.Sprintf(`INSERT INTO financial.recurring_expense_schedules
		    (id, tenant_id, name, description, category, bearer_type, vendor_id,
		     amount, frequency, start_date, next_generation_date, status,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','Quarterly landscaping service','Landscaping','maintenance','vendor','%s',
		            '%s'::jsonb, 'quarterly', DATE '2026-01-01', '2027-01-01T00:00:00Z'::timestamptz, 'active',
		            NOW(), NOW(), '%s','%s', 1)`,
			resListLandscaping, tenantA, resListVendor, moneyXOF, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.recurring_expense_schedules
		    (id, tenant_id, name, description, category, bearer_type, property_id,
		     amount, frequency, start_date, next_generation_date, status,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','Annual pest control service','Pest control','maintenance','agency','%s',
		            '%s'::jsonb, 'annually', DATE '2026-01-01', '2027-01-01T00:00:00Z'::timestamptz, 'paused',
		            NOW(), NOW(), '%s','%s', 1)`,
			resListPestControl, tenantA, resListProperty, moneyXOF, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.recurring_expense_schedules
		    (id, tenant_id, name, description, category, bearer_type,
		     amount, frequency, start_date, next_generation_date, status,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','Unique Zephyr Contract','Search-match fixture','other','agency',
		            '%s'::jsonb, 'monthly', DATE '2026-01-01', '2027-01-01T00:00:00Z'::timestamptz, 'completed',
		            NOW(), NOW(), '%s','%s', 1)`,
			resListSearchTerm, tenantA, moneyXOF, actor, actor),

		// execRole: NOBYPASSRLS — enforces tenant isolation for GetByID; also
		// used to prove the sweep now works cross-tenant via the function.
		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.recurring_expense_schedules TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION financial.list_due_recurring_expense_schedules(TIMESTAMPTZ, INTEGER) TO %s`, execRole),
		// sysRole: BYPASSRLS — lets the cross-tenant sweep span tenants (dev parity baseline).
		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER BYPASSRLS`, sysRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, sysRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.recurring_expense_schedules TO %s`, sysRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, sysRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION financial.list_due_recurring_expense_schedules(TIMESTAMPTZ, INTEGER) TO %s`, sysRole),
		// loginRole connects; SET LOCAL ROLE switches between the two above.
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, sysRole, loginRole),

		// noGrantRole: plain LOGIN, NOBYPASSRLS, NO direct table grant — only
		// USAGE on the schema (to resolve the function's qualified name) and
		// EXECUTE on the function. Reproduces prod's revoked-direct-grants
		// posture for the GORM path's bare connection pool.
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER PASSWORD '%s'`, noGrantRole, noGrantPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA financial TO %s`, noGrantRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION financial.list_due_recurring_expense_schedules(TIMESTAMPTZ, INTEGER) TO %s`, noGrantRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.70q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.recurring_expense_schedules FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON financial.recurring_expense_schedules FROM %s`, sysRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, sysRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA financial FROM %s`, noGrantRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, execRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, sysRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, noGrantRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	prevRole := database.GetExecutionRole()
	defer database.SetExecutionRole(prevRole)

	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	pool, err := database.NewPilotPgxPool(ctx, loginDSN)
	require.NoError(t, err, "failed to open pilot pgx pool")
	defer pool.Close()

	tA := sharedDomain.MustParseID(tenantA)
	idA1 := sharedDomain.MustParseID(resA1)
	idA2 := sharedDomain.MustParseID(resA2)
	idB1 := sharedDomain.MustParseID(resB1)

	sweepNow, err := time.Parse(time.RFC3339, resSweepNow)
	require.NoError(t, err)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewRecurringExpenseScheduleRepository(pool)

	// --- Tenant-scoped reads run under the NOBYPASSRLS execRole -----------------
	database.SetExecutionRole(execRole)

	t.Run("sqlc GetByID returns the caller's fully-mapped schedule", func(t *testing.T) {
		s, err := sqlcRepo.GetByID(reqCtx, idA1, tA)
		require.NoError(t, err)
		require.NotNil(t, s)
		require.Equal(t, resA1, s.ID.String())
		require.Equal(t, tenantA, s.TenantID.String())
		require.Equal(t, financialDomain.ExpenseCategory("insurance"), s.Category)
		require.Equal(t, financialDomain.ExpenseBearerType("agency"), s.BearerType)
		require.Equal(t, financialDomain.ExpenseFrequencyMonthly, s.Frequency)
		require.Equal(t, financialDomain.RecurringExpenseScheduleStatusActive, s.Status)
		require.True(t, s.AutoApprove)

		// Money amount (NOT NULL jsonb) must decode.
		require.Equal(t, int64(80000), s.Amount.Amount)
		require.Equal(t, "XOF", s.Amount.Currency)

		// Nullable Money tax_amount present ⇒ non-nil pointer.
		require.NotNil(t, s.TaxAmount, "tax_amount jsonb present ⇒ *Money non-nil")
		require.Equal(t, int64(125000), s.TaxAmount.Amount)

		// DATE columns.
		require.Equal(t, "2026-01-01", s.StartDate.Format("2006-01-02"))
		require.NotNil(t, s.EndDate, "end_date present ⇒ non-nil")
		require.Equal(t, "2026-12-31", s.EndDate.Format("2006-01-02"))

		// next_generation_date (timestamptz) mapped.
		require.Equal(t, "2026-06-01T10:00:00Z", s.NextGenerationDate.UTC().Format(time.RFC3339))

		// Optional uuid + audit.
		require.NotNil(t, s.PropertyID)
		require.Equal(t, resProperty, s.PropertyID.String())
		require.Equal(t, actor, s.CreatedBy.String())
		require.NotNil(t, s.Metadata)
	})

	t.Run("sqlc GetByID maps SQL NULLs to nil (tax_amount / end_date / property_id)", func(t *testing.T) {
		s, err := sqlcRepo.GetByID(reqCtx, idA2, tA)
		require.NoError(t, err)
		require.NotNil(t, s)
		require.Nil(t, s.TaxAmount, "NULL tax_amount ⇒ nil *Money")
		require.Nil(t, s.EndDate, "NULL end_date ⇒ nil *time.Time")
		require.Nil(t, s.PropertyID, "NULL property_id ⇒ nil *ID")
	})

	t.Run("sqlc GetByID cross-tenant → NotFound (RLS)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB1, tA)
		require.Error(t, err, "RLS hides tenant B's row → NotFound, matching the GORM path")
		require.Nil(t, got)
	})

	// --- Final deferred-reads phase: List (dynamic filters) ---------------------
	// Tenant A has 6 rows total: resA1, resA2, resA3, resListLandscaping,
	// resListPestControl, resListSearchTerm. Tenant B has resB1 only.

	statusActive := financialDomain.RecurringExpenseScheduleStatusActive
	statusPaused := financialDomain.RecurringExpenseScheduleStatusPaused
	freqQuarterly := financialDomain.ExpenseFrequencyQuarterly
	vendorID := sharedDomain.MustParseID(resListVendor)
	propertyID := sharedDomain.MustParseID(resListProperty)

	t.Run("sqlc List with no filter returns all of tenant A's rows, paginated", func(t *testing.T) {
		page1, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.RecurringExpenseScheduleFilter{}, 1, 4)
		require.NoError(t, err)
		require.EqualValues(t, 6, total)
		require.Len(t, page1, 4)
		page2, total2, err := sqlcRepo.List(reqCtx, tA, financialDomain.RecurringExpenseScheduleFilter{}, 2, 4)
		require.NoError(t, err)
		require.EqualValues(t, 6, total2)
		require.Len(t, page2, 2)
	})

	t.Run("sqlc List filters by status", func(t *testing.T) {
		active, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.RecurringExpenseScheduleFilter{Status: &statusActive}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 3, total, "resA1, resA2, resListLandscaping")
		ids := idStringsRES(active)
		require.ElementsMatch(t, []string{resA1, resA2, resListLandscaping}, ids)

		paused, total2, err := sqlcRepo.List(reqCtx, tA, financialDomain.RecurringExpenseScheduleFilter{Status: &statusPaused}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total2, "resA3, resListPestControl")
		require.ElementsMatch(t, []string{resA3, resListPestControl}, idStringsRES(paused))
	})

	t.Run("sqlc List filters by frequency", func(t *testing.T) {
		got, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.RecurringExpenseScheduleFilter{Frequency: &freqQuarterly}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, resListLandscaping, got[0].ID.String())
	})

	t.Run("sqlc List filters by property_id", func(t *testing.T) {
		got, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.RecurringExpenseScheduleFilter{PropertyID: &propertyID}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, resListPestControl, got[0].ID.String())
	})

	t.Run("sqlc List filters by vendor_id", func(t *testing.T) {
		got, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.RecurringExpenseScheduleFilter{VendorID: &vendorID}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, resListLandscaping, got[0].ID.String())
	})

	t.Run("sqlc List filters by name search (ILIKE)", func(t *testing.T) {
		got, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.RecurringExpenseScheduleFilter{Search: "zephyr"}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total, "case-insensitive ILIKE match")
		require.Equal(t, resListSearchTerm, got[0].ID.String())
	})

	t.Run("sqlc List combines status + frequency filters", func(t *testing.T) {
		got, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.RecurringExpenseScheduleFilter{
			Status: &statusActive, Frequency: &freqQuarterly,
		}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, resListLandscaping, got[0].ID.String())
	})

	t.Run("sqlc List does not leak tenant B's rows", func(t *testing.T) {
		got, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.RecurringExpenseScheduleFilter{}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 6, total)
		for _, s := range got {
			require.NotEqual(t, resB1, s.ID.String())
		}
	})

	// --- Phase B writes: Create/GetByID/Update/Delete over the same
	// RLS-fenced pool, still under execRole (which already holds INSERT/
	// UPDATE/DELETE — see the setup grants above). GORM-vs-pgx parity coverage
	// was removed with the GORM implementation; there is nothing left to
	// compare against.

	t.Run("sqlc Create persists a fully-mapped row, tenant-scoped (RLS)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		vendorID := sharedDomain.NewID()

		s, err := financialDomain.NewRecurringExpenseSchedule(
			newTenant, createdBy,
			"Write Test Schedule", "Write test description",
			financialDomain.CategoryMaintenance,
			financialDomain.ExpenseBearerAgency,
			sharedDomain.Money{Amount: 55000, Currency: "XOF"},
			financialDomain.ExpenseFrequencyMonthly,
			mustParseTime(t, "2026-09-01T00:00:00Z"),
		)
		require.NoError(t, err)
		s.VendorID = &vendorID

		require.NoError(t, sqlcRepo.Create(reqCtx, s), "pgx Create must succeed")

		got, err := sqlcRepo.GetByID(reqCtx, s.ID, newTenant)
		require.NoError(t, err, "the written row must be readable back by its own tenant")
		require.NotNil(t, got)
		require.Equal(t, s.ID.String(), got.ID.String())
		require.Equal(t, newTenant.String(), got.TenantID.String())
		require.Equal(t, "Write Test Schedule", got.Name)
		require.Equal(t, financialDomain.CategoryMaintenance, got.Category)
		require.Equal(t, int64(55000), got.Amount.Amount)
		require.Equal(t, "XOF", got.Amount.Currency)
		require.Equal(t, vendorID.String(), got.VendorID.String())
		require.Equal(t, financialDomain.RecurringExpenseScheduleStatusActive, got.Status)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())

		// RLS: another tenant must not see the just-written row.
		_, err = sqlcRepo.GetByID(reqCtx, s.ID, sharedDomain.NewID())
		require.Error(t, err, "a different tenant must not read the written row (RLS)")
	})

	t.Run("sqlc Update persists changes and is readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		s, err := financialDomain.NewRecurringExpenseSchedule(
			newTenant, createdBy,
			"Update Test Schedule", "Update test description",
			financialDomain.CategoryInsurance,
			financialDomain.ExpenseBearerOwner,
			sharedDomain.Money{Amount: 12000, Currency: "XOF"},
			financialDomain.ExpenseFrequencyQuarterly,
			mustParseTime(t, "2026-10-01T00:00:00Z"),
		)
		require.NoError(t, err)
		require.NoError(t, sqlcRepo.Create(reqCtx, s))

		s.Amount = sharedDomain.Money{Amount: 18000, Currency: "XOF"}
		s.UpdatedBy = sharedDomain.NewID()
		require.NoError(t, sqlcRepo.Update(reqCtx, s), "pgx Update must succeed")

		updated, err := sqlcRepo.GetByID(reqCtx, s.ID, newTenant)
		require.NoError(t, err)
		require.Equal(t, int64(18000), updated.Amount.Amount)
		require.Equal(t, s.UpdatedBy.String(), updated.UpdatedBy.String())
	})

	t.Run("sqlc Delete removes the row, tenant-scoped", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		s, err := financialDomain.NewRecurringExpenseSchedule(
			newTenant, createdBy,
			"Delete Test Schedule", "Delete test description",
			financialDomain.CategoryOther,
			financialDomain.ExpenseBearerAgency,
			sharedDomain.Money{Amount: 5000, Currency: "XOF"},
			financialDomain.ExpenseFrequencyMonthly,
			mustParseTime(t, "2026-11-01T00:00:00Z"),
		)
		require.NoError(t, err)
		require.NoError(t, sqlcRepo.Create(reqCtx, s))

		require.NoError(t, sqlcRepo.Delete(reqCtx, s.ID, newTenant), "pgx Delete must succeed")

		_, err = sqlcRepo.GetByID(reqCtx, s.ID, newTenant)
		require.Error(t, err, "row must be gone after Delete")
	})

	t.Run("sqlc GetDueForGeneration under a NOBYPASSRLS role sees cross-tenant rows via the SECURITY DEFINER function (fix)", func(t *testing.T) {
		// RunInSystemTx sets no tenant GUC; under FORCE RLS + strict policy a bare
		// query against the table would match zero rows for a non-bypassing role
		// (execRole here, app_user in prod) — the pre-existing limitation
		// documented in gorm-to-sqlc-drift-backlog.md item 4. Routing through
		// financial.list_due_recurring_expense_schedules fixes it: the function
		// bypasses RLS at its own call boundary, so execRole (NOBYPASSRLS) now
		// sees both tenants' due rows exactly like the BYPASSRLS sysRole does
		// below.
		list, err := sqlcRepo.GetDueForGeneration(reqCtx, sweepNow, 200)
		require.NoError(t, err)
		require.Len(t, list, 2, "A1 (T-2h) + B1 (== T) visible under NOBYPASSRLS via the function")
		require.Equal(t, resA1, list[0].ID.String(), "next_generation_date ASC → A1 first")
		require.Equal(t, resB1, list[1].ID.String())
		require.Equal(t, tenantB, list[1].TenantID.String(), "sweep spans tenants even though execRole cannot bypass RLS")
	})

	t.Run("bare RLS-scoped query under the same NOBYPASSRLS role still sees nothing (control)", func(t *testing.T) {
		// Negative control proving the fix is the function, not a grant change:
		// a direct SELECT against the table (bypassing the repository/function
		// entirely) under execRole, with no tenant GUC set, still matches zero
		// rows — RLS is still fully enforced for anything that doesn't go
		// through the SECURITY DEFINER function.
		err := database.RunInSystemTx(reqCtx, pool, func(ctx context.Context, tx pgx.Tx) error {
			var n int64
			scanErr := tx.QueryRow(ctx,
				"SELECT count(*) FROM financial.recurring_expense_schedules WHERE status = 'active' AND next_generation_date <= $1",
				sweepNow,
			).Scan(&n)
			require.NoError(t, scanErr)
			require.Equal(t, int64(0), n, "bare table query under NOBYPASSRLS + no tenant GUC ⇒ zero rows, unlike the function")
			return nil
		})
		require.NoError(t, err)
	})

	// --- The cross-tenant sweep runs under the BYPASSRLS sysRole ---------------
	database.SetExecutionRole(sysRole)

	t.Run("sqlc GetDueForGeneration sweeps due active rows across tenants, oldest first", func(t *testing.T) {
		list, err := sqlcRepo.GetDueForGeneration(reqCtx, sweepNow, 200)
		require.NoError(t, err)
		require.Len(t, list, 2, "A1 (T-2h) + B1 (== T); A2 not yet due, A3 paused")
		require.Equal(t, resA1, list[0].ID.String(), "next_generation_date ASC → A1 first")
		require.Equal(t, resB1, list[1].ID.String(), "B1 at the <= boundary comes second")
		require.Equal(t, tenantB, list[1].TenantID.String(), "sweep spans tenants")
		require.Equal(t, int64(80000), list[0].Amount.Amount, "rows are fully mapped")
	})

	t.Run("sqlc GetDueForGeneration honours the limit", func(t *testing.T) {
		list, err := sqlcRepo.GetDueForGeneration(reqCtx, sweepNow, 1)
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, resA1, list[0].ID.String(), "limit keeps the oldest-due row")
	})

	database.SetExecutionRole(prevRole)

	// --- pgx path with a role that has NO direct table grant at all -----------
	// Reproduces prod's exact posture: a dedicated pgx pool authenticates
	// directly as noGrantRole (EXECUTE on the function but no SELECT/INSERT/
	// UPDATE/DELETE on the table at all — the "direct-grant revoke" the drift
	// backlog calls out), with executionRole cleared so RunInSystemTx issues
	// no SET LOCAL ROLE — the connection's own role IS the constrained one.
	noGrantRoleDSN := substituteUserPassword(testDB.DSN, noGrantRole, noGrantPwd)
	noGrantRolePool, err := database.NewPilotPgxPool(ctx, noGrantRoleDSN)
	require.NoError(t, err, "failed to open pgx pool as the no-direct-grant role")
	defer noGrantRolePool.Close()
	database.SetExecutionRole("")
	noGrantRoleRepo := financialRepos.NewRecurringExpenseScheduleRepository(noGrantRolePool)

	t.Run("pgx path under a role with no table grant still sweeps cross-tenant via the function (fix)", func(t *testing.T) {
		due, err := noGrantRoleRepo.GetDueForGeneration(ctx, sweepNow, 200)
		require.NoError(t, err, "the SECURITY DEFINER function requires no table grant at all")
		require.Len(t, due, 2, "A1 (T-2h) + B1 (== T), across tenants, with zero direct table grants")
		require.Equal(t, resA1, due[0].ID.String())
		require.Equal(t, resB1, due[1].ID.String())
		require.Equal(t, tenantB, due[1].TenantID.String(), "sweep spans tenants")
	})

	t.Run("pgx path: same role denied a bare table query (control — no table grant at all)", func(t *testing.T) {
		err := database.RunInSystemTx(ctx, noGrantRolePool, func(ctx context.Context, tx pgx.Tx) error {
			var n int64
			return tx.QueryRow(ctx, "SELECT count(*) FROM financial.recurring_expense_schedules").Scan(&n)
		})
		require.Error(t, err, "no SELECT grant on the table ⇒ permission denied, unlike the function call")
	})
}

// idStringsRES projects recurring expense schedule ids to a comparable
// []string, used by the List parity/filter checks above.
func idStringsRES(schedules []*financialDomain.RecurringExpenseSchedule) []string {
	out := make([]string, 0, len(schedules))
	for _, s := range schedules {
		out = append(out, s.ID.String())
	}
	return out
}
