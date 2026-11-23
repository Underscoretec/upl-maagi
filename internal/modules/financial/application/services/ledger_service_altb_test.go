package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// ---------------------------------------------------------------------------
// Helpers — reuse types already in the package (mockLedgerRepo from
// renter_account_settlement_test.go, mockLedgerInlineProjector and
// mockPayoutTransactionService from owner_account_service_test.go).
// ---------------------------------------------------------------------------

// setupLedgerServiceDB creates an in-memory SQLite DB with the minimal schema
// needed by the OutboxStore (same helper pattern as other test files).
func setupLedgerServiceDB(t *testing.T) *outboxtest.Fake {
	t.Helper()
	return outboxtest.NewFake()
}

// createRenterAccount builds a minimal open RenterAccount and registers it in
// the provided mock repo. Balance is initialised to 0 XOF so that Add/Subtract
// currency checks pass when the legacy path calculates a new balance.
func createRenterAccount(t *testing.T, repo *mockRenterAccountRepo) *domain.RenterAccount {
	t.Helper()
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	acc := &domain.RenterAccount{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		RenterID:      renterID,
		PropertyID:    sharedDomain.NewID(),
		OwnerID:       sharedDomain.NewID(),
		LeaseID:       sharedDomain.NewID(),
		Currency:      "XOF",
		Balance:       sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
	}
	repo.accounts[acc.GetID()] = acc
	return acc
}

// createOwnerAccount builds a minimal open OwnerAccount and registers it in
// the provided mock repo.
func createOwnerAccountForLedger(t *testing.T, repo *mockOwnerAccountRepo) *domain.OwnerAccount {
	t.Helper()
	acc, err := domain.NewOwnerAccount(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		"XOF",
		"percentage",
		5.0,
		"Test Owner", "owner@test.com", "+221700000000",
	)
	require.NoError(t, err)
	acc.ClearEvents()
	repo.accounts[acc.GetID()] = acc
	return acc
}

// buildLedgerService builds a LedgerService with mock repos and the optional
// Alt-B pipeline.
func buildLedgerService(
	t *testing.T,
	db *outboxtest.Fake,
	renterRepo *mockRenterAccountRepo,
	ownerRepo *mockOwnerAccountRepo,
	ledgerRepo *mockLedgerRepo,
	altB *struct {
		svc       PayoutTransactionCreator
		projector ledgerInlineProjector
	},
) *LedgerService {
	t.Helper()
	outboxStore := db
	svc := NewLedgerService(
		ledgerRepo,
		renterRepo,
		ownerRepo,
		nil, // agencyAccountRepo — not needed for these tests
		nil, // vendorAccountRepo
		&mockEventBus{},
		&mockLogger{},
		outboxStore,
	)
	svc.WithTxManager(fakeTxManager{}).
		WithRenterAccountPgxWriter(renterRepo).
		WithOwnerAccountPgxWriter(ownerRepo).
		WithLedgerPgxWriter(ledgerRepo)
	if altB != nil {
		svc.WithAltBPipeline(altB.svc, altB.projector)
	}
	return svc
}

// ---------------------------------------------------------------------------
// P4.5 — PostChargeToRenter
// ---------------------------------------------------------------------------

func TestLedgerService_PostChargeToRenter_NilPipeline_FailsLoud(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	acc := createRenterAccount(t, renterRepo)

	svc := buildLedgerService(t, db, renterRepo, ownerRepo, ledgerRepo, &struct {
		svc       PayoutTransactionCreator
		projector ledgerInlineProjector
	}{
		svc:       nil, // nil — setter is no-op
		projector: nil,
	})

	req := PostChargeToRenterRequest{
		AccountID:   acc.GetID(),
		Amount:      sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		Category:    "rent",
		Description: "Rent charge",
		OccurredAt:  time.Now().UTC(),
	}
	entry, err := svc.PostChargeToRenter(context.Background(), req, acc.GetTenantID(), sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, entry)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}

// ---------------------------------------------------------------------------
// P4.6 — PostPaymentToRenter
// ---------------------------------------------------------------------------

func TestLedgerService_PostPaymentToRenter_NilPipeline_FailsLoud(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	acc := createRenterAccount(t, renterRepo)
	acc.Balance = sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF")

	svc := buildLedgerService(t, db, renterRepo, ownerRepo, ledgerRepo, &struct {
		svc       PayoutTransactionCreator
		projector ledgerInlineProjector
	}{
		svc: nil, projector: nil,
	})

	req := PostPaymentToRenterRequest{
		AccountID:   acc.GetID(),
		Amount:      sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		Category:    "rent_collection",
		Description: "Rent payment",
		OccurredAt:  time.Now().UTC(),
	}
	entry, err := svc.PostPaymentToRenter(context.Background(), req, acc.GetTenantID(), sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, entry)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}

