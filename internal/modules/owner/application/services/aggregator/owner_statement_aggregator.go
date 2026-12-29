// Package aggregator provides the canonical single-producer computation of an
// owner's financial position for a given billing period. It is the output of
// Phase A of the owner-statements-unification plan and is consumed by:
//   - OwnerStatementAssembler (Phase A — PDF generation)
//   - OwnerStatementService.populateStatementData (Phase B — persisted row)
//   - OwnerPortalService.GetAnnualStatement (Phase C — portal annual view)
//
// See docs/implementation/agency/owner-statements-unification/implementation-plan.md
// for the full architectural rationale.
package aggregator

import (
	"context"
	"fmt"
	"strings"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Period
// ---------------------------------------------------------------------------

// Period is a closed [Start, End] billing interval. Both bounds are inclusive.
// Use ParsePeriod to construct one from a "YYYY-MM" string.
type Period struct {
	Start time.Time
	End   time.Time
	// Label is a human-readable French representation, e.g. "Juillet 2026".
	// Populated by ParsePeriod; callers may override.
	Label string
}

// ParsePeriod converts a "YYYY-MM" string to a Period whose Start is the first
// instant of that calendar month and End is the last second of that month.
func ParsePeriod(s string) (Period, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return Period{}, fmt.Errorf("invalid period format (expected YYYY-MM): %w", err)
	}
	start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0).Add(-time.Second)
	return Period{
		Start: start,
		End:   end,
		Label: frenchMonthLong(t.Month()) + " " + fmt.Sprint(t.Year()),
	}, nil
}

// ---------------------------------------------------------------------------
// AttributionMode
// ---------------------------------------------------------------------------

// AttributionMode controls which date anchor determines whether an in-period
// payment is counted toward recovered cash.
//
// Q2 decision (decisions.md, 2026-05-28): per-tenant configurable.
// Zero value ("") is treated as AttributionModeClearance to preserve Phase A
// behaviour for every existing caller that passes AggregateOptions{}.
type AttributionMode string

const (
	// AttributionModeClearance — default. A payment is counted in the period
	// whose [Start, End] interval contains its DueDate AND whose
	// ClearanceStatus is "cleared" (or blank/legacy). Pending-clearance
	// payments are excluded from recovered and surface only in ScheduledRecovery.
	//
	// This matches Phase A's hard-coded behaviour and the existing assembler
	// semantics before the unification work.
	AttributionModeClearance AttributionMode = "clearance"

	// AttributionModeDeposit — alternative. A payment is counted in the
	// period whose interval contains the date it was recorded:
	//   PaidDate if non-nil (the day the agency registered the receipt),
	//   otherwise DueDate as a proxy.
	//
	// Rationale for the PaidDate-first fallback: DueDate is a contractual
	// obligation anchor set at lease creation; PaidDate is the actual cash
	// recording date in the system (when the agent logged the cheque or
	// transfer). Agencies that reconcile against bank-statement dates prefer
	// PaidDate because it aligns with their ledger entries. When PaidDate is
	// nil (e.g. a manually-inserted opening-balance row), DueDate is the only
	// available proxy.
	//
	// Trade-off: a July statement can "recover" a cheque that bounces in
	// August, requiring a supersede. Accept this: the ScheduledRecovery memo
	// provides a pre-supersede signal for the common pending-cheque case.
	AttributionModeDeposit AttributionMode = "deposit"
)

// ---------------------------------------------------------------------------
// AggregateOptions
// ---------------------------------------------------------------------------

// AggregateOptions controls optional behaviour of the aggregator.
type AggregateOptions struct {
	// IncludeEmptyProperties — when true, properties with no active/expired
	// lease in the period appear in the snapshot with empty tenant slices.
	// Default false (matches assembler behaviour).
	IncludeEmptyProperties bool

	// AttributionMode controls which date anchor determines in-period
	// attribution of payments. Zero value ("") is treated as
	// AttributionModeClearance, preserving Phase A's behaviour for every
	// existing caller. See AttributionMode for full semantics.
	AttributionMode AttributionMode

	// SkipPropertyTax leaves the Property tax section out of the snapshot. A caller that adds up many periods
	// (the annual statement's month loop) and only reads the rent and expense figures sets it, to avoid the extra
	// reads; the single-period statement, its preview and its PDF do not.
	SkipPropertyTax bool
}

// ---------------------------------------------------------------------------
// Snapshot types
// ---------------------------------------------------------------------------

// OwnerHeader carries the static owner-identification fields needed for the
// PDF header block and the entity-context metadata.
type OwnerHeader struct {
	ID             sharedDomain.ID
	Name           string // full name or email fallback
	Code           string // OwnerCode or "N/A"
	Phone          string
	Email          string
	CommissionRate float64 // percentage, e.g. 10.0 for 10 %
}

