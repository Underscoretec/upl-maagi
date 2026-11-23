package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// CommissionService manages commission operations
type CommissionService struct {
	commissionRepo  domain.CommissionRepository
	transactionRepo domain.TransactionRepository
	paymentRepo     domain.PaymentRepository
	eventBus        sharedDomain.EventBus
	logger          sharedDomain.Logger
	config          CommissionConfig
	tx              persistence.TxManager
	outboxStore outbox.Writer
}

// CommissionConfig holds configuration for commission management
type CommissionConfig struct {
	DefaultDueDays       int     `json:"default_due_days"`
	AutoApproveThreshold int64   `json:"auto_approve_threshold"`
	MaxCommissionRate    float64 `json:"max_commission_rate"`
	EnableAutoCalculation bool    `json:"enable_auto_calculation"`
}

// NewCommissionService creates a new commission service
func NewCommissionService(
	commissionRepo domain.CommissionRepository,
	transactionRepo domain.TransactionRepository,
	paymentRepo domain.PaymentRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	config CommissionConfig,
	tx persistence.TxManager,
	outboxStore outbox.Writer,
) *CommissionService {
	return &CommissionService{
		commissionRepo:  commissionRepo,
		transactionRepo: transactionRepo,
		paymentRepo:     paymentRepo,
		eventBus:        eventBus,
		logger:          logger,
		config:          config,
		tx:              tx,
		outboxStore:     outboxStore,
	}
}

