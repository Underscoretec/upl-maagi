package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// ========== Test Setup ==========

// noopTxManager runs fn(ctx) directly with no real transaction — the outbox is
// nil in these tests, so no work is persisted inside the unit-of-work boundary.
type noopTxManager struct{}

func (noopTxManager) WithinTenantTx(ctx context.Context, _ string, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func setupFinancialIntegrationService() (*FinancialIntegrationService, *MockFinancialRepository, *MockOwnerRepository, *MockEventBus, *MockLogger) {
	financialRepo := NewMockFinancialRepository()
	ownerRepo := NewMockOwnerRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	service := NewFinancialIntegrationService(financialRepo, ownerRepo, eventBus, logger, noopTxManager{}, nil)
	return service, financialRepo, ownerRepo, eventBus, logger
}

// ========== Rental Income Integration Tests ==========

func TestFinancialIntegrationService_RecordRentalIncome(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()
	statementID := domain.NewID()
	recordedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Create test statement
	statement := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, recordedBy,
		"John Doe", "john.doe@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     int(time.Now().Month()),
			Year:      time.Now().Year(),
		},
		"XOF",
	)
	statement.ID = statementID
	financialRepo.CreateStatement(ctx, statement)

	// Record rental income
	request := RecordRentalIncomeRequest{
		StatementID:       statementID,
		PropertyID:        propertyID,
		PropertyAddress:   "123 Test Street",
		PropertyReference: "PROP-001",
		MonthlyRent:       domain.Money{Amount: 50000000, Currency: "XOF"}, // 500,000 XOF
		RentPeriod:        "January 2024",
		DaysInPeriod:      30,
		RentReceived:      domain.Money{Amount: 50000000, Currency: "XOF"},
		PaymentReference:  "PAY-12345",
		OutstandingAmount: domain.Money{Amount: 0, Currency: "XOF"},
		CommissionType:    ownerDomain.CommissionTypePercentage,
		CommissionRate:    10.0,
		TenantContextID:   tenantID,
		RecordedBy:        recordedBy,
	}

	income, err := service.RecordRentalIncome(ctx, request)

	if err != nil {
		t.Fatalf("RecordRentalIncome() unexpected error = %v", err)
	}

	if income == nil {
		t.Fatal("RecordRentalIncome() returned nil income")
	}

	// Verify rental income properties
	if income.PropertyID != propertyID {
		t.Errorf("RecordRentalIncome() propertyID = %v, want %v", income.PropertyID, propertyID)
	}

	if income.RentReceived.Amount != 50000000 {
		t.Errorf("RecordRentalIncome() rentReceived = %v, want 50000000", income.RentReceived.Amount)
	}

	// Verify commission calculation (10% of 500,000 = 50,000 XOF)
	expectedCommission := int64(5000000) // 50,000 XOF in cents
	if income.CommissionAmount.Amount != expectedCommission {
		t.Errorf("RecordRentalIncome() commission = %v, want %v", income.CommissionAmount.Amount, expectedCommission)
	}

	// Verify statement was updated
	updatedStatement, _ := financialRepo.GetStatementByID(ctx, tenantID, statementID)
	if len(updatedStatement.RentalIncomes) != 1 {
		t.Errorf("RecordRentalIncome() statement rental incomes count = %v, want 1", len(updatedStatement.RentalIncomes))
	}
}

