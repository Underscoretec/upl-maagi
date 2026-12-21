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

type reserveFakeLedger struct {
	entries []*domain.LedgerEntry
}

func (f *reserveFakeLedger) PostEntriesCtx(_ context.Context, es []*domain.LedgerEntry) error {
	f.entries = append(f.entries, es...)
	return nil
}

func (f *reserveFakeLedger) GetEntriesByTransactionID(_ context.Context, tx, _ sharedDomain.ID) ([]*domain.LedgerEntry, error) {
	var out []*domain.LedgerEntry
	for _, e := range f.entries {
		if e.TransactionID == tx {
			out = append(out, e)
		}
	}
	return out, nil
}

func (f *reserveFakeLedger) SumOwnerTaxReserved(_ context.Context, _, _ sharedDomain.ID) (sharedDomain.Money, error) {
	var total int64
	for _, e := range f.entries {
		if e.OwnerBucket != nil && *e.OwnerBucket == domain.OwnerBucketTaxReserve {
			total += e.Amount.Amount
		}
	}
	return sharedDomain.NewMoneyFromMinorUnits(total, "XOF"), nil
}

type reserveFakeAccounts struct {
	domain.OwnerAccountRepository
	acct *domain.OwnerAccount
}

func (f *reserveFakeAccounts) GetActiveByOwner(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.OwnerAccount, error) {
	return f.acct, nil
}

type reserveFakeTx struct{}

func (reserveFakeTx) WithinTenantTx(ctx context.Context, _ string, fn func(context.Context) error) error {
	return fn(ctx)
}

func newReserveFixture() (*OwnerTaxReserveService, *reserveFakeLedger, TaxReserveMovement) {
	tenant, owner := sharedDomain.NewID(), sharedDomain.NewID()
	acct := &domain.OwnerAccount{OwnerID: owner, Balance: sharedDomain.NewMoneyFromMinorUnits(1_000_000, "XOF")}
	acct.ID, acct.TenantID = sharedDomain.NewID(), tenant
	ledger := &reserveFakeLedger{}
	svc := NewOwnerTaxReserveService(ledger, &reserveFakeAccounts{acct: acct}, reserveFakeTx{}, nil)
	svc.now = func() time.Time { return time.Date(2027, 2, 1, 10, 0, 0, 0, time.UTC) }
	return svc, ledger, TaxReserveMovement{
		TenantID: tenant, OwnerID: owner, PostedBy: sharedDomain.NewID(),
		Amount:        sharedDomain.NewMoneyFromMinorUnits(120_000, "XOF"),
		PlanID:        sharedDomain.NewID(),
		PlanVersionID: sharedDomain.NewID(), PlanVersionNumber: 3, IdempotencyKey: sharedDomain.NewID(),
	}
}

func TestSetAside_PostsNettingPairAndLabelsPlanVersion(t *testing.T) {
	svc, ledger, m := newReserveFixture()
	res, err := svc.SetAside(context.Background(), m)
	require.NoError(t, err)
	assert.False(t, res.Replayed)
	assert.Equal(t, int64(120_000), res.Reserved.Amount)

	require.Len(t, ledger.entries, 2)
	avail, reserve := ledger.entries[0], ledger.entries[1]
	assert.Nil(t, avail.OwnerBucket)
	require.NotNil(t, reserve.OwnerBucket)
	assert.Equal(t, domain.OwnerBucketTaxReserve, *reserve.OwnerBucket)
	assert.Equal(t, int64(-120_000), avail.Amount.Amount)
	assert.Equal(t, int64(120_000), reserve.Amount.Amount)
	assert.Equal(t, avail.Amount.Amount+reserve.Amount.Amount, int64(0), "the pair nets to zero: the owner's balance does not move")
	for _, e := range ledger.entries {
		assert.Equal(t, domain.AccountTypeOwner, e.AccountType)
		assert.Equal(t, domain.CategoryOwnerTaxReserve, e.Category)
		assert.Equal(t, m.IdempotencyKey, e.TransactionID)
		assert.Contains(t, e.Description, "Set aside for property tax (plan v3)")
		assert.Contains(t, string(e.Metadata), `"purpose":"reserve_held"`)
	}
}

