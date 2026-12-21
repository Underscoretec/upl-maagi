package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerPayoutService handles owner payment processing and payout operations
type OwnerPayoutService struct {
	financialRepo ownerDomain.FinancialRepository
	ownerRepo     ownerDomain.OwnerRepository
	eventBus      domain.EventBus
	logger        domain.Logger
	config        PayoutConfig
}

// PayoutConfig holds configuration for payout operations
type PayoutConfig struct {
	BiMonthlyPaymentDay1 int    `json:"bi_monthly_payment_day1"` // 11th
	BiMonthlyPaymentDay2 int    `json:"bi_monthly_payment_day2"` // 20th
	DefaultCurrency      string `json:"default_currency"`
	MinimumPayoutAmount  int64  `json:"minimum_payout_amount"` // Minimum amount to process payout (in cents)
	EnableAutoPayout     bool   `json:"enable_auto_payout"`
	RequireApproval      bool   `json:"require_approval"`
	BatchSizeLimit       int    `json:"batch_size_limit"`
	RetryAttempts        int    `json:"retry_attempts"`
}

// NewOwnerPayoutService creates a new owner payout service
func NewOwnerPayoutService(
	financialRepo ownerDomain.FinancialRepository,
	ownerRepo ownerDomain.OwnerRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
) *OwnerPayoutService {
	return &OwnerPayoutService{
		financialRepo: financialRepo,
		ownerRepo:     ownerRepo,
		eventBus:      eventBus,
		logger:        logger,
		config: PayoutConfig{
			BiMonthlyPaymentDay1: 11,
			BiMonthlyPaymentDay2: 20,
			DefaultCurrency:      "XOF",
			MinimumPayoutAmount:  1000, // 10 XOF minimum
			EnableAutoPayout:     true,
			RequireApproval:      true,
			BatchSizeLimit:       500,
			RetryAttempts:        3,
		},
	}
}

// ========== Request/Response DTOs ==========

// ProcessPaymentWaveRequest represents a request to process a payment wave
type ProcessPaymentWaveRequest struct {
	WaveNumber      int                `json:"wave_number"` // 1 for 11th, 2 for 20th
	Month           int                `json:"month"`
	Year            int                `json:"year"`
	OwnerIDs        []domain.ID        `json:"owner_ids,omitempty"` // If empty, process all eligible owners
	DryRun          bool               `json:"dry_run"`
	RequireApproval bool               `json:"require_approval"`
	TenantID        domain.ID          `json:"tenant_id"`
	ProcessedBy     domain.ID          `json:"processed_by"`
}

// PaymentWaveResponse represents the response from processing a payment wave
type PaymentWaveResponse struct {
	WaveNumber        int                           `json:"wave_number"`
	PaymentDate       time.Time                     `json:"payment_date"`
	TotalOwners       int                           `json:"total_owners"`
	TotalAmount       domain.Money                  `json:"total_amount"`
	SuccessfulPayouts int                           `json:"successful_payouts"`
	FailedPayouts     int                           `json:"failed_payouts"`
	Statements        []*ownerDomain.OwnerStatement `json:"statements"`
	Errors            []PayoutError                 `json:"errors,omitempty"`
	PaymentBatch      *ownerDomain.PaymentBatch     `json:"payment_batch,omitempty"`
}

// CreateTransferOrderRequest represents a request to create transfer orders
type CreateTransferOrderRequest struct {
	StatementIDs    []domain.ID `json:"statement_ids"`
	GroupingMethod  string      `json:"grouping_method"` // by-bank or single
	ExportFormats   []string    `json:"export_formats"`  // csv, pdf
	RequireApproval bool        `json:"require_approval"`
	TenantID        domain.ID   `json:"tenant_id"`
	CreatedBy       domain.ID   `json:"created_by"`
}

// TransferOrderResponse represents the response from creating transfer orders
type TransferOrderResponse struct {
	TotalOrders     int                  `json:"total_orders"`
	TotalAmount     domain.Money         `json:"total_amount"`
	TransferOrders  []TransferOrder      `json:"transfer_orders"`
	GeneratedFiles  []GeneratedFile      `json:"generated_files,omitempty"`
}

