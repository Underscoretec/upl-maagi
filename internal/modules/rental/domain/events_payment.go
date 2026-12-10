package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// PaymentOverdueEvent is published when a payment becomes overdue
type PaymentOverdueEvent struct {
	PaymentID   domain.ID    `json:"payment_id"`
	LeaseID     domain.ID    `json:"lease_id"`
	AmountOwed  domain.Money `json:"amount_owed"`
	DueDate     time.Time    `json:"due_date"`
	DaysOverdue int          `json:"days_overdue"`
	LateFee     domain.Money `json:"late_fee"`
	CreatedAt   time.Time    `json:"created_at"`
}

func (e PaymentOverdueEvent) EventName() string {
	return "rental.payment.overdue"
}

func (e PaymentOverdueEvent) AggregateID() string {
	return e.PaymentID.String()
}

func (e PaymentOverdueEvent) EventVersion() int {
	return 1
}

func (e PaymentOverdueEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation
func (e PaymentOverdueEvent) GetEventID() domain.ID { return domain.NewID() }

func (e PaymentOverdueEvent) GetEventType() string { return "rental.payment.overdue" }

func (e PaymentOverdueEvent) GetAggregateID() domain.ID { return e.PaymentID }

func (e PaymentOverdueEvent) GetAggregateType() string { return "payment" }

func (e PaymentOverdueEvent) GetOccurredAt() time.Time { return e.CreatedAt }

func (e PaymentOverdueEvent) GetUserID() domain.ID { return domain.ID{} }

func (e PaymentOverdueEvent) GetTenantID() domain.ID { return domain.ID{} }

func (e PaymentOverdueEvent) GetPayload() interface{} { return e }

// PaymentReceivedEvent is published when a rent payment is received
type PaymentReceivedEvent struct {
	PaymentID   domain.ID    `json:"payment_id"`
	LeaseID     domain.ID    `json:"lease_id"`
	TenantID    domain.ID    `json:"tenant_id"`
	ProcessedBy domain.ID    `json:"processed_by"`
	AmountPaid  domain.Money `json:"amount_paid"`
	// AmountDue is the full rent obligation for the period (rent + late fees).
	// Carried so the financial ledger projector can derive the renter charge
	// leg independently of the payment leg. Without it the projector falls
	// back to AmountPaid, making partial payments look fully settled in the
	// ledger and erasing arrears tracking.
	AmountDue domain.Money `json:"amount_due,omitempty"`
	// PriorAmountPaid is the rent_payment's cumulative amount_paid BEFORE
	// this call applied. Used by the financial event handler to detect first
	// vs subsequent installments for the same (lease, due_date) — the charge
	// leg fires only on the first one (PriorAmountPaid == 0). Without this
	// every installment re-charges the renter for the full period, doubling
	// arrears with each call.
	PriorAmountPaid  domain.Money `json:"prior_amount_paid,omitempty"`
	PaymentMethod    string       `json:"payment_method"`
	TransactionID    string       `json:"transaction_id,omitempty"`
	PaidAt           time.Time    `json:"paid_at"`
	IsPartialPayment bool         `json:"is_partial_payment"`
	RemainingBalance domain.Money `json:"remaining_balance,omitempty"`
	// Cheque-specific fields (populated when payment_method == "check")
	// Agent who recorded the payment (for receipt watermark)
	AgentName string `json:"agent_name,omitempty"`
	// Cheque-specific fields (populated when payment_method == "check")
	ChequeBank   string `json:"cheque_bank,omitempty"`
	ChequeNumber string `json:"cheque_number,omitempty"`
	ChequeScanID string `json:"cheque_scan_id,omitempty"`
}

func (e PaymentReceivedEvent) EventName() string {
	return "rental.payment.received"
}

func (e PaymentReceivedEvent) AggregateID() string {
	return e.PaymentID.String()
}

func (e PaymentReceivedEvent) EventVersion() int {
	return 1
}

func (e PaymentReceivedEvent) OccurredAt() time.Time {
	return e.PaidAt
}

// DomainEvent interface implementation
func (e PaymentReceivedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e PaymentReceivedEvent) GetEventType() string { return "rental.payment.received" }

func (e PaymentReceivedEvent) GetAggregateID() domain.ID { return e.PaymentID }

func (e PaymentReceivedEvent) GetAggregateType() string { return "payment" }

func (e PaymentReceivedEvent) GetOccurredAt() time.Time { return e.PaidAt }

func (e PaymentReceivedEvent) GetUserID() domain.ID { return e.ProcessedBy }

func (e PaymentReceivedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e PaymentReceivedEvent) GetPayload() interface{} { return e }
