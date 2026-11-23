package processors

import (
	"context"
	"regexp"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	propertyServices "maagi/internal/modules/property/application/services"
	taxServices "maagi/internal/modules/tax/application/services"
)

// OwnerServiceForTaxProvider is a function type that returns the owner service for lookups
type OwnerServiceForTaxProvider func() *ownerServices.OwnerService

// ConsolidatedTaxServiceProvider is a function type that returns the consolidated tax service
type ConsolidatedTaxServiceProvider func() *taxServices.ConsolidatedTaxService

// PropertyServiceForTaxProvider is a function type that returns the property service for lookups
type PropertyServiceForTaxProvider func() *propertyServices.PropertyService

// NOTE: PropertyTaxAccountServiceProvider is defined in owner_import_processor.go
// and is reused here for consistency

// TaxRecordImportProcessor implements ImportProcessor for tax record imports
// It links tax data to existing owners by owner_code and creates PropertyTaxAccount entities,
// TaxDeclarations, TaxInstallments (Q1-Q4), and TaxPayments (monthly)
type TaxRecordImportProcessor struct {
	ownerServiceProvider              OwnerServiceForTaxProvider
	propertyServiceProvider           PropertyServiceForTaxProvider
	propertyTaxAccountServiceProvider PropertyTaxAccountServiceProvider
	consolidatedTaxServiceProvider    ConsolidatedTaxServiceProvider
	defaultJurisdiction               string // Default jurisdiction code (e.g., "CI" for Ivory Coast)
}

// NewTaxRecordImportProcessor creates a new tax record import processor
// The processor uses owner service for owner_code lookups
func NewTaxRecordImportProcessor(
	ownerServiceProvider OwnerServiceForTaxProvider,
) *TaxRecordImportProcessor {
	return &TaxRecordImportProcessor{
		ownerServiceProvider: ownerServiceProvider,
		defaultJurisdiction:  "CI", // Default to Ivory Coast
	}
}

// NewTaxRecordImportProcessorWithTaxService creates a processor with property tax account service support
// This enables creating actual PropertyTaxAccount entities during import
func NewTaxRecordImportProcessorWithTaxService(
	ownerServiceProvider OwnerServiceForTaxProvider,
	propertyTaxAccountServiceProvider PropertyTaxAccountServiceProvider,
) *TaxRecordImportProcessor {
	return &TaxRecordImportProcessor{
		ownerServiceProvider:              ownerServiceProvider,
		propertyTaxAccountServiceProvider: propertyTaxAccountServiceProvider,
		defaultJurisdiction:               "CI", // Default to Ivory Coast
	}
}

// NewTaxRecordImportProcessorWithFullTaxSupport creates a processor with full tax entity support
// This enables creating PropertyTaxAccount, TaxDeclaration, TaxInstallment, and TaxPayment entities
func NewTaxRecordImportProcessorWithFullTaxSupport(
	ownerServiceProvider OwnerServiceForTaxProvider,
	propertyTaxAccountServiceProvider PropertyTaxAccountServiceProvider,
	consolidatedTaxServiceProvider ConsolidatedTaxServiceProvider,
) *TaxRecordImportProcessor {
	return &TaxRecordImportProcessor{
		ownerServiceProvider:              ownerServiceProvider,
		propertyTaxAccountServiceProvider: propertyTaxAccountServiceProvider,
		consolidatedTaxServiceProvider:    consolidatedTaxServiceProvider,
		defaultJurisdiction:               "CI", // Default to Ivory Coast
	}
}

// NewTaxRecordImportProcessorWithJurisdiction creates a processor with a specific default jurisdiction
func NewTaxRecordImportProcessorWithJurisdiction(
	ownerServiceProvider OwnerServiceForTaxProvider,
	defaultJurisdiction string,
) *TaxRecordImportProcessor {
	if defaultJurisdiction == "" {
		defaultJurisdiction = "CI"
	}
	return &TaxRecordImportProcessor{
		ownerServiceProvider: ownerServiceProvider,
		defaultJurisdiction:  defaultJurisdiction,
	}
}

