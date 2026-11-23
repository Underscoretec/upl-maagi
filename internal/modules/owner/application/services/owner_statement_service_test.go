package services

import (
	"context"
	"fmt"
	"testing"
	"time"


	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// ========== Mock Implementations ==========

type MockOwnerRepository struct {
	owners             map[domain.ID]*ownerDomain.Owner
	propertyOwners     map[domain.ID][]ownerDomain.Owner  // Map of propertyID -> owners
	propertyOwnerships []ownerDomain.PropertyOwner       // List of property ownerships
	shouldFailGet      bool
}

func NewMockOwnerRepository() *MockOwnerRepository {
	return &MockOwnerRepository{
		owners:             make(map[domain.ID]*ownerDomain.Owner),
		propertyOwners:     make(map[domain.ID][]ownerDomain.Owner),
		propertyOwnerships: make([]ownerDomain.PropertyOwner, 0),
	}
}

func (m *MockOwnerRepository) Create(ctx context.Context, owner *ownerDomain.Owner) error {
	m.owners[owner.ID] = owner
	return nil
}

func (m *MockOwnerRepository) GetByID(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.Owner, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get owner")
	}
	owner, exists := m.owners[ownerID]
	if !exists {
		return nil, domain.NewDomainError("not_found", "Owner not found")
	}
	return owner, nil
}

func (m *MockOwnerRepository) Update(ctx context.Context, owner *ownerDomain.Owner) error {
	m.owners[owner.ID] = owner
	return nil
}

func (m *MockOwnerRepository) Delete(ctx context.Context, tenantID, ownerID domain.ID) error {
	delete(m.owners, ownerID)
	return nil
}

func (m *MockOwnerRepository) List(ctx context.Context, tenantID domain.ID, filters ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	var result []ownerDomain.Owner
	for _, owner := range m.owners {
		if owner.TenantID == tenantID {
			result = append(result, *owner)
		}
	}
	return &ownerDomain.PaginatedOwners{
		Owners: result,
		Total:  int64(len(result)),
	}, nil
}

func (m *MockOwnerRepository) GetByEmail(ctx context.Context, tenantID domain.ID, email string) (*ownerDomain.Owner, error) {
	for _, owner := range m.owners {
		if owner.TenantID == tenantID && owner.Email == email {
			return owner, nil
		}
	}
	return nil, domain.NewDomainError("not_found", "Owner not found")
}

func (m *MockOwnerRepository) GetByEmailOrOriginalEmail(ctx context.Context, tenantID domain.ID, email string) (*ownerDomain.Owner, error) {
	// Simple implementation - check email field only for mock purposes
	return m.GetByEmail(ctx, tenantID, email)
}

func (m *MockOwnerRepository) GetByOwnerCode(ctx context.Context, tenantID domain.ID, ownerCode string) (*ownerDomain.Owner, error) {
	for _, owner := range m.owners {
		if owner.TenantID == tenantID && owner.OwnerCode != nil && *owner.OwnerCode == ownerCode {
			return owner, nil
		}
	}
	return nil, domain.NewDomainError("not_found", "Owner not found")
}

func (m *MockOwnerRepository) GetByPhone(ctx context.Context, tenantID domain.ID, phone string) (*ownerDomain.Owner, error) {
	for _, owner := range m.owners {
		if owner.TenantID == tenantID && owner.Phone == phone {
			return owner, nil
		}
	}
	return nil, domain.NewDomainError("not_found", "Owner not found")
}

func (m *MockOwnerRepository) GetByUserID(ctx context.Context, tenantID, userID domain.ID) (*ownerDomain.Owner, error) {
	for _, owner := range m.owners {
		if owner.TenantID == tenantID && owner.UserID != nil && *owner.UserID == userID {
			return owner, nil
		}
	}
	return nil, domain.NewDomainError("not_found", "Owner not found")
}

func (m *MockOwnerRepository) OwnerCodeExists(ctx context.Context, tenantID domain.ID, ownerCode string) (bool, error) {
	for _, owner := range m.owners {
		if owner.TenantID == tenantID && owner.OwnerCode != nil && *owner.OwnerCode == ownerCode {
			return true, nil
		}
	}
	return false, nil
}

// Bank account operations
func (m *MockOwnerRepository) CreateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	return nil
}

func (m *MockOwnerRepository) UpdateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	return nil
}

func (m *MockOwnerRepository) DeleteBankAccount(ctx context.Context, tenantID, accountID domain.ID) error {
	return nil
}

func (m *MockOwnerRepository) GetBankAccounts(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.BankAccount, error) {
	return nil, nil
}

func (m *MockOwnerRepository) SetPrimaryBankAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID) error {
	return nil
}

