package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// TaxReminderService handles tax payment reminder operations. DB access is
// delegated to the reader (infrastructure), keeping this service free of a
// persistence driver; the outbox store publishes events via its ctx-based entry
// point.
type TaxReminderService struct {
	reader      *repositories.TaxReminderReader
	outboxStore *outbox.OutboxStore
	logger      sharedDomain.Logger
}

// NewTaxReminderService creates a new TaxReminderService
func NewTaxReminderService(
	reader *repositories.TaxReminderReader,
	outboxStore *outbox.OutboxStore,
	logger sharedDomain.Logger,
) *TaxReminderService {
	return &TaxReminderService{
		reader:      reader,
		outboxStore: outboxStore,
		logger:      logger,
	}
}

// ReminderProcessingResult represents the result of processing reminders
type ReminderProcessingResult struct {
	TenantsProcessed    int `json:"tenants_processed"`
	InstallmentsChecked int `json:"installments_checked"`
	RemindersSent       int `json:"reminders_sent"`
	Errors              int `json:"errors"`
}

// EscalationProcessingResult represents the result of processing escalations
type EscalationProcessingResult struct {
	TenantsProcessed     int `json:"tenants_processed"`
	InstallmentsChecked  int `json:"installments_checked"`
	EscalationsTriggered int `json:"escalations_triggered"`
	Errors               int `json:"errors"`
}