// getOwnerService returns the owner service
func (p *TaxRecordImportProcessor) getOwnerService() *ownerServices.OwnerService {
	if p.ownerServiceProvider != nil {
		return p.ownerServiceProvider()
	}
	return nil
}

// getPropertyService returns the property service for property lookups
func (p *TaxRecordImportProcessor) getPropertyService() *propertyServices.PropertyService {
	if p.propertyServiceProvider != nil {
		return p.propertyServiceProvider()
	}
	return nil
}

// WithPropertyService sets the property service provider for property lookups
func (p *TaxRecordImportProcessor) WithPropertyService(provider PropertyServiceForTaxProvider) *TaxRecordImportProcessor {
	p.propertyServiceProvider = provider
	return p
}

// getPropertyTaxAccountService returns the property tax account service
func (p *TaxRecordImportProcessor) getPropertyTaxAccountService() *taxServices.PropertyTaxAccountService {
	if p.propertyTaxAccountServiceProvider != nil {
		return p.propertyTaxAccountServiceProvider()
	}
	return nil
}

// getConsolidatedTaxService returns the consolidated tax service
func (p *TaxRecordImportProcessor) getConsolidatedTaxService() *taxServices.ConsolidatedTaxService {
	if p.consolidatedTaxServiceProvider != nil {
		return p.consolidatedTaxServiceProvider()
	}
	return nil
}

// GetEntityType returns the entity type this processor handles
func (p *TaxRecordImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeTaxRecords
}