// Document operations
func (m *MockOwnerRepository) CreateDocument(ctx context.Context, document *ownerDomain.Document) error {
	return nil
}

func (m *MockOwnerRepository) UpdateDocument(ctx context.Context, document *ownerDomain.Document) error {
	return nil
}

func (m *MockOwnerRepository) DeleteDocument(ctx context.Context, tenantID, documentID domain.ID) error {
	return nil
}

// Insurance operations
func (m *MockOwnerRepository) CreateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	return nil
}

func (m *MockOwnerRepository) UpdateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	return nil
}

func (m *MockOwnerRepository) DeleteInsurance(ctx context.Context, tenantID, insuranceID domain.ID) error {
	return nil
}

func (m *MockOwnerRepository) GetInsurances(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.Insurance, error) {
	return nil, nil
}

func (m *MockOwnerRepository) GetExpiringInsurances(ctx context.Context, tenantID domain.ID, days int) ([]ownerDomain.Insurance, error) {
	return nil, nil
}

// Property ownership operations
func (m *MockOwnerRepository) CreatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	return nil
}

func (m *MockOwnerRepository) UpdatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	return nil
}

func (m *MockOwnerRepository) DeletePropertyOwnership(ctx context.Context, tenantID, propertyOwnershipID domain.ID) error {
	return nil
}

func (m *MockOwnerRepository) GetPropertyOwnerships(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.PropertyOwner, error) {
	// Return property ownerships for the specified owner
	var result []ownerDomain.PropertyOwner
	for _, po := range m.propertyOwnerships {
		if po.OwnerID == ownerID {
			result = append(result, po)
		}
	}
	return result, nil
}

func (m *MockOwnerRepository) GetOwnersByProperty(ctx context.Context, tenantID, propertyID domain.ID) ([]ownerDomain.Owner, error) {
	// Return owners from the propertyOwners map
	if owners, exists := m.propertyOwners[propertyID]; exists {
		return owners, nil
	}
	return []ownerDomain.Owner{}, nil
}

func (m *MockOwnerRepository) GetDocuments(ctx context.Context, tenantID, ownerID domain.ID, documentType string) ([]ownerDomain.Document, error) {
	return nil, nil
}

func (m *MockOwnerRepository) GetExpiringDocuments(ctx context.Context, tenantID domain.ID, days int) ([]ownerDomain.Document, error) {
	return nil, nil
}

func (m *MockOwnerRepository) LinkUserByEmail(ctx context.Context, tenantID, userID domain.ID, email string) (int, error) {
	return 0, nil
}

type MockFinancialRepository struct {
	statements        map[domain.ID]*ownerDomain.OwnerStatement
	shouldFailCreate  bool
	shouldFailGet     bool
	shouldFailUpdate  bool
}

func NewMockFinancialRepository() *MockFinancialRepository {
	return &MockFinancialRepository{
		statements: make(map[domain.ID]*ownerDomain.OwnerStatement),
	}
}

func (m *MockFinancialRepository) CreateStatement(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	if m.shouldFailCreate {
		return domain.NewDomainError("create_failed", "Failed to create statement")
	}
	m.statements[statement.ID] = statement
	return nil
}

func (m *MockFinancialRepository) GetStatementByID(ctx context.Context, tenantID, statementID domain.ID) (*ownerDomain.OwnerStatement, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get statement")
	}
	statement, exists := m.statements[statementID]
	if !exists {
		return nil, domain.NewDomainError("not_found", "Statement not found")
	}
	return statement, nil
}

func (m *MockFinancialRepository) UpdateStatement(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	if m.shouldFailUpdate {
		return domain.NewDomainError("update_failed", "Failed to update statement")
	}
	m.statements[statement.ID] = statement
	return nil
}

func (m *MockFinancialRepository) UpdateStatementDocumentPath(ctx context.Context, statementID domain.ID, documentPath string) error {
	if stmt, ok := m.statements[statementID]; ok {
		stmt.DocumentPath = documentPath
		return nil
	}
	return domain.NewDomainError("not_found", "Statement not found")
}

func (m *MockFinancialRepository) DeleteStatement(ctx context.Context, tenantID, ownerID, statementID domain.ID) error {
	delete(m.statements, statementID)
	return nil
}

func (m *MockFinancialRepository) GetStatementsByTenant(ctx context.Context, tenantID domain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
	var result []ownerDomain.OwnerStatement
	for _, statement := range m.statements {
		if statement.TenantID == tenantID {
			result = append(result, *statement)
		}
	}
	return &ownerDomain.PaginatedStatements{
		Statements: result,
		Total:      int64(len(result)),
		Page:       filters.Page,
		Limit:      filters.Limit,
	}, nil
}