// TransferOrder represents a grouped transfer order
type TransferOrder struct {
	ID              domain.ID         `json:"id"`
	BankName        string            `json:"bank_name"`
	BankCode        string            `json:"bank_code,omitempty"`
	OwnerIDs        []domain.ID       `json:"owner_ids"`
	StatementIDs    []domain.ID       `json:"statement_ids"`
	TotalAmount     domain.Money      `json:"total_amount"`
	TransferCount   int               `json:"transfer_count"`
	Status          string            `json:"status"`
	CreatedAt       time.Time         `json:"created_at"`
	ApprovedAt      *time.Time        `json:"approved_at,omitempty"`
	ProcessedAt     *time.Time        `json:"processed_at,omitempty"`
	FileURLs        map[string]string `json:"file_urls,omitempty"`
}

// PayoutError represents an error that occurred during payout processing
type PayoutError struct {
	OwnerID     domain.ID `json:"owner_id"`
	StatementID domain.ID `json:"statement_id,omitempty"`
	Error       string    `json:"error"`
}

// PaymentScheduleInfo represents payment schedule information for an owner
type PaymentScheduleInfo struct {
	OwnerID         domain.ID     `json:"owner_id"`
	OwnerName       string        `json:"owner_name"`
	OwnerSalutation string        `json:"owner_salutation,omitempty"`
	WaveNumber      int           `json:"wave_number"`
	NextPaymentDate time.Time     `json:"next_payment_date"`
	PaymentDay      int           `json:"payment_day"`
	IsActive        bool          `json:"is_active"`
	AutoGenerate    bool          `json:"auto_generate"`
	MinimumAmount   domain.Money  `json:"minimum_amount"`
}

// ========== Payment Wave Processing ==========

// ErrPaymentWaveProcessDeprecated guards OwnerPayoutService.ProcessPaymentWave
// (F2b-A mechanism-B deprecation). This ledger-less statement-wave path only
// calls financialRepo.ProcessPaymentBatch, which marks owner.owner_statements
// paid and advances owner.payment_schedules — it never posts an
// owner_period_payout ledger leg or creates a financial.disbursement row, so
// it silently diverges from the disbursement-based owner-payout flow that is
// now the sole source of truth (DisbursementService.Transition's
// mark_deposited posts the owner_period_payout leg exactly once). Refuses
// unconditionally, regardless of caller — including the HTTP handler, which
// also returns 410 before reaching this method (see
// OwnerFinancialHandler.ProcessPaymentWave) — so this remains refused even if
// called directly (e.g. from gRPC, tests, or a future internal caller). Use
// the disbursement-based wave (POST /api/v1/disbursements → ... →
// mark_deposited) instead.
var ErrPaymentWaveProcessDeprecated = errors.New("payment-wave processing is deprecated; use the disbursement-based owner-payout flow (POST /api/v1/disbursements) instead")

// ProcessPaymentWave processes a payment wave for the specified date.
//
// DEPRECATED (F2b-A): refuses unconditionally — see
// ErrPaymentWaveProcessDeprecated. The pre-deprecation implementation
// (eligible-statement lookup, per-owner batch construction, ledger-less
// ProcessPaymentBatch call, wave-processed event) is preserved in this
// branch's git history.
func (s *OwnerPayoutService) ProcessPaymentWave(
	ctx context.Context,
	request ProcessPaymentWaveRequest,
) (*PaymentWaveResponse, error) {
	return nil, ErrPaymentWaveProcessDeprecated
}

// GetPaymentWaveSchedule retrieves the payment wave schedule for a month
func (s *OwnerPayoutService) GetPaymentWaveSchedule(
	ctx context.Context,
	month, year int,
	tenantID domain.ID,
) (*PaymentWaveSchedule, error) {
	s.logger.Info("Getting payment wave schedule",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "month", Value: month},
		domain.Field{Key: "year", Value: year},
	)

	// Calculate wave dates
	wave1Date := time.Date(year, time.Month(month), s.config.BiMonthlyPaymentDay1, 9, 0, 0, 0, time.UTC)
	wave2Date := time.Date(year, time.Month(month), s.config.BiMonthlyPaymentDay2, 9, 0, 0, 0, time.UTC)

	// Get payment schedules due for execution
	wave1Schedules, err := s.financialRepo.GetSchedulesDueForExecution(ctx, tenantID, wave1Date)
	if err != nil {
		return nil, fmt.Errorf("failed to get wave 1 schedules: %w", err)
	}

	wave2Schedules, err := s.financialRepo.GetSchedulesDueForExecution(ctx, tenantID, wave2Date)
	if err != nil {
		return nil, fmt.Errorf("failed to get wave 2 schedules: %w", err)
	}

	// Calculate totals for each wave
	wave1Total := int64(0)
	for _, schedule := range wave1Schedules {
		// Estimate amount based on owner balance
		balance, err := s.financialRepo.GetOwnerBalance(ctx, tenantID, schedule.OwnerID)
		if err == nil && balance != nil {
			wave1Total += int64(balance.PendingIncome)
		}
	}

	wave2Total := int64(0)
	for _, schedule := range wave2Schedules {
		balance, err := s.financialRepo.GetOwnerBalance(ctx, tenantID, schedule.OwnerID)
		if err == nil && balance != nil {
			wave2Total += int64(balance.PendingIncome)
		}
	}

	schedule := &PaymentWaveSchedule{
		Month: month,
		Year:  year,
		Wave1: WaveInfo{
			Date:        wave1Date,
			OwnerCount:  len(wave1Schedules),
			TotalAmount: domain.Money{Amount: wave1Total, Currency: s.config.DefaultCurrency},
			Status:      s.determineWaveStatus(wave1Date),
		},
		Wave2: WaveInfo{
			Date:        wave2Date,
			OwnerCount:  len(wave2Schedules),
			TotalAmount: domain.Money{Amount: wave2Total, Currency: s.config.DefaultCurrency},
			Status:      s.determineWaveStatus(wave2Date),
		},
	}

	return schedule, nil
}