func TestFinancialIntegrationService_RecordRentalIncome_ValidationErrors(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	statementID := domain.NewID()
	recordedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Create test statement
	statement := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, recordedBy,
		"John Doe", "john.doe@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     int(time.Now().Month()),
			Year:      time.Now().Year(),
		},
		"XOF",
	)
	statement.ID = statementID
	statement.Status = ownerDomain.StatementStatusDraft
	financialRepo.CreateStatement(ctx, statement)

	tests := []struct {
		name    string
		request RecordRentalIncomeRequest
		wantErr bool
	}{
		{
			name: "missing_statement_id",
			request: RecordRentalIncomeRequest{
				PropertyID:      domain.NewID(),
				RentReceived:    domain.Money{Amount: 50000000, Currency: "XOF"},
				TenantContextID: tenantID,
				RecordedBy:      recordedBy,
			},
			wantErr: true,
		},
		{
			name: "non_existent_statement",
			request: RecordRentalIncomeRequest{
				StatementID:     domain.NewID(), // Non-existent
				PropertyID:      domain.NewID(),
				RentReceived:    domain.Money{Amount: 50000000, Currency: "XOF"},
				TenantContextID: tenantID,
				RecordedBy:      recordedBy,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.RecordRentalIncome(ctx, tt.request)
			if (err != nil) != tt.wantErr {
				t.Errorf("RecordRentalIncome() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// ========== Expense Integration Tests ==========

func TestFinancialIntegrationService_RecordExpense(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()
	statementID := domain.NewID()
	recordedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Create test statement
	statement := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, recordedBy,
		"John Doe", "john.doe@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     int(time.Now().Month()),
			Year:      time.Now().Year(),
		},
		"XOF",
	)
	statement.ID = statementID
	statement.Status = ownerDomain.StatementStatusDraft
	financialRepo.CreateStatement(ctx, statement)

	// Record expense
	request := RecordExpenseRequest{
		StatementID:      statementID,
		PropertyID:       &propertyID,
		PropertyAddress:  "123 Test Street",
		ExpenseType:      ownerDomain.ExpenseTypeMaintenance,
		Category:         "Plumbing Repair",
		Description:      "Fixed broken pipe",
		Amount:           domain.Money{Amount: 5000000, Currency: "XOF"}, // 50,000 XOF
		InvoiceReference: "INV-001",
		VendorName:       "Test Plumber",
		RequiresApproval: false, // Auto-approve
		TenantID:         tenantID,
		RecordedBy:       recordedBy,
	}

	expense, err := service.RecordExpense(ctx, request)

	if err != nil {
		t.Fatalf("RecordExpense() unexpected error = %v", err)
	}

	if expense == nil {
		t.Fatal("RecordExpense() returned nil expense")
	}

	// Verify expense properties
	if expense.ExpenseType != ownerDomain.ExpenseTypeMaintenance {
		t.Errorf("RecordExpense() expenseType = %v, want %v", expense.ExpenseType, ownerDomain.ExpenseTypeMaintenance)
	}

	if expense.Amount.Amount != 5000000 {
		t.Errorf("RecordExpense() amount = %v, want 5000000", expense.Amount.Amount)
	}

	// Verify auto-approval
	if !expense.IsApproved {
		t.Error("RecordExpense() expense should be auto-approved")
	}

	if expense.ApprovedBy == nil {
		t.Error("RecordExpense() approvedBy should be set for auto-approved expense")
	}

	// Verify statement was updated
	updatedStatement, _ := financialRepo.GetStatementByID(ctx, tenantID, statementID)
	if len(updatedStatement.Expenses) != 1 {
		t.Errorf("RecordExpense() statement expenses count = %v, want 1", len(updatedStatement.Expenses))
	}
}

func TestFinancialIntegrationService_RecordExpense_RequiresApproval(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	statementID := domain.NewID()
	recordedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Create test statement
	statement := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, recordedBy,
		"John Doe", "john.doe@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     int(time.Now().Month()),
			Year:      time.Now().Year(),
		},
		"XOF",
	)
	statement.ID = statementID
	statement.Status = ownerDomain.StatementStatusDraft
	financialRepo.CreateStatement(ctx, statement)

	// Record expense requiring approval
	request := RecordExpenseRequest{
		StatementID:      statementID,
		ExpenseType:      ownerDomain.ExpenseTypeMaintenance,
		Category:         "Major Repair",
		Description:      "Roof replacement",
		Amount:           domain.Money{Amount: 200000000, Currency: "XOF"}, // 2,000,000 XOF
		RequiresApproval: true,
		TenantID:         tenantID,
		RecordedBy:       recordedBy,
	}

	expense, err := service.RecordExpense(ctx, request)

	if err != nil {
		t.Fatalf("RecordExpense() unexpected error = %v", err)
	}

	// Verify expense is pending approval
	if expense.IsApproved {
		t.Error("RecordExpense() expense should not be auto-approved")
	}

	if expense.ApprovedBy != nil {
		t.Error("RecordExpense() approvedBy should be nil for pending expense")
	}
}

// ========== Adjustment Integration Tests ==========

func TestFinancialIntegrationService_RecordAdjustment(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	statementID := domain.NewID()
	recordedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Create test statement
	statement := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, recordedBy,
		"John Doe", "john.doe@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     int(time.Now().Month()),
			Year:      time.Now().Year(),
		},
		"XOF",
	)
	statement.ID = statementID
	statement.Status = ownerDomain.StatementStatusDraft
	financialRepo.CreateStatement(ctx, statement)

	// Record credit adjustment
	request := RecordAdjustmentRequest{
		StatementID:      statementID,
		AdjustmentType:   ownerDomain.AdjustmentTypeCredit,
		Description:      "Refund for overcharge",
		Amount:           domain.Money{Amount: 1000000, Currency: "XOF"}, // 10,000 XOF
		IsCredit:         true,
		Reason:           "Previous month overcharge correction",
		RequiresApproval: false,
		TenantID:         tenantID,
		RecordedBy:       recordedBy,
	}

	adjustment, err := service.RecordAdjustment(ctx, request)

	if err != nil {
		t.Fatalf("RecordAdjustment() unexpected error = %v", err)
	}

	if adjustment == nil {
		t.Fatal("RecordAdjustment() returned nil adjustment")
	}

	// Verify adjustment properties
	if adjustment.AdjustmentType != ownerDomain.AdjustmentTypeCredit {
		t.Errorf("RecordAdjustment() adjustmentType = %v, want %v", adjustment.AdjustmentType, ownerDomain.AdjustmentTypeCredit)
	}

	if !adjustment.IsCredit {
		t.Error("RecordAdjustment() isCredit should be true")
	}

	if adjustment.Amount.Amount != 1000000 {
		t.Errorf("RecordAdjustment() amount = %v, want 1000000", adjustment.Amount.Amount)
	}

	// Verify auto-approval
	if !adjustment.IsApproved {
		t.Error("RecordAdjustment() adjustment should be auto-approved")
	}

	// Verify statement was updated
	updatedStatement, _ := financialRepo.GetStatementByID(ctx, tenantID, statementID)
	if len(updatedStatement.Adjustments) != 1 {
		t.Errorf("RecordAdjustment() statement adjustments count = %v, want 1", len(updatedStatement.Adjustments))
	}
}