func (m *MockFinancialRepository) GetStatementsByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
	var result []ownerDomain.OwnerStatement
	for _, statement := range m.statements {
		if statement.TenantID == tenantID && statement.OwnerID == ownerID {
			// Apply period filtering if provided
			if filters.PeriodStart != nil && filters.PeriodEnd != nil {
				// Check if statement overlaps with the period
				// A statement overlaps if: start_date <= period_end AND end_date >= period_start
				if statement.Period.StartDate.After(*filters.PeriodEnd) || statement.Period.EndDate.Before(*filters.PeriodStart) {
					continue
				}
			} else if filters.PeriodStart != nil {
				if statement.Period.EndDate.Before(*filters.PeriodStart) {
					continue
				}
			} else if filters.PeriodEnd != nil {
				if statement.Period.StartDate.After(*filters.PeriodEnd) {
					continue
				}
			}
			result = append(result, *statement)
		}
	}
	return &ownerDomain.PaginatedStatements{
		Statements: result,
		Total:      int64(len(result)),
		Limit:      10,
	}, nil
}

func (m *MockFinancialRepository) GetStatementsByPeriod(ctx context.Context, tenantID domain.ID, period ownerDomain.StatementPeriod) ([]ownerDomain.OwnerStatement, error) {
	var result []ownerDomain.OwnerStatement
	for _, statement := range m.statements {
		if statement.TenantID == tenantID {
			result = append(result, *statement)
		}
	}
	return result, nil
}

func (m *MockFinancialRepository) GetPendingStatements(ctx context.Context, tenantID domain.ID) ([]ownerDomain.OwnerStatement, error) {
	var result []ownerDomain.OwnerStatement
	for _, statement := range m.statements {
		if statement.TenantID == tenantID && statement.Status == ownerDomain.StatementStatusDraft {
			result = append(result, *statement)
		}
	}
	return result, nil
}

// FindIssuedStatementForLeasePayment — stub; Wave 2 added this to the interface.
// Returns nil, nil (no statement found) so existing tests aren't affected.
func (m *MockFinancialRepository) FindIssuedStatementForLeasePayment(ctx context.Context, tenantID, leaseID domain.ID, paidDate time.Time) (*domain.ID, error) {
	return nil, nil
}

// Stub implementations for other Financial Repository methods
// Note: These methods are stubs and only return nil - they are not used by OwnerStatementService tests
func (m *MockFinancialRepository) RecordRentalIncome(ctx context.Context, income interface{}) error {
	return nil
}

func (m *MockFinancialRepository) CreateRentalIncome(ctx context.Context, income *ownerDomain.OwnerRentalIncome) error {
	// Add income to the statement's RentalIncomes collection
	if statement, exists := m.statements[income.StatementID]; exists {
		statement.RentalIncomes = append(statement.RentalIncomes, *income)
	}
	return nil
}

func (m *MockFinancialRepository) GetRentalIncomes(ctx context.Context, tenantID, statementID domain.ID) ([]ownerDomain.OwnerRentalIncome, error) {
	return nil, nil
}

func (m *MockFinancialRepository) RecordExpense(ctx context.Context, expense *ownerDomain.OwnerExpense) error {
	return nil
}

func (m *MockFinancialRepository) CreateExpense(ctx context.Context, expense *ownerDomain.OwnerExpense) error {
	// Add expense to the statement's Expenses collection
	if statement, exists := m.statements[expense.StatementID]; exists {
		statement.Expenses = append(statement.Expenses, *expense)
	}
	return nil
}

func (m *MockFinancialRepository) GetExpenses(ctx context.Context, tenantID, statementID domain.ID) ([]ownerDomain.OwnerExpense, error) {
	return nil, nil
}

func (m *MockFinancialRepository) ApproveExpense(ctx context.Context, tenantID, expenseID, approvedBy domain.ID) error {
	return nil
}

func (m *MockFinancialRepository) RecordAdjustment(ctx context.Context, adjustment *ownerDomain.OwnerAdjustment) error {
	return nil
}

func (m *MockFinancialRepository) ApproveAdjustment(ctx context.Context, tenantID, adjustmentID, approvedBy domain.ID) error {
	return nil
}

func (m *MockFinancialRepository) CreateAdjustment(ctx context.Context, adjustment *ownerDomain.OwnerAdjustment) error {
	// Add adjustment to the statement's Adjustments collection
	if statement, exists := m.statements[adjustment.StatementID]; exists {
		statement.Adjustments = append(statement.Adjustments, *adjustment)
	}
	return nil
}

