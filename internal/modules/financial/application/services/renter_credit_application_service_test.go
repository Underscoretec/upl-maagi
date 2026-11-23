package services

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---- fakes ----

type fakeCreditStore struct {
	balance   sharedDomain.Money
	movements []sharedDomain.Money
}

func (f *fakeCreditStore) LockClientCredit(_ context.Context, _, _ sharedDomain.ID) error { return nil }

func (f *fakeCreditStore) BalanceByClient(_ context.Context, _, _ sharedDomain.ID) (sharedDomain.Money, error) {
	return f.balance, nil
}
func (f *fakeCreditStore) AddCredit(_ context.Context, _, _ sharedDomain.ID, amount sharedDomain.Money, _ string, _ sharedDomain.ID) error {
	f.movements = append(f.movements, amount)
	f.balance = sharedDomain.NewMoneyFromMinorUnits(f.balance.Amount+amount.Amount, f.balance.Currency)
	return nil
}

type fakeRenterAcctReader struct{ acct *domain.RenterAccount }

func (f *fakeRenterAcctReader) GetByLeaseID(_ context.Context, _, _ sharedDomain.ID) (*domain.RenterAccount, error) {
	return nil, nil
}
func (f *fakeRenterAcctReader) GetByRenterID(_ context.Context, _, _ sharedDomain.ID) (*domain.RenterAccount, error) {
	return f.acct, nil
}

type fakeOwnerReader struct{ acct *domain.OwnerAccount }

func (f *fakeOwnerReader) GetByOwnerID(_ context.Context, _, _ sharedDomain.ID) (*domain.OwnerAccount, error) {
	return f.acct, nil
}

type fakeTxnCreator struct{}

func (fakeTxnCreator) CreateTransactionCtx(_ context.Context, req CreateTransactionRequest, _, _ sharedDomain.ID) (*domain.Transaction, error) {
	return &domain.Transaction{Amount: req.Amount, Category: req.Category, ClientID: req.ClientID}, nil
}

type fakeInlineProjector struct{ projected []*domain.Transaction }

func (f *fakeInlineProjector) ProjectInlineCtx(_ context.Context, t *domain.Transaction) error {
	f.projected = append(f.projected, t)
	return nil
}

type inlineCreditTxManager struct{}

func (inlineCreditTxManager) WithinTenantTx(ctx context.Context, _ string, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeAllocationWriter struct{ created []*domain.PaymentAllocation }

func (f *fakeAllocationWriter) Create(_ context.Context, a *domain.PaymentAllocation) error {
	f.created = append(f.created, a)
	return nil
}

func buildCreditApplicationSvc(credit *fakeCreditStore, open *fakeOpenInvoiceRepo, renter *domain.RenterAccount, owner *domain.OwnerAccount, proj *fakeInlineProjector) *RenterCreditApplicationService {
	return NewRenterCreditApplicationService(
		credit, open,
		&fakeRenterAcctReader{acct: renter},
		&fakeOwnerReader{acct: owner},
		fakeTxnCreator{},
		proj,
		inlineCreditTxManager{},
		nil,
	)
}

func creditTestAccounts(t *testing.T, clientID, tenantID, by sharedDomain.ID, rate float64) (*domain.RenterAccount, *domain.OwnerAccount) {
	t.Helper()
	ownerID := sharedDomain.NewID()
	ra, err := domain.NewRenterAccount(clientID, sharedDomain.NewID(), sharedDomain.NewID(), ownerID, tenantID, by,
		nil, sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), "XOF", "Jean", "j@x.io", "")
	require.NoError(t, err)
	oa, err := domain.NewOwnerAccount(ownerID, tenantID, by, "XOF", "percentage", rate, "Koff", "k@x.io", "")
	require.NoError(t, err)
	return ra, oa
}

// ---- tests ----

