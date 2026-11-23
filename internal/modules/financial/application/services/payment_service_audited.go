package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	userServices "maagi/internal/modules/user/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// AuditedPaymentService wraps PaymentService to add audit logging
type AuditedPaymentService struct {
	base            *PaymentService
	activityService *userServices.UserActivityService
}

// NewAuditedPaymentService creates a new audited payment service
func NewAuditedPaymentService(
	paymentRepo domain.PaymentRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	activityService *userServices.UserActivityService,
	propertyOwner propertyOwnerResolver,
	outboxStore outbox.Writer,
) *AuditedPaymentService {
	base := NewPaymentService(paymentRepo, eventBus, logger, propertyOwner, outboxStore)
	return &AuditedPaymentService{
		base:            base,
		activityService: activityService,
	}
}

// RegisterPaymentGateway delegates to base service
func (s *AuditedPaymentService) RegisterPaymentGateway(provider string, gateway PaymentGateway) {
	s.base.RegisterPaymentGateway(provider, gateway)
}

// InitiatePayment initiates a payment with audit logging
func (s *AuditedPaymentService) InitiatePayment(ctx context.Context, request InitiatePaymentRequest, tenantID, userID sharedDomain.ID) (*PaymentResponse, error) {
	// Track the activity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"payment", "initiate", "financial"},
		Metadata: sharedDomain.JSONMap{
			"amount":         request.Amount.String(),
			"currency":       request.Amount.Currency,
			"provider":       request.Provider,
			"payment_method": string(request.PaymentMethod),
			"payment_type":   string(request.PaymentType),
			"description":    request.Description,
			"payer_email":    request.Payer.Email,
			"payer_phone":    request.Payer.Phone,
		},
	}

	// Add related entities to metadata
	if request.PropertyID != nil {
		activityCtx.Metadata["property_id"] = request.PropertyID.String()
	}
	if request.InvoiceID != nil {
		activityCtx.Metadata["invoice_id"] = request.InvoiceID.String()
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"initiate_payment",
		"payment",
		userServices.ActivityCategoryFinancial,
		userServices.ActivitySeverityInfo,
		fmt.Sprintf("Initiating payment of %s via %s", request.Amount.String(), request.Provider),
		nil,
		nil,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track payment initiation activity: %v\n", err)
	}

	// Execute the base operation
	response, err := s.base.InitiatePayment(ctx, request, tenantID, userID)
	if err != nil {
		// Mark activity as failed
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "PAYMENT_INITIATION_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		if response.Payment != nil {
			activity.SetResourceID(response.Payment.ID)
			activity.AddComplianceFlag("payment_initiated")
			// Add related entities
			if request.PropertyID != nil {
				activity.SetRelatedProperty(*request.PropertyID)
			}
			if request.InvoiceID != nil {
				activity.SetRelatedInvoice(*request.InvoiceID)
			}
		}
	}

	return response, nil
}

