package services

// Unit tests (fakes) for LedgerService.PostRentCollectionSplit and its
// shared helper applyRentCollectionSplit — extracted from legs 5/6 of
// PostRentPaymentDoubleEntry so the invoice-first cash-basis path
// (InvoiceLedgerPoster, docs/proposals/agency/financial/invoice/
// 11-owner-agency-ledger-legs-decision.md) and the legacy schedule-driven
// path post byte-identical owner/agency accounting.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func TestLedgerService_PostRentCollectionSplit_CreditsOwnerAndAgency(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	ownerAcc := createOwnerAccountForLedger(t, ownerRepo) // 5.0% commission rate

	svc := buildLedgerService(t, db, renterRepo, ownerRepo, ledgerRepo, nil)
	svc.agencyAcctPgx = agencyRepo

	allocID := sharedDomain.NewID()
	result, err := svc.PostRentCollectionSplit(context.Background(), PostRentCollectionSplitRequest{
		OwnerAccountID:   ownerAcc.GetID(),
		OwnerAmount:      sharedDomain.NewMoneyFromMinorUnits(95_000, "XOF"),
		CommissionAmount: sharedDomain.NewMoneyFromMinorUnits(5_000, "XOF"),
		CommissionRate:   5.0,
		OwnerSourceType:  "owner_rent_collection",
		AgencySourceType: "agency_commission",
		SourceID:         &allocID,
		OccurredAt:       time.Now().UTC(),
	}, ownerAcc.GetTenantID(), sharedDomain.NewID())

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.OwnerEntry)
	require.NotNil(t, result.AgencyEntry)
	assert.Equal(t, int64(95_000), result.OwnerEntry.Amount.Amount)
	assert.Equal(t, int64(5_000), result.AgencyEntry.Amount.Amount)
	assert.Equal(t, "owner_rent_collection", result.OwnerEntry.SourceType)
	assert.Equal(t, "agency_commission", result.AgencyEntry.SourceType)
	require.NotNil(t, result.OwnerEntry.SourceID)
	assert.Equal(t, allocID, *result.OwnerEntry.SourceID)

	require.Len(t, ledgerRepo.entries, 2)

	updatedOwner, err := ownerRepo.GetByID(context.Background(), ownerAcc.GetID(), ownerAcc.GetTenantID())
	require.NoError(t, err)
	assert.Equal(t, int64(95_000), updatedOwner.Balance.Amount)
}

func TestLedgerService_PostRentCollectionSplit_ZeroCommission_NoAgencyEntry(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	ownerAcc := createOwnerAccountForLedger(t, ownerRepo)

	svc := buildLedgerService(t, db, renterRepo, ownerRepo, ledgerRepo, nil)
	svc.agencyAcctPgx = agencyRepo

	allocID := sharedDomain.NewID()
	result, err := svc.PostRentCollectionSplit(context.Background(), PostRentCollectionSplitRequest{
		OwnerAccountID:   ownerAcc.GetID(),
		OwnerAmount:      sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		CommissionAmount: sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
		CommissionRate:   0,
		OwnerSourceType:  "owner_rent_collection",
		AgencySourceType: "agency_commission",
		SourceID:         &allocID,
		OccurredAt:       time.Now().UTC(),
	}, ownerAcc.GetTenantID(), sharedDomain.NewID())

	require.NoError(t, err)
	require.NotNil(t, result.OwnerEntry)
	assert.Nil(t, result.AgencyEntry, "zero commission must not produce an agency entry")
	assert.Len(t, ledgerRepo.entries, 1)
}

func TestLedgerService_PostRentCollectionSplit_ClosedOwnerAccount_Errors(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	ownerAcc := createOwnerAccountForLedger(t, ownerRepo)
	closedAt := time.Now().UTC()
	ownerAcc.ClosedAt = &closedAt // IsClosed() checks ClosedAt directly, not Status

	svc := buildLedgerService(t, db, renterRepo, ownerRepo, ledgerRepo, nil)

	allocID := sharedDomain.NewID()
	_, err := svc.PostRentCollectionSplit(context.Background(), PostRentCollectionSplitRequest{
		OwnerAccountID:   ownerAcc.GetID(),
		OwnerAmount:      sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		CommissionAmount: sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
		SourceID:         &allocID,
		OccurredAt:       time.Now().UTC(),
	}, ownerAcc.GetTenantID(), sharedDomain.NewID())

	require.Error(t, err, "posting to a closed owner account must fail")
}

