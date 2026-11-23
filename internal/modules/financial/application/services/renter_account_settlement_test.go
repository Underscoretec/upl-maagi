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

// --- Mock Repositories ---

type mockRenterAccountRepo struct {
	accounts        map[sharedDomain.ID]*domain.RenterAccount
	accountsByLease map[sharedDomain.ID]*domain.RenterAccount
	shouldFail      bool
}

func newMockRenterAccountRepo() *mockRenterAccountRepo {
	return &mockRenterAccountRepo{
		accounts:        make(map[sharedDomain.ID]*domain.RenterAccount),
		accountsByLease: make(map[sharedDomain.ID]*domain.RenterAccount),
	}
}

func (m *mockRenterAccountRepo) Create(ctx context.Context, account *domain.RenterAccount) error {
	if m.shouldFail {
		return sharedDomain.NewDomainError("create_failed", "mock create failed")
	}
	m.accounts[account.GetID()] = account
	m.accountsByLease[account.LeaseID] = account
	return nil
}

func (m *mockRenterAccountRepo) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	if m.shouldFail {
		return nil, sharedDomain.NewDomainError("get_failed", "mock get failed")
	}
	account, ok := m.accounts[id]
	if !ok {
		return nil, sharedDomain.NewDomainError("not_found", "account not found")
	}
	return account, nil
}

func (m *mockRenterAccountRepo) GetByRenterID(ctx context.Context, renterID, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	return nil, sharedDomain.NewDomainError("not_found", "not found")
}

func (m *mockRenterAccountRepo) GetByLeaseID(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	if m.shouldFail {
		return nil, sharedDomain.NewDomainError("get_failed", "mock get failed")
	}
	account, ok := m.accountsByLease[leaseID]
	if !ok {
		return nil, sharedDomain.NewDomainError("not_found", "account not found for lease")
	}
	return account, nil
}

func (m *mockRenterAccountRepo) GetActiveByRenter(ctx context.Context, renterID, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	return nil, sharedDomain.NewDomainError("not_found", "not found")
}

func (m *mockRenterAccountRepo) Update(ctx context.Context, account *domain.RenterAccount) error {
	if m.shouldFail {
		return sharedDomain.NewDomainError("update_failed", "mock update failed")
	}
	m.accounts[account.GetID()] = account
	return nil
}

func (m *mockRenterAccountRepo) FindByStatus(ctx context.Context, status domain.RenterAccountStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return nil, 0, nil
}

func (m *mockRenterAccountRepo) FindByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return nil, 0, nil
}

func (m *mockRenterAccountRepo) FindInArrears(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return nil, 0, nil
}

func (m *mockRenterAccountRepo) FindAwaitingRefund(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return nil, 0, nil
}

func (m *mockRenterAccountRepo) FindOverdueRefunds(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return nil, 0, nil
}

func (m *mockRenterAccountRepo) GetTotalOutstanding(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), nil
}

func (m *mockRenterAccountRepo) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.RenterAccountStatus]int64, error) {
	return nil, nil
}

func (m *mockRenterAccountRepo) CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return int64(len(m.accounts)), nil
}

func (m *mockRenterAccountRepo) FindAll(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	var result []*domain.RenterAccount
	for _, a := range m.accounts {
		result = append(result, a)
	}
	return result, int64(len(result)), nil
}

func (m *mockRenterAccountRepo) FindFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.RenterAccountFilters, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	var result []*domain.RenterAccount
	for _, a := range m.accounts {
		result = append(result, a)
	}
	return result, int64(len(result)), nil
}

// --- Mock Ledger Repository ---

type mockLedgerRepo struct {
	entries    []*domain.LedgerEntry
	shouldFail bool
}

func newMockLedgerRepo() *mockLedgerRepo {
	return &mockLedgerRepo{
		entries: make([]*domain.LedgerEntry, 0),
	}
}

func (m *mockLedgerRepo) PostEntry(ctx context.Context, entry *domain.LedgerEntry) error {
	if m.shouldFail {
		return sharedDomain.NewDomainError("post_failed", "mock post failed")
	}
	m.entries = append(m.entries, entry)
	return nil
}

func (m *mockLedgerRepo) PostEntries(ctx context.Context, entries []*domain.LedgerEntry) error {
	if m.shouldFail {
		return sharedDomain.NewDomainError("post_failed", "mock post failed")
	}
	m.entries = append(m.entries, entries...)
	return nil
}

