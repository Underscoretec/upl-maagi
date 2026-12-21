package documentgen

import (
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RentalInvoiceAssembler assembles template data for rental invoices (Avis d'Echeance)
type RentalInvoiceAssembler struct {
	leaseRepo    rentalDomain.LeaseRepository
	renterRepo   rentalDomain.RenterProfileRepository
	propertyRepo propertyDomain.PropertyRepository
	ownerRepo    ownerDomain.OwnerRepository
	logger       sharedDomain.Logger

	// agency supplies the agency's collection accounts, from which the notice's
	// "Mode de règlement" lists the ways to pay. Optional; nil → left empty.
	agency services.AgencyDetailsProvider

	// tenantCountry resolves the tenant's ISO 3166-1 alpha-2 country code so
	// invoice dates render in the tenant's civil format. Optional, wired after
	// construction; nil → "" → ISO fallback (see FormatDateForCountry).
	tenantCountry TenantCountryReader

	// invoiceArrears sources the arrears line from the invoice ledger for
	// invoice-mode leases (IF-7). Optional; nil → arrears always come from
	// rent_payments. Wired via SetInvoiceArrearsReader.
	invoiceArrears InvoiceArrearsReader

	// statementNumbers resolves the official renter-statement number (avis
	// d'échéance) for a lease + period. The avis IS the statement, so when one has
	// been issued its gap-free AV-… number is the document's N° (proposal 22 §6).
	// Optional; nil → fall back to the invoice number. Wired via
	// SetStatementNumberReader.
	statementNumbers StatementNumberReader

	// renterCredit reads the renter's standing credit balance for the avis
	// "Credit carried forward (overpayment)" line (#494). Optional; nil → no line.
	renterCredit RenterCreditBalanceReader
}

// RenterCreditBalanceReader returns a renter's standing (carried-forward) credit
// balance in minor units for the given client (renter profile id). Implemented
// by the financial module's renter-credit repository; wired via
// SetRenterCreditBalanceReader to avoid a module dependency.
type RenterCreditBalanceReader interface {
	CreditBalanceForClient(ctx context.Context, clientID, tenantID sharedDomain.ID) (int64, error)
}

// SetRenterCreditBalanceReader wires the optional renter-credit balance reader.
func (a *RentalInvoiceAssembler) SetRenterCreditBalanceReader(r RenterCreditBalanceReader) {
	a.renterCredit = r
}

// StatementNumberReader returns the official renter-statement number issued for a
// lease's billing period, and whether one exists. Implemented by the financial
// module's renter-statement repository; wired via SetStatementNumberReader to
// avoid a module dependency.
type StatementNumberReader interface {
	StatementNumberForLeasePeriod(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart time.Time) (number string, found bool, err error)
}

// SetStatementNumberReader wires the optional renter-statement number reader.
func (a *RentalInvoiceAssembler) SetStatementNumberReader(r StatementNumberReader) {
	a.statementNumbers = r
}

// InvoiceArrearsReader returns a lease's carried-forward arrears from the
// invoice ledger: the total outstanding on billed invoices with period before
// `before`, plus the first/last such period (for the line label) and a count.
// Implemented by the financial module's invoice repository; wired via
// SetInvoiceArrearsReader to avoid a module dependency.
type InvoiceArrearsReader interface {
	ArrearsBefore(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) (amount int64, first, last time.Time, count int, err error)
}

// SetInvoiceArrearsReader wires the optional invoice-ledger arrears reader (IF-7).
func (a *RentalInvoiceAssembler) SetInvoiceArrearsReader(r InvoiceArrearsReader) {
	a.invoiceArrears = r
}

// arrearsLine is the pre-computed arrears figure a line item is built from,
// sourced from either rent_payments (schedule-mode) or invoices (invoice-mode).
type arrearsLine struct {
	amount      int64
	firstPeriod time.Time
	lastPeriod  time.Time
	present     bool
}

// TenantCountryReader is the narrow port the assembler uses to read a tenant's
// ISO 3166-1 alpha-2 country code for civil date formatting on rendered
// invoices. Implemented by the tenant module's repository/resolver; wired via
// SetTenantCountryReader to avoid a module dependency.
type TenantCountryReader interface {
	GetCountry(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// SetAgencyDetails wires the agency details provider ("Mode de règlement").
func (a *RentalInvoiceAssembler) SetAgencyDetails(p services.AgencyDetailsProvider) {
	a.agency = p
}

// paymentModes lists the ways to pay the agency's documents show (its
// collection accounts), e.g. "Virement bancaire, Mobile Money"; "" when none
// are shown or the agency's details can't be read.
func (a *RentalInvoiceAssembler) paymentModes(ctx context.Context, tenantID sharedDomain.ID, language string) string {
	if a.agency == nil {
		return ""
	}
	d, err := a.agency.AgencyDocumentDetails(ctx, tenantID, language)
	if err != nil || d == nil || d.HidePaymentDetails {
		return ""
	}
	names := map[string][2]string{ // kind → {fr, en}
		"bank_transfer": {"Virement bancaire", "Bank transfer"},
		"wire_swift":    {"Virement international", "International transfer"},
		"mobile_money":  {"Mobile Money", "Mobile Money"},
	}
	var modes []string
	seen := map[string]bool{}
	for _, acc := range d.CollectionAccounts {
		n, ok := names[acc.Kind]
		if !ok || seen[acc.Kind] {
			continue
		}
		seen[acc.Kind] = true
		if language == "en" {
			modes = append(modes, n[1])
		} else {
			modes = append(modes, n[0])
		}
	}
	return strings.Join(modes, ", ")
}

// SetTenantCountryReader wires the optional country reader after construction.
func (a *RentalInvoiceAssembler) SetTenantCountryReader(r TenantCountryReader) {
	a.tenantCountry = r
}

// resolveCountry returns the tenant's country code, or "" (→ ISO fallback in
// FormatDateForCountry) when no reader is wired or the lookup fails — never
// blocks document assembly on a country lookup.
func (a *RentalInvoiceAssembler) resolveCountry(ctx context.Context, tenantID sharedDomain.ID) string {
	if a.tenantCountry == nil {
		return ""
	}
	country, err := a.tenantCountry.GetCountry(ctx, tenantID)
	if err != nil {
		if a.logger != nil {
			a.logger.Warn("Failed to resolve tenant country for rental invoice; falling back to ISO date format",
				sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return ""
	}
	return country
}

// NewRentalInvoiceAssembler creates a new rental invoice data assembler
func NewRentalInvoiceAssembler(
	leaseRepo rentalDomain.LeaseRepository,
	renterRepo rentalDomain.RenterProfileRepository,
	propertyRepo propertyDomain.PropertyRepository,
	ownerRepo ownerDomain.OwnerRepository,
	logger sharedDomain.Logger,
) *RentalInvoiceAssembler {
	return &RentalInvoiceAssembler{
		leaseRepo:    leaseRepo,
		renterRepo:   renterRepo,
		propertyRepo: propertyRepo,
		ownerRepo:    ownerRepo,
		logger:       logger,
	}
}

// SupportedEntityType returns "rental_invoice"
func (a *RentalInvoiceAssembler) SupportedEntityType() string {
	return "rental_invoice"
}

// SupportedDocumentTypes returns the document types this assembler supports.
// The avis is now generated as a rent_notice (the per-period customer-facing
// notice, replacing the overloaded renter_statement); TypeInvoice is kept for
// backward compatibility with existing invoice-typed avis documents.
func (a *RentalInvoiceAssembler) SupportedDocumentTypes() []domain.DocumentType {
	return []domain.DocumentType{domain.TypeRentNotice, domain.TypeInvoice}
}

// AssembleData fetches lease, renter, property, owner, and payment data and transforms it into template variables
func (a *RentalInvoiceAssembler) AssembleData(
	ctx context.Context,
	ref services.EntityRef,
	tenantID sharedDomain.ID,
	options map[string]interface{},
) (map[string]interface{}, error) {
	a.logger.Info("Assembling rental invoice data",
		sharedDomain.Field{Key: "lease_id", Value: ref.EntityID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	// Extract billing month from options, default to current month
	billingMonth := time.Now().Format("2006-01")
	if month, ok := options["billingMonth"].(string); ok && month != "" {
		billingMonth = month
	}
	language, _ := options["language"].(string)

	// Parse billing month
	billingDate, err := time.Parse("2006-01", billingMonth)
	if err != nil {
		return nil, fmt.Errorf("invalid billing month format: %w", err)
	}

	// Fetch lease data
	lease, err := a.leaseRepo.GetByIDWithTenant(ctx, ref.EntityID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch lease: %w", err)
	}

	// Fetch property data
	property, err := a.propertyRepo.FindByID(ctx, lease.PropertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch property: %w", err)
	}

	// Fetch owner data (note: owner repo takes tenantID first)
	var ownerCode string
	if !property.OwnerID.IsEmpty() {
		owner, err := a.ownerRepo.GetByID(ctx, tenantID, property.OwnerID)
		if err != nil {
			a.logger.Warn("Failed to fetch owner, continuing without owner code",
				sharedDomain.Field{Key: "owner_id", Value: property.OwnerID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else if owner != nil && owner.OwnerCode != nil {
			ownerCode = *owner.OwnerCode
		}
	}

	// Fetch renter data (only if RenterID is set)
	var renterName, renterPhone, renterCode string
	var renterCiv, renterRepCiv string
	if lease.RenterID != nil && !lease.RenterID.IsEmpty() {
		renter, err := a.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
		if err != nil {
			a.logger.Warn("Failed to fetch renter, continuing with empty renter data",
				sharedDomain.Field{Key: "renter_id", Value: lease.RenterID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else if renter != nil {
			renterName = a.formatRenterName(renter)
			renterCiv, renterRepCiv = renterCivility(renter, documentLanguage(options), sharedDomain.PartyTitlesShown(ctx, tenantID))
			renterPhone = renter.Phone
			if renter.RenterCode != nil {
				renterCode = *renter.RenterCode
			}
		}
	}

	// Arrears come from the invoice ledger: the outstanding on invoices billed
	// before this one.
	var arrears arrearsLine
	if a.invoiceArrears != nil {
		amt, first, last, cnt, aerr := a.invoiceArrears.ArrearsBefore(ctx, lease.ID, tenantID, billingDate)
		if aerr != nil {
			return nil, fmt.Errorf("failed to read invoice arrears: %w", aerr)
		}
		arrears = arrearsLine{amount: amt, firstPeriod: first, lastPeriod: last, present: cnt > 0}
	}

	// Current-period amounts. Default to the lease's nominal rent + recurring
	// fees (the go-forward / preview-before-create case). When the caller passes
	// the actual invoice's split (persisted-invoice preview), use it instead so
	// the avis matches the invoice — opening balance, quarterly, prorated, etc.
	currency := lease.MonthlyRent.Currency
	currentRent := lease.MonthlyRent
	recurringCharges := lease.RentalConditions.Fees.CalculateMonthlyRecurringFees(currency)
	currentPenalties := sharedDomain.Money{Amount: 0, Currency: currency}
	if _, ok := optionInt64(options, "currentRent"); ok {
		r, _ := optionInt64(options, "currentRent")
		c, _ := optionInt64(options, "currentCharges")
		p, _ := optionInt64(options, "currentPenalties")
		currentRent = sharedDomain.Money{Amount: r, Currency: currency}
		recurringCharges = sharedDomain.Money{Amount: c, Currency: currency}
		currentPenalties = sharedDomain.Money{Amount: p, Currency: currency}
	}

	// Build line items from the arrears figure + current period rent/charges/penalties
	items, totalRent, totalCharges, totalPenalties := a.buildLineItems(arrears, billingDate, currentRent, recurringCharges, currentPenalties)

	// Renter withholding at source: the part of the rent the renter pays to the tax authority itself is
	// a deduction row right under the current period, taken off the rent.
	totalWithholding, _ := optionInt64(options, "currentWithholding")
	if totalWithholding > 0 {
		label, _ := options["withholdingLabel"].(string)
		if label == "" {
			label = "Retenue à la source"
		}
		items = append(items, map[string]interface{}{
			"label":     label,
			"rent":      -totalWithholding,
			"charges":   int64(0),
			"penalties": int64(0),
			"total":     -totalWithholding,
			"deduction": true,
		})
		totalRent -= totalWithholding
	}

	// Calculate totals
	total := totalRent + totalCharges + totalPenalties

	// Build property location string
	propertyLocation := a.buildPropertyLocation(property)

	// Format period as "Octobre 2025"
	periodStr := a.formatPeriod(billingDate)

	// Calculate lease duration
	leaseDuration := a.calculateDuration(lease.StartDate, lease.EndDate)

	// Format lease start date
	// Dates render in the tenant's country civil format (DD/MM/YYYY for CI,
	// MM/DD/YYYY for US, ISO fallback) — not hardcoded. See date_format.go.
	country := a.resolveCountry(ctx, tenantID)
	leaseStartDate := sharedDomain.FormatDateForCountry(country, lease.StartDate)

	// Property description
	propertyType := a.formatPropertyType(property.PropertyType)
	propertyDescription := formatPropertyDescription(property)

	// Format monthly rent for display
	monthlyRentDisplay := formatAmountWithCurrency(lease.MonthlyRent.Amount, lease.MonthlyRent.Currency)

	// Renter standing credit (#494): the "Credit carried forward (overpayment)"
	// line — the renter's remaining credit after any auto-application. Best-effort:
	// a missing reader or lookup error just omits the line. netTotalDue nets the
	// credit off the total (clamped ≥ 0) for display.
	var creditBalanceMinor int64
	if a.renterCredit != nil && lease.RenterID != nil && !lease.RenterID.IsEmpty() {
		if bal, cerr := a.renterCredit.CreditBalanceForClient(ctx, *lease.RenterID, tenantID); cerr != nil {
			a.logger.Warn("Failed to read renter credit balance for avis; omitting credit line",
				sharedDomain.Field{Key: "renter_id", Value: lease.RenterID.String()},
				sharedDomain.Field{Key: "error", Value: cerr.Error()})
		} else if bal > 0 {
			creditBalanceMinor = bal
		}
	}
	// Amount already settled on the current invoice (cash + applied credit), passed
	// by the preview/PDF caller. The avis nets this off the gross so "to pay now"
	// (netTotalDue) matches the invoice's outstanding, not the gross charge.
	var currentPaidMinor int64
	if v, ok := optionInt64(options, "currentPaid"); ok && v > 0 {
		currentPaidMinor = v
	}
	netTotalDue := total - currentPaidMinor
	if netTotalDue < 0 {
		netTotalDue = 0
	}

	// Build template data map matching the Handlebars template variables.
	// Templates reference via {{data.X}} which maps to top-level keys here
	// (the rendering engine creates a "data" alias automatically).
	// Document number. The caller passes the underlying invoice's number
	// (invoiceReference). But the avis IS the statement (proposal 22 §6), so when
	// a statement has been issued for this lease + period its official gap-free
	// number (AV-…) is the document's N°; the invoice number remains available as
	// a reference. Falls back to the invoice number when no statement exists (flag
	// off, imported, or historical) — backward-compatible.
	// The caller passes the invoice number as "invoiceReference" (NOT
	// "invoiceNumber") on purpose: the document service merges req.Data over the
	// assembled data, so if the caller put "invoiceNumber" in req.Data it would
	// shadow the resolved N° below and the avis would always show the invoice
	// number. Reading it under a distinct key lets the assembler own "invoiceNumber".
	invoiceReference := ""
	if n, ok := options["invoiceReference"].(string); ok {
		invoiceReference = n
	} else if n, ok := options["invoiceNumber"].(string); ok {
		invoiceReference = n
	}
	invoiceNumber := invoiceReference
	statementNumber := ""
	if a.statementNumbers != nil {
		if num, found, serr := a.statementNumbers.StatementNumberForLeasePeriod(ctx, lease.ID, tenantID, billingDate); serr != nil {
			a.logger.Warn("Failed to resolve renter statement number; avis N° falls back to invoice number",
				sharedDomain.Field{Key: "lease_id", Value: lease.ID.String()},
				sharedDomain.Field{Key: "error", Value: serr.Error()})
		} else if found && num != "" {
			statementNumber = num
			invoiceNumber = num // the avis N° is the official statement number
		}
	}
	data := map[string]interface{}{
		"invoiceNumber":    invoiceNumber,
		"statementNumber":  statementNumber,
		"invoiceReference": invoiceReference,
		"invoiceDate":      sharedDomain.FormatDateForCountry(country, billingDate),
		"dueDate":          sharedDomain.FormatDateForCountry(country, a.calculateDueDate(billingDate)),
		"status":           "pending",
		"currency":         lease.MonthlyRent.Currency,

		// Template uses {{data.tenant.name}}, {{data.tenant.code}}, {{data.tenant.phone}}
		// Note: "tenant" here refers to the renter/locataire (template naming), not the organization tenant.
		"tenant": map[string]interface{}{
			"name":                    renterName,
			"code":                    renterCode,
			"phone":                   renterPhone,
			"civility":                renterCiv,
			"representative_civility": renterRepCiv,
		},

		// Template uses {{data.property.contractCode}}, {{data.property.duration}},
		// {{data.property.location}}, {{data.property.ownerCode}},
		// {{data.property.paymentMode}}, {{data.property.type}}
		"property": map[string]interface{}{
			"contractCode": lease.LeaseNumber,
			"duration":     leaseDuration,
			"location":     propertyLocation,
			"ownerCode":    ownerCode,
			"paymentMode":  a.paymentModes(ctx, tenantID, language),
			"type":         propertyType,
			"address":      propertyLocation,
			"city":         property.City,
			"description":  propertyDescription,
			"startDate":    leaseStartDate,
			"monthlyRent":  lease.MonthlyRent.Amount,
			"charges":      recurringCharges.Amount,
		},

		// Template uses {{data.city}}
		"city": property.City,

		// Template uses {{#each data.items}} ... {{this.label}} {{/each}}
		"items": items,

		"subtotal": total,
		"total":    total,

		// Renter standing credit (#494) — informational "carried forward" balance.
		"creditBalance":    creditBalanceMinor,
		"hasCreditBalance": creditBalanceMinor > 0,
		// Already settled on this invoice (cash + applied credit) and the net to pay
		// now (= gross total − currentPaid), so the avis matches the invoice's
		// outstanding. Template renders the "settled" line only when hasCurrentPaid.
		"currentPaid":    currentPaidMinor,
		"hasCurrentPaid": currentPaidMinor > 0,
		"netTotalDue":    netTotalDue,

		// Template uses {{data.period}}, {{data.signatureTitle}}, {{data.totalInWords}}, {{data.penaltyRate}}
		"period":         periodStr,
		"signatureTitle": "Service Comptabilite",
		"totalInWords":   numberToWordsFR(total) + " Francs CFA",
		// Net amount actually due now (gross − already settled) in words. The avis
		// "somme arrêtée" line reports what the renter still owes, not the gross
		// charge — so a fully-settled period reads "zéro Francs CFA".
		"netTotalInWords": numberToWordsFR(netTotalDue) + " Francs CFA",
		"penaltyRate":     "", // Penalty rate not yet configured per lease

		// Additional context for display
		"monthlyRent":        lease.MonthlyRent.Amount,
		"monthlyRentDisplay": monthlyRentDisplay,
		"totalRent":          totalRent,
		"totalCharges":       totalCharges,
		"totalPenalties":     totalPenalties,
		"totalWithholding":   totalWithholding,
		"ownerCode":          ownerCode,
		"contractCode":       lease.LeaseNumber,
	}

	// Add entity context for document naming (extracted by DocumentGenerationService before template rendering)
	billingMonthFormatted := fmt.Sprintf("%02d-%d", billingDate.Month(), billingDate.Year())
	data["__entity_context"] = map[string]interface{}{
		"entity_type":   "lease",
		"entity_id":     lease.ID.String(),
		"entity_code":   renterCode,
		"property_name": property.Title,
		"person_name":   renterName,
		"person_type":   "renter",
		"lease_number":  lease.LeaseNumber,
		"billing_month": billingMonthFormatted,
		// When an official renter statement has been issued for this period, its
		// gap-free AVIS- number is the document's number — so the Document Hub
		// shows the same number as the statement record (and the tenant's
		// configured renter_statement scheme), not a documents-module default.
		"document_number": statementNumber,
	}

	a.logger.Info("Rental invoice data assembled successfully",
		sharedDomain.Field{Key: "lease_id", Value: ref.EntityID.String()},
		sharedDomain.Field{Key: "lease_number", Value: lease.LeaseNumber},
		sharedDomain.Field{Key: "billing_month", Value: billingMonth},
		sharedDomain.Field{Key: "total", Value: total},
	)

	return data, nil
}

// buildLineItems assembles the invoice's line items from a pre-computed arrears
// figure (sourced per billing mode by the caller) plus the current billing
// month's rent + recurring charges.
func (a *RentalInvoiceAssembler) buildLineItems(
	arrears arrearsLine,
	billingDate time.Time,
	monthlyRent sharedDomain.Money,
	recurringCharges sharedDomain.Money,
	penalties sharedDomain.Money,
) ([]map[string]interface{}, int64, int64, int64) {
	items := make([]map[string]interface{}, 0)
	var totalRent, totalCharges, totalPenalties int64

	// Arrears line (carried-forward unpaid periods), when present.
	if arrears.present && arrears.amount > 0 {
		arrearsLabel := "Impayés " + a.formatPeriod(arrears.firstPeriod)
		if !sameMonth(arrears.firstPeriod, arrears.lastPeriod) {
			arrearsLabel += " – " + a.formatPeriod(arrears.lastPeriod)
		}
		items = append(items, map[string]interface{}{
			"label":     arrearsLabel,
			"rent":      arrears.amount,
			"charges":   int64(0),
			"penalties": int64(0),
			"total":     arrears.amount,
		})
		totalRent += arrears.amount
	}

	// Current period line item with rent, charges and any penalties.
	currentMonthLabel := fmt.Sprintf("Loyer %s", a.formatPeriod(billingDate))
	lineTotal := monthlyRent.Amount + recurringCharges.Amount + penalties.Amount
	items = append(items, map[string]interface{}{
		"label":     currentMonthLabel,
		"rent":      monthlyRent.Amount,
		"charges":   recurringCharges.Amount,
		"penalties": penalties.Amount,
		"total":     lineTotal,
	})
	totalRent += monthlyRent.Amount
	totalCharges += recurringCharges.Amount
	totalPenalties += penalties.Amount

	return items, totalRent, totalCharges, totalPenalties
}

// optionInt64 reads an integer option that may arrive as int64/int/float64
// (Go map values passed straight through from the caller's req.Data).
func optionInt64(options map[string]interface{}, key string) (int64, bool) {
	switch v := options[key].(type) {
	case int64:
		return v, true
	case int:
		return int64(v), true
	case float64:
		return int64(v), true
	default:
		return 0, false
	}
}

// formatRenterName creates a display name from renter data
func (a *RentalInvoiceAssembler) formatRenterName(renter *rentalDomain.Renter) string {
	if renter.RenterType == rentalDomain.RenterTypeCompany && renter.CompanyName != nil {
		return *renter.CompanyName
	}

	if renter.FirstName != nil && renter.LastName != nil {
		return fmt.Sprintf("%s %s", *renter.FirstName, *renter.LastName)
	}

	if renter.FirstName != nil {
		return *renter.FirstName
	}

	if renter.LastName != nil {
		return *renter.LastName
	}

	return renter.Email
}

// buildPropertyLocation creates a location string from property data
func (a *RentalInvoiceAssembler) buildPropertyLocation(property *propertyDomain.Property) string {
	if property.Neighborhood != "" {
		return fmt.Sprintf("%s, %s", property.Neighborhood, property.City)
	}

	if property.Address.Street != "" {
		return fmt.Sprintf("%s, %s", property.Address.Street, property.City)
	}

	return property.City
}

// calculateDuration calculates the lease duration as a formatted string
func (a *RentalInvoiceAssembler) calculateDuration(startDate, endDate time.Time) string {
	years := endDate.Year() - startDate.Year()
	months := int(endDate.Month()) - int(startDate.Month())

	// Adjust for negative months
	if months < 0 {
		years--
		months += 12
	}

	// Adjust for day differences
	if endDate.Day() < startDate.Day() {
		months--
		if months < 0 {
			years--
			months += 12
		}
	}

	if years > 0 {
		return fmt.Sprintf("%d an(s)", years)
	}

	return fmt.Sprintf("%d mois", months)
}

// calculateDueDate calculates the invoice due date (5th of the month)
func (a *RentalInvoiceAssembler) calculateDueDate(billingDate time.Time) time.Time {
	return time.Date(billingDate.Year(), billingDate.Month(), 5, 0, 0, 0, 0, billingDate.Location())
}

// formatPeriod formats a date as "Octobre 2025"
func (a *RentalInvoiceAssembler) formatPeriod(date time.Time) string {
	monthNames := map[time.Month]string{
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

	monthName := monthNames[date.Month()]
	return fmt.Sprintf("%s %d", monthName, date.Year())
}

// sameMonth reports whether two dates fall in the same calendar month.
func sameMonth(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month()
}

// formatPropertyType formats the property type for display
func (a *RentalInvoiceAssembler) formatPropertyType(propertyType propertyDomain.PropertyType) string {
	typeMap := map[propertyDomain.PropertyType]string{
		propertyDomain.PropertyTypeResidential: "Residentiel",
		propertyDomain.PropertyTypeApartment:   "Appartement",
		propertyDomain.PropertyTypeHouse:       "Maison",
		propertyDomain.PropertyTypeCommercial:  "Commercial",
		propertyDomain.PropertyTypeOffice:      "Bureau",
		propertyDomain.PropertyTypeLand:        "Terrain",
		propertyDomain.PropertyTypeWarehouse:   "Entrepot",
		propertyDomain.PropertyTypeRetail:      "Commerce",
	}

	if displayName, ok := typeMap[propertyType]; ok {
		return displayName
	}

	return string(propertyType)
}

// formatWithThousandSep formats an int64 with thousand separators (e.g., 100000 → "100,000")
func formatWithThousandSep(amount int64) string {
	s := fmt.Sprintf("%d", amount)
	if len(s) <= 3 {
		return s
	}

	// Insert non-breaking spaces from the right (French locale convention)
	var result []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ' ')
		}
		result = append(result, byte(c))
	}
	return string(result)
}

// formatAmountWithCurrency formats an amount with French thousand separators and currency suffix
func formatAmountWithCurrency(amount int64, currency string) string {
	formatted := formatWithThousandSep(amount)
	switch currency {
	case "XOF", "CFA":
		return fmt.Sprintf("%s FCFA", formatted)
	default:
		return fmt.Sprintf("%s %s", formatted, currency)
	}
}
