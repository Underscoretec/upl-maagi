package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// DocumentAutomationSettings controls per-tenant automatic document generation
// triggered by rental domain events (payment received, lease activated, payment overdue).
// All toggles default to false (safety-first: no unexpected documents generated).
type DocumentAutomationSettings struct {
	ID                           domain.ID `json:"id"`
	TenantID                     domain.ID `json:"tenant_id"`
	AutoReceiptOnPayment         bool      `json:"auto_receipt_on_payment"`
	AutoSendReceiptToRenter      bool      `json:"auto_send_receipt_to_renter"`
	AutoInvoiceOnLeaseActivation bool      `json:"auto_invoice_on_lease_activation"`
	AutoOverdueNotice            bool      `json:"auto_overdue_notice"`
	OverdueNoticeDelayDays       int       `json:"overdue_notice_delay_days"`
	DefaultDocumentLanguage      string            `json:"default_document_language"`
	TemplatePreferences          map[string]string `json:"template_preferences,omitempty"` // document_type → "auto" or template UUID
	CreatedAt                    time.Time `json:"created_at"`
	UpdatedAt                    time.Time `json:"updated_at"`
}

// DefaultAutomationSettings returns settings with sensible defaults.
// Receipt generation on payment is enabled by default (standard accounting behavior).
func DefaultAutomationSettings(tenantID domain.ID) *DocumentAutomationSettings {
	now := time.Now()
	return &DocumentAutomationSettings{
		ID:                           domain.NewID(),
		TenantID:                     tenantID,
		AutoReceiptOnPayment:         true,
		AutoSendReceiptToRenter:      false,
		AutoInvoiceOnLeaseActivation: false,
		AutoOverdueNotice:            false,
		OverdueNoticeDelayDays:       3,
		DefaultDocumentLanguage:      "fr",
		TemplatePreferences:          make(map[string]string),
		CreatedAt:                    now,
		UpdatedAt:                    now,
	}
}

// AutomationSettingsRepository defines persistence operations for automation settings.
type AutomationSettingsRepository interface {
	GetByTenantID(ctx context.Context, tenantID domain.ID) (*DocumentAutomationSettings, error)
	Upsert(ctx context.Context, settings *DocumentAutomationSettings) error
}
