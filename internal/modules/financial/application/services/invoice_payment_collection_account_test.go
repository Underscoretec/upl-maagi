package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeCollectionAccounts struct{ accounts map[sharedDomain.ID]*domain.PartyAccount }

func (f fakeCollectionAccounts) FindByID(_ context.Context, id, tenantID sharedDomain.ID) (*domain.PartyAccount, error) {
	a, ok := f.accounts[id]
	if !ok || a.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("payment_destination_not_found", "not found")
	}
	return a, nil
}

func agencyAccount(tenantID sharedDomain.ID, mutate func(*domain.PartyAccount)) *domain.PartyAccount {
	a := &domain.PartyAccount{
		ID: sharedDomain.NewID(), TenantID: tenantID, HolderType: domain.HolderTypeAgency, HolderID: tenantID,
		Purposes: []domain.AccountPurpose{domain.AccountPurposeCollection}, Active: true,
	}
	if mutate != nil {
		mutate(a)
	}
	return a
}

// A transfer or Mobile Money payment records the agency account it arrived
// in; an account that is not one of the agency's active collection accounts
// is refused and nothing is recorded.
func TestRecordInvoicePayment_CollectionAccount(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	other := sharedDomain.NewID()
	good := agencyAccount(tenantID, nil)
	accounts := fakeCollectionAccounts{accounts: map[sharedDomain.ID]*domain.PartyAccount{}}
	for _, a := range []*domain.PartyAccount{
		good,
		agencyAccount(tenantID, func(a *domain.PartyAccount) { a.Active = false }),
		agencyAccount(tenantID, func(a *domain.PartyAccount) { a.Purposes = []domain.AccountPurpose{domain.AccountPurposePayout} }),
		agencyAccount(tenantID, func(a *domain.PartyAccount) { a.HolderType = domain.HolderTypeOwner; a.HolderID = sharedDomain.NewID() }),
		agencyAccount(other, nil),
	} {
		accounts.accounts[a.ID] = a
	}

	record := func(accountID sharedDomain.ID) (*fakePaymentCreator, error) {
		inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
		corr := NewPaymentCorrelationService(&fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}, &fakeAllocRepo{}, &fakeCreditPort{}, inlineTx{})
		pc := &fakePaymentCreator{}
		svc := NewInvoicePaymentService(pc, corr, inlineTx{}).WithCollectionAccounts(accounts)
		_, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
			TenantID: tenantID, ClientID: clientID, By: by, Amount: xof(100_000), Method: "orange_money",
			PaidAt: time.Now().UTC(), CollectionAccountID: &accountID,
		})
		return pc, err
	}

	pc, err := record(good.ID)
	require.NoError(t, err)
	require.Len(t, pc.created, 1)
	require.NotNil(t, pc.created[0].CollectionAccountID)
	assert.Equal(t, good.ID, *pc.created[0].CollectionAccountID)

	for id := range accounts.accounts {
		if id == good.ID {
			continue
		}
		pc, err := record(id)
		var domErr *sharedDomain.DomainError
		require.ErrorAs(t, err, &domErr)
		assert.Equal(t, "invalid_collection_account", domErr.Type)
		assert.Empty(t, pc.created)
	}
	pc, err = record(sharedDomain.NewID())
	require.Error(t, err, "an unknown account is refused")
	assert.Empty(t, pc.created)
}
