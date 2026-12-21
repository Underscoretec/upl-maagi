package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// InvoiceScheduleReconciliationService is the P0.3 import↔schedule reconciliation:
// for one tenant it (1) backfills the recurring invoices missing for ACTIVE
// invoice-mode leases up to the current period, then (2) drains each active
// renter's standing prepaid credit against the now-complete invoice set. Both
// steps reuse existing primitives and are idempotent, so the whole reconciliation
// is safe to re-run (e.g. a River retry).
//
// See docs/proposals/agency/invoice-first/schedule-reconciliation-with-import.md.
//
// Scope notes (deliberate):
//   - ACTIVE leases only. The backfill planner enumerates status='active' leases
//     (FindActiveLeases), so terminated leases are never issued new invoices — a
//     terminated lease is a closed relationship (move-out/deposit settlement);
//     its residual credit is a refund, handled elsewhere.
//   - The drain targets active-lease renters (ApplyAvailableCredit is a no-op when
//     a renter has no standing credit or no open invoices), so no separate
//     "clients with credit" query is needed.
type InvoiceScheduleReconciliationService struct {
	backfill ScheduleBackfiller
	drainer  CreditDrainer
	clients  ActiveLeaseClientLister
	clock    func() time.Time
}

// ─── Ports ───────────────────────────────────────────────────────────────────

// ScheduleBackfiller issues the recurring invoices due (up to asOf) for a
// tenant's active invoice-mode leases, idempotently. Satisfied by
// *RecurringSweeper (RunForTenant).
type ScheduleBackfiller interface {
	RunForTenantWithFill(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time, renterID *sharedDomain.ID, fill GenerationFill) (SweepResult, error)
}

// ReconcileRange is what an operator passes to a reconciliation of an imported
// agency (all optional, compared by month):
//   - From: the first month to fill gaps in (default: the earliest invoice);
//   - To: the last month of the imported data (default: the current month);
//   - BillingStarts: the first month MAAGI bills (go-live). Without it the agency
//     is on hold: nothing is billed after To, by this run or the daily run, so
//     an import can be validated against its files.
//
// The run records the go-live (or the hold) in its report; the daily run reads
// it as its floor, so the months between To and BillingStarts are never billed.
// A go-live due by the end of this run's month is issued by this run; a later
// one by the daily run when it comes due.
//
// The zero range is the original behaviour: fill every missing period up to now.
type ReconcileRange struct {
	From          time.Time
	To            time.Time
	BillingStarts time.Time
}

// IsZero reports whether no bound was given.
func (r ReconcileRange) IsZero() bool {
	return r.From.IsZero() && r.To.IsZero() && r.BillingStarts.IsZero()
}

// Resolve fills the defaults: To = the current month. BillingStarts stays empty
// (a hold) when not given.
func (r ReconcileRange) Resolve(now time.Time) ReconcileRange {
	if r.IsZero() {
		return r
	}
	if r.To.IsZero() {
		r.To = now
	}
	r.From, r.To, r.BillingStarts = monthStart(r.From), monthStart(r.To), monthStart(r.BillingStarts)
	return r
}

// Hold reports whether the range puts the agency on hold: a range without a
// go-live month.
func (r ReconcileRange) Hold() bool {
	return !r.IsZero() && r.BillingStarts.IsZero()
}

// Validate checks From <= To < BillingStarts, when given (after Resolve).
func (r ReconcileRange) Validate(_ time.Time) error {
	if r.IsZero() {
		return nil
	}
	if !r.From.IsZero() && r.From.After(r.To) {
		return fmt.Errorf("from must not be after to")
	}
	if !r.BillingStarts.IsZero() && !r.BillingStarts.After(r.To) {
		return fmt.Errorf("billing_starts must be after to")
	}
	return nil
}

