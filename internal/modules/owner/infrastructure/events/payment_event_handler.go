package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	realtimeHub "maagi/internal/modules/realtime/hub"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// PaymentEventHandler handles payment-related events
type PaymentEventHandler struct {
	ownerService *ownerServices.OwnerService
	eventBus     sharedDomain.EventBus
	realtimeHub  *realtimeHub.Hub
	logger       sharedDomain.Logger
	outboxStore outbox.Writer
	inboxStore   inbox.Store
}

// NewPaymentEventHandler creates a new payment event handler
func NewPaymentEventHandler(
	ownerService *ownerServices.OwnerService,
	eventBus sharedDomain.EventBus,
	realtimeHub *realtimeHub.Hub,
	logger sharedDomain.Logger,
	outboxStore outbox.Writer,
	inboxStore inbox.Store,
) *PaymentEventHandler {
	return &PaymentEventHandler{
		ownerService: ownerService,
		eventBus:     eventBus,
		realtimeHub:  realtimeHub,
		logger:       logger,
		outboxStore:  outboxStore,
		inboxStore:   inboxStore,
	}
}

// HandlePaymentBatchCreated processes payment batch created events
func (h *PaymentEventHandler) HandlePaymentBatchCreated(ctx context.Context, event ownerDomain.PaymentBatchCreatedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "PaymentEventHandler.HandlePaymentBatchCreated"

	// Marshal payload to JSON
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.TenantID.String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			h.logger.Info("Processing PaymentBatchCreatedEvent",
				sharedDomain.Field{Key: "batch_id", Value: event.BatchID.String()},
				sharedDomain.Field{Key: "schedule_type", Value: string(event.ScheduleType)},
				sharedDomain.Field{Key: "owner_count", Value: event.OwnerCount})

			// Send real-time notification
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "payment_updates",
					Data: map[string]interface{}{
						"type":          "PAYMENT_BATCH_CREATED",
						"batch_id":      event.BatchID.String(),
						"schedule_type": string(event.ScheduleType),
						"owner_count":   event.OwnerCount,
						"total_amount":  event.TotalAmount,
						"created_at":    event.OccurredAt,
					},
					TenantID:  event.TenantID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToTenant(event.TenantID, message)
			}

			// Trigger async batch processing via outbox
			processEvent := NewPaymentBatchProcessingRequestedEvent(
				event.BatchID, event.TenantID, event.RequestedBy)

			err := h.outboxStore.SaveEventCtx(ctx, processEvent)

			if err != nil {
				h.logger.Error("Failed to save batch processing request to outbox",
					sharedDomain.Field{Key: "error", Value: err},
					sharedDomain.Field{Key: "batch_id", Value: event.BatchID.String()})
				return fmt.Errorf("failed to save batch processing request: %w", err)
			}

			return nil
		},
	)
}

// HandlePaymentBatchProcessed processes batch completion events
func (h *PaymentEventHandler) HandlePaymentBatchProcessed(ctx context.Context, event ownerDomain.PaymentBatchProcessedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "PaymentEventHandler.HandlePaymentBatchProcessed"

	// Marshal payload to JSON
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.TenantID.String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			h.logger.Info("Processing PaymentBatchProcessedEvent",
				sharedDomain.Field{Key: "batch_id", Value: event.BatchID.String()},
				sharedDomain.Field{Key: "successful", Value: event.SuccessfulPayments},
				sharedDomain.Field{Key: "failed", Value: event.FailedPayments})

			// Send real-time status update
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "payment_updates",
					Data: map[string]interface{}{
						"type":                "PAYMENT_BATCH_PROCESSED",
						"batch_id":            event.BatchID.String(),
						"successful_payments": event.SuccessfulPayments,
						"failed_payments":     event.FailedPayments,
						"total_processed":     event.TotalProcessed,
						"processing_duration": event.ProcessingDuration,
						"success_rate":        float64(event.SuccessfulPayments) / float64(event.TotalProcessed) * 100,
						"completed_at":        event.OccurredAt,
					},
					TenantID:  event.TenantID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToTenant(event.TenantID, message)
			}

			// Update dashboard metrics (via another event) via outbox
			metricsEvent := NewPaymentMetricsUpdatedEvent(
				event.TenantID, event.UserID, event.SuccessfulPayments, event.FailedPayments)

			err := h.outboxStore.SaveEventCtx(ctx, metricsEvent)

			if err != nil {
				h.logger.Warn("Failed to save metrics update to outbox",
					sharedDomain.Field{Key: "error", Value: err})
			}

			return nil
		},
	)
}

