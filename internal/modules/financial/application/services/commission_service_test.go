package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// commissionFakeTxManager runs fn inline with the caller's ctx (no real pgx tx).
// The commission repo writes go through the in-memory mock, and SaveEventCtx
// falls back to a standalone write on the outbox store's SQLite DB — so the unit
// tests exercise the service logic without a live pgx pool.
type commissionFakeTxManager struct{}

func (commissionFakeTxManager) WithinTenantTx(ctx context.Context, _ string, fn func(context.Context) error) error {
	return fn(ctx)
}

// Test setup helper for commission service
func setupCommissionService() (*CommissionService, *MockCommissionRepository, *MockTransactionRepository, *MockPaymentRepository, *MockEventBus, *MockLogger) {
	commissionRepo := NewMockCommissionRepository()
	transactionRepo := NewMockTransactionRepository()
	paymentRepo := NewMockPaymentRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	config := CommissionConfig{
		DefaultDueDays:        30,
		AutoApproveThreshold:  50000, // 50,000 XOF
		MaxCommissionRate:     15.0,
		EnableAutoCalculation: true,
	}

	// In-memory SQLite with the event_outbox table so SaveEventCtx's standalone
	// write succeeds (mirrors the handler test harness). The fake TxManager runs
	// the unit-of-work inline; commission writes go through the in-memory mock.
	outboxStore := outboxtest.NewFake()

	service := NewCommissionService(commissionRepo, transactionRepo, paymentRepo, eventBus, logger, config, commissionFakeTxManager{}, outboxStore)
	return service, commissionRepo, transactionRepo, paymentRepo, eventBus, logger
}

func TestCommissionService_CreateCommission(t *testing.T) {
	service, commissionRepo, transactionRepo, _, _, logger := setupCommissionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	transactionID := sharedDomain.NewID()

	// Setup transaction in mock repo
	transaction := domain.NewTransaction(
		"property_sale",
		"Test property sale",
		sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		sharedDomain.NewID(), // clientID
		sharedDomain.NewID(), // agentID
		sharedDomain.NewID(), // propertyID
		tenantID,
		sharedDomain.NewID(), // createdBy
		"Test Client",
		"Test Agent",
		"Test Property",
	)
	transaction.ID = transactionID
	transactionRepo.transactions[transactionID] = transaction

	request := CreateCommissionRequest{
		TransactionID:   transactionID,
		AgentID:         transaction.AgentID,
		AgentName:       transaction.AgentName,
		PropertyID:      transaction.PropertyID,
		ClientID:        transaction.ClientID,
		TransactionType: transaction.TransactionType,
		BaseAmount:      transaction.Amount,
		CommissionRate:  7.5,
		Notes:           "Test commission creation",
	}

	commission, err := service.CreateCommission(ctx, request, tenantID)

	if err != nil {
		t.Errorf("CreateCommission() unexpected error = %v", err)
		return
	}

	if commission == nil {
		t.Fatal("CreateCommission() returned nil commission")
	}

	if commission.TransactionID != request.TransactionID {
		t.Errorf("CreateCommission() transactionID = %v, want %v", commission.TransactionID, request.TransactionID)
	}

	if commission.AgentID != request.AgentID {
		t.Errorf("CreateCommission() agentID = %v, want %v", commission.AgentID, request.AgentID)
	}

	if commission.CommissionRate != request.CommissionRate {
		t.Errorf("CreateCommission() commissionRate = %v, want %v", commission.CommissionRate, request.CommissionRate)
	}

	expectedCommissionAmount := int64(float64(request.BaseAmount.Amount) * request.CommissionRate / 100)
	if commission.CommissionAmount.Amount != expectedCommissionAmount {
		t.Errorf("CreateCommission() commissionAmount = %v, want %v", commission.CommissionAmount.Amount, expectedCommissionAmount)
	}

	if commission.Status != domain.CommissionStatusCalculated {
		t.Errorf("CreateCommission() status = %v, want %v", commission.Status, domain.CommissionStatusCalculated)
	}

	if commission.Notes != request.Notes {
		t.Errorf("CreateCommission() notes = %v, want %v", commission.Notes, request.Notes)
	}

	// Check that commission was saved
	savedCommission, exists := commissionRepo.commissions[commission.ID]
	if !exists {
		t.Error("CreateCommission() commission was not saved to repository")
	}

	if savedCommission.ID != commission.ID {
		t.Errorf("CreateCommission() saved commission ID = %v, want %v", savedCommission.ID, commission.ID)
	}

	// Note: Events are published via outbox pattern in a transaction,
	// so they won't appear in the mock event bus immediately.
	// The outbox pattern handles eventual consistency.

	// Check that logs were created
	if len(logger.logs) == 0 {
		t.Error("CreateCommission() no logs were created")
	}
}

