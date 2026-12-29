package processors

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	taxServices "maagi/internal/modules/tax/application/services"
	"maagi/internal/shared/domain"
)

// OwnerServiceProvider is a function type that returns the owner service facade
// This allows the processor to always use the current facade (which may be updated with encryption support)
type OwnerServiceProvider func() *ownerServices.OwnerServiceFacade

// OwnerRepositoryProvider is a function type that returns the owner repository
// Used for checking existing owners by phone/email during import
type OwnerRepositoryProvider func() ownerDomain.OwnerRepository

// PropertyTaxAccountServiceProvider is a function type that returns the property tax account service
// Used for creating property tax accounts during owner import
type PropertyTaxAccountServiceProvider func() *taxServices.PropertyTaxAccountService

// OwnerImportProcessor implements ImportProcessor for owner imports
type OwnerImportProcessor struct {
	partyVocabularyAware
	ownerServiceProvider              OwnerServiceProvider
	ownerService                      *ownerServices.OwnerServiceFacade // Cached for backwards compatibility
	ownerRepositoryProvider           OwnerRepositoryProvider
	ownerRepository                   ownerDomain.OwnerRepository // Cached for backwards compatibility
	propertyTaxAccountServiceProvider PropertyTaxAccountServiceProvider
	seenIdentityKeys                  map[string]domain.ID // In-job de-duplication by name/company identity
}

func (p *OwnerImportProcessor) normalizeRecord(record map[string]string) map[string]string {
	// Supports both the standard owners CSV (email, first_name, ...) and the denormalized migration CSV
	// (owner_email, owner_first_name, ...) by mapping owner_ fields into the standard schema.
	normalized := make(map[string]string, len(record)+4)

	// Copy original values first (keeps compatibility with non-owner columns in denormalized files).
	for k, v := range record {
		normalized[k] = v
	}

	// Map owner_ prefixed fields to standard keys (only if standard key is empty).
	ownerKeyMap := map[string]string{
		"owner_type":                "owner_type",
		"owner_first_name":          "first_name",
		"owner_last_name":           "last_name",
		"owner_company_name":        "company_name",
		"owner_email":               "email",
		"owner_phone":               "phone",
		"owner_secondary_phone":     "secondary_phone",
		"owner_status":              "status",
		"owner_manager_name":        "manager_name",
		"owner_address_street":      "address_street",
		"owner_address_city":        "address_city",
		"owner_address_postal_code": "address_postal_code",
		"owner_address_country":     "address_country",
		"owner_passport_number":     "passport_number",
		"owner_national_id":         "national_id",
		"owner_tax_id":              "tax_id",
		"owner_deceased_name":       "deceased_name",
		"owner_death_date":          "death_date",
	}

	for src, dst := range ownerKeyMap {
		val := strings.TrimSpace(record[src])
		if val == "" {
			continue
		}
		if strings.TrimSpace(normalized[dst]) == "" {
			normalized[dst] = val
		}
	}

	// Preserve legacy_owner_id (useful for cross-referencing during migration).
	if strings.TrimSpace(normalized["legacy_owner_id"]) == "" {
		if v := strings.TrimSpace(record["legacy_owner_id"]); v != "" {
			normalized["legacy_owner_id"] = v
		}
	}

	return normalized
}

func (p *OwnerImportProcessor) identityKey(ownerType, firstName, lastName, companyName string) string {
	normalizeStr := func(s string) string {
		return strings.ToLower(strings.TrimSpace(s))
	}

	isIndividual := !isOrganizationCategory(ownerType)
	if isIndividual {
		fn := normalizeStr(firstName)
		ln := normalizeStr(lastName)
		if fn == "" && ln == "" {
			return ""
		}
		return "individual|" + fn + "|" + ln
	}

	cn := normalizeStr(companyName)
	if cn == "" {
		return ""
	}
	return "company|" + cn
}

// NewOwnerImportProcessor creates a new owner import processor
func NewOwnerImportProcessor(ownerService *ownerServices.OwnerServiceFacade) *OwnerImportProcessor {
	return &OwnerImportProcessor{
		ownerService: ownerService,
	}
}

