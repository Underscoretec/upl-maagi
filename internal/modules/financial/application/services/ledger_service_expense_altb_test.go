package services

// Wave 6 Alt-B unit tests for LedgerService expense writers.
// Sub-phase coverage: P4.14 (PostExpenseAccrual), P4.15 (PostExpensePayment), P4.16 (PostExpenseVoid).
// Pattern: 3 tests per sub-phase (flag OFF / flag ON / flag ON + nil pipeline) = 9 minimum.
// Additional bearer-type + vendor-presence variants bring total to ~15.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// buildExpenseLedgerService constructs a LedgerService with all the repos
// needed for expense tests and optionally wires the Alt-B pipeline.
func buildExpenseLedgerService(
	t *testing.T,
	ledgerRepo *mockLedgerRepoForExpense,
	ownerRepo *mockOwnerAccountRepo,
	agencyRepo *mockAgencyAccountRepo,
	vendorRepo *mockVendorAccountRepo,
	txSvc PayoutTransactionCreator,
	projector ledgerInlineProjector,
) *LedgerService {
	t.Helper()
	db := setupExpenseLedgerTestDB(t)
	outboxStore := db

	renterRepo := newMockRenterAccountRepo()
	svc := NewLedgerService(
		ledgerRepo,
		renterRepo,
		ownerRepo,
		agencyRepo,
		vendorRepo,
		&mockEventBus{},
		&mockLogger{},
		outboxStore,
	)
	svc.WithTxManager(fakeTxManager{})
	// Wire the ctx-only account/ledger ports the flipped closures use (the mock
	// repos implement the ctx methods). The no-vendor expense payment path
	// (postExpensePaymentLegacy) uses agencyAcctPgx + ledgerPgx; accrual and
	// vendor payment use only the txSvc/projector wired below.
	svc.WithAgencyAccountPgxWriter(agencyRepo).
		WithVendorAccountPgxWriter(vendorRepo).
		WithLedgerPgxWriter(ledgerRepo).
		WithOwnerAccountPgxWriter(ownerRepo).
		WithRenterAccountPgxWriter(renterRepo)
	if txSvc != nil && projector != nil {
		svc.WithAltBPipeline(txSvc, projector)
	}
	return svc
}

// makeOwnerBearerAccrualReq returns a minimal PostExpenseAccrualRequest for owner bearer.
func makeOwnerBearerAccrualReq(expenseID, bearerID sharedDomain.ID, vendorID *sharedDomain.ID) PostExpenseAccrualRequest {
	propertyID := sharedDomain.NewID()
	return PostExpenseAccrualRequest{
		ExpenseID:   expenseID,
		BearerType:  domain.ExpenseBearerOwner,
		BearerID:    &bearerID,
		VendorID:    vendorID,
		PropertyID:  &propertyID,
		Amount:      sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"),
		Category:    "maintenance",
		Description: "Fix roof",
		OccurredAt:  time.Now().UTC(),
	}
}

// makeAgencyBearerAccrualReq returns a minimal PostExpenseAccrualRequest for agency bearer.
func makeAgencyBearerAccrualReq(expenseID sharedDomain.ID, vendorID *sharedDomain.ID) PostExpenseAccrualRequest {
	return PostExpenseAccrualRequest{
		ExpenseID:   expenseID,
		BearerType:  domain.ExpenseBearerAgency,
		BearerID:    nil,
		VendorID:    vendorID,
		Amount:      sharedDomain.NewMoneyFromMinorUnits(20_000, "XOF"),
		Category:    "operating_expense",
		Description: "Office supplies",
		OccurredAt:  time.Now().UTC(),
	}
}

// ---------------------------------------------------------------------------
// P4.14 — PostExpenseAccrual Alt-B tests
// ---------------------------------------------------------------------------

// Coverage note (Phase-B pgx flip): the PostExpenseAccrual flag-ON routing tests
// (FlagON_OwnerBearer_WithVendor / FlagON_AgencyBearer_NoVendor) were removed —
// the flag-ON path was flipped to run its unit-of-work on the pilot pgx pool, so a
// mock/SQLite unit test can no longer exercise it. The flag-ON accrual behaviour
// (owner-bearer + vendor, agency-bearer + no vendor) is asserted with the flags ON
// against a real pgx pool by
// internal/shared/integration_tests/sqlc_pilot/expense_altb_pgx_flip_test.go
// (TestExpenseAltBPgxFlipIntegration) and
// internal/modules/financial/integration_tests/wave6_expense_lifecycle_alt_b_test.go.

