package services

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"maagi/internal/shared/domain"
)

// control_center_service.go — Financial Control Center aggregation (Build 2,
// docs/proposals/agency/finance-control-center-and-clearance.md §4). Hangs
// off KPITrackerService so GetControlCenter reuses the reader/
// financialViewChecker already wired for GetAgencyOverview
// (agency_overview_service.go), plus the two narrow ports in
// control_center_ports.go over financial's existing Collections/Disbursement
// KPI reads. ExpectedIncome's reader method is KPIReader.
// SumActiveLeaseRentForPeriod (kpi_reader.go) — see its doc comment and this
// file's Fix 2 comments below; it replaced an earlier SumIssuedInvoicesForPeriod
// implementation (which summed invoices ISSUED in the period rather than
// expected rent from active leases).
//
// First-increment scope (proposal §4): the aggregator over REUSED sources +
// one new query + two derived, no-new-table blocks (cycle stepper, priority
// exceptions). Explicitly DEFERRED (see the proposal's "Out of scope"):
//   - Month-end close checklist — no entity exists yet (net-new build).
//   - Renter-statement status — financial.renter_statements has no status
//     column (net-new).
//   - Upcoming deadlines calendar — messaging.tenant_schedules exists but
//     isn't wired into this response this increment.
//   - KPI-snapshot/trend feed — SKIPPED (not just deferred): PgxKPISnapshotStore
//     .UpsertDaily REPLACES the day's metrics JSONB wholesale
//     (kpi_snapshot_store.go:50, `metrics = EXCLUDED.metrics`), it does not
//     merge keys. Wiring a second independent caller (this service) against
//     the same (tenant, captured_on) row as GetAgencyOverview's buildKPITrends
//     would make whichever of the two endpoints is hit LAST in a given day
//     silently wipe out the other's snapshot keys for that day. Fixing that
//     needs either a merge-aware UpsertDaily or per-namespace snapshot rows —
//     out of scope for this increment per the task's "skip if it balloons
//     scope" guidance.

// ErrControlCenterAccessDenied is returned by GetControlCenter when userID
// lacks financial:view. Unlike GetAgencyOverview (which has a generic,
// permission-free subset — portfolio/leasing/mandates — alongside one gated
// financial_cycle sub-block), the Control Center IS a financial cockpit top
// to bottom: there is no non-financial subset worth returning. So the whole
// response is gated, not just one block, and a missing/unwired
// financialViewChecker also denies (fail-closed, matching
// FinancialViewChecker's doc comment).
var ErrControlCenterAccessDenied = errors.New("control center: caller lacks financial:view")

// ControlCenterMoneyKPI is one money+count KPI bucket (minor units),
// mirroring financial's CollectionsMoneyKPI / DisbursementKPIResponse bucket
// shape (collections_service.go:99, disbursement_dto.go:137-149).
type ControlCenterMoneyKPI struct {
	Amount   int64  `json:"amount"`
	Count    int    `json:"count"`
	Currency string `json:"currency"`
}

// ControlCenterReconciledReceipts bundles the period's reconciled-receipts
// amount/count with its OWN collection rate (0-100): RatePercent =
// reconciled.Amount / ExpectedIncome.Amount * 100 (Fix 2,
// finance-control-center-and-clearance.md — guarded against a zero
// ExpectedIncome). Previously this reused the tenant-wide, period-agnostic
// CollectionRateReader (shared with Home/Overview's financial_cycle block);
// that reader is no longer consulted here so the card's "X% of expected"
// label is internally consistent with the ExpectedIncome figure shown right
// next to it.
type ControlCenterReconciledReceipts struct {
	Amount      int64   `json:"amount"`
	Count       int     `json:"count"`
	Currency    string  `json:"currency"`
	RatePercent float64 `json:"rate_percent"`
}