// TenantSnapshot captures the per-lease aggregated numbers for a single renter
// within a property in a billing period. Field names align with the template-map
// keys the assembler currently emits ("amountRecovered", "monthsRecovered", etc.).
type TenantSnapshot struct {
	Number   int              // 1-based display index within the site
	RenterID *sharedDomain.ID // the lease's renter; nil for a draft lease
	// CommissionRate is the effective commission as a percentage of the rent
	// received (whatever the rule: percentage, fixed or tiered).
	CommissionRate   float64
	Name             string // renter full name or "Locataire inconnu"
	Salutation       string // renter's title code; empty for a company renter
	MonthlyRent      int64  // lease.MonthlyRent.Amount
	Arrears          int64  // sum of remaining balances for pre-period unpaid rows
	RentDue          int64  // sum of AmountDue for in-period payments
	AmountRecovered  int64  // sum of AmountPaid for cleared in-period paid/partial/overpaid
	MonthsRecovered  string // French month labels, e.g. "Juil-2026" or "Acpte Juil-2026"
	AgencyCommission int64  // AmountRecovered * commissionRate / 100
	UnpaidAmount     int64  // sum of clamped remaining balances for in-period payments
	// AmountWithheld is the rent the renter withheld and paid to the tax authority for the owner
	// (renter withholding); it becomes a credit on the owner's tax once the proof is verified.
	AmountWithheld int64
}

// PropertySnapshot captures the per-property (site) aggregated data.
type PropertySnapshot struct {
	// PropertyID is the UUID of the property (domain.ID). Populated by the
	// aggregator so that consumers (e.g. Phase B OwnerRentalIncome persistence)
	// can reference the property without a secondary lookup.
	PropertyID       sharedDomain.ID
	Name             string           // formatted property name
	Tenants          []TenantSnapshot // per-lease rows (filtered to active/expired)
	TotalMonthlyRent int64
	TotalArrears     int64
	TotalRentDue     int64
	TotalRecovered   int64
	TotalCommission  int64
	TotalUnpaid      int64
	TotalWithheld    int64
}

// ExpenseReader is the read-only port the aggregator uses to query
// financial.expenses. Implemented by the financial infrastructure layer so the
// aggregator package does not import the financial module.
//
// AttributionMode does not apply to expenses — incurred_date is always the
// accounting anchor, independent of payment/approval workflow timing.
type ExpenseReader interface {
	// ListByOwnerInPeriod returns approved/paid expenses for the owner in the
	// closed [period.Start, period.End] interval, attributed via:
	//   bearer_type='owner' AND bearer_id=ownerID
	//   OR property_id IN (owner's properties)
	ListByOwnerInPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, period Period) ([]FinancialExpenseRow, error)
}

// AdjustmentLine is reserved for owner-statement adjustments (future use).
type AdjustmentLine struct {
	Date        string
	Description string
	Amount      int64
}

// SnapshotTotals aggregates across all properties.
type SnapshotTotals struct {
	TotalMonthlyRents int64
	TotalRecovered    int64
	TotalDeposit      int64
	TotalUnpaid       int64
	TotalCommission   int64
	TotalWithheld     int64
	TotalExpenses     int64
	PreviousBalance   int64
	BalanceToRemit    int64
}

// ScheduledRecoveryLine represents a pending-clearance payment (cheque or bank
// transfer recorded in the period but not yet cleared by the bank). These
// populate the memo line "Encaissements en cours" on the PDF (deferred to a
// future template update — the slice is populated now, rendering later).
//
// Q2 decision (decisions.md): pending payments are NOT counted toward
// amountRecovered; they appear only in ScheduledRecovery so the agency retains
// visibility of in-flight cash without overstating the owner's settlement.
type ScheduledRecoveryLine struct {
	TenantName    string    // renter name for identification
	Amount        int64     // PendingAmount
	Currency      string    // always AmountDue.Currency
	PaymentMethod string    // "cheque", "bank_transfer", etc.
	Reference     string    // cheque number when available (from metadata)
	RecordedAt    time.Time // payment DueDate (approximation of record date)
}

// OwnerStatementSnapshot is the canonical output of the aggregator. It contains
// every value the assembler currently projects into the template map, plus the
// ScheduledRecovery memo slice introduced by Q2.
//
// Design invariant: the assembler's projection layer MUST NOT change the
// template-key names or shapes — it just reads from this struct instead of
// computing inline.
type OwnerStatementSnapshot struct {
	// Owner identification header
	Owner OwnerHeader
	// Billing period
	Period Period
	// ISO 4217 currency code (default "XOF")
	Currency string

	// Per-property breakdown — the "sites" block in the PDF template
	Properties []PropertySnapshot

	// Owner-bearer and property expenses for the period, sourced from
	// financial.expenses (F3). Populated by the aggregator via ExpenseReader.
	Expenses []ExpenseLine

	// Adjustments reserved for future use
	Adjustments []AdjustmentLine

	// Cross-property totals
	Totals SnapshotTotals

	// Q2 — pending-clearance payments recorded in the period but not yet cleared.
	// PDF memo: "Encaissements en cours — N FCFA chèque en compensation".
	// Populated by the aggregator; rendered by a future template update.
	ScheduledRecovery []ScheduledRecoveryLine

	// PropertyTax is the statement's Property tax section: the owner's tax reserve over the period and the tax
	// payments in it. nil when there is nothing to show (no reserve activity, no tax payment). It only reports: the
	// balance to remit does not depend on it. Set by Aggregate, not by AggregateYear.
	PropertyTax *PropertyTaxSection
}