func TestRelease_MirrorsAndCannotOverdrawTheReserve(t *testing.T) {
	svc, ledger, m := newReserveFixture()
	_, err := svc.Release(context.Background(), m)
	assert.ErrorIs(t, err, ErrTaxReserveInsufficient, "nothing reserved yet")

	_, err = svc.SetAside(context.Background(), m)
	require.NoError(t, err)

	rel := m
	rel.IdempotencyKey = sharedDomain.NewID()
	rel.Amount = sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF")
	res, err := svc.Release(context.Background(), rel)
	require.NoError(t, err)
	assert.Equal(t, int64(70_000), res.Reserved.Amount)
	got, _ := ledger.SumOwnerTaxReserved(context.Background(), sharedDomain.ID{}, sharedDomain.ID{})
	assert.Equal(t, int64(70_000), got.Amount)

	last := ledger.entries[len(ledger.entries)-2:]
	assert.Equal(t, domain.CategoryOwnerTaxReserveRelease, last[0].Category)
	assert.Equal(t, int64(50_000), last[0].Amount.Amount, "available funds in")
	assert.Equal(t, int64(-50_000), last[1].Amount.Amount, "reserve out")
	assert.Contains(t, last[0].Description, "Tax reserve released (plan v3)")

	over := rel
	over.IdempotencyKey = sharedDomain.NewID()
	over.Amount = sharedDomain.NewMoneyFromMinorUnits(70_001, "XOF")
	_, err = svc.Release(context.Background(), over)
	assert.ErrorIs(t, err, ErrTaxReserveInsufficient)
}

func TestSetAside_IdempotentOnKey(t *testing.T) {
	svc, ledger, m := newReserveFixture()
	_, err := svc.SetAside(context.Background(), m)
	require.NoError(t, err)
	res, err := svc.SetAside(context.Background(), m)
	require.NoError(t, err)
	assert.True(t, res.Replayed)
	assert.Len(t, ledger.entries, 2, "the second call posts nothing")
	assert.Equal(t, int64(120_000), res.Reserved.Amount)
}

func TestSetAside_Validation(t *testing.T) {
	svc, _, m := newReserveFixture()
	bad := m
	bad.Amount = sharedDomain.NewMoneyFromMinorUnits(0, "XOF")
	_, err := svc.SetAside(context.Background(), bad)
	assert.Error(t, err)
	bad = m
	bad.PlanVersionNumber = 0
	_, err = svc.SetAside(context.Background(), bad)
	assert.Error(t, err)
	bad = m
	bad.IdempotencyKey = sharedDomain.ID{}
	_, err = svc.SetAside(context.Background(), bad)
	assert.Error(t, err)
	bad = m
	bad.Amount = sharedDomain.NewMoneyFromMinorUnits(10, "EUR")
	_, err = svc.SetAside(context.Background(), bad)
	assert.Error(t, err, "currency must match the owner account")
}

type clearedFakeLedger struct{ collected, paid, reserved int64 }

func (f clearedFakeLedger) SumOwnerClearedFunds(context.Context, sharedDomain.ID, sharedDomain.ID) (sharedDomain.Money, sharedDomain.Money, error) {
	return sharedDomain.NewMoneyFromMinorUnits(f.collected, "XOF"), sharedDomain.NewMoneyFromMinorUnits(f.paid, "XOF"), nil
}
func (f clearedFakeLedger) SumOwnerTaxReserved(context.Context, sharedDomain.ID, sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.NewMoneyFromMinorUnits(f.reserved, "XOF"), nil
}

// The legacy cleared-funds check (payout gate, advance reserve) also leaves the reserve out.
func TestClearedFunds_SubtractsTaxReserve(t *testing.T) {
	acct := &domain.OwnerAccount{}
	acct.ID = sharedDomain.NewID()
	r := NewOwnerClearedFundsReader(clearedFakeLedger{collected: 500_000, paid: 100_000, reserved: 150_000}, &reserveFakeAccounts{acct: acct})
	got, err := r.ClearedFundsForOwner(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, int64(250_000), got.Available.Amount)
	assert.Equal(t, int64(150_000), got.TaxReserved.Amount)
}
