package events

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Minimal fakes: embed the domain interface so unimplemented methods satisfy the
// type (and panic if unexpectedly called); override only what resolve needs.

type fakeOwnerRepoForPayout struct {
	financialDomain.OwnerAccountRepository
	acct *financialDomain.OwnerAccount
}

func (f fakeOwnerRepoForPayout) GetByOwnerID(_ context.Context, _, _ sharedDomain.ID) (*financialDomain.OwnerAccount, error) {
	return f.acct, nil
}

type fakeRenterRepoForPayout struct {
	financialDomain.RenterAccountRepository
}

type fakeAgencyRepoForPayout struct {
	financialDomain.AgencyAccountRepository
	cash       *financialDomain.AgencyAccount
	commission *financialDomain.AgencyAccount
}

func (f fakeAgencyRepoForPayout) FindByTenantAndKind(_ context.Context, _ sharedDomain.ID, kind financialDomain.AgencyAccountKind) (*financialDomain.AgencyAccount, error) {
	if kind == financialDomain.AgencyAccountKindCash {
		return f.cash, nil
	}
	return f.commission, nil
}

func (f fakeAgencyRepoForPayout) GetByTenantID(_ context.Context, _ sharedDomain.ID) (*financialDomain.AgencyAccount, error) {
	return f.commission, nil
}

// Model B (Phase 1): the agency leg of an owner_period_payout must route to the
// agency CASH account (kind=cash), NOT the commission_revenue account — so owner
// payouts stop dragging the commission/P&L balance negative.
func TestResolveOwnerPeriodPayout_RoutesAgencyLegToCashAccount(t *testing.T) {
	tenantID := sharedDomain.NewID()
	by := sharedDomain.NewID()
	ownerUserID := sharedDomain.NewID()

	ownerAcct, err := financialDomain.NewOwnerAccount(ownerUserID, tenantID, by, "XOF", "percentage", 10, "Owner", "o@x.com", "")
	require.NoError(t, err)
	cashAcct, err := financialDomain.NewAgencyAccount(tenantID, by, "XOF")
	require.NoError(t, err)
	commissionAcct, err := financialDomain.NewAgencyAccount(tenantID, by, "XOF")
	require.NoError(t, err)

	p := buildProjector()
	p.WithAccountRepositories(
		fakeOwnerRepoForPayout{acct: ownerAcct},
		fakeRenterRepoForPayout{},
		fakeAgencyRepoForPayout{cash: cashAcct, commission: commissionAcct},
	)

	ev := makeEvent(financialDomain.CategoryOwnerPeriodPayout, 450_000, "XOF")
	ev.ClientID = ownerUserID
	ev.NetAmount = sharedDomain.Money{Amount: 450_000, Currency: "XOF"}

	entries := p.deriveLedgerEntries(ev)
	ok := p.resolveAccountIDs(context.Background(), ev, entries)
	require.True(t, ok, "owner_period_payout accounts must resolve")

	var sawAgency bool
	for _, e := range entries {
		switch e.AccountType {
		case financialDomain.AccountTypeAgency:
			sawAgency = true
			// M2: all agency legs route to the single canonical agency account
			// (GetByTenantID → the commission_revenue row in this fake); the cash
			// vs commission distinction is carried by the bucket, not the row.
			assert.Equal(t, commissionAcct.GetID(), e.AccountID, "payout leg routes to the single canonical agency account")
			require.NotNil(t, e.AgencyBucket, "agency leg must carry a bucket (M2)")
			assert.Equal(t, financialDomain.AgencyBucketCash, *e.AgencyBucket, "owner payout is tracked in the cash bucket")
		case financialDomain.AccountTypeOwner:
			assert.Equal(t, ownerAcct.GetID(), e.AccountID)
		}
	}
	require.True(t, sawAgency, "expected an agency leg on the payout")
}

