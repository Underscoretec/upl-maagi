// Package sqlc_pilot — party_accounts (formerly payment_destination).
//
// Drives repositories.NewPartyAccountRepository(pilotPool, encryptor) through
// its reads (FindByID, FindActiveByHolder, FindActiveByHolders,
// FindPrimaryForHolder) and writes (Create, Update, SoftDelete — bottom of
// file). Asserts the sqlc path maps rows correctly, orders the active list,
// honours RLS (cross-tenant → not found / filtered out), reproduces both
// not-found sentinels (ErrPartyAccountNotFound / ErrPartyAccountNoPrimary),
// and stores account numbers encrypted (sensitive_details) while the domain
// reads them back in Details.
package sqlc_pilot

import (
	"bytes"
	"context"
	"encoding/base64"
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
	"maagi/internal/shared/infrastructure/encryption"
)

const (
	pdPrimary = "cccc0001-0000-0000-0000-000000000001" // tenant A, payee X, primary+active
	pdSecond  = "cccc0001-0000-0000-0000-000000000002" // tenant A, payee X, active non-primary
	pdTenantB = "cccc0002-0000-0000-0000-000000000001" // tenant B
	pdPayeeX  = "0000000e-0000-0000-0000-0000000000e1"
	pdPayeeY  = "0000000e-0000-0000-0000-0000000000e2" // a payee with no destinations
)