// CreateCommissionRequest represents a request to create a commission
type CreateCommissionRequest struct {
	TransactionID   sharedDomain.ID `json:"transaction_id" validate:"required"`
	AgentID         sharedDomain.ID `json:"agent_id" validate:"required"`
	AgentName       string          `json:"agent_name" validate:"required"`
	PropertyID      sharedDomain.ID `json:"property_id" validate:"required"`
	ClientID        sharedDomain.ID `json:"client_id" validate:"required"`
	TransactionType string          `json:"transaction_type" validate:"required"`
	BaseAmount      sharedDomain.Money    `json:"base_amount" validate:"required"`
	CommissionRate  float64         `json:"commission_rate" validate:"required"`
	DueDate         *time.Time      `json:"due_date,omitempty"`
	Notes           string          `json:"notes,omitempty"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
}

// CreateCommission creates a new commission record
func (s *CommissionService) CreateCommission(
	ctx context.Context,
	request CreateCommissionRequest,
	tenantID sharedDomain.ID,
) (*domain.Commission, error) {
	s.logger.Info("Creating commission",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "transaction_id", Value: request.TransactionID},
		sharedDomain.Field{Key: "agent_id", Value: request.AgentID},
		sharedDomain.Field{Key: "base_amount", Value: request.BaseAmount.Amount},
		sharedDomain.Field{Key: "commission_rate", Value: request.CommissionRate},
	)

	// Validate request
	if err := s.validateCommissionRequest(request); err != nil {
		return nil, err
	}

	// Verify transaction exists and belongs to tenant
	transaction, err := s.transactionRepo.GetByID(ctx, request.TransactionID)
	if err != nil {
		return nil, fmt.Errorf("transaction not found: %w", err)
	}

	if transaction.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("invalid_tenant", "Transaction does not belong to this tenant")
	}

	// Create commission
	commission := domain.NewCommission(
		request.TransactionID,
		request.AgentID,
		tenantID,
		request.AgentName,
		request.BaseAmount,
		request.CommissionRate,
	)

	// Set optional fields
	if request.DueDate != nil {
		commission.DueDate = *request.DueDate
	}
	if request.Notes != "" {
		commission.Notes = request.Notes
	}
	if request.Metadata != nil {
		if jsonBytes, err := json.Marshal(request.Metadata); err == nil {
			commission.Metadata = sharedDomain.JSONRaw(jsonBytes)
		}
	}

	// Save commission and events within transaction (using context-based pattern)
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		// Save commission — the ctx-only writer enlists in the ambient tx.
		if err := s.commissionRepo.CreateCtx(txCtx, commission); err != nil {
			return fmt.Errorf("failed to create commission: %w", err)
		}

		// Save commission event to outbox (within same transaction).
		// PropertyID/TransactionType come from the request, not the commission
		// entity — domain.Commission no longer carries those fields since
		// financial.commissions has no matching columns for them.
		event := domain.NewCommissionCalculatedEvent(
			commission.TenantID,
			request.PropertyID,
			commission.TransactionID,
			commission.AgentID,
			commission.CommissionAmount,
			commission.CommissionRate,
			request.TransactionType,
		)
		if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
			return fmt.Errorf("failed to save event to outbox: %w", err)
		}

		return nil
	})

	if err != nil {
		s.logger.Error("Transaction failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Commission created successfully",
		sharedDomain.Field{Key: "commission_id", Value: commission.ID},
		sharedDomain.Field{Key: "commission_number", Value: commission.CommissionNumber},
		sharedDomain.Field{Key: "amount", Value: commission.CommissionAmount.Amount},
	)

	return commission, nil
}

// ApproveCommission approves a commission
func (s *CommissionService) ApproveCommission(
	ctx context.Context,
	commissionID sharedDomain.ID,
	approvedBy sharedDomain.ID,
	notes string,
) error {
	s.logger.Info("Approving commission",
		sharedDomain.Field{Key: "commission_id", Value: commissionID},
		sharedDomain.Field{Key: "approved_by", Value: approvedBy},
	)

	commission, err := s.commissionRepo.GetByID(ctx, commissionID)
	if err != nil {
		return fmt.Errorf("commission not found: %w", err)
	}

	if commission.Status != domain.CommissionStatusCalculated {
		return sharedDomain.NewDomainError("commission_not_calculated", "Commission must be calculated before approval")
	}

	commission.Status = domain.CommissionStatusApproved
	if notes != "" {
		commission.Notes = notes
	}
	commission.IncrementVersion()

	// Update commission and save event within transaction (using context-based pattern)
	err = s.tx.WithinTenantTx(ctx, commission.TenantID.String(), func(txCtx context.Context) error {
		// Update commission — the ctx-only writer enlists in the ambient tx.
		if err := s.commissionRepo.UpdateCtx(txCtx, commission); err != nil {
			return fmt.Errorf("failed to approve commission: %w", err)
		}

		// Save commission event to outbox (within same transaction).
		// PropertyID/TransactionType are no longer tracked on domain.Commission
		// (financial.commissions has no matching columns), so they're zero-valued
		// here — matching the pre-existing behaviour of this dead code path,
		// where a GetByID-loaded commission never had those fields populated
		// from the database either.
		event := domain.NewCommissionCalculatedEvent(
			commission.TenantID,
			sharedDomain.ID{},
			commission.TransactionID,
			commission.AgentID,
			commission.CommissionAmount,
			commission.CommissionRate,
			"",
		)
		if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
			return fmt.Errorf("failed to save event to outbox: %w", err)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Commission approved successfully",
		sharedDomain.Field{Key: "commission_id", Value: commissionID},
		sharedDomain.Field{Key: "approved_by", Value: approvedBy},
	)

	return nil
}

// MarkCommissionPaid marks a commission as paid
func (s *CommissionService) MarkCommissionPaid(
	ctx context.Context,
	commissionID sharedDomain.ID,
	paymentID sharedDomain.ID,
	paymentMethod string,
) error {
	s.logger.Info("Marking commission as paid",
		sharedDomain.Field{Key: "commission_id", Value: commissionID},
		sharedDomain.Field{Key: "payment_id", Value: paymentID},
		sharedDomain.Field{Key: "payment_method", Value: paymentMethod},
	)

	commission, err := s.commissionRepo.GetByID(ctx, commissionID)
	if err != nil {
		return fmt.Errorf("commission not found: %w", err)
	}

	if commission.Status != domain.CommissionStatusApproved {
		return sharedDomain.NewDomainError("commission_not_approved", "Commission must be approved before marking as paid")
	}

	commission.Status = domain.CommissionStatusPaid
	commission.PaymentID = &paymentID
	now := time.Now().UTC()
	commission.PaidAt = &now
	commission.IncrementVersion()

	// Update commission and save event within transaction (using context-based pattern)
	err = s.tx.WithinTenantTx(ctx, commission.TenantID.String(), func(txCtx context.Context) error {
		// Update commission — the ctx-only writer enlists in the ambient tx.
		if err := s.commissionRepo.UpdateCtx(txCtx, commission); err != nil {
			return fmt.Errorf("failed to mark commission as paid: %w", err)
		}

		// Save commission event to outbox (within same transaction).
		// PropertyID/TransactionType are no longer tracked on domain.Commission
		// (see the ApproveCommission note above for why zero values here match
		// pre-existing behaviour). paymentMethod is likewise not persisted:
		// financial.commissions has no payment_method column.
		event := domain.NewCommissionCalculatedEvent(
			commission.TenantID,
			sharedDomain.ID{},
			commission.TransactionID,
			commission.AgentID,
			commission.CommissionAmount,
			commission.CommissionRate,
			"",
		)
		if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
			return fmt.Errorf("failed to save event to outbox: %w", err)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Commission marked as paid successfully",
		sharedDomain.Field{Key: "commission_id", Value: commissionID},
		sharedDomain.Field{Key: "payment_id", Value: paymentID},
	)

	return nil
}

// BulkMarkCommissionsAsPaid marks multiple commissions as paid
func (s *CommissionService) BulkMarkCommissionsAsPaid(
	ctx context.Context,
	commissionIDs []sharedDomain.ID,
	paymentID sharedDomain.ID,
	paymentMethod string,
) error {
	s.logger.Info("Bulk marking commissions as paid",
		sharedDomain.Field{Key: "commission_count", Value: len(commissionIDs)},
		sharedDomain.Field{Key: "payment_id", Value: paymentID},
		sharedDomain.Field{Key: "payment_method", Value: paymentMethod},
	)

	if err := s.commissionRepo.BulkMarkAsPaid(ctx, commissionIDs, paymentID); err != nil {
		return fmt.Errorf("failed to bulk mark commissions as paid: %w", err)
	}

	s.logger.Info("Commissions bulk marked as paid successfully",
		sharedDomain.Field{Key: "commission_count", Value: len(commissionIDs)},
		sharedDomain.Field{Key: "payment_id", Value: paymentID},
	)

	return nil
}

// GetCommission retrieves a commission by ID
func (s *CommissionService) GetCommission(ctx context.Context, commissionID sharedDomain.ID) (*domain.Commission, error) {
	return s.commissionRepo.GetByID(ctx, commissionID)
}

// ListCommissions lists commissions for a tenant
func (s *CommissionService) ListCommissions(
	ctx context.Context,
	tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Commission, int64, error) {
	return s.commissionRepo.GetByTenant(ctx, tenantID, limit, offset)
}

// ListCommissionsByAgent lists commissions for a specific agent
func (s *CommissionService) ListCommissionsByAgent(
	ctx context.Context,
	agentID, tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Commission, int64, error) {
	return s.commissionRepo.GetByAgent(ctx, agentID, tenantID, limit, offset)
}

// ListCommissionsByStatus lists commissions by status
func (s *CommissionService) ListCommissionsByStatus(
	ctx context.Context,
	status domain.CommissionStatus,
	tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Commission, int64, error) {
	return s.commissionRepo.GetByStatus(ctx, status, tenantID, limit, offset)
}

// GetUnpaidCommissions retrieves unpaid commissions for an agent
func (s *CommissionService) GetUnpaidCommissions(
	ctx context.Context,
	agentID, tenantID sharedDomain.ID,
) ([]*domain.Commission, error) {
	return s.commissionRepo.GetUnpaidCommissions(ctx, agentID, tenantID)
}

// GetPaidCommissions retrieves paid commissions for an agent in a date range
func (s *CommissionService) GetPaidCommissions(
	ctx context.Context,
	agentID, tenantID sharedDomain.ID,
	from, to time.Time,
) ([]*domain.Commission, error) {
	return s.commissionRepo.GetPaidCommissions(ctx, agentID, tenantID, from, to)
}

// GetCommissionStats retrieves commission statistics
func (s *CommissionService) GetCommissionStats(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) (*domain.CommissionStats, error) {
	return s.commissionRepo.GetCommissionStats(ctx, tenantID, from, to)
}

// GetAgentCommissionSummary retrieves commission summary for an agent
func (s *CommissionService) GetAgentCommissionSummary(
	ctx context.Context,
	agentID, tenantID sharedDomain.ID,
	from, to time.Time,
) (*domain.AgentCommissionSummary, error) {
	return s.commissionRepo.GetAgentCommissionSummary(ctx, agentID, tenantID, from, to)
}

// ProcessDueCommissions processes commissions that are due for payment
func (s *CommissionService) ProcessDueCommissions(ctx context.Context, tenantID sharedDomain.ID) error {
	s.logger.Info("Processing due commissions", sharedDomain.Field{Key: "tenant_id", Value: tenantID})

	// Get unpaid commissions
	unpaidCommissions, _, err := s.commissionRepo.GetByStatus(ctx, domain.CommissionStatusApproved, tenantID, 1000, 0)
	if err != nil {
		return fmt.Errorf("failed to get unpaid commissions: %w", err)
	}

	dueCount := 0
	overdueCount := 0
	now := time.Now().UTC()

	for _, commission := range unpaidCommissions {
		if now.After(commission.DueDate) {
			overdueCount++
		}
		if now.Equal(commission.DueDate) || now.After(commission.DueDate.AddDate(0, 0, -7)) { // 7 days notice
			dueCount++
		}
	}

	s.logger.Info("Processed due commissions",
		sharedDomain.Field{Key: "due_count", Value: dueCount},
		sharedDomain.Field{Key: "overdue_count", Value: overdueCount},
		sharedDomain.Field{Key: "total_unpaid", Value: len(unpaidCommissions)},
	)

	return nil
}

// AutoApproveEligibleCommissions auto-approves commissions below the threshold
func (s *CommissionService) AutoApproveEligibleCommissions(ctx context.Context, tenantID sharedDomain.ID) error {
	s.logger.Info("Auto-approving eligible commissions", sharedDomain.Field{Key: "tenant_id", Value: tenantID})

	if !s.config.EnableAutoCalculation {
		s.logger.Info("Auto-approval is disabled")
		return nil
	}

	// Get calculated commissions
	calculatedCommissions, _, err := s.commissionRepo.GetByStatus(ctx, domain.CommissionStatusCalculated, tenantID, 1000, 0)
	if err != nil {
		return fmt.Errorf("failed to get calculated commissions: %w", err)
	}

	approvedCount := 0
	systemUserID := sharedDomain.ID{} // System auto-approval

	for _, commission := range calculatedCommissions {
		if commission.CommissionAmount.Amount <= s.config.AutoApproveThreshold {
			if err := s.ApproveCommission(ctx, commission.ID, systemUserID, "Auto-approved by system"); err != nil {
				s.logger.Error("Failed to auto-approve commission",
					sharedDomain.Field{Key: "commission_id", Value: commission.ID},
					sharedDomain.Field{Key: "error", Value: err.Error()},
				)
			} else {
				approvedCount++
			}
		}
	}

	s.logger.Info("Auto-approved eligible commissions",
		sharedDomain.Field{Key: "approved_count", Value: approvedCount},
		sharedDomain.Field{Key: "total_calculated", Value: len(calculatedCommissions)},
	)

	return nil
}

// Helper methods

func (s *CommissionService) validateCommissionRequest(request CreateCommissionRequest) error {
	if request.BaseAmount.Amount <= 0 {
		return sharedDomain.NewDomainError("invalid_amount", "Base amount must be greater than zero")
	}

	if request.CommissionRate < 0 || request.CommissionRate > s.config.MaxCommissionRate {
		return sharedDomain.NewDomainError("invalid_commission_rate",
			fmt.Sprintf("Commission rate must be between 0 and %.2f%%", s.config.MaxCommissionRate))
	}

	if request.DueDate != nil && request.DueDate.Before(time.Now().UTC()) {
		return sharedDomain.NewDomainError("invalid_due_date", "Due date cannot be in the past")
	}

	return nil
}

