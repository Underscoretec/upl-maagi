package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/owner/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/numbering"
)

// FinancialIntegrationService coordinates owner financial operations with other modules
type FinancialIntegrationService struct {
	financialRepo ownerDomain.FinancialRepository
	ownerRepo     ownerDomain.OwnerRepository
	eventBus      domain.EventBus
	logger        domain.Logger
	tx            persistence.TxManager
	outboxStore outbox.Writer
	rentalQuery   interfaces.RentalQueryServiceInterface // optional; wired after construction
	// numberer is GAP A's gap-free, tenant-configurable owner-statement
	// numbering (numbering.DocumentTypeOwnerStatement). Optional — nil until
	// SetNumberer is called from Startup; until then createStatementForPeriod
	// falls back to its legacy, non-gap-free inline "STMT-<ownerID8>-<YYYYMM>"
	// number (tests only — the production write path wires this).
	numberer *OwnerStatementNumberer
}

// SetRentalQueryServiceInterface wires the rental query dependency after construction.
// This is necessary because the owner module is initialised before the rental
// module adapter is available.
func (s *FinancialIntegrationService) SetRentalQueryServiceInterface(rq interfaces.RentalQueryServiceInterface) {
	s.rentalQuery = rq
}

// SetNumberer wires GAP A's owner-statement numberer for the auto-generation
// path (createStatementForPeriod). Late-bound, like
// OwnerStatementService.SetNumberer, to avoid a bootstrap circular dependency
// and share one numberer instance between both statement-creation call sites.
func (s *FinancialIntegrationService) SetNumberer(numberer *OwnerStatementNumberer) {
	s.numberer = numberer
}

// NewFinancialIntegrationService creates a new financial integration service
func NewFinancialIntegrationService(
	financialRepo ownerDomain.FinancialRepository,
	ownerRepo ownerDomain.OwnerRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
	tx persistence.TxManager,
	outboxStore outbox.Writer,
) *FinancialIntegrationService {
	return &FinancialIntegrationService{
		financialRepo: financialRepo,
		ownerRepo:     ownerRepo,
		eventBus:      eventBus,
		logger:        logger,
		tx:            tx,
		outboxStore:   outboxStore,
	}
}

// ========== Nil-Safe Logging Helpers ==========

func (s *FinancialIntegrationService) logInfo(msg string, fields ...domain.Field) {
	if s.logger != nil {
		s.logger.Info(msg, fields...)
	}
}

func (s *FinancialIntegrationService) logDebug(msg string, fields ...domain.Field) {
	if s.logger != nil {
		s.logger.Debug(msg, fields...)
	}
}

func (s *FinancialIntegrationService) logWarn(msg string, fields ...domain.Field) {
	if s.logger != nil {
		s.logger.Warn(msg, fields...)
	}
}

func (s *FinancialIntegrationService) logError(msg string, fields ...domain.Field) {
	if s.logger != nil {
		s.logger.Error(msg, fields...)
	}
}

// ========== Request/Response DTOs ==========

// RecordRentalIncomeRequest represents a request to record rental income
type RecordRentalIncomeRequest struct {
	StatementID       domain.ID    `json:"statement_id"`
	PropertyID        domain.ID    `json:"property_id"`
	PropertyAddress   string       `json:"property_address"`
	PropertyReference string       `json:"property_reference,omitempty"`
	MonthlyRent       domain.Money `json:"monthly_rent"`
	RentPeriod        string       `json:"rent_period"`
	DaysInPeriod      int          `json:"days_in_period"`
	RentReceived      domain.Money `json:"rent_received"`
	PaidDate          *time.Time   `json:"paid_date,omitempty"`
	PaymentReference  string       `json:"payment_reference,omitempty"`
	OutstandingAmount domain.Money `json:"outstanding_amount"`
	RenterID          *domain.ID   `json:"renter_id,omitempty"`
	RenterName        string       `json:"renter_name,omitempty"`
	CommissionType    ownerDomain.CommissionType `json:"commission_type"`
	CommissionRate    float64      `json:"commission_rate"`
	TenantContextID   domain.ID    `json:"tenant_context_id"`
	RecordedBy        domain.ID    `json:"recorded_by"`
}

// RecordExpenseRequest represents a request to record an expense
type RecordExpenseRequest struct {
	StatementID      domain.ID             `json:"statement_id"`
	PropertyID       *domain.ID            `json:"property_id,omitempty"`
	PropertyAddress  string                `json:"property_address,omitempty"`
	ExpenseType      ownerDomain.OwnerExpenseType `json:"expense_type"`
	Category         string                `json:"category"`
	Description      string                `json:"description"`
	Amount           domain.Money          `json:"amount"`
	InvoiceReference string                `json:"invoice_reference,omitempty"`
	InvoiceDate      *time.Time            `json:"invoice_date,omitempty"`
	VendorName       string                `json:"vendor_name,omitempty"`
	VendorID         *domain.ID            `json:"vendor_id,omitempty"`
	RequiresApproval bool                  `json:"requires_approval"`
	Notes            string                `json:"notes,omitempty"`
	TenantID         domain.ID             `json:"tenant_id"`
	RecordedBy       domain.ID             `json:"recorded_by"`
}

