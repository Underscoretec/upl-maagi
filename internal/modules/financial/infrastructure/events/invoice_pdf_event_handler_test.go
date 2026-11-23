package events

import (
	"context"
	"testing"

	"maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
)

// stubPDFRenderer records EnsureInvoicePDF calls for assertions.
type stubPDFRenderer struct {
	calls []stubRenderCall
	err   error
}

type stubRenderCall struct {
	invoiceID domain.ID
	tenantID  domain.ID
}

func (s *stubPDFRenderer) EnsureInvoicePDF(_ context.Context, invoiceID, tenantID domain.ID) error {
	s.calls = append(s.calls, stubRenderCall{invoiceID: invoiceID, tenantID: tenantID})
	return s.err
}

// TestInvoicePDFEventHandler_TransitionsInvoiceCreated verifies that the
// financial module's invoice.created handler (which replaces the retired invoice
// module's PDF subscriber) renders the PDF via the financial renderer when the
// event requests it, and respects the AutoGeneratePDF gate. The invoice.created
// event contract is unchanged — it is transitioned to a financial consumer, not
// removed.
func TestInvoicePDFEventHandler_TransitionsInvoiceCreated(t *testing.T) {
	invoiceID := domain.NewID()
	tenantID := domain.NewID()

	t.Run("renders when AutoGeneratePDF is true", func(t *testing.T) {
		renderer := &stubPDFRenderer{}
		h := NewInvoicePDFEventHandler(renderer, nil)

		evt := &sharedEvents.InvoiceCreatedEvent{
			InvoiceID:       invoiceID,
			InvoiceNumber:   "FACT-2026-001",
			TenantID:        tenantID,
			Currency:        "XOF",
			InvoiceType:     "rental",
			AutoGeneratePDF: true,
		}

		if err := h.Handle(context.Background(), evt); err != nil {
			t.Fatalf("Handle returned error: %v", err)
		}
		if len(renderer.calls) != 1 {
			t.Fatalf("EnsureInvoicePDF called %d times, want 1", len(renderer.calls))
		}
		if renderer.calls[0].invoiceID != invoiceID || renderer.calls[0].tenantID != tenantID {
			t.Errorf("EnsureInvoicePDF called with (%s,%s), want (%s,%s)",
				renderer.calls[0].invoiceID, renderer.calls[0].tenantID, invoiceID, tenantID)
		}
	})

	t.Run("skips when AutoGeneratePDF is false", func(t *testing.T) {
		renderer := &stubPDFRenderer{}
		h := NewInvoicePDFEventHandler(renderer, nil)

		evt := &sharedEvents.InvoiceCreatedEvent{
			InvoiceID:       invoiceID,
			TenantID:        tenantID,
			AutoGeneratePDF: false,
		}

		if err := h.Handle(context.Background(), evt); err != nil {
			t.Fatalf("Handle returned error: %v", err)
		}
		if len(renderer.calls) != 0 {
			t.Fatalf("EnsureInvoicePDF called %d times, want 0 (AutoGeneratePDF=false)", len(renderer.calls))
		}
	})

	t.Run("subscribes to invoice.created", func(t *testing.T) {
		h := NewInvoicePDFEventHandler(&stubPDFRenderer{}, nil)
		if got := h.GetEventType(); got != "invoice.created" {
			t.Errorf("GetEventType() = %q, want %q", got, "invoice.created")
		}
	})
}
