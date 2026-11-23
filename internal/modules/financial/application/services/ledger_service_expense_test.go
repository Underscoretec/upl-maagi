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
// Mock implementations specific to expense ledger tests
// ---------------------------------------------------------------------------

// mockVendorAccountRepo supports the full VendorAccountRepository interface.
// It stores accounts by their primary ID and also by VendorID.
type mockVendorAccountRepo struct {
	accountsByID       map[sharedDomain.ID]*domain.VendorAccount
	accountsByVendorID map[sharedDomain.ID]*domain.VendorAccount
	updateCalled       int
	shouldFailGet      bool
	shouldFailUpdate   bool
}

func newMockVendorAccountRepo() *mockVendorAccountRepo {
	return &mockVendorAccountRepo{
		accountsByID:       make(map[sharedDomain.ID]*domain.VendorAccount),
		accountsByVendorID: make(map[sharedDomain.ID]*domain.VendorAccount),
	}
}

func (m *mockVendorAccountRepo) addAccount(acc *domain.VendorAccount) {
	m.accountsByID[acc.GetID()] = acc
	m.accountsByVendorID[acc.VendorID] = acc
}

func (m *mockVendorAccountRepo) Create(ctx context.Context, account *domain.VendorAccount) error {
	m.accountsByID[account.GetID()] = account
	m.accountsByVendorID[account.VendorID] = account
	return nil
}

func (m *mockVendorAccountRepo) Update(ctx context.Context, account *domain.VendorAccount) error {
	m.updateCalled++
	if m.shouldFailUpdate {
		return sharedDomain.NewDomainError("update_failed", "mock update failure")
	}
	m.accountsByID[account.GetID()] = account
	m.accountsByVendorID[account.VendorID] = account
	return nil
}

func (m *mockVendorAccountRepo) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("not_found", "vendor account not found")
	}
	acc, ok := m.accountsByID[id]
	if !ok {
		return nil, sharedDomain.NewDomainError("not_found", "vendor account not found")
	}
	return acc, nil
}

func (m *mockVendorAccountRepo) GetByVendorID(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("not_found", "vendor account not found")
	}
	acc, ok := m.accountsByVendorID[vendorID]
	if !ok {
		return nil, sharedDomain.NewDomainError("not_found", "vendor account not found")
	}
	return acc, nil
}

func (m *mockVendorAccountRepo) List(ctx context.Context, tenantID sharedDomain.ID, page, limit int) ([]*domain.VendorAccount, int64, error) {
	var result []*domain.VendorAccount
	for _, acc := range m.accountsByID {
		result = append(result, acc)
	}
	return result, int64(len(result)), nil
}
func (m *mockVendorAccountRepo) AgingReport(_ context.Context, _ sharedDomain.ID, _ time.Time) (*domain.VendorAgingReport, error) {
	return nil, nil
}

// mockLedgerRepoForExpense extends the base mockLedgerRepo with per-source-type
// idempotency support and per-transaction retrieval for the void tests.
type mockLedgerRepoForExpense struct {
	entries               []*domain.LedgerEntry
	postEntriesCalled     int
	existsBySourceResults map[string]bool // "sourceType:sourceID" → bool
	shouldFailPost        bool
}

func newMockLedgerRepoForExpense() *mockLedgerRepoForExpense {
	return &mockLedgerRepoForExpense{
		entries:               make([]*domain.LedgerEntry, 0),
		existsBySourceResults: make(map[string]bool),
	}
}

func (m *mockLedgerRepoForExpense) PostEntry(ctx context.Context, entry *domain.LedgerEntry) error {
	if m.shouldFailPost {
		return sharedDomain.NewDomainError("post_failed", "mock post failed")
	}
	m.entries = append(m.entries, entry)
	return nil
}

func (m *mockLedgerRepoForExpense) PostEntries(ctx context.Context, entries []*domain.LedgerEntry) error {
	m.postEntriesCalled++
	if m.shouldFailPost {
		return sharedDomain.NewDomainError("post_failed", "mock post failed")
	}
	m.entries = append(m.entries, entries...)
	return nil
}

func (m *mockLedgerRepoForExpense) ExistsBySource(ctx context.Context, sourceType string, sourceID, tenantID sharedDomain.ID) (bool, error) {
	key := sourceType + ":" + sourceID.String()
	return m.existsBySourceResults[key], nil
}

func (m *mockLedgerRepoForExpense) setExists(sourceType string, sourceID sharedDomain.ID) {
	m.existsBySourceResults[sourceType+":"+sourceID.String()] = true
}

func (m *mockLedgerRepoForExpense) GetEntriesByTransactionID(ctx context.Context, transactionID, tenantID sharedDomain.ID) ([]*domain.LedgerEntry, error) {
	var result []*domain.LedgerEntry
	for _, e := range m.entries {
		if e.TransactionID == transactionID {
			result = append(result, e)
		}
	}
	return result, nil
}

func (m *mockLedgerRepoForExpense) GetEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return m.entries, int64(len(m.entries)), nil
}

func (m *mockLedgerRepoForExpense) GetEntriesByDateRange(ctx context.Context, accountID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}

func (m *mockLedgerRepoForExpense) GetEntriesByProperty(ctx context.Context, accountID, propertyID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}

func (m *mockLedgerRepoForExpense) GetEntriesByCategory(ctx context.Context, accountID, tenantID sharedDomain.ID, category string, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return nil, 0, nil
}

func (m *mockLedgerRepoForExpense) GetUnbalancedTransactions(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]domain.UnbalancedTransaction, int64, error) {
	return nil, 0, nil
}

func (m *mockLedgerRepoForExpense) GetLatestEntry(ctx context.Context, accountID, tenantID sharedDomain.ID) (*domain.LedgerEntry, error) {
	return nil, nil
}

