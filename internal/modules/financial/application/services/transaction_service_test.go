package services

import (
	"context"
	"fmt"
	"testing"
	"time"


	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// Mock implementations for testing transaction service

type MockTransactionRepository struct {
	transactions     map[sharedDomain.ID]*domain.Transaction
	shouldFailGet    bool
	shouldFailCreate bool
	shouldFailUpdate bool
	// idempotencyIndex tracks idempotencyKey → transactionID for fast lookup
	idempotencyIndex map[string]sharedDomain.ID
}

func NewMockTransactionRepository() *MockTransactionRepository {
	return &MockTransactionRepository{
		transactions:     make(map[sharedDomain.ID]*domain.Transaction),
		idempotencyIndex: make(map[string]sharedDomain.ID),
	}
}

func (m *MockTransactionRepository) Create(ctx context.Context, transaction *domain.Transaction) error {
	if m.shouldFailCreate {
		return sharedDomain.NewDomainError("create_failed", "Failed to create transaction")
	}
	m.transactions[transaction.ID] = transaction
	if transaction.IdempotencyKey != nil && *transaction.IdempotencyKey != "" {
		m.idempotencyIndex[*transaction.IdempotencyKey] = transaction.ID
	}
	return nil
}

func (m *MockTransactionRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Transaction, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("get_failed", "Failed to get transaction")
	}
	transaction, exists := m.transactions[id]
	if !exists {
		return nil, sharedDomain.NewDomainError("not_found", "Transaction not found")
	}
	return transaction, nil
}

func (m *MockTransactionRepository) Update(ctx context.Context, transaction *domain.Transaction) error {
	if m.shouldFailUpdate {
		return sharedDomain.NewDomainError("update_failed", "Failed to update transaction")
	}
	m.transactions[transaction.ID] = transaction
	return nil
}

// Ctx-only pgx write-port siblings (TransactionPgxWriter). In tests they behave
// like their gorm counterparts — the fakeTxManager runs fn synchronously with no
// real tx, so there is nothing to enlist in.
func (m *MockTransactionRepository) CreateTransactionCtx(ctx context.Context, transaction *domain.Transaction) error {
	return m.Create(ctx, transaction)
}

func (m *MockTransactionRepository) UpdateTransactionCtx(ctx context.Context, transaction *domain.Transaction) error {
	return m.Update(ctx, transaction)
}

func (m *MockTransactionRepository) FindByIdempotencyKeyCtx(ctx context.Context, tenantID sharedDomain.ID, key string) (*domain.Transaction, error) {
	return m.FindByIdempotencyKey(ctx, tenantID, key)
}

func (m *MockTransactionRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return nil }

