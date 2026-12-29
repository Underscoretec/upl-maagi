package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RecurringSweeper is the invoice-first rolling generator's driver: on each run
// it enumerates invoice-mode leases (per tenant, under RLS), asks the planner
// which recurring periods are due now, and issues each via the generator. It is
// River-free and idempotent by construction (the generator is idempotent on
// (lease, recurring, period_start)), so a re-run or an at-least-once retry never
// double-bills.
//
// It does NOT overlap the legacy robfig/cron RecurringInvoiceGenerationService:
// that path drives generic `recurring_invoice_schedules`; this one issues only
// billing_role=recurring rent for invoice-mode leases. With the invoice flag
// off there are no invoice-mode leases, so PlanForTenant returns nothing and the
// sweep is a no-op — safe by default.
type RecurringSweeper struct {
	tenants TenantLister
	planner TenantRecurringPlanner
	issuer  RecurringInvoiceIssuer
	rls     TenantRLSRunner
	sys     SystemRunner
	clock   func() time.Time
	enabled func() bool

	// goLive is the agency's go-live floor for the forward runs (optional).
	goLive GoLiveReader
}

// ─── Ports ───────────────────────────────────────────────────────────────────

// TenantLister returns the active tenant IDs to sweep. Called inside a system
// context (cross-tenant read).
type TenantLister interface {
	ListActiveTenantIDs(ctx context.Context) ([]sharedDomain.ID, error)
}

// TenantRecurringPlanner resolves, for one tenant, every invoice-mode lease's
// due-now recurring periods (enumeration + payment-profile resolution +
// EffectiveSchedule.DuePeriodsToIssue live in the adapter, which owns the
// rental-domain dependency). Called INSIDE that tenant's RLS context.
type TenantRecurringPlanner interface {
	PlanForTenant(ctx context.Context, tenantID sharedDomain.ID, now time.Time, fill GenerationFill) ([]PlannedRecurringLease, error)
}

// GenerationFillMode says which unbilled periods a run may issue (mirrors the
// rental domain's FillMode; the planner adapter maps it).
type GenerationFillMode int

const (
	// GenerationFillForward: only periods after each lease's latest invoice. The
	// daily sweep and the force run never fill a hole behind it.
	GenerationFillForward GenerationFillMode = iota
	// GenerationFillAll: every unbilled period (a reconciliation without a range).
	GenerationFillAll
	// GenerationFillRange: the gaps inside [From, To] and the periods from
	// BillingStarts on, never the months between (a reconciliation with a range).
	GenerationFillRange
)

// GenerationFill is a run's fill mode with its range. GenerationFillRange uses
// From, To and BillingStarts; GenerationFillForward uses BillingStarts alone, as
// the go-live floor (nothing is billed for a period starting before it).
type GenerationFill struct {
	Mode          GenerationFillMode
	From          time.Time
	To            time.Time
	BillingStarts time.Time
	// Hold: the agency is not billing in MAAGI yet (an import being validated).
	// A forward run issues nothing; a range run issues nothing after To.
	Hold bool
}

// RecurringInvoiceIssuer issues one recurring invoice. Satisfied by
// *RecurringInvoiceGenerator. Narrowed to an interface so the sweeper unit-tests
// with a fake.
type RecurringInvoiceIssuer interface {
	Generate(ctx context.Context, in GenerateRecurringInvoiceInput) (*domain.Invoice, error)
	// UsesPgxWritePath reports whether Generate opens its own pgx RunInTenantTx
	// (which carries its own RLS context). When true the sweeper must NOT wrap
	// Generate in a GORM RLS tx — that would open two concurrent txs per lease.
	UsesPgxWritePath() bool
}

// TenantRLSRunner runs fn inside a tenant's RLS context (SET ROLE +
// app.current_tenant_id). Satisfied by a RunInBackgroundRLSContext adapter.
type TenantRLSRunner interface {
	RunInTenant(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context) error) error
}

// SystemRunner runs fn inside a system (SET ROLE, no tenant) context for the
// cross-tenant enumeration.
type SystemRunner interface {
	RunInSystem(ctx context.Context, fn func(ctx context.Context) error) error
}

// ─── DTOs ────────────────────────────────────────────────────────────────────

// DueRecurringPeriod is one planned recurring period for a lease.
type DueRecurringPeriod struct {
	PeriodStart time.Time
	PeriodEnd   time.Time
	DueDate     time.Time
}

