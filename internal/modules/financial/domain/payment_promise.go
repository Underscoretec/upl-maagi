package domain

import (
	"context"
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// PaymentPromise is a renter's recorded commitment, taken by a collections/legal
// agent, to pay an overdue amount by a date — the first slice of arrears case
// management (docs/proposals/agency/arrears-case-management-payment-promises.md).
//
// Grain is per RENTER (matching the Arrears case grain — a renter with several
// leases is one case), optionally narrowed to a lease and/or a specific overdue
// invoice. The status is resolved to kept / partially_kept / broken by a daily
// sweep (Resolve) against the renter's actual scoped outstanding balance; agents
// may also force a terminal state via MarkKept / Cancel.
type PaymentPromise struct {
	sharedDomain.BaseEntity

	RenterID  sharedDomain.ID  `json:"renter_id"`
	LeaseID   *sharedDomain.ID `json:"lease_id,omitempty"`
	InvoiceID *sharedDomain.ID `json:"invoice_id,omitempty"`

	PromisedAmount sharedDomain.Money `json:"promised_amount"`
	PromisedDate   time.Time          `json:"promised_date"`
	Status         PromiseStatus      `json:"status"`

	// OutstandingAtCreation snapshots the renter's scoped overdue balance when the
	// promise was made, so the promise stays interpretable as the balance moves and
	// so partially_kept can be detected (a reduction below this).
	OutstandingAtCreation *sharedDomain.Money `json:"outstanding_at_creation,omitempty"`

	Channel PromiseChannel `json:"channel"`
	Notes   string         `json:"notes"`

	// ResolvedAt is set when the promise reaches a terminal state (kept/broken/cancelled).
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

// PromiseStatus is the lifecycle state of a payment promise.
type PromiseStatus string

const (
	// PromiseStatusPending — recorded, promised_date not yet passed, nothing paid.
	PromiseStatusPending PromiseStatus = "pending"
	// PromiseStatusPartiallyKept — the scoped outstanding fell but is not zero; interim, non-terminal.
	PromiseStatusPartiallyKept PromiseStatus = "partially_kept"
	// PromiseStatusKept — the scoped outstanding reached zero (exact-zero threshold, decision P3).
	PromiseStatusKept PromiseStatus = "kept"
	// PromiseStatusBroken — promised_date passed with the scoped outstanding still above zero.
	PromiseStatusBroken PromiseStatus = "broken"
	// PromiseStatusCancelled — manually voided by an agent; terminal, excluded from metrics.
	PromiseStatusCancelled PromiseStatus = "cancelled"
)

// PromiseChannel is how the promise was taken from the renter.
type PromiseChannel string

const (
	PromiseChannelPhone    PromiseChannel = "phone"
	PromiseChannelEmail    PromiseChannel = "email"
	PromiseChannelInPerson PromiseChannel = "in_person"
	PromiseChannelSMS      PromiseChannel = "sms"
	PromiseChannelOther    PromiseChannel = "other"
)

// ValidPromiseChannel reports whether c is a known channel (empty is allowed —
// the channel is optional).
func ValidPromiseChannel(c PromiseChannel) bool {
	switch c {
	case "", PromiseChannelPhone, PromiseChannelEmail, PromiseChannelInPerson, PromiseChannelSMS, PromiseChannelOther:
		return true
	default:
		return false
	}
}

// NewPaymentPromise builds and validates a new promise in the pending state. The
// caller supplies the generated id, tenant, actor and the snapshot of the scoped
// outstanding balance (nil when unknown).
func NewPaymentPromise(
	id, tenantID, renterID, createdBy sharedDomain.ID,
	leaseID, invoiceID *sharedDomain.ID,
	promisedAmount sharedDomain.Money,
	promisedDate time.Time,
	channel PromiseChannel,
	notes string,
	outstandingAtCreation *sharedDomain.Money,
	now time.Time,
) (*PaymentPromise, error) {
	if renterID.IsEmpty() {
		return nil, fmt.Errorf("payment promise requires a renter")
	}
	if !promisedAmount.IsPositive() {
		return nil, fmt.Errorf("payment promise amount must be positive")
	}
	if promisedDate.IsZero() {
		return nil, fmt.Errorf("payment promise requires a promised date")
	}
	if !ValidPromiseChannel(channel) {
		return nil, fmt.Errorf("invalid promise channel %q", channel)
	}

	p := &PaymentPromise{
		RenterID:              renterID,
		LeaseID:               leaseID,
		InvoiceID:             invoiceID,
		PromisedAmount:        promisedAmount,
		PromisedDate:          dateOnlyUTC(promisedDate),
		Status:                PromiseStatusPending,
		OutstandingAtCreation: outstandingAtCreation,
		Channel:               channel,
		Notes:                 notes,
	}
	p.ID = id
	p.TenantID = tenantID
	p.CreatedBy = createdBy
	p.UpdatedBy = createdBy
	p.CreatedAt = now.UTC()
	p.UpdatedAt = now.UTC()
	return p, nil
}

// IsTerminal reports whether the promise has reached an end state.
func (p *PaymentPromise) IsTerminal() bool {
	switch p.Status {
	case PromiseStatusKept, PromiseStatusBroken, PromiseStatusCancelled:
		return true
	default:
		return false
	}
}

// Resolve recomputes the status from the renter's current scoped outstanding
// balance (minor units) and now — the daily sweep's core. It returns true when
// the status changed (so the caller only persists the deltas). Terminal promises
// are never changed.
//
// Decision P3 (refined during implementation): "kept" means the renter honoured
// the committed AMOUNT, not that every debt they owe is cleared. We measure the
// amount paid since the promise as (outstanding_at_creation - current scoped
// outstanding) and compare it to the promised amount — so a renter who promises
// one month's rent against a larger total balance and pays exactly that is kept,
// not partially_kept. This matters because a renter-scoped snapshot is the
// renter's WHOLE unpaid balance, which is usually larger than one promise.
//   - paid ≥ promised                     → kept
//   - promised_date passed, paid < promised → broken
//   - 0 < paid < promised (before the date) → partially_kept (interim)
//   - nothing paid yet (before the date)   → pending
//
// When outstanding_at_creation is unknown (nil), we fall back to the stricter
// "scoped outstanding reached zero" test.
func (p *PaymentPromise) Resolve(scopedOutstanding int64, now time.Time) bool {
	if p.IsTerminal() {
		return false
	}
	prev := p.Status
	datePassed := dateOnlyUTC(now).After(dateOnlyUTC(p.PromisedDate))

	paidSince := int64(-1) // unknown
	if p.OutstandingAtCreation != nil {
		if paidSince = p.OutstandingAtCreation.Amount - scopedOutstanding; paidSince < 0 {
			paidSince = 0
		}
	}

	kept := false
	switch {
	case paidSince >= 0:
		kept = paidSince >= p.PromisedAmount.Amount
	default:
		kept = scopedOutstanding <= 0 // no snapshot — fall back to zero-balance
	}

	switch {
	case kept:
		p.Status = PromiseStatusKept
		p.markResolved(now)
	case datePassed:
		p.Status = PromiseStatusBroken
		p.markResolved(now)
	case paidSince > 0:
		p.Status = PromiseStatusPartiallyKept // interim, still open
		p.touch(now)
	default:
		p.Status = PromiseStatusPending
	}
	return p.Status != prev
}

// MarkKept forces the promise to kept (an agent confirms payment manually).
func (p *PaymentPromise) MarkKept(by sharedDomain.ID, now time.Time) error {
	if p.IsTerminal() {
		return fmt.Errorf("promise is already %s", p.Status)
	}
	p.Status = PromiseStatusKept
	p.UpdatedBy = by
	p.markResolved(now)
	return nil
}

// Cancel voids the promise (wrong entry, renegotiated). Terminal.
func (p *PaymentPromise) Cancel(by sharedDomain.ID, now time.Time) error {
	if p.IsTerminal() {
		return fmt.Errorf("promise is already %s", p.Status)
	}
	p.Status = PromiseStatusCancelled
	p.UpdatedBy = by
	p.markResolved(now)
	return nil
}

func (p *PaymentPromise) markResolved(now time.Time) {
	t := now.UTC()
	p.ResolvedAt = &t
	p.touch(now)
}

func (p *PaymentPromise) touch(now time.Time) {
	p.UpdatedAt = now.UTC()
}

// dateOnlyUTC truncates a timestamp to its UTC calendar date (midnight UTC).
func dateOnlyUTC(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// PaymentPromiseRepository is the persistence port for payment promises
// (RLS-fenced pilot pool, implemented in infrastructure/repositories).
type PaymentPromiseRepository interface {
	Create(ctx context.Context, promise *PaymentPromise) error
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*PaymentPromise, error)
	// ListByRenter returns a renter's promises (optionally filtered to the given
	// statuses; empty = all), newest first, plus the total matching count.
	ListByRenter(ctx context.Context, tenantID, renterID sharedDomain.ID, statuses []PromiseStatus, limit, offset int) ([]*PaymentPromise, int64, error)
	// Update persists a mutated promise (status/resolution/edited fields).
	Update(ctx context.Context, promise *PaymentPromise) error
	// ListNonTerminal returns the tenant's pending/partially_kept promises for the
	// daily evaluation sweep.
	ListNonTerminal(ctx context.Context, tenantID sharedDomain.ID) ([]*PaymentPromise, error)
}