// ---------------------------------------------------------------------------
// Interface
// ---------------------------------------------------------------------------

// OwnerStatementAggregator is the single producer of the canonical owner
// financial position for a billing period. It is a pure read-over the
// underlying tables — no writes, no event emission, deterministic.
type OwnerStatementAggregator interface {
	// Aggregate returns the canonical snapshot of an owner's financial position
	// for the closed [period.Start, period.End] interval.
	Aggregate(
		ctx context.Context,
		tenantID sharedDomain.ID,
		ownerID sharedDomain.ID,
		period Period,
		opts AggregateOptions,
	) (*OwnerStatementSnapshot, error)
}

// ---------------------------------------------------------------------------
// Implementation
// ---------------------------------------------------------------------------

// ownerStatementAggregatorImpl is the concrete implementation backed by the
// same repository interfaces the assembler already uses.
type ownerStatementAggregatorImpl struct {
	ownerRepo    ownerDomain.OwnerRepository
	propertyRepo propertyDomain.PropertyRepository
	leaseRepo    rentalDomain.LeaseRepository
	renterRepo   rentalDomain.RenterProfileRepository
	// expenseReader is optional for backward compatibility: when nil (unit-test
	// environments without the full dependency graph), Expenses[] is empty.
	// Production always wires this via NewOwnerStatementAggregator.
	expenseReader ExpenseReader
	// leaseScheduleAttrProvider is optional. When nil (legacy bootstrap path
	// or unit tests), the aggregator skips synthetic prepaid-rent rows and
	// behaves identically to its pre-Wave-1E.1.10 form. Wired in production
	// via WithLeaseScheduleAttributesProvider so existing callers keep working.
	leaseScheduleAttrProvider LeaseScheduleAttributesProvider
	// invoiceReader is optional (IF-7). When wired, an invoice-mode lease's
	// figures are sourced from the invoice ledger instead of rent_payments;
	// nil → every lease uses the rent_payments path (legacy behaviour).
	invoiceReader OwnerStatementInvoiceReader
	// engagementCommissionReader is optional. When wired, each property's payout
	// commission is sourced from its approved rental engagement (type + value),
	// falling back to the owner default when unset (legacy import). nil → every
	// property uses the owner default (back-compat).
	engagementCommissionReader EngagementCommissionReader
	// leaseCommission is optional. When wired, a lease/period with no posted
	// commission is computed with the shared commission rules (percentage, fixed
	// or tiered), the same source the live poster uses.
	leaseCommission LeaseCommissionResolver
	// propertyTaxReader is optional: the statement's Property tax section (property_tax_section.go). nil → no section.
	propertyTaxReader PropertyTaxReader
	logger            sharedDomain.Logger
}

// OwnerStatementInvoiceReader sources an invoice-mode lease's owner-statement
// figures (arrears / rent due / recovered / unpaid) from the invoice ledger for
// a billing period. Implemented by the financial invoice repository; wired via
// WithInvoiceReader to avoid a module dependency (IF-7).
type OwnerStatementInvoiceReader interface {
	OwnerStatementFiguresForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart, periodEnd time.Time) (MonthlyLeaseFigures, error)
}

// WithInvoiceReader wires the optional invoice-ledger figures reader (IF-7).
func (a *ownerStatementAggregatorImpl) WithInvoiceReader(r OwnerStatementInvoiceReader) {
	a.invoiceReader = r
}

// EngagementCommissionReader, WithEngagementCommissionReader, and
// EngagementCommissionReaderSetter live in owner_statement_commission.go.

// OwnerStatementInvoiceReaderSetter lets the bootstrap wire the invoice reader
// without widening the public OwnerStatementAggregator interface (IF-7) — same
// pattern as LeaseScheduleAttributesProviderSetter.
type OwnerStatementInvoiceReaderSetter interface {
	WithInvoiceReader(r OwnerStatementInvoiceReader)
}

// WithLeaseScheduleAttributesProvider wires the provider that the aggregator
// consults for per-lease cadence + first-payment attributes. Implements
// LeaseScheduleAttributesProviderSetter so the bootstrap can inject without
// widening the public OwnerStatementAggregator interface.
func (a *ownerStatementAggregatorImpl) WithLeaseScheduleAttributesProvider(p LeaseScheduleAttributesProvider) {
	a.leaseScheduleAttrProvider = p
}

