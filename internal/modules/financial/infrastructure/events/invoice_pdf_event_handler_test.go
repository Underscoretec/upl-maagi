package events

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/shared/documentrender"
	"maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
)

// stubRenderQueue records queued render requests for assertions.
type stubRenderQueue struct {
	reqs []documentrender.Request
	err  error
}

func (s *stubRenderQueue) Enqueue(_ context.Context, reqs ...documentrender.Request) error {
	s.reqs = append(s.reqs, reqs...)
	return s.err
}

// TestInvoicePDFEventHandler_QueuesTheRender verifies that invoice.created
// queues the invoice PDF render (instead of rendering inside the event
// consumer) when the event requests it, and respects the AutoGeneratePDF gate.
func TestInvoicePDFEventHandler_QueuesTheRender(t *testing.T) {
	invoiceID := domain.NewID()
	tenantID := domain.NewID()

	t.Run("queues when AutoGeneratePDF is true", func(t *testing.T) {
		queue := &stubRenderQueue{}
		h := NewInvoicePDFEventHandler(queue, nil)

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
		want := documentrender.Request{
			Kind: documentrender.KindInvoiceNotice, TenantID: tenantID, EntityID: invoiceID, Label: "FACT-2026-001",
		}
		if len(queue.reqs) != 1 || queue.reqs[0] != want {
			t.Fatalf("queued %+v, want [%+v]", queue.reqs, want)
		}
	})

	t.Run("skips when AutoGeneratePDF is false", func(t *testing.T) {
		queue := &stubRenderQueue{}
		h := NewInvoicePDFEventHandler(queue, nil)

		evt := &sharedEvents.InvoiceCreatedEvent{InvoiceID: invoiceID, TenantID: tenantID, AutoGeneratePDF: false}

		if err := h.Handle(context.Background(), evt); err != nil {
			t.Fatalf("Handle returned error: %v", err)
		}
		if len(queue.reqs) != 0 {
			t.Fatalf("queued %d renders, want 0 (AutoGeneratePDF=false)", len(queue.reqs))
		}
	})

	t.Run("returns a queue error so the event is delivered again", func(t *testing.T) {
		h := NewInvoicePDFEventHandler(&stubRenderQueue{err: errors.New("jobs not running")}, nil)
		evt := &sharedEvents.InvoiceCreatedEvent{InvoiceID: invoiceID, TenantID: tenantID, AutoGeneratePDF: true}
		if err := h.Handle(context.Background(), evt); err == nil {
			t.Fatal("want the queue error")
		}
	})

	t.Run("subscribes to invoice.created", func(t *testing.T) {
		h := NewInvoicePDFEventHandler(&stubRenderQueue{}, nil)
		if got := h.GetEventType(); got != "invoice.created" {
			t.Errorf("GetEventType() = %q, want %q", got, "invoice.created")
		}
	})
}
