package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// ensureRepo answers GetByOwnerID like the real repository: the owner's latest
// account, or a not-found error.
type ensureRepo struct{ *mockOwnerAccountRepo }

func (r ensureRepo) GetByOwnerID(_ context.Context, ownerID, _ sharedDomain.ID) (*domain.OwnerAccount, error) {
	for _, a := range r.accounts {
		if a.OwnerID == ownerID {
			return a, nil
		}
	}
	return nil, sharedDomain.NewNotFoundError("OwnerAccount", ownerID.String())
}

// ensureWriter persists into the same map the repository reads.
type ensureWriter struct {
	repo    ensureRepo
	failNew bool
}

func (w ensureWriter) CreateCtx(_ context.Context, a *domain.OwnerAccount) error {
	if w.failNew {
		return errors.New("duplicate key value violates unique constraint")
	}
	w.repo.accounts[a.ID] = a
	return nil
}
func (w ensureWriter) GetByIDForUpdate(_ context.Context, id, _ sharedDomain.ID) (*domain.OwnerAccount, error) {
	return w.repo.accounts[id], nil
}
func (w ensureWriter) UpdateCtx(_ context.Context, a *domain.OwnerAccount) error {
	w.repo.accounts[a.ID] = a
	return nil
}

func newEnsureService(t *testing.T, currency string) (*OwnerAccountService, ensureRepo) {
	t.Helper()
	repo := ensureRepo{newMockOwnerAccountRepo()}
	svc := NewOwnerAccountService(repo, newMockLedgerRepo(), &mockEventBus{}, &mockLogger{}, outboxtest.NewFake()).
		WithOwnerAccountPgxWriter(ensureWriter{repo: repo}).
		WithTxManager(fakeTxManager{}).
		WithTenantCurrency(func(context.Context, sharedDomain.ID) (string, error) { return currency, nil })
	return svc, repo
}

func TestEnsureAccount_OpensInTheAgencyCurrencyOnce(t *testing.T) {
	ctx := context.Background()
	svc, repo := newEnsureService(t, "GHS")
	owner, tenant, user := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	acc, created, err := svc.EnsureAccount(ctx, owner, tenant, user, "engagement activated")
	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, "GHS", acc.Currency, "the agency's currency, not a hard-coded one")
	assert.Equal(t, DefaultOwnerCommissionRate, acc.CommissionRate)

	again, created, err := svc.EnsureAccount(ctx, owner, tenant, user, "engagement activated")
	require.NoError(t, err)
	assert.False(t, created, "an open account is kept")
	assert.Equal(t, acc.ID, again.ID)
	assert.Len(t, repo.accounts, 1)
}

func TestEnsureAccount_ReopensAClosedAccount(t *testing.T) {
	ctx := context.Background()
	svc, repo := newEnsureService(t, "XOF")
	tenant := sharedDomain.NewID()
	closed, err := domain.NewOwnerAccount(sharedDomain.NewID(), tenant, sharedDomain.NewID(), "XOF", "percentage", 5, "", "", "")
	require.NoError(t, err)
	require.NoError(t, closed.UpdateStatus(domain.OwnerAccountStatusClosed, "no active engagement at import"))
	repo.accounts[closed.ID] = closed

	acc, created, err := svc.EnsureAccount(ctx, closed.OwnerID, tenant, tenant, "engagement activated")
	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, closed.ID, acc.ID, "the same account, reopened")
	assert.False(t, acc.IsClosed())
	assert.Len(t, repo.accounts, 1)
}

func TestEnsureAccount_UsesAnAccountOpenedMeanwhile(t *testing.T) {
	ctx := context.Background()
	repo := ensureRepo{newMockOwnerAccountRepo()}
	owner, tenant := sharedDomain.NewID(), sharedDomain.NewID()
	other, err := domain.NewOwnerAccount(owner, tenant, sharedDomain.NewID(), "XOF", "percentage", 5, "", "", "")
	require.NoError(t, err)
	// The create fails (another request won the race) and that request's account is then found.
	svc := NewOwnerAccountService(repo, newMockLedgerRepo(), &mockEventBus{}, &mockLogger{}, outboxtest.NewFake()).
		WithOwnerAccountPgxWriter(raceWriter{ensureWriter{repo: repo, failNew: true}, other}).
		WithTxManager(fakeTxManager{})

	acc, created, err := svc.EnsureAccount(ctx, owner, tenant, tenant, "engagement activated")
	require.NoError(t, err)
	assert.False(t, created)
	assert.Equal(t, other.ID, acc.ID)
}

// raceWriter fails the create after inserting the winner's account.
type raceWriter struct {
	ensureWriter
	winner *domain.OwnerAccount
}

func (w raceWriter) CreateCtx(ctx context.Context, a *domain.OwnerAccount) error {
	w.repo.accounts[w.winner.ID] = w.winner
	return w.ensureWriter.CreateCtx(ctx, a)
}

