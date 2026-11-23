package events

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
)

func TestDecodeInvoiceCreated(t *testing.T) {
	invoiceID, tenantID := domain.NewID(), domain.NewID()

	// The normal event: ids from the payload.
	full := sharedEvents.NewInvoiceCreatedEvent(invoiceID, "INV-1", tenantID, domain.NewID(), "Awa", "awa@example.com",
		1000, "XOF", time.Now(), "rental", true, false, domain.NewID())
	got, err := decodeInvoiceCreated(full)
	if err != nil || got.InvoiceID != invoiceID || got.TenantID != tenantID {
		t.Fatalf("full payload: %+v, %v", got, err)
	}

	// A payload without the ids (#1170): the event's own aggregate and tenant are used.
	bare := domain.NewBaseDomainEvent("invoice.created", invoiceID, "Invoice", domain.NewID(), tenantID)
	bare.Payload["invoice_number"] = "INV-1"
	got, err = decodeInvoiceCreated(&bare)
	if err != nil || got.InvoiceID != invoiceID || got.TenantID != tenantID {
		t.Fatalf("bare payload: %+v, %v", got, err)
	}

	// Nothing to scope it: refused, not processed unscoped.
	empty := domain.NewBaseDomainEvent("invoice.created", domain.ID{}, "Invoice", domain.NewID(), domain.ID{})
	if _, err := decodeInvoiceCreated(&empty); err == nil {
		t.Fatalf("an event with no invoice or tenant must be refused")
	}
}
