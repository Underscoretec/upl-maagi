// Package sqlc_pilot — disbursement reads + writes (Phase B: GORM removed
// entirely from DisbursementRepository).
//
// Drives repositories.NewDisbursementRepository(pilotPool) through its
// fixed-shape read (FindByID) and variable-filter read (List). Asserts the
// sqlc path maps rows correctly (Money amount, payee/method/status, audit,
// snapshot jsonb) and honours RLS (cross-tenant → ErrDisbursementNotFound /
// filtered out of List). TestDisbursementSQLCWriteIntegration (bottom of file)
// covers the pgx WRITE path (Create/Update) — GORM-vs-pgx parity coverage was
// removed with the GORM implementation; there is nothing left to compare
// against.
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
	disbA        = "dddd0001-0000-0000-0000-000000000001" // tenant A
	disbB        = "dddd0002-0000-0000-0000-000000000001" // tenant B
	disbPayee    = "0000000e-0000-0000-0000-0000000000d1"
	disbAVendor  = "dddd0001-0000-0000-0000-000000000002" // tenant A, vendor payee, confirmed, mobile_money
	disbAOwner2  = "dddd0001-0000-0000-0000-000000000003" // tenant A, owner payee, cancelled, cash, low amount
	disbVendorID = "0000000e-0000-0000-0000-0000000000d2"
)

func TestDisbursementSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_disb_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_disb_app_" + suffix

	ins := func(id, tenant, amount, createdAt string) string {
		return fmt.Sprintf(`INSERT INTO financial.disbursement
		    (id, tenant_id, created_at, updated_at, created_by, updated_by,
		     payee_type, payee_id, payee_snapshot, amount, method, status,
		     notes, reference, metadata, deposit_reference, confirmation_reference)
		    VALUES ('%s','%s','%s'::timestamptz,'%s'::timestamptz,'%s','%s',
		            'owner','%s','{"name":"Payee"}'::jsonb,'%s'::jsonb,'bank_transfer','draft',
		            '','','{}'::jsonb,'','')`,
			id, tenant, createdAt, createdAt, actor, actor, disbPayee, amount)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.disbursement (
		    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id UUID NOT NULL,
		    created_at TIMESTAMPTZ NOT NULL, updated_at TIMESTAMPTZ NOT NULL,
		    created_by UUID NOT NULL, updated_by UUID NOT NULL,
		    payee_type TEXT NOT NULL, payee_id UUID NOT NULL, payee_snapshot JSONB NOT NULL,
		    amount JSONB NOT NULL, method TEXT NOT NULL,
		    destination_id UUID, destination_snapshot JSONB,
		    status TEXT NOT NULL DEFAULT 'draft',
		    signature_requested_at TIMESTAMPTZ, signature_requested_by UUID,
		    deposited_at TIMESTAMPTZ, deposited_by UUID, deposit_document_id UUID,
		    confirmed_at TIMESTAMPTZ, confirmed_by UUID, confirmation_document_id UUID,
		    validated_at TIMESTAMPTZ, validated_by UUID,
		    cancelled_at TIMESTAMPTZ, cancelled_by UUID, cancellation_reason TEXT,
		    failed_at TIMESTAMPTZ, failed_by UUID, failure_reason TEXT,
		    source_type TEXT, source_id UUID, ledger_transaction_id UUID,
		    notes TEXT NOT NULL DEFAULT '', reference TEXT NOT NULL DEFAULT '',
		    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
		    deposit_reference TEXT NOT NULL DEFAULT '',
		    confirmation_reference TEXT NOT NULL DEFAULT ''
		)`,
		`ALTER TABLE financial.disbursement ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.disbursement FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.disbursement
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		ins(disbA, tenantA, moneyXOF, "2026-01-15T00:00:00Z"),
		ins(disbB, tenantB, moneyBig, "2026-01-20T00:00:00Z"),

		// List fixtures: tenant A, varied payee_type/method/status/amount/date/notes
		// so each of DisbursementFilters' 8 predicates has a distinguishing row.
		fmt.Sprintf(`INSERT INTO financial.disbursement
		    (id, tenant_id, created_at, updated_at, created_by, updated_by,
		     payee_type, payee_id, payee_snapshot, amount, method, status,
		     notes, reference, metadata, deposit_reference, confirmation_reference)
		    VALUES ('%s','%s','2026-02-01T00:00:00Z','2026-02-01T00:00:00Z','%s','%s',
		            'vendor','%s','{"name":"Acme Vendor","code":"V001"}'::jsonb,
		            '{"amount": 150000, "currency": "XOF"}'::jsonb,'mobile_money','confirmed',
		            'Urgent payment','REF-1','{}'::jsonb,'','')`,
			disbAVendor, tenantA, actor, actor, disbVendorID),
		fmt.Sprintf(`INSERT INTO financial.disbursement
		    (id, tenant_id, created_at, updated_at, created_by, updated_by,
		     payee_type, payee_id, payee_snapshot, amount, method, status,
		     notes, reference, metadata, deposit_reference, confirmation_reference)
		    VALUES ('%s','%s','2026-03-01T00:00:00Z','2026-03-01T00:00:00Z','%s','%s',
		            'owner','%s','{"name":"Small Owner","code":"O002"}'::jsonb,
		            '{"amount": 30000, "currency": "XOF"}'::jsonb,'cash','cancelled',
		            '','REF-2','{}'::jsonb,'','')`,
			disbAOwner2, tenantA, actor, actor, disbPayee),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.disbursement TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	setup = append(setup, partyTitleTables(execRole)...)
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.70q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.disbursement FROM %s`, execRole),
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
	idA := sharedDomain.MustParseID(disbA)
	idB := sharedDomain.MustParseID(disbB)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewDisbursementRepository(pool)

	t.Run("sqlc FindByID returns the caller's fully-mapped disbursement", func(t *testing.T) {
		d, err := sqlcRepo.FindByID(reqCtx, idA, tA)
		require.NoError(t, err)
		require.NotNil(t, d)
		require.Equal(t, disbA, d.ID.String())
		require.Equal(t, tenantA, d.TenantID.String())
		require.Equal(t, financialDomain.PayeeTypeOwner, d.PayeeType)
		require.Equal(t, disbPayee, d.PayeeID.String())
		require.Equal(t, financialDomain.DisbursementMethodBankTransfer, d.Method)
		require.Equal(t, financialDomain.DisbursementStatusDraft, d.Status)
		require.Equal(t, int64(80000), d.Amount.Amount, "Money JSONB must decode")
		require.Equal(t, "XOF", d.Amount.Currency)
		require.Equal(t, actor, d.CreatedBy.String(), "audit created_by must be mapped")
		require.JSONEq(t, `{"name":"Payee"}`, string(d.PayeeSnapshot), "snapshot jsonb must round-trip")
		require.Nil(t, d.DestinationID, "nullable destination_id NULL ⇒ nil")
	})

	t.Run("sqlc FindByID cross-tenant → ErrDisbursementNotFound (RLS)", func(t *testing.T) {
		_, err := sqlcRepo.FindByID(reqCtx, idB, tA)
		require.True(t, errors.Is(err, financialDomain.ErrDisbursementNotFound),
			"RLS hides tenant B's row → the GORM path's not-found sentinel")
	})

	// --- List: final deferred-reads phase (8 optional predicates + pagination) --
	t.Run("sqlc List with no filter returns all tenant-A rows, created_at DESC", func(t *testing.T) {
		list, total, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 3, total)
		require.Equal(t, []string{disbAOwner2, disbAVendor, disbA}, disbIDs(list))
	})

	t.Run("sqlc List filters by payee_type", func(t *testing.T) {
		pt := financialDomain.PayeeTypeVendor
		list, total, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{PayeeType: &pt}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{disbAVendor}, disbIDs(list))
	})

	t.Run("sqlc List filters by payee_id", func(t *testing.T) {
		payeeID := sharedDomain.MustParseID(disbPayee)
		list, total, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{PayeeID: &payeeID}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "disbA and disbAOwner2 share disbPayee")
		require.Equal(t, []string{disbAOwner2, disbA}, disbIDs(list))
	})

	t.Run("sqlc List filters by status", func(t *testing.T) {
		st := financialDomain.DisbursementStatusConfirmed
		list, total, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{Status: &st}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{disbAVendor}, disbIDs(list))
	})

	t.Run("sqlc List filters by method", func(t *testing.T) {
		m := financialDomain.DisbursementMethodCash
		list, total, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{Method: &m}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{disbAOwner2}, disbIDs(list))
	})

	t.Run("sqlc List filters by date_from (inclusive)", func(t *testing.T) {
		from := mustParseTime(t, "2026-02-01T00:00:00Z")
		list, total, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{DateFrom: &from}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 2, total)
		require.Equal(t, []string{disbAOwner2, disbAVendor}, disbIDs(list))
	})

	t.Run("sqlc List filters by date_to (inclusive)", func(t *testing.T) {
		to := mustParseTime(t, "2026-01-31T00:00:00Z")
		list, total, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{DateTo: &to}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{disbA}, disbIDs(list))
	})

	t.Run("sqlc List filters by amount range", func(t *testing.T) {
		var min int64 = 50000
		list, total, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{AmountMin: &min}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 2, total)
		require.Equal(t, []string{disbAVendor, disbA}, disbIDs(list))

		var max int64 = 50000
		list2, total2, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{AmountMax: &max}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 1, total2)
		require.Equal(t, []string{disbAOwner2}, disbIDs(list2))
	})

	t.Run("sqlc List filters by Q across notes/reference/payee_snapshot name+code", func(t *testing.T) {
		list, total, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{Q: "urgent"}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 1, total, "case-insensitive match on notes")
		require.Equal(t, []string{disbAVendor}, disbIDs(list))

		list2, total2, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{Q: "V001"}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 1, total2, "match on payee_snapshot->>'code'")
		require.Equal(t, []string{disbAVendor}, disbIDs(list2))

		list3, total3, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{Q: "Small"}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 1, total3, "match on payee_snapshot->>'name'")
		require.Equal(t, []string{disbAOwner2}, disbIDs(list3))
	})

	t.Run("sqlc List paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{Page: 1, PageSize: 2}, tA)
		require.NoError(t, err)
		require.EqualValues(t, 3, total, "total counts the whole set, not the page")
		require.Equal(t, []string{disbAOwner2, disbAVendor}, disbIDs(page1))
		page2, _, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{Page: 2, PageSize: 2}, tA)
		require.NoError(t, err)
		require.Equal(t, []string{disbA}, disbIDs(page2))
	})

	t.Run("sqlc List is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		list, _, err := sqlcRepo.List(reqCtx, financialDomain.DisbursementFilters{}, tA)
		require.NoError(t, err)
		for _, d := range list {
			require.Equal(t, tenantA, d.TenantID.String(), "no tenant-B row may leak in")
		}
	})

	// --- Writes (Phase B): Create + Update over the same RLS-fenced pool ---------
	// execRole already holds INSERT/UPDATE/DELETE on financial.disbursement (see
	// the setup grants above), so the write path is exercised on the SAME
	// container/schema/pool as the reads — no second testcontainer needed.

	t.Run("sqlc Create persists a fully-mapped row, tenant-scoped (RLS)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		payeeID := sharedDomain.NewID()

		d, err := financialDomain.NewDisbursement(
			newTenant, createdBy,
			financialDomain.PayeeTypeOwner, payeeID,
			[]byte(`{"name":"Write Test Owner"}`),
			sharedDomain.Money{Amount: 42000, Currency: "XOF"},
			financialDomain.DisbursementMethodBankTransfer,
			nil, nil,
		)
		require.NoError(t, err)

		require.NoError(t, sqlcRepo.Create(reqCtx, d), "pgx Create must succeed")

		got, err := sqlcRepo.FindByID(reqCtx, d.ID, newTenant)
		require.NoError(t, err, "the written row must be readable back by its own tenant")
		require.NotNil(t, got)
		require.Equal(t, d.ID.String(), got.ID.String())
		require.Equal(t, newTenant.String(), got.TenantID.String())
		require.Equal(t, financialDomain.PayeeTypeOwner, got.PayeeType)
		require.Equal(t, payeeID.String(), got.PayeeID.String())
		require.Equal(t, financialDomain.DisbursementMethodBankTransfer, got.Method)
		require.Equal(t, financialDomain.DisbursementStatusDraft, got.Status)
		require.Equal(t, int64(42000), got.Amount.Amount)
		require.Equal(t, "XOF", got.Amount.Currency)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())
		require.JSONEq(t, `{"name":"Write Test Owner"}`, string(got.PayeeSnapshot))
		require.Nil(t, got.DestinationID)

		// RLS: another tenant must not see the just-written row.
		_, err = sqlcRepo.FindByID(reqCtx, d.ID, sharedDomain.NewID())
		require.True(t, errors.Is(err, financialDomain.ErrDisbursementNotFound),
			"a different tenant must not read the written row (RLS)")
	})

	t.Run("sqlc Update persists a transition and is readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		payeeID := sharedDomain.NewID()

		d, err := financialDomain.NewDisbursement(
			newTenant, createdBy,
			financialDomain.PayeeTypeVendor, payeeID,
			[]byte(`{}`),
			sharedDomain.Money{Amount: 15000, Currency: "XOF"},
			financialDomain.DisbursementMethodCash,
			nil, nil,
		)
		require.NoError(t, err)
		require.NoError(t, sqlcRepo.Create(reqCtx, d))

		loaded, err := sqlcRepo.FindByID(reqCtx, d.ID, newTenant)
		require.NoError(t, err)

		require.NoError(t, loaded.RequestSignature(createdBy))
		require.NoError(t, sqlcRepo.Update(reqCtx, loaded), "pgx Update must succeed")

		updated, err := sqlcRepo.FindByID(reqCtx, d.ID, newTenant)
		require.NoError(t, err)
		require.Equal(t, financialDomain.DisbursementStatusPendingSignature, updated.Status)
		require.NotNil(t, updated.SignatureRequestedAt)
		require.NotNil(t, updated.SignatureRequestedBy)
		require.Equal(t, createdBy.String(), updated.SignatureRequestedBy.String())
		require.Equal(t, createdBy.String(), updated.UpdatedBy.String())
	})
}

// disbIDs projects disbursements to a comparable []string in order.
func disbIDs(list []*financialDomain.Disbursement) []string {
	out := make([]string, 0, len(list))
	for _, d := range list {
		out = append(out, d.ID.String())
	}
	return out
}