// ControlCenterPayables is the "payables to prepare" operational breakdown.
// Ready is the same population as AmountToPay (disbursements awaiting any of
// the four pending-action stages); Blocked is status=failed. The mockup's
// "batches" bucket referred to by the dormant owner wave-batch feature
// (payment_batch_service.go / payment_batch_summary_reader.go:89) is still
// explicitly out of scope (proposal §6, F2b-A) — BatchesAwaitingApproval
// below is NOT that feature; it is simply the count of disbursements
// currently in status=pending_signature (i.e. awaiting the next
// signature/approval step — see DisbursementKPISummary's doc comment), the
// cheapest honest reading of the mockup's "batches awaiting approval" panel
// without that dormant feature.
//
// All three sub-counts are scoped to the SAME selected-month window as the
// rest of the Control Center (Fix 1, finance-control-center-and-clearance.md):
// disbursements whose created_at falls in [periodFrom, periodTo] — current
// month = month-to-date, past month = that full calendar month.
type ControlCenterPayables struct {
	Ready   ControlCenterMoneyKPI `json:"ready"`
	Blocked ControlCenterMoneyKPI `json:"blocked"`

	// OwnersReady/SuppliersReady are the owner-payee/vendor-payee subsets of
	// Ready's population (disbursements in draft/pending_signature/deposited/
	// confirmed). BatchesAwaitingApproval is the status=pending_signature
	// subset of Ready alone (see struct doc comment above).
	OwnersReady             int `json:"owners_ready"`
	SuppliersReady          int `json:"suppliers_ready"`
	BatchesAwaitingApproval int `json:"batches_awaiting_approval"`
}

// ControlCenterReceivables is the "receivables to finalize" operational
// breakdown.
//
// ToMatch/ToProcess reuse the Collections workspace's existing header-KPI
// buckets (ToBeMatched/InTransit — both UNBOUNDED current-queue snapshots per
// collections.sql's header comment: that query never filters them by
// period). ToReconcile/AwaitingReconciliation both reuse
// OverviewCounts.TransactionsToReconcile (kpi_reader.go:215) — also an
// unbounded current-queue count (the reconciliation sweeper's stuck-pending
// signal), the same metric Home/Overview's financial_cycle block surfaces.
// AwaitingReconciliation is additive (mockup page 31's exact label);
// ToReconcile is kept for backward compatibility with any existing caller.
//
// ToMatch/ToReconcile/AwaitingReconciliation remain current-queue snapshots
// (unbounded by the requested ?month=) — Fix 1 scoped FundsInTransit/
// AmountToPay-Payables/Exceptions/UpcomingDeadlines to the selected month, but
// left these three as-is (out of that fix's explicit scope). ToProcess is
// DERIVED from FundsInTransit's InTransitCount (see GetControlCenter below),
// so it IS now scoped to the selected month as a side effect of Fix 1 — it is
// no longer a current-queue snapshot despite sharing this struct.
type ControlCenterReceivables struct {
	ToMatch     ControlCenterMoneyKPI `json:"to_match"`
	ToReconcile int                   `json:"to_reconcile"`

	ToProcess              int `json:"to_process"`
	AwaitingReconciliation int `json:"awaiting_reconciliation"`
}

// ControlCenterCycleStep is one step of the derived, no-period-lock 6-step
// collection-to-disbursement cycle stepper. It is recomputed from the same
// counts composed above on every read — no persisted checklist/state (that is
// the explicitly-deferred month-end-close checklist, a different concept).
// Done reports whether the step's underlying queue is empty; Count is the
// remaining item count for that step (0 when Done).
type ControlCenterCycleStep struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Done  bool   `json:"done"`
	Count int    `json:"count"`
}