// ProcessUpcomingPaymentReminders finds installments due in N days and publishes reminder events
func (s *TaxReminderService) ProcessUpcomingPaymentReminders(
	ctx context.Context,
	daysBeforeDue int,
	reminderType domain.ReminderType,
) (*ReminderProcessingResult, error) {
	result := &ReminderProcessingResult{}

	// Calculate target due date
	targetDate := time.Now().AddDate(0, 0, daysBeforeDue)
	startOfDay := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.AddDate(0, 0, 1)

	s.logger.Info("Processing upcoming payment reminders",
		sharedDomain.Field{Key: "days_before", Value: daysBeforeDue},
		sharedDomain.Field{Key: "target_date", Value: startOfDay.Format("2006-01-02")})

	// Find all installments with due date in the target range that are not fully paid
	// Join with tax_accounts to get tenant and owner info
	installments, err := s.reader.FindInstallmentsDueInRange(ctx, startOfDay, endOfDay,
		[]string{string(domain.InstallmentStatusPending), string(domain.InstallmentStatusPartial)})
	if err != nil {
		return nil, fmt.Errorf("failed to find installments: %w", err)
	}

	result.InstallmentsChecked = len(installments)
	s.logger.Info("Found installments for reminders",
		sharedDomain.Field{Key: "count", Value: len(installments)})

	// Process each installment
	tenantSet := make(map[string]bool)
	for _, installment := range installments {
		// Skip if already fully paid
		if installment.PaidAmount.Amount >= installment.Amount.Amount {
			continue
		}

		// Track unique tenants
		tenantSet[installment.TenantID.String()] = true

		// Create and publish reminder event
		event := domain.NewTaxPaymentReminderEvent(
			installment.TaxAccountID,
			installment.ID,
			installment.OwnerID,
			installment.TenantID,
			"", // Owner name - would need to join with owner table
			"", // Owner email - would need to join with user table
			installment.TaxYear,
			installment.InstallmentNumber,
			installment.DueDate,
			installment.Amount,
			installment.PaidAmount,
			reminderType,
			daysBeforeDue,
		)

		// Publish via outbox for reliability
		if s.outboxStore != nil {
			if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
				s.logger.Error("Failed to store reminder event in outbox",
					sharedDomain.Field{Key: "installment_id", Value: installment.ID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
				result.Errors++
				continue
			}
		}

		result.RemindersSent++
		s.logger.Debug("Published tax payment reminder",
			sharedDomain.Field{Key: "installment_id", Value: installment.ID.String()},
			sharedDomain.Field{Key: "reminder_type", Value: string(reminderType)},
			sharedDomain.Field{Key: "amount_due", Value: installment.Amount.Amount - installment.PaidAmount.Amount})
	}

	result.TenantsProcessed = len(tenantSet)

	s.logger.Info("Completed processing upcoming payment reminders",
		sharedDomain.Field{Key: "reminders_sent", Value: result.RemindersSent},
		sharedDomain.Field{Key: "tenants_processed", Value: result.TenantsProcessed},
		sharedDomain.Field{Key: "errors", Value: result.Errors})

	return result, nil
}

// ProcessOverduePaymentReminders finds overdue installments and publishes reminder events
func (s *TaxReminderService) ProcessOverduePaymentReminders(ctx context.Context) (*ReminderProcessingResult, error) {
	result := &ReminderProcessingResult{}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	s.logger.Info("Processing overdue payment reminders",
		sharedDomain.Field{Key: "as_of_date", Value: today.Format("2006-01-02")})

	// Find all overdue installments that are not fully paid
	// Join with tax_accounts to get tenant and owner info
	installments, err := s.reader.FindOverdueInstallments(ctx, today, []string{
		string(domain.InstallmentStatusPending),
		string(domain.InstallmentStatusPartial),
		string(domain.InstallmentStatusOverdue),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find overdue installments: %w", err)
	}

	result.InstallmentsChecked = len(installments)
	s.logger.Info("Found overdue installments",
		sharedDomain.Field{Key: "count", Value: len(installments)})

	// Process each installment
	tenantSet := make(map[string]bool)
	for _, installment := range installments {
		// Skip if already fully paid
		if installment.PaidAmount.Amount >= installment.Amount.Amount {
			continue
		}

		tenantSet[installment.TenantID.String()] = true

		// Calculate days overdue
		daysOverdue := int(today.Sub(installment.DueDate).Hours() / 24)

		// Create and publish overdue reminder event
		event := domain.NewTaxPaymentReminderEvent(
			installment.TaxAccountID,
			installment.ID,
			installment.OwnerID,
			installment.TenantID,
			"", // Owner name
			"", // Owner email
			installment.TaxYear,
			installment.InstallmentNumber,
			installment.DueDate,
			installment.Amount,
			installment.PaidAmount,
			domain.ReminderTypeOverdue,
			-daysOverdue, // Negative to indicate overdue
		)

		// Update status to overdue if not already
		if installment.Status != domain.InstallmentStatusOverdue {
			installmentCopy := installment.TaxInstallment
			installmentCopy.Status = domain.InstallmentStatusOverdue
			if err := s.reader.UpdateInstallment(ctx, &installmentCopy); err != nil {
				s.logger.Warn("Failed to update installment status to overdue",
					sharedDomain.Field{Key: "installment_id", Value: installment.ID.String()})
			}
		}

		// Publish via outbox
		if s.outboxStore != nil {
			if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
				result.Errors++
				continue
			}
		}

		result.RemindersSent++
	}

	result.TenantsProcessed = len(tenantSet)

	s.logger.Info("Completed processing overdue payment reminders",
		sharedDomain.Field{Key: "reminders_sent", Value: result.RemindersSent},
		sharedDomain.Field{Key: "tenants_processed", Value: result.TenantsProcessed})

	return result, nil
}

// ProcessEscalations handles escalation for severely overdue payments
func (s *TaxReminderService) ProcessEscalations(
	ctx context.Context,
	minDaysOverdue int,
	escalationLevel int,
) (*EscalationProcessingResult, error) {
	result := &EscalationProcessingResult{}

	now := time.Now()
	cutoffDate := now.AddDate(0, 0, -minDaysOverdue)
	cutoffDay := time.Date(cutoffDate.Year(), cutoffDate.Month(), cutoffDate.Day(), 0, 0, 0, 0, time.UTC)

	s.logger.Info("Processing payment escalations",
		sharedDomain.Field{Key: "min_days_overdue", Value: minDaysOverdue},
		sharedDomain.Field{Key: "escalation_level", Value: escalationLevel},
		sharedDomain.Field{Key: "cutoff_date", Value: cutoffDay.Format("2006-01-02")})

	// Find installments overdue by at least minDaysOverdue
	// Join with tax_accounts to get tenant and owner info
	installments, err := s.reader.FindEscalationInstallments(ctx, cutoffDay)
	if err != nil {
		return nil, fmt.Errorf("failed to find overdue installments for escalation: %w", err)
	}

	result.InstallmentsChecked = len(installments)

	tenantSet := make(map[string]bool)
	for _, installment := range installments {
		// Skip if already fully paid
		if installment.PaidAmount.Amount >= installment.Amount.Amount {
			continue
		}

		tenantSet[installment.TenantID.String()] = true

		// Calculate days overdue and penalty
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		daysOverdue := int(today.Sub(installment.DueDate).Hours() / 24)
		overdueAmount := sharedDomain.Money{
			Amount:   installment.Amount.Amount - installment.PaidAmount.Amount,
			Currency: installment.Amount.Currency,
		}
		penaltyAmount := installment.PenaltyAmount

		// Create escalation event
		event := domain.NewTaxPaymentOverdueEscalationEvent(
			installment.TaxAccountID,
			installment.ID,
			installment.OwnerID,
			installment.TenantID,
			"", // Owner name
			installment.TaxYear,
			installment.InstallmentNumber,
			installment.DueDate,
			daysOverdue,
			overdueAmount,
			penaltyAmount,
			escalationLevel,
			0, // Previous reminders count - would need to track
		)

		// Publish via outbox
		if s.outboxStore != nil {
			if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
				result.Errors++
				continue
			}
		}

		result.EscalationsTriggered++
		s.logger.Info("Triggered payment escalation",
			sharedDomain.Field{Key: "installment_id", Value: installment.ID.String()},
			sharedDomain.Field{Key: "days_overdue", Value: daysOverdue},
			sharedDomain.Field{Key: "escalation_level", Value: escalationLevel})
	}

	result.TenantsProcessed = len(tenantSet)

	s.logger.Info("Completed processing payment escalations",
		sharedDomain.Field{Key: "escalations_triggered", Value: result.EscalationsTriggered},
		sharedDomain.Field{Key: "tenants_processed", Value: result.TenantsProcessed})

	return result, nil
}

// GetUpcomingPaymentsDue returns installments due within the specified days
func (s *TaxReminderService) GetUpcomingPaymentsDue(ctx context.Context, daysAhead int, tenantID sharedDomain.ID) ([]*domain.TaxInstallment, error) {
	now := time.Now()
	startDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 0, daysAhead+1)

	installments, err := s.reader.UpcomingPaymentsDue(ctx, startDate, endDate, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find upcoming payments: %w", err)
	}

	return installments, nil
}

// GetOverduePayments returns all overdue installments for a tenant
func (s *TaxReminderService) GetOverduePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.TaxInstallment, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	installments, err := s.reader.OverduePayments(ctx, today, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find overdue payments: %w", err)
	}

	return installments, nil
}