func (m *MockFinancialRepository) GetAdjustments(ctx context.Context, tenantID, statementID domain.ID) ([]ownerDomain.OwnerAdjustment, error) {
	return nil, nil
}

func (m *MockFinancialRepository) GetRentalIncomesByPeriod(ctx context.Context, tenantID, ownerID domain.ID, startDate, endDate time.Time) ([]ownerDomain.OwnerRentalIncome, error) {
	return nil, nil
}

func (m *MockFinancialRepository) GetExpensesByPeriod(ctx context.Context, tenantID, ownerID domain.ID, startDate, endDate time.Time) ([]ownerDomain.OwnerExpense, error) {
	return nil, nil
}

func (m *MockFinancialRepository) GetAdjustmentsByPeriod(ctx context.Context, tenantID, ownerID domain.ID, startDate, endDate time.Time) ([]ownerDomain.OwnerAdjustment, error) {
	return nil, nil
}

func (m *MockFinancialRepository) GetOwnerBalance(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.OwnerBalance, error) {
	// Return a default balance for testing
	return &ownerDomain.OwnerBalance{
		OwnerID:                ownerID,
		CurrentBalance:         0.0,
		PendingIncome:          0.0,
		PendingExpenses:        0.0,
		TotalPropertiesManaged: 0,
		Currency:               "XOF",
	}, nil
}

func (m *MockFinancialRepository) GetOwnerFinancialSummary(ctx context.Context, tenantID, ownerID domain.ID, periodStart, periodEnd time.Time) (interface{}, error) {
	return nil, nil
}

func (m *MockFinancialRepository) GetPaymentWaveSchedule(ctx context.Context, tenantID domain.ID, month, year int) (interface{}, error) {
	return nil, nil
}

func (m *MockFinancialRepository) CreatePaymentWave(ctx context.Context, wave interface{}) error {
	return nil
}

func (m *MockFinancialRepository) ProcessPaymentWave(ctx context.Context, waveID, processedBy domain.ID) error {
	return nil
}

func (m *MockFinancialRepository) GetOwnerPaymentSchedule(ctx context.Context, tenantID, ownerID domain.ID) (interface{}, error) {
	return nil, nil
}

func (m *MockFinancialRepository) UpdateOwnerPaymentSchedule(ctx context.Context, schedule interface{}) error {
	return nil
}

func (m *MockFinancialRepository) CreatePaymentSchedule(ctx context.Context, schedule *ownerDomain.PaymentSchedule) error {
	return nil
}

func (m *MockFinancialRepository) GetPaymentSchedule(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.PaymentSchedule, error) {
	return nil, nil
}

func (m *MockFinancialRepository) UpdatePaymentSchedule(ctx context.Context, schedule *ownerDomain.PaymentSchedule) error {
	return nil
}

func (m *MockFinancialRepository) GetSchedulesDueForExecution(ctx context.Context, tenantID domain.ID, executionDate time.Time) ([]ownerDomain.PaymentSchedule, error) {
	return nil, nil
}

func (m *MockFinancialRepository) ProcessPaymentBatch(ctx context.Context, tenantID domain.ID, paymentBatch *ownerDomain.PaymentBatch) error {
	return nil
}

func (m *MockFinancialRepository) CreateTransferOrders(ctx context.Context, orders interface{}) error {
	return nil
}

func (m *MockFinancialRepository) GetTransferOrdersByBatch(ctx context.Context, tenantID, batchID domain.ID) (interface{}, error) {
	return nil, nil
}

func (m *MockFinancialRepository) GetPendingTransferOrders(ctx context.Context, tenantID domain.ID) (interface{}, error) {
	return nil, nil
}

func (m *MockFinancialRepository) ApproveTransferOrder(ctx context.Context, orderID, approvedBy domain.ID) error {
	return nil
}

func (m *MockFinancialRepository) ExecuteTransferOrder(ctx context.Context, orderID, executedBy domain.ID, referenceNumber string) error {
	return nil
}

type MockEventBus struct {
	publishedEvents []domain.DomainEvent
}

func NewMockEventBus() *MockEventBus {
	return &MockEventBus{
		publishedEvents: make([]domain.DomainEvent, 0),
	}
}

func (m *MockEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	m.publishedEvents = append(m.publishedEvents, event)
	return nil
}

func (m *MockEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	return nil
}

func (m *MockEventBus) Close() error {
	return nil
}

type MockLogger struct {
	logs []string
}

func NewMockLogger() *MockLogger {
	return &MockLogger{
		logs: make([]string, 0),
	}
}

func (m *MockLogger) Info(message string, fields ...domain.Field) {
	m.logs = append(m.logs, fmt.Sprintf("INFO: %s", message))
}

