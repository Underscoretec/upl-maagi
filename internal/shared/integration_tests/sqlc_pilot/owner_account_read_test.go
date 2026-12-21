// Package sqlc_pilot — Phase-1 read migration: owner_accounts.
//
// Drives the migration through the real repository seam:
// repositories.NewOwnerAccountRepository(pilotPool). GetByID,
// GetByOwnerID, and GetActiveByOwner — called exactly as the services call
// them — must:
//
//	(a) return the caller's own account, fully mapped (Money balance, nullable
//	    text/uuid/timestamptz fields, audit);
//	(b) select the owner's most-recently-opened account for GetByOwnerID
//	    (Order("opened_at DESC") + First() in GORM);
//	(c) select the owner's open account for GetActiveByOwner (closed_at IS NULL),
//	    and return a NotFoundError when the owner has no open account;
//	(d) return a NotFoundError for an account owned by another tenant (RLS hides
//	    it), matching the GORM path's not-found semantics; and
//	(e) parity: the GORM-backed repository (pilotPool == nil) resolves the same
//	    fixtures to the same field values.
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
	oacctA1Primary  = "eeee0001-0000-0000-0000-000000000001" // tenant A, owner 1, active, most-recently opened
	oacctA1Older    = "eeee0001-0000-0000-0000-000000000002" // tenant A, owner 1, closed, opened earlier
	oacctA2Closed   = "eeee0002-0000-0000-0000-000000000001" // tenant A, owner 2, closed only (no active row)
	oacctB1         = "eeee0003-0000-0000-0000-000000000001" // tenant B, owner 3
	ownerA1         = "ffff0001-0000-0000-0000-000000000001"
	ownerA2         = "ffff0002-0000-0000-0000-000000000001"
	ownerB1         = "ffff0003-0000-0000-0000-000000000001"
	oacctPaySchedID = "cccc0001-0000-0000-0000-000000000001"
	oacctBankAcctID = "cccc0002-0000-0000-0000-000000000001"
	oacctStmtID     = "cccc0003-0000-0000-0000-000000000001"

	// oacctA3Suspended/ownerA3: tenant A, a THIRD owner, open but suspended
	// with a zero balance — exercises CountByStatus/CountAll's third status
	// bucket without perturbing GetTotalOwed (only positive, open balances are
	// summed) or owner 2's "no open account" fixture used by GetActiveByOwner.
	oacctA3Suspended = "eeee0004-0000-0000-0000-000000000001"
	ownerA3          = "ffff0004-0000-0000-0000-000000000001"
)

func TestOwnerAccountSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_oacct_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_oacct_app_" + suffix

	// ins builds an owner_accounts row. Nullable columns take "" ⇒ SQL NULL for
	// text/uuid, and openedAt/closedAt are raw SQL time expressions so callers can
	// pass NOW() or NOW() - INTERVAL '...'.
	ins := func(id, tenant, owner, status, balance, openedAt, closedAt,
		commissionType, commissionRate, paymentScheduleID, bankAcctID, stmtID,
		lastPayoutDate, notes, metadata string) string {
		strOrNull := func(v string) string {
			if v == "" {
				return "NULL"
			}
			return "'" + v + "'"
		}
		closedVal := "NULL"
		if closedAt != "" {
			closedVal = closedAt
		}
		commissionRateVal := "NULL"
		if commissionRate != "" {
			commissionRateVal = commissionRate
		}
		lastPayoutVal := "NULL"
		if lastPayoutDate != "" {
			lastPayoutVal = lastPayoutDate
		}
		metadataVal := "'{}'::jsonb"
		if metadata != "" {
			metadataVal = "'" + metadata + "'::jsonb"
		}
		return fmt.Sprintf(`INSERT INTO financial.owner_accounts
		    (id, tenant_id, owner_id, owner_name, owner_email, owner_phone, status,
		     balance, currency, commission_type, commission_rate, payment_schedule_id,
		     primary_bank_account_id, tax_management, last_statement_id, last_payout_date,
		     opened_at, closed_at, notes, metadata, created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','Jane Owner','jane@example.com','+221000000','%s',
		            '%s'::jsonb,'XOF',%s,%s,%s,
		            %s,'owner',%s,%s,
		            %s,%s,%s,%s, NOW(), NOW(), '%s','%s', 1)`,
			id, tenant, owner, status,
			balance, strOrNull(commissionType), commissionRateVal, strOrNull(paymentScheduleID),
			strOrNull(bankAcctID), strOrNull(stmtID), lastPayoutVal,
			openedAt, closedVal, strOrNull(notes), metadataVal, actor, actor)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.owner_accounts (
		    id                       UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id                UUID NOT NULL,
		    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
		    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
		    created_by               UUID NOT NULL,
		    updated_by               UUID NOT NULL,
		    owner_id                 UUID NOT NULL,
		    owner_name               VARCHAR(200),
		    owner_email              VARCHAR(200),
		    owner_phone              VARCHAR(50),
		    status                   VARCHAR(30) NOT NULL DEFAULT 'active',
		    balance                  JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    currency                 VARCHAR(3) NOT NULL DEFAULT 'XOF',
		    commission_type          VARCHAR(20),
		    commission_rate          NUMERIC(5,2),
		    payment_schedule_id      UUID,
		    primary_bank_account_id  UUID,
		    tax_management           VARCHAR(20) DEFAULT 'owner',
		    last_statement_id        UUID,
		    last_payout_date         TIMESTAMPTZ,
		    opened_at                TIMESTAMPTZ NOT NULL DEFAULT now(),
		    closed_at                TIMESTAMPTZ,
		    notes                    TEXT,
		    metadata                 JSONB DEFAULT '{}'::jsonb,
		    version                  INT NOT NULL DEFAULT 1,
		    account_state            character varying(30) NOT NULL DEFAULT 'good_standing'
		)`,
		`ALTER TABLE financial.owner_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.owner_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.owner_accounts
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, owner 1: two accounts. Primary was opened later and is still
		// active (fully populated nullable fields); Older was opened earlier and
		// is closed (all nullable fields left NULL).
		ins(oacctA1Primary, tenantA, ownerA1, "active", moneyXOF,
			"NOW()", "",
			"percentage", "12.50", oacctPaySchedID, oacctBankAcctID, oacctStmtID,
			"NOW()", "primary account notes", `{"tier":"gold"}`),
		ins(oacctA1Older, tenantA, ownerA1, "closed", moneyBig,
			"NOW() - INTERVAL '30 days'", "NOW()",
			"", "", "", "", "",
			"", "", ""),
		// Tenant A, owner 2: closed only — GetActiveByOwner must NotFound.
		ins(oacctA2Closed, tenantA, ownerA2, "closed", moneyXOF,
			"NOW() - INTERVAL '10 days'", "NOW()",
			"", "", "", "", "",
			"", "", ""),
		// Tenant B, owner 3: cross-tenant negative assertion.
		ins(oacctB1, tenantB, ownerB1, "active", moneyXOF,
			"NOW()", "",
			"", "", "", "", "",
			"", "", ""),
		// Tenant A, owner 3: open but suspended with a zero balance.
		ins(oacctA3Suspended, tenantA, ownerA3, "suspended", `{"amount": 0, "currency": "XOF"}`,
			"NOW()", "",
			"", "", "", "", "",
			"", "", ""),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.owner_accounts TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.owner_accounts FROM %s`, execRole),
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

	tA := sharedDomain.MustParseID(tenantA)
	tB := sharedDomain.MustParseID(tenantB)
	idPrimary := sharedDomain.MustParseID(oacctA1Primary)
	idOlder := sharedDomain.MustParseID(oacctA1Older)
	idB1 := sharedDomain.MustParseID(oacctB1)
	idOwnerA1 := sharedDomain.MustParseID(ownerA1)
	idOwnerA2 := sharedDomain.MustParseID(ownerA2)
	idOwnerB1 := sharedDomain.MustParseID(ownerB1)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewOwnerAccountRepository(pool)

	t.Run("sqlc GetByID returns the caller's fully-mapped account", func(t *testing.T) {
		acct, err := sqlcRepo.GetByID(reqCtx, idPrimary, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, oacctA1Primary, acct.ID.String())
		require.Equal(t, tenantA, acct.TenantID.String())
		require.Equal(t, ownerA1, acct.OwnerID.String())
		require.Equal(t, "Jane Owner", acct.OwnerName)
		require.Equal(t, "jane@example.com", acct.OwnerEmail)
		require.Equal(t, financialDomain.OwnerAccountStatusActive, acct.Status)
		require.Equal(t, int64(80000), acct.Balance.Amount, "Money JSONB must decode")
		require.Equal(t, "XOF", acct.Balance.Currency)
		require.Equal(t, "percentage", acct.CommissionType)
		require.InDelta(t, 12.50, acct.CommissionRate, 0.001)
		require.NotNil(t, acct.PaymentScheduleID)
		require.Equal(t, oacctPaySchedID, acct.PaymentScheduleID.String())
		require.NotNil(t, acct.PrimaryBankAccountID)
		require.Equal(t, oacctBankAcctID, acct.PrimaryBankAccountID.String())
		require.Equal(t, "owner", acct.TaxManagement)
		require.NotNil(t, acct.LastStatementID)
		require.Equal(t, oacctStmtID, acct.LastStatementID.String())
		require.NotNil(t, acct.LastPayoutDate)
		require.Nil(t, acct.ClosedAt)
		require.Equal(t, "primary account notes", acct.Notes)
		require.JSONEq(t, `{"tier":"gold"}`, string(acct.Metadata), "metadata jsonb must decode")
		require.Equal(t, actor, acct.CreatedBy.String(), "audit created_by must be mapped")
	})

	t.Run("sqlc GetByID maps NULL nullable columns to zero values, matching GORM", func(t *testing.T) {
		acct, err := sqlcRepo.GetByID(reqCtx, idOlder, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, financialDomain.OwnerAccountStatusClosed, acct.Status)
		require.Equal(t, "", acct.CommissionType)
		require.Equal(t, float64(0), acct.CommissionRate, "NULL numeric ⇒ 0")
		require.Nil(t, acct.PaymentScheduleID, "NULL uuid ⇒ nil pointer")
		require.Nil(t, acct.PrimaryBankAccountID)
		require.Nil(t, acct.LastStatementID)
		require.Nil(t, acct.LastPayoutDate)
		require.NotNil(t, acct.ClosedAt, "closed row must carry a closed_at")
		require.Equal(t, "", acct.Notes)
	})

	t.Run("sqlc GetByOwnerID returns the owner's most-recently-opened account", func(t *testing.T) {
		acct, err := sqlcRepo.GetByOwnerID(reqCtx, idOwnerA1, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, oacctA1Primary, acct.ID.String(), "opened_at DESC ⇒ the newer row wins")
	})

	t.Run("sqlc GetActiveByOwner returns the owner's open account", func(t *testing.T) {
		acct, err := sqlcRepo.GetActiveByOwner(reqCtx, idOwnerA1, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, oacctA1Primary, acct.ID.String())
	})

	t.Run("sqlc GetActiveByOwner NotFounds when the owner has no open account", func(t *testing.T) {
		got, err := sqlcRepo.GetActiveByOwner(reqCtx, idOwnerA2, tA)
		require.Error(t, err, "owner 2's only account is closed")
		require.Nil(t, got)
	})

	t.Run("sqlc GetByID cannot see another tenant's account (RLS → NotFound)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB1, tA)
		require.Error(t, err, "RLS hides tenant B's row → NotFoundError, matching the GORM path")
		require.Nil(t, got)
	})

	t.Run("sqlc GetByOwnerID cannot see another tenant's owner (RLS → NotFound)", func(t *testing.T) {
		got, err := sqlcRepo.GetByOwnerID(reqCtx, idOwnerB1, tA)
		require.Error(t, err)
		require.Nil(t, got)
	})

	// --- Aggregates wave: GetTotalOwed, CountByStatus, CountAll -----------------
	// Tenant A has 4 rows: A1Primary (active, open, 80000), A1Older (closed,
	// 125000), A2Closed (closed, 80000), A3Suspended (suspended, open, 0).
	// Only A1Primary is open with a positive balance, so GetTotalOwed(tenant A)
	// must be exactly 80000 — not 80000+0 from A3Suspended's zero balance, and
	// not inflated by tenant B's 80000.

	t.Run("sqlc GetTotalOwed sums only open, positive balances for the caller's tenant", func(t *testing.T) {
		total, err := sqlcRepo.GetTotalOwed(reqCtx, tA)
		require.NoError(t, err)
		require.Equal(t, int64(80000), total.Amount)
		require.Equal(t, "XOF", total.Currency)
	})

	t.Run("sqlc GetTotalOwed scopes strictly to the requested tenant (RLS)", func(t *testing.T) {
		// Tenant B has exactly one open, positive-balance account (oacctB1,
		// 80000). If RLS were not scoping the aggregate, this would also pick
		// up tenant A's 80000 and report 160000.
		total, err := sqlcRepo.GetTotalOwed(reqCtx, tB)
		require.NoError(t, err)
		require.Equal(t, int64(80000), total.Amount, "must be tenant B's own total only, not tenant A's leaking in")
	})

	t.Run("sqlc CountByStatus groups the caller's tenant only", func(t *testing.T) {
		counts, err := sqlcRepo.CountByStatus(reqCtx, tA)
		require.NoError(t, err)
		require.Equal(t, int64(1), counts[financialDomain.OwnerAccountStatusActive])
		require.Equal(t, int64(2), counts[financialDomain.OwnerAccountStatusClosed])
		require.Equal(t, int64(1), counts[financialDomain.OwnerAccountStatusSuspended])
		require.NotContains(t, counts, financialDomain.OwnerAccountStatus("nonexistent"))
	})

	t.Run("sqlc CountAll counts only the caller's tenant", func(t *testing.T) {
		total, err := sqlcRepo.CountAll(reqCtx, tA)
		require.NoError(t, err)
		require.Equal(t, int64(4), total)
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}