// PlannedRecurringLease is an invoice-mode lease plus the resolved billing
// fields and its due-now periods — everything the generator needs, so the
// sweeper stays free of the rental domain.
type PlannedRecurringLease struct {
	LeaseID        sharedDomain.ID
	PropertyID     *sharedDomain.ID // the lease's property, carried onto each invoice
	ClientID       sharedDomain.ID
	ClientName     string
	ClientEmail    string
	Currency       string
	Country        string
	LeaseType      string
	MonthlyRent    sharedDomain.Money
	MonthsInPeriod int
	By             sharedDomain.ID
	DuePeriods     []DueRecurringPeriod
}

// SweepResult summarises a run for logging/metrics.
type SweepResult struct {
	TenantsSwept int
	Issued       int
	Skipped      int // idempotent no-ops (already issued)
	Errored      int
}

// ─── Constructor ─────────────────────────────────────────────────────────────

// NewRecurringSweeper wires the sweeper.
func NewRecurringSweeper(
	tenants TenantLister,
	planner TenantRecurringPlanner,
	issuer RecurringInvoiceIssuer,
	rls TenantRLSRunner,
	sys SystemRunner,
	enabled func() bool,
) *RecurringSweeper {
	return &RecurringSweeper{
		tenants: tenants,
		planner: planner,
		issuer:  issuer,
		rls:     rls,
		sys:     sys,
		clock:   time.Now,
		enabled: enabled,
	}
}

// WithClock overrides the clock (tests).
func (s *RecurringSweeper) WithClock(now func() time.Time) *RecurringSweeper {
	s.clock = now
	return s
}

// Sweep runs one pass. It never returns early on a single lease/tenant failure —
// it records the error and continues, so one bad lease can't starve the rest.
// The returned error is non-nil only for a fatal failure (tenant enumeration).
func (s *RecurringSweeper) Sweep(ctx context.Context) (SweepResult, error) {
	var res SweepResult

	// Flag gate: with invoice generation off there are no invoice-mode leases;
	// skip the whole sweep rather than churn per-tenant RLS for nothing.
	if s.enabled != nil && !s.enabled() {
		return res, nil
	}

	now := s.clock()

	var tenantIDs []sharedDomain.ID
	if err := s.sys.RunInSystem(ctx, func(sysCtx context.Context) error {
		ids, err := s.tenants.ListActiveTenantIDs(sysCtx)
		if err != nil {
			return err
		}
		tenantIDs = ids
		return nil
	}); err != nil {
		return res, fmt.Errorf("list active tenants: %w", err)
	}

	for _, tenantID := range tenantIDs {
		res.TenantsSwept++

		// Plan the tenant's due periods in a read-only RLS context. Kept separate
		// from the writes so a tenant's whole backlog is NOT wrapped in one
		// transaction — a full catch-up can be thousands of invoices, and one
		// giant transaction spikes memory and, on any failure mid-sweep, rolls the
		// entire tenant back (losing all progress and re-running from scratch every
		// restart).
		var plans []PlannedRecurringLease
		if err := s.rls.RunInTenant(ctx, tenantID, func(txCtx context.Context) error {
			p, perr := s.planner.PlanForTenant(txCtx, tenantID, now, s.forwardFill(ctx, tenantID))
			if perr != nil {
				return perr
			}
			plans = p
			return nil
		}); err != nil {
			res.Errored++ // planning failed; per-tenant isolation, move on
			continue
		}

		// Issue each lease's periods in ITS OWN transaction, so a backfill commits
		// per lease. Progress persists incrementally, transaction size is bounded
		// to one lease, and the (lease_id, billing_role, period_start) idempotency
		// check skips already-issued leases on later sweeps — so the backlog drains
		// across a few sweeps and then quiesces.
		s.issuePlans(ctx, tenantID, plans, &res)
	}

	return res, nil
}

// RunForTenant is the admin force-run (idempotent): generate the invoice-mode
// renter invoices that are due as of `asOf` for one tenant — optionally narrowed
// to a single renter (by renter PROFILE id = PlannedRecurringLease.ClientID).
// Unlike Sweep it is NOT flag-gated (an explicit operator action) and covers only
// the one tenant. Idempotency is identical to Sweep (the planner drops
// already-issued periods and the generator's probe + the uq_invoice_lease_role_period
// index skip duplicates), so re-running the same period is safe. `asOf` is normally
// the last instant of the target period's month, so everything due through that
// period (including any arrears) is caught up.
func (s *RecurringSweeper) RunForTenant(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time, renterID *sharedDomain.ID) (SweepResult, error) {
	return s.RunForTenantWithFill(ctx, tenantID, asOf, renterID, s.forwardFill(ctx, tenantID))
}

// GoLive is an imported agency's billing start: the month MAAGI starts billing
// its renters, or Hold while the import is being validated (nothing is billed
// automatically). The zero value means none is recorded: the runs bill every
// period after each lease's latest invoice.
type GoLive struct {
	Month time.Time
	Hold  bool
}