// GetTemplate returns the import template for tax records
func (p *TaxRecordImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeTaxRecords,
		DisplayName: "Tax Records",
		Description: "Import property tax assessments and payment records. Links tax data to existing owners by owner_code.",
		Fields: []importDomain.TemplateField{
			// Owner identification (at least one required)
			{
				Name:        "owner_code",
				DisplayName: "Owner Code",
				Required:    false, // Not strictly required if owner_name is provided
				DataType:    "string",
				Description: "Unique owner code (e.g., P-A3B5C). Preferred method for matching owners.",
				Example:     "P-A3B5C",
			},
			{
				Name:        "owner_name",
				DisplayName: "Owner Name",
				Required:    false, // Can be used for matching if owner_code is not available
				DataType:    "string",
				Description: "Owner name for matching (used if owner_code not provided). Must match exactly one existing owner.",
				Example:     "Amadou Koné",
			},
			{
				Name:        "property_code",
				DisplayName: "Property Code",
				Required:    false,
				DataType:    "string",
				Description: "Property code (e.g., PR-A1B2C3) for precise property matching. Overrides property search by name.",
				Example:     "PR-A1B2C3",
			},
			{
				Name:        "property_ref",
				DisplayName: "Property Reference",
				Required:    false,
				DataType:    "string",
				Description: "Property reference or identifier (legacy field, prefer property_code)",
				Example:     "PROP-001",
			},

			// Location
			{
				Name:        "municipality",
				DisplayName: "Municipality",
				Required:    false,
				DataType:    "string",
				Description: "Municipality or commune",
				Example:     "Abidjan",
			},
			{
				Name:        "neighborhood",
				DisplayName: "Neighborhood",
				Required:    false,
				DataType:    "string",
				Description: "Neighborhood or quartier",
				Example:     "Cocody",
			},

			// Tax account information
			{
				Name:        "tax_account_number",
				DisplayName: "Tax Account Number",
				Required:    false,
				DataType:    "string",
				Description: "Tax registration number (e.g., NCC in Ivory Coast)",
				Example:     "NCC-2024-001234",
			},
			{
				Name:        "tax_center",
				DisplayName: "Tax Center",
				Required:    false,
				DataType:    "string",
				Description: "Tax center or office name",
				Example:     "Centre des Impôts de Cocody",
			},
			{
				Name:        "accounting_post",
				DisplayName: "Accounting Post",
				Required:    false,
				DataType:    "string",
				Description: "Accounting office or post",
				Example:     "Poste Comptable d'Abidjan",
			},

			// Financial information
			{
				Name:        "tax_year",
				DisplayName: "Tax Year",
				Required:    false,
				DataType:    "number",
				Description: "Tax year (defaults to current year if not provided)",
				Example:     "2024",
			},
			{
				Name:        "previous_arrears",
				DisplayName: "Previous Arrears",
				Required:    false,
				DataType:    "number",
				Description: "Outstanding balance from previous years",
				Example:     "150000",
			},
			{
				Name:        "penalties",
				DisplayName: "Penalties",
				Required:    false,
				DataType:    "number",
				Description: "Late payment penalties",
				Example:     "25000",
			},
			{
				Name:        "annual_tax",
				DisplayName: "Annual Tax",
				Required:    false,
				DataType:    "number",
				Description: "Annual property tax amount",
				Example:     "500000",
			},
			{
				Name:        "total_due",
				DisplayName: "Total Due",
				Required:    false,
				DataType:    "number",
				Description: "Total amount due (arrears + penalties + annual tax)",
				Example:     "675000",
			},
			{
				Name:        "total_paid",
				DisplayName: "Total Paid",
				Required:    false,
				DataType:    "number",
				Description: "Total amount paid",
				Example:     "300000",
			},
			{
				Name:        "balance",
				DisplayName: "Balance",
				Required:    false,
				DataType:    "number",
				Description: "Remaining balance (total_due - total_paid)",
				Example:     "375000",
			},

			// Monthly payments (optional)
			{
				Name:        "month_01",
				DisplayName: "January Payment",
				Required:    false,
				DataType:    "number",
				Description: "January payment amount",
				Example:     "50000",
			},
			{
				Name:        "month_02",
				DisplayName: "February Payment",
				Required:    false,
				DataType:    "number",
				Description: "February payment amount",
				Example:     "50000",
			},
			{
				Name:        "month_03",
				DisplayName: "March Payment",
				Required:    false,
				DataType:    "number",
				Description: "March payment amount",
				Example:     "50000",
			},
			{
				Name:        "month_04",
				DisplayName: "April Payment",
				Required:    false,
				DataType:    "number",
				Description: "April payment amount",
				Example:     "50000",
			},
			{
				Name:        "month_05",
				DisplayName: "May Payment",
				Required:    false,
				DataType:    "number",
				Description: "May payment amount",
				Example:     "50000",
			},
			{
				Name:        "month_06",
				DisplayName: "June Payment",
				Required:    false,
				DataType:    "number",
				Description: "June payment amount",
				Example:     "50000",
			},
			{
				Name:        "month_07",
				DisplayName: "July Payment",
				Required:    false,
				DataType:    "number",
				Description: "July payment amount",
				Example:     "",
			},
			{
				Name:        "month_08",
				DisplayName: "August Payment",
				Required:    false,
				DataType:    "number",
				Description: "August payment amount",
				Example:     "",
			},
			{
				Name:        "month_09",
				DisplayName: "September Payment",
				Required:    false,
				DataType:    "number",
				Description: "September payment amount",
				Example:     "",
			},
			{
				Name:        "month_10",
				DisplayName: "October Payment",
				Required:    false,
				DataType:    "number",
				Description: "October payment amount",
				Example:     "",
			},
			{
				Name:        "month_11",
				DisplayName: "November Payment",
				Required:    false,
				DataType:    "number",
				Description: "November payment amount",
				Example:     "",
			},
			{
				Name:        "month_12",
				DisplayName: "December Payment",
				Required:    false,
				DataType:    "number",
				Description: "December payment amount",
				Example:     "",
			},

			// Additional fields
			{
				Name:        "notes",
				DisplayName: "Notes",
				Required:    false,
				DataType:    "string",
				Description: "Additional notes or comments about the tax record",
				Example:     "Payment plan agreed with owner",
			},
			{
				Name:        "action_items",
				DisplayName: "Action Items",
				Required:    false,
				DataType:    "string",
				Description: "Action items or follow-up tasks",
				Example:     "Schedule follow-up call; Send reminder letter",
			},
		},
		SampleData: []map[string]string{
			{
				"owner_code":         "P-A3B5C",
				"owner_name":         "Amadou Koné",
				"property_code":      "PR-X7Y8Z9",
				"property_ref":       "AB-001",
				"municipality":       "Abidjan",
				"neighborhood":       "Cocody",
				"tax_account_number": "NCC-2024-001234",
				"tax_center":         "Centre des Impôts de Cocody",
				"accounting_post":    "Poste Comptable d'Abidjan",
				"tax_year":           "2024",
				"previous_arrears":   "150000",
				"penalties":          "25000",
				"annual_tax":         "500000",
				"total_due":          "675000",
				"total_paid":         "300000",
				"balance":            "375000",
				"month_01":           "50000",
				"month_02":           "50000",
				"month_03":           "50000",
				"month_04":           "50000",
				"month_05":           "50000",
				"month_06":           "50000",
			},
			{
				"owner_code":         "P-B7D9E",
				"owner_name":         "Marie Diallo",
				"property_code":      "",
				"property_ref":       "",
				"municipality":       "Yamoussoukro",
				"neighborhood":       "",
				"tax_account_number": "",
				"tax_center":         "",
				"accounting_post":    "",
				"tax_year":           "2024",
				"previous_arrears":   "0",
				"penalties":          "0",
				"annual_tax":         "350000",
				"total_due":          "350000",
				"total_paid":         "350000",
				"balance":            "0",
			},
		},
		SupportedFormats: []string{"csv"},
	}
}

