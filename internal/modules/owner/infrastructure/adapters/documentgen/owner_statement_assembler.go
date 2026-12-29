package documentgen

import (
	"context"
	"fmt"
	"regexp"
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

// OwnerStatementAssembler assembles multi-property owner account statements.
//
// AssembleData takes its figures from aggPkg.OwnerStatementAggregator (wired
// with SetAggregator) and projects the snapshot into the template map.
type OwnerStatementAssembler struct {
	attributionMode attributionModeReader // agency attribution mode; nil = clearance
	ownerRepo       ownerDomain.OwnerRepository
	financialRepo   ownerDomain.FinancialRepository
	propertyRepo    propertyDomain.PropertyRepository
	leaseRepo       rentalDomain.LeaseRepository
	renterRepo      rentalDomain.RenterProfileRepository
	expenseRepo     financialDomain.ExpenseRepository // Phase 1: new expense table
	agencyDetails   services.AgencyDetailsProvider    // the agency's city for the date line; nil: none
	reviewReader    reviewTotals                      // lines still under review, for the statement note
	// aggregator computes the statement's figures; required.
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
	logger sharedDomain.Logger,
) *OwnerStatementAssembler {
	return &OwnerStatementAssembler{
		ownerRepo:     ownerRepo,
		financialRepo: financialRepo,
		propertyRepo:  propertyRepo,
		leaseRepo:     leaseRepo,
		renterRepo:    renterRepo,
		logger:        logger,
	}
}

// SetExpenseRepo wires the new expense repository (financial.expenses) for
// owner-bearer expense lookups. The statement assembler falls back to the
// legacy owner.owner_expenses path if this is nil (backward compat).
func (a *OwnerStatementAssembler) SetExpenseRepo(repo financialDomain.ExpenseRepository) {
	a.expenseRepo = repo
}

// SetAgencyDetails wires the agency details, whose city the statement's date line prints. Without it (or without
// a known city) the statement carries no city.
func (a *OwnerStatementAssembler) SetAgencyDetails(p services.AgencyDetailsProvider) {
	a.agencyDetails = p
}

// agencyCity is the agency's city, or "" when unknown: there is no default city.
func (a *OwnerStatementAssembler) agencyCity(ctx context.Context, tenantID sharedDomain.ID, lang string) string {
	if a.agencyDetails == nil {
		return ""
	}
	d, err := a.agencyDetails.AgencyDocumentDetails(ctx, tenantID, lang)
	if err != nil || d == nil {
		return ""
	}
	return d.City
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

	// Statement period: a calendar month ("period") or any range
	// ("period_start"/"period_end").
	period, err := statementPeriodFromOptions(options)
	if err != nil {
		return nil, err
	}
	periodStart, periodEnd := period.Start, period.End

	// The statement's figures come from the aggregator.
	if a.aggregator == nil {
		return nil, fmt.Errorf("owner statement aggregator is not configured")
	}
	snap, err := a.aggregator.Aggregate(ctx, tenantID, ref.EntityID, period, a.aggregateOptions(ctx, tenantID))
	if err != nil {
		return nil, fmt.Errorf("aggregator failed: %w", err)
	}
	return a.projectSnapshotToTemplateData(ctx, tenantID, ref.EntityID, periodStart, periodEnd, options, snap)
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
				"amountWithheld":   t.AmountWithheld,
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
			"totalWithheld":    prop.TotalWithheld,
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

	// Expense lines come from the snapshot: the aggregator's read covers the
	// owner's costs and the period's advance recoveries (purpose
	// advance_recovery), so the payable subtracts both.
	expensesList := make([]map[string]interface{}, 0, len(snap.Expenses))
	var totalExpenses int64 = 0
	lang := "fr"
	if l, ok := options["language"].(string); ok && l != "" {
		lang = l
	}
	for _, line := range snap.Expenses {
		item := expenseLineTemplateItem(line)
		localizeReserveLine(lang, line, item)
		expensesList = append(expensesList, item)
		totalExpenses += line.Amount
	}

	balanceToRemit := previousBalance + totalRecovered + totalDeposit - totalExpenses - totalCommission

	// The owner's title and its manager's, in the document language (French by
	// default). Best effort: a failed read leaves them empty.
	var ownerCiv, ownerRepCiv string
	if a.ownerRepo != nil {
		lang := "fr"
		if l, ok := options["language"].(string); ok && l != "" {
			lang = l
		}
		// None when the agency does not name people with their title.
		if o, oErr := a.ownerRepo.GetByID(ctx, tenantID, ownerID); oErr == nil && o != nil && sharedDomain.PartyTitlesShown(ctx, tenantID) {
			ownerCiv = sharedDomain.SalutationLabel(o.Salutation, lang)
			ownerRepCiv = sharedDomain.SalutationLabel(o.ManagerSalutation, lang)
		}
	}

	// Period display strings
	rangeWord := "au"
	if lang == "en" {
		rangeWord = "to"
	}
	periodLabel := fmt.Sprintf("%s %s %s", periodStart.Format("02/01/2006"), rangeWord, periodEnd.Format("02/01/2006"))
	statementDate := periodEnd.Format("02/01/2006")

	// Build template data — same keys as the legacy path
	data := map[string]interface{}{
		"period":        periodLabel,
		"statementDate": statementDate,
		// The period's bounds on their own, so a template words the range itself in its language ("period" is French).
		"periodStart": periodStart.Format("02/01/2006"),
		"periodEnd":   periodEnd.Format("02/01/2006"),
		"currency":    snap.Currency,
		"owner": map[string]interface{}{
			"name":                    snap.Owner.Name,
			"code":                    snap.Owner.Code,
			"phone":                   sharedDomain.MaskPhone(snap.Owner.Phone),
			"email":                   sharedDomain.MaskEmail(snap.Owner.Email),
			"propertyCount":           len(snap.Properties),
			"civility":                ownerCiv,
			"representative_civility": ownerRepCiv,
		},
		"sites":                  sites,
		"recap":                  recap,
		"recapTotalMonthlyRents": totalMonthlyRents,
		"recapTotalRecovered":    totalRecovered,
		"recapTotalDeposit":      totalDeposit,
		"recapTotalCollected":    totalRecovered + totalDeposit,
		"recapTotalUnpaid":       totalUnpaid,
		"under_review":           a.underReviewFor(ctx, tenantID, ownerID, snap.Currency),
		"expenses":               expensesList,
		"totalExpenses":          totalExpenses,
		"previousBalance":        previousBalance,
		"totalRentsCollected":    totalRecovered,
		"totalDeposits":          totalDeposit,
		"totalCommission":        totalCommission,
		"balanceToRemit":         balanceToRemit,
		// Renter withholding: the rent a renter withheld and paid to the tax authority for the owner.
		"hasRentWithholding": snap.Totals.TotalWithheld > 0,
		"totalWithheld":      snap.Totals.TotalWithheld,
	}

	// Property tax section: the tax reserve and the tax payments of the period. Its own block, left out of the
	// expenses and of the balance to remit above; absent when the owner has no reserve activity and paid no tax.
	if section := propertyTaxTemplateData(lang, snap.PropertyTax); section != nil {
		data["propertyTax"] = section
	}

	if city := a.agencyCity(ctx, tenantID, lang); city != "" {
		data["city"] = city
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

// Helper functions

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

// expenseLineTemplateItem is one aggregator expense line as the template sees it.
func expenseLineTemplateItem(l aggPkg.ExpenseLine) map[string]interface{} {
	return map[string]interface{}{
		"date":           l.Date,
		"description":    l.Description,
		"amount":         l.Amount,
		"category":       l.Category,
		"purpose":        l.Purpose,
		"funded_by":      l.FundedBy,
		"channel":        l.Channel,
		"channel_detail": l.ChannelDetail,
		"recipient_name": l.RecipientName,
	}
}

// reserveVersionPattern finds the plan version in the description the ledger stores for a tax reserve line
// ("Set aside for property tax (plan v3)").
var reserveVersionPattern = regexp.MustCompile(`\(plan v(\d+)\)`)

// localizeReserveLine words a tax reserve line (purpose reserve_held) in the statement language: "Set aside
// for property tax (plan vN)" for money put in the reserve, "Tax reserve released (plan vN)" for money given
// back (a negative amount). The ledger keeps one English description; the statement words it per language.
func localizeReserveLine(lang string, l aggPkg.ExpenseLine, item map[string]interface{}) {
	if l.Purpose != string(financialDomain.PurposeReserveHeld) || l.Category != "tax_reserve" {
		return
	}
	m := reserveVersionPattern.FindStringSubmatch(l.Description)
	if m == nil {
		return
	}
	key := "StatementTaxReserveSetAside"
	if l.Amount < 0 {
		key = "StatementTaxReserveReleased"
	}
	item["description"] = i18n.T(lang, key, map[string]interface{}{"Version": m[1]})
}

// reviewTotals reads an owner's lines still under review.
type reviewTotals interface {
	OpenTotalForOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) (count int64, totalMinor int64, err error)
}

// SetReviewReader wires the review bucket so statements can note lines still
// under review for the owner (the balance is not final while they are open).
func (a *OwnerStatementAssembler) SetReviewReader(r reviewTotals) { a.reviewReader = r }

// underReviewFor returns {count, amount} of the owner's lines under review,
// or nil when there are none (templates show the note only when set).
func (a *OwnerStatementAssembler) underReviewFor(ctx context.Context, tenantID, ownerID sharedDomain.ID, currency string) map[string]interface{} {
	if a.reviewReader == nil {
		return nil
	}
	count, total, err := a.reviewReader.OpenTotalForOwner(ctx, tenantID, ownerID)
	if err != nil {
		a.logger.Warn("Failed to read lines under review for the statement",
			sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil
	}
	if count == 0 {
		return nil
	}
	return map[string]interface{}{"count": count, "amount": total, "currency": currency}
}
