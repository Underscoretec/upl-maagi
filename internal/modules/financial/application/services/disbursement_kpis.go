package services

import (
	"context"
	"fmt"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"time"
)

// ─── GetKPIAggregate (Financial Control Center, Build 2) ─────────────────────

// DisbursementKPIAggregate is the service-level aggregate backing the
// Financial Control Center's AmountToPay/Payables blocks (reporting's
// DisbursementKPIReader port). It mirrors the three "awaiting action" buckets
// disbursement_handler.go's GetKPIs computes handler-side (Pending Signature/
// Deposit/Confirmation), plus a Blocked bucket (status=failed)
// the handler route does not surface today.
//
// Phase 1 note (same caveat as the handler): computed by calling List once
// per status bucket with a page cap, not a single aggregate SQL query. A
// Phase-2 optimisation should push this into one query when the endpoint
// becomes a hot path (see disbursement_handler.go's GetKPIs comment).
type DisbursementKPIAggregate struct {
	PendingSignatureCount    int64
	PendingSignatureTotal    int64
	PendingDepositCount      int64
	PendingDepositTotal      int64
	PendingConfirmationCount int64
	PendingConfirmationTotal int64
	BlockedCount             int64
	BlockedTotal             int64
	Currency                 string

	// Financial Control Center Payables panel sub-counts (mockup page 31).
	// OwnersReadyCount/SuppliersReadyCount are the payee_type=owner/vendor
	// subsets of the SAME three "ready" buckets above (Draft/
	// PendingSignature/Deposited) — tallied from the rows already
	// fetched per bucket below, no extra List calls.
	// BatchesAwaitingApprovalCount is just PendingDepositCount by another
	// name: per this file's statusBuckets comment, each field counts rows
	// AWAITING the named action, so "PendingDepositCount" is the count of
	// rows currently in status=pending_signature — i.e. awaiting the next
	// approval/deposit step, which is what the mockup's "batches awaiting
	// approval" panel means (see disbursement_handler.go's GetKPIs bucket-
	// naming comment for the same awaiting-the-named-action convention).
	OwnersReadyCount             int64
	SuppliersReadyCount          int64
	BatchesAwaitingApprovalCount int64
}

// GetKPIAggregate computes the disbursement-pipeline KPI buckets for
// tenantID, UNBOUNDED by date (dateFrom/dateTo nil) — the pre-Control-Center-
// month-navigation behaviour every existing caller keeps. Delegates to
// GetKPIAggregateForPeriod; kept as its own method so callers outside the
// Financial Control Center (and existing tests) are unaffected by the period
// parameter added below.
func (s *DisbursementService) GetKPIAggregate(ctx context.Context, tenantID sharedDomain.ID) (*DisbursementKPIAggregate, error) {
	return s.GetKPIAggregateForPeriod(ctx, tenantID, nil, nil)
}

