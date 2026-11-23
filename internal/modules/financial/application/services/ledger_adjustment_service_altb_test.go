package services

// Wave 5 Alt-B unit tests for LedgerAdjustmentService.Post (P4.17).
// 3 tests: flag OFF, flag ON, nil-pipeline fallback.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// mockAdjustmentRepo is a minimal in-memory LedgerAdjustmentRepository.
type mockAdjustmentRepo struct {
	adjustments map[sharedDomain.ID]*domain.LedgerAdjustment
}

func newMockAdjustmentRepo() *mockAdjustmentRepo {
	return &mockAdjustmentRepo{
		adjustments: make(map[sharedDomain.ID]*domain.LedgerAdjustment),
	}
}

func (m *mockAdjustmentRepo) Create(_ context.Context, adj *domain.LedgerAdjustment) error {
	m.adjustments[adj.ID] = adj
	return nil
}

func (m *mockAdjustmentRepo) Update(_ context.Context, adj *domain.LedgerAdjustment) error {
	m.adjustments[adj.ID] = adj
	return nil
}

func (m *mockAdjustmentRepo) GetByID(_ context.Context, id, _ sharedDomain.ID) (*domain.LedgerAdjustment, error) {
	adj, ok := m.adjustments[id]
	if !ok {
		return nil, sharedDomain.NewDomainError("not_found", "adjustment not found")
	}
	return adj, nil
}

func (m *mockAdjustmentRepo) List(_ context.Context, _ sharedDomain.ID, _ domain.LedgerAdjustmentFilter, _, _ int) ([]*domain.LedgerAdjustment, int64, error) {
	return nil, 0, nil
}

func (m *mockAdjustmentRepo) GetPendingApprovals(_ context.Context, _ sharedDomain.ID, _, _ int) ([]*domain.LedgerAdjustment, int64, error) {
	return nil, 0, nil
}

// buildApprovedAdjustment creates a LedgerAdjustment in approved state with a
// set counterparty — the minimum state required for Post to proceed.
// Target: owner account; Counterparty: agency account.
// Amount is 100 000 XOF (below 500 000 threshold → single approver suffices).
func buildApprovedAdjustment(
	t *testing.T,
	tenantID sharedDomain.ID,
	ownerAccountID sharedDomain.ID,
	agencyAccountID sharedDomain.ID,
) *domain.LedgerAdjustment {
	t.Helper()

	actorID := sharedDomain.NewID()
	approverID := sharedDomain.NewID()
	counterType := string(domain.AccountTypeAgency)

	adj, err := domain.NewLedgerAdjustment(
		tenantID, actorID, ownerAccountID, string(domain.AccountTypeOwner),
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		domain.LedgerEntryTypeCredit,
		"Correction for data entry error - manual adjustment test",
		domain.AdjustmentReasonDataEntryError,
	)
	require.NoError(t, err)

	adj.CounterpartyAccountID = &agencyAccountID
	adj.CounterpartyAccountType = &counterType
	adj.AttachDocument(sharedDomain.NewID())

	require.NoError(t, adj.Submit(actorID))
	require.NoError(t, adj.FirstApprove(approverID))

	adj.ClearEvents()
	return adj
}

// newAdjustmentService creates a LedgerAdjustmentService wired with the given
// owner and agency account repos (renter and vendor repos are stubbed out with
// empty no-op mocks since the test adjustments target owner → agency accounts).
func newAdjustmentService(
	t *testing.T,
	db *outboxtest.Fake,
	adjRepo *mockAdjustmentRepo,
	ledgerRepo *mockLedgerRepo,
	ownerRepo *mockOwnerAccountRepo,
	agencyRepo *mockAgencyAccountRepo,
) *LedgerAdjustmentService {
	t.Helper()

	outboxStore := db
	return NewLedgerAdjustmentService(
		adjRepo,
		ledgerRepo,
		newMockRenterAccountRepo(), // unused by these tests
		ownerRepo,
		agencyRepo,
		nil, // vendor repo — not exercised; will only fail if vendorEntry path is hit
		&mockEventBus{},
		&mockLogger{},
		outboxStore,
	)
}

// ─── P4.17 — LedgerAdjustmentService.Post Alt-B feature flag unit tests ───────

// TestPost_FlagON now requires a real pilot pool (postAltB runs its unit-of-work
// on pgx via database.RunInTenantTx — Bundle 5b-5b-ii). The flag-ON parity,
// concurrency, and idempotency behaviour is covered by the shared-testcontainers
// integration suite (wave5_ledger_adjustment_alt_b_test.go). The former SQLite/
// mock FlagON unit test was removed because it can no longer exercise the flipped
// path without a live pool.

// TestPost_NilPipeline_FailsLoud verifies that when the Alt-B pipeline is nil,
// Post fails loud with ledger_pipeline_unwired — the legacy GORM body has been
// removed. Pre-flag validation (status, four-eyes, counterparty) still runs first.
func TestPost_NilPipeline_FailsLoud(t *testing.T) {
	db := setupOwnerTestDB(t)

	tenantID := sharedDomain.NewID()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()

	ownerAccount := createTestOwnerAccount(t)
	ownerAccount.ClearEvents()
	ownerRepo.accounts[ownerAccount.GetID()] = ownerAccount

	agencyAccount, err := domain.NewAgencyAccount(tenantID, sharedDomain.NewID(), "XOF")
	require.NoError(t, err)
	agencyAccount.ClearEvents()
	agencyRepo.accounts[domain.AgencyAccountKindCommissionRevenue] = agencyAccount

	adjRepo := newMockAdjustmentRepo()
	ledgerRepo := newMockLedgerRepo()

	adj := buildApprovedAdjustment(t, tenantID, ownerAccount.GetID(), agencyAccount.GetID())
	adjRepo.adjustments[adj.ID] = adj

	service := newAdjustmentService(t, db, adjRepo, ledgerRepo, ownerRepo, agencyRepo)

	// Both nil → setter is a no-op; pipeline stays unwired.
	service.WithAltBPipeline(nil, nil)

	result, err := service.Post(context.Background(), adj.ID, tenantID, sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}
