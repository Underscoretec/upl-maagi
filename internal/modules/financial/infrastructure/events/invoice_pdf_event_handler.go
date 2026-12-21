package events

import (
	"context"
	"fmt"

	"maagi/internal/shared/documentrender"
	"maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
)

// InvoicePDFEventHandler consumes invoice.created and queues the invoice PDF
// render (documentrender.KindInvoiceNotice, rendered by
// InvoiceService.EnsureInvoicePDF in a background job). Queuing instead of
// rendering keeps the event consumer fast: the ledger posting handler of the
// same event no longer waits for a PDF.
type InvoicePDFEventHandler struct {
	queue  documentrender.Queue
	logger domain.Logger
}

// NewInvoicePDFEventHandler constructs the handler. logger may be nil.
func NewInvoicePDFEventHandler(queue documentrender.Queue, logger domain.Logger) *InvoicePDFEventHandler {
	return &InvoicePDFEventHandler{queue: queue, logger: logger}
}

// GetEventType satisfies domain.EventHandler.
func (h *InvoicePDFEventHandler) GetEventType() string { return "invoice.created" }

// GetHandlerName is used in registration logs.
func (h *InvoicePDFEventHandler) GetHandlerName() string { return "financial.InvoicePDFEventHandler" }

// Handle queues the invoice PDF render when the event requests automated
// generation. A queue error is returned so the event is delivered again.
func (h *InvoicePDFEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	data, err := h.extractPayload(event)
	if err != nil {
		return fmt.Errorf("failed to extract invoice.created payload: %w", err)
	}

	// Mirror the retired invoice module's gate: only render when the emitter
	// requested automated PDF generation.
	if !data.AutoGeneratePDF {
		return nil
	}

	if h.logger != nil {
		h.logger.Info("Queuing invoice PDF render from invoice.created event",
			domain.Field{Key: "invoice_id", Value: data.InvoiceID.String()},
			domain.Field{Key: "invoice_number", Value: data.InvoiceNumber},
			domain.Field{Key: "tenant_id", Value: data.TenantID.String()})
	}

	return h.queue.Enqueue(ctx, documentrender.Request{
		Kind: documentrender.KindInvoiceNotice, TenantID: data.TenantID, EntityID: data.InvoiceID, Label: data.InvoiceNumber,
	})
}

func (h *InvoicePDFEventHandler) extractPayload(event domain.DomainEvent) (*sharedEvents.InvoiceCreatedEvent, error) {
	return decodeInvoiceCreated(event)
}