func (m *MockLogger) Error(message string, fields ...domain.Field) {
	m.logs = append(m.logs, fmt.Sprintf("ERROR: %s", message))
}

func (m *MockLogger) Warn(message string, fields ...domain.Field) {
	m.logs = append(m.logs, fmt.Sprintf("WARN: %s", message))
}

func (m *MockLogger) Debug(message string, fields ...domain.Field) {
	m.logs = append(m.logs, fmt.Sprintf("DEBUG: %s", message))
}

func (m *MockLogger) Fatal(message string, fields ...domain.Field) {
	m.logs = append(m.logs, fmt.Sprintf("FATAL: %s", message))
}

func (m *MockLogger) With(fields ...domain.Field) domain.Logger {
	return m
}

// ========== Test Setup ==========

// mockStatementPersister is the unit-test StatementPersister: it delegates writes
// to the in-memory mock financial repo (mirroring the prior GORM tx_writer, whose
// repo WAS the mock), so the lifecycle service tests run with no database. The real
// pgx *OwnerStatementTxWriter is covered by the Testbed integration tests.
type mockStatementPersister struct{ repo ownerDomain.FinancialRepository }

func (m *mockStatementPersister) UpdateStatementWithEvents(ctx context.Context, s *ownerDomain.OwnerStatement) error {
	if err := m.repo.UpdateStatement(ctx, s); err != nil {
		return err
	}
	s.ClearEvents()
	return nil
}
func (m *mockStatementPersister) FlushEvents(ctx context.Context, s *ownerDomain.OwnerStatement) error {
	s.ClearEvents()
	return nil
}
func (m *mockStatementPersister) PersistSupersede(ctx context.Context, original, revision *ownerDomain.OwnerStatement) error {
	if err := m.repo.UpdateStatement(ctx, original); err != nil {
		return err
	}
	if err := m.repo.CreateStatement(ctx, revision); err != nil {
		return err
	}
	original.ClearEvents()
	return nil
}
func (m *mockStatementPersister) UpdateDocumentPathBackground(ctx context.Context, tenantID, statementID domain.ID, documentPath string) error {
	return m.repo.UpdateStatementDocumentPath(ctx, statementID, documentPath)
}

func setupStatementService() (*OwnerStatementService, *MockFinancialRepository, *MockOwnerRepository, *MockEventBus, *MockLogger) {
	financialRepo := NewMockFinancialRepository()
	ownerRepo := NewMockOwnerRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	// Outbox writes go to an in-memory fake (no DB needed).
	outboxStore := outboxtest.NewFake()

	service := NewOwnerStatementService(financialRepo, ownerRepo, eventBus, logger, &mockStatementPersister{repo: financialRepo}, mockStatementReader{}, outboxStore, nil)
	return service, financialRepo, ownerRepo, eventBus, logger
}

func createTestOwner(ownerRepo *MockOwnerRepository, tenantID, ownerID domain.ID) *ownerDomain.Owner {
	owner := &ownerDomain.Owner{
		ID:                      ownerID,
		TenantID:                tenantID,
		FirstName:               "John",
		LastName:                "Doe",
		Email:                   "john.doe@example.com",
		Phone:                   "+221701234567",
		TaxManagementPreference: string(ownerDomain.TaxManagementAgency),
	}
	ownerRepo.Create(context.Background(), owner)
	return owner
}

// ========== Tests ==========