// ========== Commission Calculation Tests ==========

func TestFinancialIntegrationService_CalculateCommission(t *testing.T) {
	service, _, _, _, _ := setupFinancialIntegrationService()

	ctx := context.Background()

	tests := []struct {
		name               string
		rentAmount         int64
		commissionType     ownerDomain.CommissionType
		commissionRate     float64
		expectedCommission int64
		expectedNet        int64
	}{
		{
			name:               "percentage_commission_10_percent",
			rentAmount:         50000000, // 500,000 XOF
			commissionType:     ownerDomain.CommissionTypePercentage,
			commissionRate:     10.0,
			expectedCommission: 5000000, // 50,000 XOF
			expectedNet:        45000000, // 450,000 XOF
		},
		{
			name:               "percentage_commission_5_percent",
			rentAmount:         100000000, // 1,000,000 XOF
			commissionType:     ownerDomain.CommissionTypePercentage,
			commissionRate:     5.0,
			expectedCommission: 5000000, // 50,000 XOF
			expectedNet:        95000000, // 950,000 XOF
		},
		{
			name:               "fixed_commission",
			rentAmount:         50000000, // 500,000 XOF
			commissionType:     ownerDomain.CommissionTypeFixed,
			commissionRate:     25000.0, // 25,000 XOF
			expectedCommission: 2500000,  // 25,000 XOF in cents
			expectedNet:        47500000, // 475,000 XOF
		},
		{
			name:               "no_commission",
			rentAmount:         50000000, // 500,000 XOF
			commissionType:     ownerDomain.CommissionTypeNone,
			commissionRate:     0.0,
			expectedCommission: 0,
			expectedNet:        50000000, // Full amount
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := SimpleCommissionRequest{
				RentAmount:     domain.Money{Amount: tt.rentAmount, Currency: "XOF"},
				CommissionType: tt.commissionType,
				CommissionRate: tt.commissionRate,
				OwnerID:        domain.NewID(),
				TenantID:       domain.NewID(),
			}

			calculation, err := service.CalculateCommission(ctx, request)

			if err != nil {
				t.Errorf("CalculateCommission() unexpected error = %v", err)
				return
			}

			if calculation.CommissionAmount.Amount != tt.expectedCommission {
				t.Errorf("CalculateCommission() commission = %v, want %v",
					calculation.CommissionAmount.Amount, tt.expectedCommission)
			}

			if calculation.NetAmount.Amount != tt.expectedNet {
				t.Errorf("CalculateCommission() netAmount = %v, want %v",
					calculation.NetAmount.Amount, tt.expectedNet)
			}
		})
	}
}

