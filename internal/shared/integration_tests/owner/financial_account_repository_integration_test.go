//go:build integration

package owner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

// These suites exercise the plaintext bankAccountRepository path (both repos map
// to owner.owner_financial_accounts; the encryption-aware variant wraps the same
// column mapping). owner.owner_financial_accounts has no RLS — isolation is via
// owner_id — but writes still run through InTenantTx (ctx tenant), so ctxFor is
// required.

func newAccount(ownerID shared.ID, name, number string, primary bool) *ownerDomain.OwnerFinancialAccount {
	a := ownerDomain.NewOwnerFinancialAccount(ownerID, name, "bank", "Ecobank")
	a.AccountNumber = number
	a.IBAN = "SN12" + number
	a.SwiftCode = "ECOCSNDA"
	a.Currency = "XOF"
	a.IsPrimary = primary
	a.Notes = "primary payout account"
	return a
}

func TestFinancialAccount_RoundTrip(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Fin", "Owner", "", "", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewBankAccountRepository(f.pool)

	want := newAccount(ownerID, "Operating", "000123456", true)
	require.NoError(t, repo.Create(ctx, want))

	got, err := repo.FindByID(ctx, want.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, ownerID.String(), got.OwnerID.String())
	assert.Equal(t, "Operating", got.AccountName)
	assert.Equal(t, "bank", got.AccountType)
	assert.Equal(t, "Ecobank", got.BankName)
	assert.Equal(t, "000123456", got.AccountNumber)
	assert.Equal(t, "SN12000123456", got.IBAN)
	assert.Equal(t, "ECOCSNDA", got.SwiftCode)
	assert.Equal(t, "XOF", got.Currency)
	assert.True(t, got.IsPrimary)
	assert.True(t, got.IsActive)
	assert.Equal(t, "primary payout account", got.Notes)
}

func TestFinancialAccount_PrimarySwitching(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Multi", "Acct", "", "", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewBankAccountRepository(f.pool)

	first := newAccount(ownerID, "First", "111", true)
	require.NoError(t, repo.Create(ctx, first))

	// CreateWithPrimary should demote the existing primary.
	second := newAccount(ownerID, "Second", "222", true)
	require.NoError(t, repo.CreateWithPrimary(ctx, second, true))

	prim, err := repo.FindPrimaryByOwner(ctx, ownerID)
	require.NoError(t, err)
	require.NotNil(t, prim)
	assert.Equal(t, second.ID.String(), prim.ID.String(), "second account is now primary")

	// FindByOwner returns both, primary first.
	all, err := repo.FindByOwner(ctx, ownerID)
	require.NoError(t, err)
	require.Len(t, all, 2)
	assert.True(t, all[0].IsPrimary)
	assert.Equal(t, second.ID.String(), all[0].ID.String())

	// Explicit SetPrimary back to the first.
	require.NoError(t, repo.SetPrimary(ctx, ownerID, first.ID))
	prim, err = repo.FindPrimaryByOwner(ctx, ownerID)
	require.NoError(t, err)
	assert.Equal(t, first.ID.String(), prim.ID.String())
}

func TestFinancialAccount_SoftDelete(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Gone", "Soon", "", "", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewBankAccountRepository(f.pool)

	acct := newAccount(ownerID, "Temp", "999", true)
	require.NoError(t, repo.Create(ctx, acct))
	require.NoError(t, repo.Delete(ctx, acct.ID))

	all, err := repo.FindByOwner(ctx, ownerID)
	require.NoError(t, err)
	assert.Empty(t, all, "soft-deleted account drops out of active listing")
}
