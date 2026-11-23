package domain

import (
	"database/sql/driver"
	"fmt"
)

// LeaseStatus represents the current state of a lease agreement
type LeaseStatus string

const (
	// LeaseStatusDraft - Lease is being prepared but not yet active
	LeaseStatusDraft LeaseStatus = "draft"

	// LeaseStatusActive - Lease is currently active and in effect
	LeaseStatusActive LeaseStatus = "active"

	// LeaseStatusExpired - Lease has reached its end date
	LeaseStatusExpired LeaseStatus = "expired"

	// LeaseStatusTerminated - Lease was terminated before its natural end
	LeaseStatusTerminated LeaseStatus = "terminated"

	// LeaseStatusRenewed - Lease has been renewed with new terms
	LeaseStatusRenewed LeaseStatus = "renewed"

	// LeaseStatusPending - Lease is awaiting approval or signature
	LeaseStatusPending LeaseStatus = "pending"

	// LeaseStatusCancelled - Lease was cancelled before becoming active
	LeaseStatusCancelled LeaseStatus = "cancelled"
)

// IsValid checks if the lease status is valid
func (ls LeaseStatus) IsValid() bool {
	switch ls {
	case LeaseStatusDraft, LeaseStatusActive, LeaseStatusExpired,
		LeaseStatusTerminated, LeaseStatusRenewed, LeaseStatusPending,
		LeaseStatusCancelled:
		return true
	default:
		return false
	}
}

// String returns the string representation of the lease status
func (ls LeaseStatus) String() string {
	return string(ls)
}

// IsActive checks if the lease is in an active state
func (ls LeaseStatus) IsActive() bool {
	return ls == LeaseStatusActive
}

// CanTransitionTo checks if the current status can transition to the target status
func (ls LeaseStatus) CanTransitionTo(target LeaseStatus) bool {
	validTransitions := map[LeaseStatus][]LeaseStatus{
		LeaseStatusDraft: {
			LeaseStatusPending,
			LeaseStatusCancelled,
		},
		LeaseStatusPending: {
			LeaseStatusActive,
			LeaseStatusCancelled,
		},
		LeaseStatusActive: {
			LeaseStatusExpired,
			LeaseStatusTerminated,
			LeaseStatusRenewed,
		},
		LeaseStatusExpired: {
			LeaseStatusRenewed,
		},
		LeaseStatusTerminated: {
			// Terminal state - no transitions allowed
		},
		LeaseStatusRenewed: {
			LeaseStatusActive,
		},
		LeaseStatusCancelled: {
			// Terminal state - no transitions allowed
		},
	}

	allowedTransitions, exists := validTransitions[ls]
	if !exists {
		return false
	}

	for _, allowed := range allowedTransitions {
		if allowed == target {
			return true
		}
	}

	return false
}

// Database interface implementations
func (ls *LeaseStatus) Scan(value interface{}) error {
	if value == nil {
		*ls = LeaseStatusDraft
		return nil
	}

	switch s := value.(type) {
	case string:
		*ls = LeaseStatus(s)
	case []byte:
		*ls = LeaseStatus(s)
	default:
		return fmt.Errorf("cannot scan %T into LeaseStatus", value)
	}

	if !ls.IsValid() {
		return fmt.Errorf("invalid lease status: %s", *ls)
	}

	return nil
}

func (ls LeaseStatus) Value() (driver.Value, error) {
	if !ls.IsValid() {
		return nil, fmt.Errorf("invalid lease status: %s", ls)
	}
	return string(ls), nil
}

// LeaseSubState is a COMPUTED, finer-grained view of a lease's position in its
// lifecycle. It is NOT persisted — the stored LeaseStatus enum
// (draft/pending/active/…) intentionally stays flat; this surfaces the named
// pre-activation gates (per the leasing-consolidation proposal §4.2.3) over
// draft/pending using the lease's own fields plus the first-payment-paid signal
// (which lives in the payments table, so it is passed in by the caller/service).
type LeaseSubState string

const (
	// LeaseSubStateReadyForSignature — pre-active lease not yet signed.
	LeaseSubStateReadyForSignature LeaseSubState = "ready_for_signature"
	// LeaseSubStateAwaitingInitialPayment — signed, first payment not yet collected.
	LeaseSubStateAwaitingInitialPayment LeaseSubState = "awaiting_initial_payment"
	// LeaseSubStateReadyToActivate — signed and the initial obligation is satisfied
	// (or grandfathered): the activation gate is open, awaiting the activation step.
	LeaseSubStateReadyToActivate LeaseSubState = "ready_to_activate"
	// LeaseSubStateActive — the lease is active.
	LeaseSubStateActive LeaseSubState = "active"
	// LeaseSubStateExpired mirrors the terminal expired status.
	LeaseSubStateExpired LeaseSubState = "expired"
	// LeaseSubStateTerminated mirrors the terminal terminated status.
	LeaseSubStateTerminated LeaseSubState = "terminated"
	// LeaseSubStateRenewed mirrors the renewed status.
	LeaseSubStateRenewed LeaseSubState = "renewed"
	// LeaseSubStateCancelled mirrors the terminal cancelled status.
	LeaseSubStateCancelled LeaseSubState = "cancelled"
)

