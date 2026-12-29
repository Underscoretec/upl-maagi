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

// LeaseContractAssembler assembles template data for the lease agreement
// contract (document_type "lease") generated from the real lease entity at
// create_lease — see docs/proposals/agency/templates/lease-agreement-template.md
// for the token model and docs/proposals/agency/templates/TEMPLATES.md ▸
// "Lease Agreement" for the authoritative data.* contract shared with the
// lease-renewal variant (contrat_bail.hbs / renouvellement_bail.hbs).
//
// Note on wiring: the AssemblerRegistry is keyed one-assembler-per-entity-type
// and "lease" is already claimed by LeaseReceiptAssembler (receipt/invoice
// documents). Rather than clobbering that registration, this assembler is
// composed INTO LeaseReceiptAssembler via WithContractAssembler (see
// lease_receipt_assembler.go) — the same pattern as WithUserNameLookup and
// WithInvoiceReceiptReader. It still satisfies the DataAssembler interface in
// full so it can be constructed, wired and unit-tested independently.
type LeaseContractAssembler struct {
	leaseRepo    rentalDomain.LeaseRepository
	renterRepo   rentalDomain.RenterProfileRepository
	propertyRepo propertyDomain.PropertyRepository
	ownerRepo    ownerDomain.OwnerRepository
	agency       services.AgencyDetailsProvider
	logger       sharedDomain.Logger
}

// NewLeaseContractAssembler creates a new lease contract data assembler.
// ownerRepo may be nil — the owner block falls back to empty fields.
func NewLeaseContractAssembler(
	leaseRepo rentalDomain.LeaseRepository,
	renterRepo rentalDomain.RenterProfileRepository,
	propertyRepo propertyDomain.PropertyRepository,
	ownerRepo ownerDomain.OwnerRepository,
	agency services.AgencyDetailsProvider,
	logger sharedDomain.Logger,
) *LeaseContractAssembler {
	return &LeaseContractAssembler{
		leaseRepo:    leaseRepo,
		renterRepo:   renterRepo,
		propertyRepo: propertyRepo,
		ownerRepo:    ownerRepo,
		agency:       agency,
		logger:       logger,
	}
}

// SupportedEntityType returns "lease".
func (a *LeaseContractAssembler) SupportedEntityType() string {
	return "lease"
}

// SupportedDocumentTypes returns the document types this assembler supports.
func (a *LeaseContractAssembler) SupportedDocumentTypes() []domain.DocumentType {
	return []domain.DocumentType{domain.TypeLease}
}

