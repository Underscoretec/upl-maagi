package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// AdvanceRecoupmentEntry is an append-only record linking a rent payment to the
// advance amount recovered from it. One entry is created per advance-per-payment.
// Table: financial.owner_advance_recoupments.
type AdvanceRecoupmentEntry struct {
	sharedDomain.Entity

	// Linkage
	AdvanceID sharedDomain.ID `json:"advance_id"`
	PaymentID sharedDomain.ID `json:"payment_id"` // rent payment
	// TransactionID is the shared ledger transaction ID of the split rent-receipt entry.
	TransactionID sharedDomain.ID `json:"transaction_id"`

	// Amounts
	Amount         sharedDomain.Money `json:"amount"`          // recouped this round
	RemainingAfter sharedDomain.Money `json:"remaining_after"` // outstanding after

	// Audit
	RecoupedAt time.Time `json:"recouped_at"`
}

// TableName returns the GORM table name.
func (AdvanceRecoupmentEntry) TableName() string {
	return "financial.owner_advance_recoupments"
}

// NewAdvanceRecoupmentEntry creates an AdvanceRecoupmentEntry.
func NewAdvanceRecoupmentEntry(
	advanceID sharedDomain.ID,
	paymentID sharedDomain.ID,
	txID sharedDomain.ID,
	amount sharedDomain.Money,
	remainingAfter sharedDomain.Money,
	recoupedAt time.Time,
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
) *AdvanceRecoupmentEntry {
	return &AdvanceRecoupmentEntry{
		Entity:         sharedDomain.NewEntity(sharedDomain.NewID(), tenantID, createdBy),
		AdvanceID:      advanceID,
		PaymentID:      paymentID,
		TransactionID:  txID,
		Amount:         amount,
		RemainingAfter: remainingAfter,
		RecoupedAt:     recoupedAt,
	}
}
