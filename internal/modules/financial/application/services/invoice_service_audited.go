package services

import (
	"context"
	"fmt"
	"time"

	documentsServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/financial/domain"
	userServices "maagi/internal/modules/user/application/services"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// AuditedInvoiceService wraps InvoiceService to add audit logging
type AuditedInvoiceService struct {
	base            *InvoiceService
	activityService *userServices.UserActivityService
}

// NewAuditedInvoiceService creates a new audited invoice service
func NewAuditedInvoiceService(
	invoiceRepo domain.InvoiceRepository,
	documentService *documentsServices.DocumentGenerationService, // NEW: Documents Module
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	activityService *userServices.UserActivityService,
	outboxStore outbox.Writer,
) *AuditedInvoiceService {
	base := NewInvoiceService(invoiceRepo, documentService, eventBus, logger, outboxStore)
	return &AuditedInvoiceService{
		base:            base,
		activityService: activityService,
	}
}

// SetNumberer forwards the tenant-configurable numberer to the wrapped base, so
// invoices created through the audited (HTTP) path get scheme numbers too — not
// just the recurring-generation path. Without this the audited base kept the
// domain.NewInvoice placeholder number.
func (s *AuditedInvoiceService) SetNumberer(n *InvoiceNumberer) {
	s.base.SetNumberer(n)
}

// SetInvoiceChargeReverser forwards the cancelled-invoice ledger release to the wrapped base.
func (s *AuditedInvoiceService) SetInvoiceChargeReverser(r InvoiceChargeReverser) {
	s.base.SetInvoiceChargeReverser(r)
}

// SetInvoiceSettler forwards the payment-recording service used by MarkInvoicePaid.
func (s *AuditedInvoiceService) SetInvoiceSettler(settler InvoiceSettler) {
	s.base.SetInvoiceSettler(settler)
}

// SetRenderQueue forwards the render job queue to the wrapped base (a user's
// first PDF of an invoice renders as a job).
func (s *AuditedInvoiceService) SetRenderQueue(q documentrender.InteractiveQueue, wait time.Duration) {
	s.base.SetRenderQueue(q, wait)
}

// SetRentNoticeNumberer forwards the rent notice numbering to the wrapped base.
func (s *AuditedInvoiceService) SetRentNoticeNumberer(n RentNoticeNumberer) {
	s.base.SetRentNoticeNumberer(n)
}

// WithSQLCPilot forwards the sqlc-on-pgx invoice write path to the wrapped base,
// so the audited (HTTP) create path uses the pgx write path as well.
func (s *AuditedInvoiceService) WithSQLCPilot(tx persistence.TxManager, writer InvoicePgxWriter) *AuditedInvoiceService {
	s.base.WithSQLCPilot(tx, writer)
	return s
}

// CreateInvoice creates an invoice with audit logging
func (s *AuditedInvoiceService) CreateInvoice(ctx context.Context, request CreateInvoiceRequest, tenantID, createdBy sharedDomain.ID) (*domain.Invoice, error) {
	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"invoice", "create", "financial"},
		Metadata: sharedDomain.JSONMap{
			"client_id": request.ClientID.String(),
			"title":     request.Title,
			"currency":  request.Currency,
		},
	}

	// Add property relationship if available
	if request.PropertyID != nil {
		activityCtx.Metadata["property_id"] = request.PropertyID.String()
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		createdBy,
		tenantID,
		"create_invoice",
		"invoice",
		userServices.ActivityCategoryFinancial,
		userServices.ActivitySeverityInfo,
		fmt.Sprintf("Creating invoice for %s - title: %s", request.ClientID.String(), request.Title),
		nil,
		nil,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track invoice creation activity: %v\n", err)
	}

	// Execute the base operation
	invoice, err := s.base.CreateInvoice(ctx, request, tenantID, createdBy)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "INVOICE_CREATE_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		if invoice != nil {
			activity.SetResourceID(invoice.ID)
			activity.SetRelatedInvoice(invoice.ID)
			activity.AddComplianceFlag("invoice_created")

			// Add property relationship if available
			if request.PropertyID != nil {
				activity.SetRelatedProperty(*request.PropertyID)
			}
		}
	}

	return invoice, nil
}

