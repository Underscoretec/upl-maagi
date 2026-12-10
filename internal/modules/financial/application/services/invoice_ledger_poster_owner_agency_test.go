package services

// Unit tests (fakes) for the owner + agency cash-basis legs added to
// InvoiceLedgerPoster.PostPaymentForAllocation — docs/proposals/agency/
// financial/invoice/11-owner-agency-ledger-legs-decision.md, Option A.
//
// These tests exercise postOwnerAgencyLegsForAllocation directly (white-box,
// same package) so idempotency/skip/resolution-failure behavior can be
// asserted without a real Postgres instance. Integration coverage (real
// commission math against a migrated schema, double-entry-sums-to-zero) lives
// in internal/modules/financial/integration_tests/invoice_ledger_posting_owner_agency_test.go.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// mockAgencyAccountRepo is defined in owner_account_service_test.go (same
// package) and reused here — see newMockAgencyAccountRepo().

// --- fixtures ----------------------------------------------------------

// buildInvoiceLedgerPosterForUnitTest wires an InvoiceLedgerPoster backed by a
// real LedgerService over in-memory fakes (no Postgres). `invoices` is nil —
// postOwnerAgencyLegsForAllocation and PostPaymentForAllocation never touch
// it (only PostCharge does, and these tests don't call PostCharge).
func buildInvoiceLedgerPosterForUnitTest(
	t *testing.T,
	renterRepo *mockRenterAccountRepo,
	ownerRepo *mockOwnerAccountRepo,
	agencyRepo *mockAgencyAccountRepo,
	ledgerRepo *mockLedgerRepo,
	enabled func() bool,
) *InvoiceLedgerPoster {
	t.Helper()
	db := setupLedgerServiceDB(t)
	outboxStore := db

	var agencyIface domain.AgencyAccountRepository
	if agencyRepo != nil {
		agencyIface = agencyRepo
	}

	ledgerSvc := NewLedgerService(
		ledgerRepo, renterRepo, ownerRepo, agencyIface, nil,
		&mockEventBus{}, &mockLogger{}, outboxStore,
	)
	ledgerSvc.WithTxManager(fakeTxManager{}).
		WithOwnerAccountPgxWriter(ownerRepo).
		WithRenterAccountPgxWriter(renterRepo).
		WithLedgerPgxWriter(ledgerRepo)
	if agencyRepo != nil {
		ledgerSvc.WithAgencyAccountPgxWriter(agencyRepo)
	}

	return NewInvoiceLedgerPoster(nil, renterRepo, ownerRepo, ledgerRepo, ledgerSvc, enabled, &mockLogger{})
}

// seedRentOnlyInvoice builds an in-memory (unpersisted) rent-only invoice
// linked to leaseID, with a single plain "Rent" line item (no Kind/Category —
// matching how the go-forward CreateInvoiceRequest path actually builds
// items, see invoice_service.go's assembleInvoice).
func seedRentOnlyInvoice(t *testing.T, tenantID, leaseID, propertyID, by sharedDomain.ID) *domain.Invoice {
	t.Helper()
	inv := domain.NewInvoice(sharedDomain.NewID(), tenantID, by, "Test Renter", "Loyer",
		time.Now().UTC().Add(720*time.Hour), "XOF", domain.InvoiceTypeRental)
	inv.LeaseID = &leaseID
	inv.PropertyID = &propertyID
	require.NoError(t, inv.AddItem("Rent", 1, sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), 0))
	return inv
}

// seedMixedInvoice builds a rental invoice carrying a 100k rent line AND a 200k
// deposit line (LineKind, as the composition engine would set it), so the
// owner/agency legs apply to its rent portion only (IF-4-rem).
func seedMixedInvoice(t *testing.T, tenantID, leaseID, propertyID, by sharedDomain.ID) *domain.Invoice {
	t.Helper()
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, by)
	inv.Items = append(inv.Items, domain.InvoiceItem{
		BaseEntity:  sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, by),
		InvoiceID:   inv.ID,
		Description: "Security deposit",
		Quantity:    1,
		Kind:        domain.LineKindDeposit,
		UnitPrice:   sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
		TotalPrice:  sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
	})
	return inv
}