// ========== Balance Reconciliation Tests ==========

func TestFinancialIntegrationService_ReconcileOwnerBalance(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	recordedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Create issued statement (should count as pending income)
	statement1 := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, recordedBy,
		"John Doe", "john.doe@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     int(time.Now().Month()),
			Year:      time.Now().Year(),
		},
		"XOF",
	)
	statement1.Status = ownerDomain.StatementStatusIssued
	statement1.AmountDue = domain.Money{Amount: 45000000, Currency: "XOF"} // 450,000 XOF
	financialRepo.CreateStatement(ctx, statement1)

	// Create sent statement (should also count as pending income)
	statement2 := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, recordedBy,
		"John Doe", "john.doe@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     int(time.Now().Month()),
			Year:      time.Now().Year(),
		},
		"XOF",
	)
	statement2.Status = ownerDomain.StatementStatusSent
	statement2.AmountDue = domain.Money{Amount: 50000000, Currency: "XOF"} // 500,000 XOF
	financialRepo.CreateStatement(ctx, statement2)

	// Create paid statement (should not count as pending)
	statement3 := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, recordedBy,
		"John Doe", "john.doe@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Month:     int(time.Now().Month()),
			Year:      time.Now().Year(),
		},
		"XOF",
	)
	statement3.Status = ownerDomain.StatementStatusPaid
	statement3.AmountDue = domain.Money{Amount: 40000000, Currency: "XOF"} // 400,000 XOF
	financialRepo.CreateStatement(ctx, statement3)

	// Run reconciliation
	result, err := service.ReconcileOwnerBalance(ctx, ownerID, tenantID)

	if err != nil {
		t.Fatalf("ReconcileOwnerBalance() unexpected error = %v", err)
	}

	if result == nil {
		t.Fatal("ReconcileOwnerBalance() returned nil result")
	}

	// Expected pending income = statement1 + statement2 = 450,000 + 500,000 = 950,000 XOF
	expectedPendingIncome := float64(95000000) / 100 // 950,000 XOF
	if result.ExpectedPendingIncome != expectedPendingIncome {
		t.Errorf("ReconcileOwnerBalance() expectedPendingIncome = %v, want %v",
			result.ExpectedPendingIncome, expectedPendingIncome)
	}

	// Verify statement count
	if result.StatementCount != 3 {
		t.Errorf("ReconcileOwnerBalance() statementCount = %v, want 3", result.StatementCount)
	}

	// Verify reconciliation timestamp
	if result.ReconciledAt.IsZero() {
		t.Error("ReconcileOwnerBalance() reconciledAt should not be zero")
	}
}