// ControlCenterException is one row in the priority-exceptions table (mockup
// PMS_Dashboard_Positioning page 31) — REAL rows (not KPI-bucket totals)
// aggregated across two sources, newest/most-overdue first, capped at
// controlCenterExceptionsCap:
//   - Collections' "exceptions" tab (flagged + failed/disputed incoming
//     payments) via CollectionsKPIReader.GetCollectionsExceptions.
//   - Blocked (status=failed) owner/vendor disbursements via
//     DisbursementKPIReader.GetBlockedDisbursements.
//
// See buildControlCenterExceptions for the exact Type -> Description/Action/
// LinkTarget mapping. Both sources are current-queue reads — this block is
// unaffected by the requested ?month=.
type ControlCenterException struct {
	// Type is "receipt" | "fund_transfer" | "owner_payment" | "supplier_invoice"
	// — a stable code the FRONTEND localizes from (per repo convention: the
	// backend returns codes, not localized text — see Description below for
	// the plain-English fallback this increment ships instead of i18n keys).
	Type string `json:"type"`
	// Description is a short, plain-English (not yet i18n-keyed) label for
	// the exception row, derived from Type.
	Description string `json:"description"`
	// Amount carries the exception's own currency (the payment's or
	// disbursement's), not the tenant-wide fallback currency used elsewhere.
	Amount domain.Money `json:"amount"`
	// Responsible is the payer (collections) or payee (disbursements)
	// display name, best-effort.
	Responsible string `json:"responsible"`
	// SLA is a human string: "Pending" when not yet overdue, else
	// "N day(s) overdue" — derived from the source row's date/time.
	SLA string `json:"sla"`
	// Action is one of: process | match | resolve | approve | view — the
	// FE's suggested next action for this row.
	Action string `json:"action"`
	// LinkTarget is the FE route this row drills into, e.g.
	// "collections?tab=exceptions" or "payment-center?tab=blocked".
	LinkTarget string `json:"link_target"`
}

// controlCenterExceptionsCap bounds the priority-exceptions table to the
// top ~10 rows (newest/most-overdue first) per the mockup — ExceptionsCount
// still reports the TRUE total across both sources, which may exceed this.
const controlCenterExceptionsCap = 10

// ControlCenterResponse is the response for GET /api/v1/reporting/control-center.
type ControlCenterResponse struct {
	AmountToPay        ControlCenterMoneyKPI           `json:"amount_to_pay"`
	FundsInTransit     ControlCenterMoneyKPI           `json:"funds_in_transit"`
	ReconciledReceipts ControlCenterReconciledReceipts `json:"reconciled_receipts"`
	// ExpectedIncome (Fix 2, finance-control-center-and-clearance.md) is the
	// expected rent for the selected month from ACTIVE rental.leases (Σ
	// monthly_rent for leases active during the period) — NOT a sum of
	// invoices actually issued, which reads 0 in months nothing was billed
	// yet. See KPIReader.SumActiveLeaseRentForPeriod.
	ExpectedIncome domain.Money             `json:"expected_income"`
	Receivables    ControlCenterReceivables `json:"receivables"`
	Payables           ControlCenterPayables           `json:"payables"`
	CycleStepper       []ControlCenterCycleStep        `json:"cycle_stepper"`
	Exceptions         []ControlCenterException        `json:"exceptions"`
	ExceptionsCount    int                             `json:"exceptions_count"`

	// UpcomingDeadlines — Increment 1 (control_center_deadlines.go). Empty
	// (not nil) when DeadlinesReader is unwired.
	UpcomingDeadlines []ControlCenterDeadline `json:"upcoming_deadlines"`
	// Statements — Increment 2 (control_center_statements.go).
	Statements ControlCenterStatementsStatus `json:"statements"`
	// MonthEndClose — Increment 3 (control_center_month_end_close.go).
	MonthEndClose ControlCenterMonthEndClose `json:"month_end_close"`

	// IsCurrentMonth is false when the caller passed an explicit ?month=
	// other than the current calendar month. As of Fix 1
	// (finance-control-center-and-clearance.md) the WHOLE response — including
	// FundsInTransit, AmountToPay/Payables, Exceptions, and UpcomingDeadlines,
	// which used to be always-"as of now" current-queue reads — is scoped to
	// the requested month (current month = month-to-date, past month = that
	// full calendar month). IsCurrentMonth is kept only as a convenience flag
	// (so the FE can label the period "this month" vs. a specific past month);
	// it no longer caveats any block as historically unreconstructable.
	// Receivables.ToMatch/ToReconcile/AwaitingReconciliation remain current-
	// queue snapshots — see ControlCenterReceivables' doc comment.
	IsCurrentMonth bool `json:"is_current_month"`

	LastUpdated time.Time `json:"last_updated"`
}

