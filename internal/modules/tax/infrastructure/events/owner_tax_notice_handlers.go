package events

import (
	"context"
	"encoding/json"
	"fmt"

	taxServices "maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// owner_tax_notice_handlers.go — tell the owner about their property tax (property tax redesign P0.4d, R7): when the
// agency pays from the reserve (tax.payment.recorded) and when a receipt is verified (tax.receipt.verified). Delivery
// goes through the inbox (ProcessIdempotent keyed on (event_id, handler_name)), so a redelivered event sends nothing
// twice; the service's own log (one row per owner, subject and channel) makes the message go out once even though a
// payment of several tax files raises one event per file.

// OwnerTaxPaymentNotifier is the slice of OwnerTaxNoticeService the payment handler needs.
type OwnerTaxPaymentNotifier interface {
	NotifyPayment(ctx context.Context, p taxServices.TaxPaymentSent) error
}

// OwnerTaxReceiptNotifier is the slice of OwnerTaxNoticeService the receipt handler needs.
type OwnerTaxReceiptNotifier interface {
	NotifyReceipt(ctx context.Context, v taxServices.TaxReceiptVerified) error
}

// OwnerTaxPaymentNoticeHandler sends the payment notice for tax.payment.recorded.
type OwnerTaxPaymentNoticeHandler struct {
	notifier   OwnerTaxPaymentNotifier
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewOwnerTaxPaymentNoticeHandler builds the handler.
func NewOwnerTaxPaymentNoticeHandler(notifier OwnerTaxPaymentNotifier, logger domain.Logger, inboxStore inbox.Store) *OwnerTaxPaymentNoticeHandler {
	return &OwnerTaxPaymentNoticeHandler{notifier: notifier, logger: logger, inboxStore: inboxStore}
}

// GetEventType is the event this handler subscribes to.
func (h *OwnerTaxPaymentNoticeHandler) GetEventType() string {
	return taxDomain.EventTypeTaxPaymentRecorded
}

// GetHandlerName identifies the handler for inbox idempotency bookkeeping.
func (h *OwnerTaxPaymentNoticeHandler) GetHandlerName() string {
	return "tax.OwnerTaxPaymentNoticeHandler"
}

// Handle sends the notice, once per event.
func (h *OwnerTaxPaymentNoticeHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	raw, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}
	return h.inboxStore.ProcessIdempotent(ctx, event.GetTenantID().String(), event.GetEventID().String(),
		h.GetHandlerName(), event.GetEventType(), raw,
		func(ctx context.Context) error {
			sent, err := taxPaymentSentFromEvent(event, raw)
			if err != nil {
				return err
			}
			// A payment by the owner sends nothing.
			if sent.Source != "payment_center" {
				return nil
			}
			// The bus delivers without a request: the reads that follow (agency, owner, templates, tax files) run as
			// the agency's app user.
			ctx = database.ContextWithUserRole(database.ContextWithTenant(ctx, sent.TenantID.String()), database.RoleAppUser)
			return h.notifier.NotifyPayment(ctx, sent)
		})
}

// taxPaymentSentFromEvent reads the payload of tax.payment.recorded (see domain.NewTaxPaymentRecordedEvent).
func taxPaymentSentFromEvent(event domain.DomainEvent, raw []byte) (taxServices.TaxPaymentSent, error) {
	var p struct {
		Source         string `json:"source"`
		OwnerID        string `json:"owner_id"`
		DisbursementID string `json:"disbursement_id"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return taxServices.TaxPaymentSent{}, fmt.Errorf("tax.payment.recorded payload: %w", err)
	}
	out := taxServices.TaxPaymentSent{TenantID: event.GetTenantID(), Source: p.Source}
	if p.Source != "payment_center" {
		return out, nil
	}
	owner, err := domain.ParseID(p.OwnerID)
	if err != nil {
		return taxServices.TaxPaymentSent{}, fmt.Errorf("tax.payment.recorded owner_id: %w", err)
	}
	disbursement, err := domain.ParseID(p.DisbursementID)
	if err != nil {
		return taxServices.TaxPaymentSent{}, fmt.Errorf("tax.payment.recorded disbursement_id: %w", err)
	}
	out.OwnerID, out.DisbursementID = owner, disbursement
	return out, nil
}

// OwnerTaxReceiptNoticeHandler sends the receipt notice for tax.receipt.verified.
type OwnerTaxReceiptNoticeHandler struct {
	notifier   OwnerTaxReceiptNotifier
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewOwnerTaxReceiptNoticeHandler builds the handler.
func NewOwnerTaxReceiptNoticeHandler(notifier OwnerTaxReceiptNotifier, logger domain.Logger, inboxStore inbox.Store) *OwnerTaxReceiptNoticeHandler {
	return &OwnerTaxReceiptNoticeHandler{notifier: notifier, logger: logger, inboxStore: inboxStore}
}

// GetEventType is the event this handler subscribes to.
func (h *OwnerTaxReceiptNoticeHandler) GetEventType() string {
	return taxDomain.EventTypeReceiptVerified
}

// GetHandlerName identifies the handler for inbox idempotency bookkeeping.
func (h *OwnerTaxReceiptNoticeHandler) GetHandlerName() string {
	return "tax.OwnerTaxReceiptNoticeHandler"
}

// Handle sends the notice, once per event.
func (h *OwnerTaxReceiptNoticeHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	raw, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}
	return h.inboxStore.ProcessIdempotent(ctx, event.GetTenantID().String(), event.GetEventID().String(),
		h.GetHandlerName(), event.GetEventType(), raw,
		func(ctx context.Context) error {
			verified, err := taxReceiptVerifiedFromEvent(event, raw)
			if err != nil {
				return err
			}
			ctx = database.ContextWithUserRole(database.ContextWithTenant(ctx, verified.TenantID.String()), database.RoleAppUser)
			return h.notifier.NotifyReceipt(ctx, verified)
		})
}

// taxReceiptVerifiedFromEvent reads the payload of tax.receipt.verified (see domain.NewReceiptVerifiedEvent).
func taxReceiptVerifiedFromEvent(event domain.DomainEvent, raw []byte) (taxServices.TaxReceiptVerified, error) {
	var p struct {
		ReceiptID string   `json:"receipt_id"`
		OwnerIDs  []string `json:"owner_ids"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return taxServices.TaxReceiptVerified{}, fmt.Errorf("tax.receipt.verified payload: %w", err)
	}
	receipt, err := domain.ParseID(p.ReceiptID)
	if err != nil {
		return taxServices.TaxReceiptVerified{}, fmt.Errorf("tax.receipt.verified receipt_id: %w", err)
	}
	out := taxServices.TaxReceiptVerified{TenantID: event.GetTenantID(), ReceiptID: receipt}
	for _, raw := range p.OwnerIDs {
		id, err := domain.ParseID(raw)
		if err != nil {
			return taxServices.TaxReceiptVerified{}, fmt.Errorf("tax.receipt.verified owner_ids: %w", err)
		}
		out.OwnerIDs = append(out.OwnerIDs, id)
	}
	return out, nil
}

// RegisterOwnerTaxNoticeHandlers subscribes both handlers to the event bus.
func RegisterOwnerTaxNoticeHandlers(eventBus domain.EventBus, payment OwnerTaxPaymentNotifier, receipt OwnerTaxReceiptNotifier, logger domain.Logger, inboxStore inbox.Store) error {
	paymentHandler := NewOwnerTaxPaymentNoticeHandler(payment, logger, inboxStore)
	if err := eventBus.Subscribe(paymentHandler.GetEventType(), paymentHandler); err != nil {
		return fmt.Errorf("failed to subscribe the owner tax payment notice handler: %w", err)
	}
	receiptHandler := NewOwnerTaxReceiptNoticeHandler(receipt, logger, inboxStore)
	if err := eventBus.Subscribe(receiptHandler.GetEventType(), receiptHandler); err != nil {
		return fmt.Errorf("failed to subscribe the owner tax receipt notice handler: %w", err)
	}
	if logger != nil {
		logger.Info("Owner tax notice handlers registered",
			domain.Field{Key: "event_types", Value: []string{paymentHandler.GetEventType(), receiptHandler.GetEventType()}})
	}
	return nil
}