// NewOwnerStatementAggregator constructs the aggregator. The repository
// parameters are the same instances already wired in the bootstrap.
// expenseReader may be nil when bootstrapping without the financial module
// (e.g. unit tests) — Expenses[] will be empty in that case.
func NewOwnerStatementAggregator(
	ownerRepo ownerDomain.OwnerRepository,
	propertyRepo propertyDomain.PropertyRepository,
	leaseRepo rentalDomain.LeaseRepository,
	renterRepo rentalDomain.RenterProfileRepository,
	expenseReader ExpenseReader,
	logger sharedDomain.Logger,
) OwnerStatementAggregator {
	return &ownerStatementAggregatorImpl{
		ownerRepo:     ownerRepo,
		propertyRepo:  propertyRepo,
		leaseRepo:     leaseRepo,
		renterRepo:    renterRepo,
		expenseReader: expenseReader,
		logger:        logger,
	}
}

// ---------------------------------------------------------------------------
// Single-pass annual aggregation (perf) — see
// docs/proposals/agency/owner-annual-statement-single-pass-and-recovery-kpis.md
// ---------------------------------------------------------------------------

// leaseData is a lease plus its period-INDEPENDENT associated data, fetched once
// by loadOwnerLeases so AggregateYear can compute all 12 months without
// re-querying the owner/property/lease/renter/schedule tables per month.
type leaseData struct {
	lease      *rentalDomain.Lease
	renterName string
	// renterSalutation is the renter's title code; empty for a company renter.
	renterSalutation string
}

// propertyLeases bundles a rental property with its pre-fetched active/expired
// leases and the commission resolved for it (the approved rental-engagement
// commission when set, else the owner default). commissionValue is the rate
// (percent) or the per-period amount (fixed).
type propertyLeases struct {
	property        *propertyDomain.Property
	leases          []leaseData
	commissionType  string
	commissionValue float64
}

// invoiceFiguresResolver returns an invoice-mode lease's owner-statement figures
// for the period in context; ok=false means "no invoice figures available — fall
// back to the rent_payments path" (reader unwired or read error). This is the
// single seam through which both Aggregate (per-period) and AggregateYear
// (pre-resolved per-month) feed invoice figures into the shared computeProperty.
type invoiceFiguresResolver func(leaseID sharedDomain.ID) (MonthlyLeaseFigures, bool)

// MonthlyLeaseFigures carries one calendar month's invoice-ledger figures for a lease.
type MonthlyLeaseFigures struct {
	Arrears                 int64
	RentDue                 int64
	Recovered               int64
	CommissionableRecovered int64 // commission-eligible share of Recovered (2c)
	Unpaid                  int64
	// Withheld is the rent the renter withheld for the owner's tax (renter withholding); RentDue is net.
	Withheld int64
	// PostedCommission is the agency commission actually booked to the ledger for
	// this period's settlement allocations; the owner statement sums THIS rather
	// than re-computing (§8). HasPostedCommission is false when no commission leg
	// was posted (legacy / pre-conversion) → the statement falls back to
	// commissionFor on CommissionableRecovered.
	PostedCommission    int64
	HasPostedCommission bool
}

// BatchedOwnerStatementInvoiceReader is an OPTIONAL capability on the invoice
// reader: fetch all 12 months of a lease's figures in a single query. AggregateYear
// uses it when the wired reader implements it and falls back to 12 single-period
// OwnerStatementFiguresForLease reads otherwise (identical figures either way).
type BatchedOwnerStatementInvoiceReader interface {
	OwnerStatementFiguresForLeaseMonths(ctx context.Context, leaseID, tenantID sharedDomain.ID, year int) ([12]MonthlyLeaseFigures, error)
}

// AnnualOwnerStatementAggregator is the OPTIONAL single-pass annual capability.
// OwnerPortalService type-asserts for it on its aggregator; the concrete
// aggregator implements it, while test mocks that only implement Aggregate keep
// working through the caller's 12×-Aggregate fallback.
type AnnualOwnerStatementAggregator interface {
	AggregateYear(ctx context.Context, tenantID, ownerID sharedDomain.ID, year int, opts AggregateOptions) ([]*OwnerStatementSnapshot, error)
}

// monthPeriod builds the closed [first-second, last-second] Period for a month.
func monthPeriod(year int, m time.Month) Period {
	start := time.Date(year, m, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0).Add(-time.Second)
	return Period{Start: start, End: end, Label: frenchMonthLong(m) + " " + fmt.Sprint(year)}
}