// A renter holding credit over a single open rent invoice: the invoice is
// settled from credit, one credit_application transaction is projected with
// commission on the full (commissionable) amount, the drawdown is recorded
// negative, and the invoice outstanding drops.
func TestApplyAvailableCredit_SingleInvoice_Commissioned(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ra, oa := creditTestAccounts(t, clientID, tenantID, by, 10.0)
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	credit := &fakeCreditStore{balance: xof(30_000)}
	proj := &fakeInlineProjector{}
	svc := buildCreditApplicationSvc(credit, repo, ra, oa, proj)

	apps, err := svc.ApplyAvailableCredit(context.Background(), tenantID, clientID, by, time.Now().UTC())
	require.NoError(t, err)
	require.Len(t, apps, 1)
	assert.Equal(t, int64(30_000), apps[0].Amount.Amount)

	require.Len(t, proj.projected, 1, "one credit_application transaction projected")
	tx := proj.projected[0]
	assert.Equal(t, domain.CategoryCreditApplication, tx.Category)
	assert.Equal(t, int64(30_000), tx.Amount.Amount)
	assert.Equal(t, int64(3_000), tx.CommissionAmount.Amount, "10% commission on the commissionable amount")

	var meta map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(tx.Metadata), &meta))
	assert.Equal(t, ra.GetID().String(), meta["renter_account_id"])
	assert.Equal(t, oa.GetID().String(), meta["owner_account_id"])

	require.Len(t, credit.movements, 1)
	assert.Equal(t, int64(-30_000), credit.movements[0].Amount, "drawdown recorded as a negative movement")

	require.Len(t, repo.saved, 1, "invoice persisted after settlement")
	assert.Equal(t, int64(70_000), inv.OutstandingAmount.Amount, "outstanding reduced by the applied credit")
}

// §14 — an authored commission rule drives the credit-application commission
// (here a tenant-scope 20% rule) over the owner-account default (10%), and a
// wired-but-empty resolver preserves the legacy owner-account rate.
func TestApplyAvailableCredit_AuthoredCommissionRuleOverrides(t *testing.T) {
	t.Run("authored rule overrides owner-account rate", func(t *testing.T) {
		tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
		ra, oa := creditTestAccounts(t, clientID, tenantID, by, 10.0) // owner default 10% → 3_000
		inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
		repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
		credit := &fakeCreditStore{balance: xof(30_000)}
		proj := &fakeInlineProjector{}
		resolver := NewCommissionResolver(fakeCommissionRuleReader{rules: []*domain.CommissionRule{{
			Scope: domain.CommissionScopeTenant, Kind: domain.CommissionKindManagement,
			CalcType: domain.CommissionCalcPercentage, RateBP: 2000, // 20%
		}}})
		svc := buildCreditApplicationSvc(credit, repo, ra, oa, proj).WithCommissionResolver(resolver)

		_, err := svc.ApplyAvailableCredit(context.Background(), tenantID, clientID, by, time.Now().UTC())
		require.NoError(t, err)
		require.Len(t, proj.projected, 1)
		assert.Equal(t, int64(6_000), proj.projected[0].CommissionAmount.Amount, "authored 20%% rule, not owner-account 10%%")
	})

	t.Run("wired-but-empty resolver keeps legacy rate", func(t *testing.T) {
		tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
		ra, oa := creditTestAccounts(t, clientID, tenantID, by, 10.0)
		inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
		repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
		credit := &fakeCreditStore{balance: xof(30_000)}
		proj := &fakeInlineProjector{}
		svc := buildCreditApplicationSvc(credit, repo, ra, oa, proj).
			WithCommissionResolver(NewCommissionResolver(fakeCommissionRuleReader{rules: nil}))

		_, err := svc.ApplyAvailableCredit(context.Background(), tenantID, clientID, by, time.Now().UTC())
		require.NoError(t, err)
		require.Len(t, proj.projected, 1)
		assert.Equal(t, int64(3_000), proj.projected[0].CommissionAmount.Amount, "no authored rule → legacy owner-account 10%%")
	})
}