// NewOwnerImportProcessorWithProvider creates a new owner import processor with a service provider
// This is the preferred constructor as it always uses the current facade (with encryption support)
func NewOwnerImportProcessorWithProvider(provider OwnerServiceProvider) *OwnerImportProcessor {
	return &OwnerImportProcessor{
		ownerServiceProvider: provider,
	}
}

// getPropertyTaxAccountService returns the property tax account service for creating accounts
func (p *OwnerImportProcessor) getPropertyTaxAccountService() *taxServices.PropertyTaxAccountService {
	if p.propertyTaxAccountServiceProvider != nil {
		return p.propertyTaxAccountServiceProvider()
	}
	return nil
}

// getOwnerService returns the owner service facade, preferring the provider if available
func (p *OwnerImportProcessor) getOwnerService() *ownerServices.OwnerServiceFacade {
	if p.ownerServiceProvider != nil {
		return p.ownerServiceProvider()
	}
	return p.ownerService
}

// getOwnerRepository returns the owner repository, preferring the provider if available
func (p *OwnerImportProcessor) getOwnerRepository() ownerDomain.OwnerRepository {
	if p.ownerRepositoryProvider != nil {
		return p.ownerRepositoryProvider()
	}
	return p.ownerRepository
}

// GetEntityType returns the entity type this processor handles
func (p *OwnerImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeOwner
}

