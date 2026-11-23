package services

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// control_center_statements.go — Financial Control Center, Increment 2
// (statements status, read-only). Mirrors control_center_deadlines.go's
// shape: one narrow, consumer-owned port + a nil-safe build method.
//
// OWNER statements carry a review-lifecycle status
// (ownerDomain.OwnerStatementStatus, internal/modules/owner/domain/financial.go)
// — the adapter (cmd/api/bootstrap/modules/control_center_statements_adapter.go)
// buckets the current month's owner statements into verified/to-correct/error
// counts. Discarded/cancelled/superseded statements are dead ends — not
// verified, not actionable, not an error — and are excluded from all three
// buckets; see that adapter for the exact status->bucket mapping.
//
// RENTER statements (financial.renter_statements) have NO status column, and
// no delivery-status signal exists anywhere in the codebase today (no
// documents-module delivery tracking keyed to the generated avis — confirmed
// by grepping internal/modules/documents for DeliveryStatus/delivered_at/
// document_deliveries: no matches). So only a period TOTAL is surfaced here;
// RenterDelivered/RenterErrors stay at 0 until a delivery signal exists —
// TODO(control-center): populate once renter-statement delivery tracking
// ships (documents-module delivery status, or a dedicated column).

// ControlCenterStatementsStatus is the Control Center's "statements status"
// block: owner-statement review outcomes + renter-statement totals for the
// current month.
type ControlCenterStatementsStatus struct {
	OwnerVerified  int `json:"owner_verified"`
	OwnerToCorrect int `json:"owner_to_correct"`
	OwnerErrors    int `json:"owner_errors"`

	// RenterTotal is the only populated renter field this increment — see this
	// file's header comment for why RenterDelivered/RenterErrors stay at 0.
	RenterTotal     int `json:"renter_total"`
	RenterDelivered int `json:"renter_delivered"`
	RenterErrors    int `json:"renter_errors"`
}

// StatementsStatusReader is the Control Center's consumer-owned port over the
// owner module's period-scoped statement read (OwnerStatementService.
// GetStatementsByPeriod) and financial's renter-statement count (a new
// RenterStatementRepository.CountForPeriod method — the smallest addition
// that answers "how many statements this month", mirroring KPIReader.
// SumActiveLeaseRentForPeriod's "one small reader method" precedent).
// Satisfied by a single adapter combining both (wired from
// financial_startup.go, which starts after both Owner and Financial — see
// that adapter's doc comment).
type StatementsStatusReader interface {
	GetStatementsStatus(ctx context.Context, tenantID domain.ID, periodStart, periodEnd time.Time) (ControlCenterStatementsStatus, error)
}

// SetStatementsStatusReader sets the statements-status source for the Control
// Center's Statements block. Optional — if nil, the block defaults to zero
// values.
func (s *KPITrackerService) SetStatementsStatusReader(reader StatementsStatusReader) {
	s.statementsReader = reader
}

// buildControlCenterStatements fetches the statements-status block for the
// requested period (periodFrom/periodTo — the SAME window GetControlCenter
// resolved via resolveControlCenterMonth for reconciled_receipts/
// expected_income, so Statements always reflects the requested ?month=).
// Nil-safe/best-effort: an unwired reader or a failing read leaves the block
// at its zero value rather than failing the whole aggregation, matching
// every other optional Control Center block.
func (s *KPITrackerService) buildControlCenterStatements(ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time) ControlCenterStatementsStatus {
	if s.statementsReader == nil {
		return ControlCenterStatementsStatus{}
	}
	status, err := s.statementsReader.GetStatementsStatus(ctx, tenantID, periodFrom, periodTo)
	if err != nil {
		return ControlCenterStatementsStatus{}
	}
	return status
}
