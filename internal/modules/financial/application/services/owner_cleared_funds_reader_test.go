package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeClearedFundsLedgerReader is a minimal fake for the narrow
// ownerClearedFundsLedgerReader port — avoids extending the shared
// mockLedgerRepo (defined in owner_account_service_test.go) with a method
// unrelated to its existing callers.
type fakeClearedFundsLedgerReader struct {
	collected sharedDomain.Money
	paidOut   sharedDomain.Money
	err       error
	// calls records whether SumOwnerClearedFunds was invoked, so tests can
	// assert the reader never touches the ledger when it short-circuits.
	calls int
}

func (f *fakeClearedFundsLedgerReader) SumOwnerClearedFunds(_ context.Context, _, _ sharedDomain.ID) (sharedDomain.Money, sharedDomain.Money, error) {
	f.calls++
	return f.collected, f.paidOut, f.err
}

func TestOwnerClearedFundsReader_ClearedFundsForOwner_ComputesAvailable(t *testing.T) {
	tenantID := sharedDomain.NewID()
	systemUserID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	ownerAccountRepo := newMockOwnerAccountRepo()
	account, err := domain.NewOwnerAccount(ownerID, tenantID, systemUserID, "XOF", "percentage", 10, "Owner One", "", "")
	require.NoError(t, err)
	require.NoError(t, ownerAccountRepo.Create(context.Background(), account))

	ledger := &fakeClearedFundsLedgerReader{
		collected: sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		paidOut:   sharedDomain.NewMoneyFromMinorUnits(40000, "XOF"),
	}

	reader := NewOwnerClearedFundsReader(ledger, ownerAccountRepo)

	cf, err := reader.ClearedFundsForOwner(context.Background(), ownerID, tenantID)
	require.NoError(t, err)

	assert.Equal(t, int64(100000), cf.Collected.Amount)
	assert.Equal(t, int64(40000), cf.PaidOut.Amount)
	assert.Equal(t, int64(60000), cf.Available.Amount)
	assert.Equal(t, "XOF", cf.Available.Currency)
	assert.Equal(t, 1, ledger.calls)
}

func TestOwnerClearedFundsReader_ClearedFundsForOwner_NoActiveAccount_ReturnsZeroNoError(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID() // never registered with ownerAccountRepo

	ownerAccountRepo := newMockOwnerAccountRepo()
	ledger := &fakeClearedFundsLedgerReader{}

	reader := NewOwnerClearedFundsReader(ledger, ownerAccountRepo)

	cf, err := reader.ClearedFundsForOwner(context.Background(), ownerID, tenantID)
	require.NoError(t, err)

	assert.Equal(t, sharedDomain.Money{}, cf.Available)
	assert.Equal(t, sharedDomain.Money{}, cf.Collected)
	assert.Equal(t, sharedDomain.Money{}, cf.PaidOut)
	// The ledger must never be consulted when there is no active account.
	assert.Equal(t, 0, ledger.calls)
}