// seedDepositOnlyInvoice builds a rental invoice with ONLY a deposit line (no
// rent) — it has no rent portion, so the owner/agency legs must be skipped.
func seedDepositOnlyInvoice(t *testing.T, tenantID, leaseID, propertyID, by sharedDomain.ID) *domain.Invoice {
	t.Helper()
	inv := domain.NewInvoice(sharedDomain.NewID(), tenantID, by, "Test Renter", "Caution",
		time.Now().UTC().Add(720*time.Hour), "XOF", domain.InvoiceTypeRental)
	inv.LeaseID = &leaseID
	inv.PropertyID = &propertyID
	inv.Items = append(inv.Items, domain.InvoiceItem{
		BaseEntity:  sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, by),
		InvoiceID:   inv.ID,
		Description: "Security deposit",
		Quantity:    1,
		Kind:        domain.LineKindDeposit,
		UnitPrice:   sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
		TotalPrice:  sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
	})
	return inv
}

// seedOwnerAccountWithRate registers an OwnerAccount for ownerID at the given
// commission rate (a raw percentage, e.g. 8.0 == 8%, matching
// OwnerAccount.CommissionRate / ledger_service.go's `rate/100` convention).
func seedOwnerAccountWithRate(t *testing.T, repo *mockOwnerAccountRepo, tenantID, ownerID, by sharedDomain.ID, rate float64) *domain.OwnerAccount {
	t.Helper()
	acc, err := domain.NewOwnerAccount(ownerID, tenantID, by, "XOF", "percentage", rate, "Owner", "owner@test.local", "+221000000")
	require.NoError(t, err)
	acc.ClearEvents()
	repo.accounts[acc.GetID()] = acc
	return acc
}

// seedRenterAccountForInvoice registers a RenterAccount (via Create, so both
// the by-ID and by-lease indexes are populated) linking leaseID -> ownerID.
func seedRenterAccountForInvoice(t *testing.T, repo *mockRenterAccountRepo, tenantID, leaseID, propertyID, ownerID, by sharedDomain.ID) *domain.RenterAccount {
	t.Helper()
	acc, err := domain.NewRenterAccount(
		sharedDomain.NewID(), leaseID, propertyID, ownerID, tenantID, by,
		nil, sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), "XOF",
		"Test Renter", "renter@test.local", "+221001",
	)
	require.NoError(t, err)
	require.NoError(t, repo.Create(context.Background(), acc))
	return acc
}

// ---------------------------------------------------------------------------
// 1. Full payment — owner + agency credited, commission math exact
// ---------------------------------------------------------------------------

func TestPostOwnerAgencyLegs_FullPayment_CreditsOwnerAndAgency(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	ownerAcc := seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, ledgerRepo.entries, 2, "owner + agency entries must be posted")

	var ownerEntry, agencyEntry *domain.LedgerEntry
	for _, e := range ledgerRepo.entries {
		switch e.AccountType {
		case domain.AccountTypeOwner:
			ownerEntry = e
		case domain.AccountTypeAgency:
			agencyEntry = e
		}
	}
	require.NotNil(t, ownerEntry, "owner entry must exist")
	require.NotNil(t, agencyEntry, "agency entry must exist")

	assert.Equal(t, int64(8_000), agencyEntry.Amount.Amount, "commission = 8%% of 100_000 = 8_000")
	assert.Equal(t, int64(92_000), ownerEntry.Amount.Amount, "owner credit = 100_000 - 8_000 = 92_000")
	assert.Equal(t, int64(92_000), ownerAcc.Balance.Amount+ownerEntry.Amount.Amount-ownerAcc.Balance.Amount, "sanity: owner entry amount unchanged")

	updatedOwner, err := ownerRepo.GetByID(context.Background(), ownerAcc.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(92_000), updatedOwner.Balance.Amount, "owner account balance must reflect the credit")

	// Double-entry integrity for the collection: renter debit + owner credit +
	// agency credit sum to zero (renter leg is posted separately by
	// PostPaymentForAllocation; here we just check owner+commission == the
	// full rent portion, i.e. no money was created or destroyed by the split).
	assert.Equal(t, alloc.Amount.Amount, ownerEntry.Amount.Amount+agencyEntry.Amount.Amount,
		"owner + agency amounts must reconstitute the full allocation amount")

	exists, err := ledgerRepo.ExistsBySource(context.Background(), sourceTypeOwnerRentCollection, alloc.ID, tenantID)
	require.NoError(t, err)
	assert.True(t, exists)
	exists, err = ledgerRepo.ExistsBySource(context.Background(), sourceTypeAgencyCommission, alloc.ID, tenantID)
	require.NoError(t, err)
	assert.True(t, exists)
}