// ========== Owner Balance Integration Tests ==========

func TestFinancialIntegrationService_GetOwnerFinancialSummary(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	recordedBy := domain.NewID()

	// Create test owner
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Create statements for the period
	now := time.Now()
	periodStart := now.AddDate(0, -3, 0)
	periodEnd := now

	for i := 0; i < 3; i++ {
		statement := ownerDomain.NewOwnerStatement(
			ownerID, tenantID, recordedBy,
			"John Doe", "john.doe@example.com",
			ownerDomain.StatementTypeMonthly,
			ownerDomain.StatementPeriod{
				StartDate: periodStart.AddDate(0, i, 0),
				EndDate:   periodStart.AddDate(0, i+1, 0),
				Month:     i + 1,
				Year:      now.Year(),
			},
			"XOF",
		)
		statement.Status = ownerDomain.StatementStatusPaid
		statement.GrossRentalIncome = domain.Money{Amount: 50000000, Currency: "XOF"}
		statement.TotalExpenses = domain.Money{Amount: 5000000, Currency: "XOF"}
		statement.AgencyCommission = domain.Money{Amount: 5000000, Currency: "XOF"}
		statement.AmountDue = domain.Money{Amount: 40000000, Currency: "XOF"}
		financialRepo.CreateStatement(ctx, statement)
	}

	// Get financial summary
	summary, err := service.GetOwnerFinancialSummary(ctx, ownerID, tenantID, periodStart, periodEnd)

	if err != nil {
		t.Fatalf("GetOwnerFinancialSummary() unexpected error = %v", err)
	}

	if summary == nil {
		t.Fatal("GetOwnerFinancialSummary() returned nil summary")
	}

	// Verify summary data
	if summary.StatementCount != 3 {
		t.Errorf("GetOwnerFinancialSummary() statementCount = %v, want 3", summary.StatementCount)
	}

	// Expected total rent = 3 * 500,000 = 1,500,000 XOF
	expectedTotalRent := float64(1500000)
	if summary.TotalRentCollected != expectedTotalRent {
		t.Errorf("GetOwnerFinancialSummary() totalRentCollected = %v, want %v",
			summary.TotalRentCollected, expectedTotalRent)
	}

	// Expected total expenses = 3 * 50,000 = 150,000 XOF
	expectedTotalExpenses := float64(150000)
	if summary.TotalExpenses != expectedTotalExpenses {
		t.Errorf("GetOwnerFinancialSummary() totalExpenses = %v, want %v",
			summary.TotalExpenses, expectedTotalExpenses)
	}

	// Expected total commissions = 3 * 50,000 = 150,000 XOF
	expectedTotalCommissions := float64(150000)
	if summary.TotalCommissions != expectedTotalCommissions {
		t.Errorf("GetOwnerFinancialSummary() totalCommissions = %v, want %v",
			summary.TotalCommissions, expectedTotalCommissions)
	}

	// Expected total payments = 3 * 400,000 = 1,200,000 XOF
	expectedTotalPayments := float64(1200000)
	if summary.TotalPaymentsMade != expectedTotalPayments {
		t.Errorf("GetOwnerFinancialSummary() totalPaymentsMade = %v, want %v",
			summary.TotalPaymentsMade, expectedTotalPayments)
	}
}

// ========== Cross-Module Automation Tests ==========