// RefundPayment processes a refund with audit logging
func (s *AuditedPaymentService) RefundPayment(ctx context.Context, paymentID, tenantID, userID sharedDomain.ID, amount sharedDomain.Money, reason string) (*domain.Payment, error) {
	// Get current payment for context
	payment, err := s.base.GetPayment(ctx, paymentID, tenantID)
	if err != nil {
		return nil, err
	}

	// Track the activity with high severity
	activityCtx := userServices.ActivityContext{
		Tags: []string{"payment", "refund", "financial"},
		Metadata: sharedDomain.JSONMap{
			"original_payment_id": paymentID.String(),
			"refund_amount":       amount.String(),
			"refund_currency":     amount.Currency,
			"original_amount":     payment.Amount.String(),
			"payment_method":      string(payment.PaymentMethod),
			"provider":            payment.Provider,
			"reason":              reason,
		},
	}

	fieldChanges := []userServices.FieldChange{
		{
			Field:    "status",
			OldValue: userServices.NewFieldValue(string(payment.Status)),
			NewValue: userServices.NewFieldValue("refunded"),
			Action:   "updated",
		},
		{
			Field:    "refund_amount",
			OldValue: userServices.NewFieldValue("0"),
			NewValue: userServices.NewFieldValue(amount.String()),
			Action:   "created",
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"refund_payment",
		"payment",
		userServices.ActivityCategoryFinancial,
		userServices.ActivitySeverityWarning, // Refunds are important to track
		fmt.Sprintf("Processing refund of %s for payment %s: %s", amount.String(), paymentID.String(), reason),
		&paymentID,
		fieldChanges,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track payment refund activity: %v\n", err)
	}

	// Execute the base operation
	updatedPayment, err := s.base.RefundPayment(ctx, paymentID, tenantID, userID, amount, reason)
	if err != nil {
		if activity != nil {
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "PAYMENT_REFUND_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed with compliance flags
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.SetResourceID(paymentID)
		activity.AddComplianceFlag("payment_refunded")
		activity.AddSecurityFlag("financial_reversal", "medium", "Payment was refunded")

		// Add related entities if available
		if payment.PropertyID != nil {
			activity.SetRelatedProperty(*payment.PropertyID)
		}
		if payment.InvoiceID != nil {
			activity.SetRelatedInvoice(*payment.InvoiceID)
		}
	}

	return updatedPayment, nil
}

// ProcessWebhook processes payment webhooks with audit logging
func (s *AuditedPaymentService) ProcessWebhook(ctx context.Context, provider string, payload []byte, signature string) (*WebhookEvent, error) {
	// Webhooks are unauthenticated; the base service resolves the real tenant from
	// the payload (P0-2). For the audit trail we attribute to the system user and
	// backfill the tenant from the result below.
	userID, _ := sharedDomain.ParseID(sharedDomain.SystemUserID)
	var tenantID sharedDomain.ID
	// Track the webhook processing
	activityCtx := userServices.ActivityContext{
		Tags: []string{"payment", "webhook", "financial", "integration"},
		Metadata: sharedDomain.JSONMap{
			"provider":      provider,
			"payload_size":  len(payload),
			"has_signature": len(signature) > 0,
		},
	}

	activity, err := s.activityService.TrackActivityWithDetails(
		ctx,
		userID,
		tenantID,
		"process_payment_webhook",
		"webhook",
		userServices.ActivityCategoryIntegration,
		userServices.ActivitySeverityInfo,
		fmt.Sprintf("Processing payment webhook from %s", provider),
		nil,
		nil,
		activityCtx,
	)
	if err != nil {
		fmt.Printf("Failed to track webhook processing activity: %v\n", err)
	}

	// Execute the base operation (it resolves the tenant internally).
	webhookEvent, err := s.base.ProcessWebhook(ctx, provider, payload, signature)
	if webhookEvent != nil {
		tenantID = webhookEvent.TenantID
	}
	if err != nil {
		if activity != nil {
			// Add security flag for failed webhook processing
			_ = s.activityService.AddSecurityFlag(ctx, activity.ID, tenantID, "webhook_processing_failed", "medium", "Payment webhook processing failed")
			_ = s.activityService.FailActivity(ctx, activity.ID, tenantID, err.Error(), "WEBHOOK_PROCESSING_FAILED")
		}
		return nil, err
	}

	// Mark activity as completed
	if activity != nil {
		_ = s.activityService.CompleteActivity(ctx, activity.ID, tenantID)
		activity.AddComplianceFlag("webhook_processed")

		// Add metadata about the processed event
		if webhookEvent != nil {
			activity.SetMetadata("webhook_event_type", webhookEvent.EventType)
			activity.SetMetadata("webhook_event_id", webhookEvent.EventID)
		}
	}

	return webhookEvent, nil
}

// Read-only operations without audit logging (to avoid noise)
func (s *AuditedPaymentService) GetPayment(ctx context.Context, paymentID, tenantID sharedDomain.ID) (*domain.Payment, error) {
	return s.base.GetPayment(ctx, paymentID, tenantID)
}

func (s *AuditedPaymentService) ListPayments(ctx context.Context, tenantID sharedDomain.ID, filter PaymentFilter, limit, offset int) ([]*domain.Payment, int64, error) {
	return s.base.ListPayments(ctx, tenantID, filter, limit, offset)
}

func (s *AuditedPaymentService) GetPaymentsByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return s.base.GetPaymentsByTenant(ctx, tenantID, limit, offset)
}

func (s *AuditedPaymentService) GetPaymentsByStatus(ctx context.Context, status domain.PaymentStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return s.base.GetPaymentsByStatus(ctx, status, tenantID, limit, offset)
}

func (s *AuditedPaymentService) GetPaymentStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.PaymentStats, error) {
	return s.base.GetPaymentStats(ctx, tenantID, from, to)
}

func (s *AuditedPaymentService) GetPaymentMethodAnalytics(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*PaymentMethodAnalytics, error) {
	return s.base.GetPaymentMethodAnalytics(ctx, tenantID, from, to)
}
