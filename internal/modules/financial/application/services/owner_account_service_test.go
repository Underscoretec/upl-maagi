package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	engagementDomain "maagi/internal/modules/engagement/domain"
	"maagi/internal/modules/financial/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// --- Mock Owner Account Repository ---

type mockOwnerAccountRepo struct {
	accounts   map[sharedDomain.ID]*domain.OwnerAccount
	shouldFail bool
}

func newMockOwnerAccountRepo() *mockOwnerAccountRepo {
	return &mockOwnerAccountRepo{
		accounts: make(map[sharedDomain.ID]*domain.OwnerAccount),
	}
}

func (m *mockOwnerAccountRepo) Create(ctx context.Context, account *domain.OwnerAccount) error {
	if m.shouldFail {
		return sharedDomain.NewDomainError("create_failed", "mock create failed")
	}
	m.accounts[account.GetID()] = account
	return nil
}

func (m *mockOwnerAccountRepo) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	if m.shouldFail {
		return nil, sharedDomain.NewDomainError("get_failed", "mock get failed")
	}
	account, ok := m.accounts[id]
	if !ok {
		return nil, sharedDomain.NewDomainError("not_found", "owner account not found")
	}
	return account, nil
}

func (m *mockOwnerAccountRepo) GetByOwnerID(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	for _, a := range m.accounts {
		if a.OwnerID == ownerID {
			return a, nil
		}
	}
	return nil, sharedDomain.NewDomainError("not_found", "owner account not found")
}

func (m *mockOwnerAccountRepo) GetActiveByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	for _, a := range m.accounts {
		if a.OwnerID == ownerID && a.Status == domain.OwnerAccountStatusActive {
			return a, nil
		}
	}
	return nil, sharedDomain.NewDomainError("not_found", "active owner account not found")
}

func (m *mockOwnerAccountRepo) Update(ctx context.Context, account *domain.OwnerAccount) error {
	if m.shouldFail {
		return sharedDomain.NewDomainError("update_failed", "mock update failed")
	}
	m.accounts[account.GetID()] = account
	return nil
}

func (m *mockOwnerAccountRepo) FindByStatus(ctx context.Context, status domain.OwnerAccountStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	var result []*domain.OwnerAccount
	for _, a := range m.accounts {
		if a.Status == status {
			result = append(result, a)
		}
	}
	return result, int64(len(result)), nil
}

func (m *mockOwnerAccountRepo) FindPendingPayout(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	var result []*domain.OwnerAccount
	for _, a := range m.accounts {
		if a.Status == domain.OwnerAccountStatusPendingPayout {
			result = append(result, a)
		}
	}
	return result, int64(len(result)), nil
}

func (m *mockOwnerAccountRepo) GetTotalOwed(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), nil
}

func (m *mockOwnerAccountRepo) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.OwnerAccountStatus]int64, error) {
	counts := make(map[domain.OwnerAccountStatus]int64)
	for _, a := range m.accounts {
		counts[a.Status]++
	}
	return counts, nil
}

func (m *mockOwnerAccountRepo) CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return int64(len(m.accounts)), nil
}

func (m *mockOwnerAccountRepo) FindAll(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	var result []*domain.OwnerAccount
	for _, a := range m.accounts {
		result = append(result, a)
	}
	return result, int64(len(result)), nil
}

func (m *mockOwnerAccountRepo) FindFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.OwnerAccountFilters, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	var result []*domain.OwnerAccount
	for _, a := range m.accounts {
		result = append(result, a)
	}
	return result, int64(len(result)), nil
}

// --- Mock Agency Account Repository ---

type mockAgencyAccountRepo struct {
	// accounts stores rows keyed by kind to support multi-kind (P5).
	// Legacy tests that call newMockAgencyAccountRepo() and access m.account
	// via GetOrCreate still work because GetOrCreate writes to accounts[commission_revenue].
	accounts   map[domain.AgencyAccountKind]*domain.AgencyAccount
	shouldFail bool
}

// account is a convenience accessor that returns the commission_revenue row
// (nil when absent).  Kept for backward compat with tests written before P5.
func (m *mockAgencyAccountRepo) commissionAccount() *domain.AgencyAccount {
	if m.accounts == nil {
		return nil
	}
	return m.accounts[domain.AgencyAccountKindCommissionRevenue]
}