func TestFinancialIntegrationService_OnRentPaymentReceived(t *testing.T) {
	service, financialRepo, ownerRepo, _, logger := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()
	paymentID := domain.NewID()
	leaseID := domain.NewID()
	tenantRenterID := domain.NewID()
	paidAt := time.Now()

	// Create test owner with commission configuration
	owner := &ownerDomain.Owner{
		ID:                       ownerID,
		TenantID:                 tenantID,
		FirstName:                "Jane",
		LastName:                 "Smith",
		Email:                    "jane.smith@example.com",
		Phone:                    "+221701234567",
		DefaultCommissionType:    string(ownerDomain.CommissionTypePercentage),
		DefaultCommissionValue:   10.0,
		TaxManagementPreference:  string(ownerDomain.TaxManagementAgency),
	}
	ownerRepo.Create(ctx, owner)

	// Configure mock to return owner for property lookup
	ownerRepo.propertyOwners = map[domain.ID][]ownerDomain.Owner{
		propertyID: {*owner},
	}

	// Call automation method
	err := service.OnRentPaymentReceived(
		ctx,
		paymentID,
		leaseID,
		propertyID,
		tenantRenterID,
		domain.Money{Amount: 50000000, Currency: "XOF"}, // 500,000 XOF
		"bank_transfer",
		"TXN-12345",
		paidAt,
		tenantID,
	)

	if err != nil {
		t.Fatalf("OnRentPaymentReceived() unexpected error = %v", err)
	}

	// Verify logger captured info messages
	if len(logger.logs) == 0 {
		t.Error("OnRentPaymentReceived() expected logger calls but got none")
	}

	// Verify statement was created
	if len(financialRepo.statements) == 0 {
		t.Error("OnRentPaymentReceived() expected statement to be created")
	}

	// Get the created statement
	var statement *ownerDomain.OwnerStatement
	for _, stmt := range financialRepo.statements {
		if stmt.OwnerID == ownerID {
			statement = stmt
			break
		}
	}

	if statement == nil {
		t.Fatal("OnRentPaymentReceived() no statement found for owner")
	}

	// Verify statement has draft status
	if statement.Status != ownerDomain.StatementStatusDraft {
		t.Errorf("OnRentPaymentReceived() statement status = %v, want %v",
			statement.Status, ownerDomain.StatementStatusDraft)
	}

	// F10: rental income rows are no longer written on payment receipt.
	// The aggregator rebuilds them on-demand at GetStatement time.
	if len(statement.RentalIncomes) != 0 {
		t.Errorf("OnRentPaymentReceived() rental incomes count = %v, want 0 (F10: write path removed)",
			len(statement.RentalIncomes))
	}
}

func TestFinancialIntegrationService_OnRentPaymentReceived_MultipleOwners(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	owner1ID := domain.NewID()
	owner2ID := domain.NewID()
	propertyID := domain.NewID()
	paymentID := domain.NewID()
	leaseID := domain.NewID()
	tenantRenterID := domain.NewID()
	paidAt := time.Now()

	// Create two co-owners
	owner1 := &ownerDomain.Owner{
		ID:                       owner1ID,
		TenantID:                 tenantID,
		FirstName:                "Co-Owner",
		LastName:                 "One",
		Email:                    "coowner1@example.com",
		DefaultCommissionType:    string(ownerDomain.CommissionTypePercentage),
		DefaultCommissionValue:   10.0,
	}
	owner2 := &ownerDomain.Owner{
		ID:                       owner2ID,
		TenantID:                 tenantID,
		FirstName:                "Co-Owner",
		LastName:                 "Two",
		Email:                    "coowner2@example.com",
		DefaultCommissionType:    string(ownerDomain.CommissionTypeFixed),
		DefaultCommissionValue:   25000.0,
	}
	ownerRepo.Create(ctx, owner1)
	ownerRepo.Create(ctx, owner2)

	// Configure mock to return both owners for property
	ownerRepo.propertyOwners = map[domain.ID][]ownerDomain.Owner{
		propertyID: {*owner1, *owner2},
	}

	// Call automation method
	err := service.OnRentPaymentReceived(
		ctx,
		paymentID,
		leaseID,
		propertyID,
		tenantRenterID,
		domain.Money{Amount: 50000000, Currency: "XOF"},
		"bank_transfer",
		"TXN-12345",
		paidAt,
		tenantID,
	)

	if err != nil {
		t.Fatalf("OnRentPaymentReceived() unexpected error = %v", err)
	}

	// Verify statements were created for both owners
	if len(financialRepo.statements) != 2 {
		t.Errorf("OnRentPaymentReceived() statement count = %v, want 2",
			len(financialRepo.statements))
	}
}