// GetTemplate returns the import template for owners
func (p *OwnerImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeOwner,
		DisplayName: "Property Owners",
		Description: "Import property owners with contact and organizational information. Email is required.",
		Fields: []importDomain.TemplateField{
			{
				Name:        "email",
				DisplayName: "Email",
				Required:    true,
				DataType:    "email",
				Description: "Owner's email address. Duplicates are allowed across different owners.",
				Example:     "john.owner@example.com",
			},
			{
				Name:        "first_name",
				DisplayName: "First Name",
				Required:    true,
				DataType:    "string",
				Description: "Owner's first name (required for individual owners)",
				Example:     "John",
			},
			{
				Name:        "last_name",
				DisplayName: "Last Name",
				Required:    true,
				DataType:    "string",
				Description: "Owner's last name (required for individual owners)",
				Example:     "Smith",
			},
			{
				Name:        "owner_type",
				DisplayName: "Owner Type",
				Required:    false,
				DataType:    "string",
				Description: "Owner category: individual (default), individual_enterprise, company, nonprofit, public_body, other_organization, succession (estate), or their labels in the agency's country (country pack); joint_tenancy (indivision) where the country accepts it.",
				Example:     "individual",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"individual", "individual_enterprise", "company", "nonprofit", "public_body", "other_organization", "succession", "joint_tenancy"},
				},
			},
			{
				Name:        "company_name",
				DisplayName: "Company Name",
				Required:    false,
				DataType:    "string",
				Description: "Company name (required for non-individual owners)",
				Example:     "Smith Property Holdings Inc.",
			},
			{
				Name:        "legal_form",
				DisplayName: "Legal Form",
				Required:    false,
				DataType:    "string",
				Description: "Legal form of an organisation owner: a code of the country's legal forms (sarl, sas, gie, sci, other...) or its label (SARL, S.C.I, Entreprise individuelle); ignored for a person, an unknown value is left empty with a warning",
				Example:     "SCI",
			},
			{
				Name:        "manager_name",
				DisplayName: "Manager/Contact Person",
				Required:    false,
				DataType:    "string",
				Description: "Manager (for companies/trusts) or designated contact person (for individuals) - e.g., property manager, family member, or legal representative",
				Example:     "Jane Doe (Property Manager)",
			},
			{
				Name:        "owner_salutation",
				DisplayName: "Owner Title",
				Required:    false,
				DataType:    "string",
				Description: "Title of the owner when a person: M., Mme, Mlle, Dr, Me or Pr (Mr, Mrs, Miss also accepted). Ignored for a company or other represented owner. An unknown value is left empty with a warning.",
				Example:     "M.",
			},
			{
				Name:        "owner_manager_salutation",
				DisplayName: "Owner Manager Title",
				Required:    false,
				DataType:    "string",
				Description: "Title of the owner's manager or representative (owner_manager_name): M., Mme, Mlle, Dr, Me or Pr. Ignored when there is no manager name. An unknown value is left empty with a warning.",
				Example:     "Mme",
			},
			{
				Name:        "phone",
				DisplayName: "Phone Number",
				Required:    false,
				DataType:    "string",
				Description: "Owner's primary phone number.",
				Example:     "+1-555-0123",
			},
			{
				Name:        "secondary_phone",
				DisplayName: "Secondary Phone",
				Required:    false,
				DataType:    "string",
				Description: "Owner's secondary/alternative phone number",
				Example:     "+1-555-0456",
			},
			{
				Name:        "address_street",
				DisplayName: "Street Address",
				Required:    false,
				DataType:    "string",
				Description: "Street address",
				Example:     "123 Main Street",
			},
			{
				Name:        "address_city",
				DisplayName: "City",
				Required:    false,
				DataType:    "string",
				Description: "City",
				Example:     "New York",
			},
			{
				Name:        "address_postal_code",
				DisplayName: "Postal Code",
				Required:    false,
				DataType:    "string",
				Description: "Postal/ZIP code",
				Example:     "10001",
			},
			{
				Name:        "address_country",
				DisplayName: "Country",
				Required:    false,
				DataType:    "string",
				Description: "Country",
				Example:     "USA",
			},
			{
				Name:        "status",
				DisplayName: "Status",
				Required:    false,
				DataType:    "string",
				Description: "Owner status: 'active' (default) or 'inactive'. Use 'inactive' to import historical/archived owners.",
				Example:     "active",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"active", "inactive"},
				},
			},
			// Owner Code - human-readable identifier
			{
				Name:        "owner_code",
				DisplayName: "Owner Code",
				Required:    false,
				DataType:    "string",
				Description: "Human-readable owner code (format: P-XXXXX). Auto-generated if not provided.",
				Example:     "P-A3B5C",
			},
			// Identity Documents (encrypted at rest)
			{
				Name:        "passport_number",
				DisplayName: "Passport Number",
				Required:    false,
				DataType:    "string",
				Description: "Owner's passport number (encrypted at rest)",
				Example:     "AB1234567",
			},
			{
				Name:        "national_id",
				DisplayName: "National ID",
				Required:    false,
				DataType:    "string",
				Description: "Owner's national ID number (encrypted at rest)",
				Example:     "1234567890123",
			},
			{
				Name:        "tax_id",
				DisplayName: "Tax ID",
				Required:    false,
				DataType:    "string",
				Description: "Owner's tax identification number (encrypted at rest)",
				Example:     "TAX-123456789",
			},
			// Property Tax Account fields (for PropertyTaxAccount entity)
			{
				Name:        "property_tax_account",
				DisplayName: "Property Tax Account",
				Required:    false,
				DataType:    "string",
				Description: "Property tax registration number (e.g., NCC, property tax ID). Creates a PropertyTaxAccount record for this owner.",
				Example:     "NCC-2024-001234",
			},
			{
				Name:        "property_tax_jurisdiction",
				DisplayName: "Property Tax Jurisdiction",
				Required:    false,
				DataType:    "string",
				Description: "Jurisdiction code for the property tax account (ISO country code); empty uses the agency's country.",
				Example:     "CI",
			},
			{
				Name:        "property_tax_center",
				DisplayName: "Property Tax Center",
				Required:    false,
				DataType:    "string",
				Description: "Tax center or office where the property tax account is registered.",
				Example:     "Centre des Impôts de Cocody",
			},
		},
		SampleData: []map[string]string{
			{
				"email":                     "john.owner@example.com",
				"first_name":                "John",
				"last_name":                 "Smith",
				"owner_type":                "individual",
				"phone":                     "+1-555-0123",
				"secondary_phone":           "+1-555-0124",
				"address_street":            "123 Main Street",
				"address_city":              "New York",
				"address_postal_code":       "10001",
				"address_country":           "USA",
				"status":                    "active",
				"company_name":              "",
				"manager_name":              "John Smith Jr. (Son)",
				"passport_number":           "AB1234567",
				"national_id":               "123-45-6789",
				"tax_id":                    "TAX-987654321",
				"property_tax_account":      "",
				"property_tax_jurisdiction": "",
				"property_tax_center":       "",
			},
			{
				"email":                     "proprietaire@example.ci",
				"first_name":                "Amadou",
				"last_name":                 "Koné",
				"owner_type":                "individual",
				"phone":                     "+225 07 08 09 10 11",
				"secondary_phone":           "",
				"address_street":            "Rue des Jardins, Cocody",
				"address_city":              "Abidjan",
				"address_postal_code":       "",
				"address_country":           "Ivory Coast",
				"status":                    "active",
				"company_name":              "",
				"manager_name":              "",
				"passport_number":           "",
				"national_id":               "CI-1234567890",
				"tax_id":                    "",
				"property_tax_account":      "NCC-2024-001234",
				"property_tax_jurisdiction": "",
				"property_tax_center":       "Centre des Impôts de Cocody",
			},
			{
				"email":                     "contact@holdings.com",
				"first_name":                "",
				"last_name":                 "",
				"owner_type":                "company",
				"phone":                     "+1-555-0456",
				"secondary_phone":           "+1-555-0457",
				"address_street":            "456 Corporate Blvd",
				"address_city":              "Boston",
				"address_postal_code":       "02101",
				"address_country":           "USA",
				"status":                    "active",
				"company_name":              "ABC Property Holdings Inc.",
				"manager_name":              "Jane Manager",
				"passport_number":           "",
				"national_id":               "",
				"tax_id":                    "EIN-12-3456789",
				"property_tax_account":      "",
				"property_tax_jurisdiction": "",
				"property_tax_center":       "",
			},
			{
				"email":                     "indivision@example.sn",
				"first_name":                "",
				"last_name":                 "",
				"owner_type":                "joint_tenancy",
				"phone":                     "+221771234567",
				"secondary_phone":           "+221338009900",
				"address_street":            "15 Rue de la République",
				"address_city":              "Dakar",
				"address_postal_code":       "",
				"address_country":           "Senegal",
				"status":                    "inactive",
				"company_name":              "Indivision Diallo-Sow",
				"manager_name":              "Amadou Diallo (Représentant)",
				"passport_number":           "",
				"national_id":               "SN-1234567890",
				"tax_id":                    "NINEA-123456789",
				"property_tax_account":      "SN-PROP-TAX-5678",
				"property_tax_jurisdiction": "SN",
				"property_tax_center":       "Centre des Impôts de Dakar",
			},
		},
		SupportedFormats: []string{"csv"},
	}
}