func newMockAgencyAccountRepo() *mockAgencyAccountRepo {
	return &mockAgencyAccountRepo{
		accounts: make(map[domain.AgencyAccountKind]*domain.AgencyAccount),
	}
}

// newMockAgencyAccountRepoWithCash creates a mock that pre-populates a cash
// agency account so P5 payout tests can verify the cash debit leg.
func newMockAgencyAccountRepoWithCash(tenantID, createdBy sharedDomain.ID) *mockAgencyAccountRepo {
	m := newMockAgencyAccountRepo()
	cashAccount, _ := domain.NewCashAgencyAccount(tenantID, createdBy, "XOF")
	cashAccount.ClearEvents()
	m.accounts[domain.AgencyAccountKindCash] = cashAccount
	// M2: a tenant has a single canonical (commission_revenue) agency account —
	// GetByTenantID resolves to it, and all agency legs route there. Present so
	// the collapsed-routing paths (PostAgencyCashIn via GetByTenantID) resolve.
	commissionAccount, _ := domain.NewAgencyAccount(tenantID, createdBy, "XOF")
	commissionAccount.ClearEvents()
	m.accounts[domain.AgencyAccountKindCommissionRevenue] = commissionAccount
	return m
}

func (m *mockAgencyAccountRepo) Create(ctx context.Context, account *domain.AgencyAccount) error {
	if m.shouldFail {
		return sharedDomain.NewDomainError("create_failed", "mock create failed")
	}
	if m.accounts == nil {
		m.accounts = make(map[domain.AgencyAccountKind]*domain.AgencyAccount)
	}
	m.accounts[account.Kind] = account
	return nil
}

func (m *mockAgencyAccountRepo) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.AgencyAccount, error) {
	if m.shouldFail {
		return nil, sharedDomain.NewDomainError("get_failed", "mock get failed")
	}
	for _, a := range m.accounts {
		if a.GetID() == id {
			return a, nil
		}
	}
	return nil, sharedDomain.NewDomainError("not_found", "agency account not found")
}

func (m *mockAgencyAccountRepo) GetByTenantID(ctx context.Context, tenantID sharedDomain.ID) (*domain.AgencyAccount, error) {
	if m.shouldFail {
		return nil, sharedDomain.NewDomainError("get_failed", "mock get failed")
	}
	acc := m.commissionAccount()
	if acc == nil {
		return nil, sharedDomain.NewDomainError("not_found", "agency account not found")
	}
	return acc, nil
}

func (m *mockAgencyAccountRepo) Update(ctx context.Context, account *domain.AgencyAccount) error {
	if m.shouldFail {
		return sharedDomain.NewDomainError("update_failed", "mock update failed")
	}
	if m.accounts == nil {
		m.accounts = make(map[domain.AgencyAccountKind]*domain.AgencyAccount)
	}
	m.accounts[account.Kind] = account
	return nil
}

func (m *mockAgencyAccountRepo) GetOrCreate(ctx context.Context, tenantID, createdBy sharedDomain.ID, currency string) (*domain.AgencyAccount, error) {
	if m.shouldFail {
		return nil, sharedDomain.NewDomainError("get_or_create_failed", "mock get or create failed")
	}
	if m.accounts == nil {
		m.accounts = make(map[domain.AgencyAccountKind]*domain.AgencyAccount)
	}
	acc, ok := m.accounts[domain.AgencyAccountKindCommissionRevenue]
	if !ok {
		newAcc, err := domain.NewAgencyAccount(tenantID, createdBy, currency)
		if err != nil {
			return nil, err
		}
		m.accounts[domain.AgencyAccountKindCommissionRevenue] = newAcc
		acc = newAcc
	}
	return acc, nil
}

func (m *mockAgencyAccountRepo) FindByTenantAndKind(ctx context.Context, tenantID sharedDomain.ID, kind domain.AgencyAccountKind) (*domain.AgencyAccount, error) {
	if m.shouldFail {
		return nil, sharedDomain.NewDomainError("find_failed", "mock find failed")
	}
	if m.accounts == nil {
		return nil, sharedDomain.NewNotFoundError("AgencyAccount", string(kind))
	}
	acc, ok := m.accounts[kind]
	if !ok {
		return nil, sharedDomain.NewNotFoundError("AgencyAccount", string(kind))
	}
	return acc, nil
}

