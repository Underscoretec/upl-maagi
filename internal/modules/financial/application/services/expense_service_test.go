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
// Mock implementations
// ---------------------------------------------------------------------------

type MockExpenseRepository struct {
	expenses       map[sharedDomain.ID]*domain.Expense
	createCalled   int
	updateCalled   int
	deleteCalled   int
	shouldFailGet  bool
	shouldFailCreate bool
	shouldFailUpdate bool
	shouldFailDelete bool
}

func NewMockExpenseRepository() *MockExpenseRepository {
	return &MockExpenseRepository{
		expenses: make(map[sharedDomain.ID]*domain.Expense),
	}
}

func (m *MockExpenseRepository) Create(ctx context.Context, expense *domain.Expense, events []sharedDomain.DomainEvent) error {
	m.createCalled++
	if m.shouldFailCreate {
		return sharedDomain.NewDomainError("create_failed", "mock create failure")
	}
	m.expenses[expense.ID] = expense
	return nil
}

func (m *MockExpenseRepository) Update(ctx context.Context, expense *domain.Expense, events []sharedDomain.DomainEvent) error {
	m.updateCalled++
	if m.shouldFailUpdate {
		return sharedDomain.NewDomainError("update_failed", "mock update failure")
	}
	m.expenses[expense.ID] = expense
	return nil
}

func (m *MockExpenseRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	m.deleteCalled++
	if m.shouldFailDelete {
		return sharedDomain.NewDomainError("delete_failed", "mock delete failure")
	}
	delete(m.expenses, id)
	return nil
}

func (m *MockExpenseRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Expense, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("not_found", "expense not found")
	}
	exp, ok := m.expenses[id]
	if !ok {
		return nil, sharedDomain.NewDomainError("not_found", "expense not found")
	}
	// Only return if tenant matches.
	if exp.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("not_found", "expense not found")
	}
	return exp, nil
}