func (m *mockLedgerRepoForExpense) SumOwnerExpensesByPeriod(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID, periodStart, periodEnd time.Time) (sharedDomain.Money, error) {
	return sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), nil
}

func (m *mockLedgerRepoForExpense) GetEntriesFiltered(ctx context.Context, accountID, tenantID sharedDomain.ID, filters domain.LedgerEntryFilters, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return m.entries, int64(len(m.entries)), nil
}

// Total raw amount across all entries sharing a transactionID, in minor units.
func sumAmountsByTransactionID(entries []*domain.LedgerEntry, txID sharedDomain.ID) int64 {
	var total int64
	for _, e := range entries {
		if e.TransactionID == txID {
			total += e.Amount.Amount
		}
	}
	return total
}

// ---------------------------------------------------------------------------
// Test setup helpers
// ---------------------------------------------------------------------------

func setupExpenseLedgerTestDB(t *testing.T) *outboxtest.Fake {
	t.Helper()
	return outboxtest.NewFake()
}

func newExpenseLedgerService(
	t *testing.T,
	db *outboxtest.Fake,
	ledgerRepo *mockLedgerRepoForExpense,
	renterRepo *mockRenterAccountRepo,
	ownerRepo *mockOwnerAccountRepo,
	agencyRepo *mockAgencyAccountRepo,
	vendorRepo *mockVendorAccountRepo,
) *LedgerService {
	t.Helper()
	outboxStore := db
	return NewLedgerService(
		ledgerRepo,
		renterRepo,
		ownerRepo,
		agencyRepo,
		vendorRepo,
		&mockEventBus{},
		&mockLogger{},
		outboxStore,
	)
}

func newOwnerAccountWithBalance(t *testing.T, tenantID sharedDomain.ID, balanceMinor int64) *domain.OwnerAccount {
	t.Helper()
	ownerID := sharedDomain.NewID()
	acc, err := domain.NewOwnerAccount(
		ownerID, tenantID, sharedDomain.NewID(),
		"XOF", "percentage", 10.0,
		"Test Owner", "owner@test.com", "+221770000001",
	)
	require.NoError(t, err)
	acc.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(balanceMinor, "XOF"))
	acc.ClearEvents()
	return acc
}

func newVendorAccountWithBalance(t *testing.T, tenantID sharedDomain.ID, balanceMinor int64) *domain.VendorAccount {
	t.Helper()
	vendorID := sharedDomain.NewID()
	acc, err := domain.NewVendorAccount(tenantID, vendorID, "XOF", sharedDomain.NewID())
	require.NoError(t, err)
	if balanceMinor > 0 {
		_ = acc.Credit(sharedDomain.NewMoneyFromMinorUnits(balanceMinor, "XOF"))
	}
	acc.ClearEvents()
	return acc
}

func newRenterAccountWithBalance(t *testing.T, tenantID sharedDomain.ID, balanceMinor int64) *domain.RenterAccount {
	t.Helper()
	acc, err := domain.NewRenterAccount(
		sharedDomain.NewID(), // renterID
		sharedDomain.NewID(), // leaseID
		sharedDomain.NewID(), // propertyID
		sharedDomain.NewID(), // ownerID
		tenantID,             // tenantID
		sharedDomain.NewID(), // createdBy
		nil,                  // unitID
		sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), // securityDeposit
		"XOF", // currency
		"Test Renter", "renter@test.com", "+221770000002",
	)
	require.NoError(t, err)
	acc.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(balanceMinor, "XOF"))
	acc.ClearEvents()
	return acc
}

// ---------------------------------------------------------------------------
// T1 — PostExpenseAccrual: owner-bearer with vendor
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T2 — PostExpenseAccrual: owner-bearer without vendor (agency absorbs)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T3 — PostExpenseAccrual: agency-bearer with vendor
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T4 — PostExpenseAccrual: agency-bearer without vendor (single-leg)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T5 — PostExpenseAccrual: renter-bearer
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T6 — PostExpenseAccrual: passthrough-bearer returns domain error
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T7 — PostExpenseAccrual: idempotency
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T8 — PostExpenseAccrual: vendor account credit fails (closed account)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T9 — PostExpenseAccrual: currency mismatch on vendor account
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T10 — PostExpensePayment: happy path with vendor
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T11 — PostExpensePayment: happy path without vendor (single-leg)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T12 — PostExpensePayment: idempotency
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T13 — PostExpensePayment: vendor insufficient balance (goes negative)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// T16 — PostExpenseVoid: idempotency
// ---------------------------------------------------------------------------

func TestLedgerService_PostExpenseVoid_Idempotency(t *testing.T) {
	db := setupExpenseLedgerTestDB(t)
	tenantID := sharedDomain.NewID()
	postedBy := sharedDomain.NewID()
	ledgerRepo := newMockLedgerRepoForExpense()

	expenseID := sharedDomain.NewID()
	ledgerRepo.setExists("expense_void", expenseID)

	req := PostExpenseVoidRequest{
		ExpenseID:            expenseID,
		AccrualTransactionID: sharedDomain.NewID(),
		Reason:               "Duplicate void",
		OccurredAt:           time.Now().UTC(),
	}

	svc := newExpenseLedgerService(t, db, ledgerRepo, newMockRenterAccountRepo(), newMockOwnerAccountRepo(), newMockAgencyAccountRepo(), newMockVendorAccountRepo())
	result, err := svc.PostExpenseVoid(context.Background(), req, tenantID, postedBy)

	require.Error(t, err)
	assert.Nil(t, result)
	domErr, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "expense_void_already_posted", domErr.Type)
	assert.Equal(t, 0, ledgerRepo.postEntriesCalled)
}