// ---------------------------------------------------------------------------
// 2. Partial payment — legs proportional to the allocation amount
// ---------------------------------------------------------------------------

func TestPostOwnerAgencyLegs_PartialPayment_ProportionalToAllocation(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 10.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })

	// Partial: only 40_000 of the 100_000 invoice collected.
	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(40_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, ledgerRepo.entries, 2)
	var ownerEntry, agencyEntry *domain.LedgerEntry
	for _, e := range ledgerRepo.entries {
		if e.AccountType == domain.AccountTypeOwner {
			ownerEntry = e
		}
		if e.AccountType == domain.AccountTypeAgency {
			agencyEntry = e
		}
	}
	require.NotNil(t, ownerEntry)
	require.NotNil(t, agencyEntry)
	assert.Equal(t, int64(4_000), agencyEntry.Amount.Amount, "commission = 10%% of 40_000 = 4_000")
	assert.Equal(t, int64(36_000), ownerEntry.Amount.Amount, "owner credit = 40_000 - 4_000 = 36_000")
}

// ---------------------------------------------------------------------------
// 3. CommissionRate == 0 — owner gets full amount, no agency leg
// ---------------------------------------------------------------------------

func TestPostOwnerAgencyLegs_ZeroCommissionRate_OwnerGetsFullAmountNoAgencyLeg(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	// No agency repo at all — must still succeed (commission is 0, so the
	// agency branch is never entered).
	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, nil, ledgerRepo, func() bool { return true })

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, ledgerRepo.entries, 1, "only the owner entry — no agency leg when commission is 0")
	assert.Equal(t, domain.AccountTypeOwner, ledgerRepo.entries[0].AccountType)
	assert.Equal(t, int64(100_000), ledgerRepo.entries[0].Amount.Amount, "owner gets the full amount when commission rate is 0")
}

// ---------------------------------------------------------------------------
// 4. Mixed invoice (rent + deposit) — owner/agency legs post on the RENT
//    portion only (IF-4-rem); the deposit is a held liability.
// ---------------------------------------------------------------------------

func TestPostOwnerAgencyLegs_MixedInvoice_PostsOnRentPortionOnly(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedMixedInvoice(t, tenantID, leaseID, propertyID, actorID) // rent 100k + deposit 200k = 300k

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })

	// Pay the full 300k. Rent portion = 300k × 100k/300k = 100k; the 200k
	// deposit portion gets no owner/agency leg.
	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, ledgerRepo.entries, 2, "owner + agency legs on the rent portion")
	var ownerEntry, agencyEntry *domain.LedgerEntry
	for _, e := range ledgerRepo.entries {
		switch e.AccountType {
		case domain.AccountTypeOwner:
			ownerEntry = e
		case domain.AccountTypeAgency:
			agencyEntry = e
		}
	}
	require.NotNil(t, ownerEntry)
	require.NotNil(t, agencyEntry)
	assert.Equal(t, int64(8_000), agencyEntry.Amount.Amount, "commission = 8%% of the 100k rent portion")
	assert.Equal(t, int64(92_000), ownerEntry.Amount.Amount, "owner credit = 100k rent portion - 8k commission")
	assert.Equal(t, int64(100_000), ownerEntry.Amount.Amount+agencyEntry.Amount.Amount,
		"owner + agency reconstitute the rent portion only (deposit excluded)")
}