// Aggregate implements OwnerStatementAggregator for a single billing period.
func (a *ownerStatementAggregatorImpl) Aggregate(
	ctx context.Context,
	tenantID sharedDomain.ID,
	ownerID sharedDomain.ID,
	period Period,
	opts AggregateOptions,
) (*OwnerStatementSnapshot, error) {
	a.logger.Info("Aggregating owner statement",
		sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "period_start", Value: period.Start.Format(time.RFC3339)},
		sharedDomain.Field{Key: "period_end", Value: period.End.Format(time.RFC3339)},
	)

	_, header, props, err := a.loadOwnerLeases(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}

	// One invoice-ledger read per lease for this single period. A failed read
	// fails the statement: answering from rental.rent_payments (empty for
	// invoice-mode leases) would show the owner no rent.
	resolve, readErr := a.singlePeriodInvoiceResolver(ctx, tenantID, period)
	snap := a.assembleForPeriod(ctx, tenantID, ownerID, header, props, period, opts, resolve)
	if *readErr != nil {
		return nil, *readErr
	}
	if !opts.SkipPropertyTax {
		snap.PropertyTax = a.propertyTaxForPeriod(ctx, tenantID, ownerID, period)
	}

	a.logger.Info("Owner statement aggregation complete",
		sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
		sharedDomain.Field{Key: "properties_count", Value: len(snap.Properties)},
		sharedDomain.Field{Key: "total_recovered", Value: snap.Totals.TotalRecovered},
		sharedDomain.Field{Key: "total_expenses", Value: snap.Totals.TotalExpenses},
		sharedDomain.Field{Key: "scheduled_recovery_count", Value: len(snap.ScheduledRecovery)},
	)
	return snap, nil
}

// AggregateYear produces the 12 monthly snapshots (index 0 = January) for a year
// in a SINGLE pass: all period-independent data (owner, properties, leases,
// renters, schedule attributes, rent_payments) is fetched once, and only the
// period-dependent figures (invoice-ledger figures + expenses) are resolved per
// month. It is behaviour-equivalent to calling Aggregate once per calendar month
// (guaranteed by the equivalence integration test) while eliminating the 12×
// fan-out that made the annual owner statement slow.
func (a *ownerStatementAggregatorImpl) AggregateYear(
	ctx context.Context,
	tenantID sharedDomain.ID,
	ownerID sharedDomain.ID,
	year int,
	opts AggregateOptions,
) ([]*OwnerStatementSnapshot, error) {
	_, header, props, err := a.loadOwnerLeases(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}

	// Pre-resolve invoice-ledger figures for every invoice-mode lease across all
	// 12 months (one batched read per lease when supported, else a per-month
	// fallback — identical figures either way).
	figs, err := a.yearInvoiceFigures(ctx, tenantID, year, props)
	if err != nil {
		return nil, err
	}

	snaps := make([]*OwnerStatementSnapshot, 12)
	for m := time.Month(1); m <= time.Month(12); m++ {
		period := monthPeriod(year, m)
		monthIdx := int(m) - 1
		resolve := func(leaseID sharedDomain.ID) (MonthlyLeaseFigures, bool) {
			yf, found := figs[leaseID]
			if !found || !yf.ok[monthIdx] {
				return MonthlyLeaseFigures{}, false
			}
			return yf.months[monthIdx], true
		}
		snaps[monthIdx] = a.assembleForPeriod(ctx, tenantID, ownerID, header, props, period, opts, resolve)
	}
	return snaps, nil
}

