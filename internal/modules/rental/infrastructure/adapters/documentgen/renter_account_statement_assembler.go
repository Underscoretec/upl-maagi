package documentgen

import (
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// statementOptionDateLayout is the accepted from/to option format (ISO date).
const statementOptionDateLayout = "2006-01-02"

// RenterAccountStatementAssembler assembles the computed Renter Account
// Statement PDF (renter_account_statement_modern.hbs) — the live,
// non-persisted cumulative ledger. EntityRef format: "renter:{renterID}".
// Options (all optional, mirroring the HTTP endpoints' query params):
// {"lease_id": "...", "from": "YYYY-MM-DD", "to": "YYYY-MM-DD"}. See
// docs/proposals/agency/renter-statements-and-document-culture.md §4/§5/§6
// (build order step 2).
type RenterAccountStatementAssembler struct {
	statementService *rentalServices.RenterAccountStatementService
	agencyDetails    services.AgencyDetailsProvider // the agency's city for the date line; nil: none
	logger           sharedDomain.Logger
}

// NewRenterAccountStatementAssembler wires the assembler onto the shared
// RenterAccountStatementService (resolves renter/lease/property + computes
// the ledger).
func NewRenterAccountStatementAssembler(
	statementService *rentalServices.RenterAccountStatementService,
	logger sharedDomain.Logger,
) *RenterAccountStatementAssembler {
	return &RenterAccountStatementAssembler{statementService: statementService, logger: logger}
}

// SetAgencyDetails wires the agency details, whose city the statement's date line prints. Without it (or without
// a known city) the statement carries no city.
func (a *RenterAccountStatementAssembler) SetAgencyDetails(p services.AgencyDetailsProvider) {
	a.agencyDetails = p
}

// agencyCity is the agency's city, or "" when unknown: there is no default city.
func (a *RenterAccountStatementAssembler) agencyCity(ctx context.Context, tenantID sharedDomain.ID) string {
	if a.agencyDetails == nil {
		return ""
	}
	d, err := a.agencyDetails.AgencyDocumentDetails(ctx, tenantID, "fr")
	if err != nil || d == nil {
		return ""
	}
	return d.City
}

// SupportedEntityType returns "renter".
func (a *RenterAccountStatementAssembler) SupportedEntityType() string {
	return "renter"
}

// SupportedDocumentTypes returns the document types this assembler supports.
// The cumulative statement uses its own document_type "renter_account_statement"
// — NOT "statement" (owner/tax keep that type) and NOT "rent_notice" (the
// per-period avis d'échéance). See proposal §7's document-type rename.
func (a *RenterAccountStatementAssembler) SupportedDocumentTypes() []domain.DocumentType {
	return []domain.DocumentType{domain.TypeRenterAccountStatement}
}

// AssembleData fetches the renter's computed account statement and projects
// it into the renter_account_statement_modern.hbs template's camelCase data
// contract.
func (a *RenterAccountStatementAssembler) AssembleData(
	ctx context.Context,
	ref services.EntityRef,
	tenantID sharedDomain.ID,
	options map[string]interface{},
) (map[string]interface{}, error) {
	var leaseID *sharedDomain.ID
	if v, ok := options["lease_id"].(string); ok && v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			return nil, fmt.Errorf("invalid lease_id option: %w", err)
		}
		leaseID = &id
	}

	from, err := parseStatementOptionDate(options, "from", false)
	if err != nil {
		return nil, err
	}
	to, err := parseStatementOptionDate(options, "to", true)
	if err != nil {
		return nil, err
	}

	view, err := a.statementService.GetStatement(ctx, tenantID, ref.EntityID, leaseID, from, to)
	if err != nil {
		return nil, fmt.Errorf("renter account statement: %w", err)
	}

	openingDate := view.Lease.StartDate
	if from != nil {
		openingDate = *from
	}

	txns := make([]map[string]interface{}, 0, len(view.Transactions))
	for _, t := range view.Transactions {
		txns = append(txns, map[string]interface{}{
			"date":      t.Date.Format("02/01/2006"),
			"docType":   t.DocType,
			"reference": t.Reference,
			"label":     t.Label,
			"debit":     t.Debit,
			"credit":    t.Credit,
			"balance":   t.Balance,
		})
	}

	data := map[string]interface{}{
		"city":          a.agencyCity(ctx, tenantID),
		"statementDate": frenchFullDateLower(view.StatementDate),
		"period":        view.Period,
		"currency":      view.Currency,
		"renter": map[string]interface{}{
			"name":         renterStatementName(view.Renter.DisplayName, view.Renter.Name), // with the title
			"display_name": view.Renter.DisplayName,
			"code":         view.Renter.Code,
			"phone":        view.Renter.Phone,
			"email":        view.Renter.Email,
		},
		"lease": map[string]interface{}{
			"propertyLocation": view.Lease.PropertyLocation,
			"propertyType":     renterStatementPropertyTypeLabel(view.Lease.PropertyType),
			"contractCode":     view.Lease.ContractCode,
			"monthlyRent":      view.Lease.MonthlyRent,
			"charges":          view.Lease.Charges,
			"startDate":        view.Lease.StartDate.Format("02/01/2006"),
		},
		"openingDate":           openingDate.Format("02/01/2006"),
		"openingBalance":        view.OpeningBalance,
		"transactions":          txns,
		"totalCharged":          view.TotalCharged,
		"totalPaid":             view.TotalPaid,
		"closingBalance":        view.ClosingBalance,
		"closingBalanceInWords": strings.ToUpper(numberToWordsFR(view.ClosingBalance) + " francs cfa"),
		// Standing renter credit (informational only — mirrors the avis's
		// own creditBalance/hasCreditBalance keys, rental_invoice_assembler.go).
		// This IS the cumulative account statement, where showing the
		// renter's standing credit alongside (never folded into) the
		// balance-due figures above is correct and intentional.
		"creditBalance":    view.CreditAvailable,
		"hasCreditBalance": view.CreditAvailable > 0,
	}

	data["__entity_context"] = map[string]interface{}{
		"entity_type":  "renter",
		"entity_id":    ref.EntityID.String(),
		"entity_code":  view.Renter.Code,
		"person_name":  view.Renter.Name,
		"person_type":  "renter",
		"lease_number": view.Lease.ContractCode,
	}

	return data, nil
}