// A partial payment covers the rent before the agency's charges: rent 450k +
// charges 45k, the renter pays 450k, and the owner/agency legs get the full
// 450k rent (commission on it); the charges stay open.
func TestPostOwnerAgencyLegs_PartialPayment_CoversRentFirst(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	renterRepo, ownerRepo, agencyRepo, ledgerRepo := newMockRenterAccountRepo(), newMockOwnerAccountRepo(), newMockAgencyAccountRepo(), newMockLedgerRepo()
	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 10.0)

	inv := domain.NewInvoice(sharedDomain.NewID(), tenantID, actorID, "Test Renter", "Loyer",
		time.Now().UTC().Add(720*time.Hour), "XOF", domain.InvoiceTypeRental)
	inv.LeaseID, inv.PropertyID = &leaseID, &propertyID
	for _, line := range []struct {
		kind   domain.LineKind
		amount int64
	}{{domain.LineKindRent, 450_000}, {domain.LineKindFee, 45_000}} {
		inv.Items = append(inv.Items, domain.InvoiceItem{
			BaseEntity: sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, actorID),
			InvoiceID:  inv.ID, Quantity: 1, Kind: line.kind,
			UnitPrice:  sharedDomain.NewMoneyFromMinorUnits(line.amount, "XOF"),
			TotalPrice: sharedDomain.NewMoneyFromMinorUnits(line.amount, "XOF"),
		})
	}
	// As after settlement: the invoice's paid amount includes the allocation.
	inv.PaidAmount = sharedDomain.NewMoneyFromMinorUnits(450_000, "XOF")

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(450_000, "XOF"), time.Now().UTC())
	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	var owner, agency int64
	for _, e := range ledgerRepo.entries {
		switch e.AccountType {
		case domain.AccountTypeOwner:
			owner += e.Amount.Amount
		case domain.AccountTypeAgency:
			agency += e.Amount.Amount
		}
	}
	assert.Equal(t, int64(45_000), agency, "commission = 10%% of the full 450k rent")
	assert.Equal(t, int64(405_000), owner, "owner credit = 450k rent - 45k commission")

	// The charges paid later carry no commission and reach no owner.
	ledgerRepo.entries = nil
	inv.PaidAmount = sharedDomain.NewMoneyFromMinorUnits(495_000, "XOF")
	charges := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(45_000, "XOF"), time.Now().UTC())
	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, charges)
	assert.Empty(t, ledgerRepo.entries, "a payment of the charges only has no rent portion")
}

// ---------------------------------------------------------------------------
// 4b. Deposit-only invoice — no rent portion, owner/agency legs skipped.
// ---------------------------------------------------------------------------

func TestPostOwnerAgencyLegs_DepositOnlyInvoice_SkipsLegs(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedDepositOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	assert.Empty(t, ledgerRepo.entries, "deposit-only invoice has no rent portion → no owner/agency legs")
}

// ---------------------------------------------------------------------------
// 4c. Opening-balance invoice — owner-side deferred (P4), legs skipped even
//     though the line is rent-kind.
// ---------------------------------------------------------------------------

func TestPostOwnerAgencyLegs_OpeningBalanceInvoice_SkipsLegs(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)
	inv.BillingRole = domain.BillingRoleOpeningBalance // carried-forward arrears

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	assert.Empty(t, ledgerRepo.entries, "opening-balance arrears are owner-side deferred → no owner/agency legs")
}

// ---------------------------------------------------------------------------
// 5. Idempotent replay — calling twice never double-posts
// ---------------------------------------------------------------------------

func TestPostOwnerAgencyLegs_Idempotent_SecondCallIsNoOp(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)
	require.Len(t, ledgerRepo.entries, 2)

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)
	assert.Len(t, ledgerRepo.entries, 2, "re-posting the same allocation must not double-post")
}

// ---------------------------------------------------------------------------
// 6. Owner account cannot be resolved — non-fatal skip
// ---------------------------------------------------------------------------

func TestPostOwnerAgencyLegs_OwnerAccountNotFound_NonFatalSkip(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo() // no owner account registered
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	require.NotPanics(t, func() {
		poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)
	})
	assert.Empty(t, ledgerRepo.entries, "unresolved owner account must skip without posting")
}

// ---------------------------------------------------------------------------
// 7. End-to-end via the public API: renter + owner + agency legs all post
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 8. Flag OFF — dormant for renter AND owner/agency legs
// ---------------------------------------------------------------------------

func TestPostPaymentForAllocation_FlagOff_NoPostingAtAll(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return false })

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	require.NoError(t, poster.PostPaymentForAllocation(context.Background(), tenantID, actorID, inv, alloc))
	assert.Empty(t, ledgerRepo.entries, "flag OFF must be fully dormant")
}