// RecordAdjustmentRequest represents a request to record an adjustment
type RecordAdjustmentRequest struct {
	StatementID    domain.ID                      `json:"statement_id"`
	AdjustmentType ownerDomain.OwnerAdjustmentType `json:"adjustment_type"`
	Description    string                         `json:"description"`
	Amount         domain.Money                   `json:"amount"`
	IsCredit       bool                           `json:"is_credit"`
	ReferenceID    *domain.ID                     `json:"reference_id,omitempty"`
	ReferenceType  string                         `json:"reference_type,omitempty"`
	Reason         string                         `json:"reason"`
	Notes          string                         `json:"notes,omitempty"`
	RequiresApproval bool                         `json:"requires_approval"`
	TenantID       domain.ID                      `json:"tenant_id"`
	RecordedBy     domain.ID                      `json:"recorded_by"`
}

// SyncRentalDataRequest represents a request to sync rental data
type SyncRentalDataRequest struct {
	OwnerID     domain.ID `json:"owner_id"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	TenantID    domain.ID `json:"tenant_id"`
	SyncedBy    domain.ID `json:"synced_by"`
}

// SyncRentalDataResponse represents the response from syncing rental data
type SyncRentalDataResponse struct {
	TotalIncomes     int          `json:"total_incomes"`
	TotalExpenses    int          `json:"total_expenses"`
	TotalAmount      domain.Money `json:"total_amount"`
	SyncedAt         time.Time    `json:"synced_at"`
	Errors           []string     `json:"errors,omitempty"`
}

// SimpleCommissionRequest represents a simple commission calculation request (local to FinancialIntegrationService)
type SimpleCommissionRequest struct {
	RentAmount     domain.Money               `json:"rent_amount"`
	CommissionType ownerDomain.CommissionType `json:"commission_type"`
	CommissionRate float64                    `json:"commission_rate"`
	PropertyID     domain.ID                  `json:"property_id,omitempty"`
	OwnerID        domain.ID                  `json:"owner_id"`
	TenantID       domain.ID                  `json:"tenant_id"`
}

// CommissionCalculation represents a calculated commission
type CommissionCalculation struct {
	RentAmount      domain.Money `json:"rent_amount"`
	CommissionType  string       `json:"commission_type"`
	CommissionRate  float64      `json:"commission_rate"`
	CommissionAmount domain.Money `json:"commission_amount"`
	NetAmount       domain.Money `json:"net_amount"`
}

// ========== Rental Income Integration ==========

// RecordRentalIncome records rental income for an owner statement
func (s *FinancialIntegrationService) RecordRentalIncome(
	ctx context.Context,
	request RecordRentalIncomeRequest,
) (*ownerDomain.OwnerRentalIncome, error) {
	s.logInfo("Recording rental income",
		domain.Field{Key: "statement_id", Value: request.StatementID},
		domain.Field{Key: "property_id", Value: request.PropertyID},
		domain.Field{Key: "amount", Value: request.RentReceived.Amount},
	)

	// Get the statement to ensure it exists
	statement, err := s.financialRepo.GetStatementByID(ctx, request.TenantContextID, request.StatementID)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	// Calculate commission
	commissionAmount := domain.Money{
		Amount:   int64(float64(request.RentReceived.Amount) * request.CommissionRate / 100),
		Currency: request.RentReceived.Currency,
	}

	// Create rental income entry
	income := &ownerDomain.OwnerRentalIncome{
		Entity:            domain.NewEntity(domain.NewID(), request.TenantContextID, request.RecordedBy),
		StatementID:       request.StatementID,
		PropertyID:        request.PropertyID,
		PropertyAddress:   request.PropertyAddress,
		PropertyReference: request.PropertyReference,
		MonthlyRent:       request.MonthlyRent,
		RentPeriod:        request.RentPeriod,
		DaysInPeriod:      request.DaysInPeriod,
		RentReceived:      request.RentReceived,
		PaidDate:          request.PaidDate,
		PaymentReference:  request.PaymentReference,
		OutstandingAmount: request.OutstandingAmount,
		RenterID:          request.RenterID,
		RenterName:        request.RenterName,
		CommissionType:    request.CommissionType,
		CommissionRate:    request.CommissionRate,
		CommissionAmount:  commissionAmount,
	}

	// Save rental income
	if err := s.financialRepo.CreateRentalIncome(ctx, income); err != nil {
		return nil, fmt.Errorf("failed to create rental income: %w", err)
	}

	// Reload statement to get fresh data with all associations
	statement, err = s.financialRepo.GetStatementByID(ctx, request.TenantContextID, request.StatementID)
	if err != nil {
		return nil, fmt.Errorf("failed to reload statement: %w", err)
	}

	// Recalculate amounts based on fresh data
	statement.RecalculateAmounts()

	// Update statement with new totals (using Omit to avoid touching associations)
	if err := s.financialRepo.UpdateStatement(ctx, statement); err != nil {
		return nil, fmt.Errorf("failed to update statement: %w", err)
	}

	s.logInfo("Rental income recorded successfully",
		domain.Field{Key: "income_id", Value: income.ID},
		domain.Field{Key: "amount", Value: income.RentReceived.Amount},
	)

	return income, nil
}

// ========== Expense Integration ==========

// RecordExpense records an expense for an owner statement
func (s *FinancialIntegrationService) RecordExpense(
	ctx context.Context,
	request RecordExpenseRequest,
) (*ownerDomain.OwnerExpense, error) {
	s.logInfo("Recording expense",
		domain.Field{Key: "statement_id", Value: request.StatementID},
		domain.Field{Key: "expense_type", Value: request.ExpenseType},
		domain.Field{Key: "amount", Value: request.Amount.Amount},
	)

	// Get the statement to ensure it exists
	statement, err := s.financialRepo.GetStatementByID(ctx, request.TenantID, request.StatementID)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	// Create expense entry
	expense := &ownerDomain.OwnerExpense{
		Entity:           domain.NewEntity(domain.NewID(), request.TenantID, request.RecordedBy),
		StatementID:      request.StatementID,
		PropertyID:       request.PropertyID,
		PropertyAddress:  request.PropertyAddress,
		ExpenseType:      request.ExpenseType,
		Category:         request.Category,
		Description:      request.Description,
		Amount:           request.Amount,
		InvoiceReference: request.InvoiceReference,
		InvoiceDate:      request.InvoiceDate,
		VendorName:       request.VendorName,
		VendorID:         request.VendorID,
		IsApproved:       !request.RequiresApproval, // Auto-approve if not requiring approval
		Notes:            request.Notes,
	}

	// If auto-approved, set approval details
	if !request.RequiresApproval {
		now := time.Now().UTC()
		expense.ApprovedBy = &request.RecordedBy
		expense.ApprovedAt = &now
	}

	// Save expense
	if err := s.financialRepo.CreateExpense(ctx, expense); err != nil {
		return nil, fmt.Errorf("failed to create expense: %w", err)
	}

	// Reload statement to get fresh data with all associations
	statement, err = s.financialRepo.GetStatementByID(ctx, request.TenantID, request.StatementID)
	if err != nil {
		return nil, fmt.Errorf("failed to reload statement: %w", err)
	}

	// Recalculate amounts based on fresh data
	statement.RecalculateAmounts()

	// Update statement with new totals (using Omit to avoid touching associations)
	if err := s.financialRepo.UpdateStatement(ctx, statement); err != nil {
		return nil, fmt.Errorf("failed to update statement: %w", err)
	}

	s.logInfo("Expense recorded successfully",
		domain.Field{Key: "expense_id", Value: expense.ID},
		domain.Field{Key: "amount", Value: expense.Amount.Amount},
		domain.Field{Key: "approved", Value: expense.IsApproved},
	)

	return expense, nil
}

// ApproveExpense approves a pending expense
func (s *FinancialIntegrationService) ApproveExpense(
	ctx context.Context,
	expenseID, tenantID, approvedBy domain.ID,
) error {
	s.logInfo("Approving expense",
		domain.Field{Key: "expense_id", Value: expenseID},
		domain.Field{Key: "approved_by", Value: approvedBy},
	)

	if err := s.financialRepo.ApproveExpense(ctx, tenantID, expenseID, approvedBy); err != nil {
		return err
	}

	// TODO: Publish expense approved event

	s.logInfo("Expense approved successfully",
		domain.Field{Key: "expense_id", Value: expenseID},
	)

	return nil
}

// ========== Adjustment Integration ==========

// RecordAdjustment records an adjustment for an owner statement
func (s *FinancialIntegrationService) RecordAdjustment(
	ctx context.Context,
	request RecordAdjustmentRequest,
) (*ownerDomain.OwnerAdjustment, error) {
	s.logInfo("Recording adjustment",
		domain.Field{Key: "statement_id", Value: request.StatementID},
		domain.Field{Key: "adjustment_type", Value: request.AdjustmentType},
		domain.Field{Key: "amount", Value: request.Amount.Amount},
	)

	// Get the statement to ensure it exists
	statement, err := s.financialRepo.GetStatementByID(ctx, request.TenantID, request.StatementID)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}

	// Create adjustment entry
	adjustment := &ownerDomain.OwnerAdjustment{
		Entity:         domain.NewEntity(domain.NewID(), request.TenantID, request.RecordedBy),
		StatementID:    request.StatementID,
		AdjustmentType: request.AdjustmentType,
		Description:    request.Description,
		Amount:         request.Amount,
		IsCredit:       request.IsCredit,
		ReferenceID:    request.ReferenceID,
		ReferenceType:  request.ReferenceType,
		IsApproved:     !request.RequiresApproval,
		Reason:         request.Reason,
		Notes:          request.Notes,
	}

	// If auto-approved, set approval details
	if !request.RequiresApproval {
		now := time.Now().UTC()
		adjustment.ApprovedBy = &request.RecordedBy
		adjustment.ApprovedAt = &now
	}

	// Save adjustment
	if err := s.financialRepo.CreateAdjustment(ctx, adjustment); err != nil {
		return nil, fmt.Errorf("failed to create adjustment: %w", err)
	}

	// Reload statement to get fresh data with all associations
	statement, err = s.financialRepo.GetStatementByID(ctx, request.TenantID, request.StatementID)
	if err != nil {
		return nil, fmt.Errorf("failed to reload statement: %w", err)
	}

	// Recalculate amounts based on fresh data
	statement.RecalculateAmounts()

	// Update statement with new totals (using Omit to avoid touching associations)
	if err := s.financialRepo.UpdateStatement(ctx, statement); err != nil {
		return nil, fmt.Errorf("failed to update statement: %w", err)
	}

	s.logInfo("Adjustment recorded successfully",
		domain.Field{Key: "adjustment_id", Value: adjustment.ID},
		domain.Field{Key: "amount", Value: adjustment.Amount.Amount},
	)

	return adjustment, nil
}

// ApproveAdjustment approves a pending adjustment
func (s *FinancialIntegrationService) ApproveAdjustment(
	ctx context.Context,
	adjustmentID, tenantID, approvedBy domain.ID,
) error {
	s.logInfo("Approving adjustment",
		domain.Field{Key: "adjustment_id", Value: adjustmentID},
		domain.Field{Key: "approved_by", Value: approvedBy},
	)

	if err := s.financialRepo.ApproveAdjustment(ctx, tenantID, adjustmentID, approvedBy); err != nil {
		return err
	}

	// TODO: Publish adjustment approved event

	s.logInfo("Adjustment approved successfully",
		domain.Field{Key: "adjustment_id", Value: adjustmentID},
	)

	return nil
}

// ========== Rental Data Synchronization ==========

// SyncRentalData synchronizes rental data from rental module to owner statements
func (s *FinancialIntegrationService) SyncRentalData(
	ctx context.Context,
	request SyncRentalDataRequest,
) (*SyncRentalDataResponse, error) {
	s.logInfo("Syncing rental data",
		domain.Field{Key: "owner_id", Value: request.OwnerID},
		domain.Field{Key: "period_start", Value: request.PeriodStart},
		domain.Field{Key: "period_end", Value: request.PeriodEnd},
	)

	response := &SyncRentalDataResponse{
		TotalAmount: domain.Money{Amount: 0, Currency: "XOF"},
		SyncedAt:    time.Now().UTC(),
		Errors:      make([]string, 0),
	}

	// TODO: Integrate with rental module to fetch:
	// 1. Rental payments received during the period
	// 2. Property maintenance expenses
	// 3. Lease-related information

	// This is a placeholder implementation
	s.logInfo("Rental data sync completed",
		domain.Field{Key: "total_incomes", Value: response.TotalIncomes},
		domain.Field{Key: "total_expenses", Value: response.TotalExpenses},
	)

	return response, nil
}

// ========== Commission Calculation ==========

// CalculateCommission calculates commission for a rental income
func (s *FinancialIntegrationService) CalculateCommission(
	ctx context.Context,
	request SimpleCommissionRequest,
) (*CommissionCalculation, error) {
	s.logDebug("Calculating commission",
		domain.Field{Key: "owner_id", Value: request.OwnerID},
		domain.Field{Key: "rent_amount", Value: request.RentAmount.Amount},
		domain.Field{Key: "commission_rate", Value: request.CommissionRate},
	)

	// Calculate commission based on type and rate
	commissionAmount := int64(0)

	switch request.CommissionType {
	case ownerDomain.CommissionTypePercentage:
		commissionAmount = int64(float64(request.RentAmount.Amount) * request.CommissionRate / 100)
	case ownerDomain.CommissionTypeFixed:
		commissionAmount = int64(request.CommissionRate * 100) // Convert to cents
	case ownerDomain.CommissionTypeNone:
		commissionAmount = 0
	default:
		// Default to percentage
		commissionAmount = int64(float64(request.RentAmount.Amount) * request.CommissionRate / 100)
	}

	netAmount := request.RentAmount.Amount - commissionAmount

	calculation := &CommissionCalculation{
		RentAmount:       request.RentAmount,
		CommissionType:   string(request.CommissionType),
		CommissionRate:   request.CommissionRate,
		CommissionAmount: domain.Money{Amount: commissionAmount, Currency: request.RentAmount.Currency},
		NetAmount:        domain.Money{Amount: netAmount, Currency: request.RentAmount.Currency},
	}

	return calculation, nil
}

// ========== Event-Driven Integration Handlers ==========

// OnRentPaymentReceived handles rent payment received events from the rental module
// This automatically creates rental income entries when rent is paid
func (s *FinancialIntegrationService) OnRentPaymentReceived(
	ctx context.Context,
	paymentID, leaseID, propertyID, tenantRenterID domain.ID,
	amountPaid domain.Money,
	paymentMethod, transactionID string,
	paidAt time.Time,
	tenantContextID domain.ID,
) error {
	s.logInfo("Processing rent payment received event",
		domain.Field{Key: "payment_id", Value: paymentID},
		domain.Field{Key: "lease_id", Value: leaseID},
		domain.Field{Key: "property_id", Value: propertyID},
		domain.Field{Key: "amount", Value: amountPaid.Amount},
	)

	// 1. Get property owners to find who should receive this income
	owners, err := s.ownerRepo.GetOwnersByProperty(ctx, tenantContextID, propertyID)
	if err != nil {
		return fmt.Errorf("failed to get property owners: %w", err)
	}

	if len(owners) == 0 {
		s.logWarn("No owners found for property - skipping income recording",
			domain.Field{Key: "property_id", Value: propertyID},
		)
		return nil
	}

	// Process payment for each owner (in case of co-ownership)
	for _, owner := range owners {
		// Find or create draft statement so the period is tracked.
		statement, err := s.findOrCreateDraftStatement(ctx, tenantContextID, owner.ID, paidAt)
		if err != nil {
			s.logError("Failed to find/create statement for owner",
				domain.Field{Key: "owner_id", Value: owner.ID},
				domain.Field{Key: "error", Value: err},
			)
			continue
		}

		// F10: CreateRentalIncome write removed. The aggregator now rebuilds
		// rental_incomes on-demand at read time (GetStatement), so persisting
		// rows to owner.owner_rental_incomes is redundant cache-aside work.
		// The draft statement is still created above so that the payment period
		// is tracked; its scalar totals are populated when the statement is
		// generated via the aggregator path in populateRentalIncomesFromAggregator.

		s.logInfo("Rent payment received — draft statement ensured for owner",
			domain.Field{Key: "owner_id", Value: owner.ID},
			domain.Field{Key: "statement_id", Value: statement.ID},
			domain.Field{Key: "amount", Value: amountPaid.Amount},
		)

		// Publish event for cross-module coordination (income ID is the payment ID
		// since we no longer create a separate income record).
		if err := s.publishRentalIncomeRecordedEvent(ctx, owner.ID, statement.ID, paymentID, amountPaid); err != nil {
			s.logWarn("Failed to publish rental income recorded event",
				domain.Field{Key: "error", Value: err},
			)
		}
	}

	return nil
}

// AutoGenerateStatements automatically generates owner statements at period end
// This can be scheduled to run monthly/quarterly/annually
func (s *FinancialIntegrationService) AutoGenerateStatements(
	ctx context.Context,
	periodStart, periodEnd time.Time,
	statementType ownerDomain.OwnerStatementType,
	tenantID, generatedBy domain.ID,
) ([]domain.ID, error) {
	s.logInfo("Auto-generating statements for period",
		domain.Field{Key: "period_start", Value: periodStart},
		domain.Field{Key: "period_end", Value: periodEnd},
		domain.Field{Key: "statement_type", Value: statementType},
	)

	generatedStatementIDs := make([]domain.ID, 0)

	// 1. Get all active owners for the tenant
	filters := ownerDomain.OwnerFilters{
		Status: "active",
		Page:   1,
		Limit:  1000, // Process in batches if needed
	}

	paginatedOwners, err := s.ownerRepo.List(ctx, tenantID, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get active owners: %w", err)
	}

	s.logInfo("Found active owners for statement generation",
		domain.Field{Key: "owner_count", Value: len(paginatedOwners.Owners)},
	)

	// 2. Generate statement for each owner
	successCount := 0
	failureCount := 0

	for _, owner := range paginatedOwners.Owners {
		// Check if owner has any properties under management
		properties, err := s.ownerRepo.GetPropertyOwnerships(ctx, tenantID, owner.ID)
		if err != nil {
			s.logWarn("Failed to get property ownerships for owner",
				domain.Field{Key: "owner_id", Value: owner.ID},
				domain.Field{Key: "error", Value: err},
			)
			failureCount++
			continue
		}

		if len(properties) == 0 {
			s.logDebug("Owner has no properties - skipping statement generation",
				domain.Field{Key: "owner_id", Value: owner.ID},
			)
			continue
		}

		// Check if statement already exists for this period
		existingStatement, err := s.findStatementForPeriod(ctx, tenantID, owner.ID, periodStart, periodEnd)
		if err == nil && existingStatement != nil {
			s.logDebug("Statement already exists for owner and period - skipping",
				domain.Field{Key: "owner_id", Value: owner.ID},
				domain.Field{Key: "statement_id", Value: existingStatement.ID},
			)
			// Don't append existing statement IDs - only return newly created ones
			continue
		}

		// Create new statement
		statement, err := s.createStatementForPeriod(ctx, tenantID, owner, periodStart, periodEnd, statementType, generatedBy)
		if err != nil {
			s.logError("Failed to create statement for owner",
				domain.Field{Key: "owner_id", Value: owner.ID},
				domain.Field{Key: "error", Value: err},
			)
			failureCount++
			continue
		}

		generatedStatementIDs = append(generatedStatementIDs, statement.ID)
		successCount++

		s.logInfo("Successfully generated statement for owner",
			domain.Field{Key: "owner_id", Value: owner.ID},
			domain.Field{Key: "statement_id", Value: statement.ID},
			domain.Field{Key: "amount_due", Value: statement.AmountDue.Amount},
		)

		// Publish statement generated event
		if err := s.publishStatementGeneratedEvent(ctx, statement); err != nil {
			s.logWarn("Failed to publish statement generated event",
				domain.Field{Key: "statement_id", Value: statement.ID},
				domain.Field{Key: "error", Value: err},
			)
		}
	}

	s.logInfo("Statement auto-generation completed",
		domain.Field{Key: "total_owners", Value: len(paginatedOwners.Owners)},
		domain.Field{Key: "generated_count", Value: successCount},
		domain.Field{Key: "failed_count", Value: failureCount},
		domain.Field{Key: "skipped_count", Value: len(paginatedOwners.Owners) - successCount - failureCount},
	)

	return generatedStatementIDs, nil
}

// SyncRentalIncome synchronizes rental income from the rental module
// This ensures all rent payments are properly reflected in owner statements
func (s *FinancialIntegrationService) SyncRentalIncome(
	ctx context.Context,
	ownerID, tenantID domain.ID,
	periodStart, periodEnd time.Time,
) (int, error) {
	s.logInfo("Syncing rental income from rental module",
		domain.Field{Key: "owner_id", Value: ownerID},
		domain.Field{Key: "period_start", Value: periodStart},
		domain.Field{Key: "period_end", Value: periodEnd},
	)

	syncedCount := 0

	// TODO: Integrate with rental module to:
	// 1. Fetch all rent payments for owner's properties during period
	// 2. Check which payments have not been recorded yet
	// 3. Create rental income entries for missing payments
	// 4. Update relevant owner statements

	s.logInfo("Rental income sync completed",
		domain.Field{Key: "synced_count", Value: syncedCount},
	)

	return syncedCount, nil
}

// ReconcileOwnerBalance reconciles an owner's balance with actual statement data
// This ensures data consistency and identifies any discrepancies
func (s *FinancialIntegrationService) ReconcileOwnerBalance(
	ctx context.Context,
	ownerID, tenantID domain.ID,
) (*BalanceReconciliationResult, error) {
	s.logInfo("Reconciling owner balance",
		domain.Field{Key: "owner_id", Value: ownerID},
	)

	// Get current balance
	currentBalance, err := s.financialRepo.GetOwnerBalance(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get current balance: %w", err)
	}

	// Get all statements
	filters := ownerDomain.StatementFilters{
		Page:  1,
		Limit: 1000, // Get all statements for reconciliation
	}

	paginatedStatements, err := s.financialRepo.GetStatementsByOwner(ctx, tenantID, ownerID, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get statements: %w", err)
	}

	// Calculate expected balances
	expectedPendingIncome := int64(0)
	expectedPendingExpenses := int64(0)
	actualPaidAmount := int64(0)

	for _, statement := range paginatedStatements.Statements {
		switch statement.Status {
		case ownerDomain.StatementStatusIssued, ownerDomain.OwnerStatementStatusFinalized, ownerDomain.StatementStatusSent:
			expectedPendingIncome += statement.AmountDue.Amount
		case ownerDomain.StatementStatusPaid:
			actualPaidAmount += statement.AmountDue.Amount
		}
	}

	// Compare with actual balance
	currentPendingIncome := int64(currentBalance.PendingIncome * 100)
	currentPendingExpenses := int64(currentBalance.PendingExpenses * 100)

	result := &BalanceReconciliationResult{
		OwnerID:                ownerID,
		CurrentBalance:         currentBalance.CurrentBalance,
		CurrentPendingIncome:   currentBalance.PendingIncome,
		CurrentPendingExpenses: currentBalance.PendingExpenses,
		ExpectedPendingIncome:  float64(expectedPendingIncome) / 100,
		ExpectedPendingExpenses: float64(expectedPendingExpenses) / 100,
		PendingIncomeDiscrepancy: float64(currentPendingIncome-expectedPendingIncome) / 100,
		PendingExpensesDiscrepancy: float64(currentPendingExpenses-expectedPendingExpenses) / 100,
		IsReconciled:           currentPendingIncome == expectedPendingIncome && currentPendingExpenses == expectedPendingExpenses,
		ReconciledAt:           time.Now().UTC(),
		StatementCount:         len(paginatedStatements.Statements),
	}

	if !result.IsReconciled {
		s.logWarn("Balance reconciliation found discrepancies",
			domain.Field{Key: "owner_id", Value: ownerID},
			domain.Field{Key: "pending_income_diff", Value: result.PendingIncomeDiscrepancy},
			domain.Field{Key: "pending_expenses_diff", Value: result.PendingExpensesDiscrepancy},
		)
	}

	return result, nil
}

// ========== Owner Balance Integration ==========

// GetOwnerBalance retrieves the current balance for an owner
func (s *FinancialIntegrationService) GetOwnerBalance(
	ctx context.Context,
	tenantID, ownerID domain.ID,
) (*ownerDomain.OwnerBalance, error) {
	return s.financialRepo.GetOwnerBalance(ctx, tenantID, ownerID)
}

// GetOwnerFinancialSummary retrieves comprehensive financial summary for an owner
func (s *FinancialIntegrationService) GetOwnerFinancialSummary(
	ctx context.Context,
	ownerID, tenantID domain.ID,
	periodStart, periodEnd time.Time,
) (*OwnerFinancialSummary, error) {
	s.logInfo("Getting owner financial summary",
		domain.Field{Key: "owner_id", Value: ownerID},
		domain.Field{Key: "tenant_id", Value: tenantID},
	)

	// Get owner balance
	balance, err := s.financialRepo.GetOwnerBalance(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner balance: %w", err)
	}

	// Get statements for the period
	filters := ownerDomain.StatementFilters{
		PeriodStart: &periodStart,
		PeriodEnd:   &periodEnd,
		Page:        1,
		Limit:       100,
	}

	paginatedStatements, err := s.financialRepo.GetStatementsByOwner(ctx, tenantID, ownerID, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get statements: %w", err)
	}

	// Calculate totals
	totalRentCollected := int64(0)
	totalExpenses := int64(0)
	totalCommissions := int64(0)
	totalPayments := int64(0)

	for _, statement := range paginatedStatements.Statements {
		totalRentCollected += statement.GrossRentalIncome.Amount
		totalExpenses += statement.TotalExpenses.Amount
		totalCommissions += statement.AgencyCommission.Amount
		if statement.Status == ownerDomain.StatementStatusPaid {
			totalPayments += statement.AmountDue.Amount
		}
	}

	summary := &OwnerFinancialSummary{
		OwnerID:              ownerID,
		PeriodStart:          periodStart,
		PeriodEnd:            periodEnd,
		CurrentBalance:       balance.CurrentBalance,
		PendingIncome:        balance.PendingIncome,
		PendingExpenses:      balance.PendingExpenses,
		TotalRentCollected:   float64(totalRentCollected) / 100,
		TotalExpenses:        float64(totalExpenses) / 100,
		TotalCommissions:     float64(totalCommissions) / 100,
		TotalPaymentsMade:    float64(totalPayments) / 100,
		StatementCount:       len(paginatedStatements.Statements),
		PropertiesManaged:    balance.TotalPropertiesManaged,
		NextPaymentDate:      balance.NextPaymentDate,
		Currency:             balance.Currency,
	}

	return summary, nil
}

// ========== Additional Types ==========

// OwnerFinancialSummary represents a comprehensive financial summary for an owner
type OwnerFinancialSummary struct {
	OwnerID             domain.ID  `json:"owner_id"`
	PeriodStart         time.Time  `json:"period_start"`
	PeriodEnd           time.Time  `json:"period_end"`
	CurrentBalance      float64    `json:"current_balance"`
	PendingIncome       float64    `json:"pending_income"`
	PendingExpenses     float64    `json:"pending_expenses"`
	TotalRentCollected  float64    `json:"total_rent_collected"`
	TotalExpenses       float64    `json:"total_expenses"`
	TotalCommissions    float64    `json:"total_commissions"`
	TotalPaymentsMade   float64    `json:"total_payments_made"`
	StatementCount      int        `json:"statement_count"`
	PropertiesManaged   int        `json:"properties_managed"`
	NextPaymentDate     *time.Time `json:"next_payment_date,omitempty"`
	Currency            string     `json:"currency"`
}

// BalanceReconciliationResult represents the result of a balance reconciliation
type BalanceReconciliationResult struct {
	OwnerID                     domain.ID `json:"owner_id"`
	CurrentBalance              float64   `json:"current_balance"`
	CurrentPendingIncome        float64   `json:"current_pending_income"`
	CurrentPendingExpenses      float64   `json:"current_pending_expenses"`
	ExpectedPendingIncome       float64   `json:"expected_pending_income"`
	ExpectedPendingExpenses     float64   `json:"expected_pending_expenses"`
	PendingIncomeDiscrepancy    float64   `json:"pending_income_discrepancy"`
	PendingExpensesDiscrepancy  float64   `json:"pending_expenses_discrepancy"`
	IsReconciled                bool      `json:"is_reconciled"`
	ReconciledAt                time.Time `json:"reconciled_at"`
	StatementCount              int       `json:"statement_count"`
}

// ========== Private Helper Methods ==========

// findOrCreateDraftStatement finds an existing draft statement for the current period or creates one
func (s *FinancialIntegrationService) findOrCreateDraftStatement(
	ctx context.Context,
	tenantID, ownerID domain.ID,
	referenceDate time.Time,
) (*ownerDomain.OwnerStatement, error) {
	// Calculate period start and end for the month
	periodStart := time.Date(referenceDate.Year(), referenceDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd := periodStart.AddDate(0, 1, 0).Add(-time.Second)

	// Try to find existing draft statement for this period
	statement, err := s.findStatementForPeriod(ctx, tenantID, ownerID, periodStart, periodEnd)
	if err == nil && statement != nil {
		return statement, nil
	}

	// Get owner details to create statement
	owner, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner details: %w", err)
	}

	// Create new draft statement
	return s.createStatementForPeriod(ctx, tenantID, *owner, periodStart, periodEnd, ownerDomain.StatementTypeMonthly, tenantID)
}

// findStatementForPeriod finds a statement for a specific owner and period
func (s *FinancialIntegrationService) findStatementForPeriod(
	ctx context.Context,
	tenantID, ownerID domain.ID,
	periodStart, periodEnd time.Time,
) (*ownerDomain.OwnerStatement, error) {
	filters := ownerDomain.StatementFilters{
		PeriodStart: &periodStart,
		PeriodEnd:   &periodEnd,
		Page:        1,
		Limit:       1,
	}

	paginatedStatements, err := s.financialRepo.GetStatementsByOwner(ctx, tenantID, ownerID, filters)
	if err != nil {
		return nil, err
	}

	if len(paginatedStatements.Statements) == 0 {
		return nil, fmt.Errorf("no statement found for period")
	}

	return &paginatedStatements.Statements[0], nil
}

// createStatementForPeriod creates a new statement for a specific period
func (s *FinancialIntegrationService) createStatementForPeriod(
	ctx context.Context,
	tenantID domain.ID,
	owner ownerDomain.Owner,
	periodStart, periodEnd time.Time,
	statementType ownerDomain.OwnerStatementType,
	generatedBy domain.ID,
) (*ownerDomain.OwnerStatement, error) {
	// Create statement period
	period := ownerDomain.StatementPeriod{
		StartDate: periodStart,
		EndDate:   periodEnd,
		Month:     int(periodStart.Month()),
		Year:      periodStart.Year(),
		Quarter:   (int(periodStart.Month())-1)/3 + 1,
	}

	// Create new statement. StatementNumber is assigned below, either reserved
	// gap-free (GAP A) or via the legacy fallback when the numberer isn't wired.
	statement := &ownerDomain.OwnerStatement{
		AggregateRoot:      domain.NewAggregateRoot(domain.NewID(), tenantID, generatedBy),
		StatementType:      statementType,
		Period:             period,
		OwnerID:            owner.ID,
		OwnerName:          owner.GetFullName(),
		OwnerSalutation:    owner.PersonSalutation(),
		OwnerEmail:         owner.Email,
		GrossRentalIncome:  domain.Money{Amount: 0, Currency: "XOF"},
		TotalExpenses:      domain.Money{Amount: 0, Currency: "XOF"},
		AgencyCommission:   domain.Money{Amount: 0, Currency: "XOF"},
		NetAmount:          domain.Money{Amount: 0, Currency: "XOF"},
		TaxWithheld:        domain.Money{Amount: 0, Currency: "XOF"},
		AmountDue:          domain.Money{Amount: 0, Currency: "XOF"},
		Status:             ownerDomain.StatementStatusDraft,
		IssuedDate:         time.Now().UTC(),
		DueDate:            periodEnd.AddDate(0, 0, 10), // 10 days after period end
		TaxManagement:      ownerDomain.TaxManagementPreference(owner.TaxManagementPreference),
		TaxRate:            0.0,
		TaxAmount:          domain.Money{Amount: 0, Currency: "XOF"},
		RentalIncomes:      []ownerDomain.OwnerRentalIncome{},
		Expenses:           []ownerDomain.OwnerExpense{},
		Adjustments:        []ownerDomain.OwnerAdjustment{},
	}

	// Save statement. GAP A: when the numberer is wired, reserve the number
	// gap-free inside the SAME transaction as the persist (a failed persist
	// rolls back the reservation too); otherwise fall back to the legacy,
	// non-gap-free inline number (tests only).
	if s.numberer != nil {
		ownerCode := s.numberer.ResolveOwnerCode(ctx, tenantID, owner.ID)
		if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
			number, err := s.numberer.Next(ctx, tenantID, ownerCode, numbering.DocumentRef{OwnerID: owner.ID})
			if err != nil {
				return fmt.Errorf("failed to reserve owner statement number: %w", err)
			}
			statement.StatementNumber = number
			return s.financialRepo.CreateStatement(ctx, statement)
		}); err != nil {
			return nil, fmt.Errorf("failed to create statement: %w", err)
		}
	} else {
		statement.StatementNumber = fmt.Sprintf("STMT-%s-%s", owner.ID.String()[:8], periodStart.Format("200601"))
		if err := s.financialRepo.CreateStatement(ctx, statement); err != nil {
			return nil, fmt.Errorf("failed to create statement: %w", err)
		}
	}

	s.logInfo("Created new draft statement",
		domain.Field{Key: "statement_id", Value: statement.ID},
		domain.Field{Key: "owner_id", Value: owner.ID},
		domain.Field{Key: "period", Value: fmt.Sprintf("%s to %s", periodStart.Format("2006-01-02"), periodEnd.Format("2006-01-02"))},
	)

	return statement, nil
}

// daysInMonth returns the number of days in the month of the given date
func daysInMonth(t time.Time) int {
	year, month, _ := t.Date()
	firstDay := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	lastDay := firstDay.AddDate(0, 1, 0).Add(-time.Second)
	return lastDay.Day()
}

// publishRentalIncomeRecordedEvent publishes an event when rental income is recorded
func (s *FinancialIntegrationService) publishRentalIncomeRecordedEvent(
	ctx context.Context,
	ownerID, statementID, incomeID domain.ID,
	amount domain.Money,
) error {
	// Event publishing is optional for now
	// Full implementation requires additional context data from rental income entity
	// TODO: Enhance event publishing with complete data
	return nil
}

// publishStatementGeneratedEvent publishes an event when a statement is generated
func (s *FinancialIntegrationService) publishStatementGeneratedEvent(
	ctx context.Context,
	statement *ownerDomain.OwnerStatement,
) error {
	if s.eventBus == nil && s.outboxStore == nil {
		return nil
	}

	// Save existing statement events to outbox within transaction
	err := s.tx.WithinTenantTx(ctx, statement.TenantID.String(), func(ctx context.Context) error {
		for _, event := range statement.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}
		return nil
	})

	return err
}