// SetCollectionsKPIReader sets the Collections-KPI source for the Control
// Center's AmountToPay/FundsInTransit/ReconciledReceipts/Receivables.ToMatch
// blocks. Optional — if nil, those blocks default to zero.
func (s *KPITrackerService) SetCollectionsKPIReader(reader CollectionsKPIReader) {
	s.collectionsKPIReader = reader
}

// SetDisbursementKPIReader sets the disbursement-pipeline KPI source for the
// Control Center's AmountToPay/Payables blocks. Optional — if nil, those
// blocks default to zero.
func (s *KPITrackerService) SetDisbursementKPIReader(reader DisbursementKPIReader) {
	s.disbursementKPIReader = reader
}

// resolveControlCenterMonth resolves the Control Center's PERIOD-based
// blocks' window for the requested month (the handler's ?month=YYYY-MM,
// first-of-month UTC; the zero time.Time means "no month requested" — i.e.
// the handler received no/an invalid ?month=).
//
// For the current calendar month this returns [first-of-month, now) —
// month-to-date — EXACTLY matching the pre-month-navigation behavior
// (mirrors CollectionsService.resolveKPIPeriod's no-explicit-dates default),
// so existing callers that never pass a month see no behavior change.
//
// For any OTHER month (always a past month in practice — the handler has no
// way to request a future month's data that would make sense) this returns
// the FULL calendar month [first, last-instant]. isCurrentMonth reports
// which case applied; see ControlCenterResponse.IsCurrentMonth's doc comment
// for which blocks this affects.
func resolveControlCenterMonth(month time.Time) (periodFrom, periodTo time.Time, isCurrentMonth bool) {
	now := time.Now().UTC()
	target := now
	if !month.IsZero() {
		target = month.UTC()
	}
	from := time.Date(target.Year(), target.Month(), 1, 0, 0, 0, 0, time.UTC)
	isCurrent := from.Year() == now.Year() && from.Month() == now.Month()
	to := from.AddDate(0, 1, 0).Add(-time.Nanosecond)
	if isCurrent {
		to = now
	}
	return from, to, isCurrent
}

