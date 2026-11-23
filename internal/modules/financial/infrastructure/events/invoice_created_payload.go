package events

import (
	"encoding/json"
	"fmt"

	"maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
)

// decodeInvoiceCreated reads an invoice.created event for the handlers that
// subscribe to it (ledger posting, rent notice issuance, PDF). The invoice and
// tenant ids come from the payload; when a payload lacks them, they fall back
// to the event's own aggregate and tenant ids (an invoice.created event's
// aggregate is the invoice). An event that still has no invoice or tenant is
// refused with an error, so it is retried and visible, instead of being
// processed unscoped and silently skipped (issue #1170).
func decodeInvoiceCreated(event domain.DomainEvent) (*sharedEvents.InvoiceCreatedEvent, error) {
	payloadBytes, err := json.Marshal(event.GetPayload())
	if err != nil {
		return nil, err
	}
	var data sharedEvents.InvoiceCreatedEvent
	if err := json.Unmarshal(payloadBytes, &data); err != nil {
		return nil, err
	}
	if data.InvoiceID.IsEmpty() {
		data.InvoiceID = event.GetAggregateID()
	}
	if data.TenantID.IsEmpty() {
		data.TenantID = event.GetTenantID()
	}
	if data.InvoiceID.IsEmpty() || data.TenantID.IsEmpty() {
		return nil, fmt.Errorf("invoice.created event %s has no invoice or tenant id", event.GetEventID())
	}
	return &data, nil
}