// PreProcess is called before processing starts (optional hook)
func (p *TaxRecordImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	// No pre-processing needed
	return nil
}

// PostProcess is called after processing completes (optional hook)
func (p *TaxRecordImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	// No post-processing needed
	return nil
}

// SupportsOperation returns whether this processor supports a given operation
func (p *TaxRecordImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}

// Helper functions

// isValidOwnerCode validates owner code format (P- followed by alphanumeric)
func isValidOwnerCode(ownerCode string) bool {
	if ownerCode == "" {
		return false
	}
	// Must start with P- (case insensitive)
	if !strings.HasPrefix(strings.ToUpper(ownerCode), "P-") {
		return false
	}
	// After P-, must have alphanumeric characters
	suffix := ownerCode[2:]
	if len(suffix) == 0 {
		return false
	}
	matched, _ := regexp.MatchString(`^[A-Za-z0-9]+$`, suffix)
	return matched
}

// cleanNumericValue removes formatting from numeric strings
func cleanNumericValue(value string) string {
	value = strings.TrimSpace(value)
	// Remove common thousand separators and currency symbols
	value = strings.ReplaceAll(value, ",", "")
	value = strings.ReplaceAll(value, " ", "")      // Regular space
	value = strings.ReplaceAll(value, "\u00A0", "") // No-break space
	value = strings.ReplaceAll(value, "\u202F", "") // Narrow no-break space (common in French numbers)
	value = strings.ReplaceAll(value, "\u2009", "") // Thin space
	value = strings.ReplaceAll(value, "\u2007", "") // Figure space
	value = strings.ReplaceAll(value, "CFA", "")
	value = strings.ReplaceAll(value, "XOF", "")
	value = strings.ReplaceAll(value, "€", "")
	value = strings.ReplaceAll(value, "$", "")
	return strings.TrimSpace(value)
}

// cleanStringValue normalizes whitespace in string values (collapses multiple spaces)
func cleanStringValue(value string) string {
	// Replace multiple whitespace (including Unicode spaces) with single space
	value = strings.ReplaceAll(value, "\u00A0", " ") // No-break space
	value = strings.ReplaceAll(value, "\u202F", " ") // Narrow no-break space
	value = strings.ReplaceAll(value, "\u2009", " ") // Thin space
	value = strings.ReplaceAll(value, "\t", " ")     // Tab
	// Collapse multiple spaces into one
	spaceRegex := regexp.MustCompile(`\s+`)
	value = spaceRegex.ReplaceAllString(value, " ")
	return strings.TrimSpace(value)
}