// GetControlCenter assembles the Financial Control Center cockpit: amount to
// pay, funds in transit, reconciled receipts (+ collection rate), expected
// rental income, receivables/payables to finalize, a derived 6-step cycle
// stepper, and a cross-type priority-exceptions queue. The WHOLE response
// requires financial:view — see ErrControlCenterAccessDenied.
//
// month selects the window (see resolveControlCenterMonth) for EVERY block —
// pass the zero time.Time for "current month" (the pre-month-navigation
// default — every existing caller keeps working unchanged). As of Fix 1
// (finance-control-center-and-clearance.md) this includes FundsInTransit,
// AmountToPay/Payables, Exceptions, and UpcomingDeadlines, which used to be
// always-"as of now" current-queue reads. Receivables.ToMatch/ToReconcile/
// AwaitingReconciliation remain current-queue snapshots — see
// ControlCenterReceivables' doc comment.
func (s *KPITrackerService) GetControlCenter(ctx context.Context, tenantID, userID domain.ID, month time.Time) (*ControlCenterResponse, error) {
	if s.financialViewChecker == nil || !s.financialViewChecker.CanViewFinancials(ctx, userID) {
		return nil, ErrControlCenterAccessDenied
	}

	periodFrom, periodTo, isCurrentMonth := resolveControlCenterMonth(month)
	response := &ControlCenterResponse{LastUpdated: time.Now(), IsCurrentMonth: isCurrentMonth}

	// Collections (F2a reuse) — funds-in-transit, reconciled receipts,
	// receivables-to-match. Nil-safe/best-effort: an unwired reader or a
	// failing read leaves these blocks at zero rather than failing the whole
	// aggregation (matching GetAgencyOverview's degrade-gracefully pattern).
	var collections CollectionsKPISummary
	if s.collectionsKPIReader != nil {
		if c, err := s.collectionsKPIReader.GetCollectionsKPIs(ctx, tenantID, periodFrom, periodTo); err == nil {
			collections = c
		}
	}

	// Disbursements — amount to pay (owners+suppliers) + payables breakdown,
	// scoped to the SAME [periodFrom, periodTo] window (Fix 1).
	var disb DisbursementKPISummary
	if s.disbursementKPIReader != nil {
		if d, err := s.disbursementKPIReader.GetDisbursementKPIs(ctx, tenantID, periodFrom, periodTo); err == nil {
			disb = d
		}
	}

	// Resolve one tenant-wide display currency so every block shows something
	// sane even when its own source is unwired/empty (both Collections and
	// Disbursements should normally agree on the tenant's currency; prefer
	// whichever side actually reported one, defaulting to XOF).
	currency := "XOF"
	if collections.Currency != "" {
		currency = collections.Currency
	}
	if disb.Currency != "" {
		currency = disb.Currency
	}

	response.FundsInTransit = ControlCenterMoneyKPI{
		Amount: collections.InTransitAmount, Count: int(collections.InTransitCount), Currency: currency,
	}
	response.ReconciledReceipts = ControlCenterReconciledReceipts{
		Amount: collections.ReconciledAmount, Count: int(collections.ReconciledCount), Currency: currency,
	}
	response.Receivables.ToMatch = ControlCenterMoneyKPI{
		Amount: collections.ToBeMatchedAmount, Count: int(collections.ToBeMatchedCount), Currency: currency,
	}
	// ToProcess reuses the SAME InTransit bucket FundsInTransit is built from
	// above — "incoming payments pending processing" (staged async methods,
	// not yet cleared) is exactly collections.InTransitCount's definition.
	response.Receivables.ToProcess = int(collections.InTransitCount)

	// Receivables to finalize — TransactionsToReconcile reuses the existing
	// OverviewCounts aggregate (same metric Home/Overview's financial_cycle
	// block surfaces as TransactionsToReconcile).
	if overviewCounts, err := s.reader.OverviewCounts(ctx, tenantID); err == nil && overviewCounts != nil {
		response.Receivables.ToReconcile = int(overviewCounts.TransactionsToReconcile)
		response.Receivables.AwaitingReconciliation = response.Receivables.ToReconcile
	}

	readyCount := int(disb.PendingSignatureCount + disb.PendingDepositCount + disb.PendingConfirmationCount + disb.PendingValidationCount)
	readyAmount := disb.PendingSignatureTotal + disb.PendingDepositTotal + disb.PendingConfirmationTotal + disb.PendingValidationTotal
	response.AmountToPay = ControlCenterMoneyKPI{Amount: readyAmount, Count: readyCount, Currency: currency}
	response.Payables = ControlCenterPayables{
		Ready:                   response.AmountToPay,
		Blocked:                 ControlCenterMoneyKPI{Amount: disb.BlockedTotal, Count: int(disb.BlockedCount), Currency: currency},
		OwnersReady:             int(disb.OwnersReadyCount),
		SuppliersReady:          int(disb.SuppliersReadyCount),
		BatchesAwaitingApproval: int(disb.BatchesAwaitingApprovalCount),
	}

	// Expected rental income (Fix 2, finance-control-center-and-clearance.md)
	// — Σ monthly_rent of rental.leases ACTIVE during [periodFrom, periodTo]
	// (KPIReader.SumActiveLeaseRentForPeriod, kpi_reader.go), NOT a sum of
	// invoices actually issued (that read 0 in any month nothing had been
	// billed yet, even with a full active portfolio). Nil-safe: a query
	// error defaults to zero in the tenant's resolved currency rather than
	// failing the whole aggregation.
	if amount, curr, err := s.reader.SumActiveLeaseRentForPeriod(ctx, tenantID, periodFrom, periodTo); err == nil {
		response.ExpectedIncome = domain.Money{Amount: amount, Currency: curr}
	} else {
		response.ExpectedIncome = domain.Money{Amount: 0, Currency: currency}
	}

	// Reconciled-receipts collection rate (Fix 2) — reconciled / expected *
	// 100, guarded against a zero ExpectedIncome (no active leases this
	// period / unwired reader) rather than dividing by zero.
	if response.ExpectedIncome.Amount > 0 {
		response.ReconciledReceipts.RatePercent =
			float64(response.ReconciledReceipts.Amount) / float64(response.ExpectedIncome.Amount) * 100
	}

	response.CycleStepper = buildControlCenterCycleStepper(response)

	// Priority-exceptions queue — REAL rows from two sources, both scoped to
	// [periodFrom, periodTo] (Fix 1), nil-safe/best-effort per source (an
	// unwired reader or a failing read contributes nothing, never fails the
	// whole aggregation).
	var collectionsExceptions []ControlCenterExceptionItem
	collectionsExceptionsTotal := 0
	if s.collectionsKPIReader != nil {
		if items, total, err := s.collectionsKPIReader.GetCollectionsExceptions(ctx, tenantID, periodFrom, periodTo, controlCenterExceptionsCap); err == nil {
			collectionsExceptions, collectionsExceptionsTotal = items, total
		}
	}
	var blockedDisbursements []ControlCenterExceptionItem
	blockedDisbursementsTotal := 0
	if s.disbursementKPIReader != nil {
		if items, total, err := s.disbursementKPIReader.GetBlockedDisbursements(ctx, tenantID, periodFrom, periodTo, controlCenterExceptionsCap); err == nil {
			blockedDisbursements, blockedDisbursementsTotal = items, total
		}
	}
	response.Exceptions = buildControlCenterExceptions(collectionsExceptions, blockedDisbursements, currency)
	response.ExceptionsCount = collectionsExceptionsTotal + blockedDisbursementsTotal

	// Increment 1 — upcoming deadlines (reused scheduling calendar reads),
	// scoped to the SAME [periodFrom, periodTo] window (Fix 1) rather than a
	// fixed rolling "next 30 days" window.
	response.UpcomingDeadlines = s.buildControlCenterDeadlines(ctx, tenantID, periodFrom, periodTo)

	// Increment 2 — statements status (owner review/delivery + renter totals),
	// scoped to the SAME requested-month period as reconciled_receipts/
	// expected_income above.
	response.Statements = s.buildControlCenterStatements(ctx, tenantID, periodFrom, periodTo)

	// Increment 3 — month-end close checklist, for the requested month
	// (periodFrom is always first-of-month — see resolveControlCenterMonth).
	// Built LAST: its auto-derived task states read off the blocks already
	// assembled above (exceptions, payables, expected income, receivables).
	response.MonthEndClose = s.buildControlCenterMonthEndClose(ctx, tenantID, periodFrom, response)

	return response, nil
}