// #494: each credit settlement records a structured method="credit"
// payment_allocation so the invoice "Payments applied" view can surface the
// "Credit carried forward" line and invoice.paid == SUM(allocations) holds.
func TestApplyAvailableCredit_WritesCreditAllocation(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ra, oa := creditTestAccounts(t, clientID, tenantID, by, 10.0)
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	credit := &fakeCreditStore{balance: xof(30_000)}
	proj := &fakeInlineProjector{}
	alloc := &fakeAllocationWriter{}
	svc := buildCreditApplicationSvc(credit, repo, ra, oa, proj).WithAllocationWriter(alloc)

	_, err := svc.ApplyAvailableCredit(context.Background(), tenantID, clientID, by, time.Now().UTC())
	require.NoError(t, err)

	require.Len(t, alloc.created, 1, "one credit allocation written")
	got := alloc.created[0]
	assert.Equal(t, CreditAllocationMethod, got.Method)
	assert.Equal(t, inv.GetID(), got.InvoiceID)
	assert.Equal(t, int64(30_000), got.Amount.Amount)
}

// No standing credit → nothing happens.
func TestApplyAvailableCredit_ZeroBalance_NoOp(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ra, oa := creditTestAccounts(t, clientID, tenantID, by, 10.0)
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	credit := &fakeCreditStore{balance: xof(0)}
	proj := &fakeInlineProjector{}
	svc := buildCreditApplicationSvc(credit, repo, ra, oa, proj)

	apps, err := svc.ApplyAvailableCredit(context.Background(), tenantID, clientID, by, time.Now().UTC())
	require.NoError(t, err)
	assert.Empty(t, apps)
	assert.Empty(t, proj.projected)
	assert.Empty(t, credit.movements)
	assert.Empty(t, repo.saved)
}

// Credit exceeding all open invoices: every invoice is fully settled and the
// remainder stays as credit (one movement per invoice).
func TestApplyAvailableCredit_SpansInvoices_RemainderCarried(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ra, oa := creditTestAccounts(t, clientID, tenantID, by, 10.0)
	a := issuedInvoice(t, clientID, tenantID, by, 100_000)
	b := issuedInvoice(t, clientID, tenantID, by, 50_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{a, b}}
	credit := &fakeCreditStore{balance: xof(200_000)}
	proj := &fakeInlineProjector{}
	svc := buildCreditApplicationSvc(credit, repo, ra, oa, proj)

	apps, err := svc.ApplyAvailableCredit(context.Background(), tenantID, clientID, by, time.Now().UTC())
	require.NoError(t, err)
	require.Len(t, apps, 2, "both invoices settled from credit")
	assert.Equal(t, int64(0), a.OutstandingAmount.Amount)
	assert.Equal(t, int64(0), b.OutstandingAmount.Amount)
	// 200k − 100k − 50k = 50k remains as credit.
	assert.Equal(t, int64(50_000), credit.balance.Amount)
}

// Unwired dependency → safe no-op.
func TestApplyAvailableCredit_Unwired_NoOp(t *testing.T) {
	svc := NewRenterCreditApplicationService(nil, nil, nil, nil, nil, nil, nil, nil)
	apps, err := svc.ApplyAvailableCredit(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), time.Now().UTC())
	require.NoError(t, err)
	assert.Empty(t, apps)
}

// Scoped by invoice: only the named invoice is settled from credit even though
// another open invoice exists.
func TestApplyAvailableCreditScoped_ByInvoice(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ra, oa := creditTestAccounts(t, clientID, tenantID, by, 10.0)
	target := issuedInvoice(t, clientID, tenantID, by, 100_000)
	other := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{target, other}}
	credit := &fakeCreditStore{balance: xof(40_000)}
	proj := &fakeInlineProjector{}
	svc := buildCreditApplicationSvc(credit, repo, ra, oa, proj)

	tid := target.GetID()
	apps, err := svc.ApplyAvailableCreditScoped(context.Background(), tenantID, clientID, by, time.Now().UTC(), &tid, nil)
	require.NoError(t, err)
	require.Len(t, apps, 1)
	assert.Equal(t, target.GetID(), apps[0].InvoiceID)
	assert.Equal(t, int64(60_000), target.OutstandingAmount.Amount, "target reduced")
	assert.Equal(t, int64(100_000), other.OutstandingAmount.Amount, "other invoice untouched")
}
