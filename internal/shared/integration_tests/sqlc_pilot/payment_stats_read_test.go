// Package sqlc_pilot — aggregates wave: payment stats.
//
// Drives repositories.NewPaymentRepository(pilotPool) through its two
// fixed-predicate aggregates: GetPaymentStats and GetPaymentVolumeByPeriod.
// Asserts:
//
//	(a) GetPaymentStats sums the LEGACY `amount` numeric column (× 100 for
//	    cents), not amount_json — matching the GORM raw SQL exactly;
//	(b) totals count every status while the by-type breakdown (feeding BOTH
//	    ByMethod and ByType — see payment_sqlc_reader.go) only counts
//	    completed rows;
//	(c) GetPaymentVolumeByPeriod's "day" grouping buckets same-day rows
//	    together and excludes non-completed/out-of-range rows; and
//	(d) sqlc/GORM parity plus cross-tenant isolation.
package sqlc_pilot

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

func TestPaymentStatsSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_paystat_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_paystat_app_" + suffix

	insert := func(id, tenant, payType, status string, amount float64, createdAt string) string {
		return fmt.Sprintf(`INSERT INTO financial.payments
		    (id, tenant_id, payment_number, payment_type, status, amount, currency,
		     created_by, updated_by, amount_json, created_at)
		    VALUES ('%s','%s','PAY-STAT-%s','%s','%s',%f,'XOF',
		            '%s','%s','{"amount": 0, "currency": "XOF"}'::jsonb, '%s'::timestamptz)`,
			id, tenant, id[len(id)-4:], payType, status, amount, actor, actor, createdAt)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.payments (
		    id uuid DEFAULT public.uuid_generate_v4() NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    payment_number character varying(100) NOT NULL,
		    invoice_id uuid,
		    property_id uuid,
		    payer_id uuid,
		    payment_type character varying(50) NOT NULL,
		    status character varying(50) DEFAULT 'pending',
		    amount numeric(15,2),
		    currency character varying(3) DEFAULT 'XOF',
		    payment_date date DEFAULT now() NOT NULL,
		    reference_number character varying(255),
		    payment_method_details jsonb,
		    processed_at timestamptz,
		    processor_reference character varying(255),
		    processing_fee numeric(15,2) DEFAULT 0,
		    description text,
		    notes text,
		    receipt_url text,
		    metadata jsonb DEFAULT '{}'::jsonb,
		    created_at timestamptz DEFAULT now(),
		    updated_at timestamptz DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid,
		    payment_reference character varying(100),
		    external_reference character varying(255),
		    payment_method character varying(100),
		    provider character varying(100),
		    provider_details jsonb DEFAULT '{}'::jsonb,
		    payee_id uuid,
		    payer_email character varying(255),
		    payer_phone character varying(50),
		    status_history jsonb DEFAULT '[]'::jsonb,
		    initiated_at timestamptz,
		    completed_at timestamptz,
		    expires_at timestamptz,
		    contract_id uuid,
		    category character varying(255),
		    tags jsonb DEFAULT '[]'::jsonb,
		    ip_address character varying(100),
		    user_agent text,
		    device_fingerprint text,
		    compliance_checks jsonb DEFAULT '[]'::jsonb,
		    error_code character varying(100),
		    error_message text,
		    failure_reason text,
		    retry_count integer DEFAULT 0,
		    next_retry_at timestamptz,
		    amount_json jsonb DEFAULT '{}'::jsonb,
		    collection_account_id uuid
		)`,
		`ALTER TABLE financial.payments ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.payments FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.payments
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, in [2026-01-01, 2026-12-31]:
		//   payA1+payA2: rent, completed, SAME DAY (2026-02-01) → day bucket 150000/2
		//   payA3:       commission, completed, 2026-04-01      → day bucket 20000/1
		//   payA4:       rent, FAILED                            → totals only
		//   payA5:       rent, PENDING                           → totals only
		insert("b0000001-0000-0000-0000-000000000001", tenantA, "rent", "completed", 1000.00, "2026-02-01T08:00:00Z"),
		insert("b0000001-0000-0000-0000-000000000002", tenantA, "rent", "completed", 500.00, "2026-02-01T18:00:00Z"),
		insert("b0000001-0000-0000-0000-000000000003", tenantA, "commission", "completed", 200.00, "2026-04-01T00:00:00Z"),
		insert("b0000001-0000-0000-0000-000000000004", tenantA, "rent", "failed", 300.00, "2026-05-01T00:00:00Z"),
		insert("b0000001-0000-0000-0000-000000000005", tenantA, "rent", "pending", 400.00, "2026-06-01T00:00:00Z"),
		// Tenant A, OUTSIDE the range — must be excluded entirely.
		insert("b0000001-0000-0000-0000-000000000006", tenantA, "rent", "completed", 99999.00, "2020-01-01T00:00:00Z"),
		// Tenant B — must never appear in tenant A's aggregates.
		insert("b0000002-0000-0000-0000-000000000001", tenantB, "rent", "completed", 777.00, "2026-02-01T00:00:00Z"),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.payments TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.120q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.payments FROM %s`, execRole),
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
	tB := sharedDomain.MustParseID(tenantB)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	reqCtx := database.ContextWithUserRole(database.ContextWithTenant(ctx, tenantA), "agency_admin")

	sqlcRepo := financialRepos.NewPaymentRepository(pool)

	t.Run("sqlc GetPaymentStats totals include every status, by-type maps only completed", func(t *testing.T) {
		stats, err := sqlcRepo.GetPaymentStats(reqCtx, tA, from, to)
		require.NoError(t, err)
		require.NotNil(t, stats)
		require.Equal(t, int64(5), stats.TotalCount, "5 in-range tenant-A rows regardless of status")
		require.Equal(t, int64(240000), stats.TotalAmount.Amount, "(1000+500+200+300+400)*100 cents")
		require.Equal(t, int64(3), stats.CompletedCount)
		require.Equal(t, int64(170000), stats.CompletedAmount.Amount, "(1000+500+200)*100 cents")
		require.Equal(t, int64(1), stats.FailedCount)
		require.Equal(t, int64(1), stats.PendingCount)
		require.Equal(t, int64(48000), stats.AvgAmount.Amount, "240000/5")
		require.InDelta(t, 60.0, stats.SuccessRate, 0.001, "3/5*100")

		require.Equal(t, int64(150000), stats.ByMethod["rent"].Amount, "completed rent only: (1000+500)*100")
		require.Equal(t, int64(20000), stats.ByMethod["commission"].Amount)
		require.Equal(t, stats.ByMethod, stats.ByType, "GORM's ByMethod/ByType both GROUP BY payment_type with the same predicate — identical maps")
	})

	t.Run("sqlc GetPaymentVolumeByPeriod (day) buckets same-day rows and excludes non-completed/out-of-range", func(t *testing.T) {
		volumes, err := sqlcRepo.GetPaymentVolumeByPeriod(reqCtx, tA, "day", from, to)
		require.NoError(t, err)
		require.Len(t, volumes, 2, "2026-02-01 bucket + 2026-04-01 bucket; failed/pending/out-of-range excluded")
		require.Equal(t, int64(150000), volumes[0].Amount.Amount)
		require.Equal(t, int64(2), volumes[0].Count)
		require.Equal(t, int64(20000), volumes[1].Amount.Amount)
		require.Equal(t, int64(1), volumes[1].Count)
	})

	t.Run("sqlc GetPaymentStats for tenant B never sees tenant A's rows", func(t *testing.T) {
		stats, err := sqlcRepo.GetPaymentStats(reqCtx, tB, from, to)
		require.NoError(t, err)
		require.Equal(t, int64(1), stats.TotalCount)
		require.Equal(t, int64(77700), stats.TotalAmount.Amount)
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory). The sqlc
	// GetPaymentStats/GetPaymentVolumeByPeriod fix a pre-existing GORM bug
	// (SUM(numeric(15,2)*100) rendered decimal-padded, which failed the int64 /
	// Money scan) via an explicit ::bigint cast on the SUM (see payment.sql).
}
