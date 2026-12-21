package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// disbursement_paid_notice_handler.go — tells the owner their payout was paid
// (disbursement.paid) with the agency's payout notice, by email, SMS and
// WhatsApp. Delivery goes through the inbox (ProcessIdempotent keyed on
// (event_id, handler_name)), so a redelivered event sends nothing twice.

// PayoutNotifier is the slice of PayoutNoticeService this handler needs.
type PayoutNotifier interface {
	Notify(ctx context.Context, p financialServices.PaidDisbursement) error
}

// DisbursementPaidNoticeHandler sends the payout notice for a paid disbursement.
type DisbursementPaidNoticeHandler struct {
	notifier   PayoutNotifier
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewDisbursementPaidNoticeHandler builds the handler.
func NewDisbursementPaidNoticeHandler(notifier PayoutNotifier, logger domain.Logger, inboxStore inbox.Store) *DisbursementPaidNoticeHandler {
	return &DisbursementPaidNoticeHandler{notifier: notifier, logger: logger, inboxStore: inboxStore}
}

// GetEventType is the event this handler subscribes to.
func (h *DisbursementPaidNoticeHandler) GetEventType() string { return "disbursement.paid" }

// GetHandlerName identifies the handler for inbox idempotency bookkeeping.
func (h *DisbursementPaidNoticeHandler) GetHandlerName() string {
	return "financial.DisbursementPaidNoticeHandler"
}

// Handle sends the notice, once per event.
func (h *DisbursementPaidNoticeHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	raw, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}
	return h.inboxStore.ProcessIdempotent(ctx, event.GetTenantID().String(), event.GetEventID().String(),
		h.GetHandlerName(), event.GetEventType(), raw,
		func(ctx context.Context) error {
			paid, err := paidDisbursementFromEvent(event, raw)
			if err != nil {
				return err
			}
			// The bus delivers without a request: the reads that follow (agency, owner,
			// templates, owner messages) run as the agency's app user.
			ctx = database.ContextWithUserRole(database.ContextWithTenant(ctx, paid.TenantID.String()), database.RoleAppUser)
			return h.notifier.Notify(ctx, paid)
		})
}

// paidDisbursementFromEvent reads the event's payload (see domain.NewDisbursementPaidEvent).
// On the bus the whole event is serialized, so amount is the Money object; the
// in-process payload map carries it as minor units with a separate currency.
func paidDisbursementFromEvent(event domain.DomainEvent, raw []byte) (financialServices.PaidDisbursement, error) {
	var p struct {
		PayeeType string          `json:"payee_type"`
		PayeeID   string          `json:"payee_id"`
		Amount    json.RawMessage `json:"amount"`
		Currency  string          `json:"currency"`
		Method    string          `json:"method"`
		Reference string          `json:"reference"`
		PaidAt    string          `json:"paid_at"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return financialServices.PaidDisbursement{}, fmt.Errorf("disbursement.paid payload: %w", err)
	}
	var amount int64
	if err := json.Unmarshal(p.Amount, &amount); err != nil {
		var money struct {
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
		}
		if err := json.Unmarshal(p.Amount, &money); err != nil {
			return financialServices.PaidDisbursement{}, fmt.Errorf("disbursement.paid amount: %w", err)
		}
		amount = money.Amount
		if p.Currency == "" {
			p.Currency = money.Currency
		}
	}
	payee, err := domain.ParseID(p.PayeeID)
	if err != nil {
		return financialServices.PaidDisbursement{}, fmt.Errorf("disbursement.paid payee_id: %w", err)
	}
	paidAt, _ := time.Parse(time.RFC3339Nano, p.PaidAt)
	return financialServices.PaidDisbursement{
		TenantID: event.GetTenantID(), DisbursementID: event.GetAggregateID(), ActorID: event.GetUserID(),
		PayeeType: p.PayeeType, PayeeID: payee, Amount: amount, Currency: p.Currency,
		Method: p.Method, Reference: p.Reference, PaidAt: paidAt,
	}, nil
}

// RegisterDisbursementPaidNoticeHandler subscribes the handler to disbursement.paid.
func RegisterDisbursementPaidNoticeHandler(eventBus domain.EventBus, notifier PayoutNotifier, logger domain.Logger, inboxStore inbox.Store) error {
	handler := NewDisbursementPaidNoticeHandler(notifier, logger, inboxStore)
	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe disbursement paid notice handler: %w", err)
	}
	if logger != nil {
		logger.Info("Disbursement paid notice handler registered", domain.Field{Key: "event_type", Value: handler.GetEventType()})
	}
	return nil
}
