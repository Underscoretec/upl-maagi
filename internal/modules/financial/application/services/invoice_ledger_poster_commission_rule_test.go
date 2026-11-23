package services

// Unit tests for the commission-resolver seam added to
// InvoiceLedgerPoster.postOwnerAgencyLegsForAllocation (commission-resolution.md
// §14, authored-first shim): an authored commission_rules row overrides the
// legacy engagement/owner-account rate and brings fixed amounts online, while a
// wired-but-empty resolver preserves the legacy path exactly.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// agencyLegAmount returns the agency (commission) and owner leg amounts posted.
func agencyAndOwnerLegs(t *testing.T, ledgerRepo *mockLedgerRepo) (agency, owner *domain.LedgerEntry) {
	t.Helper()
	for _, e := range ledgerRepo.entries {
		switch e.AccountType {
		case domain.AccountTypeAgency:
			agency = e
		case domain.AccountTypeOwner:
			owner = e
		}
	}
	return agency, owner
}

func postWithResolver(t *testing.T, resolver *CommissionResolver, engRate *float64) (*mockLedgerRepo, sharedDomain.ID) {
	t.Helper()
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	poster.SetEngagementReader(&engagementRateStub{rate: engRate})
	if resolver != nil {
		poster.SetCommissionResolver(resolver)
	}

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())
	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)
	return ledgerRepo, leaseID
}

// An authored lease-scope percentage rule (15%) overrides both the engagement
// rate (10%) and the owner-account rate (8%).
func TestPostOwnerAgencyLegs_AuthoredPercentRuleOverridesLegacy(t *testing.T) {
	// The authored rule must bind to the invoice's actual lease, so seed the lease
	// first and author the rule against it. The fake reader returns the rule by
	// kind; the resolver's chain.Matches enforces the lease-scope id.
	resolverFor := func(ruleMaker func(leaseID sharedDomain.ID) *domain.CommissionRule) (*mockLedgerRepo, sharedDomain.ID) {
		tenantID, lease, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
		renterRepo := newMockRenterAccountRepo()
		ownerRepo := newMockOwnerAccountRepo()
		agencyRepo := newMockAgencyAccountRepo()
		ledgerRepo := newMockLedgerRepo()
		seedRenterAccountForInvoice(t, renterRepo, tenantID, lease, propertyID, ownerID, actorID)
		seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
		inv := seedRentOnlyInvoice(t, tenantID, lease, propertyID, actorID)
		poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
		poster.SetEngagementReader(&engagementRateStub{rate: floatPtr(10.0)})
		poster.SetCommissionResolver(NewCommissionResolver(fakeCommissionRuleReader{rules: []*domain.CommissionRule{ruleMaker(lease)}}))
		alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
			sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())
		poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)
		return ledgerRepo, lease
	}

	ledgerRepo, _ := resolverFor(func(lease sharedDomain.ID) *domain.CommissionRule {
		return rule(domain.CommissionScopeLease, pid(lease), 1500) // 15%
	})
	require.Len(t, ledgerRepo.entries, 2)
	agency, owner := agencyAndOwnerLegs(t, ledgerRepo)
	require.NotNil(t, agency)
	require.NotNil(t, owner)
	assert.Equal(t, int64(15_000), agency.Amount.Amount, "authored lease rule 15%% wins over engagement 10%% / owner 8%%")
	assert.Equal(t, int64(85_000), owner.Amount.Amount, "owner credit = 100_000 - 15_000")
}

// An authored lease-scope FIXED rule recognises its full amount when the rent is
// fully recovered (prorate-capped) — fixed support at posting time (G2).
func TestPostOwnerAgencyLegs_AuthoredFixedRuleAtPosting(t *testing.T) {
	tenantID, lease, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	seedRenterAccountForInvoice(t, renterRepo, tenantID, lease, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedRentOnlyInvoice(t, tenantID, lease, propertyID, actorID)

	fixed := &domain.CommissionRule{
		Scope: domain.CommissionScopeLease, ScopeID: pid(lease), Kind: domain.CommissionKindManagement,
		CalcType: domain.CommissionCalcFixed, Amount: &sharedDomain.Money{Amount: 12_000, Currency: "XOF"},
	}
	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	poster.SetEngagementReader(&engagementRateStub{rate: floatPtr(10.0)})
	poster.SetCommissionResolver(NewCommissionResolver(fakeCommissionRuleReader{rules: []*domain.CommissionRule{fixed}}))

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())
	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, ledgerRepo.entries, 2)
	agency, owner := agencyAndOwnerLegs(t, ledgerRepo)
	require.NotNil(t, agency)
	require.NotNil(t, owner)
	assert.Equal(t, int64(12_000), agency.Amount.Amount, "fixed rule recognises its full amount at full recovery")
	assert.Equal(t, int64(88_000), owner.Amount.Amount, "owner credit = 100_000 - 12_000 fixed commission")
}

// A wired-but-empty resolver (no authored rule for the lease) preserves the
// legacy engagement path exactly — the strangler behaviour-preservation guarantee.
func TestPostOwnerAgencyLegs_ResolverWiredNoRule_LegacyUnchanged(t *testing.T) {
	ledgerRepo, _ := postWithResolver(t,
		NewCommissionResolver(fakeCommissionRuleReader{rules: nil}), // wired, but no rules authored
		floatPtr(10.0))
	require.Len(t, ledgerRepo.entries, 2)
	agency, _ := agencyAndOwnerLegs(t, ledgerRepo)
	require.NotNil(t, agency)
	assert.Equal(t, int64(10_000), agency.Amount.Amount, "no authored rule → legacy engagement 10%% unchanged")
}