// loadOwnerLeases fetches the owner header and, for each of the owner's rental
// properties, its active/expired leases together with each lease's period-
// INDEPENDENT associated data (renter name, schedule attributes, rent_payments).
// rent_payments + attrs are fetched for every lease (both billing modes) so the
// schedule-mode path AND the invoice-mode→rent_payments fallback both have them.
func (a *ownerStatementAggregatorImpl) loadOwnerLeases(
	ctx context.Context,
	tenantID, ownerID sharedDomain.ID,
) (*ownerDomain.Owner, OwnerHeader, []propertyLeases, error) {
	owner, err := a.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return nil, OwnerHeader{}, nil, fmt.Errorf("failed to fetch owner: %w", err)
	}

	ownerName := owner.GetFullName()
	if strings.TrimSpace(ownerName) == "" {
		ownerName = owner.Email
	}
	ownerCode := "N/A"
	if owner.OwnerCode != nil {
		ownerCode = *owner.OwnerCode
	}
	header := OwnerHeader{
		ID:             owner.ID,
		Name:           ownerName,
		Code:           ownerCode,
		Phone:          owner.Phone,
		Email:          owner.Email,
		CommissionRate: owner.DefaultCommissionValue,
	}

	allProperties, _, err := a.propertyRepo.FindByOwner(ctx, owner.ID, tenantID, 100, 0)
	if err != nil {
		return nil, OwnerHeader{}, nil, fmt.Errorf("failed to fetch owner properties: %w", err)
	}

	var props []propertyLeases
	for _, p := range allProperties {
		if !p.PropertyStatus.IsRentalStatus() {
			continue
		}
		leases, err := a.leaseRepo.FindByProperty(ctx, p.ID, tenantID)
		if err != nil {
			a.logger.Warn("Failed to fetch leases",
				sharedDomain.Field{Key: "property_id", Value: p.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			continue
		}
		var lds []leaseData
		for _, lease := range leases {
			if lease.Status != rentalDomain.LeaseStatusActive && lease.Status != rentalDomain.LeaseStatusExpired {
				continue
			}
			name, sal := a.renterNameAndSalutation(ctx, tenantID, lease)
			ld := leaseData{lease: lease, renterName: name, renterSalutation: sal}
			lds = append(lds, ld)
		}
		// Resolve this property's commission: the approved rental-engagement
		// commission when set, else the owner's default (which is where a legacy
		// import records it). commissionFor later branches on the type.
		commType := owner.DefaultCommissionType
		commValue := owner.DefaultCommissionValue
		if a.engagementCommissionReader != nil {
			if t, v, set, err := a.engagementCommissionReader.ActiveRentalCommission(ctx, p.ID, tenantID); err != nil {
				a.logger.Warn("failed to resolve engagement commission; using owner default",
					sharedDomain.Field{Key: "property_id", Value: p.ID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()},
				)
			} else if set {
				commType, commValue = t, v
			}
		}
		props = append(props, propertyLeases{property: p, leases: lds, commissionType: commType, commissionValue: commValue})
	}
	return owner, header, props, nil
}

// renterName resolves a lease's renter display name (period-independent).
func (a *ownerStatementAggregatorImpl) renterName(ctx context.Context, tenantID sharedDomain.ID, lease *rentalDomain.Lease) string {
	name, _ := a.renterNameAndSalutation(ctx, tenantID, lease)
	return name
}

// renterNameAndSalutation resolves a lease's renter display name and the person's
// title code (empty for a company renter or when none is set).
func (a *ownerStatementAggregatorImpl) renterNameAndSalutation(ctx context.Context, tenantID sharedDomain.ID, lease *rentalDomain.Lease) (string, string) {
	name := "Locataire inconnu"
	salutation := ""
	if lease.RenterID != nil && !lease.RenterID.IsEmpty() {
		renter, err := a.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
		if err == nil && renter != nil {
			name = renter.GetFullName()
			if (renter.RenterType == "" || renter.RenterType == rentalDomain.RenterTypeIndividual) && renter.Salutation != nil {
				salutation = *renter.Salutation
			}
		}
	}
	return name, salutation
}

// singlePeriodInvoiceResolver returns a resolver that reads invoice-ledger figures
// for one lease and one period (ok=false only with no reader wired), and where
// the first read error is kept for the caller to return.
func (a *ownerStatementAggregatorImpl) singlePeriodInvoiceResolver(ctx context.Context, tenantID sharedDomain.ID, period Period) (invoiceFiguresResolver, *error) {
	var readErr error
	return func(leaseID sharedDomain.ID) (MonthlyLeaseFigures, bool) {
		if a.invoiceReader == nil {
			return MonthlyLeaseFigures{}, false
		}
		figs, err := a.invoiceReader.OwnerStatementFiguresForLease(ctx, leaseID, tenantID, period.Start, period.End)
		if err != nil {
			if readErr == nil {
				readErr = fmt.Errorf("owner statement: invoice figures for lease %s: %w", leaseID, err)
			}
			return MonthlyLeaseFigures{}, false
		}
		return figs, true
	}, &readErr
}

// yearFigures holds a lease's 12 months of invoice figures plus per-month ok flags.
type yearFigures struct {
	months [12]MonthlyLeaseFigures
	ok     [12]bool
}

// yearInvoiceFigures pre-resolves, for every invoice-mode lease, its 12 months of
// invoice-ledger figures — one batched read per lease when the reader supports it,
// else 12 single-period reads. A failed read fails the year, as in Aggregate.
func (a *ownerStatementAggregatorImpl) yearInvoiceFigures(ctx context.Context, tenantID sharedDomain.ID, year int, props []propertyLeases) (map[sharedDomain.ID]yearFigures, error) {
	out := map[sharedDomain.ID]yearFigures{}
	if a.invoiceReader == nil {
		return out, nil
	}
	batched, hasBatch := a.invoiceReader.(BatchedOwnerStatementInvoiceReader)
	for _, pl := range props {
		for _, ld := range pl.leases {
			leaseID := ld.lease.ID
			var yf yearFigures
			if hasBatch {
				if m12, err := batched.OwnerStatementFiguresForLeaseMonths(ctx, leaseID, tenantID, year); err == nil {
					yf.months = m12
					for i := range yf.ok {
						yf.ok[i] = true
					}
					out[leaseID] = yf
					continue
				} else {
					a.logger.Warn("owner statement: batched invoice figures failed, falling back to per-month",
						sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
						sharedDomain.Field{Key: "error", Value: err.Error()},
					)
				}
			}
			for m := time.Month(1); m <= time.Month(12); m++ {
				p := monthPeriod(year, m)
				mf, err := a.invoiceReader.OwnerStatementFiguresForLease(ctx, leaseID, tenantID, p.Start, p.End)
				if err != nil {
					return nil, fmt.Errorf("owner statement: invoice figures for lease %s, %s: %w", leaseID, m, err)
				}
				yf.months[m-1] = mf
				yf.ok[m-1] = true
			}
			out[leaseID] = yf
		}
	}
	return out, nil
}

// assembleForPeriod builds one period's snapshot from the pre-loaded owner context:
// computeProperty per property (pure), then the period's expenses. Shared by
// Aggregate (single period) and AggregateYear (per month). The per-lease
// commission fallback (commissionFor) lives in owner_statement_commission.go.
func (a *ownerStatementAggregatorImpl) assembleForPeriod(
	ctx context.Context,
	tenantID, ownerID sharedDomain.ID,
	header OwnerHeader,
	props []propertyLeases,
	period Period,
	opts AggregateOptions,
	resolveInvoice invoiceFiguresResolver,
) *OwnerStatementSnapshot {
	var snapProps []PropertySnapshot
	var scheduledRecovery []ScheduledRecoveryLine
	var grandTotalMonthlyRents, grandTotalRecovered, grandTotalDeposit, grandTotalUnpaid, grandTotalCommission, grandTotalWithheld int64

	for _, pl := range props {
		propSnap, pending := a.computeProperty(ctx, tenantID, pl.property, pl.leases, period, pl.commissionValue, pl.commissionType, opts, resolveInvoice)

		// Skip properties with no active rental engagement (matches assembler behaviour)
		if !opts.IncludeEmptyProperties && len(propSnap.Tenants) == 0 {
			continue
		}

		snapProps = append(snapProps, propSnap)
		scheduledRecovery = append(scheduledRecovery, pending...)
		grandTotalMonthlyRents += propSnap.TotalMonthlyRent
		grandTotalRecovered += propSnap.TotalRecovered
		grandTotalUnpaid += propSnap.TotalUnpaid
		grandTotalCommission += propSnap.TotalCommission
		grandTotalWithheld += propSnap.TotalWithheld
	}

	expenseLines, grandTotalExpenses := a.expensesForPeriod(ctx, tenantID, ownerID, period)

	totals := SnapshotTotals{
		TotalMonthlyRents: grandTotalMonthlyRents,
		TotalRecovered:    grandTotalRecovered,
		TotalDeposit:      grandTotalDeposit,
		TotalUnpaid:       grandTotalUnpaid,
		TotalCommission:   grandTotalCommission,
		TotalWithheld:     grandTotalWithheld,
		TotalExpenses:     grandTotalExpenses,
		// PreviousBalance, BalanceToRemit populated by the assembler's projection layer.
	}

	return &OwnerStatementSnapshot{
		Owner:             header,
		Period:            period,
		Currency:          "XOF",
		Properties:        snapProps,
		Expenses:          expenseLines,
		Adjustments:       []AdjustmentLine{},
		Totals:            totals,
		ScheduledRecovery: scheduledRecovery,
	}
}

// expensesForPeriod reads the owner's financial.expenses for the period.
// incurred_date is always the accounting anchor for expenses — AttributionMode
// (clearance vs deposit) is a renter-payment concept that does not apply here.
func (a *ownerStatementAggregatorImpl) expensesForPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, period Period) ([]ExpenseLine, int64) {
	expenseLines := []ExpenseLine{}
	var grandTotalExpenses int64
	if a.expenseReader != nil {
		rows, err := a.expenseReader.ListByOwnerInPeriod(ctx, tenantID, ownerID, period)
		if err != nil {
			// Non-fatal: log and continue with empty expense slice. A missing
			// expense reader should never prevent the statement from generating.
			a.logger.Warn("Failed to fetch expenses from financial module — empty expense list assumed",
				sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			expenseLines = make([]ExpenseLine, 0, len(rows))
			for _, row := range rows {
				expenseLines = append(expenseLines, ExpenseLine{
					ID:            row.ID,
					PropertyID:    row.PropertyID,
					Date:          row.IncurredDate,
					Description:   row.Description,
					Category:      row.Category,
					VendorName:    row.VendorName,
					Amount:        row.TotalAmount,
					Purpose:       row.Purpose,
					FundedBy:      row.FundedBy,
					Channel:       row.Channel,
					ChannelDetail: row.ChannelDetail,
					RecipientName: row.RecipientName,
				})
				grandTotalExpenses += row.TotalAmount
			}
		}
	}
	return expenseLines, grandTotalExpenses
}

// computeProperty runs the per-lease loop for a single property over pre-fetched
// lease data and returns the PropertySnapshot plus any ScheduledRecoveryLine
// items. It performs NO I/O — invoice-mode figures come from resolveInvoice — so
// AggregateYear can call it once per month without re-querying.
func (a *ownerStatementAggregatorImpl) computeProperty(
	ctx context.Context,
	tenantID sharedDomain.ID,
	property *propertyDomain.Property,
	leases []leaseData,
	period Period,
	commissionRate float64,
	commissionType string,
	opts AggregateOptions,
	resolveInvoice invoiceFiguresResolver,
) (PropertySnapshot, []ScheduledRecoveryLine) {
	var tenants []TenantSnapshot
	var pendingLines []ScheduledRecoveryLine

	var siteMonthlyRent int64
	var siteArrears int64
	var siteRentDue int64
	var siteRecovered int64
	var siteCommission int64
	var siteUnpaid int64
	var siteWithheld int64

	tenantNumber := 1
	for _, ld := range leases {
		lease := ld.lease
		// Only include active or recently active leases (mirrors assembler filter)
		if lease.Status != rentalDomain.LeaseStatusActive && lease.Status != rentalDomain.LeaseStatusExpired {
			continue
		}

		renterName := ld.renterName

		// The lease's figures come from its invoices for the period. A reader
		// error has already been recorded by the resolver and fails the statement.
		figs, _ := resolveInvoice(lease.ID)
		// §8 — the statement sums the commission POSTED to the ledger for the
		// period (honouring whatever the posting path resolved: % or fixed,
		// incl. per-unit/per-lease overrides), so the payout equals what was
		// booked. Only when no commission leg was posted (legacy / pre-
		// conversion lease) does it fall back to re-computing from the owner/
		// engagement commission on the commission-eligible recovered share (2c).
		commission := figs.PostedCommission
		if !figs.HasPostedCommission {
			commission = a.fallbackCommission(ctx, tenantID, property.ID, lease.ID, commissionType, commissionRate, figs.CommissionableRecovered, period.End)
		}
		monthlyRent := lease.MonthlyRent.Amount
		siteMonthlyRent += monthlyRent
		siteArrears += figs.Arrears
		siteRentDue += figs.RentDue
		// The owner's rent received is the commission-eligible share of what was
		// recovered (rent, prepaid rent, charges). Deposits (held in custody),
		// agency fees and taxes on the first invoice are not the owner's rent.
		rentReceived := figs.CommissionableRecovered
		siteRecovered += rentReceived
		siteCommission += commission
		siteUnpaid += figs.Unpaid
		siteWithheld += figs.Withheld
		tenants = append(tenants, TenantSnapshot{
			Number:           tenantNumber,
			Name:             renterName,
			Salutation:       ld.renterSalutation,
			MonthlyRent:      monthlyRent,
			Arrears:          figs.Arrears,
			RentDue:          figs.RentDue,
			RenterID:         lease.RenterID,
			AmountRecovered:  rentReceived,
			AgencyCommission: commission,
			CommissionRate:   effectiveRate(commission, rentReceived),
			UnpaidAmount:     figs.Unpaid,
			AmountWithheld:   figs.Withheld,
		})
		tenantNumber++
	}

	// Build formatted site name (mirrors assembler)
	siteName := property.Title
	if property.Neighborhood != "" {
		siteName = fmt.Sprintf("%s - %s", property.Title, property.Neighborhood)
	} else if property.Address.City != "" {
		siteName = fmt.Sprintf("%s - %s", property.Title, property.Address.City)
	}

	snap := PropertySnapshot{
		PropertyID:       property.ID,
		Name:             siteName,
		Tenants:          tenants,
		TotalMonthlyRent: siteMonthlyRent,
		TotalArrears:     siteArrears,
		TotalRentDue:     siteRentDue,
		TotalRecovered:   siteRecovered,
		TotalCommission:  siteCommission,
		TotalUnpaid:      siteUnpaid,
		TotalWithheld:    siteWithheld,
	}
	return snap, pendingLines
}

// ---------------------------------------------------------------------------
// French month formatters (moved from assembler; exported for test access)
// ---------------------------------------------------------------------------

// FrenchMonthShort maps a Go time.Month to the abbreviated French label used
// in the canonical owner-statement template ("Mois recouvrés" column). Matches
// docs/proposals/agency/templates/source/releve_proprietaire.pdf verbatim:
// Sept (not Sep), Oct (3 letters), Aout (no accent), Juil.
func FrenchMonthShort(m time.Month) string {
	switch m {
	case time.January:
		return "Janv"
	case time.February:
		return "Fev"
	case time.March:
		return "Mars"
	case time.April:
		return "Avr"
	case time.May:
		return "Mai"
	case time.June:
		return "Juin"
	case time.July:
		return "Juil"
	case time.August:
		return "Aout"
	case time.September:
		return "Sept"
	case time.October:
		return "Oct"
	case time.November:
		return "Nov"
	case time.December:
		return "Dec"
	}
	return ""
}

// FormatFrenchMonthYear returns "MMM-YYYY" using the French short labels.
// Example: 2026-07-01 → "Juil-2026".
func FormatFrenchMonthYear(t time.Time) string {
	return fmt.Sprintf("%s-%d", FrenchMonthShort(t.Month()), t.Year())
}

// frenchMonthLong returns the full French month name for the Period Label.
func frenchMonthLong(m time.Month) string {
	switch m {
	case time.January:
		return "Janvier"
	case time.February:
		return "Février"
	case time.March:
		return "Mars"
	case time.April:
		return "Avril"
	case time.May:
		return "Mai"
	case time.June:
		return "Juin"
	case time.July:
		return "Juillet"
	case time.August:
		return "Août"
	case time.September:
		return "Septembre"
	case time.October:
		return "Octobre"
	case time.November:
		return "Novembre"
	case time.December:
		return "Décembre"
	}
	return ""
}