// UpdateInvoiceStatus updates invoice status with audit logging
func (s *AuditedInvoiceService) UpdateInvoiceStatus(ctx context.Context, invoiceID sharedDomain.ID, status domain.InvoiceStatus, notes string, tenantID, userID sharedDomain.ID) (*domain.Invoice, error) {
	// Get current invoice for tracking changes
	currentInvoice, err := s.base.GetInvoice(ctx, invoiceID, tenantID)
	if err != nil {
		return nil, err
	}

	fieldChanges := []userServices.FieldChange{
		{
			Field:    "status",
			OldValue: userServices.NewFieldValue(string(currentInvoice.Status)),
			NewValue: userServices.NewFieldValue(string(status)),
			Action:   "updated",
		},
	}

	// Determine severity based on status change
	severity := userServices.ActivitySeverityInfo
	if status == domain.InvoiceStatusCancelled {
		severity = userServices.ActivitySeverityWarning
	}

	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"invoice", "status_change", "financial"},
		Metadata: sharedDomain.JSONMap{
			"invoice_id":     invoiceID.String(),
			"old_status":     string(currentInvoice.Status),
			"new_status":     string(status),
			"notes":          notes,
			"invoice_amount": currentInvoice.TotalAmount.String(),
			"client_id":      currentInvoice.ClientID.String(),
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"update_invoice_status",
		"invoice",
		userServices.ActivityCategoryFinancial,
		severity,
		fmt.Sprintf("Changed invoice %s status from %s to %s: %s",
			invoiceID.String(),
			currentInvoice.Status,
			status,
			notes),
		&invoiceID,
		fieldChanges,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track invoice status update activity: %v\n", err)
	}

	// Execute the base operation
	updatedInvoice, err := s.base.UpdateInvoiceStatus(ctx, invoiceID, status, notes, tenantID, userID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "INVOICE_STATUS_UPDATE_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed with appropriate compliance flags
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetResourceID(invoiceID)
		activity.SetRelatedInvoice(invoiceID)

		// Add compliance flags based on status
		switch status {
		case domain.InvoiceStatusPaid:
			activity.AddComplianceFlag("invoice_paid")
		case domain.InvoiceStatusCancelled:
			activity.AddComplianceFlag("invoice_cancelled")
			activity.AddSecurityFlag("financial_cancellation", "medium", "Invoice was cancelled")
		}

		// Add property relationship if available
		if currentInvoice.PropertyID != nil {
			activity.SetRelatedProperty(*currentInvoice.PropertyID)
		}
	}

	return updatedInvoice, nil
}

// SendInvoice sends an invoice with audit logging
func (s *AuditedInvoiceService) SendInvoice(ctx context.Context, invoiceID sharedDomain.ID, recipientEmail string, message string, sendCopy bool, tenantID, userID sharedDomain.ID) (*domain.Invoice, error) {
	// Get invoice for context
	invoice, err := s.base.GetInvoice(ctx, invoiceID, tenantID)
	if err != nil {
		return nil, err
	}

	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"invoice", "send", "communication", "financial"},
		Metadata: sharedDomain.JSONMap{
			"invoice_id":     invoiceID.String(),
			"recipient":      recipientEmail,
			"message":        message,
			"send_copy":      sendCopy,
			"invoice_amount": invoice.TotalAmount.String(),
			"client_id":      invoice.ClientID.String(),
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"send_invoice",
		"invoice",
		userServices.ActivityCategoryFinancial,
		userServices.ActivitySeverityInfo,
		fmt.Sprintf("Sending invoice %s to %s", invoiceID.String(), recipientEmail),
		&invoiceID,
		nil,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track invoice send activity: %v\n", err)
	}

	// Execute the base operation
	updatedInvoice, err := s.base.SendInvoice(ctx, invoiceID, recipientEmail, message, sendCopy, tenantID, userID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "INVOICE_SEND_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetResourceID(invoiceID)
		activity.SetRelatedInvoice(invoiceID)
		activity.AddComplianceFlag("invoice_sent")

		// Add property relationship if available
		if invoice.PropertyID != nil {
			activity.SetRelatedProperty(*invoice.PropertyID)
		}
	}

	return updatedInvoice, nil
}