// ValidateRecord validates an owner import record
func (p *OwnerImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	record = p.normalizeRecord(record)

	var errors []importDomain.ValidationError

	// Email is required (imports do not generate synthetic/dummy emails)
	email := strings.TrimSpace(record["email"])
	phone := strings.TrimSpace(record["phone"])
	if email == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "email",
			Message: "email is required",
		})
	}

	// Validate email format if provided
	if email != "" && !isValidEmail(email) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "email",
			Value:   email,
			Message: "invalid email format",
		})
	}

	// Validate phone format if provided (basic validation)
	if phone != "" && !isValidPhone(phone) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "phone",
			Value:   phone,
			Message: "invalid phone format (must contain at least 6 digits)",
		})
	}

	// Get owner type (default to individual if not specified)
	ownerType, isValidOwnerType := importOwnerCategory(ctx, record["owner_type"])

	// Validate owner type (codes, old codes and the labels of the agency's country)
	if !isValidOwnerType {
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_type",
			Value:   ownerType,
			Message: invalidOwnerTypeMessage,
		})
		// Don't continue with owner_type-specific validation if type is invalid
		return errors
	}

	// Validate status if provided
	status := strings.TrimSpace(record["status"])
	if status != "" && status != "active" && status != "inactive" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "status",
			Value:   status,
			Message: "invalid status: must be 'active' or 'inactive'",
		})
	}

	// Validate owner_code format if provided (should start with P-)
	if ownerCode := strings.TrimSpace(record["owner_code"]); ownerCode != "" {
		if !strings.HasPrefix(strings.ToUpper(ownerCode), "P-") {
			errors = append(errors, importDomain.ValidationError{
				Column:  "owner_code",
				Value:   ownerCode,
				Message: "owner_code must start with 'P-' (e.g., P-A3B5C)",
			})
		}
	}

	// Validation rules based on owner type
	if !isOrganizationCategory(ownerType) {
		// For natural persons (individuals and sole proprietors), first_name and last_name are required
		if firstName := strings.TrimSpace(record["first_name"]); firstName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "first_name",
				Message: "first_name is required for individual owners",
			})
		}

		if lastName := strings.TrimSpace(record["last_name"]); lastName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "last_name",
				Message: "last_name is required for individual owners",
			})
		}
	} else {
		// For non-individual owners, company_name is required
		if companyName := strings.TrimSpace(record["company_name"]); companyName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "company_name",
				Message: fmt.Sprintf("company_name is required for %s owners", ownerType),
			})
		}

		// For joint_tenancy, manager_name (primary contact) is optional but recommended
		// Note: Some legacy imports may not have manager_name populated
		if ownerType == "joint_tenancy" {
			if managerName := strings.TrimSpace(record["manager_name"]); managerName == "" {
				// Just log a warning, don't fail validation
				// Manager name is helpful but not strictly required
			}
		}
	}

	return errors
}