// ========== Transfer Order Management ==========

// CreateTransferOrders creates transfer orders grouped by bank
func (s *OwnerPayoutService) CreateTransferOrders(
	ctx context.Context,
	request CreateTransferOrderRequest,
) (*TransferOrderResponse, error) {
	s.logger.Info("Creating transfer orders",
		domain.Field{Key: "tenant_id", Value: request.TenantID},
		domain.Field{Key: "statement_count", Value: len(request.StatementIDs)},
		domain.Field{Key: "grouping_method", Value: request.GroupingMethod},
	)

	// Get all statements
	statements := make([]*ownerDomain.OwnerStatement, 0)
	for _, statementID := range request.StatementIDs {
		statement, err := s.financialRepo.GetStatementByID(ctx, request.TenantID, statementID)
		if err != nil {
			s.logger.Warn("Failed to get statement",
				domain.Field{Key: "statement_id", Value: statementID},
				domain.Field{Key: "error", Value: err.Error()},
			)
			continue
		}
		statements = append(statements, statement)
	}

	// Group statements by bank or single group
	var transferOrders []TransferOrder
	if request.GroupingMethod == "by-bank" {
		transferOrders = s.groupStatementsByBank(statements, request)
	} else {
		transferOrders = s.createSingleTransferOrder(statements, request)
	}

	// Calculate total amount
	totalAmount := domain.Money{Amount: 0, Currency: s.config.DefaultCurrency}
	for _, order := range transferOrders {
		totalAmount.Amount += order.TotalAmount.Amount
	}

	response := &TransferOrderResponse{
		TotalOrders:    len(transferOrders),
		TotalAmount:    totalAmount,
		TransferOrders: transferOrders,
		GeneratedFiles: make([]GeneratedFile, 0),
	}

	// TODO: Generate transfer order files (CSV, PDF)
	// This would integrate with file generation service

	s.logger.Info("Transfer orders created successfully",
		domain.Field{Key: "total_orders", Value: response.TotalOrders},
		domain.Field{Key: "total_amount", Value: response.TotalAmount.Amount},
	)

	return response, nil
}

// ========== Payment Schedule Management ==========

// GetOwnerPaymentSchedule retrieves the payment schedule for an owner
func (s *OwnerPayoutService) GetOwnerPaymentSchedule(
	ctx context.Context,
	ownerID, tenantID domain.ID,
) (*PaymentScheduleInfo, error) {
	schedule, err := s.financialRepo.GetPaymentSchedule(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}

	// Get owner details
	owner, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner: %w", err)
	}

	waveNumber := 1
	paymentDay := schedule.PaymentDay1
	if schedule.PaymentDay2 > 0 && time.Now().Day() > schedule.PaymentDay1 {
		waveNumber = 2
		paymentDay = schedule.PaymentDay2
	}

	info := &PaymentScheduleInfo{
		OwnerID:         ownerID,
		OwnerName:       fmt.Sprintf("%s %s", owner.FirstName, owner.LastName),
		OwnerSalutation: owner.PersonSalutation(),
		WaveNumber:      waveNumber,
		NextPaymentDate: schedule.NextExecution,
		PaymentDay:      paymentDay,
		IsActive:        schedule.IsActive,
		AutoGenerate:    schedule.AutoGenerate,
		MinimumAmount:   schedule.MinimumAmount,
	}

	return info, nil
}

