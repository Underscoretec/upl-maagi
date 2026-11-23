// Package sqlc_pilot — ledger_adjustments reads over the sqlc/pgx repository seam.
//
// Drives the repository through its real seam:
// repositories.NewLedgerAdjustmentRepository(pilotPool). The reads — GetByID,
// GetPendingApprovals, and List — called exactly as the services call them, must:
//
//	(a) return the caller's own adjustment, fully mapped (Money amount, status,
//	    supporting document IDs, audit);
//	(b) return only pending_approval rows, oldest-first, with the correct total;
//	(c) return the ledger_adjustment_not_found DomainError for an adjustment owned
//	    by another tenant (RLS hides it); and
//	(d) List returns the correct rows/totals across its optional filter predicates
//	    (status, reason, created_by, created window) and paginates correctly.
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
	ladjAPending1 = "dddd0001-0000-0000-0000-000000000001" // tenant A, pending, oldest
	ladjAPending2 = "dddd0001-0000-0000-0000-000000000002" // tenant A, pending, newer
	ladjADraft    = "dddd0001-0000-0000-0000-000000000003" // tenant A, draft (excluded)
	ladjBPending  = "dddd0002-0000-0000-0000-000000000001" // tenant B, pending
	ladjTarget    = "0000000d-0000-0000-0000-0000000000d1" // a target account id
	ladjDoc       = "0000000d-0000-0000-0000-0000000000d9" // a supporting document id
	ladjAApproved = "dddd0001-0000-0000-0000-000000000004" // tenant A, approved, legal_settlement, newest
	ladjActor2    = "0000000a-0000-0000-0000-0000000000ad" // distinct created_by for List's CreatedBy filter
)

func TestLedgerAdjustmentSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_ladj_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_ladj_app_" + suffix

	// createdAt controls the pending-queue ordering (created_at ASC).
	ins := func(id, tenant, status, createdAt, docs string) string {
		return fmt.Sprintf(`INSERT INTO financial.ledger_adjustments
		    (id, tenant_id, target_account_id, target_account_type, amount, entry_type,
		     description, reason, supporting_document_ids, status,
		     created_by, updated_by, created_at, updated_at, version)
		    VALUES ('%s','%s','%s','owner','%s'::jsonb,'debit',
		            'A sufficiently long correction description','data_entry_error',
		            '%s'::jsonb,'%s',
		            '%s','%s','%s'::timestamptz,'%s'::timestamptz,1)`,
			id, tenant, ladjTarget, moneyXOF, docs, status, actor, actor, createdAt, createdAt)
	}

	docsJSON := fmt.Sprintf(`["%s"]`, ladjDoc)

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.ledger_adjustments (
		    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id UUID NOT NULL,
		    target_account_id UUID NOT NULL,
		    target_account_type VARCHAR(20) NOT NULL,
		    counterparty_account_id UUID,
		    counterparty_account_type VARCHAR(20),
		    amount JSONB NOT NULL,
		    entry_type VARCHAR(20) NOT NULL,
		    description TEXT NOT NULL,
		    reason VARCHAR(50) NOT NULL,
		    referenced_entry_id UUID,
		    supporting_document_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
		    status VARCHAR(20) NOT NULL DEFAULT 'draft',
		    created_by UUID NOT NULL,
		    approved_by UUID, approved_at TIMESTAMPTZ,
		    second_approver_id UUID, second_approved_at TIMESTAMPTZ,
		    rejected_by UUID, rejected_at TIMESTAMPTZ, rejection_reason TEXT,
		    posted_at TIMESTAMPTZ, posted_transaction_id UUID,
		    reversed_at TIMESTAMPTZ, reversed_by UUID, reverses_adjustment_id UUID,
		    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		    updated_by UUID NOT NULL,
		    version INT NOT NULL DEFAULT 1
		)`,
		`ALTER TABLE financial.ledger_adjustments ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.ledger_adjustments FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.ledger_adjustments
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A: two pending rows (oldest first) + one draft (excluded).
		ins(ladjAPending1, tenantA, "pending_approval", "2026-01-01T00:00:00Z", docsJSON),
		ins(ladjAPending2, tenantA, "pending_approval", "2026-02-01T00:00:00Z", docsJSON),
		ins(ladjADraft, tenantA, "draft", "2026-03-01T00:00:00Z", `[]`),
		// Tenant B: one pending row for the cross-tenant negative assertion.
		ins(ladjBPending, tenantB, "pending_approval", "2026-01-15T00:00:00Z", docsJSON),
		// Tenant A: an approved, legal_settlement adjustment by a distinct
		// created_by — exercises List's Status/Reason/CreatedBy/CreatedFrom/To filters.
		fmt.Sprintf(`INSERT INTO financial.ledger_adjustments
		    (id, tenant_id, target_account_id, target_account_type, amount, entry_type,
		     description, reason, supporting_document_ids, status,
		     created_by, updated_by, created_at, updated_at, version)
		    VALUES ('%s','%s','%s','owner','%s'::jsonb,'debit',
		            'A sufficiently long correction description','legal_settlement',
		            '[]'::jsonb,'approved',
		            '%s','%s','2026-04-01T00:00:00Z'::timestamptz,'2026-04-01T00:00:00Z'::timestamptz,1)`,
			ladjAApproved, tenantA, ladjTarget, moneyXOF, ladjActor2, ladjActor2),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.ledger_adjustments TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.ledger_adjustments FROM %s`, execRole),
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
	idPending1 := sharedDomain.MustParseID(ladjAPending1)
	idB := sharedDomain.MustParseID(ladjBPending)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewLedgerAdjustmentRepository(pool)

	t.Run("sqlc GetByID returns the caller's fully-mapped adjustment", func(t *testing.T) {
		adj, err := sqlcRepo.GetByID(reqCtx, idPending1, tA)
		require.NoError(t, err)
		require.NotNil(t, adj)
		require.Equal(t, ladjAPending1, adj.ID.String())
		require.Equal(t, tenantA, adj.TenantID.String())
		require.Equal(t, "owner", adj.TargetAccountType)
		require.Equal(t, ladjTarget, adj.TargetAccountID.String())
		require.Equal(t, financialDomain.LedgerEntryType("debit"), adj.EntryType)
		require.Equal(t, financialDomain.AdjustmentReasonDataEntryError, adj.Reason)
		require.Equal(t, financialDomain.AdjustmentStatusPendingApproval, adj.Status)
		require.Equal(t, int64(80000), adj.Amount.Amount, "Money JSONB must decode")
		require.Equal(t, "XOF", adj.Amount.Currency)
		require.Equal(t, actor, adj.CreatedBy.String(), "audit created_by must be mapped")
		require.Len(t, adj.SupportingDocumentIDs, 1, "jsonb array of doc IDs must decode")
		require.Equal(t, ladjDoc, adj.SupportingDocumentIDs[0].String())
	})

	t.Run("sqlc GetPendingApprovals returns pending rows oldest-first with total", func(t *testing.T) {
		list, total, err := sqlcRepo.GetPendingApprovals(reqCtx, tA, 1, 50)
		require.NoError(t, err)
		require.Equal(t, int64(2), total, "only the two pending rows count; the draft is excluded")
		require.Len(t, list, 2)
		require.Equal(t, ladjAPending1, list[0].ID.String(), "created_at ASC → oldest first")
		require.Equal(t, ladjAPending2, list[1].ID.String())
	})

	t.Run("sqlc GetByID cannot see another tenant's adjustment (RLS → not found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB, tA)
		require.Error(t, err, "RLS hides tenant B's row → the GORM path's not-found sentinel")
		require.Nil(t, got)
		var de *sharedDomain.DomainError
		require.True(t, errors.As(err, &de), "must be a DomainError")
		require.Equal(t, "ledger_adjustment_not_found", de.Type)
	})

	// --- List: final deferred-reads phase (5 optional predicates + pagination) --
	t.Run("sqlc List with no filter returns all tenant-A rows, created_at DESC", func(t *testing.T) {
		list, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.LedgerAdjustmentFilter{}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 4, total, "tenant B's row is excluded (RLS)")
		require.Equal(t, []string{ladjAApproved, ladjADraft, ladjAPending2, ladjAPending1}, ladjIDs(list))
	})

	t.Run("sqlc List filters by status", func(t *testing.T) {
		st := financialDomain.AdjustmentStatusApproved
		list, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.LedgerAdjustmentFilter{Status: &st}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{ladjAApproved}, ladjIDs(list))
	})

	t.Run("sqlc List filters by reason", func(t *testing.T) {
		rs := financialDomain.AdjustmentReasonLegalSettlement
		list, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.LedgerAdjustmentFilter{Reason: &rs}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{ladjAApproved}, ladjIDs(list))
	})

	t.Run("sqlc List filters by created_by", func(t *testing.T) {
		cb := sharedDomain.MustParseID(ladjActor2)
		list, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.LedgerAdjustmentFilter{CreatedBy: &cb}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, []string{ladjAApproved}, ladjIDs(list))
	})

	t.Run("sqlc List filters by created_from/created_to range (inclusive)", func(t *testing.T) {
		from := mustParseTime(t, "2026-02-01T00:00:00Z")
		to := mustParseTime(t, "2026-03-01T00:00:00Z")
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.LedgerAdjustmentFilter{CreatedFrom: &from, CreatedTo: &to}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "Feb and Mar rows; Jan and Apr excluded")
		require.Equal(t, []string{ladjADraft, ladjAPending2}, ladjIDs(list))
	})

	t.Run("sqlc List combines status + reason (AND, no match)", func(t *testing.T) {
		st := financialDomain.AdjustmentStatusPendingApproval
		rs := financialDomain.AdjustmentReasonLegalSettlement
		list, total, err := sqlcRepo.List(reqCtx, tA,
			financialDomain.LedgerAdjustmentFilter{Status: &st, Reason: &rs}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 0, total, "no row is both pending_approval and legal_settlement")
		require.Empty(t, list)
	})

	t.Run("sqlc List paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.LedgerAdjustmentFilter{}, 1, 2)
		require.NoError(t, err)
		require.EqualValues(t, 4, total, "total counts the whole set, not the page")
		require.Equal(t, []string{ladjAApproved, ladjADraft}, ladjIDs(page1))
		page2, _, err := sqlcRepo.List(reqCtx, tA, financialDomain.LedgerAdjustmentFilter{}, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{ladjAPending2, ladjAPending1}, ladjIDs(page2))
	})

	t.Run("sqlc List is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		list, _, err := sqlcRepo.List(reqCtx, tA, financialDomain.LedgerAdjustmentFilter{}, 1, 50)
		require.NoError(t, err)
		for _, adj := range list {
			require.Equal(t, tenantA, adj.TenantID.String(), "no tenant-B row may leak in")
		}
	})
}

// ladjIDs projects adjustments to a comparable []string in order.
func ladjIDs(list []*financialDomain.LedgerAdjustment) []string {
	out := make([]string, 0, len(list))
	for _, adj := range list {
		out = append(out, adj.ID.String())
	}
	return out
}
