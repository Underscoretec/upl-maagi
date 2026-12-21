package documentgen

import (
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ProformaAssembler assembles template data for proforma invoices (proposal invoices for prospects).
// The lines and total come from the first-invoice composition engine (ProformaComposer): from the
// prospect's draft lease when it has one, else from the tenant's effective defaults at the prospect's
// budget rent. There is no proforma-specific fee math.
type ProformaAssembler struct {
	prospectRepo rentalDomain.ProspectRepository
	propertyRepo propertyDomain.PropertyRepository
	composer     ProformaComposer
	logger       sharedDomain.Logger
}

// NewProformaAssembler creates a new proforma data assembler. composer is required.
func NewProformaAssembler(
	prospectRepo rentalDomain.ProspectRepository,
	propertyRepo propertyDomain.PropertyRepository,
	composer ProformaComposer,
	logger sharedDomain.Logger,
) *ProformaAssembler {
	return &ProformaAssembler{
		prospectRepo: prospectRepo,
		propertyRepo: propertyRepo,
		composer:     composer,
		logger:       logger,
	}
}

// SupportedEntityType returns "prospect"
func (a *ProformaAssembler) SupportedEntityType() string {
	return "prospect"
}

// SupportedDocumentTypes returns the document types this assembler supports. Only the proforma: the
// first invoice is a lease document (issued by the financial module), never a prospect document.
func (a *ProformaAssembler) SupportedDocumentTypes() []domain.DocumentType {
	return []domain.DocumentType{domain.TypeProposalInvoice}
}

// AssembleData fetches prospect and property data and transforms it into template variables
// for a proforma invoice document.
func (a *ProformaAssembler) AssembleData(
	ctx context.Context,
	ref services.EntityRef,
	tenantID sharedDomain.ID,
	options map[string]interface{},
) (map[string]interface{}, error) {
	a.logger.Info("Assembling proforma invoice data",
		sharedDomain.Field{Key: "prospect_id", Value: ref.EntityID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	// Fetch prospect data
	prospect, err := a.prospectRepo.GetByIDWithTenant(ctx, ref.EntityID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch prospect: %w", err)
	}

	// Determine currency — priority (highest to lowest):
	// 1. Explicit options["currency"] override
	// 2. Currency embedded in the chosen budget Money value
	// 3. BudgetRange.Currency field
	// 4. Fallback default "XOF"
	currency := "XOF"
	if prospect.BudgetRange.Currency != "" {
		currency = prospect.BudgetRange.Currency
	}

	// Determine proposed rent:
	// 1. Explicit option override
	// 2. Budget range max (preferred as it represents what they are willing to pay)
	// 3. Budget range min
	// 4. Zero (no budget information available)
	var proposedRent int64
	if rentOpt, ok := options["proposedRent"].(int64); ok && rentOpt > 0 {
		proposedRent = rentOpt
	} else if prospect.BudgetRange.Max != nil && prospect.BudgetRange.Max.Amount > 0 {
		proposedRent = prospect.BudgetRange.Max.Amount
		if prospect.BudgetRange.Max.Currency != "" {
			currency = prospect.BudgetRange.Max.Currency
		}
	} else if prospect.BudgetRange.Min != nil && prospect.BudgetRange.Min.Amount > 0 {
		proposedRent = prospect.BudgetRange.Min.Amount
		if prospect.BudgetRange.Min.Currency != "" {
			currency = prospect.BudgetRange.Min.Currency
		}
	}

	// Apply explicit options currency override last so it always wins.
	if currencyOpt, ok := options["currency"].(string); ok && currencyOpt != "" {
		currency = currencyOpt
	}

	// Determine move-in date
	moveInDate := ""
	if prospect.DesiredMoveDate != nil {
		moveInDate = prospect.DesiredMoveDate.Format("02/01/2006")
	}

	// Today's date for the proforma
	proformaDate := time.Now().Format("02/01/2006")

	// Generate a proforma number using year and a short hash of the prospect ID
	proformaNumber := a.generateProformaNumber(prospect.ID, time.Now())

	// Attempt to fetch the first interested property for property details
	var propertyName, propertyAddress, propertyCity string
	if len(prospect.InterestedProperties) > 0 {
		firstPropertyID := prospect.InterestedProperties[0]
		property, propErr := a.propertyRepo.FindByID(ctx, firstPropertyID)
		if propErr != nil {
			// Log and continue without property data — the assembler must remain
			// resilient since property data is optional for a proforma.
			a.logger.Warn("Failed to fetch interested property, continuing without property data",
				sharedDomain.Field{Key: "property_id", Value: firstPropertyID.String()},
				sharedDomain.Field{Key: "error", Value: propErr.Error()},
			)
		} else if property != nil {
			propertyName = property.Title
			propertyAddress = formatPropertyLocation(property)
			propertyCity = property.City
		}
	}

	prospectName := fmt.Sprintf("%s %s", prospect.FirstName, prospect.LastName)

	// ── Compose the proforma with the first-invoice engine ──
	if a.composer == nil {
		return nil, fmt.Errorf("proforma composer not configured")
	}
	var comp *ProformaComposition
	if prospect.LeaseID != nil && !prospect.LeaseID.IsZero() {
		comp, err = a.composer.ComposeForLease(ctx, tenantID, *prospect.LeaseID)
	} else {
		comp, err = a.composer.ComposeForSample(ctx, tenantID, proposedRent, currency, "residential")
	}
	if err != nil {
		return nil, fmt.Errorf("compose proforma: %w", err)
	}
	if comp.Currency != "" {
		currency = comp.Currency
	}
	if comp.MonthlyRentMinor > 0 {
		proposedRent = comp.MonthlyRentMinor
	}
	if comp.StartDate != nil {
		moveInDate = comp.StartDate.Format("02/01/2006")
	}
	totalAmount := comp.TotalMinor
	lineItems := make([]map[string]interface{}, 0, len(comp.Lines))
	for _, l := range comp.Lines {
		lineItems = append(lineItems, map[string]interface{}{
			"designation": l.Description,
			"quantity":    formatQuantity(l.Quantity),
			"unitPrice":   formatAmount(l.UnitPriceMinor),
			"amount":      formatAmount(l.TotalMinor),
		})
	}
	if len(lineItems) == 0 {
		a.logger.Warn("Proforma composed with no lines (no rent known for the prospect yet)",
			sharedDomain.Field{Key: "prospect_id", Value: ref.EntityID.String()})
	}

	// Standard proforma notice
	proformaNotice := "En cas de désistement, les frais de dossiers et les honoraires d'Agence ne sont pas remboursés.\nLes autres frais de location seront remboursés après relocation du bien."

	// A prospect is always a person: its salutation is its own civility (no
	// representative), printed in the document language.
	civility := ""
	if prospect.Salutation != nil && sharedDomain.PartyTitlesShown(ctx, tenantID) {
		civility = sharedDomain.SalutationLabel(*prospect.Salutation, documentLanguage(options))
	}

	data := map[string]interface{}{
		// ── Tenant facture_proforma template keys ──
		// "prospect" alias for facture_proforma, "tenant" alias for premiere_facture
		"prospect": map[string]interface{}{
			"name":                    prospectName,
			"email":                   prospect.Email,
			"phone":                   prospect.PhoneNumber,
			"civility":                civility,
			"representative_civility": "",
		},
		"tenant": map[string]interface{}{
			"name":                    prospectName,
			"email":                   prospect.Email,
			"phone":                   prospect.PhoneNumber,
			"civility":                civility,
			"representative_civility": "",
		},
		"property": map[string]interface{}{
			"location": propertyAddress,
			"type":     "",
			"rooms":    "",
		},
		"lease": map[string]interface{}{
			"rentAmount":       formatAmount(proposedRent),
			"chargesAmount":    formatAmount(comp.MonthlyChargesMinor),
			"type":             leaseTypeLabelFR(comp.LeaseType),
			"duration":         durationLabelFR(comp.TermMonths),
			"startDate":        moveInDate,
			"paymentFrequency": "Mensuelle",
		},
		"correspondent": map[string]interface{}{
			"name":  "",
			"phone": "",
		},
		"signatory": map[string]interface{}{
			"name":     "",
			"title":    "Gérant",
			"stampUrl": "",
		},
		"lineItems":          lineItems,
		"invoiceNumber":      proformaNumber,
		"invoiceDate":        proformaDate,
		"totalAmount":        formatAmount(totalAmount),
		"totalAmountInWords": strings.ToUpper(numberToWordsFR(totalAmount) + " FRANCS CFA"),
		"currency":           currency,
		"reason":             fmt.Sprintf("Location %s", propertyName),
		"notes":              proformaNotice,

		// ── System Proposal & Invoice template keys ──
		"proposalNumber": proformaNumber,
		"status":         "draft",
		"client": map[string]interface{}{
			"name":  strings.TrimSpace(civility + " " + prospectName), // a prospect is a person: with the title
			"email": prospect.Email,
			"phone": prospect.PhoneNumber,
		},
		"project": map[string]interface{}{
			"address": propertyAddress,
			"city":    propertyCity,
		},

		// ── Flat keys for backward compatibility ──
		"prospectName":    prospectName,
		"prospectEmail":   prospect.Email,
		"prospectPhone":   prospect.PhoneNumber,
		"propertyName":    propertyName,
		"propertyAddress": propertyAddress,
		"propertyCity":    propertyCity,
		"proposedRent":    proposedRent,
		"moveInDate":      moveInDate,
		"proformaDate":    proformaDate,
		"proformaNumber":  proformaNumber,
	}

	// Build entity code for document naming: use prospect's initials + short UUID
	// Format: first initial + last initial + first 4 hex chars of UUID
	// e.g., "SD-b5d4" for "Souleyman Diallo" with UUID starting b5d4...
	entityCode := ""
	if len(prospect.FirstName) > 0 && len(prospect.LastName) > 0 {
		idHex := ""
		for _, c := range prospect.ID.String() {
			if c != '-' {
				idHex += string(c)
			}
			if len(idHex) >= 4 {
				break
			}
		}
		entityCode = fmt.Sprintf("%c%c-%s",
			prospect.FirstName[0], prospect.LastName[0], idHex)
	}

	// Billing month for the naming convention: MM-YYYY
	billingMonth := fmt.Sprintf("%02d-%d", time.Now().Month(), time.Now().Year())

	// Add entity context for document naming — extracted by DocumentGenerationService
	// before template rendering.
	data["__entity_context"] = map[string]interface{}{
		"entity_type":   "prospect",
		"entity_id":     prospect.ID.String(),
		"entity_code":   entityCode,
		"billing_month": billingMonth,
		"person_name":   prospectName,
		"person_type":   "prospect",
		"property_name": propertyName,
	}

	a.logger.Info("Proforma invoice data assembled successfully",
		sharedDomain.Field{Key: "prospect_id", Value: ref.EntityID.String()},
		sharedDomain.Field{Key: "proforma_number", Value: proformaNumber},
		sharedDomain.Field{Key: "proposed_rent", Value: proposedRent},
	)

	return data, nil
}

// generateProformaNumber generates a human-readable proforma number in the format
// "PROP-{short_id}-{MM}-{YYYY}", following the document naming convention in
// docs/proposals/agency/portal/documents/document-naming-and-identification-proposal.md
// (§3.2: Proforma Invoice → "PROP-{client}-{MM}-{YYYY}-{seq}") and matching the
// "PROP" prefix domain.defaultPrefixForType assigns to TypeProposalInvoice. The
// short id is derived from the prospect UUID to ensure uniqueness without
// requiring a database counter.
func (a *ProformaAssembler) generateProformaNumber(prospectID sharedDomain.ID, now time.Time) string {
	// Uses first 6 hex chars of prospect UUID as the client identifier.
	idStr := prospectID.String()
	shortID := ""
	for _, c := range idStr {
		if c != '-' {
			shortID += string(c)
		}
		if len(shortID) >= 6 {
			break
		}
	}
	return fmt.Sprintf("PROP-%s-%02d-%d", shortID, now.Month(), now.Year())
}

// formatQuantity renders a line quantity: whole numbers without decimals ("2"), else one decimal.
func formatQuantity(q float64) string {
	if q == float64(int64(q)) {
		return fmt.Sprintf("%d", int64(q))
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", q), "0"), ".")
}

// leaseTypeLabelFR is the proforma header's lease-type label.
func leaseTypeLabelFR(leaseType string) string {
	if leaseType == "commercial" {
		return "Commercial"
	}
	return "Habitation"
}

// durationLabelFR renders the lease term ("1 an", "2 ans", "18 mois"); unknown term → "1 an" (sample).
func durationLabelFR(months int) string {
	switch {
	case months <= 0 || months == 12:
		return "1 an"
	case months%12 == 0:
		return fmt.Sprintf("%d ans", months/12)
	default:
		return fmt.Sprintf("%d mois", months)
	}
}

// formatAmount formats an integer amount with space-separated thousands (e.g., 110000 → "110 000").
func formatAmount(amount int64) string {
	if amount == 0 {
		return "0"
	}

	negative := amount < 0
	if negative {
		amount = -amount
	}

	s := fmt.Sprintf("%d", amount)
	n := len(s)
	if n <= 3 {
		if negative {
			return "-" + s
		}
		return s
	}

	// Insert spaces from the right
	var result []byte
	for i, c := range s {
		if i > 0 && (n-i)%3 == 0 {
			result = append(result, ' ')
		}
		result = append(result, byte(c))
	}

	if negative {
		return "-" + string(result)
	}
	return string(result)
}
