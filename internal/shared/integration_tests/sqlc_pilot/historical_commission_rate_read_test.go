//go:build integration

// Package sqlc_pilot — historical_commission_rates (Phase B: GORM removed
// entirely from HistoricalCommissionRateRepository).
//
// Drives the migration through the real repository seam:
// repositories.NewHistoricalCommissionRateRepository(pilotPool).
// FindRateAt — called exactly as CommissionLookupService calls it — must:
//
//	(a) return the row whose period covers asOf, fully mapped (rate float, dates,
//	    nullable property_id/source_statement_id/notes, audit created_by);
//	(b) honour the day boundary exactly like the former GORM path (period_end
//	    inclusive at the date, no match the day after);
//	(c) pick the most recent period_start when periods overlap; and
//	(d) return (nil, nil) — NOT an error — for an owner whose rate belongs to
//	    another tenant (RLS hides it), matching the former GORM path's
//	    not-found semantics.
//
// The Writes subtest (bottom of the test function) covers the pgx WRITE path
// (Create — the only write). GORM-vs-pgx parity coverage was removed with the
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
	// Owners live in tenant A unless the name says otherwise.
	hcrOwnerOverlap = "0a000001-0000-0000-0000-000000000001" // two overlapping rows
	hcrOwnerFull    = "0a000001-0000-0000-0000-000000000002" // one fully-populated row
	hcrOwnerB       = "0b000001-0000-0000-0000-000000000001" // owner in tenant B (RLS)

	hcrPropFull = "0c000001-0000-0000-0000-0000000000cc" // property_id on hcrOwnerFull's row
	hcrStmtFull = "REL-2025-000042"                      // source_statement_id on that row
)

func TestHistoricalCommissionRateSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_hcr_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_hcr_app_" + suffix

	// insert with NULL property_id / source_statement_id / notes.
	insert := func(tenant, owner, start, end, rate string) string {
		return fmt.Sprintf(`INSERT INTO financial.historical_commission_rates
		    (id, tenant_id, owner_id, property_id, period_start, period_end, rate,
		     source_statement_id, notes, created_at, updated_at, created_by)
		    VALUES (uuid_generate_v4(), '%s', '%s', NULL, '%s', '%s', %s,
		            NULL, NULL, NOW(), NOW(), '%s')`,
			tenant, owner, start, end, rate, actor)
	}
	// insertFull populates the nullable columns so the mapper is exercised.
	insertFull := func(tenant, owner, prop, start, end, rate, stmt, notes string) string {
		return fmt.Sprintf(`INSERT INTO financial.historical_commission_rates
		    (id, tenant_id, owner_id, property_id, period_start, period_end, rate,
		     source_statement_id, notes, created_at, updated_at, created_by)
		    VALUES (uuid_generate_v4(), '%s', '%s', '%s', '%s', '%s', %s,
		            '%s', '%s', NOW(), NOW(), '%s')`,
			tenant, owner, prop, start, end, rate, stmt, notes, actor)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid
		    LANGUAGE sql STABLE SECURITY DEFINER
		    SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.historical_commission_rates (
		    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id           UUID NOT NULL,
		    owner_id            UUID NOT NULL,
		    property_id         UUID,
		    period_start        DATE NOT NULL,
		    period_end          DATE NOT NULL,
		    rate                NUMERIC(5,2) NOT NULL,
		    source_statement_id VARCHAR(64),
		    notes               TEXT,
		    created_at          TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
		    updated_at          TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
		    created_by          UUID
		)`,
		`ALTER TABLE financial.historical_commission_rates ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.historical_commission_rates FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.historical_commission_rates
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, hcrOwnerOverlap: two overlapping periods. The later
		// period_start (Feb 1, rate 9.00) must win for a date covered by both.
		insert(tenantA, hcrOwnerOverlap, "2025-01-01", "2025-03-31", "7.00"),
		insert(tenantA, hcrOwnerOverlap, "2025-02-01", "2025-04-30", "9.00"),
		// Tenant A, hcrOwnerFull: one fully-populated row for the mapper.
		insertFull(tenantA, hcrOwnerFull, hcrPropFull, "2025-06-01", "2025-06-30", "12.50", hcrStmtFull, "manual correction"),
		// Tenant B: a row for hcrOwnerB, for the cross-tenant negative assertion.
		insert(tenantB, hcrOwnerB, "2025-01-01", "2025-12-31", "5.00"),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.historical_commission_rates TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.70q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.historical_commission_rates FROM %s`, execRole),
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
	ownerOverlap := sharedDomain.MustParseID(hcrOwnerOverlap)
	ownerFull := sharedDomain.MustParseID(hcrOwnerFull)
	ownerB := sharedDomain.MustParseID(hcrOwnerB)

	// UTC midnight — matches the date() helper the unit tests use and the
	// midnight bounds the import path passes.
	day := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")

	sqlcRepo := financialRepos.NewHistoricalCommissionRateRepository(pool)

	t.Run("sqlc FindRateAt returns the fully-mapped covering row", func(t *testing.T) {
		row, err := sqlcRepo.FindRateAt(reqCtx, ownerFull, day(2025, 6, 15), tA)
		require.NoError(t, err)
		require.NotNil(t, row)
		require.Equal(t, hcrOwnerFull, row.OwnerID.String())
		require.Equal(t, tenantA, row.TenantID.String())
		require.Equal(t, 12.5, row.Rate, "NUMERIC(5,2) must decode to float64")
		require.Equal(t, "2025-06-01", row.PeriodStart.Format("2006-01-02"))
		require.Equal(t, "2025-06-30", row.PeriodEnd.Format("2006-01-02"))
		require.NotNil(t, row.PropertyID)
		require.Equal(t, hcrPropFull, row.PropertyID.String())
		require.NotNil(t, row.SourceStatementID)
		require.Equal(t, hcrStmtFull, *row.SourceStatementID)
		require.NotNil(t, row.Notes)
		require.Equal(t, "manual correction", *row.Notes)
		require.NotNil(t, row.CreatedBy)
		require.Equal(t, actor, row.CreatedBy.String())
	})

	t.Run("sqlc FindRateAt maps NULL property/statement/notes to nil", func(t *testing.T) {
		row, err := sqlcRepo.FindRateAt(reqCtx, ownerOverlap, day(2025, 1, 15), tA)
		require.NoError(t, err)
		require.NotNil(t, row)
		require.Nil(t, row.PropertyID, "NULL property_id ⇒ nil, matching GORM")
		require.Nil(t, row.SourceStatementID, "NULL source_statement_id ⇒ nil")
		require.Nil(t, row.Notes, "NULL notes ⇒ nil")
	})

	t.Run("sqlc FindRateAt picks the most recent period_start on overlap", func(t *testing.T) {
		// Feb 15 is covered by both rows (Jan 1–Mar 31 @7.00 and Feb 1–Apr 30 @9.00).
		row, err := sqlcRepo.FindRateAt(reqCtx, ownerOverlap, day(2025, 2, 15), tA)
		require.NoError(t, err)
		require.NotNil(t, row)
		require.Equal(t, 9.0, row.Rate, "most recent period_start (Feb 1) wins over Jan 1")
		require.Equal(t, "2025-02-01", row.PeriodStart.Format("2006-01-02"))
	})

	t.Run("sqlc FindRateAt honours the inclusive period_end boundary", func(t *testing.T) {
		// Apr 30 is period_end of the Feb 1–Apr 30 row → inclusive match.
		row, err := sqlcRepo.FindRateAt(reqCtx, ownerOverlap, day(2025, 4, 30), tA)
		require.NoError(t, err)
		require.NotNil(t, row)
		require.Equal(t, 9.0, row.Rate)

		// May 1 is past every period for this owner → (nil, nil).
		none, err := sqlcRepo.FindRateAt(reqCtx, ownerOverlap, day(2025, 5, 1), tA)
		require.NoError(t, err)
		require.Nil(t, none, "no row covers May 1 ⇒ (nil, nil), matching GORM")
	})

	t.Run("sqlc FindRateAt cannot see another tenant's rate (RLS → nil,nil)", func(t *testing.T) {
		// ownerB's rate lives in tenant B; querying under tenant A must not find it.
		row, err := sqlcRepo.FindRateAt(reqCtx, ownerB, day(2025, 6, 15), tA)
		require.NoError(t, err, "RLS hides tenant B's row → (nil, nil), NOT an error")
		require.Nil(t, row)
	})

	// --- Writes (Phase B): Create over the same RLS-fenced pool -----------------
	// execRole already holds INSERT/UPDATE/DELETE on
	// financial.historical_commission_rates (see the setup grants above), so the
	// write path is exercised on the SAME container/schema/pool as the reads —
	// no second testcontainer needed.

	t.Run("sqlc Create generates id/timestamps (GORM PK-default + autoCreateTime parity) and persists a fully-mapped row", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		newOwner := sharedDomain.NewID()
		propertyID := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		stmtRef := "REL-2026-000099"

		row := financialDomain.NewHistoricalCommissionRate(
			newTenant, newOwner, &propertyID,
			day(2026, 1, 1), day(2026, 1, 31),
			8.25, &stmtRef, &createdBy,
		)
		require.True(t, row.ID.IsEmpty(), "constructor leaves ID unset — pending GORM-default parity")
		require.True(t, row.CreatedAt.IsZero(), "constructor leaves CreatedAt unset — pending autoCreateTime parity")

		require.NoError(t, sqlcRepo.Create(reqCtx, row), "pgx Create must succeed")
		require.False(t, row.ID.IsEmpty(), "Create must generate an ID, matching GORM's PK-default + RETURNING")
		require.False(t, row.CreatedAt.IsZero(), "Create must stamp CreatedAt, matching GORM's autoCreateTime")
		require.False(t, row.UpdatedAt.IsZero(), "Create must stamp UpdatedAt, matching GORM's autoUpdateTime")

		got, err := sqlcRepo.FindRateAt(reqCtx, newOwner, day(2026, 1, 15), newTenant)
		require.NoError(t, err, "the written row must be readable back by its own tenant")
		require.NotNil(t, got)
		require.Equal(t, row.ID.String(), got.ID.String())
		require.Equal(t, newTenant.String(), got.TenantID.String())
		require.Equal(t, 8.25, got.Rate)
		require.NotNil(t, got.PropertyID)
		require.Equal(t, propertyID.String(), got.PropertyID.String())
		require.NotNil(t, got.SourceStatementID)
		require.Equal(t, stmtRef, *got.SourceStatementID)
		require.NotNil(t, got.CreatedBy)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())

		// RLS: another tenant must not see the just-written row.
		none, err := sqlcRepo.FindRateAt(reqCtx, newOwner, day(2026, 1, 15), sharedDomain.NewID())
		require.NoError(t, err, "RLS hides the row → (nil, nil), NOT an error")
		require.Nil(t, none, "a different tenant must not read the written row (RLS)")
	})

	t.Run("sqlc Create respects a caller-supplied ID (GORM omits the DEFAULT only when zero)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		newOwner := sharedDomain.NewID()

		row := financialDomain.NewHistoricalCommissionRate(
			newTenant, newOwner, nil,
			day(2026, 2, 1), day(2026, 2, 28),
			5.0, nil, nil,
		)
		explicitID := sharedDomain.NewID()
		row.ID = explicitID

		require.NoError(t, sqlcRepo.Create(reqCtx, row))
		require.Equal(t, explicitID.String(), row.ID.String(), "a pre-set ID must not be overwritten")

		got, err := sqlcRepo.FindRateAt(reqCtx, newOwner, day(2026, 2, 15), newTenant)
		require.NoError(t, err)
		require.NotNil(t, got)
		require.Equal(t, explicitID.String(), got.ID.String())
		require.Nil(t, got.PropertyID, "NULL property_id ⇒ nil")
		require.Nil(t, got.SourceStatementID, "NULL source_statement_id ⇒ nil")
		require.Nil(t, got.CreatedBy, "NULL created_by ⇒ nil")
	})
}
