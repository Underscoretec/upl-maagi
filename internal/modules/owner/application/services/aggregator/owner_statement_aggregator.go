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
	Number           int    // 1-based display index within the site
	Name             string // renter full name or "Locataire inconnu"
	MonthlyRent      int64  // lease.MonthlyRent.Amount
	Arrears          int64  // sum of remaining balances for pre-period unpaid rows
	RentDue          int64  // sum of AmountDue for in-period payments
	AmountRecovered  int64  // sum of AmountPaid for cleared in-period paid/partial/overpaid
	MonthsRecovered  string // French month labels, e.g. "Juil-2026" or "Acpte Juil-2026"
	AgencyCommission int64  // AmountRecovered * commissionRate / 100
	UnpaidAmount     int64  // sum of clamped remaining balances for in-period payments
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
}

// ExpenseLine is a single expense item for the period attributed to the owner.
// Populated by the aggregator from financial.expenses (F3); consumed by every
// reader path (statement service, portal service, assembler).
type ExpenseLine struct {
	// ID is the financial.expenses primary key — needed by the portal service
	// to deduplicate across the 12-month annual loop.
	ID          sharedDomain.ID
	Date        string // "DD/MM/YYYY"
	Description string
	Category    string
	VendorName  string
	// Amount is in minor currency units (XOF exponent=0, so same as major units).
	Amount int64
}

