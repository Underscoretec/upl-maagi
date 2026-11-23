// Package sqlc_pilot holds the Phase-0 fail-closed RLS spike for the sqlc
// financial pilot (Track C) — the go/no-go gate for the whole migration.
//
// It proves that generated sqlc code, executed over a DEDICATED pgx pool and
// bound to a tx from database.RunInTenantTx, honours the exact same tenant
// isolation the GORM/lib-pq path enforces:
//
//	(a) a query via RunInTenantTx for tenant A returns ONLY tenant-A rows, and a
//	    lookup of a tenant-B id from tenant A's context returns no row; and
//	(b) a query issued on the dedicated pool OUTSIDE the helpers is denied
//	    (permission denied — the login role holds no direct table grant, exactly
//	    like prod's NOINHERIT maagi_app after direct grants were revoked).
//
// Lives as a subpackage of integration_tests so it gets its OWN test binary:
// the spike sets the process-global database.executionRole via SetExecutionRole,
// which must not leak into sibling packages. It reuses SetupTestDatabase from the
// parent package (the sanctioned framework) — no parallel services: pattern.
//
// Why a non-superuser login role + a NOLOGIN execution role are mandatory: RLS
// (even FORCE) is bypassed by superusers. The container bootstrap user (testuser)
// is a superuser, so SEEDING runs through it, but every ENFORCEMENT assertion
// runs on the pilot pgx pool authenticated as a plain login role that must
// SET LOCAL ROLE into the execution role to touch tables at all — mirroring prod.
package sqlc_pilot

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	"maagi/internal/shared/infrastructure/database"
)

// Fixed, well-formed identifiers so assertions can reason about exactly which
// tenant's rows are visible.
const (
	tenantA = "11111111-1111-1111-1111-111111111111"
	tenantB = "22222222-2222-2222-2222-222222222222"

	stmtA1 = "a5000000-0000-0000-0000-000000000001"
	stmtA2 = "a5000000-0000-0000-0000-000000000002"
	stmtB1 = "b5000000-0000-0000-0000-000000000001"

	actor    = "0000000a-0000-0000-0000-0000000000ac"
	moneyXOF = `{"amount": 80000, "currency": "XOF"}`
	moneyBig = `{"amount": 125000, "currency": "XOF"}`
)