type listOwners struct {
	owners []TenantOwner
	calls  int
}

func (l *listOwners) OwnersWithoutAccount(_ context.Context, limit int) ([]TenantOwner, error) {
	l.calls++
	if len(l.owners) > limit {
		return l.owners[:limit], nil
	}
	return l.owners, nil
}

func TestOpenMissingAccounts_OpensEachOwnerOnce(t *testing.T) {
	svc, repo := newEnsureService(t, "XOF")
	tenant := sharedDomain.NewID()
	a, b := TenantOwner{TenantID: tenant, OwnerID: sharedDomain.NewID()}, TenantOwner{TenantID: tenant, OwnerID: sharedDomain.NewID()}
	n, err := svc.OpenMissingAccounts(context.Background(), &listOwners{owners: []TenantOwner{a, b, a}})
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.Len(t, repo.accounts, 2)
}

func TestAgencyAccount_OpensInTheAgencyCurrency(t *testing.T) {
	w := &currencyWriter{}
	svc := NewAgencyAccountService(newMockAgencyAccountRepo(), newMockLedgerRepo(), &mockEventBus{}, &mockLogger{}, outboxtest.NewFake()).
		WithAgencyAccountPgxWriter(w).
		WithTxManager(fakeTxManager{}).
		WithTenantCurrency(func(context.Context, sharedDomain.ID) (string, error) { return "GHS", nil })
	tenant := sharedDomain.NewID()

	_, err := svc.GetOrCreateAccount(context.Background(), tenant, tenant)
	require.NoError(t, err)
	assert.Equal(t, "GHS", w.currency, "GET /accounts/agency no longer opens the account in XOF")

	require.NoError(t, svc.EnsureAccountsProvisioned(context.Background(), tenant, tenant, ""))
	assert.Equal(t, "GHS", w.currency)
	require.NoError(t, svc.EnsureAccountsProvisioned(context.Background(), tenant, tenant, "EUR"))
	assert.Equal(t, "EUR", w.currency, "an explicit currency wins")
}

// currencyWriter records the currency the agency account is opened in.
type currencyWriter struct{ currency string }

func (w *currencyWriter) GetOrCreateCtx(_ context.Context, tenantID, createdBy sharedDomain.ID, currency string) (*domain.AgencyAccount, error) {
	w.currency = currency
	return domain.NewAgencyAccount(tenantID, createdBy, currency)
}
func (w *currencyWriter) GetByIDForUpdate(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.AgencyAccount, error) {
	return nil, nil
}
func (w *currencyWriter) UpdateCtx(context.Context, *domain.AgencyAccount) error { return nil }
func (w *currencyWriter) CreateCashIfAbsentCtx(context.Context, *domain.AgencyAccount) (bool, error) {
	return false, nil
}

// namedOwnerRepo answers GetByID with one owner; the rest is the minimal fake.
type namedOwnerRepo struct {
	p2MinimalOwnerRepo
	owner *ownerDomain.Owner
}

func (r *namedOwnerRepo) GetByID(context.Context, sharedDomain.ID, sharedDomain.ID) (*ownerDomain.Owner, error) {
	return r.owner, nil
}

// An account opened on activation carries the owner's name and contact details (the
// account lists show them) and the engagement's rate when one is given.
func TestEnsureAccount_OwnerDetailsAndRate(t *testing.T) {
	ctx := context.Background()
	svc, _ := newEnsureService(t, "XOF")
	owner, tenant := sharedDomain.NewID(), sharedDomain.NewID()
	svc.SetOwnerRepo(&namedOwnerRepo{owner: &ownerDomain.Owner{FirstName: "Awa", LastName: "Koné", Email: "awa@example.ci", Phone: "+2250700000000"}})

	rate := 8.5
	acc, created, err := svc.EnsureAccount(ctx, owner, tenant, tenant, "engagement activated", EnsureAccountOptions{CommissionRate: &rate})
	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, "Awa Koné", acc.OwnerName)
	assert.Equal(t, "awa@example.ci", acc.OwnerEmail)
	assert.Equal(t, "+2250700000000", acc.OwnerPhone)
	assert.Equal(t, 8.5, acc.CommissionRate)

	company := sharedDomain.NewID()
	svc.SetOwnerRepo(&namedOwnerRepo{owner: &ownerDomain.Owner{CompanyName: "SCI Les Palmiers", FirstName: "Yao"}})
	acc, _, err = svc.EnsureAccount(ctx, company, tenant, tenant, "engagement activated")
	require.NoError(t, err)
	assert.Equal(t, "SCI Les Palmiers", acc.OwnerName, "a company is named after the company")
	assert.Equal(t, DefaultOwnerCommissionRate, acc.CommissionRate)
}
