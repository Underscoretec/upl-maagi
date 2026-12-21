// Package sqlc_pilot — recurring_invoice_schedules (RecurringScheduleRepository,
// GORM removed entirely — Phase B).
//
// Drives the migration through the real repository seam:
// repositories.NewRecurringScheduleRepository(pilotPool). GetByID, called
// exactly as the services call it, must:
//
//	(a) return the caller's own schedule, fully mapped (string/int/bool
//	    scalars, DATE start/end, timestamptz next_generation/last_generated,
//	    nullable uuid property/contract/project/last_invoice, the
//	    items_template/payment_methods/tags/metadata jsonb columns, audit);
//	(b) map SQL NULLs on the optional columns to their Go zero values; and
//	(c) return the recurring_schedule_not_found DomainError for a schedule
//	    owned by another tenant (RLS hides it).
//
// GetByID takes no tenantID parameter in the domain interface — the sqlc
// dispatch derives tenantID from database.TenantFromContext(ctx) instead of a
// function argument. The request context below carries ContextWithTenant so
// the sqlc path can resolve it exactly like a real request would.
//
// Create/GetByID/Update/Delete/BulkPause/BulkResume (Phase B write path) are
// exercised at the bottom of this file — GORM-vs-pgx parity coverage was
// removed with the GORM implementation; there is nothing left to compare
// against.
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
	rschedA1Full = "2a110001-0000-0000-0000-000000000001" // tenant A, fully populated
	rschedA2Bare = "2a110001-0000-0000-0000-000000000002" // tenant A, only required fields
	rschedB1     = "2a110002-0000-0000-0000-000000000001" // tenant B, cross-tenant negative assertion

	rschedClientA   = "2a120001-0000-0000-0000-000000000001"
	rschedPropertyA = "2a130001-0000-0000-0000-000000000001"
	rschedContractA = "2a130002-0000-0000-0000-000000000001"
	rschedProjectA  = "2a130003-0000-0000-0000-000000000001"
	rschedInvoiceA  = "2a130004-0000-0000-0000-000000000001"

	// GetScheduleStats fixtures (aggregates wave) — a dedicated set of rows so
	// the expected counts are computed by construction rather than depending
	// on the GetByID fixtures above.
	rschedStatActive1   = "2a140001-0000-0000-0000-000000000001" // tenant A, active, due in 3 days (this week AND this month)
	rschedStatActive2   = "2a140001-0000-0000-0000-000000000002" // tenant A, active, due in 20 days (this month only)
	rschedStatActive3   = "2a140001-0000-0000-0000-000000000003" // tenant A, active, due in 100 days (neither window)
	rschedStatPaused    = "2a140001-0000-0000-0000-000000000004" // tenant A, paused
	rschedStatCompleted = "2a140001-0000-0000-0000-000000000005" // tenant A, completed
	rschedStatCancelled = "2a140001-0000-0000-0000-000000000006" // tenant A, cancelled
	rschedStatActiveB   = "2a140002-0000-0000-0000-000000000001" // tenant B, active, due in 1 day — must not leak into tenant A's stats

	// Final deferred-reads phase: List-method fixtures. A second client/schedule
	// combination so GetByClient/GetByFrequency/GetByTenant have a
	// distinguishable subset to filter on top of the GetByID/GetScheduleStats
	// fixtures above. It's active with a far-future next_generation_date (out
	// of both the "this week" and "this month" windows) so it adds +1 to
	// TotalSchedules/ActiveSchedules but does NOT change UpcomingThisWeek/Month.
	rschedListClientY = "2a120001-0000-0000-0000-000000000002"
	rschedListRow     = "2a150001-0000-0000-0000-000000000001" // tenant A, client Y, active, monthly, due in 365 days
)

func TestRecurringScheduleSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_rsched_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_rsched_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.recurring_invoice_schedules (
		    id                    UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id             UUID NOT NULL,
		    name                  VARCHAR(255) NOT NULL,
		    description           TEXT,
		    client_id             UUID NOT NULL,
		    client_name           VARCHAR(255) NOT NULL,
		    client_email          VARCHAR(255),
		    client_phone          VARCHAR(50),
		    invoice_title         VARCHAR(255) NOT NULL,
		    invoice_description   TEXT,
		    currency              VARCHAR(3) NOT NULL DEFAULT 'XOF',
		    frequency             VARCHAR(50) NOT NULL,
		    interval_value        INTEGER NOT NULL DEFAULT 1,
		    start_date            DATE NOT NULL,
		    end_date              DATE,
		    next_generation_date  TIMESTAMPTZ NOT NULL,
		    days_in_advance       INTEGER DEFAULT 0,
		    due_days_offset       INTEGER DEFAULT 30,
		    auto_send             BOOLEAN DEFAULT false,
		    status                VARCHAR(50) NOT NULL DEFAULT 'active',
		    max_occurrences       INTEGER,
		    current_occurrence    INTEGER DEFAULT 0,
		    property_id           UUID,
		    contract_id           UUID,
		    project_id            UUID,
		    items_template        JSONB DEFAULT '[]'::jsonb,
		    tax_rate              NUMERIC(5,2) DEFAULT 0,
		    payment_terms         TEXT,
		    payment_methods       JSONB DEFAULT '[]'::jsonb,
		    template              VARCHAR(100),
		    language              VARCHAR(10) DEFAULT 'fr',
		    notes                 TEXT,
		    terms                 TEXT,
		    last_generated_at     TIMESTAMPTZ,
		    last_invoice_id       UUID,
		    total_generated       INTEGER DEFAULT 0,
		    last_error            TEXT,
		    failure_count         INTEGER DEFAULT 0,
		    tags                  JSONB DEFAULT '[]'::jsonb,
		    metadata              JSONB DEFAULT '{}'::jsonb,
		    created_at            TIMESTAMPTZ DEFAULT now(),
		    updated_at            TIMESTAMPTZ DEFAULT now(),
		    deleted_at            TIMESTAMPTZ,
		    created_by            UUID NOT NULL,
		    updated_by            UUID,
		    version               INTEGER DEFAULT 1
		)`,
		`ALTER TABLE financial.recurring_invoice_schedules ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.recurring_invoice_schedules FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.recurring_invoice_schedules
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, fully populated: every optional column set.
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, description, client_id, client_name, client_email,
		     client_phone, invoice_title, invoice_description, currency, frequency,
		     interval_value, start_date, end_date, next_generation_date,
		     days_in_advance, due_days_offset, auto_send, status, max_occurrences,
		     current_occurrence, property_id, contract_id, project_id,
		     items_template, tax_rate, payment_terms, payment_methods, template,
		     language, notes, terms, last_generated_at, last_invoice_id,
		     total_generated, last_error, failure_count, tags, metadata,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','Monthly office lease','Office lease invoicing','%s','Acme Corp','acme@example.com',
		     '+221000000','Monthly Rent Invoice','Recurring monthly rent','XOF','monthly',
		     1, DATE '2026-01-01', DATE '2026-12-31', '2026-06-01T10:00:00Z'::timestamptz,
		     3, 15, true, 'active', 12,
		     4, '%s', '%s', '%s',
		     '[{"description":"Rent"}]'::jsonb, 5.50, 'Net 15', '["cash","transfer"]'::jsonb, 'modern',
		     'en', 'handled by property manager', 'Standard terms apply', NOW(), '%s',
		     4, 'previous send timed out', 1, '["priority","commercial"]'::jsonb, '{"source":"import"}'::jsonb,
		     NOW(), NOW(), '%s','%s', 1)`,
			rschedA1Full, tenantA, rschedClientA,
			rschedPropertyA, rschedContractA, rschedProjectA,
			rschedInvoiceA,
			actor, actor),

		// Tenant A, bare minimum: only required columns set.
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, client_id, client_name, invoice_title, currency,
		     frequency, start_date, next_generation_date, status,
		     created_by, updated_by, version)
		    VALUES ('%s','%s','Bare schedule','%s','Bare Client','Bare Invoice Title','XOF',
		     'weekly', DATE '2026-02-01', '2026-02-01T00:00:00Z'::timestamptz, 'paused',
		     '%s','%s', 1)`,
			rschedA2Bare, tenantA, rschedClientA, actor, actor),

		// Tenant B: cross-tenant negative assertion.
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, client_id, client_name, invoice_title, currency,
		     frequency, start_date, next_generation_date, status,
		     created_by, updated_by, version)
		    VALUES ('%s','%s','Tenant B schedule','%s','Tenant B Client','Tenant B Invoice Title','XOF',
		     'monthly', DATE '2026-03-01', '2026-03-01T00:00:00Z'::timestamptz, 'active',
		     '%s','%s', 1)`,
			rschedB1, tenantB, rschedClientA, actor, actor),

		// GetScheduleStats fixtures — status buckets + the two forward-looking
		// windows, computed relative to NOW() so the test is not tied to a
		// fixed calendar date.
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, client_id, client_name, invoice_title, currency,
		     frequency, start_date, next_generation_date, status, created_by, updated_by, version)
		    VALUES ('%s','%s','Stat active 1 (this week)','%s','Stat Client','Stat Invoice','XOF',
		     'monthly', DATE '2026-01-01', NOW() + INTERVAL '3 days', 'active', '%s','%s', 1)`,
			rschedStatActive1, tenantA, rschedClientA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, client_id, client_name, invoice_title, currency,
		     frequency, start_date, next_generation_date, status, created_by, updated_by, version)
		    VALUES ('%s','%s','Stat active 2 (this month)','%s','Stat Client','Stat Invoice','XOF',
		     'monthly', DATE '2026-01-01', NOW() + INTERVAL '20 days', 'active', '%s','%s', 1)`,
			rschedStatActive2, tenantA, rschedClientA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, client_id, client_name, invoice_title, currency,
		     frequency, start_date, next_generation_date, status, created_by, updated_by, version)
		    VALUES ('%s','%s','Stat active 3 (neither window)','%s','Stat Client','Stat Invoice','XOF',
		     'monthly', DATE '2026-01-01', NOW() + INTERVAL '100 days', 'active', '%s','%s', 1)`,
			rschedStatActive3, tenantA, rschedClientA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, client_id, client_name, invoice_title, currency,
		     frequency, start_date, next_generation_date, status, created_by, updated_by, version)
		    VALUES ('%s','%s','Stat paused','%s','Stat Client','Stat Invoice','XOF',
		     'monthly', DATE '2026-01-01', NOW() + INTERVAL '10 days', 'paused', '%s','%s', 1)`,
			rschedStatPaused, tenantA, rschedClientA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, client_id, client_name, invoice_title, currency,
		     frequency, start_date, next_generation_date, status, created_by, updated_by, version)
		    VALUES ('%s','%s','Stat completed','%s','Stat Client','Stat Invoice','XOF',
		     'monthly', DATE '2026-01-01', NOW() + INTERVAL '10 days', 'completed', '%s','%s', 1)`,
			rschedStatCompleted, tenantA, rschedClientA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, client_id, client_name, invoice_title, currency,
		     frequency, start_date, next_generation_date, status, created_by, updated_by, version)
		    VALUES ('%s','%s','Stat cancelled','%s','Stat Client','Stat Invoice','XOF',
		     'monthly', DATE '2026-01-01', NOW() + INTERVAL '10 days', 'cancelled', '%s','%s', 1)`,
			rschedStatCancelled, tenantA, rschedClientA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, client_id, client_name, invoice_title, currency,
		     frequency, start_date, next_generation_date, status, created_by, updated_by, version)
		    VALUES ('%s','%s','Tenant B stat active','%s','Stat Client','Stat Invoice','XOF',
		     'monthly', DATE '2026-01-01', NOW() + INTERVAL '1 days', 'active', '%s','%s', 1)`,
			rschedStatActiveB, tenantB, rschedClientA, actor, actor),

		// Final deferred-reads phase: a second client/schedule for GetByClient/
		// GetByFrequency/GetByTenant coverage. Active, far-future next_generation_date
		// (outside both the this-week and this-month windows), so it adds +1 to
		// TotalSchedules/ActiveSchedules without moving UpcomingThisWeek/Month.
		fmt.Sprintf(`INSERT INTO financial.recurring_invoice_schedules
		    (id, tenant_id, name, client_id, client_name, invoice_title, currency,
		     frequency, start_date, next_generation_date, status, created_by, updated_by, version)
		    VALUES ('%s','%s','List fixture (client Y)','%s','Client Y','List Invoice','XOF',
		     'monthly', DATE '2026-01-01', NOW() + INTERVAL '365 days', 'active', '%s','%s', 1)`,
			rschedListRow, tenantA, rschedListClientY, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.recurring_invoice_schedules TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	setup = append(setup, partyTitleTables(execRole)...)
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.120q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.recurring_invoice_schedules FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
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

	idFull := sharedDomain.MustParseID(rschedA1Full)
	idBare := sharedDomain.MustParseID(rschedA2Bare)
	idB1 := sharedDomain.MustParseID(rschedB1)

	// GetByID derives tenantID from database.TenantFromContext, not a function
	// argument — so the request context must carry it, exactly like
	// TenantContextMiddleware would set it for a real request.
	reqCtx := database.ContextWithUserRole(database.ContextWithTenant(ctx, tenantA), "agency_admin")

	sqlcRepo := financialRepos.NewRecurringScheduleRepository(pool)

	t.Run("sqlc GetByID returns the caller's fully-mapped schedule", func(t *testing.T) {
		s, err := sqlcRepo.GetByID(reqCtx, idFull)
		require.NoError(t, err)
		require.NotNil(t, s)
		require.Equal(t, rschedA1Full, s.ID.String())
		require.Equal(t, tenantA, s.TenantID.String())
		require.Equal(t, "Monthly office lease", s.Name)
		require.Equal(t, "Office lease invoicing", s.Description)
		require.Equal(t, rschedClientA, s.ClientID.String())
		require.Equal(t, "Acme Corp", s.ClientName)
		require.Equal(t, "acme@example.com", s.ClientEmail)
		require.Equal(t, "+221000000", s.ClientPhone)
		require.Equal(t, "Monthly Rent Invoice", s.InvoiceTitle)
		require.Equal(t, "Recurring monthly rent", s.InvoiceDescription)
		require.Equal(t, "XOF", s.Currency)
		require.Equal(t, financialDomain.FrequencyMonthly, s.Frequency)
		require.Equal(t, 1, s.Interval)
		require.Equal(t, "2026-01-01", s.StartDate.Format("2006-01-02"))
		require.NotNil(t, s.EndDate)
		require.Equal(t, "2026-12-31", s.EndDate.Format("2006-01-02"))
		require.Equal(t, "2026-06-01T10:00:00Z", s.NextGeneration.UTC().Format(time.RFC3339))
		require.Equal(t, 3, s.DaysInAdvance)
		require.Equal(t, 15, s.DueDaysOffset)
		require.True(t, s.AutoSend)
		require.Equal(t, financialDomain.ScheduleStatusActive, s.Status)
		require.NotNil(t, s.MaxOccurrences)
		require.Equal(t, 12, *s.MaxOccurrences)
		require.Equal(t, 4, s.CurrentOccurrence)
		require.NotNil(t, s.PropertyID)
		require.Equal(t, rschedPropertyA, s.PropertyID.String())
		require.NotNil(t, s.ContractID)
		require.Equal(t, rschedContractA, s.ContractID.String())
		require.NotNil(t, s.ProjectID)
		require.Equal(t, rschedProjectA, s.ProjectID.String())
		require.JSONEq(t, `[{"description":"Rent"}]`, string(s.ItemsTemplate))
		require.InDelta(t, 5.50, s.TaxRate, 0.001)
		require.Equal(t, "Net 15", s.PaymentTerms)
		require.Equal(t, []string{"cash", "transfer"}, s.PaymentMethods)
		require.Equal(t, "modern", s.Template)
		require.Equal(t, "en", s.Language)
		require.Equal(t, "handled by property manager", s.Notes)
		require.Equal(t, "Standard terms apply", s.Terms)
		require.NotNil(t, s.LastGeneratedAt)
		require.NotNil(t, s.LastInvoiceID)
		require.Equal(t, rschedInvoiceA, s.LastInvoiceID.String())
		require.Equal(t, 4, s.TotalGenerated)
		require.Equal(t, "previous send timed out", s.LastError)
		require.Equal(t, 1, s.FailureCount)
		require.Equal(t, []string{"priority", "commercial"}, s.Tags)
		require.JSONEq(t, `{"source":"import"}`, string(s.Metadata))
		require.Equal(t, actor, s.CreatedBy.String(), "audit created_by must be mapped")
	})

	t.Run("sqlc GetByID maps NULL optional columns to zero values, matching GORM", func(t *testing.T) {
		s, err := sqlcRepo.GetByID(reqCtx, idBare)
		require.NoError(t, err)
		require.NotNil(t, s)
		require.Equal(t, "", s.Description)
		require.Equal(t, "", s.ClientEmail)
		require.Equal(t, "", s.ClientPhone)
		require.Nil(t, s.EndDate, "NULL end_date ⇒ nil")
		require.Nil(t, s.MaxOccurrences, "NULL max_occurrences ⇒ nil pointer")
		require.Nil(t, s.PropertyID)
		require.Nil(t, s.ContractID)
		require.Nil(t, s.ProjectID)
		require.Nil(t, s.LastGeneratedAt)
		require.Nil(t, s.LastInvoiceID)
		require.Equal(t, "", s.LastError)
		require.False(t, s.AutoSend, "NULL boolean ⇒ false")
		require.Equal(t, financialDomain.ScheduleStatusPaused, s.Status)
		require.Empty(t, s.PaymentMethods)
		require.Empty(t, s.Tags)
	})

	t.Run("sqlc GetByID cannot see another tenant's schedule (RLS → not found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB1)
		require.Error(t, err, "RLS hides tenant B's row → recurring_schedule_not_found, matching the GORM path")
		require.Nil(t, got)
	})

	t.Run("sqlc GetScheduleStats aggregates status buckets and the two forward-looking windows", func(t *testing.T) {
		stats, err := sqlcRepo.GetScheduleStats(reqCtx, sharedDomain.MustParseID(tenantA))
		require.NoError(t, err)
		require.NotNil(t, stats)
		// Tenant A total: rschedA1Full + rschedA2Bare + 6 stat-dedicated rows + rschedListRow.
		require.EqualValues(t, 9, stats.TotalSchedules)
		// Active: rschedA1Full + rschedStatActive{1,2,3} + rschedListRow.
		require.EqualValues(t, 5, stats.ActiveSchedules)
		// Paused: rschedA2Bare + rschedStatPaused.
		require.EqualValues(t, 2, stats.PausedSchedules)
		require.EqualValues(t, 1, stats.CompletedSchedules)
		require.EqualValues(t, 1, stats.CancelledSchedules)
		// This week: rschedA1Full (fixed past date, permanently overdue) + rschedStatActive1 (+3d).
		require.EqualValues(t, 2, stats.UpcomingThisWeek)
		// This month: the above two + rschedStatActive2 (+20d).
		require.EqualValues(t, 3, stats.UpcomingThisMonth)
		// GORM path never populates these — the sqlc path must not either.
		require.Zero(t, stats.TotalGenerated)
		require.Zero(t, stats.FailedGenerations)
	})

	t.Run("sqlc GetScheduleStats is tenant-isolated: tenant B's counts never include tenant A's rows", func(t *testing.T) {
		statsB, err := sqlcRepo.GetScheduleStats(reqCtx, sharedDomain.MustParseID(tenantB))
		require.NoError(t, err)
		// Tenant B has exactly two fixtures: rschedB1 (active, fixed past date
		// — permanently overdue) and rschedStatActiveB (active, due in 1 day).
		// RLS (SET LOCAL app.current_tenant_id to tenantB inside RunInTenantTx)
		// plus the explicit tenant_id predicate must both scope to just these
		// two, not leak any of tenant A's 9 rows.
		require.EqualValues(t, 2, statsB.TotalSchedules)
		require.EqualValues(t, 2, statsB.ActiveSchedules)
		require.EqualValues(t, 0, statsB.PausedSchedules)
		require.EqualValues(t, 2, statsB.UpcomingThisWeek)
	})

	// --- Final deferred-reads phase: list/paginated methods --------------------
	// Tenant A now has 9 rows total: rschedA1Full, rschedA2Bare, six
	// rschedStat* rows, and rschedListRow (client Y). All eight remaining
	// methods take tenantID as a function parameter, so all are exercised
	// against tenant A/B exactly like GetByID/GetScheduleStats above.

	tA := sharedDomain.MustParseID(tenantA)
	idListRow := sharedDomain.MustParseID(rschedListRow)
	clientY := sharedDomain.MustParseID(rschedListClientY)
	propertyA := sharedDomain.MustParseID(rschedPropertyA)

	t.Run("sqlc GetByTenant paginates tenant A's full set", func(t *testing.T) {
		page1, total, err := sqlcRepo.GetByTenant(reqCtx, tA, 5, 0)
		require.NoError(t, err)
		require.EqualValues(t, 9, total)
		require.Len(t, page1, 5)
		page2, total2, err := sqlcRepo.GetByTenant(reqCtx, tA, 5, 5)
		require.NoError(t, err)
		require.EqualValues(t, 9, total2)
		require.Len(t, page2, 4)
	})

	t.Run("sqlc GetByTenant does not leak tenant B's rows", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByTenant(reqCtx, sharedDomain.MustParseID(tenantB), 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 2, total)
		for _, s := range got {
			require.Equal(t, tenantB, s.TenantID.String())
		}
	})

	t.Run("sqlc GetByClient filters by client", func(t *testing.T) {
		gotY, totalY, err := sqlcRepo.GetByClient(reqCtx, clientY, tA, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 1, totalY)
		require.Equal(t, rschedListRow, gotY[0].ID.String())

		_, totalA, err := sqlcRepo.GetByClient(reqCtx, sharedDomain.MustParseID(rschedClientA), tA, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 8, totalA, "the other eight tenant A rows share rschedClientA")
	})

	t.Run("sqlc GetByStatus filters by status", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByStatus(reqCtx, financialDomain.ScheduleStatusPaused, tA, 50, 0)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "rschedA2Bare + rschedStatPaused")
		ids := map[string]bool{}
		for _, s := range got {
			ids[s.ID.String()] = true
		}
		require.True(t, ids[rschedA2Bare])
		require.True(t, ids[rschedStatPaused])
	})

	t.Run("sqlc GetByProperty returns only the schedule linked to that property", func(t *testing.T) {
		got, err := sqlcRepo.GetByProperty(reqCtx, propertyA, tA)
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, rschedA1Full, got[0].ID.String())
	})

	t.Run("sqlc GetActiveSchedules returns tenant A's active rows only", func(t *testing.T) {
		got, err := sqlcRepo.GetActiveSchedules(reqCtx, tA)
		require.NoError(t, err)
		require.Len(t, got, 5)
		ids := map[string]bool{}
		for _, s := range got {
			require.Equal(t, financialDomain.ScheduleStatusActive, s.Status)
			ids[s.ID.String()] = true
		}
		require.True(t, ids[idListRow.String()])
	})

	t.Run("sqlc GetSchedulesDueForGeneration returns only the fixed-past-date active row", func(t *testing.T) {
		got, err := sqlcRepo.GetSchedulesDueForGeneration(reqCtx, tA, time.Now().UTC())
		require.NoError(t, err)
		require.Len(t, got, 1, "only rschedA1Full's fixed past next_generation_date has arrived")
		require.Equal(t, rschedA1Full, got[0].ID.String())
	})

	t.Run("sqlc GetUpcomingGenerations(7 days) matches UpcomingThisWeek", func(t *testing.T) {
		got, err := sqlcRepo.GetUpcomingGenerations(reqCtx, tA, 7)
		require.NoError(t, err)
		require.Len(t, got, 2, "rschedA1Full (past) + rschedStatActive1 (+3d)")
		ids := map[string]bool{}
		for _, s := range got {
			ids[s.ID.String()] = true
		}
		require.True(t, ids[rschedA1Full])
		require.True(t, ids[rschedStatActive1])
	})

	t.Run("sqlc GetSchedulesByFrequency filters by frequency", func(t *testing.T) {
		weekly, err := sqlcRepo.GetSchedulesByFrequency(reqCtx, financialDomain.FrequencyWeekly, tA)
		require.NoError(t, err)
		require.Len(t, weekly, 1)
		require.Equal(t, rschedA2Bare, weekly[0].ID.String())

		monthly, err := sqlcRepo.GetSchedulesByFrequency(reqCtx, financialDomain.FrequencyMonthly, tA)
		require.NoError(t, err)
		require.Len(t, monthly, 8, "every tenant A row except rschedA2Bare (weekly)")
	})

	// --- Phase B writes: Create/GetByID/Update/Delete/BulkUpdateStatus over the
	// same RLS-fenced pool. execRole already holds INSERT/UPDATE/DELETE on
	// financial.recurring_invoice_schedules (see the setup grants above), so
	// the write path is exercised on the SAME container/schema/pool as the
	// reads — no second testcontainer needed. GORM-vs-pgx parity coverage was
	// removed with the GORM implementation; there is nothing left to compare
	// against.

	t.Run("sqlc Create persists a fully-mapped row, tenant-scoped (RLS)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		clientID := sharedDomain.NewID()

		s := financialDomain.NewRecurringInvoiceSchedule(
			clientID, newTenant, createdBy,
			"Write Test Schedule", "Write Test Client", "Monthly Rent",
			financialDomain.FrequencyMonthly,
			mustParseTime(t, "2026-05-01T00:00:00Z"),
			"XOF",
		)

		require.NoError(t, sqlcRepo.Create(reqCtx, s), "pgx Create must succeed")

		tenantCtx := database.ContextWithTenant(reqCtx, newTenant.String())
		got, err := sqlcRepo.GetByID(tenantCtx, s.ID)
		require.NoError(t, err, "the written row must be readable back by its own tenant")
		require.NotNil(t, got)
		require.Equal(t, s.ID.String(), got.ID.String())
		require.Equal(t, newTenant.String(), got.TenantID.String())
		require.Equal(t, "Write Test Schedule", got.Name)
		require.Equal(t, clientID.String(), got.ClientID.String())
		require.Equal(t, financialDomain.ScheduleStatusActive, got.Status)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())

		// RLS: another tenant must not see the just-written row.
		otherTenantCtx := database.ContextWithTenant(reqCtx, sharedDomain.NewID().String())
		_, err = sqlcRepo.GetByID(otherTenantCtx, s.ID)
		require.Error(t, err, "a different tenant must not read the written row (RLS)")
	})

	t.Run("sqlc Update persists changes and is readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		clientID := sharedDomain.NewID()

		s := financialDomain.NewRecurringInvoiceSchedule(
			clientID, newTenant, createdBy,
			"Update Test Schedule", "Update Test Client", "Monthly Rent",
			financialDomain.FrequencyMonthly,
			mustParseTime(t, "2026-06-01T00:00:00Z"),
			"XOF",
		)
		require.NoError(t, sqlcRepo.Create(reqCtx, s))

		s.Name = "Renamed Schedule"
		s.Status = financialDomain.ScheduleStatusPaused
		s.UpdatedBy = sharedDomain.NewID()
		require.NoError(t, sqlcRepo.Update(reqCtx, s), "pgx Update must succeed")

		tenantCtx := database.ContextWithTenant(reqCtx, newTenant.String())
		updated, err := sqlcRepo.GetByID(tenantCtx, s.ID)
		require.NoError(t, err)
		require.Equal(t, "Renamed Schedule", updated.Name)
		require.Equal(t, financialDomain.ScheduleStatusPaused, updated.Status)
		require.Equal(t, s.UpdatedBy.String(), updated.UpdatedBy.String())
	})

	t.Run("sqlc Delete removes the row, tenant-scoped", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		clientID := sharedDomain.NewID()

		s := financialDomain.NewRecurringInvoiceSchedule(
			clientID, newTenant, createdBy,
			"Delete Test Schedule", "Delete Test Client", "Monthly Rent",
			financialDomain.FrequencyMonthly,
			mustParseTime(t, "2026-07-01T00:00:00Z"),
			"XOF",
		)
		require.NoError(t, sqlcRepo.Create(reqCtx, s))

		tenantCtx := database.ContextWithTenant(reqCtx, newTenant.String())
		require.NoError(t, sqlcRepo.Delete(tenantCtx, s.ID), "pgx Delete must succeed")

		_, err := sqlcRepo.GetByID(tenantCtx, s.ID)
		require.Error(t, err, "row must be gone after Delete")
	})

	t.Run("sqlc BulkPause/BulkResume update status for multiple schedules", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		clientID := sharedDomain.NewID()

		mk := func(name string) *financialDomain.RecurringInvoiceSchedule {
			s := financialDomain.NewRecurringInvoiceSchedule(
				clientID, newTenant, createdBy,
				name, "Bulk Test Client", "Monthly Rent",
				financialDomain.FrequencyMonthly,
				mustParseTime(t, "2026-08-01T00:00:00Z"),
				"XOF",
			)
			require.NoError(t, sqlcRepo.Create(reqCtx, s))
			return s
		}
		s1 := mk("Bulk 1")
		s2 := mk("Bulk 2")

		tenantCtx := database.ContextWithTenant(reqCtx, newTenant.String())
		require.NoError(t, sqlcRepo.BulkPause(tenantCtx, []sharedDomain.ID{s1.ID, s2.ID}))

		got1, err := sqlcRepo.GetByID(tenantCtx, s1.ID)
		require.NoError(t, err)
		require.Equal(t, financialDomain.ScheduleStatusPaused, got1.Status)
		got2, err := sqlcRepo.GetByID(tenantCtx, s2.ID)
		require.NoError(t, err)
		require.Equal(t, financialDomain.ScheduleStatusPaused, got2.Status)

		require.NoError(t, sqlcRepo.BulkResume(tenantCtx, []sharedDomain.ID{s1.ID, s2.ID}))
		got1, err = sqlcRepo.GetByID(tenantCtx, s1.ID)
		require.NoError(t, err)
		require.Equal(t, financialDomain.ScheduleStatusActive, got1.Status)
	})
}

// idStringsRS projects schedule ids to a comparable []string, used by the
// list-method parity checks above (named distinctly from renter_statement_list_read_test.go's
// idStrings, which operates on a different element type in the same package).
func idStringsRS(schedules []*financialDomain.RecurringInvoiceSchedule) []string {
	out := make([]string, 0, len(schedules))
	for _, s := range schedules {
		out = append(out, s.ID.String())
	}
	return out
}