// --- Test Setup ---

func setupOwnerTestDB(t *testing.T) *outboxtest.Fake {
	t.Helper()
	return outboxtest.NewFake()
}

func createTestOwnerAccount(t *testing.T) *domain.OwnerAccount {
	account, err := domain.NewOwnerAccount(
		sharedDomain.NewID(), // ownerID
		sharedDomain.NewID(), // tenantID
		sharedDomain.NewID(), // createdBy
		"XOF",
		"percentage",
		10.0,
		"Mamadou Diallo", "mamadou@example.com", "+221770001111",
	)
	require.NoError(t, err)
	account.ClearEvents()
	return account
}

// --- OpenAccount Tests ---
//
// Bundle 5b-2 flipped OpenAccount's write tail from GORM to pgx
// (database.RunInTenantTx over the pilot pool). The success-path assertions
// that drove a real write — TestOpenAccount_Success, _DefaultCommissionType,
// _InitialStatus_Closed, _InitialStatus_EmptyDefaultsToActive — moved to the
// integration harness (integration_tests/owner_account_service_pgx_test.go),
// where they read the persisted row back through the pgx pool. The
// pre-write validation case below stays here (it errors before the tx opens).

func TestOpenAccount_EmptyOwnerID(t *testing.T) {
	db := setupOwnerTestDB(t)
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewOwnerAccountService(ownerRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	req := CreateOwnerAccountRequest{
		OwnerID: sharedDomain.ID{}, // empty
	}

	resp, err := service.OpenAccount(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	assert.Error(t, err)
	assert.Nil(t, resp)
}

// --- PostCredit Tests ---

func TestPostCredit_AccountNotFound(t *testing.T) {
	db := setupOwnerTestDB(t)
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewOwnerAccountService(ownerRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	req := PostCreditRequest{
		AccountID:   sharedDomain.NewID(),
		Amount:      sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		Category:    "rent_income",
		Description: "Should fail",
		OccurredAt:  time.Now().UTC(),
	}

	entry, err := service.PostCredit(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	assert.Error(t, err)
	assert.Nil(t, entry)
}

// --- PostDebit Tests ---

// --- PostPayout Tests ---

// --- GetAccount Tests ---

func TestGetAccount_Success(t *testing.T) {
	db := setupOwnerTestDB(t)
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewOwnerAccountService(ownerRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	account := createTestOwnerAccount(t)
	ownerRepo.accounts[account.GetID()] = account

	resp, err := service.GetAccount(context.Background(), account.GetID(), account.GetTenantID())
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, account.GetID(), resp.Account.GetID())
}

func TestGetAccount_NotFound(t *testing.T) {
	db := setupOwnerTestDB(t)
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewOwnerAccountService(ownerRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	resp, err := service.GetAccount(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	assert.Error(t, err)
	assert.Nil(t, resp)
}

// --- Double-Entry Tests (LedgerService.PostRentPaymentDoubleEntry) ---

func TestPostRentPaymentDoubleEntry_RenterNotFound(t *testing.T) {
	db := setupOwnerTestDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	agencyRepo := newMockAgencyAccountRepo()
	ledgerService := NewLedgerService(ledgerRepo, renterRepo, ownerRepo, agencyRepo, nil, &mockEventBus{}, &mockLogger{}, outboxStore)

	ownerAccount := createTestOwnerAccount(t)
	ownerRepo.accounts[ownerAccount.GetID()] = ownerAccount

	req := PostRentPaymentDoubleEntryRequest{
		RenterAccountID: sharedDomain.NewID(), // doesn't exist
		OwnerAccountID:  ownerAccount.GetID(),
		PaymentAmount:   sharedDomain.NewMoneyFromMinorUnits(500000, "XOF"),
		CommissionRate:  10.0,
		OccurredAt:      time.Now().UTC(),
	}

	result, err := ledgerService.PostRentPaymentDoubleEntry(
		context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID(),
	)
	assert.Error(t, err)
	assert.Nil(t, result)
}

// ─── P2 Task 2.3: HasNoManagedProperties Tests ────────────────────────────────

// p2MinimalEngagementRepo is a minimal stub for engagementDomain.EngagementRepository
// that only implements FindByOwnerID (the single method used by HasNoManagedProperties).
// All other methods return zero values.
type p2MinimalEngagementRepo struct {
	engagements []*engagementDomain.Engagement
	err         error
}

func (r *p2MinimalEngagementRepo) FindByOwnerID(_ context.Context, _, _ sharedDomain.ID) ([]*engagementDomain.Engagement, error) {
	return r.engagements, r.err
}
func (r *p2MinimalEngagementRepo) Create(_ context.Context, _ *engagementDomain.Engagement) error {
	return nil
}
func (r *p2MinimalEngagementRepo) Update(_ context.Context, _ *engagementDomain.Engagement) error {
	return nil
}
func (r *p2MinimalEngagementRepo) FindByID(_ context.Context, _, _ sharedDomain.ID) (*engagementDomain.Engagement, error) {
	return nil, nil
}
func (r *p2MinimalEngagementRepo) FindByPropertyID(_ context.Context, _, _ sharedDomain.ID) ([]*engagementDomain.Engagement, error) {
	return nil, nil
}
func (r *p2MinimalEngagementRepo) FindByPropertyAndType(_ context.Context, _ sharedDomain.ID, _ engagementDomain.EngagementType, _ sharedDomain.ID) (*engagementDomain.Engagement, error) {
	return nil, nil
}
func (r *p2MinimalEngagementRepo) FindActiveByPropertyAndType(_ context.Context, _ sharedDomain.ID, _ engagementDomain.EngagementType, _ sharedDomain.ID) (*engagementDomain.Engagement, error) {
	return nil, nil
}
func (r *p2MinimalEngagementRepo) List(_ context.Context, _ sharedDomain.ID, _ *engagementDomain.EngagementListFilters, _, _ int) ([]*engagementDomain.Engagement, int64, error) {
	return nil, 0, nil
}
func (r *p2MinimalEngagementRepo) GetStatistics(_ context.Context, _ sharedDomain.ID) (*engagementDomain.EngagementStatistics, error) {
	return nil, nil
}
func (r *p2MinimalEngagementRepo) LookupPropertyOwner(_ context.Context, _, _ sharedDomain.ID) (sharedDomain.ID, error) {
	return sharedDomain.ID{}, nil
}

// p2MinimalOwnerRepo is a minimal stub for ownerDomain.OwnerRepository that only
// implements GetPropertyOwnerships (the single method used by HasNoManagedProperties).
// All other methods panic if called, making test failures obvious.
type p2MinimalOwnerRepo struct {
	ownerships []ownerDomain.PropertyOwner
	err        error
}

func (r *p2MinimalOwnerRepo) GetPropertyOwnerships(_ context.Context, _, _ sharedDomain.ID) ([]ownerDomain.PropertyOwner, error) {
	return r.ownerships, r.err
}

// Remaining OwnerRepository interface methods — not needed for HasNoManagedProperties
// but required to satisfy the interface. Return safe zero values.
func (r *p2MinimalOwnerRepo) Create(_ context.Context, _ *ownerDomain.Owner) error { return nil }
func (r *p2MinimalOwnerRepo) LinkUserByEmail(_ context.Context, _, _ sharedDomain.ID, _ string) (int, error) {
	return 0, nil
}
func (r *p2MinimalOwnerRepo) GetByID(_ context.Context, _, _ sharedDomain.ID) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) GetByUserID(_ context.Context, _, _ sharedDomain.ID) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) GetByEmail(_ context.Context, _ sharedDomain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) GetByPhone(_ context.Context, _ sharedDomain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) GetByEmailOrOriginalEmail(_ context.Context, _ sharedDomain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) GetByOwnerCode(_ context.Context, _ sharedDomain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) OwnerCodeExists(_ context.Context, _ sharedDomain.ID, _ string) (bool, error) {
	return false, nil
}
func (r *p2MinimalOwnerRepo) Update(_ context.Context, _ *ownerDomain.Owner) error { return nil }
func (r *p2MinimalOwnerRepo) Delete(_ context.Context, _, _ sharedDomain.ID) error { return nil }
func (r *p2MinimalOwnerRepo) List(_ context.Context, _ sharedDomain.ID, _ ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) CreateBankAccount(_ context.Context, _ *ownerDomain.BankAccount) error {
	return nil
}
func (r *p2MinimalOwnerRepo) UpdateBankAccount(_ context.Context, _ *ownerDomain.BankAccount) error {
	return nil
}
func (r *p2MinimalOwnerRepo) DeleteBankAccount(_ context.Context, _, _ sharedDomain.ID) error {
	return nil
}
func (r *p2MinimalOwnerRepo) GetBankAccounts(_ context.Context, _, _ sharedDomain.ID) ([]ownerDomain.BankAccount, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) SetPrimaryBankAccount(_ context.Context, _, _, _ sharedDomain.ID) error {
	return nil
}
func (r *p2MinimalOwnerRepo) CreatePropertyOwnership(_ context.Context, _ *ownerDomain.PropertyOwner) error {
	return nil
}
func (r *p2MinimalOwnerRepo) UpdatePropertyOwnership(_ context.Context, _ *ownerDomain.PropertyOwner) error {
	return nil
}
func (r *p2MinimalOwnerRepo) DeletePropertyOwnership(_ context.Context, _, _ sharedDomain.ID) error {
	return nil
}
func (r *p2MinimalOwnerRepo) GetOwnersByProperty(_ context.Context, _, _ sharedDomain.ID) ([]ownerDomain.Owner, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) CreateInsurance(_ context.Context, _ *ownerDomain.Insurance) error {
	return nil
}
func (r *p2MinimalOwnerRepo) UpdateInsurance(_ context.Context, _ *ownerDomain.Insurance) error {
	return nil
}
func (r *p2MinimalOwnerRepo) DeleteInsurance(_ context.Context, _, _ sharedDomain.ID) error {
	return nil
}
func (r *p2MinimalOwnerRepo) GetInsurances(_ context.Context, _, _ sharedDomain.ID) ([]ownerDomain.Insurance, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) GetExpiringInsurances(_ context.Context, _ sharedDomain.ID, _ int) ([]ownerDomain.Insurance, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) CreateDocument(_ context.Context, _ *ownerDomain.Document) error {
	return nil
}
func (r *p2MinimalOwnerRepo) UpdateDocument(_ context.Context, _ *ownerDomain.Document) error {
	return nil
}
func (r *p2MinimalOwnerRepo) DeleteDocument(_ context.Context, _, _ sharedDomain.ID) error {
	return nil
}
func (r *p2MinimalOwnerRepo) GetDocuments(_ context.Context, _, _ sharedDomain.ID, _ string) ([]ownerDomain.Document, error) {
	return nil, nil
}
func (r *p2MinimalOwnerRepo) GetExpiringDocuments(_ context.Context, _ sharedDomain.ID, _ int) ([]ownerDomain.Document, error) {
	return nil, nil
}

// makeP2OwnerAccountService creates a minimal OwnerAccountService with the
// engagement and owner repos wired for HasNoManagedProperties testing.
func makeP2OwnerAccountService(t *testing.T, engRepo engagementDomain.EngagementRepository, ownerRepo ownerDomain.OwnerRepository) *OwnerAccountService {
	t.Helper()
	svc := NewOwnerAccountService(
		newMockOwnerAccountRepo(),
		newMockLedgerRepo(),
		&mockEventBus{},
		&mockLogger{},
		outboxtest.NewFake(),
	)
	if engRepo != nil {
		svc.SetEngagementRepo(engRepo)
	}
	if ownerRepo != nil {
		svc.SetOwnerRepo(ownerRepo)
	}
	return svc
}

// TestHasNoManagedProperties_AllZero_ReturnsTrue verifies that when all three
// conditions are zero (no ownerships, no engagements, no ledger entries), the
// helper returns true.
func TestHasNoManagedProperties_AllZero_ReturnsTrue(t *testing.T) {
	engRepo := &p2MinimalEngagementRepo{engagements: nil}
	ownerRepo := &p2MinimalOwnerRepo{ownerships: nil}

	svc := makeP2OwnerAccountService(t, engRepo, ownerRepo)

	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()

	result, err := svc.HasNoManagedProperties(context.Background(), ownerID, tenantID)
	require.NoError(t, err)
	assert.True(t, result, "all-zero owner should have no managed properties")
}

// TestHasNoManagedProperties_HasOwnerships_ReturnsFalse verifies that an owner
// with at least one property ownership is not considered "no managed properties".
func TestHasNoManagedProperties_HasOwnerships_ReturnsFalse(t *testing.T) {
	engRepo := &p2MinimalEngagementRepo{engagements: nil}
	ownerRepo := &p2MinimalOwnerRepo{
		ownerships: []ownerDomain.PropertyOwner{
			{OwnerID: sharedDomain.NewID(), PropertyID: sharedDomain.NewID()},
		},
	}

	svc := makeP2OwnerAccountService(t, engRepo, ownerRepo)

	result, err := svc.HasNoManagedProperties(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.False(t, result, "owner with property ownership should not be zero-portfolio")
}

// TestHasNoManagedProperties_HasEngagements_ReturnsFalse verifies that an owner
// with at least one engagement (regardless of status) is not considered "no managed properties".
func TestHasNoManagedProperties_HasEngagements_ReturnsFalse(t *testing.T) {
	eng := &engagementDomain.Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		OwnerID:        sharedDomain.NewID(),
		Status:         engagementDomain.EngagementStatusClosed, // even a closed engagement counts
		EngagementType: engagementDomain.EngagementTypeRental,
	}
	engRepo := &p2MinimalEngagementRepo{engagements: []*engagementDomain.Engagement{eng}}
	ownerRepo := &p2MinimalOwnerRepo{ownerships: nil}

	svc := makeP2OwnerAccountService(t, engRepo, ownerRepo)

	result, err := svc.HasNoManagedProperties(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.False(t, result, "owner with engagement should not be zero-portfolio")
}

// TestHasNoManagedProperties_HasLedgerEntries_ReturnsFalse verifies that an owner
// with ledger entries (but no ownerships or engagements) is not "no managed properties".
// The ledger entries indicate prior financial activity — the owner has a portfolio history.
func TestHasNoManagedProperties_HasLedgerEntries_ReturnsFalse(t *testing.T) {
	// We need an owner account in the repo so GetByOwnerID succeeds, and ledger
	// entries associated with it.
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()

	ownerAccountRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	// Create the owner account in the mock so GetByOwnerID finds it.
	account, err := domain.NewOwnerAccount(ownerID, tenantID, sharedDomain.NewID(), "XOF", "percentage", 5.0, "Test Owner", "", "")
	require.NoError(t, err)
	account.ClearEvents()
	ownerAccountRepo.accounts[account.GetID()] = account

	// Add a ledger entry to the mock ledger repo so GetEntries returns count > 0.
	entry, _ := domain.NewLedgerEntry(
		account.GetID(), domain.AccountTypeOwner, domain.LedgerEntryTypeCredit,
		"rent", "test entry",
		sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		sharedDomain.NewID(), tenantID, sharedDomain.NewID(),
		time.Now(),
	)
	ledgerRepo.entries = append(ledgerRepo.entries, entry)

	svc := NewOwnerAccountService(ownerAccountRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxtest.NewFake())
	svc.SetEngagementRepo(&p2MinimalEngagementRepo{engagements: nil})
	svc.SetOwnerRepo(&p2MinimalOwnerRepo{ownerships: nil})

	result, err := svc.HasNoManagedProperties(context.Background(), ownerID, tenantID)
	require.NoError(t, err)
	assert.False(t, result, "owner with ledger entries should not be zero-portfolio")
}

// TestHasNoManagedProperties_NilOwnerRepo_ReturnsFalseConservative verifies that
// when the owner repo is not wired, the helper returns false conservatively (no badge shown).
func TestHasNoManagedProperties_NilOwnerRepo_ReturnsFalseConservative(t *testing.T) {
	svc := makeP2OwnerAccountService(t, nil, nil) // neither repo wired

	result, err := svc.HasNoManagedProperties(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err) // nil repos are not errors — just conservative
	assert.False(t, result, "un-wired repos should return false conservatively")
}

// TestHasNoManagedProperties_OwnershipError_ReturnsError verifies that an error
// from GetPropertyOwnerships is propagated as an error (not silently consumed).
func TestHasNoManagedProperties_OwnershipError_ReturnsError(t *testing.T) {
	ownerRepo := &p2MinimalOwnerRepo{err: fmt.Errorf("database unavailable")}
	svc := makeP2OwnerAccountService(t, nil, ownerRepo)

	_, err := svc.HasNoManagedProperties(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "database unavailable")
}

// TestOpenAccount_InitialStatus_Closed verifies that when InitialStatus is "closed",
// the account is created with closed status (P2 task 2.2 code path).
// TestOpenAccount_InitialStatus_Closed and
// TestOpenAccount_InitialStatus_EmptyDefaultsToActive moved to the integration
// harness with the Bundle 5b-2 pgx flip — see
// integration_tests/owner_account_service_pgx_test.go.

// ─── P5 Task 5.3: AgencyAccountKind.Validate Tests ───────────────────────────

// TestAgencyAccountKind_Validate_ValidValues verifies that recognised kind
// values pass validation without error.
func TestAgencyAccountKind_Validate_ValidValues(t *testing.T) {
	validKinds := []domain.AgencyAccountKind{
		domain.AgencyAccountKindCommissionRevenue,
		domain.AgencyAccountKindCash,
	}
	for _, k := range validKinds {
		err := k.Validate()
		assert.NoError(t, err, "kind %q should be valid", k)
	}
}

// TestAgencyAccountKind_Validate_RejectsUnknown verifies that an unknown kind
// string is rejected with a domain error.
func TestAgencyAccountKind_Validate_RejectsUnknown(t *testing.T) {
	unknown := domain.AgencyAccountKind("bogus_kind")
	err := unknown.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "bogus_kind")
}

// ─── P5 Task 5.4: EnsureAccountsProvisioned Tests ────────────────────────────
//
// Bundle 5b-2 flipped EnsureAccountsProvisioned onto pgx (GetOrCreateOnTx +
// CreateOnTx inside a savepoint on database.RunInTenantTx). The three
// mock-based success/idempotency tests — _CreatesBothKinds, _Idempotent,
// _CashAlreadyExists — moved to the integration harness
// (integration_tests/agency_account_service_pgx_test.go), where the unique
// constraint that backs the savepoint idempotency actually exists.

// ─── P5 Task 5.5: PostPayout Cash Leg Tests ───────────────────────────────────

// makeOwnerServiceWithCashAccount creates an OwnerAccountService that has the
// agencyAccountRepo wired (with a pre-seeded cash account) so that PostPayout
// exercises the cash-debit leg.
func makeOwnerServiceWithCashAccount(t *testing.T, tenantID, systemUserID sharedDomain.ID) (*OwnerAccountService, *mockOwnerAccountRepo, *mockLedgerRepo, *mockAgencyAccountRepo) {
	t.Helper()
	db := setupOwnerTestDB(t)
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	agencyRepo := newMockAgencyAccountRepoWithCash(tenantID, systemUserID)

	svc := NewOwnerAccountService(ownerRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)
	svc.SetAgencyAccountRepo(agencyRepo)

	return svc, ownerRepo, ledgerRepo, agencyRepo
}

// ─── P4.4 — PostPayout Alt-B feature flag unit tests ─────────────────────────

// mockLedgerInlineProjector records ProjectInlineOnTx calls without touching a DB.
// (The ProjectInlineOnTx twin lives in altb_pgx_mock_helpers_test.go.)
type mockLedgerInlineProjector struct {
	called     int
	shouldFail bool
}

// mockPayoutTransactionService records CreateTransactionInTx calls.
type mockPayoutTransactionService struct {
	called int
	result *domain.Transaction
}

func newMockPayoutTransactionService() *mockPayoutTransactionService {
	tx := &domain.Transaction{}
	tx.AggregateRoot.ID = sharedDomain.NewID()
	return &mockPayoutTransactionService{result: tx}
}

func (m *mockPayoutTransactionService) CreateTransactionInTx(
	_ context.Context,
	_ *outboxtest.Fake,
	_ CreateTransactionRequest,
	_ sharedDomain.ID,
	_ sharedDomain.ID,
) (*domain.Transaction, error) {
	m.called++
	return m.result, nil
}

// NOTE: The former TestPostPayout_FlagON_UsesTransactionServiceWithSyncProjection
// unit test was removed with the Phase B pgx flip of postPayoutAltB. The Alt-B
// payout path now runs its unit-of-work on a real pgx pool (RunInTenantTx over
// s.pilotPool), which a mock-only, pool-less unit test cannot exercise. The
// FlagON parity + idempotency behaviour is now covered by the integration test
// against the shared testcontainers harness.

// TestPostPayout_NilPipeline_FailsLoud verifies that when the Alt-B pipeline is
// nil, PostPayout fails loud with ledger_pipeline_unwired — the legacy GORM
// payout body has been removed.
func TestPostPayout_NilPipeline_FailsLoud(t *testing.T) {
	db := setupOwnerTestDB(t)
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewOwnerAccountService(ownerRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	account := createTestOwnerAccount(t)
	account.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(1_000_000, "XOF"))
	account.ClearEvents()
	ownerRepo.accounts[account.GetID()] = account

	// Both nil → setter is a no-op; pipeline stays unwired.
	service.WithAltBPayoutPipeline(nil, nil)

	req := PostPayoutRequest{
		AccountID: account.GetID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"),
	}

	result, err := service.PostPayout(context.Background(), req, account.GetTenantID(), sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}

// ─── P4.4a — PostCredit Alt-B feature flag unit tests ─────────────────────────

// NOTE: the PostCredit flag-ON path was flipped to pgx (Bundle 5b-5a-ii) and now
// runs its unit-of-work on the pilot pgx pool + owner-account pgx writer, so the
// former mock/SQLite flag-ON unit test cannot exercise it. Its parity, concurrency,
// and idempotency behaviour is covered by the shared testcontainers flip test
// (internal/shared/integration_tests/sqlc_pilot/account_services_altb_pgx_flip_test.go).

// TestPostCredit_NilPipeline_FailsLoud verifies that when the Alt-B pipeline is
// nil, PostCredit fails loud with ledger_pipeline_unwired — the legacy GORM body
// has been removed.
func TestPostCredit_NilPipeline_FailsLoud(t *testing.T) {
	db := setupOwnerTestDB(t)
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewOwnerAccountService(ownerRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	account := createTestOwnerAccount(t)
	account.ClearEvents()
	ownerRepo.accounts[account.GetID()] = account

	// Both nil → setter is a no-op; pipeline stays unwired.
	service.WithAltBCreditDebitPipeline(nil, nil)

	req := PostCreditRequest{
		AccountID:   account.GetID(),
		Amount:      sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
		Description: "commission credit",
		OccurredAt:  time.Now().UTC(),
	}

	result, err := service.PostCredit(context.Background(), req, account.GetTenantID(), sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}

// ─── P4.4b — PostDebit Alt-B feature flag unit tests ──────────────────────────

// NOTE: the PostDebit flag-ON path was flipped to pgx (Bundle 5b-5a-ii) and now
// runs its unit-of-work on the pilot pgx pool + owner-account pgx writer, so the
// former mock/SQLite flag-ON unit test cannot exercise it. Its parity, concurrency,
// and idempotency behaviour is covered by the shared testcontainers flip test
// (internal/shared/integration_tests/sqlc_pilot/account_services_altb_pgx_flip_test.go).

// TestPostDebit_NilPipeline_FailsLoud verifies that when the Alt-B pipeline is
// nil, PostDebit fails loud with ledger_pipeline_unwired — the legacy GORM body
// has been removed.
func TestPostDebit_NilPipeline_FailsLoud(t *testing.T) {
	db := setupOwnerTestDB(t)
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewOwnerAccountService(ownerRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	account := createTestOwnerAccount(t)
	account.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"))
	account.ClearEvents()
	ownerRepo.accounts[account.GetID()] = account

	service.WithAltBCreditDebitPipeline(nil, nil)

	req := PostDebitRequest{
		AccountID:   account.GetID(),
		Amount:      sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		Description: "maintenance deduction",
		OccurredAt:  time.Now().UTC(),
	}

	result, err := service.PostDebit(context.Background(), req, account.GetTenantID(), sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}
