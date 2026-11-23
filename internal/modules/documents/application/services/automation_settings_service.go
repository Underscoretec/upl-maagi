package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// AutomationSettingsService manages per-tenant document automation settings.
type AutomationSettingsService struct {
	repo   domain.AutomationSettingsRepository
	logger sharedDomain.Logger
}

// NewAutomationSettingsService creates a new automation settings service.
func NewAutomationSettingsService(repo domain.AutomationSettingsRepository, logger sharedDomain.Logger) *AutomationSettingsService {
	return &AutomationSettingsService{
		repo:   repo,
		logger: logger,
	}
}

// GetSettings returns the automation settings for a tenant (defaults if none saved).
func (s *AutomationSettingsService) GetSettings(ctx context.Context, tenantID sharedDomain.ID) (*domain.DocumentAutomationSettings, error) {
	settings, err := s.repo.GetByTenantID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get automation settings: %w", err)
	}
	return settings, nil
}

// UpdateSettings upserts the automation settings for a tenant.
func (s *AutomationSettingsService) UpdateSettings(ctx context.Context, tenantID sharedDomain.ID, updates *domain.DocumentAutomationSettings) (*domain.DocumentAutomationSettings, error) {
	// Get existing (or default) settings
	existing, err := s.repo.GetByTenantID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing settings: %w", err)
	}

	// Apply updates
	existing.AutoReceiptOnPayment = updates.AutoReceiptOnPayment
	existing.AutoSendReceiptToRenter = updates.AutoSendReceiptToRenter
	existing.AutoInvoiceOnLeaseActivation = updates.AutoInvoiceOnLeaseActivation
	existing.AutoOverdueNotice = updates.AutoOverdueNotice

	if updates.OverdueNoticeDelayDays > 0 {
		existing.OverdueNoticeDelayDays = updates.OverdueNoticeDelayDays
	}

	if updates.DefaultDocumentLanguage == "en" || updates.DefaultDocumentLanguage == "fr" {
		existing.DefaultDocumentLanguage = updates.DefaultDocumentLanguage
	}

	if updates.TemplatePreferences != nil {
		existing.TemplatePreferences = updates.TemplatePreferences
	}

	existing.TenantID = tenantID
	existing.UpdatedAt = time.Now()

	if err := s.repo.Upsert(ctx, existing); err != nil {
		return nil, fmt.Errorf("failed to update automation settings: %w", err)
	}

	s.logger.Info("Automation settings updated",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "auto_receipt_on_payment", Value: existing.AutoReceiptOnPayment},
		sharedDomain.Field{Key: "auto_invoice_on_lease_activation", Value: existing.AutoInvoiceOnLeaseActivation},
		sharedDomain.Field{Key: "auto_overdue_notice", Value: existing.AutoOverdueNotice},
	)

	return existing, nil
}