func (m *MockTransactionRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	var result []*domain.Transaction
	for _, transaction := range m.transactions {
		if transaction.TenantID == tenantID {
			result = append(result, transaction)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockTransactionRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	var result []*domain.Transaction
	for _, transaction := range m.transactions {
		if transaction.TenantID == tenantID && transaction.PropertyID == propertyID {
			result = append(result, transaction)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockTransactionRepository) GetByAgent(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	var result []*domain.Transaction
	for _, transaction := range m.transactions {
		if transaction.TenantID == tenantID && transaction.AgentID == agentID {
			result = append(result, transaction)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockTransactionRepository) GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	var result []*domain.Transaction
	for _, transaction := range m.transactions {
		if transaction.TenantID == tenantID && transaction.ClientID == clientID {
			result = append(result, transaction)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockTransactionRepository) GetByType(ctx context.Context, transactionType string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	var result []*domain.Transaction
	for _, transaction := range m.transactions {
		if transaction.TenantID == tenantID && transaction.TransactionType == transactionType {
			result = append(result, transaction)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockTransactionRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Transaction, int64, error) {
	return nil, 0, nil
}

func (m *MockTransactionRepository) GetCommissionTransactions(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Transaction, error) {
	return nil, nil
}

func (m *MockTransactionRepository) GetUnpaidCommissions(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Transaction, error) {
	var result []*domain.Transaction
	for _, transaction := range m.transactions {
		if transaction.TenantID == tenantID &&
			transaction.CommissionStatus == domain.CommissionStatusApproved &&
			transaction.CommissionPaidDate == nil {
			result = append(result, transaction)
		}
	}
	return result, nil
}

func (m *MockTransactionRepository) GetTransactionStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.TransactionStats, error) {
	return &domain.TransactionStats{
		TenantID:            tenantID,
		Period:              "test",
		TotalTransactions:   int64(len(m.transactions)),
		TotalValue:          sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		TotalCommissions:    sharedDomain.Money{Amount: 5000, Currency: "XOF"},
		AvgTransactionValue: sharedDomain.Money{Amount: 50000, Currency: "XOF"},
		AvgCommissionRate:   5.0,
		ByType:              make(map[string]sharedDomain.Money),
		TopPerformers:       make([]domain.AgentPerformance, 0),
	}, nil
}

func (m *MockTransactionRepository) GetAgentPerformance(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.AgentPerformance, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("get_failed", "Failed to get agent performance")
	}

	agentPerformance := make(map[sharedDomain.ID]*domain.AgentPerformance)

	for _, txn := range m.transactions {
		if txn.TenantID == tenantID {
			if perf, exists := agentPerformance[txn.AgentID]; exists {
				perf.TransactionCount++
				perf.TotalValue.Amount += txn.Amount.Amount
				perf.TotalCommission.Amount += txn.CommissionAmount.Amount
			} else {
				agentPerformance[txn.AgentID] = &domain.AgentPerformance{
					AgentID:          txn.AgentID,
					AgentName:        txn.AgentName,
					TransactionCount: 1,
					TotalValue:       txn.Amount,
					TotalCommission:  txn.CommissionAmount,
					CommissionRate:   txn.CommissionRate,
				}
			}
		}
	}

	// Calculate average values
	for _, perf := range agentPerformance {
		if perf.TransactionCount > 0 {
			perf.AvgTransactionValue = sharedDomain.Money{
				Amount:   perf.TotalValue.Amount / perf.TransactionCount,
				Currency: perf.TotalValue.Currency,
			}
		}
	}

	// Convert map to slice
	var result []*domain.AgentPerformance
	for _, perf := range agentPerformance {
		result = append(result, perf)
	}

	return result, nil
}

func (m *MockTransactionRepository) FindByPropertyOwnerDate(_ context.Context, propertyID, ownerID sharedDomain.ID, date time.Time, tenantID sharedDomain.ID) (*domain.Transaction, error) {
	return nil, nil
}

func (m *MockTransactionRepository) FindByIdempotencyKey(_ context.Context, tenantID sharedDomain.ID, key string) (*domain.Transaction, error) {
	if txID, ok := m.idempotencyIndex[key]; ok {
		if tx, exists := m.transactions[txID]; exists && tx.TenantID == tenantID {
			return tx, nil
		}
	}
	return nil, nil
}

type MockCommissionRepository struct {
	commissions      map[sharedDomain.ID]*domain.Commission
	shouldFailCreate bool
	shouldFailGet    bool
	shouldFailUpdate bool
}

func NewMockCommissionRepository() *MockCommissionRepository {
	return &MockCommissionRepository{
		commissions: make(map[sharedDomain.ID]*domain.Commission),
	}
}

func (m *MockCommissionRepository) Create(ctx context.Context, commission *domain.Commission) error {
	if m.shouldFailCreate {
		return sharedDomain.NewDomainError("create_failed", "Failed to create commission")
	}
	m.commissions[commission.ID] = commission
	return nil
}

func (m *MockCommissionRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Commission, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("get_failed", "Failed to get commission")
	}
	commission, exists := m.commissions[id]
	if !exists {
		return nil, sharedDomain.NewDomainError("not_found", "Commission not found")
	}
	return commission, nil
}

func (m *MockCommissionRepository) Update(ctx context.Context, commission *domain.Commission) error {
	if m.shouldFailUpdate {
		return sharedDomain.NewDomainError("update_failed", "Failed to update commission")
	}
	m.commissions[commission.ID] = commission
	return nil
}

// CreateCtx / UpdateCtx delegate to Create / Update — the fake TxManager runs fn
// inline with no ambient pgx tx, so the ctx-only writes behave like the direct
// in-memory writes here.
func (m *MockCommissionRepository) CreateCtx(ctx context.Context, commission *domain.Commission) error {
	return m.Create(ctx, commission)
}
func (m *MockCommissionRepository) UpdateCtx(ctx context.Context, commission *domain.Commission) error {
	return m.Update(ctx, commission)
}
func (m *MockCommissionRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return nil }
func (m *MockCommissionRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return nil, 0, nil
}
func (m *MockCommissionRepository) GetByAgent(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return nil, 0, nil
}
func (m *MockCommissionRepository) GetByTransaction(ctx context.Context, transactionID sharedDomain.ID) (*domain.Commission, error) {
	return nil, nil
}
func (m *MockCommissionRepository) GetByStatus(ctx context.Context, status domain.CommissionStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	var result []*domain.Commission
	for _, commission := range m.commissions {
		if commission.TenantID == tenantID && commission.Status == status {
			result = append(result, commission)
		}
	}
	return result, int64(len(result)), nil
}
func (m *MockCommissionRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Commission, int64, error) {
	return nil, 0, nil
}
func (m *MockCommissionRepository) GetUnpaidCommissions(ctx context.Context, agentID, tenantID sharedDomain.ID) ([]*domain.Commission, error) {
	return nil, nil
}
func (m *MockCommissionRepository) GetPaidCommissions(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Commission, error) {
	return nil, nil
}
func (m *MockCommissionRepository) GetCommissionStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.CommissionStats, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("get_failed", "Failed to get commission stats")
	}

	var totalCommissions int64
	var paidCommissions int64
	var unpaidCommissions int64
	var agentCount int64

	agents := make(map[sharedDomain.ID]bool)

	for _, commission := range m.commissions {
		if commission.TenantID == tenantID {
			totalCommissions += commission.CommissionAmount.Amount
			agents[commission.AgentID] = true

			if commission.Status == domain.CommissionStatusPaid {
				paidCommissions += commission.CommissionAmount.Amount
			} else {
				unpaidCommissions += commission.CommissionAmount.Amount
			}
		}
	}

	agentCount = int64(len(agents))
	if agentCount == 0 {
		agentCount = 1 // Avoid division by zero
	}

	return &domain.CommissionStats{
		TenantID:          tenantID,
		Period:            "test",
		TotalCommissions:  sharedDomain.Money{Amount: totalCommissions, Currency: "XOF"},
		PaidCommissions:   sharedDomain.Money{Amount: paidCommissions, Currency: "XOF"},
		UnpaidCommissions: sharedDomain.Money{Amount: unpaidCommissions, Currency: "XOF"},
		AvgCommissionRate: 5.0, // Default 5%
		AgentCount:        agentCount,
	}, nil
}
func (m *MockCommissionRepository) GetAgentCommissionSummary(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) (*domain.AgentCommissionSummary, error) {
	return nil, nil
}
func (m *MockCommissionRepository) BulkMarkAsPaid(ctx context.Context, commissionIDs []sharedDomain.ID, paymentID sharedDomain.ID) error {
	return nil
}

// Test setup helper
func setupTransactionService() (*TransactionService, *MockTransactionRepository, *MockCommissionRepository, *MockPaymentRepository, *MockEventBus, *MockLogger) {
	transactionRepo := NewMockTransactionRepository()
	commissionRepo := NewMockCommissionRepository()
	paymentRepo := NewMockPaymentRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	config := TransactionConfig{
		DefaultCommissionRate: 5.0,
		CommissionDueDays:     30,
		AutoApproveThreshold:  50000,  // 50,000 XOF
		RequireApprovalAbove:  100000, // 100,000 XOF
		MaxCommissionRate:     15.0,
		EnableAutoCalculation: true,
	}

	// Create mock DB for transaction support with unordered expectations
	outboxStore := outboxtest.NewFake()

	service := NewTransactionService(transactionRepo, commissionRepo, paymentRepo, eventBus, logger, config, outboxStore).
		WithTransactionPgxWriter(transactionRepo).
		WithTxManager(fakeTxManager{})
	return service, transactionRepo, commissionRepo, paymentRepo, eventBus, logger
}

// seedMockTransaction builds a domain.Transaction mirroring CreateTransaction's
// field-building and stores it directly in the mock repository.
//
// Bundle 5b-1 flipped the async CreateTransaction write path onto pgx
// (database.RunInTenantTx over a pgx pool), so it can no longer be driven to a
// SUCCESSFUL create with sqlmock (a nil pilot pool fails closed). The unit tests
// below only used CreateTransaction to SET UP a transaction before exercising
// Update/Complete/Cancel/Get/List/ApproveCommission — those methods run on the
// mock repos (driver-free) — so they seed the aggregate directly here. The CreateTransaction
// success path itself is covered in the financial integration harness
// (internal/modules/financial/integration_tests/transaction_service_create_test.go).
func seedMockTransaction(t *testing.T, repo *MockTransactionRepository, req CreateTransactionRequest, tenantID, createdBy sharedDomain.ID) *domain.Transaction {
	t.Helper()
	txn := domain.NewTransaction(
		req.TransactionType, req.Description, req.Amount,
		req.ClientID, req.AgentID, req.PropertyID,
		tenantID, createdBy,
		req.ClientName, req.AgentName, req.PropertyTitle,
	)
	if req.Category != "" {
		txn.Category = req.Category
	}
	if req.Source != "" {
		txn.Source = req.Source
	}
	if req.CommissionRate > 0 {
		if err := txn.SetCommissionRate(req.CommissionRate); err != nil {
			t.Fatalf("seedMockTransaction: SetCommissionRate: %v", err)
		}
		txn.CommissionAmount = sharedDomain.Money{
			Amount:   int64(float64(req.Amount.Amount) * req.CommissionRate / 100),
			Currency: req.Amount.Currency,
		}
	}
	if req.TaxRate > 0 {
		txn.TaxRate = req.TaxRate
		txn.TaxAmount = sharedDomain.Money{
			Amount:   int64(float64(req.Amount.Amount) * req.TaxRate / 100),
			Currency: req.Amount.Currency,
		}
		txn.NetAmount = sharedDomain.Money{
			Amount:   req.Amount.Amount - txn.TaxAmount.Amount,
			Currency: req.Amount.Currency,
		}
	}
	if err := repo.Create(context.Background(), txn); err != nil {
		t.Fatalf("seedMockTransaction: repo.Create: %v", err)
	}
	return txn
}

// NOTE: The CreateTransaction SUCCESS path (field computation — tax, net,
// commission — plus source/tags/category persistence and idempotency) moved to
// the financial integration harness after the Bundle 5b-1 pgx flip: it now
// requires a real pgx pool that sqlmock cannot back. See
// internal/modules/financial/integration_tests/transaction_service_create_test.go
// (TestCreateTransaction_ComputesTaxNetAndCommission,
// TestCreateTransaction_EmptyCategory_DefaultsToUnknown,
// TestCreateTransaction_PgxFlip_PreservesWideFields, and the existing
// category/source + idempotency tests). The pre-write validation and
// category-guard branches below still run entirely before the write tx, so they
// remain unit tests here.

func TestTransactionService_CreateTransaction_ValidationErrors(t *testing.T) {
	service, _, _, _, _, _ := setupTransactionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	tests := []struct {
		name    string
		request CreateTransactionRequest
		wantErr bool
	}{
		{
			name: "zero_amount",
			request: CreateTransactionRequest{
				TransactionType: "property_sale",
				Description:     "Test",
				Amount:          sharedDomain.Money{Amount: 0, Currency: "XOF"},
				ClientID:        sharedDomain.NewID(),
				ClientName:      "Test Client",
				AgentID:         sharedDomain.NewID(),
				AgentName:       "Test Agent",
				PropertyID:      sharedDomain.NewID(),
				PropertyTitle:   "Test Property",
			},
			wantErr: true,
		},
		{
			name: "negative_amount",
			request: CreateTransactionRequest{
				TransactionType: "property_sale",
				Description:     "Test",
				Amount:          sharedDomain.Money{Amount: -1000, Currency: "XOF"},
				ClientID:        sharedDomain.NewID(),
				ClientName:      "Test Client",
				AgentID:         sharedDomain.NewID(),
				AgentName:       "Test Agent",
				PropertyID:      sharedDomain.NewID(),
				PropertyTitle:   "Test Property",
			},
			wantErr: true,
		},
		{
			name: "commission_rate_too_high",
			request: CreateTransactionRequest{
				TransactionType: "property_sale",
				Description:     "Test",
				Amount:          sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				ClientID:        sharedDomain.NewID(),
				ClientName:      "Test Client",
				AgentID:         sharedDomain.NewID(),
				AgentName:       "Test Agent",
				PropertyID:      sharedDomain.NewID(),
				PropertyTitle:   "Test Property",
				CommissionRate:  20.0, // Above max of 15%
			},
			wantErr: true,
		},
		{
			name: "negative_tax_rate",
			request: CreateTransactionRequest{
				TransactionType: "property_sale",
				Description:     "Test",
				Amount:          sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				ClientID:        sharedDomain.NewID(),
				ClientName:      "Test Client",
				AgentID:         sharedDomain.NewID(),
				AgentName:       "Test Agent",
				PropertyID:      sharedDomain.NewID(),
				PropertyTitle:   "Test Property",
				TaxRate:         -5.0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateTransaction(ctx, tt.request, tenantID, createdBy)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateTransaction() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTransactionService_UpdateTransactionStatus(t *testing.T) {
	service, transactionRepo, commissionRepo, _, _, _ := setupTransactionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	changedBy := sharedDomain.NewID()

	// Seed a transaction first (mock repo — see seedMockTransaction).
	request := CreateTransactionRequest{
		TransactionType: "property_sale",
		Description:     "Test transaction",
		Amount:          sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "Test Client",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Test Agent",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Test Property",
		CommissionRate:  5.0,
	}

	transaction := seedMockTransaction(t, transactionRepo, request, tenantID, createdBy)

	// Test status update to completed
	err := service.UpdateTransactionStatus(ctx, transaction.ID, domain.TransactionStatusCompleted, changedBy, "Transaction completed", "Test completion")

	if err != nil {
		t.Errorf("UpdateTransactionStatus() unexpected error = %v", err)
		return
	}

	// Check that status was updated
	updatedTransaction := transactionRepo.transactions[transaction.ID]
	if updatedTransaction.Status != domain.TransactionStatusCompleted {
		t.Errorf("UpdateTransactionStatus() status = %v, want %v", updatedTransaction.Status, domain.TransactionStatusCompleted)
	}

	// Check that completion timestamp was set
	if updatedTransaction.CompletedAt == nil {
		t.Error("UpdateTransactionStatus() completedAt was not set")
	}

	// Check that commission was calculated
	if updatedTransaction.CommissionStatus != domain.CommissionStatusCalculated {
		t.Errorf("UpdateTransactionStatus() commissionStatus = %v, want %v", updatedTransaction.CommissionStatus, domain.CommissionStatusCalculated)
	}

	expectedCommissionAmount := int64(float64(request.Amount.Amount) * request.CommissionRate / 100)
	if updatedTransaction.CommissionAmount.Amount != expectedCommissionAmount {
		t.Errorf("UpdateTransactionStatus() commissionAmount = %v, want %v", updatedTransaction.CommissionAmount.Amount, expectedCommissionAmount)
	}

	// Check that commission record was created
	if len(commissionRepo.commissions) == 0 {
		t.Error("UpdateTransactionStatus() commission record was not created")
	}

	// Check status history
	if len(updatedTransaction.StatusHistory) < 2 { // initial + completed
		t.Errorf("UpdateTransactionStatus() status history count = %v, want at least 2", len(updatedTransaction.StatusHistory))
	}
}

func TestTransactionService_CompleteTransaction(t *testing.T) {
	service, transactionRepo, _, _, _, _ := setupTransactionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	completedBy := sharedDomain.NewID()

	// Seed a transaction first (mock repo — see seedMockTransaction).
	request := CreateTransactionRequest{
		TransactionType: "rental_payment",
		Description:     "Monthly rent payment",
		Amount:          sharedDomain.Money{Amount: 75000, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "Test Client",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Test Agent",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Test Property",
	}

	transaction := seedMockTransaction(t, transactionRepo, request, tenantID, createdBy)

	// Complete the transaction
	err := service.CompleteTransaction(ctx, transaction.ID, completedBy, "Payment received and verified")

	if err != nil {
		t.Errorf("CompleteTransaction() unexpected error = %v", err)
		return
	}

	// Check that transaction was completed
	updatedTransaction := transactionRepo.transactions[transaction.ID]
	if updatedTransaction.Status != domain.TransactionStatusCompleted {
		t.Errorf("CompleteTransaction() status = %v, want %v", updatedTransaction.Status, domain.TransactionStatusCompleted)
	}
}

func TestTransactionService_CancelTransaction(t *testing.T) {
	service, transactionRepo, _, _, _, _ := setupTransactionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	cancelledBy := sharedDomain.NewID()

	// Seed a transaction first (mock repo — see seedMockTransaction).
	request := CreateTransactionRequest{
		TransactionType: "property_sale",
		Description:     "Property sale",
		Amount:          sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "Test Client",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Test Agent",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Test Property",
	}

	transaction := seedMockTransaction(t, transactionRepo, request, tenantID, createdBy)

	// Cancel the transaction
	err := service.CancelTransaction(ctx, transaction.ID, cancelledBy, "Client withdrew from sale")

	if err != nil {
		t.Errorf("CancelTransaction() unexpected error = %v", err)
		return
	}

	// Check that transaction was cancelled
	updatedTransaction := transactionRepo.transactions[transaction.ID]
	if updatedTransaction.Status != domain.TransactionStatusCancelled {
		t.Errorf("CancelTransaction() status = %v, want %v", updatedTransaction.Status, domain.TransactionStatusCancelled)
	}

	// Check that cancellation timestamp was set
	if updatedTransaction.CancelledAt == nil {
		t.Error("CancelTransaction() cancelledAt was not set")
	}

	// Check that commission was cancelled
	if updatedTransaction.CommissionStatus != domain.CommissionStatusCancelled {
		t.Errorf("CancelTransaction() commissionStatus = %v, want %v", updatedTransaction.CommissionStatus, domain.CommissionStatusCancelled)
	}
}

func TestTransactionService_GetTransaction(t *testing.T) {
	service, transactionRepo, _, _, _, _ := setupTransactionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	// Seed a transaction first (mock repo — see seedMockTransaction).
	request := CreateTransactionRequest{
		TransactionType: "property_sale",
		Description:     "Test transaction",
		Amount:          sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "Test Client",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Test Agent",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Test Property",
	}

	createdTransaction := seedMockTransaction(t, transactionRepo, request, tenantID, createdBy)

	// Get the transaction
	retrievedTransaction, err := service.GetTransaction(ctx, createdTransaction.ID)

	if err != nil {
		t.Errorf("GetTransaction() unexpected error = %v", err)
		return
	}

	if retrievedTransaction.ID != createdTransaction.ID {
		t.Errorf("GetTransaction() ID = %v, want %v", retrievedTransaction.ID, createdTransaction.ID)
	}

	if retrievedTransaction.TransactionType != request.TransactionType {
		t.Errorf("GetTransaction() transactionType = %v, want %v", retrievedTransaction.TransactionType, request.TransactionType)
	}
}

func TestTransactionService_ListTransactions(t *testing.T) {
	service, transactionRepo, _, _, _, _ := setupTransactionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	// Seed multiple transactions (mock repo — see seedMockTransaction).
	for i := 0; i < 3; i++ {
		request := CreateTransactionRequest{
			TransactionType: "property_sale",
			Description:     fmt.Sprintf("Test transaction %d", i+1),
			Amount:          sharedDomain.Money{Amount: int64(100000 * (i + 1)), Currency: "XOF"},
			ClientID:        sharedDomain.NewID(),
			ClientName:      fmt.Sprintf("Client %d", i+1),
			AgentID:         sharedDomain.NewID(),
			AgentName:       fmt.Sprintf("Agent %d", i+1),
			PropertyID:      sharedDomain.NewID(),
			PropertyTitle:   fmt.Sprintf("Property %d", i+1),
		}

		seedMockTransaction(t, transactionRepo, request, tenantID, createdBy)
	}

	// List transactions
	transactions, total, err := service.ListTransactions(ctx, tenantID, 10, 0)

	if err != nil {
		t.Errorf("ListTransactions() unexpected error = %v", err)
		return
	}

	if len(transactions) != 3 {
		t.Errorf("ListTransactions() transaction count = %v, want %v", len(transactions), 3)
	}

	if total != 3 {
		t.Errorf("ListTransactions() total = %v, want %v", total, 3)
	}
}

func TestTransactionService_ApproveCommission(t *testing.T) {
	service, transactionRepo, _, _, _, _ := setupTransactionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	approvedBy := sharedDomain.NewID()

	// Seed and complete a transaction first (mock repo — see seedMockTransaction).
	request := CreateTransactionRequest{
		TransactionType: "property_sale",
		Description:     "Property sale with commission",
		Amount:          sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "Test Client",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Test Agent",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Test Property",
		CommissionRate:  8.0,
	}

	transaction := seedMockTransaction(t, transactionRepo, request, tenantID, createdBy)

	// Complete the transaction to calculate commission
	err := service.CompleteTransaction(ctx, transaction.ID, createdBy, "Transaction completed")
	if err != nil {
		t.Fatalf("Failed to complete transaction: %v", err)
	}

	// Approve the commission
	err = service.ApproveCommission(ctx, transaction.ID, approvedBy)

	if err != nil {
		t.Errorf("ApproveCommission() unexpected error = %v", err)
		return
	}

	// Check that commission was approved
	updatedTransaction := transactionRepo.transactions[transaction.ID]
	if updatedTransaction.CommissionStatus != domain.CommissionStatusApproved {
		t.Errorf("ApproveCommission() commissionStatus = %v, want %v", updatedTransaction.CommissionStatus, domain.CommissionStatusApproved)
	}

	if updatedTransaction.ApprovedBy == nil || *updatedTransaction.ApprovedBy != approvedBy {
		t.Errorf("ApproveCommission() approvedBy = %v, want %v", updatedTransaction.ApprovedBy, approvedBy)
	}

	if updatedTransaction.ApprovedAt == nil {
		t.Error("ApproveCommission() approvedAt was not set")
	}
}

func TestTransactionService_GetTransactionStats(t *testing.T) {
	service, _, _, _, _, _ := setupTransactionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -1, 0) // 1 month ago
	to := time.Now()

	stats, err := service.GetTransactionStats(ctx, tenantID, from, to)

	if err != nil {
		t.Errorf("GetTransactionStats() unexpected error = %v", err)
		return
	}

	if stats == nil {
		t.Fatal("GetTransactionStats() returned nil stats")
	}

	if stats.TenantID != tenantID {
		t.Errorf("GetTransactionStats() tenantID = %v, want %v", stats.TenantID, tenantID)
	}

	if stats.Period != "test" {
		t.Errorf("GetTransactionStats() period = %v, want %v", stats.Period, "test")
	}
}

// --- Phase P2: Category + Idempotency tests ---
//
// The SUCCESS-path category and idempotency cases (valid-category persistence,
// empty-category-defaults-to-unknown, source-field persistence, commission
// computation, and idempotency new-row/existing-row) moved to the financial
// integration harness after the Bundle 5b-1 pgx flip — they drive a successful
// create that now needs a real pgx pool sqlmock cannot back. See
// transaction_service_create_test.go. The mock-only repository-create-failure
// injection (TestTransactionService_Repository_Failure) was retired with them:
// CreateTransaction no longer writes through the mock repo, so injecting
// MockTransactionRepository.shouldFailCreate can no longer reach the write path.
// The invalid-category guard below runs before the write, so it stays a unit test.

func TestTransactionService_CreateTransaction_InvalidCategory_ReturnsError(t *testing.T) {
	service, _, _, _, _, _ := setupTransactionService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	request := CreateTransactionRequest{
		TransactionType: "property_sale",
		Category:        domain.FinancialMovementCategory("INVALID_CATEGORY"),
		Description:     "Bad category",
		Amount:          sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "Client E",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Agent F",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Property Z",
	}

	_, err := service.CreateTransaction(ctx, request, tenantID, createdBy)
	if err == nil {
		t.Error("expected error for invalid category but got nil")
	}
}