// B-collect-2 (2b): the non-rent portions of a settlement are recognised —
// deposit → deposit_liability, fee/penalty → agency commission_revenue — so the
// recognised portions sum to the full allocation (trust identity).
func TestPostItemTypeRecognition_DepositAndFeeLegs(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	// Seed the two target agency accounts the recognition legs credit.
	comm, _ := domain.NewAgencyAccount(tenantID, actorID, "XOF")
	comm.ClearEvents()
	agencyRepo.accounts[domain.AgencyAccountKindCommissionRevenue] = comm
	dep, _ := domain.NewDepositLiabilityAgencyAccount(tenantID, actorID, "XOF")
	dep.ClearEvents()
	agencyRepo.accounts[domain.AgencyAccountKindDepositLiability] = dep

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	// Invoice: rent 100k + deposit 50k + fee 50k = 200k.
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID) // rent 100k
	inv.Items = append(inv.Items,
		domain.InvoiceItem{BaseEntity: sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, actorID), InvoiceID: inv.ID, Description: "Deposit", Quantity: 1, Kind: domain.LineKindDeposit, UnitPrice: sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"), TotalPrice: sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF")},
		domain.InvoiceItem{BaseEntity: sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, actorID), InvoiceID: inv.ID, Description: "Fee", Quantity: 1, Kind: domain.LineKindFee, UnitPrice: sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"), TotalPrice: sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF")},
	)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"), time.Now().UTC())

	poster.postItemTypeRecognitionForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	var depositEntry, feeEntry *domain.LedgerEntry
	for _, e := range ledgerRepo.entries {
		switch e.Category {
		case "deposit_held":
			depositEntry = e
		case "fee_revenue":
			feeEntry = e
		}
	}
	require.NotNil(t, depositEntry, "deposit portion must be recognised to deposit_liability")
	require.NotNil(t, feeEntry, "fee/remainder must be recognised to agency revenue")
	// M2: both legs route to the single canonical agency account; the bucket, not
	// the account row, distinguishes deposit custody from agency revenue.
	assert.Equal(t, comm.GetID(), depositEntry.AccountID, "deposit leg routes to the single canonical agency account")
	require.NotNil(t, depositEntry.AgencyBucket, "deposit leg must carry a bucket (M2)")
	assert.Equal(t, domain.AgencyBucketDepositLiability, *depositEntry.AgencyBucket, "deposit tagged deposit_liability bucket")
	assert.Equal(t, int64(50_000), depositEntry.Amount.Amount, "200k × 50k/200k rent-less deposit share")
	assert.Equal(t, comm.GetID(), feeEntry.AccountID, "fee leg routes to the single canonical agency account")
	require.NotNil(t, feeEntry.AgencyBucket, "fee leg must carry a bucket (M2)")
	assert.Equal(t, domain.AgencyBucketCommission, *feeEntry.AgencyBucket, "fee tagged commission bucket")
	assert.Equal(t, int64(50_000), feeEntry.Amount.Amount, "remainder = 200k − rent 100k − deposit 50k")
}

// ---------------------------------------------------------------------------
// Advance recovery runs on the owner's share once it is credited
// ---------------------------------------------------------------------------

type recordingAdvanceRecoverer struct {
	calls []struct {
		owner    sharedDomain.ID
		credited sharedDomain.Money
		source   sharedDomain.ID
	}
}

func (r *recordingAdvanceRecoverer) RecoverFromCollection(_ context.Context, ownerID sharedDomain.ID, credited sharedDomain.Money, sourceID sharedDomain.ID, _ time.Time, _, _ sharedDomain.ID) (sharedDomain.Money, error) {
	r.calls = append(r.calls, struct {
		owner    sharedDomain.ID
		credited sharedDomain.Money
		source   sharedDomain.ID
	}{ownerID, credited, sourceID})
	return sharedDomain.NewMoneyFromMinorUnits(0, credited.Currency), nil
}

func TestPostOwnerAgencyLegs_RecoversAdvancesFromTheOwnerShare(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	renterRepo, ownerRepo, agencyRepo, ledgerRepo := newMockRenterAccountRepo(), newMockOwnerAccountRepo(), newMockAgencyAccountRepo(), newMockLedgerRepo()
	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 10.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	rec := &recordingAdvanceRecoverer{}
	poster.SetAdvanceRecoverer(rec)

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(850_000, "XOF"), time.Now().UTC())
	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, rec.calls, 1, "recovery runs once the owner's share is credited")
	assert.Equal(t, ownerID, rec.calls[0].owner)
	assert.Equal(t, int64(765_000), rec.calls[0].credited.Amount, "on the share after commission")
	assert.Equal(t, alloc.ID, rec.calls[0].source, "keyed on the allocation, so a redelivery recovers once")

	// Already posted (redelivery): no split, no recovery call.
	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)
	assert.Len(t, rec.calls, 1)
}
