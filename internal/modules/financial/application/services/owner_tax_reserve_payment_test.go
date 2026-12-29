package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type reserveFakeLocker struct {
	acct    *domain.OwnerAccount
	locks   int
	updated []int64
}

func (f *reserveFakeLocker) GetByIDForUpdate(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.OwnerAccount, error) {
	f.locks++
	cp := *f.acct
	return &cp, nil
}

func (f *reserveFakeLocker) UpdateCtx(_ context.Context, a *domain.OwnerAccount) error {
	f.updated = append(f.updated, a.Balance.Amount)
	f.acct.Balance = a.Balance
	return nil
}

func newPaymentFixture(t *testing.T) (*OwnerTaxReserveService, *reserveFakeLedger, *reserveFakeLocker, TaxReserveMovement) {
	t.Helper()
	svc, ledger, m := newReserveFixture()
	accts := svc.accounts.(*reserveFakeAccounts)
	locker := &reserveFakeLocker{acct: accts.acct}
	svc.locker = locker
	_, err := svc.SetAside(context.Background(), m) // 120 000 reserved, balance unchanged
	require.NoError(t, err)
	return svc, ledger, locker, m
}

func paymentFor(m TaxReserveMovement, amount int64) TaxReservePayment {
	return TaxReservePayment{
		TenantID: m.TenantID, OwnerID: m.OwnerID, PostedBy: m.PostedBy,
		Amount:   sharedDomain.NewMoneyFromMinorUnits(amount, "XOF"),
		SourceID: sharedDomain.NewID(),
		Metadata: map[string]any{"disbursement_id": "d-1"},
	}
}

func TestPayFromReserve_PostsOneReserveLegAndLowersTheBalance(t *testing.T) {
	svc, ledger, locker, m := newPaymentFixture(t)
	p := paymentFor(m, 80_000)

	res, err := svc.PayFromReserve(context.Background(), p)
	require.NoError(t, err)
	assert.False(t, res.Replayed)
	assert.Equal(t, int64(40_000), res.Reserved.Amount)
	assert.Equal(t, TaxReservePaymentTransactionID(m.TenantID, p.SourceID), res.TransactionID)

	require.Len(t, ledger.entries, 3, "the set-aside pair, then one payment leg")
	leg := ledger.entries[2]
	assert.Equal(t, domain.AccountTypeOwner, leg.AccountType)
	require.NotNil(t, leg.OwnerBucket)
	assert.Equal(t, domain.OwnerBucketTaxReserve, *leg.OwnerBucket)
	assert.Equal(t, domain.CategoryOwnerTaxReservePayment, leg.Category)
	assert.Equal(t, int64(-80_000), leg.Amount.Amount)
	assert.Equal(t, int64(920_000), leg.Balance.Amount, "the leg carries the balance it leaves")
	assert.Equal(t, domain.SourceTypeOwnerTaxReservePayment, leg.SourceType)
	require.NotNil(t, leg.SourceID)
	assert.Equal(t, p.SourceID, *leg.SourceID)
	assert.Contains(t, string(leg.Metadata), `"purpose":"paid_on_owner_behalf"`)
	assert.Contains(t, string(leg.Metadata), `"disbursement_id":"d-1"`)
	assert.Equal(t, TaxReservePaymentLabel, leg.Description)

	assert.Equal(t, []int64{920_000}, locker.updated, "the stored owner balance goes down with the reserve")
}

func TestPayFromReserve_IdempotentOnSource(t *testing.T) {
	svc, ledger, locker, m := newPaymentFixture(t)
	p := paymentFor(m, 50_000)
	_, err := svc.PayFromReserve(context.Background(), p)
	require.NoError(t, err)

	again, err := svc.PayFromReserve(context.Background(), p)
	require.NoError(t, err)
	assert.True(t, again.Replayed)
	assert.Equal(t, int64(70_000), again.Reserved.Amount)
	assert.Len(t, ledger.entries, 3, "the replay posts nothing")
	assert.Len(t, locker.updated, 1, "nor moves the balance again")
}

func TestPayFromReserve_CappedByTheReserve(t *testing.T) {
	svc, ledger, locker, m := newPaymentFixture(t)
	_, err := svc.PayFromReserve(context.Background(), paymentFor(m, 120_001))
	assert.ErrorIs(t, err, ErrTaxReserveInsufficient)
	assert.Len(t, ledger.entries, 2)
	assert.Empty(t, locker.updated)

	_, err = svc.PayFromReserve(context.Background(), paymentFor(m, 120_000))
	require.NoError(t, err, "the whole reserve can be paid")
}

func TestPayFromReserve_NeedsNoPlanVersionButValidates(t *testing.T) {
	svc, _, _, m := newPaymentFixture(t)
	bad := paymentFor(m, 10_000)
	bad.SourceID = sharedDomain.ID{}
	_, err := svc.PayFromReserve(context.Background(), bad)
	assert.Error(t, err, "a source is required")

	bad = paymentFor(m, 0)
	_, err = svc.PayFromReserve(context.Background(), bad)
	assert.Error(t, err)

	bad = paymentFor(m, 10_000)
	bad.Amount = sharedDomain.NewMoneyFromMinorUnits(10_000, "EUR")
	_, err = svc.PayFromReserve(context.Background(), bad)
	assert.Error(t, err, "another currency than the owner account's")

	ok := paymentFor(m, 10_000)
	ok.Label = "Impôt foncier payé à la DGI"
	res, err := svc.PayFromReserve(context.Background(), ok)
	require.NoError(t, err, "no plan version on a payment")
	assert.Equal(t, int64(110_000), res.Reserved.Amount)
}
