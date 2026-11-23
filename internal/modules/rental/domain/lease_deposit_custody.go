package domain

import (
	"database/sql/driver"
	"fmt"
)

// DepositCustody records who holds the lease's security deposit — or why there
// is none. A bare SecurityDeposit.Amount == 0 is ambiguous ("no deposit" vs
// "deposit already satisfied elsewhere"); this enum removes that ambiguity so
// refund/settlement math only refunds funds the agency actually received.
type DepositCustody string

const (
	// DepositHeldByAgency — the agency received and holds the deposit (the
	// common case, and the safe backfill default for legacy leases with a
	// non-zero deposit).
	DepositHeldByAgency DepositCustody = "held_by_agency"

	// DepositHeldByOwner — the deposit was received but is held by the property
	// owner, not the agency. The agency does not custody these funds.
	DepositHeldByOwner DepositCustody = "held_by_owner"

	// DepositPreviouslySatisfied — the deposit obligation was satisfied under a
	// prior arrangement (e.g. an existing renter moving to a new agency). A known
	// obligation exists but this agency never received the funds — distinct from
	// no_deposit_required so the new agency does not appear to hold money it
	// never got.
	DepositPreviouslySatisfied DepositCustody = "previously_satisfied"

	// DepositNoneRequired — no security deposit is required for this lease.
	DepositNoneRequired DepositCustody = "no_deposit_required"
)

// IsValid reports whether the custody value is one of the known states.
func (d DepositCustody) IsValid() bool {
	switch d {
	case DepositHeldByAgency, DepositHeldByOwner, DepositPreviouslySatisfied, DepositNoneRequired:
		return true
	default:
		return false
	}
}

// String returns the string representation.
func (d DepositCustody) String() string { return string(d) }

// IsAgencyHeld reports whether the agency actually holds refundable funds for
// this deposit. Only held_by_agency deposits are refundable by the agency at
// settlement; the others are either held elsewhere or never received.
func (d DepositCustody) IsAgencyHeld() bool { return d == DepositHeldByAgency }

// DefaultDepositCustody derives a safe custody value from a deposit amount when
// none was supplied. A positive amount defaults to held_by_agency (the agency
// recorded and holds it); a zero amount defaults to no_deposit_required. Callers
// with better knowledge (e.g. an inherited renter) should set the value
// explicitly rather than relying on this.
func DefaultDepositCustody(amountMinorUnits int64) DepositCustody {
	if amountMinorUnits > 0 {
		return DepositHeldByAgency
	}
	return DepositNoneRequired
}

// Scan implements sql.Scanner. A NULL/empty value defaults to held_by_agency to
// match the column default and the legacy-backfill assumption.
func (d *DepositCustody) Scan(value interface{}) error {
	if value == nil {
		*d = DepositHeldByAgency
		return nil
	}
	switch s := value.(type) {
	case string:
		*d = DepositCustody(s)
	case []byte:
		*d = DepositCustody(s)
	default:
		return fmt.Errorf("cannot scan %T into DepositCustody", value)
	}
	if *d == "" {
		*d = DepositHeldByAgency
		return nil
	}
	if !d.IsValid() {
		return fmt.Errorf("invalid deposit custody: %s", *d)
	}
	return nil
}

// Value implements driver.Valuer.
func (d DepositCustody) Value() (driver.Value, error) {
	if d == "" {
		return string(DepositHeldByAgency), nil
	}
	if !d.IsValid() {
		return nil, fmt.Errorf("invalid deposit custody: %s", d)
	}
	return string(d), nil
}