// FinancialExpenseRow is the minimal projection the aggregator reads from
// financial.expenses. Defined here so the aggregator package does not depend
// on the financial module's full Expense aggregate.
type FinancialExpenseRow struct {
	ID           sharedDomain.ID
	PropertyID   *sharedDomain.ID
	VendorName   string
	Category     string
	Description  string
	IncurredDate string // "DD/MM/YYYY" — pre-formatted for template output
	// TotalAmount is in minor currency units stored in JSONB amount->>'amount'.
	TotalAmount int64
	Status      string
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
	ownerRepo       ownerDomain.OwnerRepository
	propertyRepo    propertyDomain.PropertyRepository
	leaseRepo       rentalDomain.LeaseRepository
	renterRepo      rentalDomain.RenterProfileRepository
	rentPaymentRepo rentalDomain.RentPaymentRepository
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
	logger                     sharedDomain.Logger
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
	rentPaymentRepo rentalDomain.RentPaymentRepository,
	expenseReader ExpenseReader,
	logger sharedDomain.Logger,
) OwnerStatementAggregator {
	return &ownerStatementAggregatorImpl{
		ownerRepo:       ownerRepo,
		propertyRepo:    propertyRepo,
		leaseRepo:       leaseRepo,
		renterRepo:      renterRepo,
		rentPaymentRepo: rentPaymentRepo,
		expenseReader:   expenseReader,
		logger:          logger,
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
	attrs      LeaseScheduleAttributes
	payments   []*rentalDomain.RentPayment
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

	// One invoice-ledger read per lease for this single period.
	resolve := a.singlePeriodInvoiceResolver(ctx, tenantID, period)
	snap := a.assembleForPeriod(ctx, tenantID, ownerID, header, props, period, opts, resolve)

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
	figs := a.yearInvoiceFigures(ctx, tenantID, year, props)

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
			ld := leaseData{lease: lease, renterName: a.renterName(ctx, tenantID, lease)}
			if payments, perr := a.rentPaymentRepo.FindByLease(ctx, lease.ID, tenantID); perr != nil {
				a.logger.Warn("Failed to fetch payments for lease",
					sharedDomain.Field{Key: "lease_id", Value: lease.ID.String()},
					sharedDomain.Field{Key: "error", Value: perr.Error()},
				)
			} else {
				ld.payments = payments
			}
			if a.leaseScheduleAttrProvider != nil {
				if attrs, attrErr := a.leaseScheduleAttrProvider.GetLeaseScheduleAttributes(ctx, lease.ID, tenantID); attrErr != nil {
					a.logger.Warn("failed to fetch lease schedule attributes; falling back to monthly-equivalent attribution",
						sharedDomain.Field{Key: "lease_id", Value: lease.ID.String()},
						sharedDomain.Field{Key: "error", Value: attrErr.Error()},
					)
				} else {
					ld.attrs = attrs
				}
			}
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
	name := "Locataire inconnu"
	if lease.RenterID != nil && !lease.RenterID.IsEmpty() {
		renter, err := a.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
		if err == nil && renter != nil {
			name = renter.GetFullName()
		}
	}
	return name
}

// singlePeriodInvoiceResolver returns a resolver that reads invoice-ledger figures
// for one lease and one period, falling back (ok=false) on a nil reader or error.
func (a *ownerStatementAggregatorImpl) singlePeriodInvoiceResolver(ctx context.Context, tenantID sharedDomain.ID, period Period) invoiceFiguresResolver {
	return func(leaseID sharedDomain.ID) (MonthlyLeaseFigures, bool) {
		if a.invoiceReader == nil {
			return MonthlyLeaseFigures{}, false
		}
		figs, err := a.invoiceReader.OwnerStatementFiguresForLease(ctx, leaseID, tenantID, period.Start, period.End)
		if err != nil {
			a.logger.Warn("owner statement: invoice figures failed, falling back to rent_payments",
				sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			return MonthlyLeaseFigures{}, false
		}
		return figs, true
	}
}

// yearFigures holds a lease's 12 months of invoice figures plus per-month ok flags.
type yearFigures struct {
	months [12]MonthlyLeaseFigures
	ok     [12]bool
}

// yearInvoiceFigures pre-resolves, for every invoice-mode lease, its 12 months of
// invoice-ledger figures — one batched read per lease when the reader supports it,
// else 12 single-period reads (each failed read leaves that month ok=false → the
// rent_payments fallback, matching per-month Aggregate behaviour).
func (a *ownerStatementAggregatorImpl) yearInvoiceFigures(ctx context.Context, tenantID sharedDomain.ID, year int, props []propertyLeases) map[sharedDomain.ID]yearFigures {
	out := map[sharedDomain.ID]yearFigures{}
	if a.invoiceReader == nil {
		return out
	}
	batched, hasBatch := a.invoiceReader.(BatchedOwnerStatementInvoiceReader)
	for _, pl := range props {
		for _, ld := range pl.leases {
			if ld.lease.BillingMode != rentalDomain.BillingModeInvoice {
				continue
			}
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
					a.logger.Warn("owner statement: invoice figures failed, falling back to rent_payments",
						sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
						sharedDomain.Field{Key: "error", Value: err.Error()},
					)
					continue
				}
				yf.months[m-1] = mf
				yf.ok[m-1] = true
			}
			out[leaseID] = yf
		}
	}
	return out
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
	var grandTotalMonthlyRents, grandTotalRecovered, grandTotalDeposit, grandTotalUnpaid, grandTotalCommission int64

	for _, pl := range props {
		propSnap, pending := a.computeProperty(pl.property, pl.leases, period, pl.commissionValue, pl.commissionType, opts, resolveInvoice)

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
	}

	expenseLines, grandTotalExpenses := a.expensesForPeriod(ctx, tenantID, ownerID, period)

	totals := SnapshotTotals{
		TotalMonthlyRents: grandTotalMonthlyRents,
		TotalRecovered:    grandTotalRecovered,
		TotalDeposit:      grandTotalDeposit,
		TotalUnpaid:       grandTotalUnpaid,
		TotalCommission:   grandTotalCommission,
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
					ID:          row.ID,
					Date:        row.IncurredDate,
					Description: row.Description,
					Category:    row.Category,
					VendorName:  row.VendorName,
					Amount:      row.TotalAmount,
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

	tenantNumber := 1
	for _, ld := range leases {
		lease := ld.lease
		// Only include active or recently active leases (mirrors assembler filter)
		if lease.Status != rentalDomain.LeaseStatusActive && lease.Status != rentalDomain.LeaseStatusExpired {
			continue
		}

		renterName := ld.renterName

		// IF-7 — an invoice-mode lease's figures come from the invoice ledger,
		// not rent_payments. Invoices carry explicit periods, so this path skips
		// the cadence/attribution machinery below. billing_mode is the gate (an
		// invoice-mode lease only exists once generation was enabled). Falls back
		// to the rent_payments path on a reader error.
		if lease.BillingMode == rentalDomain.BillingModeInvoice {
			if figs, ok := resolveInvoice(lease.ID); ok {
				// §8 — the statement sums the commission POSTED to the ledger for the
				// period (honouring whatever the posting path resolved: % or fixed,
				// incl. per-unit/per-lease overrides), so the payout equals what was
				// booked. Only when no commission leg was posted (legacy / pre-
				// conversion lease) does it fall back to re-computing from the owner/
				// engagement commission on the commission-eligible recovered share (2c).
				commission := figs.PostedCommission
				if !figs.HasPostedCommission {
					commission = commissionFor(commissionType, commissionRate, figs.CommissionableRecovered)
				}
				monthlyRent := lease.MonthlyRent.Amount
				siteMonthlyRent += monthlyRent
				siteArrears += figs.Arrears
				siteRentDue += figs.RentDue
				siteRecovered += figs.Recovered
				siteCommission += commission
				siteUnpaid += figs.Unpaid
				tenants = append(tenants, TenantSnapshot{
					Number:           tenantNumber,
					Name:             renterName,
					MonthlyRent:      monthlyRent,
					Arrears:          figs.Arrears,
					RentDue:          figs.RentDue,
					AmountRecovered:  figs.Recovered,
					AgencyCommission: commission,
					UnpaidAmount:     figs.Unpaid,
				})
				tenantNumber++
				continue
			}
		}

		payments := ld.payments

		// Arrears: pre-period rows with a positive remaining balance.
		// IsFullyPaid covers both Paid and Overpaid (zero or negative remaining).
		var arrears int64
		for _, p := range payments {
			if p.DueDate.Before(period.Start) && !p.IsFullyPaid() {
				arrears += p.GetRemainingBalance().Amount
			}
		}

		// In-period aggregation.
		//
		// Recovery rules (Q1 + Q2 from decisions.md):
		//   ClearanceStatusPending + PendingAmount > 0 → NOT recovered; goes to ScheduledRecovery
		//   ClearanceStatusCleared, Status Paid/Overpaid/Partial → AmountPaid recovered
		//   Status Overdue / Pending / other → 0 recovered
		//
		// Q1 (Overpaid): recovered = AmountPaid.Amount (full cash received, no clamping).
		// Q2 (Pending-clearance): count when cleared, not when recorded (clearance mode).
		//
		// Attribution date selection:
		//   clearance (default): DueDate governs in-period membership; ClearanceStatus gates recovery.
		//   deposit: PaidDate governs in-period membership when non-nil, DueDate otherwise.
		//     Rationale: PaidDate is the day the agency logged the receipt — the bank-statement
		//     date agencies want to reconcile against. DueDate is used as a proxy only when
		//     PaidDate is absent (e.g. manually-inserted opening-balance rows). ScheduledRecovery
		//     still populates regardless of mode for pending-clearance payments.
		//
		// Wave 1E.1.10.2 — per-cadence period attribution.
		// For non-monthly cadences, a single payment covers multiple consumed
		// months. We attribute the full payment to the FIRST covered month
		// (v1 — proportional split across covered months is a TODO). The
		// in-period check becomes "does the first covered month fall in the
		// statement period?" — which for monthly cadence collapses to the
		// pre-1E behaviour (anchor's calendar month IS the first covered
		// month). FirstCoveredMonth rolls the anchor back for arrears+non-
		// monthly so a quarterly+arrears payment with due_date 2026-09-30
		// is attributed to the Jul-2026 statement, not the Sep one.
		mode := opts.AttributionMode
		if mode == "" {
			mode = AttributionModeClearance
		}

		// Schedule attributes are pre-fetched once in loadOwnerLeases (period-
		// independent). A zero-value LeaseScheduleAttributes falls through to
		// monthly-equivalent behaviour everywhere.
		leaseAttrs := ld.attrs

		var rentDue int64
		var amountRecovered int64
		var monthLabels []string

		for _, p := range payments {
			// Determine the date that governs in-period membership for this payment.
			var attributionDate time.Time
			switch mode {
			case AttributionModeDeposit:
				// deposit mode: use PaidDate (actual recording date) if set; fall back to DueDate.
				if p.PaidDate != nil {
					attributionDate = *p.PaidDate
				} else {
					attributionDate = p.DueDate
				}
			default:
				// clearance mode (default): DueDate governs period membership.
				attributionDate = p.DueDate
			}

			// Wave 1E.1.10.2: transform the anchor into the first month of the
			// consumed window. For monthly cadence (and the provider-unwired
			// fallback) this is a no-op — FirstCoveredMonth returns the
			// anchor's calendar month untransformed. For non-monthly arrears
			// it rolls the anchor back by (months_per_period - 1) so a
			// quarterly+arrears payment with due_date Sep 30 attributes to
			// the Jul statement rather than Sep.
			firstCovered := FirstCoveredMonth(attributionDate, leaseAttrs.Basis, leaseAttrs.Frequency)
			if firstCovered.Before(period.Start) || firstCovered.After(period.End) {
				continue
			}

			// rentDue uses DueDate for the contractual-obligation anchor, BUT
			// for non-monthly cadences we apply the same FirstCoveredMonth
			// transform: the obligation is "owed for" the consumed-month
			// view, not the due_date month. For monthly this collapses to
			// the previous behaviour (DueDate-in-period check). For non-
			// monthly arrears it ensures rentDue increments in the same
			// statement period as amountRecovered, instead of getting
			// stranded in the due_date's month with no corresponding
			// recovery row.
			rentDueAnchor := FirstCoveredMonth(p.DueDate, leaseAttrs.Basis, leaseAttrs.Frequency)
			if !rentDueAnchor.Before(period.Start) && !rentDueAnchor.After(period.End) {
				rentDue += p.AmountDue.Amount
			}

			// Q2: pending-clearance payments surface as memo lines, not as recovered cash.
			// This applies regardless of attribution mode — a pending cheque is not yet
			// settled cash in either accounting convention.
			if p.ClearanceStatus == rentalDomain.ClearanceStatusPending && p.PendingAmount > 0 {
				ref := p.PendingTransactionID
				pendingLines = append(pendingLines, ScheduledRecoveryLine{
					TenantName:    renterName,
					Amount:        p.PendingAmount,
					Currency:      p.AmountDue.Currency,
					PaymentMethod: p.PendingPaymentMethod,
					Reference:     ref,
					RecordedAt:    p.DueDate,
				})
				continue
			}

			// Standard recovery rules (Q1 preserved from assembler)
			switch p.Status {
			case rentalDomain.PaymentStatusPaid,
				rentalDomain.PaymentStatusOverpaid,
				rentalDomain.PaymentStatusPartial:
				amountRecovered += p.AmountPaid.Amount
				if p.AmountPaid.Amount > 0 {
					// Wave 1E.1.10.2: use the consumed-month anchor for the
					// label too so a quarterly+arrears row shows "Juil-2026"
					// (the first covered month) on the Jul statement, not
					// "Sep-2026" (the due_date's month). For monthly leases
					// FirstCoveredMonth returns the due_date's month so the
					// label is unchanged.
					labelAnchor := FirstCoveredMonth(p.DueDate, leaseAttrs.Basis, leaseAttrs.Frequency)
					label := FormatFrenchMonthYear(labelAnchor)
					if p.Status == rentalDomain.PaymentStatusPartial {
						label = "Acpte " + label
					}
					monthLabels = append(monthLabels, label)
				}
			}
		}
		// ─── Wave 1E.1.10.3 — synthetic recovered-rent rows for prepaid months ───
		//
		// In the Ivorian convention (and any tenant with prepaid_rent_months>0),
		// the first N months of rent are collected at lease-creation time as
		// part of the first-payment artefact — NOT as rows in rental.rent_payments.
		// Without synthesis here, owner statements for months covered by the
		// prepaid window would show 0 recovered rent, which is wrong: the cash
		// arrived; the owner is owed (and earned) it for the consumed month.
		//
		// We emit one synthetic recovered row per covered prepaid month inside
		// the period. The synthetic row contributes to amountRecovered, rentDue,
		// and the MonthsRecovered label (with an explicit "Prépayé" prefix so
		// the UI can flag it as sourced from the first-payment artefact).
		//
		// Skipped silently when no provider is wired (legacy/test paths) so
		// pre-1E callers keep their existing behaviour. Reuses leaseAttrs
		// fetched above the payment loop to avoid a second provider hit.
		if leaseAttrs.PrepaidRentMonths > 0 {
			rentForPrepaid := leaseAttrs.MonthlyRent.Amount
			if rentForPrepaid == 0 {
				// MonthlyRent might be unset by the adapter; fall back to the lease's own value.
				rentForPrepaid = lease.MonthlyRent.Amount
			}
			prepaidStart := lease.StartDate
			for i := 0; i < leaseAttrs.PrepaidRentMonths; i++ {
				// addMonthsToYearMonth is in the rental domain (Wave 1D); we replicate
				// the integer-arithmetic month roll here to avoid the cross-module import.
				y, m, _ := prepaidStart.Date()
				targetMonths := int(m) - 1 + i
				targetYear := y + targetMonths/12
				targetMonth := time.Month(targetMonths%12 + 1)
				prepaidMonthStart := time.Date(targetYear, targetMonth, 1, 0, 0, 0, 0, prepaidStart.Location())

				// In-period check: the prepaid month must overlap the statement period.
				if prepaidMonthStart.Before(period.Start) || prepaidMonthStart.After(period.End) {
					continue
				}

				rentDue += rentForPrepaid
				amountRecovered += rentForPrepaid
				monthLabels = append(monthLabels, "Prépayé "+FormatFrenchMonthYear(prepaidMonthStart))
			}
		}

		monthsRecovered := strings.Join(monthLabels, " - ")

		// Commission on recovered cash (not on rentDue)
		commission := commissionFor(commissionType, commissionRate, amountRecovered)

		// Unpaid: sum per-payment remaining balances, clamped at 0 so overpaid
		// rows (negative remaining) don't subtract from the total.
		var unpaid int64
		for _, p := range payments {
			if p.DueDate.Before(period.Start) || p.DueDate.After(period.End) {
				continue
			}
			if remaining := p.GetRemainingBalance().Amount; remaining > 0 {
				unpaid += remaining
			}
		}

		monthlyRent := lease.MonthlyRent.Amount
		siteMonthlyRent += monthlyRent
		siteArrears += arrears
		siteRentDue += rentDue
		siteRecovered += amountRecovered
		siteCommission += commission
		siteUnpaid += unpaid

		tenants = append(tenants, TenantSnapshot{
			Number:           tenantNumber,
			Name:             renterName,
			MonthlyRent:      monthlyRent,
			Arrears:          arrears,
			RentDue:          rentDue,
			AmountRecovered:  amountRecovered,
			MonthsRecovered:  monthsRecovered,
			AgencyCommission: commission,
			UnpaidAmount:     unpaid,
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
