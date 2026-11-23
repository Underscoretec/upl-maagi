package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	realtimeHub "maagi/internal/modules/realtime/hub"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// FinancialEventHandler handles owner financial events
type FinancialEventHandler struct {
	statementService   *ownerServices.OwnerStatementService
	payoutService      *ownerServices.OwnerPayoutService
	integrationService *ownerServices.FinancialIntegrationService
	eventBus           sharedDomain.EventBus
	realtimeHub        *realtimeHub.Hub
	logger             sharedDomain.Logger
	outboxStore outbox.Writer
	inboxStore         inbox.Store
}

// NewFinancialEventHandler creates a new financial event handler
func NewFinancialEventHandler(
	statementService *ownerServices.OwnerStatementService,
	payoutService *ownerServices.OwnerPayoutService,
	integrationService *ownerServices.FinancialIntegrationService,
	eventBus sharedDomain.EventBus,
	realtimeHub *realtimeHub.Hub,
	logger sharedDomain.Logger,
	outboxStore outbox.Writer,
	inboxStore inbox.Store,
) *FinancialEventHandler {
	return &FinancialEventHandler{
		statementService:   statementService,
		payoutService:      payoutService,
		integrationService: integrationService,
		eventBus:           eventBus,
		realtimeHub:        realtimeHub,
		logger:             logger,
		outboxStore:        outboxStore,
		inboxStore:         inboxStore,
	}
}

// ========== Statement Event Handlers ==========

// HandleStatementIssued processes statement issued events
func (h *FinancialEventHandler) HandleStatementIssued(ctx context.Context, event ownerDomain.OwnerStatementIssuedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "FinancialEventHandler.HandleStatementIssued"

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
			h.logger.Info("Processing OwnerStatementIssuedEvent",
				sharedDomain.Field{Key: "statement_id", Value: event.StatementID.String()},
				sharedDomain.Field{Key: "owner_id", Value: event.OwnerID.String()},
				sharedDomain.Field{Key: "statement_number", Value: event.StatementNumber})

			// Send real-time notification to owner
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "statement_updates",
					Data: map[string]interface{}{
						"type":             "STATEMENT_ISSUED",
						"statement_id":     event.StatementID.String(),
						"statement_number": event.StatementNumber,
						"statement_type":   string(event.StatementType),
						"gross_income":     event.GrossIncome,
						"total_expenses":   event.TotalExpenses,
						"commission":       event.Commission,
						"net_amount":       event.NetAmount,
						"amount_due":       event.AmountDue,
						"issued_date":      event.IssuedDate,
						"due_date":         event.DueDate,
					},
					TenantID:  event.TenantID,
					UserID:    event.OwnerID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToUser(event.TenantID, event.OwnerID, message)
			}

			// Trigger notification to owner email via outbox
			notificationEvent := NewOwnerNotificationEvent(
				event.OwnerID, event.TenantID, event.UserID,
				"statement_issued",
				fmt.Sprintf("Statement %s has been issued. Amount due: %s", event.StatementNumber, event.AmountDue.String()),
				map[string]interface{}{
					"statement_id":     event.StatementID.String(),
					"statement_number": event.StatementNumber,
					"amount_due":       event.AmountDue,
					"due_date":         event.DueDate,
				})

			// Save notification event to outbox (event handlers should handle errors gracefully)
			err := h.outboxStore.SaveEventCtx(ctx, notificationEvent)

			if err != nil {
				h.logger.Warn("Failed to save statement issued notification to outbox",
					sharedDomain.Field{Key: "error", Value: err})
			}

			return nil
		},
	)
}