// String returns the string representation of the lease sub-state.
func (s LeaseSubState) String() string { return string(s) }

// PaymentStatus represents the status of a rent payment
type PaymentStatus string

const (
	// PaymentStatusPending - Payment is due but not yet made
	PaymentStatusPending PaymentStatus = "pending"

	// PaymentStatusPaid - Payment has been completed successfully
	PaymentStatusPaid PaymentStatus = "paid"

	// PaymentStatusOverdue - Payment is past due date
	PaymentStatusOverdue PaymentStatus = "overdue"

	// PaymentStatusPartial - Payment was made but not in full
	PaymentStatusPartial PaymentStatus = "partial"

	// PaymentStatusCancelled - Payment was cancelled
	PaymentStatusCancelled PaymentStatus = "cancelled"

	// PaymentStatusRefunded - Payment was refunded
	PaymentStatusRefunded PaymentStatus = "refunded"

	// PaymentStatusFailed - Payment processing failed
	PaymentStatusFailed PaymentStatus = "failed"

	// PaymentStatusOverpaid - Payment received exceeds the amount due. The
	// excess is held as credit on the renter account (per Bug #463 product
	// decision). IsFullyPaid() includes this state — semantically the
	// underlying obligation is satisfied.
	PaymentStatusOverpaid PaymentStatus = "overpaid"
)

// IsValid checks if the payment status is valid
func (ps PaymentStatus) IsValid() bool {
	switch ps {
	case PaymentStatusPending, PaymentStatusPaid, PaymentStatusOverdue,
		PaymentStatusPartial, PaymentStatusCancelled, PaymentStatusRefunded,
		PaymentStatusFailed, PaymentStatusOverpaid:
		return true
	default:
		return false
	}
}

// String returns the string representation of the payment status
func (ps PaymentStatus) String() string {
	return string(ps)
}

// Database interface implementations for PaymentStatus
func (ps *PaymentStatus) Scan(value interface{}) error {
	if value == nil {
		*ps = PaymentStatusPending
		return nil
	}

	switch s := value.(type) {
	case string:
		*ps = PaymentStatus(s)
	case []byte:
		*ps = PaymentStatus(s)
	default:
		return fmt.Errorf("cannot scan %T into PaymentStatus", value)
	}

	if !ps.IsValid() {
		return fmt.Errorf("invalid payment status: %s", *ps)
	}

	return nil
}

func (ps PaymentStatus) Value() (driver.Value, error) {
	if !ps.IsValid() {
		return nil, fmt.Errorf("invalid payment status: %s", ps)
	}
	return string(ps), nil
}

// VerificationStatus represents the status of tenant verification
type VerificationStatus string

const (
	// VerificationStatusPending - Verification is pending
	VerificationStatusPending VerificationStatus = "pending"

	// VerificationStatusVerified - Tenant has been successfully verified
	VerificationStatusVerified VerificationStatus = "verified"

	// VerificationStatusRejected - Tenant verification was rejected
	VerificationStatusRejected VerificationStatus = "rejected"

	// VerificationStatusIncomplete - Verification is incomplete (missing documents)
	VerificationStatusIncomplete VerificationStatus = "incomplete"

	// VerificationStatusExpired - Verification has expired and needs renewal
	VerificationStatusExpired VerificationStatus = "expired"
)

// IsValid checks if the verification status is valid
func (vs VerificationStatus) IsValid() bool {
	switch vs {
	case VerificationStatusPending, VerificationStatusVerified, VerificationStatusRejected,
		VerificationStatusIncomplete, VerificationStatusExpired:
		return true
	default:
		return false
	}
}

// String returns the string representation of the verification status
func (vs VerificationStatus) String() string {
	return string(vs)
}

// Database interface implementations for VerificationStatus
func (vs *VerificationStatus) Scan(value interface{}) error {
	if value == nil {
		*vs = VerificationStatusPending
		return nil
	}

	switch s := value.(type) {
	case string:
		*vs = VerificationStatus(s)
	case []byte:
		*vs = VerificationStatus(s)
	default:
		return fmt.Errorf("cannot scan %T into VerificationStatus", value)
	}

	if !vs.IsValid() {
		return fmt.Errorf("invalid verification status: %s", *vs)
	}

	return nil
}

func (vs VerificationStatus) Value() (driver.Value, error) {
	if !vs.IsValid() {
		return nil, fmt.Errorf("invalid verification status: %s", vs)
	}
	return string(vs), nil
}