// MarkInvoicePaid marks an invoice as paid with audit logging
func (s *AuditedInvoiceService) MarkInvoicePaid(ctx context.Context, invoiceID sharedDomain.ID, paymentMethod string, paymentReference string, paymentDate time.Time, notes string, metadata sharedDomain.JSONMap, tenantID, userID sharedDomain.ID) (*domain.Invoice, error) {
	// Get invoice for context
	invoice, err := s.base.GetInvoice(ctx, invoiceID, tenantID)
	if err != nil {
		return nil, err
	}

	fieldChanges := []userServices.FieldChange{
		{
			Field:    "status",
			OldValue: userServices.NewFieldValue(string(invoice.Status)),
			NewValue: userServices.NewFieldValue(string(domain.InvoiceStatusPaid)),
			Action:   "updated",
		},
		{
			Field:    "payment_method",
			OldValue: userServices.NewFieldValue(""),
			NewValue: userServices.NewFieldValue(paymentMethod),
			Action:   "updated",
		},
	}

	// Track the activity with high importance
	activityCtx := userServices.ActivityContext{
		Tags: []string{"invoice", "payment", "financial"},
		Metadata: sharedDomain.JSONMap{
			"invoice_id":        invoiceID.String(),
			"payment_method":    paymentMethod,
			"payment_reference": paymentReference,
			"payment_date":      paymentDate.Format("2006-01-02"),
			"invoice_amount":    invoice.TotalAmount.String(),
			"client_id":         invoice.ClientID.String(),
			"notes":             notes,
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"mark_invoice_paid",
		"invoice",
		userServices.ActivityCategoryFinancial,
		userServices.ActivitySeverityInfo,
		fmt.Sprintf("Marked invoice %s as paid via %s", invoiceID.String(), paymentMethod),
		&invoiceID,
		fieldChanges,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track invoice payment activity: %v\n", err)
	}

	// Execute the base operation
	updatedInvoice, err := s.base.MarkInvoicePaid(ctx, invoiceID, paymentMethod, paymentReference, paymentDate, notes, metadata, tenantID, userID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "INVOICE_PAYMENT_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed with compliance flags
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetResourceID(invoiceID)
		activity.SetRelatedInvoice(invoiceID)
		activity.AddComplianceFlag("invoice_paid")
		activity.AddComplianceFlag("payment_received")

		// Add property relationship if available
		if invoice.PropertyID != nil {
			activity.SetRelatedProperty(*invoice.PropertyID)
		}
	}

	return updatedInvoice, nil
}

// CancelInvoice cancels an invoice with audit logging
func (s *AuditedInvoiceService) CancelInvoice(ctx context.Context, invoiceID sharedDomain.ID, tenantID, userID sharedDomain.ID) (*domain.Invoice, error) {
	// Get invoice for context
	invoice, err := s.base.GetInvoice(ctx, invoiceID, tenantID)
	if err != nil {
		return nil, err
	}

	fieldChanges := []userServices.FieldChange{
		{
			Field:    "status",
			OldValue: userServices.NewFieldValue(string(invoice.Status)),
			NewValue: userServices.NewFieldValue(string(domain.InvoiceStatusCancelled)),
			Action:   "updated",
		},
	}

	// Track the activity with warning severity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"invoice", "cancel", "financial"},
		Metadata: sharedDomain.JSONMap{
			"invoice_id":     invoiceID.String(),
			"invoice_amount": invoice.TotalAmount.String(),
			"client_id":      invoice.ClientID.String(),
			"old_status":     string(invoice.Status),
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"cancel_invoice",
		"invoice",
		userServices.ActivityCategoryFinancial,
		userServices.ActivitySeverityWarning,
		fmt.Sprintf("Cancelled invoice %s", invoiceID.String()),
		&invoiceID,
		fieldChanges,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track invoice cancellation activity: %v\n", err)
	}

	// Execute the base operation
	updatedInvoice, err := s.base.CancelInvoice(ctx, invoiceID, tenantID, userID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "INVOICE_CANCELLATION_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed with compliance and security flags
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetResourceID(invoiceID)
		activity.SetRelatedInvoice(invoiceID)
		activity.AddComplianceFlag("invoice_cancelled")
		activity.AddSecurityFlag("financial_cancellation", "medium", "Invoice was cancelled")

		// Add property relationship if available
		if invoice.PropertyID != nil {
			activity.SetRelatedProperty(*invoice.PropertyID)
		}
	}

	return updatedInvoice, nil
}

// ProcessOverdueInvoices processes overdue invoices with audit logging
func (s *AuditedInvoiceService) ProcessOverdueInvoices(ctx context.Context, tenantID, userID sharedDomain.ID) (*ProcessOverdueResult, error) {
	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"invoice", "overdue", "batch_processing", "financial"},
		Metadata: sharedDomain.JSONMap{
			"process_type": "overdue_invoices",
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"process_overdue_invoices",
		"invoice",
		userServices.ActivityCategoryFinancial,
		userServices.ActivitySeverityWarning,
		"Processing overdue invoices",
		nil,
		nil,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track overdue invoice processing activity: %v\n", err)
	}

	// Execute the base operation
	result, err := s.base.ProcessOverdueInvoices(ctx, tenantID, userID)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "OVERDUE_PROCESSING_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed with results
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.AddComplianceFlag("overdue_invoices_processed")
		if result != nil {
			activity.SetMetadata("processed_count", result.ProcessedCount)
			activity.SetMetadata("notifications_sent", result.NotificationsSent)
			activity.SetMetadata("error_count", len(result.Errors))
		}
	}

	return result, nil
}