// HandleCommissionCalculated processes commission calculation events
func (h *PaymentEventHandler) HandleCommissionCalculated(ctx context.Context, event ownerDomain.CommissionCalculatedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "PaymentEventHandler.HandleCommissionCalculated"

	// Marshal payload to JSON
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.TenantID.String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			h.logger.Info("Processing CommissionCalculatedEvent",
				sharedDomain.Field{Key: "owner_id", Value: event.OwnerID.String()},
				sharedDomain.Field{Key: "property_id", Value: event.PropertyID.String()},
				sharedDomain.Field{Key: "commission_amount", Value: event.CommissionAmount})

			// Store commission calculation for audit
			if err := h.storeCommissionAudit(ctx, event); err != nil {
				h.logger.Error("Failed to store commission audit",
					sharedDomain.Field{Key: "error", Value: err})
				return err
			}

			// Update owner's commission statistics
			if err := h.updateOwnerCommissionStats(ctx, event.OwnerID, event.CommissionAmount); err != nil {
				h.logger.Warn("Failed to update commission stats",
					sharedDomain.Field{Key: "error", Value: err})
			}

			return nil
		},
	)
}

// HandleStatementGenerated processes statement generation events
func (h *PaymentEventHandler) HandleStatementGenerated(ctx context.Context, event ownerDomain.StatementGeneratedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "PaymentEventHandler.HandleStatementGenerated"

	// Marshal payload to JSON
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.TenantID.String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			h.logger.Info("Processing StatementGeneratedEvent",
				sharedDomain.Field{Key: "statement_id", Value: event.StatementID.String()},
				sharedDomain.Field{Key: "owner_id", Value: event.OwnerID.String()})

			// Send notification to owner via outbox
			notificationEvent := NewOwnerNotificationEvent(
				event.OwnerID, event.TenantID, event.UserID,
				"statement_generated",
				fmt.Sprintf("Your statement %s is ready", event.StatementNumber),
				map[string]interface{}{
					"statement_id":     event.StatementID.String(),
					"statement_number": event.StatementNumber,
					"total_amount":     event.TotalAmount,
					"document_path":    event.DocumentPath,
				})

			err := h.outboxStore.SaveEventCtx(ctx, notificationEvent)

			if err != nil {
				h.logger.Warn("Failed to save statement notification to outbox",
					sharedDomain.Field{Key: "error", Value: err})
			}

			// Real-time update
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "owner_updates",
					Data: map[string]interface{}{
						"type":             "STATEMENT_GENERATED",
						"statement_id":     event.StatementID.String(),
						"owner_id":         event.OwnerID.String(),
						"statement_number": event.StatementNumber,
						"total_amount":     event.TotalAmount,
						"generated_at":     event.OccurredAt,
					},
					TenantID:  event.TenantID,
					UserID:    event.OwnerID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToUser(event.TenantID, event.OwnerID, message)
			}

			return nil
		},
	)
}

// HandleTransferOrderCreated processes transfer order creation events
func (h *PaymentEventHandler) HandleTransferOrderCreated(ctx context.Context, event ownerDomain.TransferOrderCreatedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "PaymentEventHandler.HandleTransferOrderCreated"

	// Marshal payload to JSON
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.TenantID.String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			h.logger.Info("Processing TransferOrderCreatedEvent",
				sharedDomain.Field{Key: "transfer_id", Value: event.TransferOrderID.String()},
				sharedDomain.Field{Key: "batch_id", Value: event.BatchID.String()})

			// Send approval request via outbox
			approvalEvent := NewTransferApprovalRequestedEvent(
				event.TransferOrderID, event.BatchID, event.TenantID, event.UserID, event.TransferAmount)

			err := h.outboxStore.SaveEventCtx(ctx, approvalEvent)

			if err != nil {
				h.logger.Error("Failed to save transfer approval request to outbox",
					sharedDomain.Field{Key: "error", Value: err})
				return err
			}

			// Real-time notification for finance team
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "transfer_updates",
					Data: map[string]interface{}{
						"type":              "TRANSFER_ORDER_CREATED",
						"transfer_id":       event.TransferOrderID.String(),
						"batch_id":          event.BatchID.String(),
						"amount":            event.TransferAmount,
						"transfer_date":     event.TransferDate,
						"requires_approval": true,
					},
					TenantID:  event.TenantID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToTenant(event.TenantID, message)
			}

			return nil
		},
	)
}