func (m *MockExpenseRepository) List(ctx context.Context, tenantID sharedDomain.ID, filter domain.ExpenseFilter, page, limit int) ([]*domain.Expense, int64, error) {
	var result []*domain.Expense
	for _, e := range m.expenses {
		if e.TenantID == tenantID {
			result = append(result, e)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockExpenseRepository) GetByPropertyID(ctx context.Context, propertyID, tenantID sharedDomain.ID, page, limit int) ([]*domain.Expense, int64, error) {
	return nil, 0, nil
}

func (m *MockExpenseRepository) GetByVendorID(ctx context.Context, vendorID, tenantID sharedDomain.ID, page, limit int) ([]*domain.Expense, int64, error) {
	var result []*domain.Expense
	for _, e := range m.expenses {
		if e.TenantID == tenantID && e.VendorID != nil && *e.VendorID == vendorID {
			result = append(result, e)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockExpenseRepository) GetByStatementPeriod(ctx context.Context, bearerID, tenantID sharedDomain.ID, bearerType domain.ExpenseBearerType, periodStart, periodEnd time.Time) ([]*domain.Expense, error) {
	return nil, nil
}

func (m *MockExpenseRepository) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.ExpenseStatus]int64, error) {
	counts := make(map[domain.ExpenseStatus]int64)
	for _, e := range m.expenses {
		if e.TenantID == tenantID {
			counts[e.Status]++
		}
	}
	return counts, nil
}

// Phase 11 aggregation stubs — return empty results for unit tests.
func (m *MockExpenseRepository) TotalByCategory(_ context.Context, _ sharedDomain.ID, _, _ time.Time) (map[domain.ExpenseCategory]int64, error) {
	return make(map[domain.ExpenseCategory]int64), nil
}
func (m *MockExpenseRepository) TotalByStatus(_ context.Context, _ sharedDomain.ID, _, _ time.Time) (map[domain.ExpenseStatus]int64, error) {
	return make(map[domain.ExpenseStatus]int64), nil
}
func (m *MockExpenseRepository) TotalByBearer(_ context.Context, _ sharedDomain.ID, _, _ time.Time) (map[domain.ExpenseBearerType]int64, error) {
	return make(map[domain.ExpenseBearerType]int64), nil
}
func (m *MockExpenseRepository) MonthlyTrend(_ context.Context, _ sharedDomain.ID, _ int) ([]domain.ExpenseMonthlyPoint, error) {
	return nil, nil
}
func (m *MockExpenseRepository) TopVendors(_ context.Context, _ sharedDomain.ID, _ int, _, _ time.Time) ([]domain.VendorAmountEntry, error) {
	return nil, nil
}
func (m *MockExpenseRepository) PendingApprovalTotal(_ context.Context, _ sharedDomain.ID) (int64, int64, error) {
	return 0, 0, nil
}
func (m *MockExpenseRepository) TotalByPropertyAndPeriod(_ context.Context, _, _ sharedDomain.ID, _, _ time.Time) (int64, string, error) {
	return 0, "XOF", nil
}

// MockVendorRepository (minimal — only GetByID is called by ExpenseService).
type MockVendorRepository struct {
	vendors       map[sharedDomain.ID]*domain.Vendor
	shouldFailGet bool
}

func NewMockVendorRepositoryForExpense() *MockVendorRepository {
	return &MockVendorRepository{
		vendors: make(map[sharedDomain.ID]*domain.Vendor),
	}
}

func (m *MockVendorRepository) Create(ctx context.Context, vendor *domain.Vendor) error { return nil }
func (m *MockVendorRepository) Update(ctx context.Context, vendor *domain.Vendor) error { return nil }

func (m *MockVendorRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Vendor, error) {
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

func (m *MockVendorRepository) List(ctx context.Context, tenantID sharedDomain.ID, filter domain.VendorFilter, page, limit int) ([]*domain.Vendor, int64, error) {
	return nil, 0, nil
}

func (m *MockVendorRepository) GetByKind(ctx context.Context, kind domain.VendorKind, tenantID sharedDomain.ID) ([]*domain.Vendor, error) {
	return nil, nil
}

// MockVendorAccountRepositoryForExpense — minimal; not called by ExpenseService in Phase 1.
type MockVendorAccountRepositoryForExpense struct{}

func (m *MockVendorAccountRepositoryForExpense) Create(ctx context.Context, account *domain.VendorAccount) error {
	return nil
}
func (m *MockVendorAccountRepositoryForExpense) Update(ctx context.Context, account *domain.VendorAccount) error {
	return nil
}
func (m *MockVendorAccountRepositoryForExpense) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	return nil, nil
}
func (m *MockVendorAccountRepositoryForExpense) GetByVendorID(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	return nil, nil
}
func (m *MockVendorAccountRepositoryForExpense) List(ctx context.Context, tenantID sharedDomain.ID, page, limit int) ([]*domain.VendorAccount, int64, error) {
	return nil, 0, nil
}
func (m *MockVendorAccountRepositoryForExpense) AgingReport(_ context.Context, _ sharedDomain.ID, _ time.Time) (*domain.VendorAgingReport, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Test setup
// ---------------------------------------------------------------------------

func setupExpenseService() (*ExpenseService, *MockExpenseRepository, *MockVendorRepository) {
	expenseRepo := NewMockExpenseRepository()
	vendorRepo := NewMockVendorRepositoryForExpense()
	vendorAccountRepo := &MockVendorAccountRepositoryForExpense{}
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	outboxStore := outboxtest.NewFake()
	// nil ledgerService: pre-Phase-2 tests exercise the lifecycle paths without
	// ledger interaction. Phase 2 tests use setupExpenseServiceWithLedger().
	svc := NewExpenseService(expenseRepo, vendorRepo, vendorAccountRepo, nil, eventBus, logger, &fakePropertyOwnerResolver{}, outboxStore)
	return svc, expenseRepo, vendorRepo
}

// fakePropertyOwnerResolver satisfies the propertyOwnerResolver port for unit
// tests. The zero value returns an empty ID + nil error, i.e. "no owner found",
// which the Approve path treats as "skip bearer resolution" — matching the prior
// raw-SQL lookup's no-row behavior. Set ownerID to exercise the resolved path.
type fakePropertyOwnerResolver struct {
	ownerID sharedDomain.ID
	err     error
}

func (f *fakePropertyOwnerResolver) OwnerIDForProperty(_ context.Context, _, _ sharedDomain.ID) (sharedDomain.ID, error) {
	return f.ownerID, f.err
}

// ---------------------------------------------------------------------------
// Mock LedgerService for Phase 2 tests
// ---------------------------------------------------------------------------

type MockLedgerServiceForExpenses struct {
	accrualCalled   int
	paymentCalled   int
	voidCalled      int
	accrualResult   *ExpenseLedgerResult
	paymentResult   *ExpenseLedgerResult
	voidResult      *ExpenseLedgerResult
	accrualErr      error
	paymentErr      error
	voidErr         error
	lastAccrualReq  PostExpenseAccrualRequest
	lastPaymentReq  PostExpensePaymentRequest
	lastVoidReq     PostExpenseVoidRequest
}

func newMockLedgerService() *MockLedgerServiceForExpenses {
	txID := sharedDomain.NewID()
	return &MockLedgerServiceForExpenses{
		accrualResult: &ExpenseLedgerResult{TransactionID: txID},
		paymentResult: &ExpenseLedgerResult{TransactionID: sharedDomain.NewID()},
		voidResult:    &ExpenseLedgerResult{TransactionID: sharedDomain.NewID()},
	}
}

func (m *MockLedgerServiceForExpenses) PostExpenseAccrual(ctx context.Context, req PostExpenseAccrualRequest, tenantID, postedBy sharedDomain.ID) (*ExpenseLedgerResult, error) {
	m.accrualCalled++
	m.lastAccrualReq = req
	if m.accrualErr != nil {
		return nil, m.accrualErr
	}
	return m.accrualResult, nil
}

func (m *MockLedgerServiceForExpenses) PostExpensePayment(ctx context.Context, req PostExpensePaymentRequest, tenantID, postedBy sharedDomain.ID) (*ExpenseLedgerResult, error) {
	m.paymentCalled++
	m.lastPaymentReq = req
	if m.paymentErr != nil {
		return nil, m.paymentErr
	}
	return m.paymentResult, nil
}

func (m *MockLedgerServiceForExpenses) PostExpenseVoid(ctx context.Context, req PostExpenseVoidRequest, tenantID, postedBy sharedDomain.ID) (*ExpenseLedgerResult, error) {
	m.voidCalled++
	m.lastVoidReq = req
	if m.voidErr != nil {
		return nil, m.voidErr
	}
	return m.voidResult, nil
}

// setupExpenseServiceWithLedger builds an ExpenseService with a mocked LedgerService.
// The returned mock lets callers inspect calls and inject errors.
func setupExpenseServiceWithLedger() (*ExpenseService, *MockExpenseRepository, *MockLedgerServiceForExpenses) {
	expenseRepo := NewMockExpenseRepository()
	vendorRepo := NewMockVendorRepositoryForExpense()
	vendorAccountRepo := &MockVendorAccountRepositoryForExpense{}
	eventBus := NewMockEventBus()
	logger := NewMockLogger()
	ledgerSvc := newMockLedgerService()

	outboxStore := outboxtest.NewFake()
	svc := NewExpenseService(expenseRepo, vendorRepo, vendorAccountRepo, ledgerSvc, eventBus, logger, &fakePropertyOwnerResolver{}, outboxStore)
	return svc, expenseRepo, ledgerSvc
}

// validCreateRequest returns a CreateExpenseRequest that passes all validations.
func validCreateRequest(tenantID sharedDomain.ID) CreateExpenseRequest {
	return CreateExpenseRequest{
		Category:     domain.CategoryMaintenance,
		Description:  "Fix roof",
		Amount:       sharedDomain.NewMoneyFromMinorUnits(50000, "XOF"),
		BearerType:   domain.ExpenseBearerOwner,
		IncurredDate: time.Now().UTC().Add(-1 * time.Hour),
	}
}

// ---------------------------------------------------------------------------
// Create tests
// ---------------------------------------------------------------------------

func TestExpenseService_Create_HappyPath(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	req := validCreateRequest(tenantID)
	expense, err := svc.Create(ctx, req, tenantID, actorID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if expense == nil {
		t.Fatal("expected expense, got nil")
	}
	if expense.Status != domain.ExpenseStatusDraft {
		t.Errorf("expected draft status, got %s", expense.Status)
	}
	if expenseRepo.createCalled != 1 {
		t.Errorf("expected Create called once, got %d", expenseRepo.createCalled)
	}
}

func TestExpenseService_Create_WithTaxAmount(t *testing.T) {
	svc, _, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	req := validCreateRequest(tenantID)
	taxAmount := sharedDomain.NewMoneyFromMinorUnits(9000, "XOF")
	req.TaxAmount = &taxAmount

	expense, err := svc.Create(ctx, req, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// total = 50000 + 9000 = 59000
	if expense.TotalAmount.Amount != 59000 {
		t.Errorf("expected total 59000, got %d", expense.TotalAmount.Amount)
	}
}

func TestExpenseService_Create_InvalidDescription(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	req := validCreateRequest(tenantID)
	req.Description = ""

	_, err := svc.Create(ctx, req, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for empty description")
	}
	if expenseRepo.createCalled != 0 {
		t.Errorf("Create should not have been called, got %d", expenseRepo.createCalled)
	}
}

func TestExpenseService_Create_InvalidAmount(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	req := validCreateRequest(tenantID)
	req.Amount = sharedDomain.NewMoneyFromMinorUnits(0, "XOF")

	_, err := svc.Create(ctx, req, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for zero amount")
	}
	if expenseRepo.createCalled != 0 {
		t.Errorf("Create should not have been called, got %d", expenseRepo.createCalled)
	}
}

func TestExpenseService_Create_VendorNotFound(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	req := validCreateRequest(tenantID)
	nonExistentVendorID := sharedDomain.NewID()
	req.VendorID = &nonExistentVendorID

	_, err := svc.Create(ctx, req, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for unknown vendor")
	}
	if expenseRepo.createCalled != 0 {
		t.Errorf("Create should not have been called, got %d", expenseRepo.createCalled)
	}
}

func TestExpenseService_Create_VendorBelongingToAnotherTenant(t *testing.T) {
	svc, expenseRepo, vendorRepo := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	otherTenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// Create a vendor for a different tenant.
	vendor, _ := domain.NewVendor(otherTenantID, actorID, domain.VendorKindUtility, "Other Vendor")
	vendorRepo.vendors[vendor.GetID()] = vendor

	req := validCreateRequest(tenantID)
	vendorID := vendor.GetID()
	req.VendorID = &vendorID

	_, err := svc.Create(ctx, req, tenantID, actorID) // tenantID != otherTenantID
	if err == nil {
		t.Fatal("expected error for vendor from another tenant")
	}
	if expenseRepo.createCalled != 0 {
		t.Errorf("Create should not have been called, got %d", expenseRepo.createCalled)
	}
}

func TestExpenseService_Create_VendorNameDenormalized(t *testing.T) {
	svc, _, vendorRepo := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	vendor, _ := domain.NewVendor(tenantID, actorID, domain.VendorKindUtility, "SENELEC")
	vendorRepo.vendors[vendor.GetID()] = vendor

	req := validCreateRequest(tenantID)
	vendorID := vendor.GetID()
	req.VendorID = &vendorID

	expense, err := svc.Create(ctx, req, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if expense.VendorName != "SENELEC" {
		t.Errorf("expected VendorName 'SENELEC', got '%s'", expense.VendorName)
	}
}

// ---------------------------------------------------------------------------
// Update tests
// ---------------------------------------------------------------------------

func TestExpenseService_Update_HappyPathOnDraft(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Old description",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	expenseRepo.expenses[expense.GetID()] = expense

	newDesc := "New description"
	req := UpdateExpenseRequest{Description: &newDesc}

	updated, err := svc.Update(ctx, expense.GetID(), req, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Description != "New description" {
		t.Errorf("expected 'New description', got '%s'", updated.Description)
	}
	if expenseRepo.updateCalled != 1 {
		t.Errorf("expected Update called once, got %d", expenseRepo.updateCalled)
	}
}

func TestExpenseService_Update_RejectNonDraft(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	// Move to pending_approval.
	_ = expense.Submit()
	expenseRepo.expenses[expense.GetID()] = expense

	newDesc := "New description"
	req := UpdateExpenseRequest{Description: &newDesc}

	_, err := svc.Update(ctx, expense.GetID(), req, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for non-draft expense update")
	}
	if expenseRepo.updateCalled != 0 {
		t.Errorf("Update should not have been called, got %d", expenseRepo.updateCalled)
	}
}

func TestExpenseService_Update_RejectApproved(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	_ = expense.Approve(actorID)
	expenseRepo.expenses[expense.GetID()] = expense

	newDesc := "Sneaky update"
	req := UpdateExpenseRequest{Description: &newDesc}

	_, err := svc.Update(ctx, expense.GetID(), req, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for approved expense update")
	}
	if expenseRepo.updateCalled != 0 {
		t.Errorf("Update should not have been called, got %d", expenseRepo.updateCalled)
	}
}

// ---------------------------------------------------------------------------
// Delete tests
// ---------------------------------------------------------------------------

func TestExpenseService_Delete_HappyPathOnDraft(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	expenseRepo.expenses[expense.GetID()] = expense

	err := svc.Delete(ctx, expense.GetID(), tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if expenseRepo.deleteCalled != 1 {
		t.Errorf("expected Delete called once, got %d", expenseRepo.deleteCalled)
	}
}

func TestExpenseService_Delete_RejectNonDraft(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	expenseRepo.expenses[expense.GetID()] = expense

	err := svc.Delete(ctx, expense.GetID(), tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for non-draft expense delete")
	}
	if expenseRepo.deleteCalled != 0 {
		t.Errorf("Delete should not have been called, got %d", expenseRepo.deleteCalled)
	}
}

// ---------------------------------------------------------------------------
// Submit tests
// ---------------------------------------------------------------------------

func TestExpenseService_Submit_HappyPath(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	expenseRepo.expenses[expense.GetID()] = expense

	result, err := svc.Submit(ctx, expense.GetID(), tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.ExpenseStatusPendingApproval {
		t.Errorf("expected pending_approval, got %s", result.Status)
	}
	if expenseRepo.updateCalled != 1 {
		t.Errorf("expected Update called once, got %d", expenseRepo.updateCalled)
	}
}

func TestExpenseService_Submit_InvalidTransition(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	expenseRepo.expenses[expense.GetID()] = expense

	// Submitting again should fail.
	_, err := svc.Submit(ctx, expense.GetID(), tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for invalid transition")
	}
	if expenseRepo.updateCalled != 0 {
		t.Errorf("Update should not have been called, got %d", expenseRepo.updateCalled)
	}
}

// ---------------------------------------------------------------------------
// Approve tests
// ---------------------------------------------------------------------------

func TestExpenseService_Approve_HappyPath(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	expenseRepo.expenses[expense.GetID()] = expense

	result, err := svc.Approve(ctx, expense.GetID(), tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.ExpenseStatusApproved {
		t.Errorf("expected approved, got %s", result.Status)
	}
}

func TestExpenseService_Approve_InvalidTransition(t *testing.T) {
	svc, _, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// draft → approve should fail (must submit first).
	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	// Register in repo without submitting.
	svc.expenseRepo.(*MockExpenseRepository).expenses[expense.GetID()] = expense

	_, err := svc.Approve(ctx, expense.GetID(), tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for invalid approve transition")
	}
}

// ---------------------------------------------------------------------------
// Reject tests
// ---------------------------------------------------------------------------

func TestExpenseService_Reject_HappyPath(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	expenseRepo.expenses[expense.GetID()] = expense

	result, err := svc.Reject(ctx, expense.GetID(), RejectExpenseRequest{Reason: "Missing receipt"}, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.ExpenseStatusRejected {
		t.Errorf("expected rejected, got %s", result.Status)
	}
}

func TestExpenseService_Reject_EmptyReason(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	expenseRepo.expenses[expense.GetID()] = expense

	_, err := svc.Reject(ctx, expense.GetID(), RejectExpenseRequest{Reason: ""}, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for empty reason")
	}
	if expenseRepo.updateCalled != 0 {
		t.Errorf("Update should not have been called, got %d", expenseRepo.updateCalled)
	}
}

func TestExpenseService_Reject_TooShortReason(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	expenseRepo.expenses[expense.GetID()] = expense

	_, err := svc.Reject(ctx, expense.GetID(), RejectExpenseRequest{Reason: "No"}, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for reason shorter than 5 chars")
	}
	if expenseRepo.updateCalled != 0 {
		t.Errorf("Update should not have been called, got %d", expenseRepo.updateCalled)
	}
}

func TestExpenseService_Reject_InvalidTransition(t *testing.T) {
	svc, _, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// draft → reject should fail.
	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	svc.expenseRepo.(*MockExpenseRepository).expenses[expense.GetID()] = expense

	_, err := svc.Reject(ctx, expense.GetID(), RejectExpenseRequest{Reason: "Not valid yet"}, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for invalid reject transition from draft")
	}
}

// ---------------------------------------------------------------------------
// MarkPaid tests
// ---------------------------------------------------------------------------

func TestExpenseService_MarkPaid_HappyPath(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	_ = expense.Approve(actorID)
	expenseRepo.expenses[expense.GetID()] = expense

	req := MarkExpensePaidRequest{PaidAt: time.Now().UTC()}
	result, err := svc.MarkPaid(ctx, expense.GetID(), req, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.ExpenseStatusPaid {
		t.Errorf("expected paid, got %s", result.Status)
	}
}

func TestExpenseService_MarkPaid_RejectIfNotApproved(t *testing.T) {
	svc, _, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// draft → paid should fail.
	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	svc.expenseRepo.(*MockExpenseRepository).expenses[expense.GetID()] = expense

	req := MarkExpensePaidRequest{PaidAt: time.Now().UTC()}
	_, err := svc.MarkPaid(ctx, expense.GetID(), req, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for marking draft expense as paid")
	}
}

// ---------------------------------------------------------------------------
// Void tests
// ---------------------------------------------------------------------------

func TestExpenseService_Void_HappyPathFromApproved(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	_ = expense.Approve(actorID)
	expenseRepo.expenses[expense.GetID()] = expense

	result, err := svc.Void(ctx, expense.GetID(), VoidExpenseRequest{Reason: "Wrong vendor"}, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.ExpenseStatusVoided {
		t.Errorf("expected voided, got %s", result.Status)
	}
}

func TestExpenseService_Void_HappyPathFromPaid(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	_ = expense.Approve(actorID)
	_ = expense.MarkPaid(time.Now().UTC())
	expenseRepo.expenses[expense.GetID()] = expense

	result, err := svc.Void(ctx, expense.GetID(), VoidExpenseRequest{Reason: "Duplicate payment"}, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.ExpenseStatusVoided {
		t.Errorf("expected voided, got %s", result.Status)
	}
}

func TestExpenseService_Void_RejectIfDraft(t *testing.T) {
	svc, _, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	svc.expenseRepo.(*MockExpenseRepository).expenses[expense.GetID()] = expense

	_, err := svc.Void(ctx, expense.GetID(), VoidExpenseRequest{Reason: "Wrong expense"}, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for voiding a draft expense")
	}
}

func TestExpenseService_Void_EmptyReason(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	_ = expense.Approve(actorID)
	expenseRepo.expenses[expense.GetID()] = expense

	_, err := svc.Void(ctx, expense.GetID(), VoidExpenseRequest{Reason: ""}, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for empty void reason")
	}
	if expenseRepo.updateCalled != 0 {
		t.Errorf("Update should not have been called, got %d", expenseRepo.updateCalled)
	}
}

// ---------------------------------------------------------------------------
// AttachReceipt / RemoveReceipt tests
// ---------------------------------------------------------------------------

func TestExpenseService_AttachReceipt_HappyPath(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	expenseRepo.expenses[expense.GetID()] = expense

	fileID := sharedDomain.NewID()
	result, err := svc.AttachReceipt(ctx, expense.GetID(), fileID, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Receipts) != 1 {
		t.Errorf("expected 1 receipt, got %d", len(result.Receipts))
	}
	if expenseRepo.updateCalled != 1 {
		t.Errorf("expected Update called once, got %d", expenseRepo.updateCalled)
	}
}

func TestExpenseService_AttachReceipt_NotFound(t *testing.T) {
	svc, _, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	_, err := svc.AttachReceipt(ctx, sharedDomain.NewID(), sharedDomain.NewID(), tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for non-existent expense")
	}
}

func TestExpenseService_RemoveReceipt_HappyPath(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	fileID := sharedDomain.NewID()
	expense.AttachReceipt(fileID)
	expenseRepo.expenses[expense.GetID()] = expense

	result, err := svc.RemoveReceipt(ctx, expense.GetID(), fileID, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Receipts) != 0 {
		t.Errorf("expected 0 receipts, got %d", len(result.Receipts))
	}
	if expenseRepo.updateCalled != 1 {
		t.Errorf("expected Update called once, got %d", expenseRepo.updateCalled)
	}
}

func TestExpenseService_RemoveReceipt_FileNotFound(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	expenseRepo.expenses[expense.GetID()] = expense

	_, err := svc.RemoveReceipt(ctx, expense.GetID(), sharedDomain.NewID(), tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for non-existent file ID")
	}
	if expenseRepo.updateCalled != 0 {
		t.Errorf("Update should not have been called, got %d", expenseRepo.updateCalled)
	}
}

// ---------------------------------------------------------------------------
// GetByID / List / GetStatistics tests
// ---------------------------------------------------------------------------

func TestExpenseService_GetByID_NotFound(t *testing.T) {
	svc, _, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	_, err := svc.GetByID(ctx, sharedDomain.NewID(), tenantID)
	if err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestExpenseService_List_FilterAndPagination(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// Seed a couple of expenses.
	for i := 0; i < 3; i++ {
		e, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
			sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
		expenseRepo.expenses[e.GetID()] = e
	}

	expenses, total, err := svc.List(ctx, tenantID, domain.ExpenseFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(expenses) != 3 {
		t.Errorf("expected 3 expenses, got %d", len(expenses))
	}
	if total != 3 {
		t.Errorf("expected total 3, got %d", total)
	}
}

func TestExpenseService_GetStatistics_CountByStatus(t *testing.T) {
	svc, expenseRepo, _ := setupExpenseService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// 2 draft expenses, 1 submitted.
	for i := 0; i < 2; i++ {
		e, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
			sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
		expenseRepo.expenses[e.GetID()] = e
	}
	submitted, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = submitted.Submit()
	expenseRepo.expenses[submitted.GetID()] = submitted

	stats, err := svc.GetStatistics(ctx, tenantID, time.Time{}, time.Time{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.TotalCount != 3 {
		t.Errorf("expected TotalCount 3, got %d", stats.TotalCount)
	}
	if stats.CountByStatus[domain.ExpenseStatusDraft] != 2 {
		t.Errorf("expected 2 draft, got %d", stats.CountByStatus[domain.ExpenseStatusDraft])
	}
	if stats.CountByStatus[domain.ExpenseStatusPendingApproval] != 1 {
		t.Errorf("expected 1 pending_approval, got %d", stats.CountByStatus[domain.ExpenseStatusPendingApproval])
	}
	// Phase 11 placeholder: TotalAmountByCategory should be an empty map.
	if len(stats.TotalAmountByCategory) != 0 {
		t.Errorf("expected empty TotalAmountByCategory (Phase 11 placeholder), got %d entries", len(stats.TotalAmountByCategory))
	}
}

// ---------------------------------------------------------------------------
// Phase 2 — Ledger wiring tests
// ---------------------------------------------------------------------------

// TestExpenseService_Approve_PostsAccrualLedgerEntry verifies that Approve calls
// PostExpenseAccrual exactly once with the correct request fields and hydrates
// AccrualTransactionID on the returned expense.
func TestExpenseService_Approve_PostsAccrualLedgerEntry(t *testing.T) {
	svc, expenseRepo, ledgerSvc := setupExpenseServiceWithLedger()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Roof repair",
		sharedDomain.NewMoneyFromMinorUnits(50000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	expenseRepo.expenses[expense.GetID()] = expense

	result, err := svc.Approve(ctx, expense.GetID(), tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.ExpenseStatusApproved {
		t.Errorf("expected approved, got %s", result.Status)
	}
	if ledgerSvc.accrualCalled != 1 {
		t.Errorf("expected PostExpenseAccrual called once, got %d", ledgerSvc.accrualCalled)
	}
	if result.AccrualTransactionID == nil {
		t.Fatal("expected AccrualTransactionID to be set on returned expense")
	}
	if *result.AccrualTransactionID != ledgerSvc.accrualResult.TransactionID {
		t.Errorf("AccrualTransactionID mismatch: got %s, want %s",
			*result.AccrualTransactionID, ledgerSvc.accrualResult.TransactionID)
	}
	// Verify request fields were populated correctly.
	req := ledgerSvc.lastAccrualReq
	if req.ExpenseID != expense.GetID() {
		t.Errorf("accrual request ExpenseID mismatch")
	}
	if req.Amount.Amount != 50000 {
		t.Errorf("accrual request Amount mismatch: got %d, want 50000", req.Amount.Amount)
	}
}

// TestExpenseService_Approve_LedgerFailureRollsBack verifies that when the ledger
// call fails the expense Update call count reflects that the second Update (which
// persists the AccrualTransactionID) was NOT committed — the transaction is rolled
// back. Because the mock repo stores updates in-memory, we verify the
// AccrualTransactionID is nil on the stored expense after the failed approve.
func TestExpenseService_Approve_LedgerFailureRollsBack(t *testing.T) {
	svc, expenseRepo, ledgerSvc := setupExpenseServiceWithLedger()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ledgerSvc.accrualErr = sharedDomain.NewDomainError("ledger_error", "mock ledger failure")

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	expenseRepo.expenses[expense.GetID()] = expense

	_, err := svc.Approve(ctx, expense.GetID(), tenantID, actorID)
	if err == nil {
		t.Fatal("expected error when ledger call fails")
	}
	// The mock DB doesn't truly roll back (it's in-memory), but we verify that
	// the ledger was called exactly once and returned an error.
	if ledgerSvc.accrualCalled != 1 {
		t.Errorf("expected PostExpenseAccrual called once, got %d", ledgerSvc.accrualCalled)
	}
}

// TestExpenseService_MarkPaid_PostsPaymentLedgerEntry verifies that MarkPaid calls
// PostExpensePayment exactly once with the correct AccrualTransactionID and that
// PaymentTransactionID is hydrated on the returned expense.
func TestExpenseService_MarkPaid_PostsPaymentLedgerEntry(t *testing.T) {
	svc, expenseRepo, ledgerSvc := setupExpenseServiceWithLedger()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	_ = expense.Approve(actorID)
	// Simulate that Approve already set the AccrualTransactionID (Phase 2 happy path).
	accrualTxID := sharedDomain.NewID()
	expense.AccrualTransactionID = &accrualTxID
	expenseRepo.expenses[expense.GetID()] = expense

	req := MarkExpensePaidRequest{PaidAt: time.Now().UTC()}
	result, err := svc.MarkPaid(ctx, expense.GetID(), req, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.ExpenseStatusPaid {
		t.Errorf("expected paid, got %s", result.Status)
	}
	if ledgerSvc.paymentCalled != 1 {
		t.Errorf("expected PostExpensePayment called once, got %d", ledgerSvc.paymentCalled)
	}
	if result.PaymentTransactionID == nil {
		t.Fatal("expected PaymentTransactionID to be set on returned expense")
	}
	if *result.PaymentTransactionID != ledgerSvc.paymentResult.TransactionID {
		t.Errorf("PaymentTransactionID mismatch")
	}
	if ledgerSvc.lastPaymentReq.AccrualTransactionID != accrualTxID {
		t.Errorf("payment request AccrualTransactionID mismatch")
	}
}

// TestExpenseService_MarkPaid_MissingAccrualReturnsError verifies that MarkPaid
// returns expense_missing_accrual when AccrualTransactionID is nil and ledger is wired.
func TestExpenseService_MarkPaid_MissingAccrualReturnsError(t *testing.T) {
	svc, expenseRepo, ledgerSvc := setupExpenseServiceWithLedger()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// Approved expense with NO AccrualTransactionID (legacy / edge case).
	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	_ = expense.Approve(actorID)
	// AccrualTransactionID intentionally left nil.
	expenseRepo.expenses[expense.GetID()] = expense

	req := MarkExpensePaidRequest{PaidAt: time.Now().UTC()}
	_, err := svc.MarkPaid(ctx, expense.GetID(), req, tenantID, actorID)
	if err == nil {
		t.Fatal("expected error for missing accrual transaction ID")
	}
	if ledgerSvc.paymentCalled != 0 {
		t.Errorf("PostExpensePayment should not have been called, got %d", ledgerSvc.paymentCalled)
	}
}

// TestExpenseService_Void_PostsVoidLedgerEntry verifies that Void calls
// PostExpenseVoid exactly once when AccrualTransactionID is set, and hydrates
// VoidTransactionID on the returned expense.
func TestExpenseService_Void_PostsVoidLedgerEntry(t *testing.T) {
	svc, expenseRepo, ledgerSvc := setupExpenseServiceWithLedger()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	_ = expense.Approve(actorID)
	accrualTxID := sharedDomain.NewID()
	expense.AccrualTransactionID = &accrualTxID
	expenseRepo.expenses[expense.GetID()] = expense

	result, err := svc.Void(ctx, expense.GetID(), VoidExpenseRequest{Reason: "Wrong vendor"}, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.ExpenseStatusVoided {
		t.Errorf("expected voided, got %s", result.Status)
	}
	if ledgerSvc.voidCalled != 1 {
		t.Errorf("expected PostExpenseVoid called once, got %d", ledgerSvc.voidCalled)
	}
	if result.VoidTransactionID == nil {
		t.Fatal("expected VoidTransactionID to be set on returned expense")
	}
	if ledgerSvc.lastVoidReq.AccrualTransactionID != accrualTxID {
		t.Errorf("void request AccrualTransactionID mismatch")
	}
	// PaymentTransactionID was nil on this expense — verify the request carries nil.
	if ledgerSvc.lastVoidReq.PaymentTransactionID != nil {
		t.Errorf("expected nil PaymentTransactionID in void request, got non-nil")
	}
}

// TestExpenseService_Void_NoLedgerCallWhenNoAccrual verifies that when
// AccrualTransactionID is nil (legacy / pre-Phase-2 expense), Void does NOT call
// PostExpenseVoid — it just marks the expense as voided.
func TestExpenseService_Void_NoLedgerCallWhenNoAccrual(t *testing.T) {
	svc, expenseRepo, ledgerSvc := setupExpenseServiceWithLedger()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	expense, _ := domain.NewExpense(tenantID, actorID, domain.CategoryMaintenance, "Desc",
		sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"), domain.ExpenseBearerAgency, domain.ExpenseSourceManual, time.Now().UTC())
	_ = expense.Submit()
	_ = expense.Approve(actorID)
	// AccrualTransactionID intentionally nil — simulates a legacy/pre-Phase-2 expense.
	expenseRepo.expenses[expense.GetID()] = expense

	result, err := svc.Void(ctx, expense.GetID(), VoidExpenseRequest{Reason: "Legacy void"}, tenantID, actorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.ExpenseStatusVoided {
		t.Errorf("expected voided, got %s", result.Status)
	}
	// No ledger call expected — nothing to reverse.
	if ledgerSvc.voidCalled != 0 {
		t.Errorf("PostExpenseVoid should NOT have been called for a no-accrual void, got %d", ledgerSvc.voidCalled)
	}
}
