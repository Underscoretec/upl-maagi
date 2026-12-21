// Package sqlc_pilot — renter_accounts point reads over the sqlc/pgx seam.
//
// Drives the repository through its real seam:
// repositories.NewRenterAccountRepository(pilotPool). GetByID,
// GetByRenterID, GetByLeaseID, and GetActiveByRenter — called exactly as the
// services call them — must:
//
//	(a) return the caller's own account, fully mapped (Money balance and
//	    security deposit, nullable text/uuid/timestamptz fields, billing mode,
//	    audit);
//	(b) select the renter's most-recently-opened account for GetByRenterID
//	    (Order("opened_at DESC") + First() in GORM);
//	(c) select by lease_id for GetByLeaseID;
//	(d) select the renter's open account for GetActiveByRenter (closed_at IS
//	    NULL), and return a NotFoundError when the renter has no open account;
//	(e) return a NotFoundError for an account owned by another tenant (RLS
//	    hides it), matching the GORM path's not-found semantics; and
//	(f) parity: the GORM-backed repository (pilotPool == nil) resolves the
//	    same fixtures to the same field values.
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
	racctRenterA1  = "88880001-0000-0000-0000-000000000001"
	racctRenterA2  = "88880002-0000-0000-0000-000000000001"
	racctRenterB1  = "88880003-0000-0000-0000-000000000001"
	racctLeaseA1P  = "77770001-0000-0000-0000-000000000001" // renter A1's primary (most recent) account's lease
	racctLeaseA1O  = "77770001-0000-0000-0000-000000000002" // renter A1's older, closed account's lease
	racctLeaseA2   = "77770002-0000-0000-0000-000000000001"
	racctLeaseB1   = "77770003-0000-0000-0000-000000000001"
	racctPropertyA = "66660001-0000-0000-0000-000000000001"
	racctOwnerA    = "55550001-0000-0000-0000-000000000001"
	racctUnitA     = "44440001-0000-0000-0000-000000000001"
	racctEngageA   = "33330001-0000-0000-0000-000000000001"
	racctSettleInv = "22220001-0000-0000-0000-000000000001"

	racctA1Primary = "99900001-0000-0000-0000-000000000001" // tenant A, renter 1, active, most-recently opened
	racctA1Older   = "99900001-0000-0000-0000-000000000002" // tenant A, renter 1, closed, opened earlier
	racctA2Closed  = "99900002-0000-0000-0000-000000000001" // tenant A, renter 2, closed only (no active row)
	racctB1        = "99900003-0000-0000-0000-000000000001" // tenant B, renter 3
	// racctA3Current/racctRenterA3: tenant A, a THIRD renter, open, "current"
	// status, zero balance — exercises CountByStatus/CountAll's third status
	// bucket without perturbing renter 2's "closed only" fixture used by
	// GetActiveByRenter.
	racctA3Current = "99900004-0000-0000-0000-000000000001"
	racctRenterA3  = "88880004-0000-0000-0000-000000000001"
	racctLeaseA3   = "77770004-0000-0000-0000-000000000001"

	racctDeposit = `{"amount": 50000, "currency": "XOF"}`
)

func TestRenterAccountSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_racct_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_racct_app_" + suffix

	// ins builds a renter_accounts row. Nullable columns take "" ⇒ SQL NULL for
	// text/uuid, and openedAt/closedAt/settlementDueDate are raw SQL time
	// expressions so callers can pass NOW() or NOW() - INTERVAL '...'.
	ins := func(id, tenant, renter, lease, property, unitID, owner, engagementID,
		status, billingMode, balance, openedAt, closedAt,
		settlementDueDate, settlementInvoiceID, notes, metadata string) string {
		strOrNull := func(v string) string {
			if v == "" {
				return "NULL"
			}
			return "'" + v + "'"
		}
		rawOrNull := func(v string) string {
			if v == "" {
				return "NULL"
			}
			return v
		}
		metadataVal := "'{}'::jsonb"
		if metadata != "" {
			metadataVal = "'" + metadata + "'::jsonb"
		}
		return fmt.Sprintf(`INSERT INTO financial.renter_accounts
		    (id, tenant_id, renter_id, renter_name, renter_email, renter_phone,
		     lease_id, property_id, unit_id, owner_id, engagement_id, status,
		     billing_mode, balance, currency, security_deposit_held,
		     settlement_due_date, settlement_invoice_id, opened_at, closed_at,
		     notes, metadata, created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','John Renter','john@example.com','+221111111',
		            '%s','%s',%s,'%s',%s,'%s',
		            '%s','%s'::jsonb,'XOF','%s'::jsonb,
		            %s,%s,%s,%s,
		            %s,%s, NOW(), NOW(), '%s','%s', 1)`,
			id, tenant, renter,
			lease, property, strOrNull(unitID), owner, strOrNull(engagementID), status,
			billingMode, balance, racctDeposit,
			rawOrNull(settlementDueDate), strOrNull(settlementInvoiceID), openedAt, rawOrNull(closedAt),
			strOrNull(notes), metadataVal, actor, actor)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.renter_accounts (
		    id                       UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id                UUID NOT NULL,
		    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
		    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
		    created_by               UUID NOT NULL,
		    updated_by               UUID NOT NULL,
		    renter_id                UUID NOT NULL,
		    renter_name              VARCHAR(200),
		    renter_email             VARCHAR(200),
		    renter_phone             VARCHAR(50),
		    lease_id                 UUID NOT NULL,
		    property_id              UUID NOT NULL,
		    unit_id                  UUID,
		    owner_id                 UUID NOT NULL,
		    status                   VARCHAR(30) NOT NULL DEFAULT 'current',
		    balance                  JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    currency                 VARCHAR(3) NOT NULL DEFAULT 'XOF',
		    security_deposit_held    JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    settlement_due_date      TIMESTAMPTZ,
		    settlement_invoice_id    UUID,
		    opened_at                TIMESTAMPTZ NOT NULL DEFAULT now(),
		    closed_at                TIMESTAMPTZ,
		    notes                    TEXT,
		    metadata                 JSONB DEFAULT '{}'::jsonb,
		    version                  INT NOT NULL DEFAULT 1,
		    engagement_id            UUID,
		    billing_mode             VARCHAR(20) NOT NULL DEFAULT 'schedule'
		)`,
		`ALTER TABLE financial.renter_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.renter_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.renter_accounts
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, renter 1: two accounts. Primary was opened later and is still
		// active/in_arrears (fully populated nullable fields, billing_mode
		// "invoice"); Older was opened earlier and is closed/settled (all
		// nullable fields left NULL, billing_mode defaults to "schedule").
		ins(racctA1Primary, tenantA, racctRenterA1, racctLeaseA1P, racctPropertyA, racctUnitA, racctOwnerA, racctEngageA,
			"in_arrears", "invoice", moneyXOF,
			"NOW()", "",
			"NOW() + INTERVAL '30 days'", racctSettleInv, "primary account notes", `{"tier":"gold"}`),
		ins(racctA1Older, tenantA, racctRenterA1, racctLeaseA1O, racctPropertyA, "", racctOwnerA, "",
			"settled", "schedule", moneyBig,
			"NOW() - INTERVAL '30 days'", "NOW()",
			"", "", "", ""),
		// Tenant A, renter 2: closed only — GetActiveByRenter must NotFound.
		ins(racctA2Closed, tenantA, racctRenterA2, racctLeaseA2, racctPropertyA, "", racctOwnerA, "",
			"settled", "schedule", moneyXOF,
			"NOW() - INTERVAL '10 days'", "NOW()",
			"", "", "", ""),
		// Tenant B, renter 3: cross-tenant negative assertion.
		ins(racctB1, tenantB, racctRenterB1, racctLeaseB1, racctPropertyA, "", racctOwnerA, "",
			"current", "schedule", moneyXOF,
			"NOW()", "",
			"", "", "", ""),
		// Tenant A, renter 3: open, "current" status, zero balance — exercises
		// CountByStatus/CountAll's third status bucket without perturbing
		// GetTotalOutstanding (only positive, open balances are summed).
		ins(racctA3Current, tenantA, racctRenterA3, racctLeaseA3, racctPropertyA, "", racctOwnerA, "",
			"current", "schedule", `{"amount": 0, "currency": "XOF"}`,
			"NOW()", "",
			"", "", "", ""),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.renter_accounts TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.renter_accounts FROM %s`, execRole),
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
	idPrimary := sharedDomain.MustParseID(racctA1Primary)
	idOlder := sharedDomain.MustParseID(racctA1Older)
	idB1 := sharedDomain.MustParseID(racctB1)
	idRenterA1 := sharedDomain.MustParseID(racctRenterA1)
	idRenterA2 := sharedDomain.MustParseID(racctRenterA2)
	idRenterB1 := sharedDomain.MustParseID(racctRenterB1)
	idLeaseA1Primary := sharedDomain.MustParseID(racctLeaseA1P)
	idLeaseB1 := sharedDomain.MustParseID(racctLeaseB1)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewRenterAccountRepository(pool)

	t.Run("sqlc GetByID returns the caller's fully-mapped account", func(t *testing.T) {
		acct, err := sqlcRepo.GetByID(reqCtx, idPrimary, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, racctA1Primary, acct.ID.String())
		require.Equal(t, tenantA, acct.TenantID.String())
		require.Equal(t, racctRenterA1, acct.RenterID.String())
		require.Equal(t, "John Renter", acct.RenterName)
		require.Equal(t, "john@example.com", acct.RenterEmail)
		require.Equal(t, racctLeaseA1P, acct.LeaseID.String())
		require.Equal(t, racctPropertyA, acct.PropertyID.String())
		require.NotNil(t, acct.UnitID)
		require.Equal(t, racctUnitA, acct.UnitID.String())
		require.Equal(t, racctOwnerA, acct.OwnerID.String())
		require.NotNil(t, acct.EngagementID)
		require.Equal(t, racctEngageA, acct.EngagementID.String())
		require.Equal(t, financialDomain.RenterAccountStatusInArrears, acct.Status)
		require.Equal(t, financialDomain.BillingModeInvoice, acct.BillingMode)
		require.Equal(t, int64(80000), acct.Balance.Amount, "Money JSONB must decode")
		require.Equal(t, "XOF", acct.Balance.Currency)
		require.Equal(t, int64(50000), acct.SecurityDepositHeld.Amount, "security deposit Money JSONB must decode")
		require.NotNil(t, acct.SettlementDueDate)
		require.NotNil(t, acct.SettlementInvoiceID)
		require.Equal(t, racctSettleInv, acct.SettlementInvoiceID.String())
		require.Nil(t, acct.ClosedAt)
		require.Equal(t, "primary account notes", acct.Notes)
		require.JSONEq(t, `{"tier":"gold"}`, string(acct.Metadata), "metadata jsonb must decode")
		require.Equal(t, actor, acct.CreatedBy.String(), "audit created_by must be mapped")
	})

	t.Run("sqlc GetByID maps NULL nullable columns to zero values, matching GORM", func(t *testing.T) {
		acct, err := sqlcRepo.GetByID(reqCtx, idOlder, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, financialDomain.RenterAccountStatusSettled, acct.Status)
		require.Equal(t, financialDomain.BillingModeSchedule, acct.BillingMode)
		require.Nil(t, acct.UnitID, "NULL uuid ⇒ nil pointer")
		require.Nil(t, acct.EngagementID)
		require.Nil(t, acct.SettlementDueDate)
		require.Nil(t, acct.SettlementInvoiceID)
		require.NotNil(t, acct.ClosedAt, "closed row must carry a closed_at")
		require.Equal(t, "", acct.Notes)
	})

	t.Run("sqlc GetByRenterID returns the renter's most-recently-opened account", func(t *testing.T) {
		acct, err := sqlcRepo.GetByRenterID(reqCtx, idRenterA1, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, racctA1Primary, acct.ID.String(), "opened_at DESC ⇒ the newer row wins")
	})

	t.Run("sqlc GetByLeaseID returns the account for the given lease", func(t *testing.T) {
		acct, err := sqlcRepo.GetByLeaseID(reqCtx, idLeaseA1Primary, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, racctA1Primary, acct.ID.String())
	})

	t.Run("sqlc GetActiveByRenter returns the renter's open account", func(t *testing.T) {
		acct, err := sqlcRepo.GetActiveByRenter(reqCtx, idRenterA1, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, racctA1Primary, acct.ID.String())
	})

	t.Run("sqlc GetActiveByRenter NotFounds when the renter has no open account", func(t *testing.T) {
		got, err := sqlcRepo.GetActiveByRenter(reqCtx, idRenterA2, tA)
		require.Error(t, err, "renter 2's only account is closed")
		require.Nil(t, got)
	})

	t.Run("sqlc GetByID cannot see another tenant's account (RLS → NotFound)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB1, tA)
		require.Error(t, err, "RLS hides tenant B's row → NotFoundError, matching the GORM path")
		require.Nil(t, got)
	})

	t.Run("sqlc GetByRenterID cannot see another tenant's renter (RLS → NotFound)", func(t *testing.T) {
		got, err := sqlcRepo.GetByRenterID(reqCtx, idRenterB1, tA)
		require.Error(t, err)
		require.Nil(t, got)
	})

	t.Run("sqlc GetByLeaseID cannot see another tenant's lease (RLS → NotFound)", func(t *testing.T) {
		got, err := sqlcRepo.GetByLeaseID(reqCtx, idLeaseB1, tA)
		require.Error(t, err)
		require.Nil(t, got)
	})

	// --- Aggregates wave: GetTotalOutstanding, CountByStatus, CountAll ---------
	// Tenant A has 4 rows: A1Primary (in_arrears, open, 80000), A1Older
	// (settled, closed, 125000), A2Closed (settled, closed, 80000), A3Current
	// (current, open, 0). Only A1Primary is open with a positive balance, so
	// GetTotalOutstanding(tenant A) must be exactly 80000.

	t.Run("sqlc GetTotalOutstanding sums only open, positive balances for the caller's tenant", func(t *testing.T) {
		total, err := sqlcRepo.GetTotalOutstanding(reqCtx, tA)
		require.NoError(t, err)
		require.Equal(t, int64(80000), total.Amount)
		require.Equal(t, "XOF", total.Currency)
	})

	t.Run("sqlc GetTotalOutstanding scopes strictly to the requested tenant (RLS)", func(t *testing.T) {
		// Tenant B has exactly one open, positive-balance account (racctB1,
		// 80000). If RLS were not scoping the aggregate, this would also pick
		// up tenant A's 80000 and report 160000.
		total, err := sqlcRepo.GetTotalOutstanding(reqCtx, tB)
		require.NoError(t, err)
		require.Equal(t, int64(80000), total.Amount, "must be tenant B's own total only, not tenant A's leaking in")
	})

	t.Run("sqlc CountByStatus groups the caller's tenant only", func(t *testing.T) {
		counts, err := sqlcRepo.CountByStatus(reqCtx, tA)
		require.NoError(t, err)
		require.Equal(t, int64(1), counts[financialDomain.RenterAccountStatusInArrears])
		require.Equal(t, int64(2), counts[financialDomain.RenterAccountStatusSettled])
		require.Equal(t, int64(1), counts[financialDomain.RenterAccountStatusCurrent])
	})

	t.Run("sqlc CountAll counts only the caller's tenant", func(t *testing.T) {
		total, err := sqlcRepo.CountAll(reqCtx, tA)
		require.NoError(t, err)
		require.Equal(t, int64(4), total)
	})

}
