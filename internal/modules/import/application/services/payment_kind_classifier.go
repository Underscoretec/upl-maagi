package services

import (
	"context"
	"strings"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// PaymentKind is the local mirror of rentalDomain.PaymentKind used at the
// import boundary. Keeping the type local avoids forcing the import layer to
// import the rental domain just to read the classifier's output.
type PaymentKind string

const (
	KindFirstPayment PaymentKind = "first_payment"
	KindRecurring    PaymentKind = "recurring"
)

// ClassificationReason explains why the classifier picked a particular kind.
// Surfaced in the import summary so the operator can audit drift between
// explicit tagging and the heuristic fallback.
type ClassificationReason string

const (
	// ReasonExplicitColumn — the CSV row carried a non-empty payment_kind
	// column. The strongest signal; bypasses the heuristic decision tree.
	ReasonExplicitColumn ClassificationReason = "explicit_column"

	// ReasonLeaseHasNoFirstPaymentYet — auto-detect concluded the row is
	// the first payment for this lease (no first_payment row exists AND
	// this is the chronologically-first row for the lease in the batch).
	ReasonLeaseHasNoFirstPaymentYet ClassificationReason = "lease_has_no_first_payment_yet"

	// ReasonDefaultRecurring — auto-detect concluded the row is recurring
	// (a first_payment row exists OR this is a subsequent chronological
	// row for the lease in the batch).
	ReasonDefaultRecurring ClassificationReason = "default_recurring"
)

// ClassificationInput is what the classifier needs from a single CSV row.
// Pre-sorted ordering within the batch is the responsibility of the caller
// (the import processor) — the classifier doesn't sort.
type ClassificationInput struct {
	// LeaseID is the resolved lease for this row.
	LeaseID sharedDomain.ID

	// TenantID is the importing tenant.
	TenantID sharedDomain.ID

	// PaidAt is the receipt date (Payment_Date / paid_date column).
	PaidAt time.Time

	// ExplicitPaymentKind is the value from the CSV's optional `payment_kind`
	// column. Empty string when the column is absent or the cell is blank.
	// "first_payment" / "recurring" are the only valid non-empty values
	// (validation upstream); the classifier treats anything else as empty.
	ExplicitPaymentKind string
}

// ClassificationResult is what the classifier returns for one row.
type ClassificationResult struct {
	Kind   PaymentKind
	Reason ClassificationReason
}

// PaymentKindClassifier decides whether a CSV row should be routed to the
// first-payment branch (composition validator + multi-installment handler)
// or the recurring branch (10-step matcher algorithm). Pure decision logic
// over a per-row lookup; the caller writes the resulting application(s)
// inside its own transaction.
//
// See proposal §9.1 for the full decision tree (Appendix F + §9.1.3).
type PaymentKindClassifier struct {
	rentPayments rentalDomain.RentPaymentRepository

	// firstSeen tracks the lease IDs the classifier has already encountered
	// in the current batch. The first row for a lease (sorted by paid_at)
	// is the candidate for the "first chronological row" heuristic; every
	// subsequent row is automatically routed to recurring unless it carries
	// an explicit payment_kind override.
	//
	// Per-classifier state, not per-method, so a single classifier instance
	// per import job tracks the whole batch. Reset implicitly via instance
	// reuse across jobs — callers should create one per job.
	firstSeen map[sharedDomain.ID]bool
}

// NewPaymentKindClassifier constructs a classifier. Pass the
// RentPaymentRepository so the classifier can look up the lease's existing
// first-payment row (Phase 1 added FindFirstPaymentByLease).
func NewPaymentKindClassifier(rentPayments rentalDomain.RentPaymentRepository) *PaymentKindClassifier {
	return &PaymentKindClassifier{
		rentPayments: rentPayments,
		firstSeen:    map[sharedDomain.ID]bool{},
	}
}

// Classify decides the kind for one row. Caller MUST pre-sort batch rows by
// (lease_id, paid_at ASC) before iterating — the "first chronological row"
// signal depends on that ordering.
//
// The classifier records that it has seen this lease as a side effect.
// Subsequent calls with the same LeaseID treat the row as a subsequent one,
// regardless of paid_at, unless the row carries an explicit override.
func (c *PaymentKindClassifier) Classify(ctx context.Context, in ClassificationInput) (ClassificationResult, error) {
	// 1) Explicit column wins.
	explicit := strings.TrimSpace(in.ExplicitPaymentKind)
	if explicit != "" {
		switch PaymentKind(explicit) {
		case KindFirstPayment:
			c.firstSeen[in.LeaseID] = true
			return ClassificationResult{Kind: KindFirstPayment, Reason: ReasonExplicitColumn}, nil
		case KindRecurring:
			c.firstSeen[in.LeaseID] = true
			return ClassificationResult{Kind: KindRecurring, Reason: ReasonExplicitColumn}, nil
		}
		// Unknown explicit value → fall through to heuristic so the row
		// still gets classified. The validator upstream should reject these
		// before they reach here, but defend in depth.
	}

	// 2) Auto-detect: has this lease seen any row in this batch yet?
	if c.firstSeen[in.LeaseID] {
		// Not the first chronological row for the lease → recurring.
		return ClassificationResult{Kind: KindRecurring, Reason: ReasonDefaultRecurring}, nil
	}

	// 3) First time we've seen this lease in the batch. Does it already
	//    have a persisted first-payment row from a previous import or
	//    from lease creation?
	existing, err := c.rentPayments.FindFirstPaymentByLease(ctx, in.LeaseID, in.TenantID)
	if err != nil {
		return ClassificationResult{}, err
	}
	c.firstSeen[in.LeaseID] = true
	if existing != nil {
		// First-payment row already exists — this CSV row is recurring.
		return ClassificationResult{Kind: KindRecurring, Reason: ReasonDefaultRecurring}, nil
	}

	// 4) No first-payment row exists AND this is the first chronological
	//    row for the lease → classify as first_payment.
	return ClassificationResult{Kind: KindFirstPayment, Reason: ReasonLeaseHasNoFirstPaymentYet}, nil
}

// ResetBatchState clears the per-batch first-seen tracking. Use between
// distinct import jobs when reusing a classifier instance.
func (c *PaymentKindClassifier) ResetBatchState() {
	c.firstSeen = map[sharedDomain.ID]bool{}
}
