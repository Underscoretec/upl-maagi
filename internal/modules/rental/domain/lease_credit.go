package domain

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"

	"maagi/internal/shared/domain"
)

// LeaseCredit is unallocated overpayment held against a lease, stored as
// JSONB in rental.leases.credit_balance. Populated when the recurring
// matcher's overpayment_policy was hold-as-credit on an incoming receipt.
// Drained by the next billing cycle.
//
// nil = no credit (canonical "empty" state). Read from the lease via
// Lease.HoldCredit / Lease.DrainCredit — never mutated directly.
type LeaseCredit struct {
	// Amount is the money currently held. Currency must match every
	// SourceReceiptID's currency and any future drain target.
	Amount domain.Money `json:"amount"`

	// SourceReceiptIDs is the audit trail — every receipt whose overflow
	// contributed to this balance. Append-only.
	SourceReceiptIDs []string `json:"source_receipt_ids"`
}

// Errors surfaced by HoldCredit / DrainCredit.
var (
	// ErrCreditCurrencyMismatch is returned when HoldCredit or DrainCredit
	// is called with a Money whose currency differs from the existing
	// CreditBalance currency. Cross-currency arithmetic is not supported.
	ErrCreditCurrencyMismatch = errors.New("lease credit currency mismatch")

	// ErrCreditExceedsBalance is returned when DrainCredit is asked to
	// drain more than the available balance. Callers should request the
	// available amount via the return value of DrainCredit instead.
	ErrCreditExceedsBalance = errors.New("requested drain exceeds lease credit balance")
)

// HoldCredit adds amount to the lease's CreditBalance, recording
// sourceReceiptID in the audit trail. Creates the balance if nil, accumulates
// otherwise. Returns ErrCreditCurrencyMismatch if the existing balance has a
// different currency.
//
// The receipt ID must be non-empty — empty IDs would corrupt the audit trail
// silently. Callers should pass the result of DeriveReceiptID.
func (l *Lease) HoldCredit(amount domain.Money, sourceReceiptID string) error {
	if sourceReceiptID == "" {
		return errors.New("HoldCredit: sourceReceiptID is required")
	}
	if amount.Amount <= 0 {
		return fmt.Errorf("HoldCredit: amount must be positive, got %d", amount.Amount)
	}

	if l.CreditBalance == nil {
		l.CreditBalance = &LeaseCredit{
			Amount:           amount,
			SourceReceiptIDs: []string{sourceReceiptID},
		}
		return nil
	}

	if l.CreditBalance.Amount.Currency != amount.Currency {
		return fmt.Errorf("%w: existing=%s, new=%s",
			ErrCreditCurrencyMismatch,
			l.CreditBalance.Amount.Currency, amount.Currency)
	}

	l.CreditBalance.Amount.Amount += amount.Amount
	l.CreditBalance.SourceReceiptIDs = append(l.CreditBalance.SourceReceiptIDs, sourceReceiptID)
	return nil
}

// DrainCredit subtracts amount from the lease's CreditBalance, returning the
// actual amount drained (capped at the available balance). Sets CreditBalance
// to nil when fully drained.
//
// When the requested amount exceeds the available balance, the available
// amount is drained and the second return value is ErrCreditExceedsBalance
// (so callers can both consume the drain AND know to log the gap). Returns
// the zero Money and a nil error when there's no credit to drain.
func (l *Lease) DrainCredit(amount domain.Money) (domain.Money, error) {
	if amount.Amount <= 0 {
		return domain.Money{Amount: 0, Currency: amount.Currency},
			fmt.Errorf("DrainCredit: amount must be positive, got %d", amount.Amount)
	}

	if l.CreditBalance == nil {
		return domain.Money{Amount: 0, Currency: amount.Currency}, nil
	}

	if l.CreditBalance.Amount.Currency != amount.Currency {
		return domain.Money{Amount: 0, Currency: amount.Currency},
			fmt.Errorf("%w: existing=%s, requested=%s",
				ErrCreditCurrencyMismatch,
				l.CreditBalance.Amount.Currency, amount.Currency)
	}

	available := l.CreditBalance.Amount.Amount
	if amount.Amount > available {
		// Drain everything; signal the shortfall to the caller.
		l.CreditBalance = nil
		return domain.Money{Amount: available, Currency: amount.Currency}, ErrCreditExceedsBalance
	}

	l.CreditBalance.Amount.Amount -= amount.Amount
	if l.CreditBalance.Amount.Amount == 0 {
		// Fully drained → collapse to nil so a fresh HoldCredit starts clean.
		l.CreditBalance = nil
	}
	return amount, nil
}

// Scan implements sql.Scanner so GORM can read the JSONB column into
// *LeaseCredit. nil (SQL NULL) → zero-value pointer-target (caller
// dereferences only when non-nil at the lease level).
func (lc *LeaseCredit) Scan(value any) error {
	if value == nil {
		*lc = LeaseCredit{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("LeaseCredit.Scan: unsupported type %T", value)
	}

	return json.Unmarshal(bytes, lc)
}

// Value implements driver.Valuer so GORM serialises LeaseCredit to JSONB.
func (lc LeaseCredit) Value() (driver.Value, error) {
	return json.Marshal(lc)
}

// ensure compile-time interface satisfaction
var _ sql.Scanner = (*LeaseCredit)(nil)