func TestOwnerStatementService_GenerateStatement(t *testing.T) {
	service, financialRepo, ownerRepo, eventBus, logger := setupStatementService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	now := time.Now()
	request := GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: now.AddDate(0, -1, 0),
			EndDate:   now,
			Month:     int(now.Month()),
			Year:      now.Year(),
		},
		Currency:    "XOF",
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
	}

	response, err := service.GenerateStatement(ctx, request)

	if err != nil {
		t.Fatalf("GenerateStatement() unexpected error = %v", err)
	}

	if response == nil {
		t.Fatal("GenerateStatement() returned nil response")
	}

	if response.Statement == nil {
		t.Fatal("GenerateStatement() returned nil statement")
	}

	// Verify statement properties
	statement := response.Statement
	if statement.OwnerID != ownerID {
		t.Errorf("GenerateStatement() ownerID = %v, want %v", statement.OwnerID, ownerID)
	}

	if statement.OwnerName != "John Doe" {
		t.Errorf("GenerateStatement() ownerName = %v, want %v", statement.OwnerName, "John Doe")
	}

	if statement.OwnerEmail != "john.doe@example.com" {
		t.Errorf("GenerateStatement() ownerEmail = %v, want %v", statement.OwnerEmail, "john.doe@example.com")
	}

	if statement.StatementType != ownerDomain.StatementTypeMonthly {
		t.Errorf("GenerateStatement() statementType = %v, want %v", statement.StatementType, ownerDomain.StatementTypeMonthly)
	}

	// Currency is stored in Money fields (GrossRentalIncome, etc.), not as a separate field
	if statement.AmountDue.Currency != "XOF" {
		t.Errorf("GenerateStatement() currency = %v, want XOF", statement.AmountDue.Currency)
	}

	if statement.Status != ownerDomain.StatementStatusIssued {
		t.Errorf("GenerateStatement() status = %v, want %v", statement.Status, ownerDomain.StatementStatusIssued)
	}

	// Check that statement was saved
	savedStatement, exists := financialRepo.statements[statement.ID]
	if !exists {
		t.Error("GenerateStatement() statement was not saved to repository")
	}

	if savedStatement.ID != statement.ID {
		t.Errorf("GenerateStatement() saved statement ID = %v, want %v", savedStatement.ID, statement.ID)
	}

	// Note: Event publishing is optional and depends on service implementation
	// Just log for debugging if events were published
	if len(eventBus.publishedEvents) > 0 {
		t.Logf("GenerateStatement() published %d events", len(eventBus.publishedEvents))
	}

	// Note: Logging is optional and depends on service implementation
	// Just log for debugging if logs were created
	if len(logger.logs) > 0 {
		t.Logf("GenerateStatement() created %d logs", len(logger.logs))
	}
}

func TestOwnerStatementService_GenerateStatement_ValidationErrors(t *testing.T) {
	service, _, ownerRepo, _, _ := setupStatementService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	tests := []struct {
		name    string
		request GenerateStatementRequest
		wantErr bool
	}{
		{
			name: "missing_owner_id",
			request: GenerateStatementRequest{
				StatementType: ownerDomain.StatementTypeMonthly,
				Period: ownerDomain.StatementPeriod{
					StartDate: time.Now().AddDate(0, -1, 0),
					EndDate:   time.Now(),
				},
				TenantID:    tenantID,
				GeneratedBy: generatedBy,
			},
			wantErr: true,
		},
		{
			name: "missing_tenant_id",
			request: GenerateStatementRequest{
				OwnerID:       ownerID,
				StatementType: ownerDomain.StatementTypeMonthly,
				Period: ownerDomain.StatementPeriod{
					StartDate: time.Now().AddDate(0, -1, 0),
					EndDate:   time.Now(),
				},
				GeneratedBy: generatedBy,
			},
			wantErr: true,
		},
		{
			name: "missing_generated_by",
			request: GenerateStatementRequest{
				OwnerID:       ownerID,
				StatementType: ownerDomain.StatementTypeMonthly,
				Period: ownerDomain.StatementPeriod{
					StartDate: time.Now().AddDate(0, -1, 0),
					EndDate:   time.Now(),
				},
				TenantID: tenantID,
			},
			wantErr: true,
		},
		{
			name: "missing_statement_type",
			request: GenerateStatementRequest{
				OwnerID: ownerID,
				Period: ownerDomain.StatementPeriod{
					StartDate: time.Now().AddDate(0, -1, 0),
					EndDate:   time.Now(),
				},
				TenantID:    tenantID,
				GeneratedBy: generatedBy,
			},
			wantErr: true,
		},
		{
			name: "invalid_period",
			request: GenerateStatementRequest{
				OwnerID:       ownerID,
				StatementType: ownerDomain.StatementTypeMonthly,
				Period: ownerDomain.StatementPeriod{
					StartDate: time.Now(),
					EndDate:   time.Now().AddDate(0, -1, 0), // End before start
				},
				TenantID:    tenantID,
				GeneratedBy: generatedBy,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.GenerateStatement(ctx, tt.request)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateStatement() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestOwnerStatementService_GetStatement(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupStatementService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Generate a statement first
	request := GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     1,
		Year:      2024,
		},
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
	}

	response, err := service.GenerateStatement(ctx, request)
	if err != nil {
		t.Fatalf("Failed to generate statement: %v", err)
	}

	// Retrieve the statement
	statement, err := service.GetStatement(ctx, response.Statement.ID, tenantID)

	if err != nil {
		t.Errorf("GetStatement() unexpected error = %v", err)
		return
	}

	if statement == nil {
		t.Fatal("GetStatement() returned nil statement")
	}

	if statement.ID != response.Statement.ID {
		t.Errorf("GetStatement() ID = %v, want %v", statement.ID, response.Statement.ID)
	}

	// Test getting non-existent statement
	_, err = service.GetStatement(ctx, domain.NewID(), tenantID)
	if err == nil {
		t.Error("GetStatement() expected error for non-existent statement but got none")
	}

	// Test repository failure
	financialRepo.shouldFailGet = true
	_, err = service.GetStatement(ctx, response.Statement.ID, tenantID)
	if err == nil {
		t.Error("GetStatement() expected error for repository failure but got none")
	}
}

func TestOwnerStatementService_UpdateStatementStatus(t *testing.T) {
	service, _, ownerRepo, _, _ := setupStatementService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()
	changedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Generate a statement first
	request := GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     1,
		Year:      2024,
		},
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
	}

	response, err := service.GenerateStatement(ctx, request)
	if err != nil {
		t.Fatalf("Failed to generate statement: %v", err)
	}

	// Update status to sent
	updatedStatement, err := service.UpdateStatementStatus(
		ctx,
		response.Statement.ID,
		ownerDomain.StatementStatusSent,
		"Statement sent to owner",
		tenantID,
		changedBy,
	)

	if err != nil {
		t.Errorf("UpdateStatementStatus() unexpected error = %v", err)
		return
	}

	if updatedStatement.Status != ownerDomain.StatementStatusSent {
		t.Errorf("UpdateStatementStatus() status = %v, want %v", updatedStatement.Status, ownerDomain.StatementStatusSent)
	}
}

