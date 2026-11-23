package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// RentPaymentEventType enumerates the per-transition events captured for a
// rent payment. Each value matches the CHECK constraint on
// rental.rent_payment_events.event_type.
type RentPaymentEventType string

const (
	// RentPaymentEventPaymentRecorded — synchronous payment (cash, mobile money,
	// card) recorded; amount immediately applied to AmountPaid + ledger posted.
	RentPaymentEventPaymentRecorded RentPaymentEventType = "payment_recorded"
	// RentPaymentEventPendingRecorded — async payment (cheque, bank transfer,
	// bank deposit) staged. PendingAmount holds the cheque amount; nothing
	// applied to AmountPaid or the ledger until Clear() fires.
	RentPaymentEventPendingRecorded RentPaymentEventType = "pending_recorded"
	// RentPaymentEventCleared — operator (or future bank feed) confirmed a
	// pending payment cleared. Pending amount moves into AmountPaid, ledger
	// posts via the synchronous event handler.
	RentPaymentEventCleared RentPaymentEventType = "cleared"
	// RentPaymentEventReversed — payment unwound (bounced cheque, operator
	// correction). Ledger reversed when reversing from cleared state.
	RentPaymentEventReversed RentPaymentEventType = "reversed"
	// RentPaymentEventRefunded — refund issued (partial or full).
	RentPaymentEventRefunded RentPaymentEventType = "refunded"
	// RentPaymentEventLateFeeApplied — late fee added to the rent payment.
	RentPaymentEventLateFeeApplied RentPaymentEventType = "late_fee_applied"
)

// RentPaymentEvent is one entry in the per-transition audit log for a rent
// payment. The drawer/timeline UI renders these in chronological order.
// Inserted within the same transaction as the rent_payments update so an
// audit gap is impossible.
type RentPaymentEvent struct {
	ID            domain.ID            `json:"id"`
	TenantID      domain.ID            `json:"tenant_id"`
	RentPaymentID domain.ID            `json:"rent_payment_id"`
	EventType     RentPaymentEventType `json:"event_type"`

	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`

	PaymentMethod string `json:"payment_method"`
	TransactionID string `json:"transaction_id"`

	ChequeBank   string `json:"cheque_bank"`
	ChequeNumber string `json:"cheque_number"`

	ClearanceReference string `json:"clearance_reference"`
	ReversalReason     string `json:"reversal_reason"`

	Notes string `json:"notes"`

	ActorID    domain.ID `json:"actor_id"`
	OccurredAt time.Time `json:"occurred_at"`

	// Selective-clearance link. Populated on `pending_recorded` events when
	// the operator clears the cheque they represent. Nil while the cheque is
	// still awaiting clearance. `cleared_by_event_id` back-references the
	// `cleared` event row that consumed this pending intent.
	ClearedAt        *time.Time `json:"cleared_at,omitempty"`
	ClearedByEventID *domain.ID `json:"cleared_by_event_id,omitempty"`
}

// TableName tells GORM the qualified table location.
func (RentPaymentEvent) TableName() string {
	return "rental.rent_payment_events"
}

// RentPaymentEventRepository persists + retrieves payment events.
type RentPaymentEventRepository interface {
	// Create inserts an event. Callers should run this in the same DB
	// transaction as the rent_payment update so the audit log can't drift
	// from row state.
	Create(ctx context.Context, event *RentPaymentEvent) error

	// FindByPaymentID returns the chronological event log for a payment,
	// ordered by occurred_at ascending.
	FindByPaymentID(ctx context.Context, paymentID, tenantID domain.ID) ([]*RentPaymentEvent, error)

	// FindByID returns a single event by its ID. Used by selective clearance
	// to look up which pending_recorded event the operator is targeting.
	FindByID(ctx context.Context, eventID, tenantID domain.ID) (*RentPaymentEvent, error)

	// FindUnsettledPendingByPaymentID returns the chronological list of
	// pending_recorded events on a payment that haven't been cleared yet
	// (cleared_at IS NULL). Used by bulk clearance to enumerate what to settle.
	FindUnsettledPendingByPaymentID(ctx context.Context, paymentID, tenantID domain.ID) ([]*RentPaymentEvent, error)

	// MarkCleared sets cleared_at + cleared_by_event_id on a pending_recorded
	// event, linking it to the `cleared` event that consumed it.
	MarkCleared(ctx context.Context, eventID, clearedByEventID, tenantID domain.ID, clearedAt time.Time) error
}