// HandleStatementSent processes statement sent events
func (h *FinancialEventHandler) HandleStatementSent(ctx context.Context, event ownerDomain.OwnerStatementSentEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "FinancialEventHandler.HandleStatementSent"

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
			h.logger.Info("Processing OwnerStatementSentEvent",
				sharedDomain.Field{Key: "statement_id", Value: event.StatementID.String()},
				sharedDomain.Field{Key: "recipient_email", Value: event.RecipientEmail},
				sharedDomain.Field{Key: "delivery_method", Value: event.DeliveryMethod})

			// Update statement delivery tracking
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "statement_updates",
					Data: map[string]interface{}{
						"type":             "STATEMENT_SENT",
						"statement_id":     event.StatementID.String(),
						"statement_number": event.StatementNumber,
						"recipient_email":  event.RecipientEmail,
						"delivery_method":  event.DeliveryMethod,
						"sent_date":        event.SentDate,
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

// HandleStatementPaid processes statement paid events
func (h *FinancialEventHandler) HandleStatementPaid(ctx context.Context, event ownerDomain.OwnerStatementPaidEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "FinancialEventHandler.HandleStatementPaid"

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
			h.logger.Info("Processing OwnerStatementPaidEvent",
				sharedDomain.Field{Key: "statement_id", Value: event.StatementID.String()},
				sharedDomain.Field{Key: "payment_id", Value: event.PaymentID.String()},
				sharedDomain.Field{Key: "amount_paid", Value: event.AmountPaid})

			// Update owner balance
			// Note: Balance update should be handled by the financial service itself
			// This handler focuses on notifications and cross-module coordination

			// Send real-time notification
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "payment_updates",
					Data: map[string]interface{}{
						"type":              "STATEMENT_PAID",
						"statement_id":      event.StatementID.String(),
						"statement_number":  event.StatementNumber,
						"payment_id":        event.PaymentID.String(),
						"payment_method":    event.PaymentMethod,
						"payment_reference": event.PaymentReference,
						"amount_paid":       event.AmountPaid,
						"paid_date":         event.PaidDate,
					},
					TenantID:  event.TenantID,
					UserID:    event.OwnerID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToUser(event.TenantID, event.OwnerID, message)
			}

			// Notify owner of successful payment via outbox
			notificationEvent := NewOwnerNotificationEvent(
				event.OwnerID, event.TenantID, event.UserID,
				"statement_paid",
				fmt.Sprintf("Payment received for statement %s: %s", event.StatementNumber, event.AmountPaid.String()),
				map[string]interface{}{
					"statement_id":      event.StatementID.String(),
					"payment_id":        event.PaymentID.String(),
					"amount_paid":       event.AmountPaid,
					"payment_reference": event.PaymentReference,
				})

			err := h.outboxStore.SaveEventCtx(ctx, notificationEvent)

			if err != nil {
				h.logger.Warn("Failed to save payment confirmation notification to outbox",
					sharedDomain.Field{Key: "error", Value: err})
			}

			return nil
		},
	)
}

// ========== Payment Wave Event Handlers ==========