// buildControlCenterCycleStepper derives the 6-step collection-to-
// disbursement cycle view from the blocks already composed on response. No
// persisted state, no period lock — a step is "done" when its underlying
// queue is empty for the CURRENT read, so the stepper can move backwards
// (e.g. a new pending payment reopens "receipts cleared") between calls.
// That is intentional: it is a live operational view, not a month-end
// checklist (the explicitly-deferred, stateful concept).
func buildControlCenterCycleStepper(r *ControlCenterResponse) []ControlCenterCycleStep {
	issuedCount := 0
	if r.ExpectedIncome.Amount == 0 {
		issuedCount = 1
	}
	return []ControlCenterCycleStep{
		{Key: "invoices_issued", Label: "Invoices issued", Done: r.ExpectedIncome.Amount > 0, Count: issuedCount},
		{Key: "receipts_received", Label: "Receipts received", Done: r.ReconciledReceipts.Count > 0 || r.FundsInTransit.Count > 0, Count: 0},
		{Key: "funds_cleared", Label: "Funds cleared (no transit)", Done: r.FundsInTransit.Count == 0, Count: r.FundsInTransit.Count},
		{Key: "receipts_matched", Label: "Receipts matched", Done: r.Receivables.ToMatch.Count == 0, Count: r.Receivables.ToMatch.Count},
		{Key: "payables_prepared", Label: "Payables prepared", Done: r.Payables.Ready.Count == 0, Count: r.Payables.Ready.Count},
		{Key: "payables_paid", Label: "Payables cleared (no blocked)", Done: r.Payables.Blocked.Count == 0, Count: r.Payables.Blocked.Count},
	}
}