// GoLiveReader returns an agency's go-live: the one its import recorded (the
// billing.go_live_month setting, else its latest import reconciliation).
type GoLiveReader interface {
	GoLiveForTenant(ctx context.Context, tenantID sharedDomain.ID) (GoLive, error)
}

// SetGoLiveReader wires the go-live floor for the forward runs. Unset (or no
// recorded go-live), the runs bill every period after the latest invoice.
func (s *RecurringSweeper) SetGoLiveReader(r GoLiveReader) { s.goLive = r }

// forwardFill is the forward fill with the agency's go-live as a floor, so the
// months the previous system billed are never billed again.
func (s *RecurringSweeper) forwardFill(ctx context.Context, tenantID sharedDomain.ID) GenerationFill {
	fill := GenerationFill{Mode: GenerationFillForward}
	if s.goLive == nil {
		return fill
	}
	if gl, err := s.goLive.GoLiveForTenant(ctx, tenantID); err == nil {
		fill.BillingStarts, fill.Hold = gl.Month, gl.Hold
	}
	return fill
}

// RunForTenantWithFill is RunForTenant with an explicit fill mode: a
// reconciliation fills holes behind the latest invoices, which no other run does.
func (s *RecurringSweeper) RunForTenantWithFill(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time, renterID *sharedDomain.ID, fill GenerationFill) (SweepResult, error) {
	var res SweepResult
	res.TenantsSwept = 1

	var plans []PlannedRecurringLease
	if err := s.rls.RunInTenant(ctx, tenantID, func(txCtx context.Context) error {
		p, perr := s.planner.PlanForTenant(txCtx, tenantID, asOf, fill)
		if perr != nil {
			return perr
		}
		plans = p
		return nil
	}); err != nil {
		return res, fmt.Errorf("plan tenant %s: %w", tenantID, err)
	}

	if renterID != nil {
		filtered := plans[:0]
		for _, p := range plans {
			if p.ClientID == *renterID {
				filtered = append(filtered, p)
			}
		}
		plans = filtered
	}

	s.issuePlans(ctx, tenantID, plans, &res)
	return res, nil
}

// issuePlans generates every due period of each planned lease, one lease per
// transaction (bounded size; incremental commit). Shared by Sweep and RunForTenant.
func (s *RecurringSweeper) issuePlans(ctx context.Context, tenantID sharedDomain.ID, plans []PlannedRecurringLease, res *SweepResult) {
	for _, plan := range plans {
		if s.issuer.UsesPgxWritePath() {
			// pgx path: each Generate opens its OWN database.RunInTenantTx (its
			// own RLS context), so it must NOT be wrapped in a GORM RLS tx.
			for _, period := range plan.DuePeriods {
				inv, gErr := s.issuer.Generate(ctx, recurringInput(tenantID, plan, period))
				countGenerate(res, inv, gErr)
			}
		} else {
			// GORM path: the RLS wrapper supplies the tenant context the
			// generator's GORM tx reuses; one tx per lease bounds its size.
			_ = s.rls.RunInTenant(ctx, tenantID, func(txCtx context.Context) error {
				for _, period := range plan.DuePeriods {
					inv, gErr := s.issuer.Generate(txCtx, recurringInput(tenantID, plan, period))
					countGenerate(res, inv, gErr)
				}
				return nil
			})
		}
	}
}

// recurringInput builds the generator input for one due period of a planned lease.
func recurringInput(tenantID sharedDomain.ID, plan PlannedRecurringLease, period DueRecurringPeriod) GenerateRecurringInvoiceInput {
	return GenerateRecurringInvoiceInput{
		TenantID:       tenantID,
		By:             plan.By,
		LeaseID:        plan.LeaseID,
		PropertyID:     plan.PropertyID,
		ClientID:       plan.ClientID,
		ClientName:     plan.ClientName,
		ClientEmail:    plan.ClientEmail,
		Currency:       plan.Currency,
		Country:        plan.Country,
		LeaseType:      plan.LeaseType,
		MonthlyRent:    plan.MonthlyRent,
		MonthsInPeriod: plan.MonthsInPeriod,
		PeriodStart:    period.PeriodStart,
		PeriodEnd:      period.PeriodEnd,
		DueDate:        period.DueDate,
	}
}

// countGenerate tallies one Generate outcome into the sweep result: error,
// idempotent skip (nil invoice), or a freshly issued invoice.
func countGenerate(res *SweepResult, inv *domain.Invoice, err error) {
	switch {
	case err != nil:
		res.Errored++
	case inv == nil:
		res.Skipped++ // idempotent skip (already issued)
	default:
		res.Issued++
	}
}