func TestPartyAccountSQLCReadIntegration(t *testing.T) {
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
		return fmt.Sprintf(`INSERT INTO financial.party_accounts
		    (id, tenant_id, created_at, updated_at, created_by, updated_by,
		     holder_type, holder_id, holder_name, kind, details, is_primary, label,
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
		`CREATE TABLE financial.party_accounts (
		    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id UUID NOT NULL,
		    created_at TIMESTAMPTZ NOT NULL, updated_at TIMESTAMPTZ NOT NULL,
		    created_by UUID NOT NULL, updated_by UUID NOT NULL,
		    holder_type TEXT NOT NULL, holder_id UUID NOT NULL, holder_name TEXT NOT NULL,
		    kind TEXT NOT NULL, details JSONB NOT NULL,
		    is_primary BOOLEAN NOT NULL, label TEXT NOT NULL, currency TEXT NOT NULL,
		    active BOOLEAN NOT NULL, verified BOOLEAN NOT NULL,
		    verified_at TIMESTAMPTZ, verified_by UUID, verification_method TEXT,
		    deleted_by UUID, deleted_at TIMESTAMPTZ,
		    purposes TEXT[] NOT NULL DEFAULT ARRAY['payout'],
		    bank_id UUID, sensitive_details BYTEA, encryption_key_version INTEGER,
		    show_on_documents BOOLEAN NOT NULL DEFAULT false,
		    sort_order INTEGER NOT NULL DEFAULT 0, notes TEXT NOT NULL DEFAULT ''
		)`,
		`ALTER TABLE financial.party_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.party_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.party_accounts
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		ins(pdPrimary, tenantA, pdPayeeX, "bank_transfer", true),
		ins(pdSecond, tenantA, pdPayeeX, "mobile_money", false),
		ins(pdTenantB, tenantB, pdPayeeX, "bank_transfer", true),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.party_accounts TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.party_accounts FROM %s`, execRole),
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
	t.Setenv("PARTY_ACCOUNTS_TEST_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)))
	keys, err := encryption.NewLocalKeyProvider(&encryption.LocalKeyProviderConfig{
		EnvKeyName: "PARTY_ACCOUNTS_TEST_KEY", EnvVersionName: "PARTY_ACCOUNTS_TEST_KEY_VERSION",
	})
	require.NoError(t, err)
	sqlcRepo := financialRepos.NewPartyAccountRepository(pool, encryption.NewFieldEncryptor(keys))

	t.Run("sqlc FindByID returns the caller's mapped destination", func(t *testing.T) {
		d, err := sqlcRepo.FindByID(reqCtx, idPrimary, tA)
		require.NoError(t, err)
		require.NotNil(t, d)
		require.Equal(t, pdPrimary, d.ID.String())
		require.Equal(t, financialDomain.HolderTypeOwner, d.HolderType)
		require.Equal(t, pdPayeeX, d.HolderID.String())
		require.Equal(t, []financialDomain.AccountPurpose{financialDomain.AccountPurposePayout}, d.Purposes)
		require.Equal(t, financialDomain.DestinationKind("bank_transfer"), d.Kind)
		require.True(t, d.IsPrimary)
		require.True(t, d.Active)
	})

	t.Run("sqlc FindActiveByHolder returns both active rows, oldest first", func(t *testing.T) {
		list, err := sqlcRepo.FindActiveByHolder(reqCtx, "owner", payeeX, tA)
		require.NoError(t, err)
		require.Len(t, list, 2)
		require.Equal(t, pdPrimary, list[0].ID.String(), "created_at ASC → primary (inserted first)")
		require.Equal(t, pdSecond, list[1].ID.String())
	})

	t.Run("sqlc FindActiveByHolders returns the caller's rows only (RLS)", func(t *testing.T) {
		list, err := sqlcRepo.FindActiveByHolders(reqCtx, "owner", []sharedDomain.ID{payeeX, payeeY}, tA)
		require.NoError(t, err)
		require.Len(t, list, 2, "tenant B's account for the same holder id is hidden")
	})

	t.Run("sqlc FindPrimaryForHolder returns the primary row", func(t *testing.T) {
		d, err := sqlcRepo.FindPrimaryForHolder(reqCtx, "owner", payeeX, financialDomain.DestinationKindBankTransfer, tA)
		require.NoError(t, err)
		require.NotNil(t, d)
		require.Equal(t, pdPrimary, d.ID.String())
	})

	t.Run("sqlc FindPrimaryForHolder → ErrPartyAccountNoPrimary when none", func(t *testing.T) {
		_, err := sqlcRepo.FindPrimaryForHolder(reqCtx, "owner", payeeY, financialDomain.DestinationKindBankTransfer, tA)
		require.ErrorIs(t, err, financialDomain.ErrPartyAccountNoPrimary)
	})

	t.Run("sqlc FindByID cross-tenant → ErrPartyAccountNotFound (RLS)", func(t *testing.T) {
		_, err := sqlcRepo.FindByID(reqCtx, idB, tA)
		require.True(t, errors.Is(err, financialDomain.ErrPartyAccountNotFound),
			"RLS hides tenant B's row → the GORM path's not-found sentinel")
	})

	// --- Writes (Phase B): Create + Update + SoftDelete over the same RLS-fenced
	// pool. execRole already holds INSERT/UPDATE/DELETE on
	// financial.party_accounts (see the setup grants above), so the write
	// path is exercised on the SAME container/schema/pool as the reads — no
	// second testcontainer needed.

	t.Run("sqlc Create persists a fully-mapped row, tenant-scoped (RLS)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		payeeID := sharedDomain.NewID()

		pd, err := financialDomain.NewBankAccountDestination(
			newTenant, createdBy,
			financialDomain.HolderTypeOwner, payeeID, "Write Test Owner",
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
		require.Equal(t, financialDomain.HolderTypeOwner, got.HolderType)
		require.Equal(t, payeeID.String(), got.HolderID.String())
		require.Equal(t, "123456", got.DetailString("account_number"), "decrypted back into Details")

		// At rest: the number is not in the clear details, only its last 4
		// digits; the encrypted part is in sensitive_details.
		var clearDetails string
		var sensitive []byte
		require.NoError(t, adminDB.QueryRowContext(ctx,
			`SELECT details::text, sensitive_details FROM financial.party_accounts WHERE id = $1`, pd.ID.String()).
			Scan(&clearDetails, &sensitive))
		require.NotContains(t, clearDetails, "123456")
		require.Contains(t, clearDetails, `"account_number_last4": "3456"`)
		require.NotEmpty(t, sensitive)
		require.NotContains(t, string(sensitive), "123456")
		require.Equal(t, financialDomain.DestinationKindBankTransfer, got.Kind)
		require.True(t, got.Active)
		require.False(t, got.IsPrimary)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())

		// RLS: another tenant must not see the just-written row.
		_, err = sqlcRepo.FindByID(reqCtx, pd.ID, sharedDomain.NewID())
		require.True(t, errors.Is(err, financialDomain.ErrPartyAccountNotFound),
			"a different tenant must not read the written row (RLS)")
	})

	t.Run("sqlc Update persists a verification and is readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		payeeID := sharedDomain.NewID()

		pd, err := financialDomain.NewMobileMoneyDestination(
			newTenant, createdBy,
			financialDomain.HolderTypeOwner, payeeID, "Update Test Owner",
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

	t.Run("sqlc Update on an unknown id → ErrPartyAccountNotFound", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		ghost, err := financialDomain.NewOtherDestination(
			newTenant, createdBy,
			financialDomain.HolderTypeOwner, sharedDomain.NewID(), "Ghost",
			financialDomain.OtherDestinationDetails{Description: "never persisted"},
			false, "XOF",
		)
		require.NoError(t, err)
		err = sqlcRepo.Update(reqCtx, ghost)
		require.ErrorIs(t, err, financialDomain.ErrPartyAccountNotFound)
	})

	t.Run("sqlc SoftDelete deactivates the destination and is readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		payeeID := sharedDomain.NewID()

		pd, err := financialDomain.NewBankAccountDestination(
			newTenant, createdBy,
			financialDomain.HolderTypeOwner, payeeID, "Delete Test Owner",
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

		// FindActiveByHolder must no longer return the deactivated row.
		active, err := sqlcRepo.FindActiveByHolder(reqCtx, "owner", payeeID, newTenant)
		require.NoError(t, err)
		require.Empty(t, active, "soft-deleted destination must not be active")
	})

	t.Run("sqlc SoftDelete on an unknown id → ErrPartyAccountNotFound", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		err := sqlcRepo.SoftDelete(reqCtx, sharedDomain.NewID(), newTenant, sharedDomain.NewID())
		require.ErrorIs(t, err, financialDomain.ErrPartyAccountNotFound)
	})
}