// HandlePaymentWaveScheduled processes payment wave scheduled events
func (h *FinancialEventHandler) HandlePaymentWaveScheduled(ctx context.Context, event ownerDomain.PaymentWaveScheduledEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "FinancialEventHandler.HandlePaymentWaveScheduled"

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
			h.logger.Info("Processing PaymentWaveScheduledEvent",
				sharedDomain.Field{Key: "wave_number", Value: event.WaveNumber},
				sharedDomain.Field{Key: "month", Value: event.Month},
				sharedDomain.Field{Key: "year", Value: event.Year},
				sharedDomain.Field{Key: "total_owners", Value: event.TotalOwners},
				sharedDomain.Field{Key: "total_amount", Value: event.TotalAmount})

			// Send real-time notification to finance team
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "payment_wave_updates",
					Data: map[string]interface{}{
						"type":         "PAYMENT_WAVE_SCHEDULED",
						"wave_number":  event.WaveNumber,
						"month":        event.Month,
						"year":         event.Year,
						"payment_date": event.PaymentDate,
						"total_owners": event.TotalOwners,
						"total_amount": event.TotalAmount,
						"scheduled_by": event.ScheduledBy.String(),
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

// HandlePaymentWaveProcessed processes payment wave processed events
func (h *FinancialEventHandler) HandlePaymentWaveProcessed(ctx context.Context, event ownerDomain.PaymentWaveProcessedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "FinancialEventHandler.HandlePaymentWaveProcessed"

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
			h.logger.Info("Processing PaymentWaveProcessedEvent",
				sharedDomain.Field{Key: "wave_number", Value: event.WaveNumber},
				sharedDomain.Field{Key: "successful_payouts", Value: event.SuccessfulPayouts},
				sharedDomain.Field{Key: "failed_payouts", Value: event.FailedPayouts},
				sharedDomain.Field{Key: "total_amount", Value: event.TotalAmount})

			// Calculate success rate
			successRate := float64(0)
			if event.TotalOwners > 0 {
				successRate = float64(event.SuccessfulPayouts) / float64(event.TotalOwners) * 100
			}

			// Send real-time notification
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "payment_wave_updates",
					Data: map[string]interface{}{
						"type":               "PAYMENT_WAVE_PROCESSED",
						"wave_number":        event.WaveNumber,
						"month":              event.Month,
						"year":               event.Year,
						"total_owners":       event.TotalOwners,
						"successful_payouts": event.SuccessfulPayouts,
						"failed_payouts":     event.FailedPayouts,
						"success_rate":       successRate,
						"total_amount":       event.TotalAmount,
						"processed_at":       event.ProcessedAt,
					},
					TenantID:  event.TenantID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToTenant(event.TenantID, message)
			}

			// If there were failures, trigger alert via outbox
			if event.FailedPayouts > 0 {
				alertEvent := NewPaymentWaveFailureAlertEvent(
					event.TenantID, event.ProcessedBy,
					event.WaveNumber, event.Month, event.Year,
					event.FailedPayouts, event.TotalOwners)

				err := h.outboxStore.SaveEventCtx(ctx, alertEvent)

				if err != nil {
					h.logger.Warn("Failed to save payment wave failure alert to outbox",
						sharedDomain.Field{Key: "error", Value: err})
				}
			}

			return nil
		},
	)
}

// ========== Financial Entry Event Handlers ==========