func (m *mockLedgerRepo) GetEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return m.entries, int64(len(m.entries)), nil
}

func (m *mockLedgerRepo) GetEntriesByDateRange(ctx context.Context, accountID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}

func (m *mockLedgerRepo) GetEntriesByProperty(ctx context.Context, accountID, propertyID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}

func (m *mockLedgerRepo) GetEntriesByCategory(ctx context.Context, accountID, tenantID sharedDomain.ID, category string, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}

func (m *mockLedgerRepo) GetEntriesByTransactionID(ctx context.Context, transactionID, tenantID sharedDomain.ID) ([]*domain.LedgerEntry, error) {
	return nil, nil
}

func (m *mockLedgerRepo) GetUnbalancedTransactions(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]domain.UnbalancedTransaction, int64, error) {
	return nil, 0, nil
}

func (m *mockLedgerRepo) GetLatestEntry(ctx context.Context, accountID, tenantID sharedDomain.ID) (*domain.LedgerEntry, error) {
	return nil, nil
}

func (m *mockLedgerRepo) SumOwnerExpensesByPeriod(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID, periodStart, periodEnd time.Time) (sharedDomain.Money, error) {
	return sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), nil
}

// ExistsBySource scans the posted entries for a (source_type, source_id,
// tenant) match. Real (not hardcoded false) so tests can exercise
// idempotency guards that call ExistsBySource before posting — see
// invoice_ledger_poster_owner_agency_test.go. No existing test relied on the
// previous hardcoded-false behavior (grep shows no other caller).
func (m *mockLedgerRepo) ExistsBySource(ctx context.Context, sourceType string, sourceID, tenantID sharedDomain.ID) (bool, error) {
	for _, e := range m.entries {
		if e.SourceType == sourceType && e.SourceID != nil && *e.SourceID == sourceID && e.GetTenantID() == tenantID {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockLedgerRepo) GetEntriesFiltered(ctx context.Context, accountID, tenantID sharedDomain.ID, filters domain.LedgerEntryFilters, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return m.entries, int64(len(m.entries)), nil
}

// --- Mock EventBus ---

type mockEventBus struct {
	events []sharedDomain.DomainEvent
}

func (m *mockEventBus) Publish(ctx context.Context, event sharedDomain.DomainEvent) error {
	m.events = append(m.events, event)
	return nil
}

func (m *mockEventBus) Subscribe(eventType string, handler sharedDomain.EventHandler) error {
	return nil
}

func (m *mockEventBus) Close() error { return nil }

// --- Mock Logger ---

type mockLogger struct{}

func (m *mockLogger) Debug(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) Info(msg string, fields ...sharedDomain.Field)  {}
func (m *mockLogger) Warn(msg string, fields ...sharedDomain.Field)  {}
func (m *mockLogger) Error(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) Fatal(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return m
}

// --- Test Setup ---

func setupSettlementTestDB(t *testing.T) *outboxtest.Fake {
	t.Helper()
	return outboxtest.NewFake()
}

func createTestAccount(t *testing.T) *domain.RenterAccount {
	account, err := domain.NewRenterAccount(
		sharedDomain.NewID(), // renterID
		sharedDomain.NewID(), // leaseID
		sharedDomain.NewID(), // propertyID
		sharedDomain.NewID(), // ownerID
		sharedDomain.NewID(), // tenantID
		sharedDomain.NewID(), // createdBy
		nil,                  // unitID
		sharedDomain.NewMoneyFromMinorUnits(500000, "XOF"), // securityDeposit
		"XOF",
		"John Doe", "john@example.com", "+221770000000",
	)
	require.NoError(t, err)
	// Clear events from construction
	account.ClearEvents()
	return account
}

// --- ProcessSettlement Tests ---

// --- RecordRefund Tests ---

// ─── P4.10 — ProcessSettlement Alt-B feature flag unit tests ──────────────────

// mockRenterTransactionService records CreateTransactionInTx calls (mirrors mockPayoutTransactionService).
type mockRenterTransactionService struct {
	called int
	result *domain.Transaction
}

func newMockRenterTransactionService() *mockRenterTransactionService {
	tx := &domain.Transaction{}
	tx.AggregateRoot.ID = sharedDomain.NewID()
	return &mockRenterTransactionService{result: tx}
}

func (m *mockRenterTransactionService) CreateTransactionInTx(
	_ context.Context,
	_ *outboxtest.Fake,
	_ CreateTransactionRequest,
	_ sharedDomain.ID,
	_ sharedDomain.ID,
) (*domain.Transaction, error) {
	m.called++
	return m.result, nil
}

// mockRenterLedgerInlineProjector records ProjectInlineOnTx calls without touching a DB.
// (The ProjectInlineOnTx twin lives in altb_pgx_mock_helpers_test.go.)
type mockRenterLedgerInlineProjector struct {
	called int
}

// The ProcessSettlement flag-ON path was flipped to pgx (Bundle 5b-5c-iii) and now
// runs its unit-of-work on the pilot pgx pool + renter-account pgx writer
// (CreateTransactionOnTx + ProjectInlineOnTx + UpdateOnTx + outbox.SaveEventOnTx),
// so the former mock/SQLite flag-ON unit test can no longer exercise it (it needs a
// real pool). Its parity (deductions+deposit / deductions-only / deposit-only),
// two-projection integrity, and idempotency behaviour are covered by the shared
// testcontainers flip test
// (internal/shared/integration_tests/sqlc_pilot/account_services_altb_pgx_flip_test.go).

// TestProcessSettlement_NilPipeline_FailsLoud verifies that when the Alt-B
// pipeline is nil, ProcessSettlement fails loud with ledger_pipeline_unwired —
// the legacy GORM body has been removed.
func TestProcessSettlement_NilPipeline_FailsLoud(t *testing.T) {
	db := setupSettlementTestDB(t)
	accountRepo := newMockRenterAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewRenterAccountService(accountRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	account := createTestAccount(t)
	accountRepo.accounts[account.GetID()] = account
	accountRepo.accountsByLease[account.LeaseID] = account

	service.WithAltBPipeline(nil, nil)

	req := ProcessSettlementRequest{
		LeaseID:             account.LeaseID,
		RenterID:            account.RenterID,
		OwnerID:             account.OwnerID,
		PropertyID:          account.PropertyID,
		TenantID:            account.GetTenantID(),
		TerminationDate:     time.Now().UTC(),
		SecurityDepositHeld: sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"),
		Deductions: []SettlementDeductionItem{
			{Type: "unpaid_rent", Description: "March rent", Amount: sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF")},
		},
		DeductionsTotal: sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
		NetBalance:      sharedDomain.NewMoneyFromMinorUnits(-300_000, "XOF"),
		CalculatedBy:    sharedDomain.NewID(),
	}

	result, err := service.ProcessSettlement(context.Background(), req)
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}

// ─── P4.11 — RecordRefund Alt-B feature flag unit tests ───────────────────────

// NOTE: the RecordRefund flag-ON path was flipped to pgx (Bundle 5b-5a-ii) and now
// runs its unit-of-work on the pilot pgx pool + renter-account pgx writer, so the
// former mock/SQLite flag-ON unit test cannot exercise it. Its parity, concurrency,
// and idempotency behaviour (including the zero-balance account close) is covered by
// the shared testcontainers flip test
// (internal/shared/integration_tests/sqlc_pilot/account_services_altb_pgx_flip_test.go).

// TestRecordRefund_NilPipeline_FailsLoud verifies that when the Alt-B pipeline is
// nil, RecordRefund fails loud with ledger_pipeline_unwired — the legacy GORM
// body has been removed.
func TestRecordRefund_NilPipeline_FailsLoud(t *testing.T) {
	db := setupSettlementTestDB(t)
	accountRepo := newMockRenterAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewRenterAccountService(accountRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	account := createTestAccount(t)
	account.Status = domain.RenterAccountStatusSettling
	_ = account.UpdateStatus(domain.RenterAccountStatusAwaitingRefund, "test")
	account.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(-300_000, "XOF"))
	account.ClearEvents()
	accountRepo.accounts[account.GetID()] = account

	service.WithAltBPipeline(nil, nil)

	refundAmount := sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")
	result, err := service.RecordRefund(context.Background(), account.GetID(), account.GetTenantID(), refundAmount, "REF-A03")
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}