// M2: the agency commission leg of a rent_collection resolves to the commission
// account and is stamped with the commission bucket.
func TestResolveRentCollection_StampsCommissionBucketOnAgencyLeg(t *testing.T) {
	tenantID := sharedDomain.NewID()
	by := sharedDomain.NewID()
	renterAcctID := sharedDomain.NewID()
	ownerAcctID := sharedDomain.NewID()

	commissionAcct, err := financialDomain.NewAgencyAccount(tenantID, by, "XOF")
	require.NoError(t, err)

	p := buildProjector()
	p.WithAccountRepositories(
		fakeOwnerRepoForPayout{},
		fakeRenterRepoForPayout{},
		fakeAgencyRepoForPayout{commission: commissionAcct},
	)

	ev := makeEvent(financialDomain.CategoryRentCollection, 500_000, "XOF")
	ev.CommissionAmount = sharedDomain.Money{Amount: 50_000, Currency: "XOF"}
	ev.Metadata = map[string]interface{}{
		"renter_account_id": renterAcctID.String(),
		"owner_account_id":  ownerAcctID.String(),
	}

	entries := p.deriveLedgerEntries(ev)
	ok := p.resolveAccountIDs(context.Background(), ev, entries)
	require.True(t, ok, "rent_collection accounts must resolve")

	var sawAgency bool
	for _, e := range entries {
		if e.AccountType == financialDomain.AccountTypeAgency {
			sawAgency = true
			require.NotNil(t, e.AgencyBucket, "agency leg must carry a bucket (M2)")
			assert.Equal(t, financialDomain.AgencyBucketCommission, *e.AgencyBucket)
			assert.Equal(t, commissionAcct.GetID(), e.AccountID, "commission leg hits the commission account")
		}
	}
	require.True(t, sawAgency, "expected an agency commission leg on rent_collection")
}

// An owner credit (e.g. an imported opening balance) posts as a manual adjustment:
// its legs land on the owner's and the agency's real accounts, and the projector
// leaves the balance to the posting service.
func TestResolveManualAdjustment_StampsOwnerAndAgencyAccounts(t *testing.T) {
	tenantID, by, ownerUserID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ownerAcct, err := financialDomain.NewOwnerAccount(ownerUserID, tenantID, by, "XOF", "percentage", 10, "Owner", "o@x.com", "")
	require.NoError(t, err)
	agencyAcct, err := financialDomain.NewAgencyAccount(tenantID, by, "XOF")
	require.NoError(t, err)

	p := buildProjector()
	p.WithAccountRepositories(fakeOwnerRepoForPayout{acct: ownerAcct}, fakeRenterRepoForPayout{}, fakeAgencyRepoForPayout{commission: agencyAcct})

	ev := makeEvent(financialDomain.CategoryManualAdjustment, 611_700, "XOF")
	ev.ClientID = ownerUserID
	ev.DebitAccount = string(financialDomain.AccountTypeOwner)
	ev.CreditAccount = "agency_cash"

	entries := p.deriveLedgerEntries(ev)
	require.NotEmpty(t, entries)
	assert.False(t, p.resolveAccountIDs(context.Background(), ev, entries), "the posting service keeps the balance")
	for _, e := range entries {
		switch e.AccountType {
		case financialDomain.AccountTypeOwner:
			assert.Equal(t, ownerAcct.GetID(), e.AccountID)
			assert.Equal(t, ownerAcct.Balance.Amount+balanceDelta(e), e.Balance.Amount, "the balance the posting leaves the owner at")
		case financialDomain.AccountTypeAgency:
			assert.Equal(t, agencyAcct.GetID(), e.AccountID)
		}
	}
}

func TestIsLockTimeout(t *testing.T) {
	assert.True(t, isLockTimeout(fmt.Errorf("project credit: %w", &pgconn.PgError{Code: "55P03"})))
	assert.False(t, isLockTimeout(fmt.Errorf("other: %w", &pgconn.PgError{Code: "23505"})))
	assert.False(t, isLockTimeout(errors.New("plain")))
}