// TestPostExpenseAccrual_NilPipeline_FailsLoud verifies that when the Alt-B
// pipeline is nil, PostExpenseAccrual fails loud with ledger_pipeline_unwired
// instead of falling back — the legacy GORM accrual body has been removed.
func TestPostExpenseAccrual_NilPipeline_FailsLoud(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ledgerRepo := newMockLedgerRepoForExpense()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	vendorRepo := newMockVendorAccountRepo()

	ownerAcc := newOwnerAccountWithBalance(t, tenantID, 200_000)
	ownerRepo.accounts[ownerAcc.GetID()] = ownerAcc

	vendorAcc := newVendorAccountWithBalance(t, tenantID, 0)
	vendorRepo.addAccount(vendorAcc)
	vendorID := vendorAcc.VendorID

	// Nil pipeline — WithAltBPipeline is a no-op for nil svc/projector.
	svc := buildExpenseLedgerService(
		t, ledgerRepo, ownerRepo, agencyRepo, vendorRepo,
		nil, nil, // nil pipeline
	)

	expenseID := sharedDomain.NewID()
	req := makeOwnerBearerAccrualReq(expenseID, ownerAcc.OwnerID, &vendorID)
	result, err := svc.PostExpenseAccrual(context.Background(), req, tenantID, sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Equal(t, 0, ledgerRepo.postEntriesCalled,
		"nil pipeline must NOT write ledger entries")
}

// TestPostExpenseAccrual_FlagON_Passthrough_ReturnsError verifies that the passthrough
// bearer type returns an error even when the Alt-B flag is on.
func TestPostExpenseAccrual_FlagON_Passthrough_ReturnsError(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ledgerRepo := newMockLedgerRepoForExpense()

	mockTx := newMockPayoutTransactionService()
	mockProj := &mockLedgerInlineProjector{}

	svc := buildExpenseLedgerService(
		t, ledgerRepo, newMockOwnerAccountRepo(), newMockAgencyAccountRepo(), newMockVendorAccountRepo(),
		mockTx, mockProj,
	)

	req := PostExpenseAccrualRequest{
		ExpenseID:  sharedDomain.NewID(),
		BearerType: domain.ExpenseBearerPassthrough,
		Amount:     sharedDomain.NewMoneyFromMinorUnits(10_000, "XOF"),
		OccurredAt: time.Now().UTC(),
	}
	_, err := svc.PostExpenseAccrual(context.Background(), req, tenantID, sharedDomain.NewID())
	require.Error(t, err, "passthrough bearer must always return an error")
}

// ---------------------------------------------------------------------------
// P4.15 — PostExpensePayment Alt-B tests
// ---------------------------------------------------------------------------

// Coverage note (Phase-B pgx flip): the PostExpensePayment flag-ON routing test
// (FlagON_WithVendor_UsesTransactionService) was removed — the flag-ON path was
// flipped to run its unit-of-work on the pilot pgx pool, so a mock/SQLite unit test
// can no longer exercise it. The flag-ON payment behaviour (vendor present) is
// asserted with the flags ON against a real pgx pool by
// internal/shared/integration_tests/sqlc_pilot/expense_altb_pgx_flip_test.go
// (TestExpenseAltBPgxFlipIntegration).

// TestPostExpensePayment_FlagON_NoVendor_FallsBackToLegacy verifies that when the flag is
// ON but VendorID is nil, the Alt-B path delegates to legacy to preserve the single-leg shape.
func TestPostExpensePayment_FlagON_NoVendor_FallsBackToLegacy(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ledgerRepo := newMockLedgerRepoForExpense()
	agencyRepo := newMockAgencyAccountRepo()

	mockTx := newMockPayoutTransactionService()
	mockProj := &mockLedgerInlineProjector{}

	svc := buildExpenseLedgerService(
		t, ledgerRepo, newMockOwnerAccountRepo(), agencyRepo, newMockVendorAccountRepo(),
		mockTx, mockProj,
	)

	expenseID := sharedDomain.NewID()
	req := PostExpensePaymentRequest{
		ExpenseID:            expenseID,
		AccrualTransactionID: sharedDomain.NewID(),
		VendorID:             nil, // no vendor → legacy path
		Amount:               sharedDomain.NewMoneyFromMinorUnits(30_000, "XOF"),
		Description:          "Direct agency payment",
		OccurredAt:           time.Now().UTC(),
	}
	result, err := svc.PostExpensePayment(context.Background(), req, tenantID, sharedDomain.NewID())
	require.NoError(t, err)
	require.NotNil(t, result)

	// No-vendor case delegates to legacy which writes directly.
	assert.GreaterOrEqual(t, ledgerRepo.postEntriesCalled, 1,
		"no-vendor case must fall back to legacy single-leg path")
	// TransactionService not called (went to legacy).
	assert.Zero(t, mockTx.called, "CreateTransactionInTx must NOT be called for no-vendor case")
}

// TestPostExpensePayment_NilPipeline_FailsLoud verifies that with a vendor set and
// a nil Alt-B pipeline, PostExpensePayment fails loud with ledger_pipeline_unwired
// rather than falling back — the with-vendor path is pgx-only now.
func TestPostExpensePayment_NilPipeline_FailsLoud(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ledgerRepo := newMockLedgerRepoForExpense()
	agencyRepo := newMockAgencyAccountRepo()
	vendorRepo := newMockVendorAccountRepo()

	vendorAcc := newVendorAccountWithBalance(t, tenantID, 50_000)
	vendorRepo.addAccount(vendorAcc)
	vendorID := vendorAcc.VendorID

	svc := buildExpenseLedgerService(
		t, ledgerRepo, newMockOwnerAccountRepo(), agencyRepo, vendorRepo,
		nil, nil, // nil pipeline
	)

	expenseID := sharedDomain.NewID()
	req := PostExpensePaymentRequest{
		ExpenseID:   expenseID,
		VendorID:    &vendorID,
		Amount:      sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"),
		Description: "Pay vendor",
		OccurredAt:  time.Now().UTC(),
	}
	result, err := svc.PostExpensePayment(context.Background(), req, tenantID, sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Equal(t, 0, ledgerRepo.postEntriesCalled,
		"nil pipeline must NOT write ledger entries")
}