// ---------------------------------------------------------------------------
// P4.7 — PostRentPaymentDoubleEntry (centerpiece)
// ---------------------------------------------------------------------------

// NOTE: the FlagON "UsesTransactionService" / "CategoryIsRentCollection" mock
// unit tests were removed when postRentPaymentDoubleEntryAltB was flipped to pgx
// (Phase B): the Alt-B body now runs its unit-of-work on a real pgx pilot pool
// (database.RunInTenantTx) and calls the CreateTransactionOnTx / ProjectInlineOnTx
// twins, so it can no longer be exercised with a SQLite-backed mock pipeline and
// no pool. That path is now covered end-to-end by the integration test
// TestPostRentPaymentDoubleEntryAltB_* (integration_tests package) against the
// shared migrated testcontainer.

func TestLedgerService_PostRentPaymentDoubleEntry_NilPipeline_FailsLoud(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	renterAcc := createRenterAccount(t, renterRepo)
	renterAcc.Balance = sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF")
	ownerAcc := createOwnerAccountForLedger(t, ownerRepo)

	svc := buildLedgerService(t, db, renterRepo, ownerRepo, ledgerRepo, &struct {
		svc       PayoutTransactionCreator
		projector ledgerInlineProjector
	}{
		svc: nil, projector: nil,
	})

	req := PostRentPaymentDoubleEntryRequest{
		RenterAccountID: renterAcc.GetID(),
		OwnerAccountID:  ownerAcc.GetID(),
		PaymentAmount:   sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		CommissionRate:  5.0,
		OccurredAt:      time.Now().UTC(),
	}
	result, err := svc.PostRentPaymentDoubleEntry(context.Background(), req, renterAcc.GetTenantID(), sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}

// ---------------------------------------------------------------------------
// P4.8 — PostChargeToOwner
// ---------------------------------------------------------------------------

func TestLedgerService_PostChargeToOwner_NilPipeline_FailsLoud(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	ownerAcc := createOwnerAccountForLedger(t, ownerRepo)

	svc := buildLedgerService(t, db, renterRepo, ownerRepo, ledgerRepo, &struct {
		svc       PayoutTransactionCreator
		projector ledgerInlineProjector
	}{
		svc: nil, projector: nil,
	})

	entry, err := svc.PostChargeToOwner(context.Background(),
		ownerAcc.GetID(),
		sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"),
		"owner_advance_recoupment", "Test charge",
		nil, time.Now().UTC(),
		ownerAcc.GetTenantID(), sharedDomain.NewID(),
	)
	require.Error(t, err)
	require.Nil(t, entry)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}

// ---------------------------------------------------------------------------
// P4.9 — PostPaymentToOwner
// ---------------------------------------------------------------------------

func TestLedgerService_PostPaymentToOwner_NilPipeline_FailsLoud(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	ownerAcc := createOwnerAccountForLedger(t, ownerRepo)
	ownerAcc.Balance = sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF")

	svc := buildLedgerService(t, db, renterRepo, ownerRepo, ledgerRepo, &struct {
		svc       PayoutTransactionCreator
		projector ledgerInlineProjector
	}{
		svc: nil, projector: nil,
	})

	entry, err := svc.PostPaymentToOwner(context.Background(),
		ownerAcc.GetID(),
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		"Owner payout",
		time.Now().UTC(),
		ownerAcc.GetTenantID(), sharedDomain.NewID(),
	)
	require.Error(t, err)
	require.Nil(t, entry)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}

// ---------------------------------------------------------------------------
// categoryFromString helper
// ---------------------------------------------------------------------------

func TestCategoryFromString_KnownCategory(t *testing.T) {
	cat := categoryFromString("rent_collection", &mockLogger{})
	assert.Equal(t, domain.CategoryRentCollection, cat)
}

func TestCategoryFromString_UnknownCategory_DefaultsToManualAdjustment(t *testing.T) {
	cat := categoryFromString("some_unknown_value", &mockLogger{})
	assert.Equal(t, domain.CategoryManualAdjustment, cat)
}

// ---------------------------------------------------------------------------
// Helpers for the P4.7 category-capture test
// ---------------------------------------------------------------------------

// capturingTransactionSvc implements PayoutTransactionCreator and captures the
// last CreateTransactionRequest for assertion in tests.
type capturingTransactionSvc struct {
	lastReq CreateTransactionRequest
	called  int
}

func (c *capturingTransactionSvc) CreateTransactionInTx(
	_ context.Context,
	_ *outboxtest.Fake,
	req CreateTransactionRequest,
	_ sharedDomain.ID,
	_ sharedDomain.ID,
) (*domain.Transaction, error) {
	c.called++
	c.lastReq = req
	tx := &domain.Transaction{}
	tx.AggregateRoot.ID = sharedDomain.NewID()
	return tx, nil
}