// TestSQLCFinancialPilotRLSSpikeIntegration is the pilot's go/no-go gate.
// The `Integration` suffix lets `make test-integration`'s -run "Integration"
// filter pick it up without Makefile changes.
func TestSQLCFinancialPilotRLSSpikeIntegration(t *testing.T) {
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
	loginRole := "sqlc_pilot_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_pilot_app_" + suffix // NOLOGIN role assumed via SET LOCAL ROLE

	// ---- Setup as the container superuser (testuser) -----------------------
	// DDL mirrors the production migration
	// 20260903035031_create_renter_statements.sql and the app.current_tenant()
	// helper from 20260312000001_create_app_helper_functions.sql. One statement
	// per Exec so a failure points at the exact line.
	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,

		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid
		    LANGUAGE sql STABLE SECURITY DEFINER
		    SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,

		`CREATE TABLE financial.renter_statements (
		    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id         UUID NOT NULL,
		    statement_number  VARCHAR(64) NOT NULL,
		    lease_id          UUID NOT NULL,
		    client_id         UUID NOT NULL,
		    as_of_date        TIMESTAMP WITH TIME ZONE NOT NULL,
		    period_start      TIMESTAMP WITH TIME ZONE,
		    period_end        TIMESTAMP WITH TIME ZONE,
		    current_charge    JSONB NOT NULL,
		    arrears_total     JSONB NOT NULL,
		    total_due         JSONB NOT NULL,
		    open_invoices     JSONB NOT NULL DEFAULT '[]'::jsonb,
		    created_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		    updated_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		    created_by        UUID NOT NULL,
		    updated_by        UUID NOT NULL
		)`,
		`ALTER TABLE financial.renter_statements ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.renter_statements FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.renter_statements
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Seed: two statements for tenant A, one for tenant B (superuser → RLS bypassed).
		seedStmt(stmtA1, tenantA, "AVIS-A-0001", moneyXOF),
		seedStmt(stmtA2, tenantA, "AVIS-A-0002", moneyBig),
		seedStmt(stmtB1, tenantB, "AVIS-B-0001", moneyXOF),

		// Execution role (NOLOGIN) — holds the real table grants; RLS applies to it.
		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.renter_statements TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),

		// Login role (NOINHERIT) — the pilot pool authenticates as this. It is a
		// MEMBER of the execution role (so it can SET LOCAL ROLE into it) but holds
		// NO direct table grant: NOINHERIT means a bare query is denied until the
		// role is assumed. Give it schema USAGE so the denial is specifically at
		// the table, mirroring prod's "permission denied for ... renter_statements".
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
			fmt.Sprintf(`REVOKE ALL ON financial.renter_statements FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, execRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	// Configure the helpers to assume the execution role, exactly as cmd/api does
	// from DB_EXECUTION_ROLE. Restore the prior value so the global doesn't leak.
	prevRole := database.GetExecutionRole()
	database.SetExecutionRole(execRole)
	defer database.SetExecutionRole(prevRole)

	// ---- The dedicated, fenced pilot pool, authenticated as the login role ----
	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	pool, err := database.NewPilotPgxPool(ctx, loginDSN)
	require.NoError(t, err, "failed to open pilot pgx pool")
	defer pool.Close()

	// ---------------------------------------------------------------------------
	// (a) Reads via RunInTenantTx are scoped to the caller's tenant.
	// ---------------------------------------------------------------------------
	t.Run("tenant A sees only tenant-A rows via RunInTenantTx", func(t *testing.T) {
		err := database.RunInTenantTx(ctx, pool, tenantA, "agency_admin", func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			total, err := q.CountRenterStatements(ctx)
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			require.Equal(t, int64(2), total, "tenant A must see exactly its two statements")

			// The pilot query for a tenant-A id succeeds and decodes the Money/JSONB
			// overrides through the domain value objects.
			row, err := q.GetRenterStatementByID(ctx, mustPgUUID(stmtA1))
			if err != nil {
				return fmt.Errorf("get A1: %w", err)
			}
			require.Equal(t, "AVIS-A-0001", row.StatementNumber)
			require.Equal(t, int64(80000), row.CurrentCharge.Amount, "Money override must decode amount")
			require.Equal(t, "XOF", row.CurrentCharge.Currency, "Money override must decode currency")
			require.NotNil(t, row.OpenInvoices, "StatementOpenInvoices override must decode (empty slice)")

			// A tenant-B id is invisible from tenant A's context: RLS yields no row.
			_, err = q.GetRenterStatementByID(ctx, mustPgUUID(stmtB1))
			require.ErrorIs(t, err, pgx.ErrNoRows, "tenant A must NOT be able to read a tenant-B statement")
			return nil
		})
		require.NoError(t, err)
	})

	t.Run("switching tenant hides the other tenant's rows", func(t *testing.T) {
		err := database.RunInTenantTx(ctx, pool, tenantB, "agency_admin", func(ctx context.Context, tx pgx.Tx) error {
			total, err := financialsqlc.NewQuerier(tx).CountRenterStatements(ctx)
			if err != nil {
				return err
			}
			require.Equal(t, int64(1), total, "tenant B must see only its single statement")
			return nil
		})
		require.NoError(t, err)
	})

	// ---------------------------------------------------------------------------
	// (b) A query on the dedicated pool OUTSIDE the helpers is denied.
	// ---------------------------------------------------------------------------
	t.Run("bare pool query outside the helpers is denied by grants (fail closed)", func(t *testing.T) {
		var n int64
		err := pool.QueryRow(ctx, "SELECT count(*) FROM financial.renter_statements").Scan(&n)
		require.Error(t, err, "a bare query on the pilot pool must NOT succeed — no role assumed, no grants")
		require.Contains(t, strings.ToLower(err.Error()), "permission denied",
			"expected a grant denial (prod NOINHERIT posture), got: %v", err)
	})

	// ---------------------------------------------------------------------------
	// Fail-closed guardrails on the helpers themselves.
	// ---------------------------------------------------------------------------
	t.Run("RunInTenantTx refuses an empty tenantID", func(t *testing.T) {
		err := database.RunInTenantTx(ctx, pool, "", "agency_admin", func(ctx context.Context, tx pgx.Tx) error {
			t.Fatalf("fn must never run when tenantID is empty")
			return nil
		})
		require.Error(t, err, "empty tenantID must fail closed, never run unscoped")
	})

	t.Run("RunInSystemTx sees zero tenant rows (no tenant GUC)", func(t *testing.T) {
		err := database.RunInSystemTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
			// SET LOCAL ROLE is applied (grants present), but no app.current_tenant_id
			// is set, so tenant-scoped RLS sees NULL and returns nothing.
			total, err := financialsqlc.NewQuerier(tx).CountRenterStatements(ctx)
			if err != nil {
				return err
			}
			require.Equal(t, int64(0), total, "system context has no tenant GUC → zero tenant rows")
			return nil
		})
		require.NoError(t, err)
	})

	// Guard against a silent regression where a nil pool would panic instead of erroring.
	t.Run("nil pool errors, not panics", func(t *testing.T) {
		require.Error(t, database.RunInTenantTx(ctx, nil, tenantA, "r", func(context.Context, pgx.Tx) error { return nil }))
		require.Error(t, database.RunInSystemTx(ctx, nil, func(context.Context, pgx.Tx) error { return nil }))
	})
}

// seedStmt builds an INSERT for one renter_statement row (superuser context).
func seedStmt(id, tenant, number, charge string) string {
	return fmt.Sprintf(`INSERT INTO financial.renter_statements
	    (id, tenant_id, statement_number, lease_id, client_id, as_of_date,
	     current_charge, arrears_total, total_due, open_invoices, created_by, updated_by)
	    VALUES ('%s','%s','%s', uuid_generate_v4(), uuid_generate_v4(), NOW(),
	            '%s'::jsonb, '%s'::jsonb, '%s'::jsonb, '[]'::jsonb, '%s','%s')`,
		id, tenant, number, charge, moneyXOF, charge, actor, actor)
}

// mustPgUUID converts a canonical UUID string to a pgtype.UUID for a sqlc arg.
func mustPgUUID(s string) pgtype.UUID {
	u := uuid.MustParse(s)
	return pgtype.UUID{Bytes: [16]byte(u), Valid: true}
}

// substituteUserPassword swaps the user= and password= fields of a
// space-separated key=value DSN, leaving every other field untouched. Used to
// derive the login-role DSN from the testcontainer's superuser DSN.
func substituteUserPassword(baseDSN, newUser, newPwd string) string {
	parts := strings.Split(baseDSN, " ")
	for i, kv := range parts {
		switch {
		case strings.HasPrefix(kv, "user="):
			parts[i] = "user=" + newUser
		case strings.HasPrefix(kv, "password="):
			parts[i] = "password=" + newPwd
		}
	}
	return strings.Join(parts, " ")
}
