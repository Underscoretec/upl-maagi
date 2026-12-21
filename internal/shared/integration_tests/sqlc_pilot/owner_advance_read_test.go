// Package sqlc_pilot — Batch 0 read migration: owner_advances.
//
// Drives the migration through the real repository seam:
// repositories.NewOwnerAdvanceRepository(pilotPool). GetByID, called
// exactly as the services call it, must:
//
//	(a) return the caller's own advance, fully mapped (Money principal/
//	    outstanding amounts, nullable Money fee_amount/recoupment_fixed,
//	    nullable uuid/timestamptz fields, the attachment_file_ids jsonb array,
//	    JSONMap metadata, audit);
//	(b) map SQL NULLs on the optional columns to their Go zero values,
//	    matching the GORM read;
//	(c) return the advance_not_found DomainError for an advance owned by
//	    another tenant (RLS hides it), matching the GORM path's not-found
//	    semantics; and
//	(d) parity: the GORM-backed repository (pilotPool == nil) resolves the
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
	oadvA1Full = "aaaa0001-0000-0000-0000-000000000001" // tenant A, fully populated (disbursed, all optional fields set)
	oadvA2Bare = "aaaa0001-0000-0000-0000-000000000002" // tenant A, only required fields (requested, all optional NULL)
	oadvB1     = "aaaa0002-0000-0000-0000-000000000001" // tenant B, cross-tenant negative assertion

	oadvOwnerA    = "bbbb0001-0000-0000-0000-000000000001"
	oadvPropertyA = "bbbb0002-0000-0000-0000-000000000001"
	oadvApprover  = "bbbb0003-0000-0000-0000-000000000001"
	oadvDisbTxnID = "bbbb0004-0000-0000-0000-000000000001"

	// oadvA3Old: tenant A, a second open advance for a different owner,
	// disbursed ~100 days ago — exercises the aggregates wave's GROUP BY (a
	// second owner bucket in GetTopOwnersByOutstanding) and the 90+ aging
	// bucket in GetAgingReport. oadvB2Disbursed: tenant B, open — must never
	// leak into tenant A's aggregates (RLS).
	oadvA3Old       = "aaaa0001-0000-0000-0000-000000000003"
	oadvOwnerA2     = "bbbb0005-0000-0000-0000-000000000001"
	oadvB2Disbursed = "aaaa0002-0000-0000-0000-000000000002"
	oadvOwnerB2     = "bbbb0006-0000-0000-0000-000000000001"

	// Final deferred-reads phase: a second OPEN advance for owner A,
	// requested earlier than oadvA1Full — exercises GetOpenByOwner's FIFO
	// (requested_at ASC) ordering with more than one row for the same owner.
	// It also lands in Bucket0to30 alongside oadvA1Full (disbursed_at is
	// recent), so the aggregates-wave assertions below are updated to include it.
	oadvA4Older = "aaaa0001-0000-0000-0000-000000000004"
)

func TestOwnerAdvanceSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_oadv_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_oadv_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.owner_advances (
		    id                           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    tenant_id                    UUID NOT NULL,
		    owner_id                     UUID NOT NULL,
		    property_id                  UUID,
		    principal_amount             JSONB NOT NULL,
		    fee_amount                   JSONB,
		    outstanding_amount           JSONB NOT NULL,
		    currency                     VARCHAR(3) NOT NULL DEFAULT 'XOF',
		    status                       VARCHAR(20) NOT NULL DEFAULT 'requested',
		    requested_at                 TIMESTAMPTZ NOT NULL DEFAULT now(),
		    approved_at                  TIMESTAMPTZ,
		    approved_by                  UUID,
		    disbursed_at                 TIMESTAMPTZ,
		    fully_recouped_at            TIMESTAMPTZ,
		    recoupment_mode              VARCHAR(20) NOT NULL DEFAULT 'full',
		    recoupment_rate              INTEGER,
		    recoupment_fixed             JSONB,
		    disbursement_transaction_id  UUID,
		    reason                       TEXT NOT NULL,
		    notes                        TEXT,
		    attachment_file_ids          JSONB NOT NULL DEFAULT '[]'::jsonb,
		    metadata                     JSONB NOT NULL DEFAULT '{}'::jsonb,
		    created_at                   TIMESTAMPTZ NOT NULL DEFAULT now(),
		    updated_at                   TIMESTAMPTZ NOT NULL DEFAULT now(),
		    created_by                   UUID NOT NULL,
		    updated_by                   UUID NOT NULL,
		    version                      INT NOT NULL DEFAULT 1,
		    kind                         VARCHAR(20) NOT NULL DEFAULT 'advance' CHECK (kind IN ('advance', 'loan')),
		    funding_source               VARCHAR(20) NOT NULL DEFAULT 'agency_funds' CHECK (funding_source IN ('agency_funds', 'trust')),
		    recovery_start               DATE,
		    agreement_note               TEXT NOT NULL DEFAULT ''
		)`,
		`ALTER TABLE financial.owner_advances ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.owner_advances FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.owner_advances
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, fully populated: disbursed, with fee_amount, recoupment_fixed,
		// approved_by/at, disbursed_at, a non-empty attachment_file_ids array, and
		// non-empty metadata.
		fmt.Sprintf(`INSERT INTO financial.owner_advances
		    (id, tenant_id, owner_id, property_id, principal_amount, fee_amount,
		     outstanding_amount, currency, status, requested_at, approved_at,
		     approved_by, disbursed_at, recoupment_mode, recoupment_rate,
		     recoupment_fixed, disbursement_transaction_id, reason, notes,
		     attachment_file_ids, metadata, created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','%s','%s'::jsonb,'{"amount":5000,"currency":"XOF"}'::jsonb,
		            '%s'::jsonb,'XOF','disbursed', NOW(), NOW(),
		            '%s', NOW(), 'percentage', 50,
		            '{"amount":10000,"currency":"XOF"}'::jsonb,'%s','Emergency roof repair advance for owner property','handled urgently',
		            '["cccc0001-0000-0000-0000-000000000001"]'::jsonb, '{"tier":"gold"}'::jsonb, NOW(), NOW(), '%s','%s', 1)`,
			oadvA1Full, tenantA, oadvOwnerA, oadvPropertyA, moneyBig,
			moneyXOF,
			oadvApprover, oadvDisbTxnID, actor, actor),

		// Tenant A, bare minimum: only required columns set, every optional
		// column left NULL.
		fmt.Sprintf(`INSERT INTO financial.owner_advances
		    (id, tenant_id, owner_id, principal_amount, outstanding_amount,
		     currency, status, requested_at, recoupment_mode, reason,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','%s'::jsonb,'%s'::jsonb,
		            'XOF','requested', NOW(), 'full', 'Bare minimum advance request with no optional fields set',
		            NOW(), NOW(), '%s','%s', 1)`,
			oadvA2Bare, tenantA, oadvOwnerA, moneyXOF, moneyXOF, actor, actor),

		// Tenant B: cross-tenant negative assertion.
		fmt.Sprintf(`INSERT INTO financial.owner_advances
		    (id, tenant_id, owner_id, principal_amount, outstanding_amount,
		     currency, status, requested_at, recoupment_mode, reason,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','%s'::jsonb,'%s'::jsonb,
		            'XOF','requested', NOW(), 'full', 'Tenant B advance for cross-tenant RLS assertion',
		            NOW(), NOW(), '%s','%s', 1)`,
			oadvB1, tenantB, oadvOwnerA, moneyXOF, moneyXOF, actor, actor),

		// Tenant A, a second open advance for a different owner, disbursed
		// ~100 days ago — a second GROUP BY bucket for
		// GetTopOwnersByOutstanding and the 90+ bucket for GetAgingReport.
		fmt.Sprintf(`INSERT INTO financial.owner_advances
		    (id, tenant_id, owner_id, principal_amount, outstanding_amount,
		     currency, status, requested_at, disbursed_at, recoupment_mode, reason,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','%s'::jsonb,'{"amount":30000,"currency":"XOF"}'::jsonb,
		            'XOF','partially_recouped', NOW() - INTERVAL '100 days', NOW() - INTERVAL '100 days', 'full',
		            'Second owner advance for aggregates-wave GROUP BY coverage',
		            NOW(), NOW(), '%s','%s', 1)`,
			oadvA3Old, tenantA, oadvOwnerA2, moneyXOF, actor, actor),

		// Tenant A, owner A's second OPEN advance, requested 5 days before
		// oadvA1Full — GetOpenByOwner FIFO ordering fixture. Disbursed recently
		// (Bucket0to30, same bucket as oadvA1Full).
		fmt.Sprintf(`INSERT INTO financial.owner_advances
		    (id, tenant_id, owner_id, principal_amount, outstanding_amount,
		     currency, status, requested_at, disbursed_at, recoupment_mode, reason,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','{"amount":20000,"currency":"XOF"}'::jsonb,'{"amount":20000,"currency":"XOF"}'::jsonb,
		            'XOF','disbursed', NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days', 'full',
		            'Owner A second open advance for GetOpenByOwner FIFO coverage',
		            NOW(), NOW(), '%s','%s', 1)`,
			oadvA4Older, tenantA, oadvOwnerA, actor, actor),

		// Tenant B, open (disbursed) — must never leak into tenant A's
		// aggregates (RLS).
		fmt.Sprintf(`INSERT INTO financial.owner_advances
		    (id, tenant_id, owner_id, principal_amount, outstanding_amount,
		     currency, status, requested_at, disbursed_at, recoupment_mode, reason,
		     created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','%s'::jsonb,'{"amount":99999,"currency":"XOF"}'::jsonb,
		            'XOF','disbursed', NOW(), NOW(), 'full',
		            'Tenant B disbursed advance for cross-tenant RLS assertion',
		            NOW(), NOW(), '%s','%s', 1)`,
			oadvB2Disbursed, tenantB, oadvOwnerB2, moneyXOF, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.owner_advances TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.owner_advances FROM %s`, execRole),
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
	idFull := sharedDomain.MustParseID(oadvA1Full)
	idBare := sharedDomain.MustParseID(oadvA2Bare)
	idB1 := sharedDomain.MustParseID(oadvB1)
	idOwnerA := sharedDomain.MustParseID(oadvOwnerA)
	idOwnerA2 := sharedDomain.MustParseID(oadvOwnerA2)
	asOf := time.Now().UTC()

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewOwnerAdvanceRepository(pool)

	t.Run("sqlc GetByID returns the caller's fully-mapped advance", func(t *testing.T) {
		a, err := sqlcRepo.GetByID(reqCtx, idFull, tA)
		require.NoError(t, err)
		require.NotNil(t, a)
		require.Equal(t, oadvA1Full, a.ID.String())
		require.Equal(t, tenantA, a.TenantID.String())
		require.Equal(t, oadvOwnerA, a.OwnerID.String())
		require.NotNil(t, a.PropertyID)
		require.Equal(t, oadvPropertyA, a.PropertyID.String())
		require.Equal(t, int64(125000), a.PrincipalAmount.Amount, "Money JSONB must decode")
		require.Equal(t, "XOF", a.PrincipalAmount.Currency)
		require.NotNil(t, a.FeeAmount, "fee_amount jsonb present ⇒ *Money non-nil")
		require.Equal(t, int64(5000), a.FeeAmount.Amount)
		require.Equal(t, int64(80000), a.OutstandingAmount.Amount)
		require.Equal(t, financialDomain.AdvanceDisbursed, a.Status)
		require.NotNil(t, a.ApprovedAt)
		require.NotNil(t, a.ApprovedBy)
		require.Equal(t, oadvApprover, a.ApprovedBy.String())
		require.NotNil(t, a.DisbursedAt)
		require.Nil(t, a.FullyRecoupedAt)
		require.Equal(t, financialDomain.RecoupmentPercentage, a.RecoupmentMode)
		require.NotNil(t, a.RecoupmentRate)
		require.Equal(t, 50, *a.RecoupmentRate)
		require.NotNil(t, a.RecoupmentFixed, "recoupment_fixed jsonb present ⇒ *Money non-nil")
		require.Equal(t, int64(10000), a.RecoupmentFixed.Amount)
		require.NotNil(t, a.DisbursementTransactionID)
		require.Equal(t, oadvDisbTxnID, a.DisbursementTransactionID.String())
		require.Equal(t, "Emergency roof repair advance for owner property", a.Reason)
		require.Equal(t, "handled urgently", a.Notes)
		require.Len(t, a.AttachmentFileIDs, 1, "attachment_file_ids jsonb array must decode")
		require.Equal(t, "cccc0001-0000-0000-0000-000000000001", a.AttachmentFileIDs[0].String())
		require.Equal(t, "gold", a.Metadata["tier"])
		require.Equal(t, actor, a.CreatedBy.String(), "audit created_by must be mapped")
	})

	t.Run("sqlc GetByID maps NULL optional columns to zero values, matching GORM", func(t *testing.T) {
		a, err := sqlcRepo.GetByID(reqCtx, idBare, tA)
		require.NoError(t, err)
		require.NotNil(t, a)
		require.Nil(t, a.PropertyID, "NULL uuid ⇒ nil pointer")
		require.Nil(t, a.FeeAmount, "NULL jsonb ⇒ nil *Money")
		require.Nil(t, a.ApprovedAt)
		require.Nil(t, a.ApprovedBy)
		require.Nil(t, a.DisbursedAt)
		require.Nil(t, a.FullyRecoupedAt)
		require.Nil(t, a.RecoupmentRate, "NULL integer ⇒ nil pointer")
		require.Nil(t, a.RecoupmentFixed)
		require.Nil(t, a.DisbursementTransactionID)
		require.Equal(t, "", a.Notes, "NULL text ⇒ \"\"")
		require.Empty(t, a.AttachmentFileIDs, "default '[]'::jsonb ⇒ empty slice")
		require.Equal(t, financialDomain.AdvanceRequested, a.Status)
	})

	t.Run("sqlc GetByID cannot see another tenant's advance (RLS → not found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB1, tA)
		require.Error(t, err, "RLS hides tenant B's row → advance_not_found, matching the GORM path")
		require.Nil(t, got)
	})

	// --- Aggregates wave: GetAgingReport, GetTopOwnersByOutstanding ------------
	// Tenant A has THREE open advances (disbursed/partially_recouped): oadvA1Full
	// (owner A, 80000, disbursed "now" ⇒ Bucket0to30), oadvA4Older (owner A,
	// 20000, disbursed ~5 days ago ⇒ Bucket0to30), and oadvA3Old (owner A2,
	// 30000, disbursed ~100 days ago ⇒ Bucket90Plus). oadvA2Bare is
	// "requested" (excluded). Tenant B's oadvB2Disbursed must never leak in.

	t.Run("sqlc GetAgingReport buckets open advances by age for the caller's tenant", func(t *testing.T) {
		report, err := sqlcRepo.GetAgingReport(reqCtx, tA, asOf)
		require.NoError(t, err)
		require.NotNil(t, report)
		require.Equal(t, int64(100000), report.Bucket0to30.Amount, "oadvA1Full (80000) + oadvA4Older (20000)")
		require.Equal(t, int64(0), report.Bucket31to60.Amount)
		require.Equal(t, int64(0), report.Bucket61to90.Amount)
		require.Equal(t, int64(30000), report.Bucket90Plus.Amount)
		require.Equal(t, int64(130000), report.TotalOutstanding.Amount)
	})

	t.Run("sqlc GetAgingReport scopes strictly to the requested tenant (RLS)", func(t *testing.T) {
		// Tenant B has exactly one open advance (oadvB2Disbursed, 99999,
		// disbursed "now" ⇒ Bucket0to30; oadvB1 is "requested" and excluded).
		// If RLS were not scoping the aggregate, this would also pick up
		// tenant A's 130000 (80000 + 20000 + 30000).
		report, err := sqlcRepo.GetAgingReport(reqCtx, tB, asOf)
		require.NoError(t, err)
		require.Equal(t, int64(99999), report.TotalOutstanding.Amount, "must be tenant B's own total only, not tenant A's leaking in")
		require.Equal(t, int64(99999), report.Bucket0to30.Amount)
	})

	t.Run("sqlc GetTopOwnersByOutstanding ranks the caller's tenant's owners by outstanding balance", func(t *testing.T) {
		entries, err := sqlcRepo.GetTopOwnersByOutstanding(reqCtx, tA, 10)
		require.NoError(t, err)
		require.Len(t, entries, 2, "only tenant A's two owners with open advances")
		require.Equal(t, idOwnerA, entries[0].OwnerID, "ORDER BY total DESC ⇒ owner A (100000: 80000+20000) first")
		require.Equal(t, int64(100000), entries[0].TotalAmount.Amount)
		require.Equal(t, int64(2), entries[0].Count)
		require.Equal(t, idOwnerA2, entries[1].OwnerID)
		require.Equal(t, int64(30000), entries[1].TotalAmount.Amount)
		require.Equal(t, int64(1), entries[1].Count)
	})

	t.Run("sqlc GetTopOwnersByOutstanding respects the limit parameter", func(t *testing.T) {
		entries, err := sqlcRepo.GetTopOwnersByOutstanding(reqCtx, tA, 1)
		require.NoError(t, err)
		require.Len(t, entries, 1)
		require.Equal(t, idOwnerA, entries[0].OwnerID)
	})

	// --- Final deferred-reads phase: List (dynamic filters), GetOpenByOwner ----
	// Tenant A has 4 rows total: oadvA1Full, oadvA2Bare, oadvA3Old, oadvA4Older.

	statusDisbursed := financialDomain.AdvanceDisbursed
	statusRequested := financialDomain.AdvanceRequested
	requestedCutoff := time.Now().Add(-24 * time.Hour)

	t.Run("sqlc List with no filter paginates tenant A's full set, requested_at DESC", func(t *testing.T) {
		page1, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.OwnerAdvanceFilter{}, 1, 3)
		require.NoError(t, err)
		require.EqualValues(t, 4, total)
		require.Len(t, page1, 3)
		page2, total2, err := sqlcRepo.List(reqCtx, tA, financialDomain.OwnerAdvanceFilter{}, 2, 3)
		require.NoError(t, err)
		require.EqualValues(t, 4, total2)
		require.Len(t, page2, 1)
		require.Equal(t, oadvA3Old, page2[0].ID.String(), "oldest requested_at (~100 days ago) sorts last")
	})

	t.Run("sqlc List filters by status", func(t *testing.T) {
		disbursed, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.OwnerAdvanceFilter{Status: &statusDisbursed}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "oadvA1Full + oadvA4Older")
		require.ElementsMatch(t, []string{oadvA1Full, oadvA4Older}, idStringsOA(disbursed))

		requested, total2, err := sqlcRepo.List(reqCtx, tA, financialDomain.OwnerAdvanceFilter{Status: &statusRequested}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total2)
		require.Equal(t, oadvA2Bare, requested[0].ID.String())
	})

	t.Run("sqlc List filters by owner_id", func(t *testing.T) {
		gotA, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.OwnerAdvanceFilter{OwnerID: &idOwnerA}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 3, total, "oadvA1Full + oadvA2Bare + oadvA4Older")
		require.ElementsMatch(t, []string{oadvA1Full, oadvA2Bare, oadvA4Older}, idStringsOA(gotA))
	})

	t.Run("sqlc List filters by property_id", func(t *testing.T) {
		propA := sharedDomain.MustParseID(oadvPropertyA)
		got, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.OwnerAdvanceFilter{PropertyID: &propA}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, oadvA1Full, got[0].ID.String())
	})

	t.Run("sqlc List filters by requested_at range", func(t *testing.T) {
		recent, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.OwnerAdvanceFilter{RequestedFrom: &requestedCutoff}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total, "oadvA1Full + oadvA2Bare (requested 'now', after the 24h-ago cutoff)")
		require.ElementsMatch(t, []string{oadvA1Full, oadvA2Bare}, idStringsOA(recent))

		older, total2, err := sqlcRepo.List(reqCtx, tA, financialDomain.OwnerAdvanceFilter{RequestedTo: &requestedCutoff}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total2, "oadvA3Old (~100 days ago) + oadvA4Older (5 days ago) are both before the cutoff")
		require.ElementsMatch(t, []string{oadvA3Old, oadvA4Older}, idStringsOA(older))
	})

	t.Run("sqlc List does not leak tenant B's rows", func(t *testing.T) {
		got, total, err := sqlcRepo.List(reqCtx, tA, financialDomain.OwnerAdvanceFilter{}, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 4, total)
		for _, a := range got {
			require.NotEqual(t, oadvB1, a.ID.String())
			require.NotEqual(t, oadvB2Disbursed, a.ID.String())
		}
	})

	t.Run("sqlc GetOpenByOwner returns owner A's open advances oldest-requested-first (FIFO)", func(t *testing.T) {
		got, err := sqlcRepo.GetOpenByOwner(reqCtx, idOwnerA, tA)
		require.NoError(t, err)
		require.Len(t, got, 2, "oadvA1Full + oadvA4Older; oadvA2Bare is 'requested' (excluded)")
		require.Equal(t, oadvA4Older, got[0].ID.String(), "requested 5 days ago sorts first (ASC)")
		require.Equal(t, oadvA1Full, got[1].ID.String())
	})

	t.Run("sqlc GetOpenByOwner returns owner A2's single open advance", func(t *testing.T) {
		got, err := sqlcRepo.GetOpenByOwner(reqCtx, idOwnerA2, tA)
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, oadvA3Old, got[0].ID.String())
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}

// idStringsOA projects owner advance ids to a comparable []string, used by
// the List/GetOpenByOwner parity checks above.
func idStringsOA(advances []*financialDomain.OwnerAdvance) []string {
	out := make([]string, 0, len(advances))
	for _, a := range advances {
		out = append(out, a.ID.String())
	}
	return out
}