// ProcessRecord processes a single owner import record
func (p *OwnerImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	// The agency's country vocabulary (categories, legal forms, labels) for this row's parsing.
	ctx, err := p.vocabularyContext(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	record = p.normalizeRecord(record)

	result := &importDomain.ProcessResult{
		Success: false,
		Action:  importDomain.ImportActionFailed,
	}

	// Validate record first
	validationErrors := p.ValidateRecord(ctx, record)
	if len(validationErrors) > 0 {
		result.ValidationErrors = validationErrors
		return result, nil
	}

	// Skip processing if validate-only mode
	if options.ValidateOnly {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	email := strings.TrimSpace(record["email"])
	phone := strings.TrimSpace(record["phone"])
	ownerType, _ := importOwnerCategory(ctx, record["owner_type"])

	// Get name fields for duplicate comparison (needed for phone and email checks)
	firstName := strings.TrimSpace(record["first_name"])
	lastName := strings.TrimSpace(record["last_name"])
	companyName := strings.TrimSpace(record["company_name"])

	// Salutations (owner_salutation / owner_manager_salutation): bad values warn, never reject.
	salutation, managerSalutation := importOwnerSalutations(record, ownerType, record["manager_name"], result)
	// A reused (duplicate) owner takes the file's salutations; other fields stay as stored.
	refreshExisting := func(id domain.ID) {
		if !options.DryRun {
			applyOwnerSalutationsToExisting(ctx, p.getOwnerService(), id, tenantID, userID, salutation, managerSalutation)
		}
	}

	// In-file identity de-duplication: the migration CSV repeats the same owner across many rows.
	// Owners are unique on (first_name,last_name) for individuals, or (company_name) for companies.
	if key := p.identityKey(ownerType, firstName, lastName, companyName); key != "" && p.seenIdentityKeys != nil {
		if existingID, ok := p.seenIdentityKeys[key]; ok {
			if options.SkipDuplicates {
				result.Action = importDomain.ImportActionSkipped
				result.ProcessingErrors = []importDomain.ProcessingError{{
					Code:    importDomain.ProcessingErrorDuplicate,
					Message: "Owner with same identity already processed in this import job",
				}}
				if !existingID.IsEmpty() {
					result.EntityID = &existingID
				}
				return result, nil
			}
		}
	}

	// DB-level identity de-duplication (best-effort): if an owner with the same identity already exists,
	// skip creating a duplicate even when email/phone differ.
	if options.SkipDuplicates {
		repo := p.getOwnerRepository()
		if repo != nil {
			search := ""
			if !isOrganizationCategory(ownerType) {
				if firstName != "" || lastName != "" {
					search = strings.TrimSpace(firstName + " " + lastName)
				}
			} else {
				search = strings.TrimSpace(companyName)
			}

			if search != "" {
				page, err := repo.List(ctx, tenantID, ownerDomain.OwnerFilters{Search: search, Page: 1, Limit: 10})
				if err == nil && page != nil {
					for i := range page.Owners {
						existing := page.Owners[i]
						if p.isSameOwnerIdentity(&existing, ownerType, firstName, lastName, companyName) {
							if key := p.identityKey(ownerType, firstName, lastName, companyName); key != "" && p.seenIdentityKeys != nil {
								p.seenIdentityKeys[key] = existing.ID
							}
							result.Action = importDomain.ImportActionSkipped
							result.EntityID = &existing.ID
							refreshExisting(existing.ID)
							result.ProcessingErrors = []importDomain.ProcessingError{{
								Code:    importDomain.ProcessingErrorDuplicate,
								Message: "Owner with same identity already exists",
							}}
							return result, nil
						}
					}
				}
			}
		}
	}

	// Check for existing owner by phone first (if repository is available)
	// Use name-based uniqueness: phone + name combination must be unique
	repo := p.getOwnerRepository()
	if repo != nil && phone != "" {
		existingOwner, err := repo.GetByPhone(ctx, tenantID, phone)
		if err == nil && existingOwner != nil {
			// Check if this is a true duplicate (same phone + same identifying name)
			isTrueDuplicate := p.isSameOwnerIdentity(existingOwner, ownerType, firstName, lastName, companyName)

			if isTrueDuplicate && options.SkipDuplicates {
				if key := p.identityKey(ownerType, firstName, lastName, companyName); key != "" && p.seenIdentityKeys != nil {
					p.seenIdentityKeys[key] = existingOwner.ID
				}

				result.Action = importDomain.ImportActionSkipped
				result.ProcessingErrors = []importDomain.ProcessingError{
					{
						Code:    importDomain.ProcessingErrorDuplicate,
						Message: fmt.Sprintf("Owner with phone %s and same name already exists (ID: %s)", phone, existingOwner.ID.String()),
					},
				}
				result.EntityID = &existingOwner.ID
				refreshExisting(existingOwner.ID)
				return result, nil
			}
			// If same phone but different identity, continue with import.
		}
	}

	// Email provided - optionally check for true duplicates with name-based uniqueness
	if email != "" && repo != nil {
		existingOwner, err := repo.GetByEmailOrOriginalEmail(ctx, tenantID, email)
		if err == nil && existingOwner != nil {
			isTrueDuplicate := p.isSameOwnerIdentity(existingOwner, ownerType, firstName, lastName, companyName)
			if isTrueDuplicate && options.SkipDuplicates {
				if key := p.identityKey(ownerType, firstName, lastName, companyName); key != "" && p.seenIdentityKeys != nil {
					p.seenIdentityKeys[key] = existingOwner.ID
				}

				result.Action = importDomain.ImportActionSkipped
				result.ProcessingErrors = []importDomain.ProcessingError{{
					Code:    importDomain.ProcessingErrorDuplicate,
					Message: fmt.Sprintf("Owner with email %s and same name already exists (ID: %s)", email, existingOwner.ID.String()),
				}}
				result.EntityID = &existingOwner.ID
				refreshExisting(existingOwner.ID)
				return result, nil
			}
			// Same email but different identity: allow import as-is (no synthetic emails).
		}
	}

	// Convert to create request (no synthetic/dummy emails)
	createReq := p.convertToCreateRequest(ctx, record)
	createReq.LegalForm = importLegalForm(ctx, p.normalizeRecord(record), createReq.OwnerType, result, "legal_form", "owner_legal_form")
	createReq.Salutation, createReq.ManagerSalutation = salutation, managerSalutation

	// Create the owner using the service (use getter to always get current facade with encryption)
	// Retry strategy:
	// - If identity encryption fails due to missing key material, retry once without identity docs.
	var response *ownerServices.OwnerResponse
	warnings := make([]importDomain.ProcessingError, 0, 2)

	hasEncryptionKeyMissing := func(err error) bool {
		if err == nil {
			return false
		}
		s := strings.ToLower(err.Error())
		return strings.Contains(s, "encryption key not found") || strings.Contains(s, "encryption failed")
	}

	clearedIdentity := false
	for attempt := 0; attempt < 2; attempt++ {
		resp, err := p.getOwnerService().CreateOwner(ctx, createReq, userID, tenantID)
		if err == nil {
			response = resp
			break
		}

		// Retry without identity documents if encryption keys aren't available.
		if !clearedIdentity && hasEncryptionKeyMissing(err) {
			clearedIdentity = true
			createReq.PassportNumber = ""
			createReq.NationalID = ""
			createReq.TaxID = ""
			warnings = append(warnings, importDomain.ProcessingError{
				Code:    "WARNING",
				Message: "Identity documents were omitted because encryption keys are not configured",
			})
			continue
		}

		// Check if it's a duplicate error (general)
		if options.SkipDuplicates && (strings.Contains(strings.ToLower(err.Error()), "already exists") || strings.Contains(strings.ToLower(err.Error()), "duplicate")) {
			result.Action = importDomain.ImportActionSkipped
			result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
				Code:    importDomain.ProcessingErrorDuplicate,
				Message: err.Error(),
			})
			return result, nil
		}

		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorDatabase,
				Message: err.Error(),
			},
		}
		return result, nil
	}

	if response == nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorDatabase,
				Message: "owner creation failed after retries",
			},
		}
		return result, nil
	}

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &response.ID
	if key := p.identityKey(ownerType, firstName, lastName, companyName); key != "" && p.seenIdentityKeys != nil {
		p.seenIdentityKeys[key] = response.ID
	}

	mirrorSalutationWarnings(result)

	// Surface any non-fatal warnings from retries
	if len(warnings) > 0 {
		result.ProcessingErrors = append(result.ProcessingErrors, warnings...)
	}

	// Create PropertyTaxAccount if property_tax_account field is provided
	propertyTaxAccount := strings.TrimSpace(record["property_tax_account"])
	if propertyTaxAccount != "" {
		taxAccountService := p.getPropertyTaxAccountService()
		if taxAccountService != nil {
			// Without a jurisdiction the number goes to the owner's tax profile in the agency's country
			// (created or updated: a tax_id column may already have created it); never a hard-coded country.
			jurisdiction := strings.TrimSpace(record["property_tax_jurisdiction"])
			var err error
			if jurisdiction == "" {
				jurisdiction = "agency"
				err = taxAccountService.SetOwnerTaxNumber(ctx, tenantID, userID, response.ID, propertyTaxAccount)
			} else {
				_, err = taxAccountService.CreateAccount(ctx, taxServices.CreatePropertyTaxAccountRequest{
					OwnerID:          response.ID,
					OwnerCode:        response.OwnerCode,
					JurisdictionCode: jurisdiction,
					AccountNumber:    &propertyTaxAccount,
				}, userID, tenantID)
			}
			if err != nil {
				// Don't fail the import, just add a warning
				result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
					Code:    "WARNING",
					Message: fmt.Sprintf("Failed to create property tax account: %v", err),
				})
			} else {
				result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
					Code:    "INFO",
					Message: fmt.Sprintf("Property tax account created for jurisdiction %s", jurisdiction),
				})
			}
		} else {
			// Tax service not configured - add a warning
			result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
				Code:    "WARNING",
				Message: "Property tax account field provided but tax service not configured",
			})
		}
	}

	return result, nil
}