// GetKPIAggregateForPeriod is GetKPIAggregate, optionally bounded to
// [dateFrom, dateTo] (both nil = unbounded, identical to GetKPIAggregate).
// Added for the Financial Control Center's month-scoping fix (Fix 1,
// docs/proposals/agency/finance-control-center-and-clearance.md): the
// AmountToPay/Payables blocks need to reflect disbursements relevant to the
// SELECTED month, not an always-unbounded current queue. dateFrom/dateTo map
// onto domain.DisbursementFilters.DateFrom/DateTo — i.e. created_at, the
// disbursement's OWN creation date, which this increment treats as the
// "relevant date" (reference_period_start/end would be the other reading the
// task note allows; created_at is simpler and consistent with how List's
// existing filters already work — no new filter field needed).
func (s *DisbursementService) GetKPIAggregateForPeriod(ctx context.Context, tenantID sharedDomain.ID, dateFrom, dateTo *time.Time) (*DisbursementKPIAggregate, error) {
	agg := &DisbursementKPIAggregate{Currency: "XOF"}
	if s.summarizer != nil {
		return s.kpiAggregateFromSummary(ctx, tenantID, dateFrom, dateTo)
	}

	// The three "ready" statuses — disbursements awaiting any pending-action
	// stage, the same population AmountToPay/Payables.Ready is built from
	// (reporting's control_center_service.go). Used below to decide which
	// bucket's rows count toward Owners/SuppliersReadyCount.
	readyStatus := map[domain.DisbursementStatus]bool{
		domain.DisbursementStatusDraft:            true,
		domain.DisbursementStatusPendingSignature: true,
		domain.DisbursementStatusDeposited:        true,
	}

	statusBuckets := []struct {
		status domain.DisbursementStatus
		setFn  func(count, total int64)
	}{
		{domain.DisbursementStatusDraft, func(n, t int64) { agg.PendingSignatureCount, agg.PendingSignatureTotal = n, t }},
		{domain.DisbursementStatusPendingSignature, func(n, t int64) { agg.PendingDepositCount, agg.PendingDepositTotal = n, t }},
		{domain.DisbursementStatusDeposited, func(n, t int64) { agg.PendingConfirmationCount, agg.PendingConfirmationTotal = n, t }},
		{domain.DisbursementStatusFailed, func(n, t int64) { agg.BlockedCount, agg.BlockedTotal = n, t }},
	}

	var maxTotal int64
	for _, bucket := range statusBuckets {
		st := bucket.status
		filters := domain.DisbursementFilters{Status: &st, Page: 1, PageSize: 100, DateFrom: dateFrom, DateTo: dateTo}
		items, total, err := s.List(ctx, filters, tenantID)
		if err != nil {
			return nil, fmt.Errorf("disbursement KPI aggregate (status=%s): %w", st, err)
		}
		var bucketTotal int64
		for _, d := range items {
			bucketTotal += d.Amount.Amount
			if d.Amount.Amount > maxTotal {
				maxTotal = d.Amount.Amount
				if d.Amount.Currency != "" {
					agg.Currency = d.Amount.Currency
				}
			}
			if readyStatus[st] {
				switch d.PayeeType {
				case domain.PayeeTypeOwner:
					agg.OwnersReadyCount++
				case domain.PayeeTypeVendor:
					agg.SuppliersReadyCount++
				}
			}
		}
		bucket.setFn(total, bucketTotal)
	}
	agg.BatchesAwaitingApprovalCount = agg.PendingDepositCount

	return agg, nil
}

// kpiAggregateFromSummary is GetKPIAggregateForPeriod from one aggregate query: exact whatever the
// number of disbursements.
func (s *DisbursementService) kpiAggregateFromSummary(ctx context.Context, tenantID sharedDomain.ID, dateFrom, dateTo *time.Time) (*DisbursementKPIAggregate, error) {
	agg := &DisbursementKPIAggregate{Currency: "XOF"}
	rows, err := s.summarizer.Summarize(ctx, domain.DisbursementFilters{DateFrom: dateFrom, DateTo: dateTo}, tenantID)
	if err != nil {
		return nil, fmt.Errorf("disbursement KPI aggregate: %w", err)
	}
	var biggest int64
	for _, r := range rows {
		ready := true
		switch domain.DisbursementStatus(r.Status) {
		case domain.DisbursementStatusDraft:
			agg.PendingSignatureCount += r.Count
			agg.PendingSignatureTotal += r.Total
		case domain.DisbursementStatusPendingSignature:
			agg.PendingDepositCount += r.Count
			agg.PendingDepositTotal += r.Total
		case domain.DisbursementStatusDeposited:
			agg.PendingConfirmationCount += r.Count
			agg.PendingConfirmationTotal += r.Total
		case domain.DisbursementStatusFailed:
			agg.BlockedCount += r.Count
			agg.BlockedTotal += r.Total
			ready = false
		default:
			ready = false
		}
		if ready {
			switch domain.PayeeType(r.PayeeType) {
			case domain.PayeeTypeOwner:
				agg.OwnersReadyCount += r.Count
			case domain.PayeeTypeVendor:
				agg.SuppliersReadyCount += r.Count
			}
		}
		if r.Total > biggest && r.Currency != "" {
			biggest, agg.Currency = r.Total, r.Currency
		}
	}
	agg.BatchesAwaitingApprovalCount = agg.PendingDepositCount
	return agg, nil
}