func TestOwnerStatementService_MarkStatementAsPaid(t *testing.T) {
	service, _, ownerRepo, _, _ := setupStatementService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()
	paymentID := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Generate a statement first
	request := GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     1,
		Year:      2024,
		},
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
	}

	response, err := service.GenerateStatement(ctx, request)
	if err != nil {
		t.Fatalf("Failed to generate statement: %v", err)
	}

	// First set the statement status to "sent" (required before marking as paid)
	_, err = service.UpdateStatementStatus(
		ctx,
		response.Statement.ID,
		ownerDomain.StatementStatusSent,
		"Statement sent to owner",
		tenantID,
		generatedBy,
	)
	if err != nil {
		t.Fatalf("Failed to update statement status: %v", err)
	}

	// Mark as paid
	paidStatement, err := service.MarkStatementAsPaid(
		ctx,
		response.Statement.ID,
		paymentID,
		"bank_transfer",
		"PAY123456",
		tenantID,
		generatedBy,
	)

	if err != nil {
		t.Errorf("MarkStatementAsPaid() unexpected error = %v", err)
		return
	}

	if paidStatement.Status != ownerDomain.StatementStatusPaid {
		t.Errorf("MarkStatementAsPaid() status = %v, want %v", paidStatement.Status, ownerDomain.StatementStatusPaid)
	}

	if paidStatement.PaymentID == nil || *paidStatement.PaymentID != paymentID {
		t.Errorf("MarkStatementAsPaid() paymentID not set correctly")
	}

	if paidStatement.PaidDate == nil {
		t.Error("MarkStatementAsPaid() paidDate was not set")
	}
}

func TestOwnerStatementService_GenerateBulkStatements(t *testing.T) {
	service, _, ownerRepo, _, _ := setupStatementService()

	ctx := context.Background()
	tenantID := domain.NewID()
	generatedBy := domain.NewID()

	// Create multiple test owners
	ownerIDs := []domain.ID{
		domain.NewID(),
		domain.NewID(),
		domain.NewID(),
	}

	for _, ownerID := range ownerIDs {
		createTestOwner(ownerRepo, tenantID, ownerID)
	}

	now := time.Now()
	request := BulkGenerateStatementRequest{
		OwnerIDs:      ownerIDs,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: now.AddDate(0, -1, 0),
			EndDate:   now,
			Month:     int(now.Month()),
			Year:      now.Year(),
		},
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
	}

	response, err := service.GenerateBulkStatements(ctx, request)

	if err != nil {
		t.Fatalf("GenerateBulkStatements() unexpected error = %v", err)
	}

	if response.TotalRequested != 3 {
		t.Errorf("GenerateBulkStatements() totalRequested = %v, want 3", response.TotalRequested)
	}

	if response.TotalGenerated != 3 {
		t.Errorf("GenerateBulkStatements() totalGenerated = %v, want 3", response.TotalGenerated)
	}

	if response.TotalFailed != 0 {
		t.Errorf("GenerateBulkStatements() totalFailed = %v, want 0", response.TotalFailed)
	}

	if len(response.Statements) != 3 {
		t.Errorf("GenerateBulkStatements() statements count = %v, want 3", len(response.Statements))
	}
}