func TestCommissionService_CreateCommission_ValidationErrors(t *testing.T) {
	service, _, transactionRepo, _, _, _ := setupCommissionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	transactionID := sharedDomain.NewID()

	// Setup transaction in mock repo
	transaction := domain.NewTransaction(
		"property_sale",
		"Test property sale",
		sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		sharedDomain.NewID(), // clientID
		sharedDomain.NewID(), // agentID
		sharedDomain.NewID(), // propertyID
		tenantID,
		sharedDomain.NewID(), // createdBy
		"Test Client",
		"Test Agent",
		"Test Property",
	)
	transaction.ID = transactionID
	transactionRepo.transactions[transactionID] = transaction

	tests := []struct {
		name    string
		request CreateCommissionRequest
		wantErr bool
	}{
		{
			name: "zero_base_amount",
			request: CreateCommissionRequest{
				TransactionID:   transactionID,
				AgentID:         transaction.AgentID,
				AgentName:       transaction.AgentName,
				PropertyID:      transaction.PropertyID,
				ClientID:        transaction.ClientID,
				TransactionType: transaction.TransactionType,
				BaseAmount:      sharedDomain.Money{Amount: 0, Currency: "XOF"},
				CommissionRate:  5.0,
			},
			wantErr: true,
		},
		{
			name: "negative_base_amount",
			request: CreateCommissionRequest{
				TransactionID:   transactionID,
				AgentID:         transaction.AgentID,
				AgentName:       transaction.AgentName,
				PropertyID:      transaction.PropertyID,
				ClientID:        transaction.ClientID,
				TransactionType: transaction.TransactionType,
				BaseAmount:      sharedDomain.Money{Amount: -1000, Currency: "XOF"},
				CommissionRate:  5.0,
			},
			wantErr: true,
		},
		{
			name: "commission_rate_too_high",
			request: CreateCommissionRequest{
				TransactionID:   transactionID,
				AgentID:         transaction.AgentID,
				AgentName:       transaction.AgentName,
				PropertyID:      transaction.PropertyID,
				ClientID:        transaction.ClientID,
				TransactionType: transaction.TransactionType,
				BaseAmount:      sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				CommissionRate:  20.0, // Above max of 15%
			},
			wantErr: true,
		},
		{
			name: "negative_commission_rate",
			request: CreateCommissionRequest{
				TransactionID:   transactionID,
				AgentID:         transaction.AgentID,
				AgentName:       transaction.AgentName,
				PropertyID:      transaction.PropertyID,
				ClientID:        transaction.ClientID,
				TransactionType: transaction.TransactionType,
				BaseAmount:      sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				CommissionRate:  -5.0,
			},
			wantErr: true,
		},
		{
			name: "due_date_in_past",
			request: CreateCommissionRequest{
				TransactionID:   transactionID,
				AgentID:         transaction.AgentID,
				AgentName:       transaction.AgentName,
				PropertyID:      transaction.PropertyID,
				ClientID:        transaction.ClientID,
				TransactionType: transaction.TransactionType,
				BaseAmount:      sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				CommissionRate:  5.0,
				DueDate:         func() *time.Time { t := time.Now().AddDate(0, 0, -1); return &t }(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateCommission(ctx, tt.request, tenantID)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateCommission() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCommissionService_ApproveCommission(t *testing.T) {
	service, commissionRepo, transactionRepo, _, _, _ := setupCommissionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	transactionID := sharedDomain.NewID()
	approvedBy := sharedDomain.NewID()

	// Setup transaction and create commission
	transaction := domain.NewTransaction(
		"property_sale",
		"Test property sale",
		sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		sharedDomain.NewID(), // clientID
		sharedDomain.NewID(), // agentID
		sharedDomain.NewID(), // propertyID
		tenantID,
		sharedDomain.NewID(), // createdBy
		"Test Client",
		"Test Agent",
		"Test Property",
	)
	transaction.ID = transactionID
	transactionRepo.transactions[transactionID] = transaction

	request := CreateCommissionRequest{
		TransactionID:   transactionID,
		AgentID:         transaction.AgentID,
		AgentName:       transaction.AgentName,
		PropertyID:      transaction.PropertyID,
		ClientID:        transaction.ClientID,
		TransactionType: transaction.TransactionType,
		BaseAmount:      transaction.Amount,
		CommissionRate:  6.0,
	}

	commission, err := service.CreateCommission(ctx, request, tenantID)
	if err != nil {
		t.Fatalf("Failed to create commission: %v", err)
	}

	// Approve the commission
	err = service.ApproveCommission(ctx, commission.ID, approvedBy, "Commission approved for payment")

	if err != nil {
		t.Errorf("ApproveCommission() unexpected error = %v", err)
		return
	}

	// Check that commission was approved
	updatedCommission := commissionRepo.commissions[commission.ID]
	if updatedCommission.Status != domain.CommissionStatusApproved {
		t.Errorf("ApproveCommission() status = %v, want %v", updatedCommission.Status, domain.CommissionStatusApproved)
	}

	if updatedCommission.Notes != "Commission approved for payment" {
		t.Errorf("ApproveCommission() notes = %v, want %v", updatedCommission.Notes, "Commission approved for payment")
	}
}

func TestCommissionService_MarkCommissionPaid(t *testing.T) {
	service, commissionRepo, transactionRepo, _, _, _ := setupCommissionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	transactionID := sharedDomain.NewID()
	paymentID := sharedDomain.NewID()
	paymentMethod := "bank_transfer"

	// Setup transaction and create commission
	transaction := domain.NewTransaction(
		"rental_payment",
		"Monthly rent payment",
		sharedDomain.Money{Amount: 75000, Currency: "XOF"},
		sharedDomain.NewID(), // clientID
		sharedDomain.NewID(), // agentID
		sharedDomain.NewID(), // propertyID
		tenantID,
		sharedDomain.NewID(), // createdBy
		"Test Client",
		"Test Agent",
		"Test Property",
	)
	transaction.ID = transactionID
	transactionRepo.transactions[transactionID] = transaction

	request := CreateCommissionRequest{
		TransactionID:   transactionID,
		AgentID:         transaction.AgentID,
		AgentName:       transaction.AgentName,
		PropertyID:      transaction.PropertyID,
		ClientID:        transaction.ClientID,
		TransactionType: transaction.TransactionType,
		BaseAmount:      transaction.Amount,
		CommissionRate:  8.0,
	}

	commission, err := service.CreateCommission(ctx, request, tenantID)
	if err != nil {
		t.Fatalf("Failed to create commission: %v", err)
	}

	// Approve the commission first
	err = service.ApproveCommission(ctx, commission.ID, sharedDomain.NewID(), "Commission approved")
	if err != nil {
		t.Fatalf("Failed to approve commission: %v", err)
	}

	// Mark the commission as paid
	err = service.MarkCommissionPaid(ctx, commission.ID, paymentID, paymentMethod)

	if err != nil {
		t.Errorf("MarkCommissionPaid() unexpected error = %v", err)
		return
	}

	// Check that commission was marked as paid
	updatedCommission := commissionRepo.commissions[commission.ID]
	if updatedCommission.Status != domain.CommissionStatusPaid {
		t.Errorf("MarkCommissionPaid() status = %v, want %v", updatedCommission.Status, domain.CommissionStatusPaid)
	}

	if updatedCommission.PaymentID == nil || *updatedCommission.PaymentID != paymentID {
		t.Errorf("MarkCommissionPaid() paymentID = %v, want %v", updatedCommission.PaymentID, paymentID)
	}

	if updatedCommission.PaidAt == nil {
		t.Error("MarkCommissionPaid() paidAt was not set")
	}
}

func TestCommissionService_BulkMarkCommissionsAsPaid(t *testing.T) {
	service, _, _, _, _, _ := setupCommissionService()

	ctx := context.Background()
	commissionIDs := []sharedDomain.ID{sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()}
	paymentID := sharedDomain.NewID()
	paymentMethod := "bank_transfer"

	err := service.BulkMarkCommissionsAsPaid(ctx, commissionIDs, paymentID, paymentMethod)

	if err != nil {
		t.Errorf("BulkMarkCommissionsAsPaid() unexpected error = %v", err)
		return
	}

	// The mock implementation doesn't actually update individual records,
	// but we can verify the method was called without error
}

func TestCommissionService_GetCommission(t *testing.T) {
	service, _, transactionRepo, _, _, _ := setupCommissionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	transactionID := sharedDomain.NewID()

	// Setup transaction and create commission
	transaction := domain.NewTransaction(
		"property_sale",
		"Test property sale",
		sharedDomain.Money{Amount: 200000, Currency: "XOF"},
		sharedDomain.NewID(), // clientID
		sharedDomain.NewID(), // agentID
		sharedDomain.NewID(), // propertyID
		tenantID,
		sharedDomain.NewID(), // createdBy
		"Test Client",
		"Test Agent",
		"Test Property",
	)
	transaction.ID = transactionID
	transactionRepo.transactions[transactionID] = transaction

	request := CreateCommissionRequest{
		TransactionID:   transactionID,
		AgentID:         transaction.AgentID,
		AgentName:       transaction.AgentName,
		PropertyID:      transaction.PropertyID,
		ClientID:        transaction.ClientID,
		TransactionType: transaction.TransactionType,
		BaseAmount:      transaction.Amount,
		CommissionRate:  5.5,
	}

	createdCommission, err := service.CreateCommission(ctx, request, tenantID)
	if err != nil {
		t.Fatalf("Failed to create commission: %v", err)
	}

	// Get the commission
	retrievedCommission, err := service.GetCommission(ctx, createdCommission.ID)

	if err != nil {
		t.Errorf("GetCommission() unexpected error = %v", err)
		return
	}

	if retrievedCommission.ID != createdCommission.ID {
		t.Errorf("GetCommission() ID = %v, want %v", retrievedCommission.ID, createdCommission.ID)
	}

	if retrievedCommission.CommissionRate != request.CommissionRate {
		t.Errorf("GetCommission() commissionRate = %v, want %v", retrievedCommission.CommissionRate, request.CommissionRate)
	}
}

func TestCommissionService_ProcessDueCommissions(t *testing.T) {
	service, _, _, _, _, logger := setupCommissionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	err := service.ProcessDueCommissions(ctx, tenantID)

	if err != nil {
		t.Errorf("ProcessDueCommissions() unexpected error = %v", err)
		return
	}

	// Check that processing was logged
	if len(logger.logs) == 0 {
		t.Error("ProcessDueCommissions() no logs were created")
	}

	// Find the processing log
	foundProcessingLog := false
	for _, log := range logger.logs {
		if log.Message == "Processing due commissions" {
			foundProcessingLog = true
			break
		}
	}

	if !foundProcessingLog {
		t.Error("ProcessDueCommissions() processing log was not found")
	}
}

func TestCommissionService_AutoApproveEligibleCommissions(t *testing.T) {
	service, _, _, _, _, logger := setupCommissionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	err := service.AutoApproveEligibleCommissions(ctx, tenantID)

	if err != nil {
		t.Errorf("AutoApproveEligibleCommissions() unexpected error = %v", err)
		return
	}

	// Check that processing was logged
	if len(logger.logs) == 0 {
		t.Error("AutoApproveEligibleCommissions() no logs were created")
	}

	// Find the auto-approval log
	foundAutoApprovalLog := false
	for _, log := range logger.logs {
		if log.Message == "Auto-approving eligible commissions" {
			foundAutoApprovalLog = true
			break
		}
	}

	if !foundAutoApprovalLog {
		t.Error("AutoApproveEligibleCommissions() auto-approval log was not found")
	}
}

func TestCommissionService_Repository_Failure(t *testing.T) {
	service, commissionRepo, transactionRepo, _, _, _ := setupCommissionService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	transactionID := sharedDomain.NewID()

	// Setup transaction
	transaction := domain.NewTransaction(
		"property_sale",
		"Test property sale",
		sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		sharedDomain.NewID(), // clientID
		sharedDomain.NewID(), // agentID
		sharedDomain.NewID(), // propertyID
		tenantID,
		sharedDomain.NewID(), // createdBy
		"Test Client",
		"Test Agent",
		"Test Property",
	)
	transaction.ID = transactionID
	transactionRepo.transactions[transactionID] = transaction

	request := CreateCommissionRequest{
		TransactionID:   transactionID,
		AgentID:         transaction.AgentID,
		AgentName:       transaction.AgentName,
		PropertyID:      transaction.PropertyID,
		ClientID:        transaction.ClientID,
		TransactionType: transaction.TransactionType,
		BaseAmount:      transaction.Amount,
		CommissionRate:  5.0,
	}

	// Test repository create failure
	commissionRepo.shouldFailCreate = true
	_, err := service.CreateCommission(ctx, request, tenantID)

	if err == nil {
		t.Error("CreateCommission() expected error for repository failure but got none")
	}
}