package documentgen

import (
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	financialDomain "maagi/internal/modules/financial/domain"
	aggPkg "maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/i18n"
)

// frenchMonthShort maps a Go time.Month to the abbreviated French label used in
// the canonical owner-statement template ("Mois recouvrés" column). Matches
// docs/proposals/agency/templates/source/releve_proprietaire.pdf verbatim:
// Sept (not Sep), Oct (3 letters), Aout (no accent), Juil. Kept as a function
// rather than a map literal so it doesn't depend on package init order.
//
// The canonical implementation lives in the aggregator package
// (aggPkg.FrenchMonthShort). This local wrapper delegates to it so the
// assembler package tests that call formatFrenchMonthYear continue to compile
// without changes.
func frenchMonthShort(m time.Month) string {
	return aggPkg.FrenchMonthShort(m)
}

// formatFrenchMonthYear returns "MMM-YYYY" using the French short labels.
// Delegates to aggPkg.FormatFrenchMonthYear — the canonical implementation.
func formatFrenchMonthYear(t time.Time) string {
	return aggPkg.FormatFrenchMonthYear(t)
}

// OwnerStatementAssembler assembles multi-property owner account statements.
//
// Phase A (owner-statements-unification): when the aggregator field is set via
// SetAggregator, AssembleData delegates the per-payment loop to
// aggPkg.OwnerStatementAggregator and projects the resulting
// OwnerStatementSnapshot into the template map. The inline loop is preserved
// as a fallback for backward compatibility with existing tests.
type OwnerStatementAssembler struct {
	ownerRepo       ownerDomain.OwnerRepository
	financialRepo   ownerDomain.FinancialRepository
	propertyRepo    propertyDomain.PropertyRepository
	leaseRepo       rentalDomain.LeaseRepository
	renterRepo      rentalDomain.RenterProfileRepository
	rentPaymentRepo rentalDomain.RentPaymentRepository
	expenseRepo     financialDomain.ExpenseRepository // Phase 1: new expense table
	// aggregator is the canonical per-payment loop extracted in Phase A.
	// When non-nil, AssembleData uses it and skips the inline loop.
	aggregator aggPkg.OwnerStatementAggregator
	logger     sharedDomain.Logger
}

// NewOwnerStatementAssembler creates a new owner statement assembler.
// Signature is unchanged from before Phase A — the aggregator is wired
// separately via SetAggregator.
func NewOwnerStatementAssembler(
	ownerRepo ownerDomain.OwnerRepository,
	financialRepo ownerDomain.FinancialRepository,
	propertyRepo propertyDomain.PropertyRepository,
	leaseRepo rentalDomain.LeaseRepository,
	renterRepo rentalDomain.RenterProfileRepository,
	rentPaymentRepo rentalDomain.RentPaymentRepository,
	logger sharedDomain.Logger,
) *OwnerStatementAssembler {
	return &OwnerStatementAssembler{
		ownerRepo:       ownerRepo,
		financialRepo:   financialRepo,
		propertyRepo:    propertyRepo,
		leaseRepo:       leaseRepo,
		renterRepo:      renterRepo,
		rentPaymentRepo: rentPaymentRepo,
		logger:          logger,
	}
}

// SetExpenseRepo wires the new expense repository (financial.expenses) for
// owner-bearer expense lookups. The statement assembler falls back to the
// legacy owner.owner_expenses path if this is nil (backward compat).
func (a *OwnerStatementAssembler) SetExpenseRepo(repo financialDomain.ExpenseRepository) {
	a.expenseRepo = repo
}

// SetAggregator wires the Phase A aggregator. When set, AssembleData delegates
// the per-payment computation to the aggregator and projects the snapshot into
// the template map. The assembler's own per-property loop is bypassed.
func (a *OwnerStatementAssembler) SetAggregator(agg aggPkg.OwnerStatementAggregator) {
	a.aggregator = agg
}

// SupportedEntityType returns "owner"
func (a *OwnerStatementAssembler) SupportedEntityType() string {
	return "owner"
}

// SupportedDocumentTypes returns the document types this assembler supports
func (a *OwnerStatementAssembler) SupportedDocumentTypes() []domain.DocumentType {
	return []domain.DocumentType{domain.TypeStatement}
}