func monthStart(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// CreditDrainer applies a renter's standing credit to their open invoices
// (oldest-first / penalty-last). Satisfied by *RenterCreditApplicationService.
type CreditDrainer interface {
	ApplyAvailableCredit(ctx context.Context, tenantID, clientID, by sharedDomain.ID, at time.Time) ([]domain.CreditApplication, error)
}

// ActiveLeaseClientLister returns the distinct renter (client/profile) ids on a
// tenant's ACTIVE leases — the drain targets. Implemented in the composition root
// over the rental lease repository (keeps this service free of the rental domain).
type ActiveLeaseClientLister interface {
	ListActiveLeaseClientIDs(ctx context.Context, tenantID sharedDomain.ID) ([]sharedDomain.ID, error)
}

// ─── Report ──────────────────────────────────────────────────────────────────

// ReconciliationReport is the completion signal surfaced to the operator (and the
// River job's result).
type ReconciliationReport struct {
	TenantID           string `json:"tenant_id"`
	From               string `json:"from,omitempty"`           // range filled (YYYY-MM), when given
	To                 string `json:"to,omitempty"`             // last month of the imported data
	BillingStarts      string `json:"billing_starts,omitempty"` // first month MAAGI bills (go-live)
	BillingHold        bool   `json:"billing_hold,omitempty"`   // no go-live: nothing is billed after To
	BackfillIssued     int    `json:"backfill_issued"`          // fill invoices generated
	BackfillSkipped    int    `json:"backfill_skipped"`         // already-issued periods (appels/prior fills)
	BackfillErrored    int    `json:"backfill_errored"`         // per-lease generation failures
	ClientsConsidered  int    `json:"clients_considered"`       // active-lease renters examined for drain
	ClientsDrained     int    `json:"clients_drained"`          // renters whose credit was (partly) consumed
	CreditApplications int    `json:"credit_applications"`      // credit→invoice applications posted
	DrainErrored       int    `json:"drain_errored"`            // per-renter drain failures
}

// ─── Constructor ─────────────────────────────────────────────────────────────

func NewInvoiceScheduleReconciliationService(
	backfill ScheduleBackfiller,
	drainer CreditDrainer,
	clients ActiveLeaseClientLister,
) *InvoiceScheduleReconciliationService {
	return &InvoiceScheduleReconciliationService{
		backfill: backfill,
		drainer:  drainer,
		clients:  clients,
		clock:    time.Now,
	}
}

// WithClock overrides the clock (tests).
func (s *InvoiceScheduleReconciliationService) WithClock(now func() time.Time) *InvoiceScheduleReconciliationService {
	s.clock = now
	return s
}

// Reconcile runs the two-stage reconciliation for one tenant. It never aborts on
// a single renter's drain failure (records it and continues); it returns a
// non-nil error only for a stage-level failure (backfill run or active-client
// enumeration). The caller runs this inside the tenant's RLS context.
func (s *InvoiceScheduleReconciliationService) Reconcile(ctx context.Context, tenantID, by sharedDomain.ID, rng ReconcileRange) (ReconciliationReport, error) {
	report := ReconciliationReport{TenantID: tenantID.String()}
	now := s.clock()

	// An imported agency's range: fill the gaps in the imported data and issue
	// the go-live period when it is due, never the months between (the previous
	// system billed them). Without a go-live, nothing after To.
	rng = rng.Resolve(now)
	if err := rng.Validate(now); err != nil {
		return report, fmt.Errorf("reconcile range: %w", err)
	}
	fill := GenerationFill{Mode: GenerationFillAll}
	if !rng.IsZero() {
		fill = GenerationFill{Mode: GenerationFillRange, From: rng.From, To: rng.To, BillingStarts: rng.BillingStarts, Hold: rng.Hold()}
		if !rng.From.IsZero() {
			report.From = rng.From.Format("2006-01")
		}
		report.To = rng.To.Format("2006-01")
		if rng.Hold() {
			report.BillingHold = true
		} else {
			report.BillingStarts = rng.BillingStarts.Format("2006-01")
		}
	}

	// Stage 1 — backfill active leases' missing recurring periods, up to the END
	// of the current period (catch up through now; never pre-create future).
	asOf := endOfMonth(now)
	sw, err := s.backfill.RunForTenantWithFill(ctx, tenantID, asOf, nil, fill)
	if err != nil {
		return report, fmt.Errorf("reconcile backfill: %w", err)
	}
	report.BackfillIssued = sw.Issued
	report.BackfillSkipped = sw.Skipped
	report.BackfillErrored = sw.Errored

	// Stage 2 — drain each active-lease renter's standing credit against the
	// now-complete invoice set. Deduplicate clients (a renter may hold several
	// active leases); ApplyAvailableCredit no-ops when there's nothing to apply.
	clientIDs, err := s.clients.ListActiveLeaseClientIDs(ctx, tenantID)
	if err != nil {
		return report, fmt.Errorf("reconcile list active-lease clients: %w", err)
	}
	seen := make(map[sharedDomain.ID]struct{}, len(clientIDs))
	for _, clientID := range clientIDs {
		if clientID.IsEmpty() {
			continue
		}
		if _, dup := seen[clientID]; dup {
			continue
		}
		seen[clientID] = struct{}{}
		report.ClientsConsidered++

		apps, derr := s.drainer.ApplyAvailableCredit(ctx, tenantID, clientID, by, now)
		if derr != nil {
			report.DrainErrored++
			continue
		}
		if len(apps) > 0 {
			report.ClientsDrained++
			report.CreditApplications += len(apps)
		}
	}

	return report, nil
}

// endOfMonth returns the last instant of t's month (used as the backfill asOf so
// everything due through the current period is caught up).
func endOfMonth(t time.Time) time.Time {
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, 1, 0).Add(-time.Second)
}