// Read-only operations without audit logging (to avoid noise)
func (s *AuditedInvoiceService) GetInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	return s.base.GetInvoice(ctx, invoiceID, tenantID)
}

// PreviewInvoiceHTML renders an HTML preview of a persisted invoice (read-only;
// no audit entry — nothing is mutated).
func (s *AuditedInvoiceService) PreviewInvoiceHTML(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (string, error) {
	return s.base.PreviewInvoiceHTML(ctx, invoiceID, tenantID)
}

// PreviewInvoiceDraftHTML renders an HTML preview from a draft request without
// persisting anything (the proforma primitive; no audit entry).
func (s *AuditedInvoiceService) PreviewInvoiceDraftHTML(ctx context.Context, request CreateInvoiceRequest, tenantID, createdBy sharedDomain.ID) (string, error) {
	return s.base.PreviewInvoiceDraftHTML(ctx, request, tenantID, createdBy)
}

// EnsureInvoicePDF forwards to the base service (idempotent avis PDF generation).
// No audit entry — rendering a document is a side effect, not a state change.
func (s *AuditedInvoiceService) EnsureInvoicePDF(ctx context.Context, invoiceID, tenantID sharedDomain.ID) error {
	return s.base.EnsureInvoicePDF(ctx, invoiceID, tenantID)
}

// RegenerateInvoicePDF forwards to the base service (renders the rent notice
// PDF again; true while the render is still under way).
func (s *AuditedInvoiceService) RegenerateInvoicePDF(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (bool, error) {
	return s.base.RegenerateInvoicePDF(ctx, invoiceID, tenantID)
}

func (s *AuditedInvoiceService) ListInvoices(ctx context.Context, tenantID sharedDomain.ID, filter InvoiceFilter, limit, offset int) ([]*domain.Invoice, int64, error) {
	return s.base.ListInvoices(ctx, tenantID, filter, limit, offset)
}

func (s *AuditedInvoiceService) GetInvoicesByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return s.base.GetInvoicesByClient(ctx, clientID, tenantID, limit, offset)
}

func (s *AuditedInvoiceService) GetInvoicesByRenter(ctx context.Context, renterID sharedDomain.ID, filter InvoiceFilter, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return s.base.GetInvoicesByRenter(ctx, renterID, filter, tenantID, limit, offset)
}

func (s *AuditedInvoiceService) GetInvoicesByStatus(ctx context.Context, status domain.InvoiceStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return s.base.GetInvoicesByStatus(ctx, status, tenantID, limit, offset)
}

func (s *AuditedInvoiceService) GetOverdueInvoices(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return s.base.GetOverdueInvoices(ctx, tenantID, limit, offset)
}

func (s *AuditedInvoiceService) GetInvoiceStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.InvoiceStats, error) {
	return s.base.GetInvoiceStats(ctx, tenantID, from, to)
}