// PreProcess is called before processing starts (optional hook)
func (p *OwnerImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	// Reset in-job identity cache used for de-duplicating repeated owners in denormalized CSV files.
	p.seenIdentityKeys = make(map[string]domain.ID)
	return nil
}

// PostProcess is called after processing completes (optional hook)
func (p *OwnerImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	// No post-processing needed for owners
	return nil
}

// SupportsOperation checks if an operation is supported
func (p *OwnerImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}

// isSameOwnerIdentity checks if an existing owner matches the import record's identity
// For individual owners: email + first_name + last_name must match
// For company/joint_tenancy: email + company_name must match
func (p *OwnerImportProcessor) isSameOwnerIdentity(existingOwner *ownerDomain.Owner, importOwnerType, firstName, lastName, companyName string) bool {
	// Normalize strings for comparison (case-insensitive, trimmed)
	normalizeStr := func(s string) string {
		return strings.ToLower(strings.TrimSpace(s))
	}

	// Determine if the import record is for an individual or non-individual owner type
	isIndividualImport := importOwnerType == "" || importOwnerType == "individual"

	if isIndividualImport {
		// For individual owners: match on first_name + last_name
		return normalizeStr(existingOwner.FirstName) == normalizeStr(firstName) &&
			normalizeStr(existingOwner.LastName) == normalizeStr(lastName)
	} else {
		// For company, trust, partnership, joint_tenancy: match on company_name
		return normalizeStr(existingOwner.CompanyName) == normalizeStr(companyName)
	}
}