// Helper methods

func (h *PaymentEventHandler) storeCommissionAudit(ctx context.Context, event ownerDomain.CommissionCalculatedEvent) error {
	// Implementation would store commission calculation details for audit
	// This could be in a separate audit table or event store
	log.Printf("Commission audit: Owner %s, Property %s, Commission %v, Rate %.2f%%",
		event.OwnerID.String(),
		event.PropertyID.String(),
		event.CommissionAmount,
		event.CommissionRate*100)
	return nil
}

func (h *PaymentEventHandler) updateOwnerCommissionStats(ctx context.Context, ownerID sharedDomain.ID, amount sharedDomain.Money) error {
	// Implementation would update owner's total commission statistics
	log.Printf("Updated commission stats for owner %s: +%v", ownerID.String(), amount)
	return nil
}

// GetEventType implementations for EventHandler interface

func (h *PaymentEventHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	switch e := event.(type) {
	case ownerDomain.PaymentBatchCreatedEvent:
		return h.HandlePaymentBatchCreated(ctx, e)
	case ownerDomain.PaymentBatchProcessedEvent:
		return h.HandlePaymentBatchProcessed(ctx, e)
	case ownerDomain.CommissionCalculatedEvent:
		return h.HandleCommissionCalculated(ctx, e)
	case ownerDomain.StatementGeneratedEvent:
		return h.HandleStatementGenerated(ctx, e)
	case ownerDomain.TransferOrderCreatedEvent:
		return h.HandleTransferOrderCreated(ctx, e)
	default:
		return fmt.Errorf("unhandled event type: %s", event.GetEventType())
	}
}

func (h *PaymentEventHandler) GetEventType() string {
	return "owner.payment.*"
}

// Additional events that the handler expects but we haven't defined yet

type PaymentBatchProcessingRequestedEvent struct {
	sharedDomain.BaseDomainEvent
	BatchID sharedDomain.ID `json:"batch_id"`
}

func NewPaymentBatchProcessingRequestedEvent(batchID, tenantID, userID sharedDomain.ID) PaymentBatchProcessingRequestedEvent {
	return PaymentBatchProcessingRequestedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent("owner.payment.batch_processing_requested", batchID, "payment_batch", userID, tenantID),
		BatchID:         batchID,
	}
}

type PaymentMetricsUpdatedEvent struct {
	sharedDomain.BaseDomainEvent
	SuccessfulPayments int `json:"successful_payments"`
	FailedPayments     int `json:"failed_payments"`
}

func NewPaymentMetricsUpdatedEvent(tenantID, userID sharedDomain.ID, successful, failed int) PaymentMetricsUpdatedEvent {
	return PaymentMetricsUpdatedEvent{
		BaseDomainEvent:    sharedDomain.NewBaseDomainEvent("owner.payment.metrics_updated", tenantID, "tenant", userID, tenantID),
		SuccessfulPayments: successful,
		FailedPayments:     failed,
	}
}

type OwnerNotificationEvent struct {
	sharedDomain.BaseDomainEvent
	NotificationType string                 `json:"notification_type"`
	Message          string                 `json:"message"`
	Data             map[string]interface{} `json:"data"`
}

func NewOwnerNotificationEvent(ownerID, tenantID, userID sharedDomain.ID, notificationType, message string, data map[string]interface{}) OwnerNotificationEvent {
	return OwnerNotificationEvent{
		BaseDomainEvent:  sharedDomain.NewBaseDomainEvent("owner.notification.send", ownerID, "owner", userID, tenantID),
		NotificationType: notificationType,
		Message:          message,
		Data:             data,
	}
}

type TransferApprovalRequestedEvent struct {
	sharedDomain.BaseDomainEvent
	TransferOrderID sharedDomain.ID    `json:"transfer_order_id"`
	BatchID         sharedDomain.ID    `json:"batch_id"`
	Amount          sharedDomain.Money `json:"amount"`
}

func NewTransferApprovalRequestedEvent(transferID, batchID, tenantID, userID sharedDomain.ID, amount sharedDomain.Money) TransferApprovalRequestedEvent {
	return TransferApprovalRequestedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent("owner.payment.transfer_approval_requested", transferID, "transfer_order", userID, tenantID),
		TransferOrderID: transferID,
		BatchID:         batchID,
		Amount:          amount,
	}
}