// HandleRentalIncomeRecorded processes rental income recorded events
func (h *FinancialEventHandler) HandleRentalIncomeRecorded(ctx context.Context, event ownerDomain.RentalIncomeRecordedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "FinancialEventHandler.HandleRentalIncomeRecorded"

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
			h.logger.Info("Processing RentalIncomeRecordedEvent",
				sharedDomain.Field{Key: "income_id", Value: event.IncomeID.String()},
				sharedDomain.Field{Key: "owner_id", Value: event.OwnerID.String()},
				sharedDomain.Field{Key: "property_id", Value: event.PropertyID.String()},
				sharedDomain.Field{Key: "rent_amount", Value: event.RentAmount})

			// Update owner balance - save balance update event to outbox
			balanceEvent := ownerDomain.NewOwnerBalanceUpdatedEvent(
				event.OwnerID, event.TenantID, event.UserID,
				0, // Previous balance - would be fetched from service
				float64(event.RentAmount.Amount-event.CommissionAmount.Amount), // New balance after commission
				"Rental income recorded")

			err := h.outboxStore.SaveEventCtx(ctx, balanceEvent)

			if err != nil {
				h.logger.Warn("Failed to save balance update event to outbox",
					sharedDomain.Field{Key: "error", Value: err})
			}

			// Send real-time notification to owner
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "financial_updates",
					Data: map[string]interface{}{
						"type":              "RENTAL_INCOME_RECORDED",
						"income_id":         event.IncomeID.String(),
						"statement_id":      event.StatementID.String(),
						"property_id":       event.PropertyID.String(),
						"rent_amount":       event.RentAmount,
						"commission_amount": event.CommissionAmount,
						"commission_rate":   event.CommissionRate,
						"payment_reference": event.PaymentReference,
						"recorded_at":       event.RecordedAt,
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

// HandleExpenseRecorded processes expense recorded events
func (h *FinancialEventHandler) HandleExpenseRecorded(ctx context.Context, event ownerDomain.ExpenseRecordedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "FinancialEventHandler.HandleExpenseRecorded"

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
			h.logger.Info("Processing ExpenseRecordedEvent",
				sharedDomain.Field{Key: "expense_id", Value: event.ExpenseID.String()},
				sharedDomain.Field{Key: "owner_id", Value: event.OwnerID.String()},
				sharedDomain.Field{Key: "expense_type", Value: string(event.ExpenseType)},
				sharedDomain.Field{Key: "amount", Value: event.Amount})

			// If expense requires approval, send notification to approvers via outbox
			if event.RequiresApproval {
				approvalEvent := NewExpenseApprovalRequestedEvent(
					event.ExpenseID, event.StatementID, event.OwnerID,
					event.TenantID, event.UserID,
					event.ExpenseType, event.Amount, event.Description)

				err := h.outboxStore.SaveEventCtx(ctx, approvalEvent)

				if err != nil {
					h.logger.Error("Failed to save expense approval request to outbox",
						sharedDomain.Field{Key: "error", Value: err})
					return err
				}
			}

			// Send real-time notification
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "financial_updates",
					Data: map[string]interface{}{
						"type":              "EXPENSE_RECORDED",
						"expense_id":        event.ExpenseID.String(),
						"statement_id":      event.StatementID.String(),
						"expense_type":      string(event.ExpenseType),
						"amount":            event.Amount,
						"description":       event.Description,
						"requires_approval": event.RequiresApproval,
						"recorded_at":       event.RecordedAt,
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

// HandleExpenseApproved processes expense approved events
func (h *FinancialEventHandler) HandleExpenseApproved(ctx context.Context, event ownerDomain.ExpenseApprovedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "FinancialEventHandler.HandleExpenseApproved"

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
			h.logger.Info("Processing ExpenseApprovedEvent",
				sharedDomain.Field{Key: "expense_id", Value: event.ExpenseID.String()},
				sharedDomain.Field{Key: "statement_id", Value: event.StatementID.String()},
				sharedDomain.Field{Key: "approved_by", Value: event.ApprovedBy.String()})

			// Call FinancialIntegrationService to handle expense approval
			// Note: We don't call the integration service here as it would be redundant
			// The expense is already approved and applied to the statement
			// This handler focuses on notifications and cross-module coordination

			// Update owner balance and notify - save both events to outbox
			balanceEvent := ownerDomain.NewOwnerBalanceUpdatedEvent(
				event.OwnerID, event.TenantID, event.ApprovedBy,
				0,                             // Previous balance - would be fetched from service
				float64(-event.Amount.Amount), // Deduct expense from balance
				"Expense approved and applied")

			notificationEvent := NewOwnerNotificationEvent(
				event.OwnerID, event.TenantID, event.ApprovedBy,
				"expense_approved",
				fmt.Sprintf("Expense of %s has been approved and applied to your statement", event.Amount.String()),
				map[string]interface{}{
					"expense_id":   event.ExpenseID.String(),
					"statement_id": event.StatementID.String(),
					"amount":       event.Amount,
					"approved_by":  event.ApprovedBy.String(),
				})

			// Persist both notification events to the outbox (best-effort, driver-agnostic).
			if err := h.outboxStore.SaveEventCtx(ctx, balanceEvent); err != nil {
				h.logger.Warn("Failed to save expense approval balance event to outbox",
					sharedDomain.Field{Key: "error", Value: err})
			}
			if err := h.outboxStore.SaveEventCtx(ctx, notificationEvent); err != nil {
				h.logger.Warn("Failed to save expense approval notification event to outbox",
					sharedDomain.Field{Key: "error", Value: err})
			}

			// Send real-time notification
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "financial_updates",
					Data: map[string]interface{}{
						"type":         "EXPENSE_APPROVED",
						"expense_id":   event.ExpenseID.String(),
						"statement_id": event.StatementID.String(),
						"amount":       event.Amount,
						"approved_by":  event.ApprovedBy.String(),
						"approved_at":  event.ApprovedAt,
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

// HandleAdjustmentRecorded processes adjustment recorded events
func (h *FinancialEventHandler) HandleAdjustmentRecorded(ctx context.Context, event ownerDomain.AdjustmentRecordedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "FinancialEventHandler.HandleAdjustmentRecorded"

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
			h.logger.Info("Processing AdjustmentRecordedEvent",
				sharedDomain.Field{Key: "adjustment_id", Value: event.AdjustmentID.String()},
				sharedDomain.Field{Key: "owner_id", Value: event.OwnerID.String()},
				sharedDomain.Field{Key: "adjustment_type", Value: string(event.AdjustmentType)},
				sharedDomain.Field{Key: "amount", Value: event.Amount},
				sharedDomain.Field{Key: "is_credit", Value: event.IsCredit})

			// Send real-time notification
			if h.realtimeHub != nil {
				adjustmentAction := "debit"
				if event.IsCredit {
					adjustmentAction = "credit"
				}

				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "financial_updates",
					Data: map[string]interface{}{
						"type":            "ADJUSTMENT_RECORDED",
						"adjustment_id":   event.AdjustmentID.String(),
						"statement_id":    event.StatementID.String(),
						"adjustment_type": string(event.AdjustmentType),
						"amount":          event.Amount,
						"is_credit":       event.IsCredit,
						"action":          adjustmentAction,
						"description":     event.Description,
						"reason":          event.Reason,
						"recorded_at":     event.RecordedAt,
					},
					TenantID:  event.TenantID,
					UserID:    event.OwnerID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToUser(event.TenantID, event.OwnerID, message)
			}

			// Notify owner
			adjustmentDirection := "added to"
			if !event.IsCredit {
				adjustmentDirection = "deducted from"
			}

			notificationEvent := NewOwnerNotificationEvent(
				event.OwnerID, event.TenantID, event.UserID,
				"adjustment_recorded",
				fmt.Sprintf("Adjustment of %s %s your account: %s", event.Amount.String(), adjustmentDirection, event.Reason),
				map[string]interface{}{
					"adjustment_id":   event.AdjustmentID.String(),
					"statement_id":    event.StatementID.String(),
					"adjustment_type": string(event.AdjustmentType),
					"amount":          event.Amount,
					"is_credit":       event.IsCredit,
					"reason":          event.Reason,
				})

			// Save notification to outbox
			err := h.outboxStore.SaveEventCtx(ctx, notificationEvent)

			if err != nil {
				h.logger.Warn("Failed to save adjustment notification to outbox",
					sharedDomain.Field{Key: "error", Value: err})
			}

			return nil
		},
	)
}

// ========== Balance Event Handlers ==========

// HandleBalanceUpdated processes balance updated events
func (h *FinancialEventHandler) HandleBalanceUpdated(ctx context.Context, event ownerDomain.OwnerBalanceUpdatedEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "FinancialEventHandler.HandleBalanceUpdated"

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
			h.logger.Info("Processing OwnerBalanceUpdatedEvent",
				sharedDomain.Field{Key: "owner_id", Value: event.OwnerID.String()},
				sharedDomain.Field{Key: "previous_balance", Value: event.PreviousBalance},
				sharedDomain.Field{Key: "new_balance", Value: event.NewBalance},
				sharedDomain.Field{Key: "balance_change", Value: event.BalanceChange})

			// Send real-time notification
			if h.realtimeHub != nil {
				message := &realtimeHub.Message{
					ID:    sharedDomain.NewID().String(),
					Type:  realtimeHub.MessageTypeEvent,
					Topic: "balance_updates",
					Data: map[string]interface{}{
						"type":             "BALANCE_UPDATED",
						"owner_id":         event.OwnerID.String(),
						"previous_balance": event.PreviousBalance,
						"new_balance":      event.NewBalance,
						"balance_change":   event.BalanceChange,
						"reason":           event.Reason,
						"updated_at":       event.UpdatedAt,
					},
					TenantID:  event.TenantID,
					UserID:    event.OwnerID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToUser(event.TenantID, event.OwnerID, message)
			}

			// Check if balance goes below minimum threshold
			// This would trigger a MinimumBalanceAlertEvent if needed
			// Implementation depends on business rules

			return nil
		},
	)
}

// ========== EventHandler Interface Implementation ==========

// Handle routes events to specific handlers
func (h *FinancialEventHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	switch e := event.(type) {
	case ownerDomain.OwnerStatementIssuedEvent:
		return h.HandleStatementIssued(ctx, e)
	case ownerDomain.OwnerStatementSentEvent:
		return h.HandleStatementSent(ctx, e)
	case ownerDomain.OwnerStatementPaidEvent:
		return h.HandleStatementPaid(ctx, e)
	case ownerDomain.PaymentWaveScheduledEvent:
		return h.HandlePaymentWaveScheduled(ctx, e)
	case ownerDomain.PaymentWaveProcessedEvent:
		return h.HandlePaymentWaveProcessed(ctx, e)
	case ownerDomain.RentalIncomeRecordedEvent:
		return h.HandleRentalIncomeRecorded(ctx, e)
	case ownerDomain.ExpenseRecordedEvent:
		return h.HandleExpenseRecorded(ctx, e)
	case ownerDomain.ExpenseApprovedEvent:
		return h.HandleExpenseApproved(ctx, e)
	case ownerDomain.AdjustmentRecordedEvent:
		return h.HandleAdjustmentRecorded(ctx, e)
	case ownerDomain.OwnerBalanceUpdatedEvent:
		return h.HandleBalanceUpdated(ctx, e)
	default:
		return fmt.Errorf("unhandled event type: %s", event.GetEventType())
	}
}

// GetEventType returns the event type pattern this handler supports
func (h *FinancialEventHandler) GetEventType() string {
	return "owner.financial.*"
}

// ========== Helper Event Types ==========

// ExpenseApprovalRequestedEvent requests approval for an expense
type ExpenseApprovalRequestedEvent struct {
	sharedDomain.BaseDomainEvent
	ExpenseID   sharedDomain.ID              `json:"expense_id"`
	StatementID sharedDomain.ID              `json:"statement_id"`
	OwnerID     sharedDomain.ID              `json:"owner_id"`
	ExpenseType ownerDomain.OwnerExpenseType `json:"expense_type"`
	Amount      sharedDomain.Money           `json:"amount"`
	Description string                       `json:"description"`
}

func NewExpenseApprovalRequestedEvent(
	expenseID, statementID, ownerID, tenantID, userID sharedDomain.ID,
	expenseType ownerDomain.OwnerExpenseType,
	amount sharedDomain.Money,
	description string,
) ExpenseApprovalRequestedEvent {
	return ExpenseApprovalRequestedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent("owner.financial.expense_approval_requested", expenseID, "owner_expense", userID, tenantID),
		ExpenseID:       expenseID,
		StatementID:     statementID,
		OwnerID:         ownerID,
		ExpenseType:     expenseType,
		Amount:          amount,
		Description:     description,
	}
}

// PaymentWaveFailureAlertEvent alerts about payment wave failures
type PaymentWaveFailureAlertEvent struct {
	sharedDomain.BaseDomainEvent
	WaveNumber    int `json:"wave_number"`
	Month         int `json:"month"`
	Year          int `json:"year"`
	FailedPayouts int `json:"failed_payouts"`
	TotalOwners   int `json:"total_owners"`
}

func NewPaymentWaveFailureAlertEvent(
	tenantID, userID sharedDomain.ID,
	waveNumber, month, year, failedPayouts, totalOwners int,
) PaymentWaveFailureAlertEvent {
	return PaymentWaveFailureAlertEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent("owner.financial.payment_wave_failure_alert", sharedDomain.NewID(), "payment_wave", userID, tenantID),
		WaveNumber:      waveNumber,
		Month:           month,
		Year:            year,
		FailedPayouts:   failedPayouts,
		TotalOwners:     totalOwners,
	}
}