// convertToCreateRequest converts a CSV record to an owner create request.
func (p *OwnerImportProcessor) convertToCreateRequest(ctx context.Context, record map[string]string) ownerServices.CreateOwnerRequest {
	record = p.normalizeRecord(record)

	email := strings.TrimSpace(record["email"])
	// Default owner type to "individual" if not provided
	ownerType, _ := importOwnerCategory(ctx, record["owner_type"])

	// Default status to "active" if not provided
	status := strings.TrimSpace(record["status"])
	if status == "" {
		status = "active"
	}

	// Parse optional owner_code - if provided, normalize to uppercase
	var ownerCode *string
	if code := strings.TrimSpace(record["owner_code"]); code != "" {
		normalizedCode := strings.ToUpper(code)
		ownerCode = &normalizedCode
	}

	req := ownerServices.CreateOwnerRequest{
		FirstName:      strings.TrimSpace(record["first_name"]),
		LastName:       strings.TrimSpace(record["last_name"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		ManagerName:    strings.TrimSpace(record["manager_name"]),
		Email:          email,
		Phone:          strings.TrimSpace(record["phone"]),
		SecondaryPhone: strings.TrimSpace(record["secondary_phone"]),
		OwnerType:      ownerType,
		Status:         status,
		// Owner code (optional, auto-generated if not provided)
		OwnerCode: ownerCode,
		// Identity fields (will be encrypted by the service layer)
		PassportNumber: strings.TrimSpace(record["passport_number"]),
		NationalID:     strings.TrimSpace(record["national_id"]),
		TaxID:          strings.TrimSpace(record["tax_id"]),
		// A migrated estate opens verified: no checks on import.
		SuccessionImport: importSuccession(record, string(ownerType), "deceased_name", "death_date", nil),
	}

	if legacyOwnerID := strings.TrimSpace(record["legacy_owner_id"]); legacyOwnerID != "" {
		req.Metadata = map[string]interface{}{
			"legacy_owner_id": legacyOwnerID,
		}
	}

	// Add address if any address field is provided
	if record["address_street"] != "" || record["address_city"] != "" ||
		record["address_postal_code"] != "" || record["address_country"] != "" {
		req.Address = &ownerServices.AddressRequest{
			Street:     strings.TrimSpace(record["address_street"]),
			City:       strings.TrimSpace(record["address_city"]),
			PostalCode: strings.TrimSpace(record["address_postal_code"]),
			Country:    strings.TrimSpace(record["address_country"]),
		}
	}

	return req
}

// isValidPhone validates that a phone number contains at least 6 digits
func isValidPhone(phone string) bool {
	if phone == "" {
		return false
	}

	// Count digits in the phone number
	digitCount := 0
	for _, c := range phone {
		if c >= '0' && c <= '9' {
			digitCount++
		}
	}

	// Phone should have at least 6 digits
	return digitCount >= 6
}

// phoneDigitsOnly returns only the digits from a phone number
var phoneDigitsRegex = regexp.MustCompile(`[^0-9]`)

func phoneDigitsOnly(phone string) string {
	return phoneDigitsRegex.ReplaceAllString(phone, "")
}
