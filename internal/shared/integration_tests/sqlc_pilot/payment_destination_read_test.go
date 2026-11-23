// Package sqlc_pilot — payment_destination (Phase B: GORM removed entirely
// from PaymentDestinationRepository).
//
// Drives repositories.NewPaymentDestinationRepository(pilotPool) through its
// three reads (FindByID, FindActiveByPayee, FindPrimaryForPayee) and its three
// writes (Create, Update, SoftDelete — bottom of file). Asserts the sqlc path
// maps rows correctly, orders the active list, honours RLS (cross-tenant → not
// found / filtered out), and reproduces both not-found sentinels
// (ErrPaymentDestinationNotFound / ErrPaymentDestinationNoPrimary). GORM-vs-pgx
// parity coverage was removed with the GORM implementation; there is nothing
// left to compare against.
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
	pdPrimary = "cccc0001-0000-0000-0000-000000000001" // tenant A, payee X, primary+active
	pdSecond  = "cccc0001-0000-0000-0000-000000000002" // tenant A, payee X, active non-primary
	pdTenantB = "cccc0002-0000-0000-0000-000000000001" // tenant B
	pdPayeeX  = "0000000e-0000-0000-0000-0000000000e1"
	pdPayeeY  = "0000000e-0000-0000-0000-0000000000e2" // a payee with no destinations
)

func TestPaymentDestinationSQLCReadIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := setupBarePilotDB(t, ctx)
	require.NoError(t, err)
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	loginRole := "sqlc_pd_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_pd_app_" + suffix

	ins := func(id, tenant, payee, kind string, primary bool) string {
		return fmt.Sprintf(`INSERT INTO financial.payment_destination
		    (id, tenant_id, created_at, updated_at, created_by, updated_by,
		     payee_type, payee_id, payee_name, kind, details, is_primary, label,
		     currency, active, verified)
		    VALUES ('%s','%s',NOW(),NOW(),'%s','%s','owner','%s','Payee','%s','{}'::jsonb,%t,'',
		            'XOF',true,false)`,
			id, tenant, actor, actor, payee, kind, primary)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.payment_destination (
		    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id UUID NOT NULL,
		    created_at TIMESTAMPTZ NOT NULL, updated_at TIMESTAMPTZ NOT NULL,
		    created_by UUID NOT NULL, updated_by UUID NOT NULL,
		    payee_type TEXT NOT NULL, payee_id UUID NOT NULL, payee_name TEXT NOT NULL,
		    kind TEXT NOT NULL, details JSONB NOT NULL,
		    is_primary BOOLEAN NOT NULL, label TEXT NOT NULL, currency TEXT NOT NULL,
		    active BOOLEAN NOT NULL, verified BOOLEAN NOT NULL,
		    verified_at TIMESTAMPTZ, verified_by UUID, verification_method TEXT,
		    deleted_by UUID, deleted_at TIMESTAMPTZ
		)`,
		`ALTER TABLE financial.payment_destination ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.payment_destination FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.payment_destination
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		ins(pdPrimary, tenantA, pdPayeeX, "bank_transfer", true),
		ins(pdSecond, tenantA, pdPayeeX, "mobile_money", false),
		ins(pdTenantB, tenantB, pdPayeeX, "bank_transfer", true),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.payment_destination TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.payment_destination FROM %s`, execRole),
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
	require.NoError(t, err)
	defer pool.Close()

	tA := sharedDomain.MustParseID(tenantA)
	payeeX := sharedDomain.MustParseID(pdPayeeX)
	payeeY := sharedDomain.MustParseID(pdPayeeY)
	idPrimary := sharedDomain.MustParseID(pdPrimary)
	idB := sharedDomain.MustParseID(pdTenantB)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewPaymentDestinationRepository(pool)

	t.Run("sqlc FindByID returns the caller's mapped destination", func(t *testing.T) {
		d, err := sqlcRepo.FindByID(reqCtx, idPrimary, tA)
		require.NoError(t, err)
		require.NotNil(t, d)
		require.Equal(t, pdPrimary, d.ID.String())
		require.Equal(t, financialDomain.PayeeType("owner"), d.PayeeType)
		require.Equal(t, pdPayeeX, d.PayeeID.String())
		require.Equal(t, financialDomain.DestinationKind("bank_transfer"), d.Kind)
		require.True(t, d.IsPrimary)
		require.True(t, d.Active)
	})

	t.Run("sqlc FindActiveByPayee returns both active rows, oldest first", func(t *testing.T) {
		list, err := sqlcRepo.FindActiveByPayee(reqCtx, "owner", payeeX, tA)
		require.NoError(t, err)
		require.Len(t, list, 2)
		require.Equal(t, pdPrimary, list[0].ID.String(), "created_at ASC → primary (inserted first)")
		require.Equal(t, pdSecond, list[1].ID.String())
	})

	t.Run("sqlc FindPrimaryForPayee returns the primary row", func(t *testing.T) {
		d, err := sqlcRepo.FindPrimaryForPayee(reqCtx, "owner", payeeX, tA)
		require.NoError(t, err)
		require.NotNil(t, d)
		require.Equal(t, pdPrimary, d.ID.String())
	})

	t.Run("sqlc FindPrimaryForPayee → ErrPaymentDestinationNoPrimary when none", func(t *testing.T) {
		_, err := sqlcRepo.FindPrimaryForPayee(reqCtx, "owner", payeeY, tA)
		require.ErrorIs(t, err, financialDomain.ErrPaymentDestinationNoPrimary)
	})

	t.Run("sqlc FindByID cross-tenant → ErrPaymentDestinationNotFound (RLS)", func(t *testing.T) {
		_, err := sqlcRepo.FindByID(reqCtx, idB, tA)
		require.True(t, errors.Is(err, financialDomain.ErrPaymentDestinationNotFound),
			"RLS hides tenant B's row → the GORM path's not-found sentinel")
	})

	// --- Writes (Phase B): Create + Update + SoftDelete over the same RLS-fenced
	// pool. execRole already holds INSERT/UPDATE/DELETE on
	// financial.payment_destination (see the setup grants above), so the write
	// path is exercised on the SAME container/schema/pool as the reads — no
	// second testcontainer needed.

	t.Run("sqlc Create persists a fully-mapped row, tenant-scoped (RLS)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		payeeID := sharedDomain.NewID()

		pd, err := financialDomain.NewBankAccountDestination(
			newTenant, createdBy,
			financialDomain.PayeeTypeOwner, payeeID, "Write Test Owner",
			financialDomain.BankAccountDetails{
				BankName:      "BNI",
				AccountNumber: "123456",
				AccountName:   "Write Test Owner",
			},
			false, "XOF",
		)
		require.NoError(t, err)

		require.NoError(t, sqlcRepo.Create(reqCtx, pd), "pgx Create must succeed")

		got, err := sqlcRepo.FindByID(reqCtx, pd.ID, newTenant)
		require.NoError(t, err, "the written row must be readable back by its own tenant")
		require.NotNil(t, got)
		require.Equal(t, pd.ID.String(), got.ID.String())
		require.Equal(t, newTenant.String(), got.TenantID.String())
		require.Equal(t, financialDomain.PayeeTypeOwner, got.PayeeType)
		require.Equal(t, payeeID.String(), got.PayeeID.String())
		require.Equal(t, financialDomain.DestinationKindBankTransfer, got.Kind)
		require.True(t, got.Active)
		require.False(t, got.IsPrimary)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())

		// RLS: another tenant must not see the just-written row.
		_, err = sqlcRepo.FindByID(reqCtx, pd.ID, sharedDomain.NewID())
		require.True(t, errors.Is(err, financialDomain.ErrPaymentDestinationNotFound),
			"a different tenant must not read the written row (RLS)")
	})

	t.Run("sqlc Update persists a verification and is readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		payeeID := sharedDomain.NewID()

		pd, err := financialDomain.NewMobileMoneyDestination(
			newTenant, createdBy,
			financialDomain.PayeeTypeOwner, payeeID, "Update Test Owner",
			financialDomain.MobileMoneyDetails{
				Provider:    "Orange Money",
				Phone:       "+221700000009",
				AccountName: "Update Test Owner",
			},
			false, "XOF",
		)
		require.NoError(t, err)
		require.NoError(t, sqlcRepo.Create(reqCtx, pd))

		loaded, err := sqlcRepo.FindByID(reqCtx, pd.ID, newTenant)
		require.NoError(t, err)
		require.False(t, loaded.Verified)

		verifierID := sharedDomain.NewID()
		loaded.MarkVerified("manual", loaded.CreatedAt, verifierID)
		require.NoError(t, sqlcRepo.Update(reqCtx, loaded), "pgx Update must succeed")

		updated, err := sqlcRepo.FindByID(reqCtx, pd.ID, newTenant)
		require.NoError(t, err)
		require.True(t, updated.Verified)
		require.Equal(t, "manual", updated.VerificationMethod)
		require.NotNil(t, updated.VerifiedBy)
		require.Equal(t, verifierID.String(), updated.VerifiedBy.String())
		require.Equal(t, verifierID.String(), updated.UpdatedBy.String())
	})

	t.Run("sqlc Update on an unknown id → ErrPaymentDestinationNotFound", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		ghost, err := financialDomain.NewOtherDestination(
			newTenant, createdBy,
			financialDomain.PayeeTypeOwner, sharedDomain.NewID(), "Ghost",
			financialDomain.OtherDestinationDetails{Description: "never persisted"},
			false, "XOF",
		)
		require.NoError(t, err)
		err = sqlcRepo.Update(reqCtx, ghost)
		require.ErrorIs(t, err, financialDomain.ErrPaymentDestinationNotFound)
	})

	t.Run("sqlc SoftDelete deactivates the destination and is readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		payeeID := sharedDomain.NewID()

		pd, err := financialDomain.NewBankAccountDestination(
			newTenant, createdBy,
			financialDomain.PayeeTypeOwner, payeeID, "Delete Test Owner",
			financialDomain.BankAccountDetails{
				BankName:      "BNI",
				AccountNumber: "999999",
				AccountName:   "Delete Test Owner",
			},
			false, "XOF",
		)
		require.NoError(t, err)
		require.NoError(t, sqlcRepo.Create(reqCtx, pd))

		require.NoError(t, sqlcRepo.SoftDelete(reqCtx, pd.ID, newTenant, createdBy),
			"pgx SoftDelete must succeed")

		got, err := sqlcRepo.FindByID(reqCtx, pd.ID, newTenant)
		require.NoError(t, err, "a soft-deleted row is still readable by FindByID")
		require.False(t, got.Active)
		require.NotNil(t, got.DeletedAt)
		require.NotNil(t, got.DeletedBy)
		require.Equal(t, createdBy.String(), got.DeletedBy.String())

		// FindActiveByPayee must no longer return the deactivated row.
		active, err := sqlcRepo.FindActiveByPayee(reqCtx, "owner", payeeID, newTenant)
		require.NoError(t, err)
		require.Empty(t, active, "soft-deleted destination must not be active")
	})

	t.Run("sqlc SoftDelete on an unknown id → ErrPaymentDestinationNotFound", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		err := sqlcRepo.SoftDelete(reqCtx, sharedDomain.NewID(), newTenant, sharedDomain.NewID())
		require.ErrorIs(t, err, financialDomain.ErrPaymentDestinationNotFound)
	})
}
