package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// fakeOwners knows the owners of one agency.
type fakeOwners struct {
	tenant domain.ID
	owners map[domain.ID]bool
	fail   error
}

func (f *fakeOwners) GetOwner(_ context.Context, tenantID, ownerID domain.ID) (*ownerDomain.Owner, error) {
	if f.fail != nil {
		return nil, f.fail
	}
	if tenantID != f.tenant || !f.owners[ownerID] {
		return nil, ownerDomain.ErrOwnerNotFound
	}
	return &ownerDomain.Owner{}, nil
}

// fakeAccounts is an in-memory BankAccountRepository.
type fakeAccounts struct {
	byID    map[domain.ID]*ownerDomain.OwnerFinancialAccount
	deleted []domain.ID
	updated []domain.ID
}

func (f *fakeAccounts) FindByID(_ context.Context, id domain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	return f.byID[id], nil
}
func (f *fakeAccounts) FindByOwner(_ context.Context, ownerID domain.ID) ([]*ownerDomain.OwnerFinancialAccount, error) {
	var out []*ownerDomain.OwnerFinancialAccount
	for _, a := range f.byID {
		if a.OwnerID == ownerID {
			out = append(out, a)
		}
	}
	return out, nil
}
func (f *fakeAccounts) FindPrimaryByOwner(context.Context, domain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	return nil, nil
}
func (f *fakeAccounts) Create(_ context.Context, a *ownerDomain.OwnerFinancialAccount) error {
	f.byID[a.ID] = a
	return nil
}
func (f *fakeAccounts) Update(_ context.Context, a *ownerDomain.OwnerFinancialAccount) error {
	f.updated = append(f.updated, a.ID)
	return nil
}
func (f *fakeAccounts) Delete(_ context.Context, id domain.ID) error {
	f.deleted = append(f.deleted, id)
	return nil
}
func (f *fakeAccounts) SetPrimary(context.Context, domain.ID, domain.ID) error { return nil }
func (f *fakeAccounts) CreateWithPrimary(ctx context.Context, a *ownerDomain.OwnerFinancialAccount, _ bool) error {
	return f.Create(ctx, a)
}
func (f *fakeAccounts) UpdateWithPrimary(ctx context.Context, a *ownerDomain.OwnerFinancialAccount, _ bool) error {
	return f.Update(ctx, a)
}

type ownershipFixture struct {
	svc                   *BankAccountService
	accounts              *fakeAccounts
	tenant, otherTenant   domain.ID
	owner, otherOwner     domain.ID
	account, otherAccount domain.ID
}

func newOwnershipFixture() *ownershipFixture {
	f := &ownershipFixture{
		tenant: domain.NewID(), otherTenant: domain.NewID(),
		owner: domain.NewID(), otherOwner: domain.NewID(),
		account: domain.NewID(), otherAccount: domain.NewID(),
	}
	f.accounts = &fakeAccounts{byID: map[domain.ID]*ownerDomain.OwnerFinancialAccount{
		f.account:      {ID: f.account, OwnerID: f.owner, AccountType: "bank", BankName: "BNI", AccountNumber: "111122223333"},
		f.otherAccount: {ID: f.otherAccount, OwnerID: f.otherOwner, AccountType: "bank", BankName: "SIB", AccountNumber: "999988887777"},
	}}
	owners := &fakeOwners{tenant: f.tenant, owners: map[domain.ID]bool{f.owner: true, f.otherOwner: true}}
	f.svc = NewBankAccountService(f.accounts, owners)
	return f
}

func TestBankAccounts_OwnerOfAnotherAgencyIsNotFound(t *testing.T) {
	f := newOwnershipFixture()
	ctx := context.Background()

	_, err := f.svc.GetBankAccountsByOwner(ctx, f.otherTenant, f.owner)
	assert.ErrorIs(t, err, ErrBankAccountNotFound)

	_, err = f.svc.CreateBankAccount(ctx, CreateBankAccountRequest{AccountHolderName: "X", BankName: "B", AccountNumber: "1"}, f.owner, f.otherTenant, domain.NewID())
	assert.ErrorIs(t, err, ErrBankAccountNotFound)
	assert.Len(t, f.accounts.byID, 2, "nothing created")

	bank := "Hacked"
	_, err = f.svc.UpdateBankAccount(ctx, f.otherTenant, f.owner, f.account, UpdateBankAccountRequest{BankName: &bank}, domain.NewID())
	assert.ErrorIs(t, err, ErrBankAccountNotFound)
	assert.Empty(t, f.accounts.updated)

	err = f.svc.DeleteBankAccount(ctx, f.otherTenant, f.owner, f.account)
	assert.ErrorIs(t, err, ErrBankAccountNotFound)
	assert.Empty(t, f.accounts.deleted)
}

func TestBankAccounts_AccountOfAnotherOwnerIsNotFound(t *testing.T) {
	f := newOwnershipFixture()
	ctx := context.Background()

	// The owner in the URL is the caller's, the account belongs to another owner.
	_, err := f.svc.GetBankAccount(ctx, f.tenant, f.owner, f.otherAccount)
	assert.ErrorIs(t, err, ErrBankAccountNotFound)

	bank := "Hacked"
	_, err = f.svc.UpdateBankAccount(ctx, f.tenant, f.owner, f.otherAccount, UpdateBankAccountRequest{BankName: &bank}, domain.NewID())
	assert.ErrorIs(t, err, ErrBankAccountNotFound)
	assert.Equal(t, "SIB", f.accounts.byID[f.otherAccount].BankName, "the other owner's account is untouched")

	err = f.svc.DeleteBankAccount(ctx, f.tenant, f.owner, f.otherAccount)
	assert.ErrorIs(t, err, ErrBankAccountNotFound)
	assert.Empty(t, f.accounts.deleted)
}

func TestBankAccounts_OwnerWorksOnOwnAccounts(t *testing.T) {
	f := newOwnershipFixture()
	ctx := context.Background()

	list, err := f.svc.GetBankAccountsByOwner(ctx, f.tenant, f.owner)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "********3333", list[0].AccountNumber, "numbers are masked in responses")

	bank := "BNI Plateau"
	resp, err := f.svc.UpdateBankAccount(ctx, f.tenant, f.owner, f.account, UpdateBankAccountRequest{BankName: &bank}, domain.NewID())
	require.NoError(t, err)
	assert.Equal(t, "BNI Plateau", resp.BankName)

	require.NoError(t, f.svc.DeleteBankAccount(ctx, f.tenant, f.owner, f.account))
	assert.Equal(t, []domain.ID{f.account}, f.accounts.deleted)

	created, err := f.svc.CreateBankAccount(ctx, CreateBankAccountRequest{AccountHolderName: "Koffi", BankName: "SGBCI", AccountNumber: "123456789"}, f.owner, f.tenant, domain.NewID())
	require.NoError(t, err)
	assert.Equal(t, f.owner, created.OwnerID)
}

func TestBankAccounts_LookupFailureIsNotAHiddenNotFound(t *testing.T) {
	f := newOwnershipFixture()
	f.svc = NewBankAccountService(f.accounts, &fakeOwners{fail: errors.New("database down")})
	_, err := f.svc.GetBankAccountsByOwner(context.Background(), f.tenant, f.owner)
	require.Error(t, err)
	assert.False(t, errors.Is(err, ErrBankAccountNotFound), "a database error must surface as an error (500), not 404")
}