// parseStatementOptionDate parses an optional "from"/"to" string option
// (YYYY-MM-DD). endOfDay pushes the parsed date to its last nanosecond, so a
// "to" option includes that whole day's movements.
func parseStatementOptionDate(options map[string]interface{}, key string, endOfDay bool) (*time.Time, error) {
	v, ok := options[key].(string)
	if !ok || v == "" {
		return nil, nil
	}
	t, err := time.Parse(statementOptionDateLayout, v)
	if err != nil {
		return nil, fmt.Errorf("invalid %s option: %w", key, err)
	}
	if endOfDay {
		t = t.Add(24*time.Hour - time.Nanosecond)
	}
	return &t, nil
}

// renterStatementPropertyTypeLabel maps the property type enum to its French
// display label for the statement PDF (the JSON API keeps the raw enum for
// the frontend to localize — this mapping is document-rendering only).
func renterStatementPropertyTypeLabel(propertyType string) string {
	labels := map[string]string{
		"residential": "Résidentiel",
		"apartment":   "Appartement",
		"house":       "Maison",
		"villa":       "Villa",
		"studio":      "Studio",
		"building":    "Immeuble",
		"concession":  "Concession",
		"commercial":  "Commercial",
		"land":        "Terrain",
		"office":      "Bureau",
		"warehouse":   "Entrepôt",
		"retail":      "Commerce",
		"venue":       "Salle",
	}
	if label, ok := labels[propertyType]; ok {
		return label
	}
	return propertyType
}

// frenchMonthsLower are the French full month names in lowercase, matching
// the sample template's statement-date style ("16 octobre 2026").
var frenchMonthsLower = [...]string{
	"janvier", "février", "mars", "avril", "mai", "juin",
	"juillet", "août", "septembre", "octobre", "novembre", "décembre",
}

func frenchFullDateLower(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), frenchMonthsLower[t.Month()-1], t.Year())
}

// renterStatementName is the renter's name with their title, else the bare name.
func renterStatementName(displayName, name string) string {
	if strings.TrimSpace(displayName) != "" {
		return displayName
	}
	return name
}