// ptrString returns a pointer to the string, or nil if the string is empty
func ptrString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// scoreOwnerNameMatch scores how well an owner matches the search name
// Returns 0-100 where 100 is perfect match
func scoreOwnerNameMatch(owner *ownerDomain.Owner, searchParts []string, normalizedSearch string) int {
	if owner == nil {
		return 0
	}

	score := 0

	// Build all possible name variations for the owner
	ownerNames := []string{}

	// For individuals: try First Last and Last First
	if owner.FirstName != "" || owner.LastName != "" {
		firstName := strings.ToLower(strings.TrimSpace(owner.FirstName))
		lastName := strings.ToLower(strings.TrimSpace(owner.LastName))

		if firstName != "" && lastName != "" {
			ownerNames = append(ownerNames,
				firstName+" "+lastName,  // "amadou koné"
				lastName+" "+firstName,  // "koné amadou"
				lastName+", "+firstName, // "koné, amadou"
			)
		} else if firstName != "" {
			ownerNames = append(ownerNames, firstName)
		} else if lastName != "" {
			ownerNames = append(ownerNames, lastName)
		}
	}

	// For companies
	if owner.CompanyName != "" {
		ownerNames = append(ownerNames, strings.ToLower(strings.TrimSpace(owner.CompanyName)))
	}

	// Check for exact match (100 points)
	for _, name := range ownerNames {
		if name == normalizedSearch {
			return 100
		}
	}

	// Check if all search parts are found in owner name (80 points)
	ownerNameParts := []string{}
	if owner.FirstName != "" {
		ownerNameParts = append(ownerNameParts, strings.ToLower(strings.TrimSpace(owner.FirstName)))
	}
	if owner.LastName != "" {
		ownerNameParts = append(ownerNameParts, strings.ToLower(strings.TrimSpace(owner.LastName)))
	}
	if owner.CompanyName != "" {
		ownerNameParts = append(ownerNameParts, strings.Fields(strings.ToLower(strings.TrimSpace(owner.CompanyName)))...)
	}

	matchedParts := 0
	for _, searchPart := range searchParts {
		for _, ownerPart := range ownerNameParts {
			// Exact part match
			if searchPart == ownerPart {
				matchedParts++
				break
			}
			// Partial match (one contains the other)
			if strings.Contains(ownerPart, searchPart) || strings.Contains(searchPart, ownerPart) {
				matchedParts++
				break
			}
		}
	}

	if len(searchParts) > 0 {
		matchRatio := float64(matchedParts) / float64(len(searchParts))
		score = int(matchRatio * 80)
	}

	// Bonus points if owner name contains all search parts regardless of order
	allFound := true
	ownerFullName := strings.ToLower(buildOwnerFullName(owner))
	for _, part := range searchParts {
		if !strings.Contains(ownerFullName, part) {
			allFound = false
			break
		}
	}
	if allFound && len(searchParts) > 0 {
		score += 15
	}

	return score
}

// normalizeOwnerName normalizes an owner name for comparison
// Removes extra spaces, converts to lowercase, removes common prefixes/suffixes
func normalizeOwnerName(name string) string {
	// Convert to lowercase and trim
	name = strings.ToLower(strings.TrimSpace(name))

	// Remove common titles and suffixes (French and English)
	titles := []string{
		"m.", "mme", "mme.", "mlle", "mlle.", "dr", "dr.", "me", "me.",
		"mr", "mr.", "mrs", "mrs.", "ms", "ms.", "miss", "sir",
		"(m)", "(m.)", "(mme)", "(docteur)", "(dr)", "(dr.)",
	}
	for _, title := range titles {
		name = strings.TrimPrefix(name, title+" ")
		name = strings.TrimSuffix(name, " "+title)
	}

	// Remove extra whitespace
	name = strings.Join(strings.Fields(name), " ")

	return name
}

// buildOwnerFullName constructs the full name of an owner
func buildOwnerFullName(owner *ownerDomain.Owner) string {
	if owner == nil {
		return ""
	}

	// For company/non-individual owners
	if owner.CompanyName != "" {
		return owner.CompanyName
	}

	// For individual owners
	parts := []string{}
	if owner.FirstName != "" {
		parts = append(parts, owner.FirstName)
	}
	if owner.LastName != "" {
		parts = append(parts, owner.LastName)
	}

	return strings.Join(parts, " ")
}

// getOwnerIdentifier returns the best identifier for error messages
func getOwnerIdentifier(ownerCode, ownerName string) string {
	if ownerCode != "" {
		return ownerCode
	}
	if ownerName != "" {
		// Truncate long names for readability
		if len(ownerName) > 50 {
			return ownerName[:47] + "..."
		}
		return ownerName
	}
	return "<unknown>"
}