// ---------------------------------------------------------------------------
// Regression: KCRA production defect — owner_accounts.balance must ACCUMULATE
// across multiple rent_income legs posted for the same owner, not be
// overwritten by each new leg.
//
// Root cause (fixed): applyRentCollectionSplit used to read the owner
// account via ownerAccountRepo.GetByID. In production that method
// (OwnerAccountRepository.GetByID → getByIDSQLC) ALWAYS opens a brand-new
// database.RunInTenantTx transaction, regardless of any ambient tx already
// carried on ctx — so during a bulk invoice-first import that holds one
// whole-job transaction open across many PostRentCollectionSplit calls for
// the same owner, every call's GetByID read the balance as it stood BEFORE
// the job's transaction started, never seeing a prior call's own
// not-yet-committed UpdateCtx write. Each rent_income leg therefore computed
// ownerNewBalance = (stale/starting balance).Add(thisLeg) and OVERWROTE the
// account instead of accumulating — exactly what the frozenSnapshotOwner
// repo below reproduces.
//
// The fix (applyRentCollectionSplit, ledger_service_rent.go): read via
// ownerAcctPgx.GetByIDForUpdate (correctly enlists in ctx's ambient tx), and,
// after the leg is posted, persist the LEDGER-DERIVED recompute
// (ledgerPgx.RecomputeOwnerBalanceFromLedger — Σ every posted leg) rather
// than the in-memory incremental Add(). Because that authority is wired here
// as ownerAcctPgx (the live mock), while ownerAccountRepo is wired to the
// frozen-snapshot double, this test fails if applyRentCollectionSplit ever
// regresses to reading its balance authority through ownerAccountRepo.GetByID
// again.
type frozenSnapshotOwnerAccountRepo struct {
	*mockOwnerAccountRepo
	// frozen stores snapshots BY VALUE (not *OwnerAccount) so that every
	// GetByID call hands out a FRESH, independent copy — never the same
	// mutable pointer twice. A shared pointer would let a caller's
	// UpdateBalance on one call's result leak into the "frozen" state seen by
	// the next call, defeating the whole point of the double (each call must
	// see the same stale balance, exactly like a brand-new RunInTenantTx
	// transaction that always starts from the same pre-job committed row).
	frozen map[sharedDomain.ID]domain.OwnerAccount
}

// newFrozenSnapshotOwnerAccountRepo wraps live, taking an immediate snapshot
// (independent struct copy, not the live pointer) of every account it holds
// right now. GetByID always returns a FRESH copy of that frozen snapshot —
// simulating a read on a separate, already-committed transaction that can
// never observe a still-open ambient transaction's writes, however many of
// those happen (and however many times GetByID is called) after this
// snapshot was taken.
func newFrozenSnapshotOwnerAccountRepo(live *mockOwnerAccountRepo) *frozenSnapshotOwnerAccountRepo {
	frozen := make(map[sharedDomain.ID]domain.OwnerAccount, len(live.accounts))
	for id, acc := range live.accounts {
		frozen[id] = *acc // struct copy — Balance is a value type, so this freezes it
	}
	return &frozenSnapshotOwnerAccountRepo{mockOwnerAccountRepo: live, frozen: frozen}
}

func (m *frozenSnapshotOwnerAccountRepo) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	snap, ok := m.frozen[id]
	if !ok {
		return nil, sharedDomain.NewDomainError("not_found", "owner account not found (frozen snapshot)")
	}
	copyAcc := snap // fresh copy every call — see the frozen field's doc comment
	return &copyAcc, nil
}

func TestLedgerService_PostRentCollectionSplit_AccumulatesAcrossMultipleRentIncomeLegs(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	liveOwnerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	agencyRepo := newMockAgencyAccountRepo()

	ownerAcc := createOwnerAccountForLedger(t, liveOwnerRepo) // opens with Balance = 0 XOF
	staleOwnerRepo := newFrozenSnapshotOwnerAccountRepo(liveOwnerRepo)

	// ownerAccountRepo (domain-level, read-only in this path) is wired to the
	// FROZEN double; ownerAcctPgx (the balance authority) is wired to the live
	// mock, per the fixed applyRentCollectionSplit.
	svc := NewLedgerService(
		ledgerRepo,
		renterRepo,
		staleOwnerRepo,
		nil, // agencyAccountRepo — not needed for this path
		nil, // vendorAccountRepo
		&mockEventBus{},
		&mockLogger{},
		db,
	)
	svc.WithTxManager(fakeTxManager{}).
		WithRenterAccountPgxWriter(renterRepo).
		WithOwnerAccountPgxWriter(liveOwnerRepo).
		WithLedgerPgxWriter(ledgerRepo)
	svc.agencyAcctPgx = agencyRepo

	// Three rent_income legs for the SAME owner, posted in sequence — mirrors
	// the KCRA live trace (each installment's rent_income leg must ADD to the
	// running total, never overwrite it).
	legAmounts := []int64{405_000, 270_000, 180_000}
	var wantTotal int64
	for _, amt := range legAmounts {
		wantTotal += amt
		allocID := sharedDomain.NewID()
		_, err := svc.PostRentCollectionSplit(context.Background(), PostRentCollectionSplitRequest{
			OwnerAccountID:   ownerAcc.GetID(),
			OwnerAmount:      sharedDomain.NewMoneyFromMinorUnits(amt, "XOF"),
			CommissionAmount: sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
			OwnerSourceType:  "owner_rent_collection",
			SourceID:         &allocID,
			OccurredAt:       time.Now().UTC(),
		}, ownerAcc.GetTenantID(), sharedDomain.NewID())
		require.NoError(t, err)
	}

	updatedOwner, err := liveOwnerRepo.GetByID(context.Background(), ownerAcc.GetID(), ownerAcc.GetTenantID())
	require.NoError(t, err)
	assert.Equal(t, wantTotal, updatedOwner.Balance.Amount,
		"owner balance must be the SUM of every rent_income leg, not just the last one (the KCRA non-accumulation defect)")

	require.Len(t, ledgerRepo.entries, len(legAmounts), "one owner leg per rent collection (zero commission ⇒ no agency leg)")
}

// ---------------------------------------------------------------------------
// Regression: PostRentPaymentDoubleEntry (legacy 4-leg) after the legs-5/6
// refactor — must still produce the owner + agency legs it always did.
// ---------------------------------------------------------------------------