func TestFinancialIntegrationService_OnRentPaymentReceived_NoOwners(t *testing.T) {
	service, _, ownerRepo, _, logger := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	propertyID := domain.NewID()
	paymentID := domain.NewID()
	leaseID := domain.NewID()
	tenantRenterID := domain.NewID()
	paidAt := time.Now()

	// Configure mock to return no owners for property
	ownerRepo.propertyOwners = map[domain.ID][]ownerDomain.Owner{
		propertyID: {},
	}

	// Call automation method - should succeed but log warning
	err := service.OnRentPaymentReceived(
		ctx,
		paymentID,
		leaseID,
		propertyID,
		tenantRenterID,
		domain.Money{Amount: 50000000, Currency: "XOF"},
		"bank_transfer",
		"TXN-12345",
		paidAt,
		tenantID,
	)

	if err != nil {
		t.Errorf("OnRentPaymentReceived() unexpected error = %v", err)
	}

	// Verify warning was logged
	foundWarning := false
	for _, log := range logger.logs {
		if contains(log, "WARN") && contains(log, "No owners found") {
			foundWarning = true
			break
		}
	}

	if !foundWarning {
		t.Error("OnRentPaymentReceived() expected warning log for no owners")
	}
}

// TestFinancialIntegrationService_OnExpenseApproved and
// TestFinancialIntegrationService_OnExpenseApproved_ExpenseTypeMapping removed
// in F3 (2026-05-28). OnExpenseApproved was the dead event-bridge handler —
// financial module published "expense.approved" but the subscriber registered
// for "owner.financial.expense_approved". The handler never fired in production.
// F3 removes the bridge: expenses are now projected directly from
// financial.expenses by OwnerExpenseReader inside the aggregator.

func TestFinancialIntegrationService_AutoGenerateStatements(t *testing.T) {
	service, financialRepo, ownerRepo, _, logger := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	generatedBy := domain.NewID()

	// Create multiple active owners
	for i := 0; i < 5; i++ {
		ownerID := domain.NewID()
		owner := &ownerDomain.Owner{
			ID:        ownerID,
			TenantID:  tenantID,
			FirstName: fmt.Sprintf("Owner%d", i+1),
			LastName:  "Test",
			Email:     fmt.Sprintf("owner%d@example.com", i+1),
			Status:    "active",
		}
		ownerRepo.Create(ctx, owner)

		// Add property ownership for each owner
		ownerRepo.propertyOwnerships = append(ownerRepo.propertyOwnerships, ownerDomain.PropertyOwner{
			OwnerID:    ownerID,
			PropertyID: domain.NewID(),
		})
	}

	// Define statement period
	now := time.Now()
	periodStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd := periodStart.AddDate(0, 1, 0).Add(-time.Second)

	// Call automation method
	statementIDs, err := service.AutoGenerateStatements(
		ctx,
		periodStart,
		periodEnd,
		ownerDomain.StatementTypeMonthly,
		tenantID,
		generatedBy,
	)

	if err != nil {
		t.Fatalf("AutoGenerateStatements() unexpected error = %v", err)
	}

	// Verify statements were generated for all owners
	if len(statementIDs) != 5 {
		t.Errorf("AutoGenerateStatements() statement count = %v, want 5", len(statementIDs))
	}

	// Verify logger captured info messages
	if len(logger.logs) == 0 {
		t.Error("AutoGenerateStatements() expected logger calls but got none")
	}

	// Verify all statements have correct period
	for _, statementID := range statementIDs {
		statement, exists := financialRepo.statements[statementID]
		if !exists {
			t.Errorf("AutoGenerateStatements() statement %v not found in repository", statementID)
			continue
		}

		if statement.Period.StartDate != periodStart {
			t.Errorf("AutoGenerateStatements() period start = %v, want %v",
				statement.Period.StartDate, periodStart)
		}

		if statement.Period.EndDate != periodEnd {
			t.Errorf("AutoGenerateStatements() period end = %v, want %v",
				statement.Period.EndDate, periodEnd)
		}

		if statement.StatementType != ownerDomain.StatementTypeMonthly {
			t.Errorf("AutoGenerateStatements() statement type = %v, want %v",
				statement.StatementType, ownerDomain.StatementTypeMonthly)
		}
	}
}

