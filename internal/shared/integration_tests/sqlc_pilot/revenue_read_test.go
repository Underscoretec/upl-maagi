// Package sqlc_pilot — aggregates wave + Phase B writes: revenues
// (RevenueRepository, GORM removed entirely).
//
// Drives the migration through the real repository seam:
// repositories.NewRevenueRepository(pilotPool). All aggregate methods are on
// the domain.RevenueRepository interface (no concrete-type assertion needed,
// unlike LedgerRepository's SumBySource/SumOwnerExpensesByPeriod/
// GetUnbalancedTransactions):
//
//	(a) GetRevenueStats: total for [from,to] + the same-duration previous
//	    period (growth %), by-category / by-source / monthly breakdowns —
//	    all tenant-scoped;
//	(b) GetRevenueByCategory: category/amount/count, ORDER BY amount DESC;
//	(c) GetRevenueGrowth: one of three fixed compiled queries selected by the
//	    `period` string ("day" default/"week"/"month"), with per-period
//	    growth rate computed against the previous bucket in Go;
//	(d) GetProjectedRevenue: one query for the trailing-6-month average
//	    (relative to wall-clock time.Now(), NOT a fixed date — the dedicated
//	    fixture below uses NOW()-relative SQL so it lands inside that window
//	    regardless of when the test runs), then a pure-Go growth/confidence
//	    projection loop; and
//	(e) all four are tenant-isolated.
//
// Currency is hardcoded to "XOF" for every aggregate result — a pre-existing
// simplification (financial.revenues.amount is a plain BIGINT column paired
// with a `currency` column the aggregate bodies never read) that this
// migration mirrors exactly, not something it changes.
//
// Create/GetByID/Update/Delete (Phase B write path) are exercised at the
// bottom of this file — GORM-vs-pgx parity coverage was removed with the
// GORM implementation; there is nothing left to compare against.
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
	revA1 = "3a110001-0000-0000-0000-000000000001" // tenant A, rent/lease, 2026-01-05, 100000
	revA2 = "3a110001-0000-0000-0000-000000000002" // tenant A, rent/lease, 2026-01-20, 50000
	revA3 = "3a110001-0000-0000-0000-000000000003" // tenant A, commission/sale, 2026-01-10, 30000
	revAP = "3a110001-0000-0000-0000-000000000004" // tenant A, previous period (2025-12-15), 60000
	revB1 = "3a110002-0000-0000-0000-000000000001" // tenant B, same window, cross-tenant negative assertion

	// GetProjectedRevenue fixture — anchored to NOW()-relative SQL (not a
	// fixed calendar date) so it always lands inside the trailing 6-month
	// average window regardless of when the test runs.
	revProj = "3a110003-0000-0000-0000-000000000001"
)

func TestRevenueSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_revenue_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_revenue_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.revenues (
		    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    created_at         TIMESTAMPTZ DEFAULT now(),
		    updated_at         TIMESTAMPTZ DEFAULT now(),
		    created_by         UUID NOT NULL,
		    updated_by         UUID NOT NULL,
		    tenant_id          UUID NOT NULL,
		    version            BIGINT DEFAULT 0,
		    revenue_number     VARCHAR(100) NOT NULL,
		    amount             BIGINT NOT NULL,
		    currency           CHAR(3) DEFAULT 'XOF' NOT NULL,
		    category           VARCHAR(50) NOT NULL,
		    source             VARCHAR(100) NOT NULL,
		    description        TEXT,
		    transaction_id     UUID,
		    property_id        UUID,
		    agent_id           UUID,
		    revenue_date       TIMESTAMPTZ NOT NULL DEFAULT now(),
		    recognition_date   TIMESTAMPTZ NOT NULL DEFAULT now(),
		    is_recurring       BOOLEAN DEFAULT false,
		    recurring_frequency VARCHAR(50),
		    next_expected_date TIMESTAMPTZ,
		    is_projected       BOOLEAN DEFAULT false,
		    confidence_score   NUMERIC(3,2),
		    metadata           JSONB,
		    notes              TEXT,
		    period             TEXT,
		    start_date         TIMESTAMPTZ,
		    end_date           TIMESTAMPTZ,
		    subcategory        VARCHAR(50)
		)`,
		`ALTER TABLE financial.revenues ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.revenues FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.revenues
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		fmt.Sprintf(`INSERT INTO financial.revenues
		    (id, tenant_id, revenue_number, amount, currency, category, source, revenue_date, created_by, updated_by)
		    VALUES ('%s','%s','REV-A1',100000,'XOF','rent','lease','2026-01-05T00:00:00Z','%s','%s')`,
			revA1, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.revenues
		    (id, tenant_id, revenue_number, amount, currency, category, source, revenue_date, created_by, updated_by)
		    VALUES ('%s','%s','REV-A2',50000,'XOF','rent','lease','2026-01-20T00:00:00Z','%s','%s')`,
			revA2, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.revenues
		    (id, tenant_id, revenue_number, amount, currency, category, source, revenue_date, created_by, updated_by)
		    VALUES ('%s','%s','REV-A3',30000,'XOF','commission','sale','2026-01-10T00:00:00Z','%s','%s')`,
			revA3, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.revenues
		    (id, tenant_id, revenue_number, amount, currency, category, source, revenue_date, created_by, updated_by)
		    VALUES ('%s','%s','REV-AP',60000,'XOF','rent','lease','2025-12-15T00:00:00Z','%s','%s')`,
			revAP, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.revenues
		    (id, tenant_id, revenue_number, amount, currency, category, source, revenue_date, created_by, updated_by)
		    VALUES ('%s','%s','REV-B1',999999,'XOF','rent','lease','2026-01-15T00:00:00Z','%s','%s')`,
			revB1, tenantB, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.revenues
		    (id, tenant_id, revenue_number, amount, currency, category, source, revenue_date, created_by, updated_by)
		    VALUES ('%s','%s','REV-PROJ',240000,'XOF','rent','lease', NOW() - INTERVAL '15 days','%s','%s')`,
			revProj, tenantA, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.revenues TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.revenues FROM %s`, execRole),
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
	from := mustParseTime(t, "2026-01-01T00:00:00Z")
	to := mustParseTime(t, "2026-01-31T23:59:59Z")

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewRevenueRepository(pool)

	t.Run("sqlc GetRevenueStats aggregates total/growth/category/source/monthly, tenant-scoped", func(t *testing.T) {
		stats, err := sqlcRepo.GetRevenueStats(reqCtx, tA, from, to)
		require.NoError(t, err)
		require.NotNil(t, stats)
		require.Equal(t, int64(180000), stats.TotalRevenue.Amount, "100000+50000+30000; tenant B's 999999 excluded")
		require.Equal(t, "XOF", stats.TotalRevenue.Currency)
		require.InDelta(t, 200.0, stats.RevenueGrowth, 0.01, "(180000-60000)/60000*100")

		require.Len(t, stats.ByCategory, 2)
		require.Equal(t, int64(150000), stats.ByCategory["rent"].Amount)
		require.Equal(t, int64(30000), stats.ByCategory["commission"].Amount)

		require.Len(t, stats.BySource, 2)
		require.Equal(t, int64(150000), stats.BySource["lease"].Amount)
		require.Equal(t, int64(30000), stats.BySource["sale"].Amount)

		require.Len(t, stats.MonthlyRevenue, 1)
		require.Equal(t, "2026-01", stats.MonthlyRevenue[0].Month)
		require.Equal(t, int64(180000), stats.MonthlyRevenue[0].Amount.Amount)
		require.EqualValues(t, 3, stats.MonthlyRevenue[0].Count)
	})

	t.Run("sqlc GetRevenueByCategory orders by amount DESC", func(t *testing.T) {
		results, err := sqlcRepo.GetRevenueByCategory(reqCtx, tA, from, to)
		require.NoError(t, err)
		require.Len(t, results, 2)
		require.Equal(t, "rent", results[0].Category)
		require.Equal(t, int64(150000), results[0].Amount.Amount)
		require.EqualValues(t, 2, results[0].Count)
		require.Equal(t, "commission", results[1].Category)
		require.Equal(t, int64(30000), results[1].Amount.Amount)
		require.EqualValues(t, 1, results[1].Count)
	})

	t.Run("sqlc GetRevenueGrowth(day) computes per-day growth rate against the previous bucket", func(t *testing.T) {
		results, err := sqlcRepo.GetRevenueGrowth(reqCtx, tA, from, to, "day")
		require.NoError(t, err)
		require.Len(t, results, 3)
		require.Equal(t, "2026-01-05", results[0].Period)
		require.Equal(t, int64(100000), results[0].Amount.Amount)
		require.Zero(t, results[0].GrowthRate, "first bucket has no previous period")
		require.Equal(t, "2026-01-10", results[1].Period)
		require.Equal(t, int64(30000), results[1].Amount.Amount)
		require.InDelta(t, -70.0, results[1].GrowthRate, 0.01)
		require.Equal(t, int64(100000), results[1].PrevAmount.Amount)
		require.Equal(t, "2026-01-20", results[2].Period)
		require.Equal(t, int64(50000), results[2].Amount.Amount)
		require.InDelta(t, 66.6666, results[2].GrowthRate, 0.01)
	})

	t.Run("sqlc GetRevenueGrowth(month) collapses the whole window into one bucket", func(t *testing.T) {
		results, err := sqlcRepo.GetRevenueGrowth(reqCtx, tA, from, to, "month")
		require.NoError(t, err)
		require.Len(t, results, 1)
		require.Equal(t, "2026-01", results[0].Period)
		require.Equal(t, int64(180000), results[0].Amount.Amount)
	})

	t.Run("sqlc GetRevenueGrowth defaults to day grouping for an unrecognized period value", func(t *testing.T) {
		results, err := sqlcRepo.GetRevenueGrowth(reqCtx, tA, from, to, "bogus")
		require.NoError(t, err)
		require.Len(t, results, 3, "matches the day-grouped result")
	})

	t.Run("sqlc GetProjectedRevenue projects from the trailing-6-month average", func(t *testing.T) {
		projections, err := sqlcRepo.GetProjectedRevenue(reqCtx, tA, 2)
		require.NoError(t, err)
		require.Len(t, projections, 2)
		// avgMonthlyRevenue = 240000 (single fixture, single month bucket in
		// the trailing 6mo window — the Jan 2026 fixtures are far outside it).
		const avg = 240000
		expectedMonth1 := time.Now().AddDate(0, 1, 0).Format("2006-01")
		expectedMonth2 := time.Now().AddDate(0, 2, 0).Format("2006-01")
		require.Equal(t, expectedMonth1, projections[0].Month)
		require.Equal(t, int64(float64(avg)*1.02), projections[0].ProjectedAmount.Amount)
		require.InDelta(t, 90.0, projections[0].Confidence, 0.01)
		require.Equal(t, expectedMonth2, projections[1].Month)
		require.Equal(t, int64(float64(avg)*1.04), projections[1].ProjectedAmount.Amount)
		require.InDelta(t, 80.0, projections[1].Confidence, 0.01)
		require.Equal(t, []string{"historical_average", "growth_trend", "seasonal_adjustment"}, projections[0].Factors)
	})

	t.Run("sqlc aggregates are tenant-isolated", func(t *testing.T) {
		statsB, err := sqlcRepo.GetRevenueStats(reqCtx, sharedDomain.MustParseID(tenantB), from, to)
		require.NoError(t, err)
		require.Equal(t, int64(999999), statsB.TotalRevenue.Amount, "tenant B sees only its own row")
	})

	// --- Phase B writes: Create/GetByID/Update/Delete over the same RLS-fenced
	// pool. execRole already holds INSERT/UPDATE/DELETE on financial.revenues
	// (see the setup grants above), so the write path is exercised on the SAME
	// container/schema/pool as the reads — no second testcontainer needed.

	t.Run("sqlc Create persists a fully-mapped row, tenant-scoped (RLS)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		rev := financialDomain.NewRevenue(
			"rent", "lease", "2026-02",
			sharedDomain.Money{Amount: 77000, Currency: "XOF"},
			mustParseTime(t, "2026-02-01T00:00:00Z"),
			mustParseTime(t, "2026-02-28T00:00:00Z"),
			newTenant,
		)
		rev.CreatedBy = createdBy
		rev.UpdatedBy = createdBy
		rev.Notes = "write-path test"

		require.NoError(t, sqlcRepo.Create(reqCtx, rev), "pgx Create must succeed")

		tenantCtx := database.ContextWithTenant(reqCtx, newTenant.String())
		got, err := sqlcRepo.GetByID(tenantCtx, rev.ID)
		require.NoError(t, err, "the written row must be readable back by its own tenant")
		require.NotNil(t, got)
		require.Equal(t, rev.ID.String(), got.ID.String())
		require.Equal(t, newTenant.String(), got.TenantID.String())
		require.Equal(t, "rent", got.RevenueType)
		require.Equal(t, "lease", got.Source)
		require.Equal(t, int64(77000), got.Amount.Amount)
		require.Equal(t, "XOF", got.Amount.Currency)
		require.Equal(t, "write-path test", got.Notes)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())

		// RLS: another tenant must not see the just-written row.
		otherTenantCtx := database.ContextWithTenant(reqCtx, sharedDomain.NewID().String())
		_, err = sqlcRepo.GetByID(otherTenantCtx, rev.ID)
		require.Error(t, err, "a different tenant must not read the written row (RLS)")
	})

	t.Run("sqlc Update persists changes and is readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		rev := financialDomain.NewRevenue(
			"commission", "sale", "2026-03",
			sharedDomain.Money{Amount: 12000, Currency: "XOF"},
			mustParseTime(t, "2026-03-01T00:00:00Z"),
			mustParseTime(t, "2026-03-31T00:00:00Z"),
			newTenant,
		)
		rev.CreatedBy = createdBy
		rev.UpdatedBy = createdBy
		require.NoError(t, sqlcRepo.Create(reqCtx, rev))

		rev.Amount = sharedDomain.Money{Amount: 15000, Currency: "XOF"}
		rev.UpdatedBy = sharedDomain.NewID()
		rev.Notes = "updated"
		require.NoError(t, sqlcRepo.Update(reqCtx, rev), "pgx Update must succeed")

		tenantCtx := database.ContextWithTenant(reqCtx, newTenant.String())
		updated, err := sqlcRepo.GetByID(tenantCtx, rev.ID)
		require.NoError(t, err)
		require.Equal(t, int64(15000), updated.Amount.Amount)
		require.Equal(t, "updated", updated.Notes)
		require.Equal(t, rev.UpdatedBy.String(), updated.UpdatedBy.String())
	})

	t.Run("sqlc Delete removes the row, tenant-scoped", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		rev := financialDomain.NewRevenue(
			"rent", "lease", "2026-04",
			sharedDomain.Money{Amount: 9000, Currency: "XOF"},
			mustParseTime(t, "2026-04-01T00:00:00Z"),
			mustParseTime(t, "2026-04-30T00:00:00Z"),
			newTenant,
		)
		rev.CreatedBy = createdBy
		rev.UpdatedBy = createdBy
		require.NoError(t, sqlcRepo.Create(reqCtx, rev))

		tenantCtx := database.ContextWithTenant(reqCtx, newTenant.String())
		require.NoError(t, sqlcRepo.Delete(tenantCtx, rev.ID), "pgx Delete must succeed")

		_, err := sqlcRepo.GetByID(tenantCtx, rev.ID)
		require.Error(t, err, "row must be gone after Delete")
	})
}