// UpdateOwnerPaymentSchedule updates the payment schedule for an owner
func (s *OwnerPayoutService) UpdateOwnerPaymentSchedule(
	ctx context.Context,
	ownerID, tenantID domain.ID,
	updates map[string]interface{},
) (*ownerDomain.PaymentSchedule, error) {
	s.logger.Info("Updating owner payment schedule",
		domain.Field{Key: "owner_id", Value: ownerID},
		domain.Field{Key: "tenant_id", Value: tenantID},
	)

	schedule, err := s.financialRepo.GetPaymentSchedule(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}

	// Apply updates
	if isActive, ok := updates["is_active"].(bool); ok {
		schedule.IsActive = isActive
	}
	if autoGenerate, ok := updates["auto_generate"].(bool); ok {
		schedule.AutoGenerate = autoGenerate
	}
	if preferredMethod, ok := updates["preferred_payment_method"].(string); ok {
		schedule.PreferredPaymentMethod = preferredMethod
	}

	if err := s.financialRepo.UpdatePaymentSchedule(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to update payment schedule: %w", err)
	}

	s.logger.Info("Payment schedule updated successfully",
		domain.Field{Key: "owner_id", Value: ownerID},
	)

	return schedule, nil
}

// ========== Helper Methods ==========

// getEligibleStatements retrieves statements eligible for payment in the wave
func (s *OwnerPayoutService) getEligibleStatements(
	ctx context.Context,
	request ProcessPaymentWaveRequest,
) ([]*ownerDomain.OwnerStatement, error) {
	// Get pending statements
	allStatements, err := s.financialRepo.GetPendingStatements(ctx, request.TenantID)
	if err != nil {
		return nil, err
	}

	// Filter by wave and owner IDs if provided
	eligibleStatements := make([]*ownerDomain.OwnerStatement, 0)
	for i := range allStatements {
		statement := &allStatements[i]

		// Check if statement matches the period
		if statement.Period.Month != request.Month || statement.Period.Year != request.Year {
			continue
		}

		// If specific owner IDs provided, filter by them
		if len(request.OwnerIDs) > 0 {
			found := false
			for _, ownerID := range request.OwnerIDs {
				if statement.OwnerID == ownerID {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Check if owner has payment schedule matching this wave
		schedule, err := s.financialRepo.GetPaymentSchedule(ctx, request.TenantID, statement.OwnerID)
		if err != nil {
			s.logger.Warn("Failed to get payment schedule for owner",
				domain.Field{Key: "owner_id", Value: statement.OwnerID},
				domain.Field{Key: "error", Value: err.Error()},
			)
			continue
		}

		// Determine which wave this owner belongs to based on payment day
		ownerWave := 1
		if schedule.PaymentDay2 > 0 && statement.OwnerID.String()[len(statement.OwnerID.String())-1] > '7' {
			ownerWave = 2
		}

		if ownerWave == request.WaveNumber {
			eligibleStatements = append(eligibleStatements, statement)
		}
	}

	return eligibleStatements, nil
}

// createPaymentBatch creates a payment batch from statements
func (s *OwnerPayoutService) createPaymentBatch(
	statements []*ownerDomain.OwnerStatement,
	paymentDate time.Time,
	request ProcessPaymentWaveRequest,
) *ownerDomain.PaymentBatch {
	statementIDs := make([]domain.ID, len(statements))
	totalAmount := 0.0

	for i, statement := range statements {
		statementIDs[i] = statement.ID
		totalAmount += statement.AmountDue.Float64()
	}

	batch := &ownerDomain.PaymentBatch{
		ID:                domain.NewID(),
		BatchDate:         time.Now().UTC(),
		PaymentDate:       paymentDate,
		StatementIDs:      statementIDs,
		TotalAmount:       totalAmount,
		Currency:          s.config.DefaultCurrency,
		ProcessedBy:       request.ProcessedBy,
		Status:            "completed",
		TransferReference: fmt.Sprintf("WAVE%d-%d%02d-%d", request.WaveNumber, request.Year, request.Month, time.Now().Unix()%10000),
		CreatedAt:         time.Now().UTC(),
		ProcessedAt:       new(time.Time),
	}
	*batch.ProcessedAt = time.Now().UTC()

	return batch
}

// groupStatementsByBank groups statements by bank for transfer orders
func (s *OwnerPayoutService) groupStatementsByBank(
	statements []*ownerDomain.OwnerStatement,
	request CreateTransferOrderRequest,
) []TransferOrder {
	bankGroups := make(map[string]*TransferOrder)

	for _, statement := range statements {
		// TODO: Get actual bank information from owner's bank account
		// For now, use a placeholder bank name
		bankName := "Default Bank"

		if _, exists := bankGroups[bankName]; !exists {
			bankGroups[bankName] = &TransferOrder{
				ID:            domain.NewID(),
				BankName:      bankName,
				OwnerIDs:      make([]domain.ID, 0),
				StatementIDs:  make([]domain.ID, 0),
				TotalAmount:   domain.Money{Amount: 0, Currency: s.config.DefaultCurrency},
				TransferCount: 0,
				Status:        "pending_approval",
				CreatedAt:     time.Now().UTC(),
				FileURLs:      make(map[string]string),
			}
		}

		order := bankGroups[bankName]
		order.OwnerIDs = append(order.OwnerIDs, statement.OwnerID)
		order.StatementIDs = append(order.StatementIDs, statement.ID)
		order.TotalAmount.Amount += statement.AmountDue.Amount
		order.TransferCount++
	}

	orders := make([]TransferOrder, 0, len(bankGroups))
	for _, order := range bankGroups {
		orders = append(orders, *order)
	}

	return orders
}

// createSingleTransferOrder creates a single transfer order for all statements
func (s *OwnerPayoutService) createSingleTransferOrder(
	statements []*ownerDomain.OwnerStatement,
	request CreateTransferOrderRequest,
) []TransferOrder {
	order := TransferOrder{
		ID:            domain.NewID(),
		BankName:      "All Banks",
		OwnerIDs:      make([]domain.ID, 0),
		StatementIDs:  make([]domain.ID, 0),
		TotalAmount:   domain.Money{Amount: 0, Currency: s.config.DefaultCurrency},
		TransferCount: 0,
		Status:        "pending_approval",
		CreatedAt:     time.Now().UTC(),
		FileURLs:      make(map[string]string),
	}

	for _, statement := range statements {
		order.OwnerIDs = append(order.OwnerIDs, statement.OwnerID)
		order.StatementIDs = append(order.StatementIDs, statement.ID)
		order.TotalAmount.Amount += statement.AmountDue.Amount
		order.TransferCount++
	}

	return []TransferOrder{order}
}

// determineWaveStatus determines the status of a payment wave based on date
func (s *OwnerPayoutService) determineWaveStatus(waveDate time.Time) string {
	now := time.Now().UTC()

	if waveDate.Before(now) {
		return "completed"
	} else if waveDate.Format("2006-01-02") == now.Format("2006-01-02") {
		return "processing"
	}
	return "pending"
}

// validatePaymentWaveRequest validates a payment wave processing request
func (s *OwnerPayoutService) validatePaymentWaveRequest(request ProcessPaymentWaveRequest) error {
	if request.TenantID.IsEmpty() {
		return domain.NewDomainError("missing_tenant_id", "Tenant ID is required")
	}

	if request.ProcessedBy.IsEmpty() {
		return domain.NewDomainError("missing_processed_by", "Processed by user ID is required")
	}

	if request.WaveNumber != 1 && request.WaveNumber != 2 {
		return domain.NewDomainError("invalid_wave_number", "Wave number must be 1 or 2")
	}

	if request.Month < 1 || request.Month > 12 {
		return domain.NewDomainError("invalid_month", "Month must be between 1 and 12")
	}

	if request.Year < 2000 || request.Year > 2100 {
		return domain.NewDomainError("invalid_year", "Year must be between 2000 and 2100")
	}

	return nil
}

// publishPaymentWaveEvent publishes a payment wave processed event
func (s *OwnerPayoutService) publishPaymentWaveEvent(
	ctx context.Context,
	response *PaymentWaveResponse,
	request ProcessPaymentWaveRequest,
) error {
	// TODO: Create and publish PaymentWaveProcessedEvent
	s.logger.Debug("Publishing payment wave event",
		domain.Field{Key: "wave_number", Value: response.WaveNumber},
		domain.Field{Key: "successful_payouts", Value: response.SuccessfulPayouts},
	)
	return nil
}

// ========== Additional Types ==========

// PaymentWaveSchedule represents the bi-monthly payment schedule
type PaymentWaveSchedule struct {
	Month int      `json:"month"`
	Year  int      `json:"year"`
	Wave1 WaveInfo `json:"wave1"`
	Wave2 WaveInfo `json:"wave2"`
}

// WaveInfo represents information about a specific payment wave
type WaveInfo struct {
	Date        time.Time    `json:"date"`
	OwnerCount  int          `json:"owner_count"`
	TotalAmount domain.Money `json:"total_amount"`
	Status      string       `json:"status"` // pending, processing, completed
}