// AssembleData fetches owner data and builds statement template variables.
// EntityRef format: "owner:{ownerID}"
// Options: {"period": "2025-10"} (YYYY-MM format)
//
// When an aggregator has been wired (via SetAggregator), the per-payment loop
// is delegated to it and the result is projected into the template map via
// projectSnapshotToTemplateData. Otherwise the legacy inline loop runs as a
// backward-compatible fallback.
func (a *OwnerStatementAssembler) AssembleData(
	ctx context.Context,
	ref services.EntityRef,
	tenantID sharedDomain.ID,
	options map[string]interface{},
) (map[string]interface{}, error) {
	a.logger.Info("Assembling owner statement data",
		sharedDomain.Field{Key: "owner_id", Value: ref.EntityID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	// Extract billing period from options
	periodStr, ok := options["period"].(string)
	if !ok || periodStr == "" {
		return nil, fmt.Errorf("period option is required (format: YYYY-MM)")
	}

	// Parse period to determine month range
	periodStart, periodEnd, err := parsePeriod(periodStr)
	if err != nil {
		return nil, fmt.Errorf("invalid period format: %w", err)
	}

	// --- Phase A: aggregator path ---
	// When the aggregator is wired, delegate the per-payment computation to it
	// and project the resulting snapshot into the template map.
	if a.aggregator != nil {
		period, err := aggPkg.ParsePeriod(periodStr)
		if err != nil {
			return nil, fmt.Errorf("invalid period format: %w", err)
		}
		snap, err := a.aggregator.Aggregate(ctx, tenantID, ref.EntityID, period, aggPkg.AggregateOptions{})
		if err != nil {
			return nil, fmt.Errorf("aggregator failed: %w", err)
		}
		return a.projectSnapshotToTemplateData(ctx, tenantID, ref.EntityID, periodStart, periodEnd, options, snap)
	}

	// --- Legacy fallback path (no aggregator wired) ---
	// Preserved for backward compatibility with existing tests and callers that
	// have not yet been updated to wire the aggregator. Behaviour is identical
	// to the pre-Phase-A assembler.

	// Fetch owner
	owner, err := a.ownerRepo.GetByID(ctx, tenantID, ref.EntityID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch owner: %w", err)
	}

	// Fetch owner balance
	balance, err := a.financialRepo.GetOwnerBalance(ctx, tenantID, owner.ID)
	if err != nil {
		a.logger.Warn("Failed to fetch owner balance, using zero",
			sharedDomain.Field{Key: "owner_id", Value: owner.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		balance = &ownerDomain.OwnerBalance{
			OwnerID:        owner.ID,
			CurrentBalance: 0,
			Currency:       "XOF",
		}
	}

	// Fetch all properties owned by this owner
	allProperties, _, err := a.propertyRepo.FindByOwner(ctx, owner.ID, tenantID, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch owner properties: %w", err)
	}

	// Filter to only active/rental properties (exclude terminated, sold, inactive, etc.)
	properties := make([]*propertyDomain.Property, 0, len(allProperties))
	for _, p := range allProperties {
		if p.PropertyStatus.IsRentalStatus() {
			properties = append(properties, p)
		}
	}

	// Build sites (properties) with tenant details
	sites := make([]map[string]interface{}, 0)
	var totalMonthlyRents int64 = 0
	var totalRecovered int64 = 0
	var totalDeposit int64 = 0
	var totalUnpaid int64 = 0
	var totalCommission int64 = 0

	for _, property := range properties {
		site, err := a.assembleSiteData(ctx, tenantID, property, periodStart, periodEnd, owner.DefaultCommissionValue)
		if err != nil {
			a.logger.Warn("Failed to assemble site data",
				sharedDomain.Field{Key: "property_id", Value: property.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			continue
		}

		// Skip properties with no active rental engagement — assembleSiteData
		// already restricts the per-lease loop to active/expired leases, so a
		// site with zero tenants here means the property has no renter at all
		// and shouldn't appear on the statement (matches the
		// "actively-managed" definition the statement service enforces).
		if tenants, ok := site["tenants"].([]map[string]interface{}); ok && len(tenants) == 0 {
			continue
		}

		sites = append(sites, site)

		// Aggregate totals
		totalMonthlyRents += toInt64(site["totalMonthlyRent"])
		totalRecovered += toInt64(site["totalRecovered"])
		totalUnpaid += toInt64(site["totalUnpaid"])
		totalCommission += toInt64(site["totalCommission"])
	}

	// Build recap (summary per site)
	recap := make([]map[string]interface{}, 0)
	for _, site := range sites {
		recap = append(recap, map[string]interface{}{
			"site":           site["name"],
			"monthlyRents":   site["totalMonthlyRent"],
			"rentsRecovered": site["totalRecovered"],
			"deposit":        0, // Deposits are one-time, not in monthly statements
			"totalCollected": site["totalRecovered"],
			"totalUnpaid":    site["totalUnpaid"],
		})
	}

	// Fetch expenses for the period.
	// Phase 1+: use the new financial.expenses table when the expense repo is wired.
	// Fallback: legacy owner.owner_expenses via financialRepo.
	expensesList := make([]map[string]interface{}, 0)
	var totalExpenses int64 = 0

	if a.expenseRepo != nil {
		// New path: query financial.expenses for owner-bearer expenses in the period
		newExpenses, err := a.expenseRepo.GetByStatementPeriod(
			ctx, owner.ID, tenantID,
			financialDomain.ExpenseBearerOwner,
			periodStart, periodEnd,
		)
		if err != nil {
			a.logger.Warn("Failed to fetch expenses from financial.expenses",
				sharedDomain.Field{Key: "owner_id", Value: owner.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			for _, expense := range newExpenses {
				expensesList = append(expensesList, map[string]interface{}{
					"date":        expense.IncurredDate.Format("02/01/2006"),
					"description": expense.Description,
					"amount":      expense.TotalAmount.Amount,
				})
				totalExpenses += expense.TotalAmount.Amount
			}
		}
	}

	// Fallback: legacy owner.owner_expenses (for tenants not yet migrated)
	if a.expenseRepo == nil {
		legacyExpenses, err := a.financialRepo.GetExpensesByPeriod(ctx, tenantID, owner.ID, periodStart, periodEnd)
		if err != nil {
			a.logger.Warn("Failed to fetch expenses from legacy owner_expenses",
				sharedDomain.Field{Key: "owner_id", Value: owner.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			legacyExpenses = []ownerDomain.OwnerExpense{}
		}
		for _, expense := range legacyExpenses {
			expensesList = append(expensesList, map[string]interface{}{
				"date":        expense.CreatedAt.Format("02/01/2006"),
				"description": expense.Description,
				"amount":      expense.Amount.Amount,
			})
			totalExpenses += expense.Amount.Amount
		}
	}

	// Calculate final balance to remit
	previousBalance := int64(balance.CurrentBalance)
	balanceToRemit := previousBalance + totalRecovered + totalDeposit - totalExpenses - totalCommission

	// Build owner info
	ownerName := owner.GetFullName()
	if ownerName == " " || ownerName == "" {
		ownerName = owner.Email
	}

	ownerCode := "N/A"
	if owner.OwnerCode != nil {
		ownerCode = *owner.OwnerCode
	}

	// Get property count
	propertyCount := len(properties)

	// Format period for display (full date range for clarity)
	periodLabel := fmt.Sprintf("%s au %s", periodStart.Format("02/01/2006"), periodEnd.Format("02/01/2006"))
	statementDate := periodEnd.Format("02/01/2006")
	city := "Abidjan" // Default city - could be extracted from owner address

	// Currency
	currency := "XOF"
	if len(properties) > 0 && len(sites) > 0 {
		// Use currency from first property payment
		currency = "XOF" // Default
	}

	// Build template data
	data := map[string]interface{}{
		"period":        periodLabel,
		"statementDate": statementDate,
		"city":          city,
		"currency":      currency,
		"owner": map[string]interface{}{
			"name":          ownerName,
			"code":          ownerCode,
			"phone":         owner.Phone,
			"email":         owner.Email,
			"propertyCount": propertyCount,
		},
		"sites":                  sites,
		"recap":                  recap,
		"recapTotalMonthlyRents": totalMonthlyRents,
		"recapTotalRecovered":    totalRecovered,
		"recapTotalDeposit":      totalDeposit,
		"recapTotalCollected":    totalRecovered + totalDeposit,
		"recapTotalUnpaid":       totalUnpaid,
		"expenses":               expensesList,
		"totalExpenses":          totalExpenses,
		"previousBalance":        previousBalance,
		"totalRentsCollected":    totalRecovered,
		"totalDeposits":          totalDeposit,
		"totalCommission":        totalCommission,
		"balanceToRemit":         balanceToRemit,
	}

	// Wave 2.5: Revision header
	data = a.applyRevisionHeader(data, options)

	// Parse billing month from periodStr for entity context (format input: "YYYY-MM", output: "MM-YYYY")
	billingMonthFormatted := fmt.Sprintf("%02d-%d", periodStart.Month(), periodStart.Year())

	// Add entity context for document naming (extracted by DocumentGenerationService before template rendering)
	data["__entity_context"] = map[string]interface{}{
		"entity_type":   "owner",
		"entity_id":     owner.ID.String(),
		"entity_code":   ownerCode,
		"person_name":   ownerName,
		"person_type":   "owner",
		"billing_month": billingMonthFormatted,
	}

	a.logger.Info("Owner statement data assembled successfully",
		sharedDomain.Field{Key: "owner_id", Value: owner.ID.String()},
		sharedDomain.Field{Key: "properties_count", Value: len(properties)},
		sharedDomain.Field{Key: "total_recovered", Value: totalRecovered},
	)

	return data, nil
}

// projectSnapshotToTemplateData projects an OwnerStatementSnapshot (produced by
// the aggregator) into the same template map the PDF template expects. Template
// key names and shapes are IDENTICAL to the legacy inline path — the PDF
// template does not know or care which code path produced the data.
func (a *OwnerStatementAssembler) projectSnapshotToTemplateData(
	ctx context.Context,
	tenantID sharedDomain.ID,
	ownerID sharedDomain.ID,
	periodStart, periodEnd time.Time,
	options map[string]interface{},
	snap *aggPkg.OwnerStatementSnapshot,
) (map[string]interface{}, error) {
	// Project properties → sites
	sites := make([]map[string]interface{}, 0, len(snap.Properties))
	for _, prop := range snap.Properties {
		// Project tenants
		tenants := make([]map[string]interface{}, 0, len(prop.Tenants))
		for _, t := range prop.Tenants {
			tenants = append(tenants, map[string]interface{}{
				"number":           t.Number,
				"name":             t.Name,
				"monthlyRent":      t.MonthlyRent,
				"arrears":          t.Arrears,
				"rentDue":          t.RentDue,
				"amountRecovered":  t.AmountRecovered,
				"monthsRecovered":  t.MonthsRecovered,
				"agencyCommission": t.AgencyCommission,
				"unpaidAmount":     t.UnpaidAmount,
			})
		}
		sites = append(sites, map[string]interface{}{
			"name":             prop.Name,
			"tenants":          tenants,
			"totalMonthlyRent": prop.TotalMonthlyRent,
			"totalArrears":     prop.TotalArrears,
			"totalRentDue":     prop.TotalRentDue,
			"totalRecovered":   prop.TotalRecovered,
			"totalCommission":  prop.TotalCommission,
			"totalUnpaid":      prop.TotalUnpaid,
		})
	}

	// Build recap
	recap := make([]map[string]interface{}, 0, len(sites))
	for _, site := range sites {
		recap = append(recap, map[string]interface{}{
			"site":           site["name"],
			"monthlyRents":   site["totalMonthlyRent"],
			"rentsRecovered": site["totalRecovered"],
			"deposit":        0,
			"totalCollected": site["totalRecovered"],
			"totalUnpaid":    site["totalUnpaid"],
		})
	}

	totalRecovered := snap.Totals.TotalRecovered
	totalDeposit := snap.Totals.TotalDeposit
	totalCommission := snap.Totals.TotalCommission
	totalUnpaid := snap.Totals.TotalUnpaid
	totalMonthlyRents := snap.Totals.TotalMonthlyRents

	// Fetch owner balance — stays in the assembler (not part of aggregator scope)
	var previousBalance int64
	balance, err := a.financialRepo.GetOwnerBalance(ctx, tenantID, ownerID)
	if err != nil {
		a.logger.Warn("Failed to fetch owner balance, using zero",
			sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	} else {
		previousBalance = int64(balance.CurrentBalance)
	}

	// Fetch expenses — stays in the assembler (expense aggregation is a later phase)
	expensesList := make([]map[string]interface{}, 0)
	var totalExpenses int64 = 0

	if a.expenseRepo != nil {
		newExpenses, err := a.expenseRepo.GetByStatementPeriod(
			ctx, ownerID, tenantID,
			financialDomain.ExpenseBearerOwner,
			periodStart, periodEnd,
		)
		if err != nil {
			a.logger.Warn("Failed to fetch expenses from financial.expenses",
				sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			for _, expense := range newExpenses {
				expensesList = append(expensesList, map[string]interface{}{
					"date":        expense.IncurredDate.Format("02/01/2006"),
					"description": expense.Description,
					"amount":      expense.TotalAmount.Amount,
				})
				totalExpenses += expense.TotalAmount.Amount
			}
		}
	} else {
		legacyExpenses, err := a.financialRepo.GetExpensesByPeriod(ctx, tenantID, ownerID, periodStart, periodEnd)
		if err != nil {
			a.logger.Warn("Failed to fetch expenses from legacy owner_expenses",
				sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			legacyExpenses = []ownerDomain.OwnerExpense{}
		}
		for _, expense := range legacyExpenses {
			expensesList = append(expensesList, map[string]interface{}{
				"date":        expense.CreatedAt.Format("02/01/2006"),
				"description": expense.Description,
				"amount":      expense.Amount.Amount,
			})
			totalExpenses += expense.Amount.Amount
		}
	}

	balanceToRemit := previousBalance + totalRecovered + totalDeposit - totalExpenses - totalCommission

	// Period display strings
	periodLabel := fmt.Sprintf("%s au %s", periodStart.Format("02/01/2006"), periodEnd.Format("02/01/2006"))
	statementDate := periodEnd.Format("02/01/2006")

	// Build template data — same keys as the legacy path
	data := map[string]interface{}{
		"period":        periodLabel,
		"statementDate": statementDate,
		"city":          "Abidjan",
		"currency":      snap.Currency,
		"owner": map[string]interface{}{
			"name":          snap.Owner.Name,
			"code":          snap.Owner.Code,
			"phone":         snap.Owner.Phone,
			"email":         snap.Owner.Email,
			"propertyCount": len(snap.Properties),
		},
		"sites":                  sites,
		"recap":                  recap,
		"recapTotalMonthlyRents": totalMonthlyRents,
		"recapTotalRecovered":    totalRecovered,
		"recapTotalDeposit":      totalDeposit,
		"recapTotalCollected":    totalRecovered + totalDeposit,
		"recapTotalUnpaid":       totalUnpaid,
		"expenses":               expensesList,
		"totalExpenses":          totalExpenses,
		"previousBalance":        previousBalance,
		"totalRentsCollected":    totalRecovered,
		"totalDeposits":          totalDeposit,
		"totalCommission":        totalCommission,
		"balanceToRemit":         balanceToRemit,
	}

	// Revision header (same logic as legacy path)
	data = a.applyRevisionHeader(data, options)

	// Entity context
	billingMonthFormatted := fmt.Sprintf("%02d-%d", periodStart.Month(), periodStart.Year())
	data["__entity_context"] = map[string]interface{}{
		"entity_type":   "owner",
		"entity_id":     snap.Owner.ID.String(),
		"entity_code":   snap.Owner.Code,
		"person_name":   snap.Owner.Name,
		"person_type":   "owner",
		"billing_month": billingMonthFormatted,
	}

	a.logger.Info("Owner statement data assembled via aggregator",
		sharedDomain.Field{Key: "owner_id", Value: snap.Owner.ID.String()},
		sharedDomain.Field{Key: "properties_count", Value: len(snap.Properties)},
		sharedDomain.Field{Key: "total_recovered", Value: totalRecovered},
	)

	return data, nil
}

// applyRevisionHeader adds the revision_number and revision_header keys to data.
// Wave 2.5: when revision_number > 1, include a localised "Revised on {date},
// supersedes version from {date}" header line.
func (a *OwnerStatementAssembler) applyRevisionHeader(data map[string]interface{}, options map[string]interface{}) map[string]interface{} {
	lang := "fr"
	if l, ok := options["language"].(string); ok && l != "" {
		lang = l
	}

	revisionNumber := 0
	if rn, ok := options["revision_number"].(int); ok {
		revisionNumber = rn
	}

	revisionHeader := ""
	if revisionNumber > 1 {
		supersededAt := ""
		if sa, ok := options["superseded_at"].(string); ok {
			supersededAt = sa
		}
		originalCreatedAt := ""
		if oca, ok := options["supersedes_created_at"].(string); ok {
			originalCreatedAt = oca
		}
		templateData := map[string]interface{}{
			"SupersededAt": supersededAt,
			"OriginalDate": originalCreatedAt,
		}
		revisionHeader = i18n.T(lang, "StatementRevisionHeader", templateData)
	}

	data["revision_number"] = revisionNumber
	data["revision_header"] = revisionHeader
	return data
}

// assembleSiteData builds data for a single property (site)
func (a *OwnerStatementAssembler) assembleSiteData(
	ctx context.Context,
	tenantID sharedDomain.ID,
	property *propertyDomain.Property,
	periodStart, periodEnd time.Time,
	commissionRate float64,
) (map[string]interface{}, error) {
	// Get active leases for this property
	leases, err := a.leaseRepo.FindByProperty(ctx, property.ID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch leases: %w", err)
	}

	// Build tenant list for this site
	tenants := make([]map[string]interface{}, 0)
	var siteMonthlyRent int64 = 0
	var siteArrears int64 = 0
	var siteRentDue int64 = 0
	var siteRecovered int64 = 0
	var siteCommission int64 = 0
	var siteUnpaid int64 = 0

	tenantNumber := 1
	for _, lease := range leases {
		// Only include active or recently active leases
		if lease.Status != rentalDomain.LeaseStatusActive && lease.Status != rentalDomain.LeaseStatusExpired {
			continue
		}

		// Get renter info
		var renterName string
		if lease.RenterID != nil && !lease.RenterID.IsEmpty() {
			renter, err := a.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
			if err == nil && renter != nil {
				renterName = renter.GetFullName()
			}
		}
		if renterName == "" {
			renterName = "Locataire inconnu"
		}

		// Get all payments for this lease
		payments, err := a.rentPaymentRepo.FindByLease(ctx, lease.ID, tenantID)
		if err != nil {
			a.logger.Warn("Failed to fetch payments for lease",
				sharedDomain.Field{Key: "lease_id", Value: lease.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			payments = []*rentalDomain.RentPayment{}
		}

		// Calculate arrears (overdue before period). IsFullyPaid covers both Paid
		// and Overpaid — overpaid rows have a zero or negative remaining balance,
		// so the previous Status != Paid check was including them but contributing
		// 0; this is just clearer and matches the domain helper directly.
		var arrears int64 = 0
		for _, payment := range payments {
			if payment.DueDate.Before(periodStart) && !payment.IsFullyPaid() {
				arrears += payment.GetRemainingBalance().Amount
			}
		}

		// Calculate rent due + recovered for this period.
		//
		// Recovery rules (must agree with the lease-list aggregator at
		// rental.PaymentService.GetTotalCollected — that's the existing source of
		// truth users compare the PDF against):
		//   - Paid      → AmountPaid recovered, month label "MMM-YYYY"
		//   - Overpaid  → AmountPaid recovered, month label "MMM-YYYY"
		//   - Partial   → AmountPaid recovered, month label "Acpte MMM-YYYY"
		//   - Overdue / Pending / other → 0 recovered, no month label
		//
		// monthsRecovered (PDF column "Mois recouvrés") is the user-facing label
		// describing WHICH billing months the payments covered — NOT a count.
		// See docs/proposals/agency/templates/source/releve_proprietaire.pdf for
		// the canonical format. Examples:
		//   "Sept-2025"                        — full payment for September
		//   "Acpte Oct-2025"                   — partial payment for October
		//   "Aout-2025 - Sept-2025"            — paid for two months in one go
		//   "Sld Sept-2025 - Acpte Oct-2025"   — settled prior + advance next
		//                                        (Sld semantics deferred; needs
		//                                        cross-payment allocation logic)
		//
		// Previously the code only counted Status == Paid, which silently dropped
		// Partial (e.g. 200 000 of a 400 000 cheque) and Overpaid (e.g. 800 000 on
		// a 400 000 due) — produced a PDF showing 0 FCFA total despite real cash
		// having been received. See docs/proposals/agency/owner-statements-unification.md
		// for the broader refactor that extracts this loop as a shared aggregator.
		var rentDue int64 = 0
		var amountRecovered int64 = 0
		var monthLabels []string

		for _, payment := range payments {
			// Check if payment is within the billing period
			if payment.DueDate.Before(periodStart) || payment.DueDate.After(periodEnd) {
				continue
			}

			rentDue += payment.AmountDue.Amount

			switch payment.Status {
			case rentalDomain.PaymentStatusPaid,
				rentalDomain.PaymentStatusOverpaid,
				rentalDomain.PaymentStatusPartial:
				amountRecovered += payment.AmountPaid.Amount
				if payment.AmountPaid.Amount > 0 {
					label := formatFrenchMonthYear(payment.DueDate)
					if payment.Status == rentalDomain.PaymentStatusPartial {
						label = "Acpte " + label
					}
					monthLabels = append(monthLabels, label)
				}
			}
		}
		monthsRecovered := strings.Join(monthLabels, " - ")

		// Calculate commission on recovered cash (not on rentDue)
		commission := int64(float64(amountRecovered) * commissionRate / 100)

		// Unpaid for the period: sum per-payment remaining balance, clamped at 0
		// so overpaid rows (negative remaining balance) don't subtract from the total.
		var unpaid int64 = 0
		for _, payment := range payments {
			if payment.DueDate.Before(periodStart) || payment.DueDate.After(periodEnd) {
				continue
			}
			remaining := payment.GetRemainingBalance().Amount
			if remaining > 0 {
				unpaid += remaining
			}
		}

		// Add to site totals
		monthlyRent := lease.MonthlyRent.Amount
		siteMonthlyRent += monthlyRent
		siteArrears += arrears
		siteRentDue += rentDue
		siteRecovered += amountRecovered
		siteCommission += commission
		siteUnpaid += unpaid

		// Build tenant entry
		tenants = append(tenants, map[string]interface{}{
			"number":           tenantNumber,
			"name":             renterName,
			"monthlyRent":      monthlyRent,
			"arrears":          arrears,
			"rentDue":          rentDue,
			"amountRecovered":  amountRecovered,
			"monthsRecovered":  monthsRecovered,
			"agencyCommission": commission,
			"unpaidAmount":     unpaid,
		})

		tenantNumber++
	}

	// Build site name
	siteName := property.Title
	if property.Neighborhood != "" {
		siteName = fmt.Sprintf("%s - %s", property.Title, property.Neighborhood)
	} else if property.Address.City != "" {
		siteName = fmt.Sprintf("%s - %s", property.Title, property.Address.City)
	}

	site := map[string]interface{}{
		"name":             siteName,
		"tenants":          tenants,
		"totalMonthlyRent": siteMonthlyRent,
		"totalArrears":     siteArrears,
		"totalRentDue":     siteRentDue,
		"totalRecovered":   siteRecovered,
		"totalCommission":  siteCommission,
		"totalUnpaid":      siteUnpaid,
	}

	return site, nil
}

// Helper functions

// parsePeriod converts "YYYY-MM" to start and end dates
func parsePeriod(period string) (time.Time, time.Time, error) {
	t, err := time.Parse("2006-01", period)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0).Add(-time.Second) // Last second of the month

	return start, end, nil
}

// formatMonth returns French month name with year
func formatMonth(month time.Month, lang string) string {
	frenchMonths := map[time.Month]string{
		time.January:   "Janvier",
		time.February:  "Février",
		time.March:     "Mars",
		time.April:     "Avril",
		time.May:       "Mai",
		time.June:      "Juin",
		time.July:      "Juillet",
		time.August:    "Août",
		time.September: "Septembre",
		time.October:   "Octobre",
		time.November:  "Novembre",
		time.December:  "Décembre",
	}

	if lang == "fr" {
		if name, ok := frenchMonths[month]; ok {
			return name
		}
	}

	return month.String()
}

// toInt64 safely converts interface{} to int64
func toInt64(v interface{}) int64 {
	switch val := v.(type) {
	case int64:
		return val
	case int:
		return int64(val)
	case float64:
		return int64(val)
	default:
		return 0
	}
}
