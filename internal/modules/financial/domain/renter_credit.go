package domain

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// RenterCreditEntry is an append-only movement on a renter's credit balance in
// the financial module (decision #4: credit lives in financial, not on the
// lease). Overpayment settlement records a positive entry; applying credit to a
// later invoice records a negative one. The balance is SUM(entries).
type RenterCreditEntry struct {
	sharedDomain.BaseEntity

	ClientID        sharedDomain.ID    `json:"client_id"`
	Amount          sharedDomain.Money `json:"amount"`
	Reason          string             `json:"reason,omitempty"`
	SourcePaymentID *sharedDomain.ID   `json:"source_payment_id,omitempty"`
}

// TableName pins the schema-qualified table.
func (RenterCreditEntry) TableName() string { return "financial.renter_credit_entries" }

// NewRenterCreditEntry builds a credit movement for a client.
func NewRenterCreditEntry(clientID, tenantID, by sharedDomain.ID, amount sharedDomain.Money, reason string) RenterCreditEntry {
	return RenterCreditEntry{
		BaseEntity: sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, by),
		ClientID:   clientID,
		Amount:     amount,
		Reason:     reason,
	}
}

// RenterCreditRepository persists renter credit movements and computes the
// balance. AddCredit matches the services.RenterCreditPort the payment-
// correlation service depends on, so the repo satisfies that port directly.
type RenterCreditRepository interface {
	AddCredit(ctx context.Context, tenantID, clientID sharedDomain.ID, amount sharedDomain.Money, reason string, by sharedDomain.ID) error
	BalanceByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) (sharedDomain.Money, error)
	// LockClientCredit serializes drawdowns of one client's credit until the
	// caller's transaction ends (so concurrent drawdowns never spend it twice).
	LockClientCredit(ctx context.Context, tenantID, clientID sharedDomain.ID) error
	// ListByClient returns the client's credit movements oldest-first (append-only
	// table: overpayment credits, opening-balance seeds, consume drawdowns). Used to
	// surface credit on the renter Account Ledger so overpayments aren't invisible.
	ListByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) ([]RenterCreditEntry, error)
}
