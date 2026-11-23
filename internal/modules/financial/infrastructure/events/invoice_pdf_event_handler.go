package events

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
)

// InvoicePDFRenderer is the narrow port the handler uses to render an invoice's
// PDF idempotently. Implemented by the financial InvoiceService
// (EnsureInvoicePDF), which renders via the Documents module in the tenant's
// country civil format.
type InvoicePDFRenderer interface {
	EnsureInvoicePDF(ctx context.Context, invoiceID, tenantID domain.ID) error
}

// InvoicePDFEventHandler consumes invoice.created and renders the invoice PDF
// through the financial → Documents path (customizations-aware). It replaces the
// retired invoice module's PDF subscriber; the invoice.created event itself is
// unchanged — the consumer is transitioned, not the event removed.
type InvoicePDFEventHandler struct {
	renderer InvoicePDFRenderer
	logger   domain.Logger
}

// NewInvoicePDFEventHandler constructs the handler. logger may be nil.
func NewInvoicePDFEventHandler(renderer InvoicePDFRenderer, logger domain.Logger) *InvoicePDFEventHandler {
	return &InvoicePDFEventHandler{renderer: renderer, logger: logger}
}

// GetEventType satisfies domain.EventHandler.
func (h *InvoicePDFEventHandler) GetEventType() string { return "invoice.created" }

// GetHandlerName is used in registration logs.
func (h *InvoicePDFEventHandler) GetHandlerName() string { return "financial.InvoicePDFEventHandler" }

// Handle renders the invoice PDF when the event requests automated generation.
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
		h.logger.Info("Rendering invoice PDF from invoice.created event",
			domain.Field{Key: "invoice_id", Value: data.InvoiceID.String()},
			domain.Field{Key: "invoice_number", Value: data.InvoiceNumber},
			domain.Field{Key: "tenant_id", Value: data.TenantID.String()})
	}

	return h.renderer.EnsureInvoicePDF(ctx, data.InvoiceID, data.TenantID)
}

func (h *InvoicePDFEventHandler) extractPayload(event domain.DomainEvent) (*sharedEvents.InvoiceCreatedEvent, error) {
	return decodeInvoiceCreated(event)
}
