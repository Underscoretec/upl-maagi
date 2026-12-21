package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// DisbursementPaidEventType is raised when a payout reaches Paid (confirmed): the
// payee has the money. Owners are told by their agency's payout notice. Imported
// (historical) payouts are created Paid and raise nothing.
const DisbursementPaidEventType = "disbursement.paid"

// DisbursementPaidEvent carries what a payout notice needs.
type DisbursementPaidEvent struct {
	sharedDomain.BaseDomainEvent
	PayeeType PayeeType          `json:"payee_type"`
	PayeeID   sharedDomain.ID    `json:"payee_id"`
	Amount    sharedDomain.Money `json:"amount"`
	Method    DisbursementMethod `json:"method"`
	Reference string             `json:"reference"`
	PaidAt    time.Time          `json:"paid_at"`
}

// NewDisbursementPaidEvent builds the event for a payout that is now Paid.
func NewDisbursementPaidEvent(d *Disbursement, by sharedDomain.ID) DisbursementPaidEvent {
	paidAt := time.Now().UTC()
	if d.ConfirmedAt != nil {
		paidAt = d.ConfirmedAt.UTC()
	}
	ref := d.ConfirmationReference
	if ref == "" {
		ref = d.DepositReference
	}
	if ref == "" {
		ref = d.Reference
	}
	e := DisbursementPaidEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(DisbursementPaidEventType, d.ID, "Disbursement", by, d.TenantID),
		PayeeType:       d.PayeeType,
		PayeeID:         d.PayeeID,
		Amount:          d.Amount,
		Method:          d.Method,
		Reference:       ref,
		PaidAt:          paidAt,
	}
	e.Payload["payee_type"] = string(d.PayeeType)
	e.Payload["payee_id"] = d.PayeeID.String()
	e.Payload["amount"] = d.Amount.Amount
	e.Payload["currency"] = d.Amount.Currency
	e.Payload["method"] = string(d.Method)
	e.Payload["reference"] = ref
	e.Payload["paid_at"] = paidAt.Format(time.RFC3339)
	return e
}