// AssembleData fetches the lease, its property/owner and (if already linked)
// its renter, and builds the data.* map the lease contract templates expect.
// Resilient by design: a missing property, owner, or renter must not fail
// generation — the draft lease produced at create_lease may not yet carry a
// renter (linked at convert_to_renter), and property/owner lookups degrade
// gracefully (logged as warnings).
func (a *LeaseContractAssembler) AssembleData(
	ctx context.Context,
	ref services.EntityRef,
	tenantID sharedDomain.ID,
	options map[string]interface{},
) (map[string]interface{}, error) {
	a.logger.Info("Assembling lease contract data",
		sharedDomain.Field{Key: "lease_id", Value: ref.EntityID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	lease, err := a.leaseRepo.GetByIDWithTenant(ctx, ref.EntityID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch lease: %w", err)
	}

	// Property (best-effort — PropertyID is denormalized directly on the lease).
	var property *propertyDomain.Property
	if !lease.PropertyID.IsEmpty() {
		p, pErr := a.propertyRepo.FindByID(ctx, lease.PropertyID)
		if pErr != nil {
			a.logger.Warn("LeaseContractAssembler: failed to fetch property, continuing without property data",
				sharedDomain.Field{Key: "property_id", Value: lease.PropertyID.String()},
				sharedDomain.Field{Key: "error", Value: pErr.Error()},
			)
		} else {
			property = p
		}
	}

	// Owner (best-effort).
	var owner *ownerDomain.Owner
	if property != nil && a.ownerRepo != nil && !property.OwnerID.IsEmpty() {
		o, oErr := a.ownerRepo.GetByID(ctx, tenantID, property.OwnerID)
		if oErr != nil {
			a.logger.Warn("LeaseContractAssembler: failed to fetch owner, continuing without owner data",
				sharedDomain.Field{Key: "owner_id", Value: property.OwnerID.String()},
				sharedDomain.Field{Key: "error", Value: oErr.Error()},
			)
		} else {
			owner = o
		}
	}

	// Renter / tenant (best-effort — a draft lease created at create_lease may
	// not yet carry a renter; it is linked at convert_to_renter).
	var renter *rentalDomain.Renter
	if lease.RenterID != nil && !lease.RenterID.IsEmpty() {
		r, rErr := a.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
		if rErr != nil {
			a.logger.Warn("LeaseContractAssembler: failed to fetch renter, continuing without tenant data",
				sharedDomain.Field{Key: "renter_id", Value: lease.RenterID.String()},
				sharedDomain.Field{Key: "error", Value: rErr.Error()},
			)
		} else {
			renter = r
		}
	}

	// The agency's identity and legal details. Required: a contract must not
	// go out without them, or with another agency's.
	if a.agency == nil {
		return nil, fmt.Errorf("lease contract: agency details are not available")
	}
	agency, err := a.agency.AgencyDocumentDetails(ctx, tenantID, "fr")
	if err != nil {
		return nil, fmt.Errorf("lease contract: read agency details: %w", err)
	}

	data := buildLeaseContractData(lease, property, owner, renter, agency, sharedDomain.PartyTitlesShown(ctx, tenantID))

	// Entity context for document naming (extracted by DocumentGenerationService
	// before template rendering).
	propertyName := ""
	if property != nil {
		propertyName = property.Title
	}
	personName := ""
	if renter != nil {
		personName = renter.DisplayName()
	}
	data["__entity_context"] = map[string]interface{}{
		"entity_type":   "lease",
		"entity_id":     lease.ID.String(),
		"entity_code":   "",
		"property_name": propertyName,
		"person_name":   personName,
		"person_type":   "renter",
		"lease_number":  lease.LeaseNumber,
	}

	a.logger.Info("Lease contract data assembled successfully",
		sharedDomain.Field{Key: "lease_id", Value: lease.ID.String()},
	)

	return data, nil
}

// buildLeaseContractData builds the data.* map shared by contrat_bail.hbs and
// renouvellement_bail.hbs (see TEMPLATES.md ▸ "Lease Agreement"). property,
// owner and renter may each be nil — every field degrades to an empty string
// rather than failing the assembly.
func buildLeaseContractData(
	lease *rentalDomain.Lease,
	property *propertyDomain.Property,
	owner *ownerDomain.Owner,
	renter *rentalDomain.Renter,
	agencyDetails *services.AgencyDocumentDetails,
	titles bool, // the agency names people with their title
) map[string]interface{} {
	currency := lease.MonthlyRent.Currency

	// ── Agency / bailleur header ──
	// From the agency's profile and legal details (Agency Configuration).
	// Empty values print nothing; the licence line is shown only when the
	// agency is licensed (optional field).
	agency := map[string]interface{}{}
	if agencyDetails != nil {
		office := agencyDetails.Street
		if agencyDetails.City != "" {
			office = strings.Trim(agencyDetails.City+"-"+office, "-")
		}
		agency = map[string]interface{}{
			"name":             agencyDetails.DisplayName(),
			"legalInfo":        agencyDetails.LegalSummary("fr"),
			"registeredOffice": office,
			"city":             agencyDetails.City,
			"rccm":             agencyDetails.RegistrationNumber(),
			"postalBox":        agencyDetails.LegalString("postal_box"),
			"phone":            agencyDetails.Phone,
			"email":            agencyDetails.Email,
			"website":          agencyDetails.Website,
			"agrement":         agencyDetails.Licence("fr"),
			"representative":   agencyDetails.LegalString("representative_name"),
			// Separate fields for templates that lay them out themselves.
			"representativeTitle": agencyDetails.LegalString("representative_title"),
			"agrementNumber":      agencyDetails.LegalString("licence_number"),
			"agrementDate":        frenchDate(agencyDetails.LegalString("licence_date")),
		}
	}

	// ── Owner / bailleur-mandant ──
	ownerName := ""
	if owner != nil {
		ownerName = owner.GetFullName()
	}
	ownerCiv, ownerRepCiv := ownerCivility(owner, "fr", titles)
	ownerData := map[string]interface{}{
		"name":                    ownerName,
		"capacity":                "propriétaire",
		"civility":                ownerCiv,
		"representative_civility": ownerRepCiv,
	}

	// ── Tenant / preneur ──
	isCompany := false
	tenantName := ""
	tenantPhone := ""
	tenantEmail := ""
	tenantIDType := ""
	tenantIDNumber := ""
	if renter != nil {
		isCompany = renter.RenterType.IsCompanyType()
		tenantName = renter.DisplayName()
		tenantPhone = renter.Phone
		tenantEmail = renter.Email
		tenantIDType = renter.GovernmentIDType
		tenantIDNumber = renter.GovernmentID
	}
	// The contract is in French: the renter's salutation prints as "M.", "Mme"...
	// For a company, the salutation is its contact person's (representative_civility).
	tenantCiv, tenantRepCiv := renterCivility(renter, "fr", titles)
	tenant := map[string]interface{}{
		"isCompany":               isCompany,
		"civility":                tenantCiv,
		"representative_civility": tenantRepCiv,
		"name":                    tenantName,
		"registeredOffice":        "",
		"idType":                  tenantIDType,
		"idNumber":                tenantIDNumber,
		"phone":                   tenantPhone,
		"email":                   tenantEmail,
	}

	// ── Property / premises ──
	propertyDescription := ""
	propertyType := ""
	propertyRooms := ""
	propertyLocation := ""
	if property != nil {
		propertyDescription = property.Description
		if propertyDescription == "" {
			propertyDescription = property.Title
		}
		propertyType = renterStatementPropertyTypeLabel(string(property.PropertyType))
		if property.Characteristics.Bedrooms > 0 {
			propertyRooms = fmt.Sprintf("%d pièce(s)", property.Characteristics.Bedrooms)
		}
		propertyLocation = formatPropertyLocation(property)
	}
	propertyData := map[string]interface{}{
		"description": propertyDescription,
		"type":        propertyType,
		"rooms":       propertyRooms,
		"location":    propertyLocation,
	}

	// ── Lease terms ──
	usage := "habitation"
	if lease.LeaseType == "commercial" {
		usage = "professionnel"
	}

	contractCode := lease.LeaseNumber
	if contractCode == "" {
		contractCode = lease.ID.String()
	}

	chargesAmount := lease.RentalConditions.Fees.CalculateMonthlyRecurringFees(currency)
	chargesAmountDisplay := ""
	if chargesAmount.Amount > 0 {
		chargesAmountDisplay = formatAmount(chargesAmount.Amount)
	}

	leaseData := map[string]interface{}{
		"usage":             usage,
		"contractCode":      contractCode,
		"duration":          leaseDurationLabel(lease.StartDate, lease.EndDate),
		"startDate":         frenchFullDateLower(lease.StartDate),
		"endDate":           frenchFullDateLower(lease.EndDate),
		"renewalClause":     "renouvelable par tacite reconduction",
		"rentAmount":        formatAmount(lease.MonthlyRent.Amount),
		"rentAmountWords":   numberToWordsFR(lease.MonthlyRent.Amount),
		"chargesAmount":     chargesAmountDisplay,
		"currency":          currencyLabelFR(currency),
		"paymentFrequency":  paymentFrequencyLabelFR(lease.LeaseTerms.PaymentFrequency),
		"specialConditions": "",
	}

	// ── Deposit ──
	deposit := map[string]interface{}{
		"amount":      formatAmount(lease.SecurityDeposit.Amount),
		"amountWords": numberToWordsFR(lease.SecurityDeposit.Amount),
	}

	// ── Fees (CIV registration/agency honoraires — shared with the first
	// invoice's fee catalog; a later increment will resolve these from the
	// L0→L3 fee catalog instead of hardcoding, see lease-agreement-template.md
	// §2.7). ──
	fees := map[string]interface{}{
		"registrationRate": "2,5%",
		"agencyRate":       "1,5%",
		"borneBy":          "PRENEUR",
	}

	// ── Execution / signature ──
	// The place of signing: the property's city, else the agency's; left empty when neither is known (the
	// contract then omits the place).
	executionPlace := ""
	if property != nil && property.City != "" {
		executionPlace = property.City
	} else if agencyDetails != nil {
		executionPlace = agencyDetails.City
	}
	execution := map[string]interface{}{
		"place":   executionPlace,
		"copies":  "3 (trois) exemplaires originaux",
		"date":    frenchFullDateLower(time.Now()),
		"mention": "lu et approuvé",
	}

	return map[string]interface{}{
		"agency":    agency,
		"owner":     ownerData,
		"tenant":    tenant,
		"property":  propertyData,
		"lease":     leaseData,
		"deposit":   deposit,
		"fees":      fees,
		"execution": execution,
	}
}

// leaseDurationLabel renders the lease term as a French duration phrase
// ("une (01) année", "X (0X) années", "X (0X) mois"), matching the sample
// contract's style (contrat_bail_sample.json).
func leaseDurationLabel(start, end time.Time) string {
	months := leaseMonthsBetween(start, end)
	if months <= 0 {
		return "une (01) année"
	}
	if months%12 == 0 {
		years := months / 12
		if years == 1 {
			return "une (01) année"
		}
		return fmt.Sprintf("%d (%02d) années", years, years)
	}
	return fmt.Sprintf("%d (%02d) mois", months, months)
}

// leaseMonthsBetween computes the whole number of calendar months between
// start and end (end exclusive of partial trailing months).
func leaseMonthsBetween(start, end time.Time) int {
	years := end.Year() - start.Year()
	months := int(end.Month()) - int(start.Month())
	total := years*12 + months
	if end.Day() < start.Day() {
		total--
	}
	return total
}

// currencyLabelFR maps a currency code to its French display label for the
// contract prose ("40 000 Francs CFA"); unknown codes fall back to the raw code.
func currencyLabelFR(code string) string {
	switch code {
	case "XOF", "XAF":
		return "Francs CFA"
	case "EUR":
		return "Euros"
	case "USD":
		return "Dollars US"
	default:
		return code
	}
}

// paymentFrequencyLabelFR maps a lease payment frequency to its French
// adverbial form for the contract's "ARTICLE 3 – LOYER" clause.
func paymentFrequencyLabelFR(freq rentalDomain.PaymentFrequency) string {
	switch freq {
	case rentalDomain.PaymentFrequencyMonthly:
		return "mensuellement"
	case rentalDomain.PaymentFrequencyBimonthly:
		return "tous les deux mois"
	case rentalDomain.PaymentFrequencyQuarterly:
		return "trimestriellement"
	case rentalDomain.PaymentFrequencyQuadrimonthly:
		return "tous les quatre mois"
	case rentalDomain.PaymentFrequencySemiAnnually:
		return "semestriellement"
	case rentalDomain.PaymentFrequencyAnnually:
		return "annuellement"
	default:
		return "mensuellement"
	}
}

// frenchDate prints a YYYY-MM-DD date as DD/MM/YYYY; anything else as given.
func frenchDate(iso string) string {
	d, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return d.Format("02/01/2006")
}