func TestFinancialIntegrationService_AutoGenerateStatements_SkipsOwnersWithoutProperties(t *testing.T) {
	service, _, ownerRepo, _, logger := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	generatedBy := domain.NewID()

	// Create owners without property ownerships
	for i := 0; i < 3; i++ {
		owner := &ownerDomain.Owner{
			ID:        domain.NewID(),
			TenantID:  tenantID,
			FirstName: fmt.Sprintf("Owner%d", i+1),
			LastName:  "Test",
			Email:     fmt.Sprintf("owner%d@example.com", i+1),
			Status:    "active",
		}
		ownerRepo.Create(ctx, owner)
	}

	// Don't add any property ownerships

	now := time.Now()
	periodStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd := periodStart.AddDate(0, 1, 0).Add(-time.Second)

	statementIDs, err := service.AutoGenerateStatements(
		ctx,
		periodStart,
		periodEnd,
		ownerDomain.StatementTypeMonthly,
		tenantID,
		generatedBy,
	)

	if err != nil {
		t.Fatalf("AutoGenerateStatements() unexpected error = %v", err)
	}

	// Verify no statements were generated
	if len(statementIDs) != 0 {
		t.Errorf("AutoGenerateStatements() expected 0 statements but got %v", len(statementIDs))
	}

	// Verify debug logs were created for skipped owners
	debugLogsFound := false
	for _, log := range logger.logs {
		if contains(log, "DEBUG") && contains(log, "no properties") {
			debugLogsFound = true
			break
		}
	}

	if !debugLogsFound {
		t.Log("AutoGenerateStatements() expected debug logs for owners without properties")
	}
}

func TestFinancialIntegrationService_AutoGenerateStatements_SkipsDuplicates(t *testing.T) {
	service, financialRepo, ownerRepo, _, _ := setupFinancialIntegrationService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	generatedBy := domain.NewID()

	// Create one owner with properties
	owner := &ownerDomain.Owner{
		ID:        ownerID,
		TenantID:  tenantID,
		FirstName: "Test",
		LastName:  "Owner",
		Email:     "owner@example.com",
		Status:    "active",
	}
	ownerRepo.Create(ctx, owner)

	ownerRepo.propertyOwnerships = []ownerDomain.PropertyOwner{
		{OwnerID: ownerID, PropertyID: domain.NewID()},
	}

	now := time.Now()
	periodStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd := periodStart.AddDate(0, 1, 0).Add(-time.Second)

	// Create existing statement for this period
	existingStatement := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, generatedBy,
		"Test Owner", "owner@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
			Month:     int(periodStart.Month()),
			Year:      periodStart.Year(),
		},
		"XOF",
	)
	financialRepo.CreateStatement(ctx, existingStatement)

	// Try to auto-generate - should skip creating duplicate and return empty array
	statementIDs, err := service.AutoGenerateStatements(
		ctx,
		periodStart,
		periodEnd,
		ownerDomain.StatementTypeMonthly,
		tenantID,
		generatedBy,
	)

	if err != nil {
		t.Fatalf("AutoGenerateStatements() unexpected error = %v", err)
	}

	// Verify no statement IDs are returned (only newly created statements are returned, not existing ones)
	if len(statementIDs) != 0 {
		t.Errorf("AutoGenerateStatements() statement count = %v, want 0 (no new statements created)", len(statementIDs))
	}

	// Verify no duplicate was created (still only 1 statement)
	if len(financialRepo.statements) != 1 {
		t.Errorf("AutoGenerateStatements() total statements = %v, want 1 (no duplicate)",
			len(financialRepo.statements))
	}
}

// ========== Helper Functions ==========

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
		findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