// buildControlCenterExceptions merges the two REAL exception sources
// (collections + blocked disbursements) into one priority-exceptions table,
// sorted OLDEST-OccurredAt-first (most overdue first — the natural
// operational priority for an unresolved-items queue) and capped at
// controlCenterExceptionsCap. fallbackCurrency is used only when a source
// row carries no currency of its own (should not normally happen).
func buildControlCenterExceptions(collectionsItems, blockedItems []ControlCenterExceptionItem, fallbackCurrency string) []ControlCenterException {
	all := make([]ControlCenterExceptionItem, 0, len(collectionsItems)+len(blockedItems))
	all = append(all, collectionsItems...)
	all = append(all, blockedItems...)
	sort.Slice(all, func(i, j int) bool { return all[i].OccurredAt.Before(all[j].OccurredAt) })

	now := time.Now().UTC()
	limit := controlCenterExceptionsCap
	if len(all) < limit {
		limit = len(all)
	}
	exceptions := make([]ControlCenterException, 0, limit)
	for _, item := range all[:limit] {
		currency := item.Currency
		if currency == "" {
			currency = fallbackCurrency
		}
		description, action, linkTarget := controlCenterExceptionPresentation(item.Type)
		exceptions = append(exceptions, ControlCenterException{
			Type:        item.Type,
			Description: description,
			Amount:      domain.Money{Amount: item.Amount, Currency: currency},
			Responsible: item.Responsible,
			SLA:         formatControlCenterSLA(item.OccurredAt, now),
			Action:      action,
			LinkTarget:  linkTarget,
		})
	}
	return exceptions
}

// controlCenterExceptionPresentation maps an exception item's Type to its
// FE-facing description/action/link_target. Per the backend-returns-codes
// convention, Type itself is the stable code the FE should localize/branch
// on — these strings are a plain-English fallback, not i18n keys.
func controlCenterExceptionPresentation(itemType string) (description, action, linkTarget string) {
	switch itemType {
	case "receipt":
		return "Payment awaiting matching", "match", "collections?tab=exceptions"
	case "fund_transfer":
		return "Payment failed or disputed", "process", "collections?tab=exceptions"
	case "owner_payment":
		return "Owner payout blocked", "resolve", "payment-center?tab=blocked"
	case "supplier_invoice":
		return "Supplier payment blocked", "resolve", "payment-center?tab=blocked"
	default:
		return "Exception requires review", "view", ""
	}
}

// formatControlCenterSLA renders an exception row's age as a short SLA
// string: "Pending" when occurredAt is not in the past relative to now, else
// "N day(s) overdue".
func formatControlCenterSLA(occurredAt, now time.Time) string {
	days := int(now.Sub(occurredAt).Hours() / 24)
	if days <= 0 {
		return "Pending"
	}
	if days == 1 {
		return "1 day overdue"
	}
	return fmt.Sprintf("%d days overdue", days)
}
