package services

import (
	"context"
	"testing"
	"time"


	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// ---------------------------------------------------------------------------
// Mock repositories for VendorService
// ---------------------------------------------------------------------------

type MockVendorRepositoryFull struct {
	vendors       map[sharedDomain.ID]*domain.Vendor
	createCalled  int
	updateCalled  int
	shouldFailGet bool
}

func NewMockVendorRepositoryFull() *MockVendorRepositoryFull {
	return &MockVendorRepositoryFull{
		vendors: make(map[sharedDomain.ID]*domain.Vendor),
	}
}

func (m *MockVendorRepositoryFull) Create(ctx context.Context, vendor *domain.Vendor) error {
	m.createCalled++
	m.vendors[vendor.GetID()] = vendor
	return nil
}

func (m *MockVendorRepositoryFull) Update(ctx context.Context, vendor *domain.Vendor) error {
	m.updateCalled++
	m.vendors[vendor.GetID()] = vendor
	return nil
}

func (m *MockVendorRepositoryFull) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Vendor, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("not_found", "vendor not found")
	}
	v, ok := m.vendors[id]
	if !ok {
		return nil, sharedDomain.NewDomainError("not_found", "vendor not found")
	}
	if v.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("not_found", "vendor not found")
	}
	return v, nil
}

func (m *MockVendorRepositoryFull) List(ctx context.Context, tenantID sharedDomain.ID, filter domain.VendorFilter, page, limit int) ([]*domain.Vendor, int64, error) {
	var result []*domain.Vendor
	for _, v := range m.vendors {
		if v.TenantID == tenantID {
			result = append(result, v)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockVendorRepositoryFull) GetByKind(ctx context.Context, kind domain.VendorKind, tenantID sharedDomain.ID) ([]*domain.Vendor, error) {
	return nil, nil
}

type MockVendorAccountRepositoryFull struct {
	accounts     map[sharedDomain.ID]*domain.VendorAccount
	createCalled int
	updateCalled int
}

func NewMockVendorAccountRepositoryFull() *MockVendorAccountRepositoryFull {
	return &MockVendorAccountRepositoryFull{
		accounts: make(map[sharedDomain.ID]*domain.VendorAccount),
	}
}

func (m *MockVendorAccountRepositoryFull) Create(ctx context.Context, account *domain.VendorAccount) error {
	m.createCalled++
	m.accounts[account.GetID()] = account
	return nil
}

func (m *MockVendorAccountRepositoryFull) Update(ctx context.Context, account *domain.VendorAccount) error {
	m.updateCalled++
	m.accounts[account.GetID()] = account
	return nil
}

func (m *MockVendorAccountRepositoryFull) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	acc, ok := m.accounts[id]
	if !ok {
		return nil, sharedDomain.NewDomainError("not_found", "vendor account not found")
	}
	return acc, nil
}

func (m *MockVendorAccountRepositoryFull) GetByVendorID(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	for _, acc := range m.accounts {
		if acc.VendorID == vendorID {
			return acc, nil
		}
	}
	return nil, sharedDomain.NewDomainError("not_found", "vendor account not found")
}

func (m *MockVendorAccountRepositoryFull) List(ctx context.Context, tenantID sharedDomain.ID, page, limit int) ([]*domain.VendorAccount, int64, error) {
	var result []*domain.VendorAccount
	for _, acc := range m.accounts {
		result = append(result, acc)
	}
	return result, int64(len(result)), nil
}
func (m *MockVendorAccountRepositoryFull) AgingReport(_ context.Context, _ sharedDomain.ID, _ time.Time) (*domain.VendorAgingReport, error) {
	return nil, nil
}

// Reuse MockExpenseRepository from expense_service_test.go (same package).

// ---------------------------------------------------------------------------
// Test setup
// ---------------------------------------------------------------------------

func setupVendorService() (*VendorService, *MockVendorRepositoryFull, *MockVendorAccountRepositoryFull, *MockExpenseRepository) {
	vendorRepo := NewMockVendorRepositoryFull()
	vendorAccountRepo := NewMockVendorAccountRepositoryFull()
	expenseRepo := NewMockExpenseRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	outboxStore := outboxtest.NewFake()
	// The service is driver-free: it takes a persistence.TxManager. This stub runs
	// the unit-of-work inline (no real tx) so the mock repos + outbox fallback run
	// exactly as they would inside a real WithinTenantTx.
	svc := NewVendorService(vendorRepo, vendorAccountRepo, expenseRepo, eventBus, logger, inlineTxManager{}, outboxStore)
	return svc, vendorRepo, vendorAccountRepo, expenseRepo
}

// inlineTxManager is a test double for persistence.TxManager that executes the
// unit-of-work inline on the caller's ctx (no transaction). Repositories under
// test are mocks, so no real tx is needed.
type inlineTxManager struct{}

func (inlineTxManager) WithinTenantTx(ctx context.Context, _ string, fn func(context.Context) error) error {
	return fn(ctx)
}

// ---------------------------------------------------------------------------
// Create tests
// ---------------------------------------------------------------------------

func TestVendorService_Create_HappyPath(t *testing.T) {
	svc, vendorRepo, vendorAccountRepo, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	req := CreateVendorRequest{
		VendorKind:  domain.VendorKindUtility,
		DisplayName: "SENELEC",
		Currency:    "XOF",
	}

	vendor, err := svc.Create(ctx, req, tenantID, actorID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if vendor == nil {
		t.Fatal("expected vendor, got nil")
	}
	if vendor.DisplayName != "SENELEC" {
		t.Errorf("expected DisplayName 'SENELEC', got '%s'", vendor.DisplayName)
	}
	if vendorRepo.createCalled != 1 {
		t.Errorf("expected vendor Create called once, got %d", vendorRepo.createCalled)
	}
	// Verify that a VendorAccount was also created.
	if vendorAccountRepo.createCalled != 1 {
		t.Errorf("expected VendorAccount Create called once, got %d", vendorAccountRepo.createCalled)
	}
}

// A vendor created without a currency, and its account, take the agency's.
func TestVendorService_Create_TakesTheAgencyCurrency(t *testing.T) {
	svc, _, vendorAccountRepo, _ := setupVendorService()
	svc.WithTenantCurrency(func(context.Context, sharedDomain.ID) (string, error) { return "GHS", nil })

	_, err := svc.Create(context.Background(), CreateVendorRequest{VendorKind: domain.VendorKindUtility, DisplayName: "ECG"}, sharedDomain.NewID(), sharedDomain.NewID())
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	for _, a := range vendorAccountRepo.accounts {
		if a.Currency != "GHS" {
			t.Errorf("expected the vendor account in GHS, got %s", a.Currency)
		}
	}
	if len(vendorAccountRepo.accounts) != 1 {
		t.Fatalf("expected one vendor account, got %d", len(vendorAccountRepo.accounts))
	}
}

func TestVendorService_Create_ContractorRejected(t *testing.T) {
	svc, vendorRepo, vendorAccountRepo, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	req := CreateVendorRequest{
		VendorKind:  domain.VendorKindContractor,
		DisplayName: "Bob the Builder",
	}

	_, err := svc.Create(ctx, req, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for contractor kind")
	}
	// Verify the specific domain error type.
	domainErr, ok := err.(*sharedDomain.DomainError)
	if !ok {
		t.Fatalf("expected *DomainError, got %T", err)
	}
	if domainErr.Type != "contractor_must_use_contractor_endpoint" {
		t.Errorf("expected error type 'contractor_must_use_contractor_endpoint', got '%s'", domainErr.Type)
	}
	// Neither vendor nor account should have been created.
	if vendorRepo.createCalled != 0 {
		t.Errorf("vendor Create should not have been called, got %d", vendorRepo.createCalled)
	}
	if vendorAccountRepo.createCalled != 0 {
		t.Errorf("VendorAccount Create should not have been called, got %d", vendorAccountRepo.createCalled)
	}
}

func TestVendorService_Create_EmptyDisplayName(t *testing.T) {
	svc, vendorRepo, _, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	req := CreateVendorRequest{
		VendorKind:  domain.VendorKindUtility,
		DisplayName: "",
	}

	_, err := svc.Create(ctx, req, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for empty display name")
	}
	if vendorRepo.createCalled != 0 {
		t.Errorf("vendor Create should not have been called, got %d", vendorRepo.createCalled)
	}
}

func TestVendorService_Create_VendorAccountZeroBalance(t *testing.T) {
	svc, _, vendorAccountRepo, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	req := CreateVendorRequest{
		VendorKind:  domain.VendorKindInsurer,
		DisplayName: "AXA Assurance",
		Currency:    "EUR",
	}

	vendor, err := svc.Create(ctx, req, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the created VendorAccount has zero balance and correct currency.
	var createdAccount *domain.VendorAccount
	for _, acc := range vendorAccountRepo.accounts {
		if acc.VendorID == vendor.GetID() {
			createdAccount = acc
			break
		}
	}
	if createdAccount == nil {
		t.Fatal("expected VendorAccount to be created")
	}
	if createdAccount.Balance.Amount != 0 {
		t.Errorf("expected zero balance, got %d", createdAccount.Balance.Amount)
	}
	if createdAccount.Currency != "EUR" {
		t.Errorf("expected currency EUR, got %s", createdAccount.Currency)
	}
}

func TestVendorService_Create_DefaultCurrencyXOF(t *testing.T) {
	svc, _, vendorAccountRepo, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	req := CreateVendorRequest{
		VendorKind:  domain.VendorKindUtility,
		DisplayName: "Vendor with no currency",
		Currency:    "", // should default to XOF
	}

	vendor, err := svc.Create(ctx, req, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var createdAccount *domain.VendorAccount
	for _, acc := range vendorAccountRepo.accounts {
		if acc.VendorID == vendor.GetID() {
			createdAccount = acc
			break
		}
	}
	if createdAccount == nil {
		t.Fatal("expected VendorAccount to be created")
	}
	if createdAccount.Currency != "XOF" {
		t.Errorf("expected default currency XOF, got %s", createdAccount.Currency)
	}
}

// ---------------------------------------------------------------------------
// Update tests
// ---------------------------------------------------------------------------

func TestVendorService_Update_HappyPath(t *testing.T) {
	svc, vendorRepo, _, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	vendor, _ := domain.NewVendor(tenantID, actorID, domain.VendorKindUtility, "Old Name")
	vendorRepo.vendors[vendor.GetID()] = vendor

	newName := "New Name"
	req := UpdateVendorRequest{DisplayName: &newName}

	updated, err := svc.Update(ctx, vendor.GetID(), req, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.DisplayName != "New Name" {
		t.Errorf("expected DisplayName 'New Name', got '%s'", updated.DisplayName)
	}
	if vendorRepo.updateCalled != 1 {
		t.Errorf("expected Update called once, got %d", vendorRepo.updateCalled)
	}
}

func TestVendorService_Update_NotFound(t *testing.T) {
	svc, _, _, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	newName := "Some name"
	req := UpdateVendorRequest{DisplayName: &newName}

	_, err := svc.Update(ctx, sharedDomain.NewID(), req, tenantID, actorID)
	if err == nil {
		t.Fatal("expected not-found error")
	}
}

// ---------------------------------------------------------------------------
// GetByID / List / GetAccount / GetExpenses passthrough tests
// ---------------------------------------------------------------------------

func TestVendorService_GetByID_Passthrough(t *testing.T) {
	svc, vendorRepo, _, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	vendor, _ := domain.NewVendor(tenantID, actorID, domain.VendorKindUtility, "Utility Co")
	vendorRepo.vendors[vendor.GetID()] = vendor

	result, err := svc.GetByID(ctx, vendor.GetID(), tenantID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.GetID() != vendor.GetID() {
		t.Errorf("expected vendor ID %s, got %s", vendor.GetID(), result.GetID())
	}
}

func TestVendorService_GetByID_NotFound(t *testing.T) {
	svc, _, _, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	_, err := svc.GetByID(ctx, sharedDomain.NewID(), tenantID)
	if err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestVendorService_List_Passthrough(t *testing.T) {
	svc, vendorRepo, _, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	for i := 0; i < 4; i++ {
		v, _ := domain.NewVendor(tenantID, actorID, domain.VendorKindUtility, "Vendor")
		vendorRepo.vendors[v.GetID()] = v
	}

	vendors, total, err := svc.List(ctx, tenantID, domain.VendorFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vendors) != 4 {
		t.Errorf("expected 4 vendors, got %d", len(vendors))
	}
	if total != 4 {
		t.Errorf("expected total 4, got %d", total)
	}
}

func TestVendorService_GetAccount_Passthrough(t *testing.T) {
	svc, vendorRepo, vendorAccountRepo, _ := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	vendor, _ := domain.NewVendor(tenantID, actorID, domain.VendorKindUtility, "Utility Co")
	vendorRepo.vendors[vendor.GetID()] = vendor

	account, _ := domain.NewVendorAccount(tenantID, vendor.GetID(), "XOF", actorID)
	vendorAccountRepo.accounts[account.GetID()] = account

	result, err := svc.GetAccount(ctx, vendor.GetID(), tenantID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.VendorID != vendor.GetID() {
		t.Errorf("expected VendorID %s, got %s", vendor.GetID(), result.VendorID)
	}
}

func TestVendorService_GetExpenses_Passthrough(t *testing.T) {
	svc, vendorRepo, _, expenseRepo := setupVendorService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	vendor, _ := domain.NewVendor(tenantID, actorID, domain.VendorKindUtility, "Utility Co")
	vendorRepo.vendors[vendor.GetID()] = vendor
	vendorID := vendor.GetID()

	// Seed 2 expenses linked to the vendor.
	for i := 0; i < 2; i++ {
		e, _ := domain.NewExpense(tenantID, actorID, domain.CategoryUtilities, "Bill",
			sharedDomain.NewMoneyFromMinorUnits(5000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
		e.VendorID = &vendorID
		expenseRepo.expenses[e.GetID()] = e
	}

	expenses, total, err := svc.GetExpenses(ctx, vendorID, tenantID, 1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(expenses) != 2 {
		t.Errorf("expected 2 expenses, got %d", len(expenses))
	}
	if total != 2 {
		t.Errorf("expected total 2, got %d", total)
	}
}