func TestOwnerStatementService_DeliverStatement(t *testing.T) {
	service, _, ownerRepo, _, _ := setupStatementService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Generate a statement first
	generateRequest := GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     1,
		Year:      2024,
		},
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
	}

	response, err := service.GenerateStatement(ctx, generateRequest)
	if err != nil {
		t.Fatalf("Failed to generate statement: %v", err)
	}

	// Deliver the statement
	deliveryRequest := StatementDeliveryRequest{
		StatementID:    response.Statement.ID,
		DeliveryMethod: "email",
		RecipientEmail: "owner@example.com",
		Format:         "pdf",
		TenantID:       tenantID,
		DeliveredBy:    generatedBy,
	}

	deliveryStatus, err := service.DeliverStatement(ctx, deliveryRequest)

	if err != nil {
		t.Errorf("DeliverStatement() unexpected error = %v", err)
		return
	}

	if !deliveryStatus.Delivered {
		t.Error("DeliverStatement() delivered = false, want true")
	}

	if deliveryStatus.DeliveryMethod != "email" {
		t.Errorf("DeliverStatement() deliveryMethod = %v, want email", deliveryStatus.DeliveryMethod)
	}
}

func TestOwnerStatementService_GetOwnerStatements(t *testing.T) {
	service, _, ownerRepo, _, _ := setupStatementService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Generate multiple statements
	now := time.Now()
	for i := 0; i < 3; i++ {
		request := GenerateStatementRequest{
			OwnerID:       ownerID,
			StatementType: ownerDomain.StatementTypeMonthly,
			Period: ownerDomain.StatementPeriod{
				StartDate: now.AddDate(0, -i-1, 0),
				EndDate:   now.AddDate(0, -i, 0),
				Month:     int(now.Month()),
				Year:      now.Year(),
			},
			TenantID:    tenantID,
			GeneratedBy: generatedBy,
		}

		_, err := service.GenerateStatement(ctx, request)
		if err != nil {
			t.Fatalf("Failed to generate statement %d: %v", i+1, err)
		}
	}

	// Get owner statements
	filters := ownerDomain.StatementFilters{}
	paginatedStatements, err := service.GetOwnerStatements(ctx, ownerID, tenantID, filters)

	if err != nil {
		t.Errorf("GetOwnerStatements() unexpected error = %v", err)
		return
	}

	if paginatedStatements.Total != 3 {
		t.Errorf("GetOwnerStatements() total = %v, want 3", paginatedStatements.Total)
	}

	if len(paginatedStatements.Statements) != 3 {
		t.Errorf("GetOwnerStatements() statements count = %v, want 3", len(paginatedStatements.Statements))
	}
}

func TestOwnerStatementService_RepositoryFailures(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupStatementService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	request := GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
		},
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
	}

	// Test owner repository failure
	ownerRepo.shouldFailGet = true
	_, err := service.GenerateStatement(ctx, request)
	if err == nil {
		t.Error("GenerateStatement() expected error for owner repository failure but got none")
	}
	ownerRepo.shouldFailGet = false

	// Test financial repository create failure
	financialRepo.shouldFailCreate = true
	_, err = service.GenerateStatement(ctx, request)
	if err == nil {
		t.Error("GenerateStatement() expected error for create failure but got none")
	}
	financialRepo.shouldFailCreate = false

	// Generate a statement successfully
	response, err := service.GenerateStatement(ctx, request)
	if err != nil {
		t.Fatalf("Failed to generate statement: %v", err)
	}

	// Test get failure
	financialRepo.shouldFailGet = true
	_, err = service.GetStatement(ctx, response.Statement.ID, tenantID)
	if err == nil {
		t.Error("GetStatement() expected error for repository failure but got none")
	}
	financialRepo.shouldFailGet = false

	// Test update failure
	financialRepo.shouldFailUpdate = true
	_, err = service.UpdateStatementStatus(
		ctx,
		response.Statement.ID,
		ownerDomain.StatementStatusSent,
		"Test",
		tenantID,
		generatedBy,
	)
	if err == nil {
		t.Error("UpdateStatementStatus() expected error for update failure but got none")
	}
}

// mockStatementReader is the unit-test StatementReader — DB-free. ActiveLeasePropertyIDs
// is permissive (treats all as active); the real pgx reader is covered by Testbed tests.
type mockStatementReader struct{}

func (mockStatementReader) StatementExistsForBatchAndOwner(ctx context.Context, tenantID, batchID, ownerID domain.ID, periodStart time.Time) (bool, error) {
	return false, nil
}
func (mockStatementReader) ActiveLeasePropertyIDs(ctx context.Context, tenantID domain.ID, propertyIDs []string) ([]string, error) {
	return propertyIDs, nil
}
