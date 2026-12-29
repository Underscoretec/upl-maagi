package processors

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	propertyServices "maagi/internal/modules/property/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// LeaseOnboardingImportProcessor implements ImportProcessor for importing
// leases with renter information in a single CSV file.
// This creates both the renter and lease in one operation.
type LeaseOnboardingImportProcessor struct {
	partyVocabularyAware
	leaseService    *rentalServices.LeaseService
	renterService   *rentalServices.RenterProfileService
	propertyService *propertyServices.PropertyService
	unitService     *propertyServices.UnitService
}

// NewLeaseOnboardingImportProcessor creates a new lease onboarding processor
func NewLeaseOnboardingImportProcessor(
	leaseService *rentalServices.LeaseService,
	renterService *rentalServices.RenterProfileService,
	propertyService *propertyServices.PropertyService,
	unitService *propertyServices.UnitService,
) *LeaseOnboardingImportProcessor {
	return &LeaseOnboardingImportProcessor{
		leaseService:    leaseService,
		renterService:   renterService,
		propertyService: propertyService,
		unitService:     unitService,
	}
}

// GetEntityType returns the entity type this processor handles
func (p *LeaseOnboardingImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeLeaseOnboarding
}

// GetTemplate returns the import template for lease onboarding
func (p *LeaseOnboardingImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	tmpl := &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeLeaseOnboarding,
		DisplayName: "Leases with Renters",
		Description: "Import leases with renter information in a single file. Creates or finds renters and creates leases in one operation.",
		Fields: []importDomain.TemplateField{
			// Property identification
			{
				Name:        "property_id",
				DisplayName: "Property ID",
				Required:    false,
				DataType:    "uuid",
				Description: "ID of the property (provide either property_id or property_code)",
				Example:     "550e8400-e29b-41d4-a716-446655440000",
			},
			{
				Name:        "property_code",
				DisplayName: "Property Code",
				Required:    false,
				DataType:    "string",
				Description: "Human-readable property code for lookup",
				Example:     "ABC12-XY345-K",
			},
			{
				Name:        "unit_number",
				DisplayName: "Unit Number",
				Required:    false,
				DataType:    "string",
				Description: "Unit number for multi-unit properties (e.g., A101, G-A)",
				Example:     "A101",
			},
			// Renter information
			{
				Name:        "renter_type",
				DisplayName: "Renter Type",
				Required:    false,
				DataType:    "string",
				Description: "Renter category: individual (default), individual_enterprise, company, nonprofit, public_body, other_organization, or their labels in the agency's country (country pack).",
				Example:     "individual",
			},
			{
				Name:        "renter_first_name",
				DisplayName: "Renter First Name",
				Required:    false,
				DataType:    "string",
				Description: "First name of the renter (required for individual type)",
				Example:     "Amadou",
			},
			{
				Name:        "renter_last_name",
				DisplayName: "Renter Last Name",
				Required:    false,
				DataType:    "string",
				Description: "Last name of the renter (required for individual type)",
				Example:     "Diallo",
			},
			{
				Name:        "company_name",
				DisplayName: "Company Name",
				Required:    false,
				DataType:    "string",
				Description: "Legal or trading name (required for organisation categories)",
				Example:     "Senegal Tech Solutions SARL",
			},
			{
				Name:        "legal_form",
				DisplayName: "Legal Form",
				Required:    false,
				DataType:    "string",
				Description: "Legal form of an organisation renter: a code of the country's legal forms (sarl, sas, gie, sci, other...) or its label (SARL, S.C.I, Entreprise individuelle); ignored for a person, an unknown value is left empty with a warning",
				Example:     "SARL",
			},
			{
				Name:        "registration_number",
				DisplayName: "Registration Number",
				Required:    false,
				DataType:    "string",
				Description: "Company registration number (NINEA in Senegal)",
				Example:     "SN12345678901234",
			},
			{
				Name:        "contact_person_name",
				DisplayName: "Contact Person Name",
				Required:    false,
				DataType:    "string",
				Description: "Name of person to contact at the company",
				Example:     "Fatou Sow",
			},
			{
				Name:        "renter_salutation",
				DisplayName: "Renter Title",
				Required:    false,
				DataType:    "string",
				Description: "Title of the renter when a person, or of the contact person when the renter is a company: M., Mme, Mlle, Dr, Me or Pr (Mr, Mrs, Miss also accepted). An unknown value is left empty with a warning.",
				Example:     "M.",
			},
			{
				Name:        "renter_email",
				DisplayName: "Renter Email",
				Required:    false,
				DataType:    "email",
				Description: "Email address of the renter",
				Example:     "amadou.diallo@example.com",
			},
			{
				Name:        "renter_phone",
				DisplayName: "Renter Phone",
				Required:    true,
				DataType:    "string",
				Description: "Phone number of the renter",
				Example:     "+221771234567",
			},
			// Lease terms
			{
				Name:        "monthly_rent",
				DisplayName: "Monthly Rent",
				Required:    true,
				DataType:    "number",
				Description: "Monthly rent amount in minor units (e.g., 50000000 = 500,000 XOF)",
				Example:     "50000000",
			},
			{
				Name:        "security_deposit",
				DisplayName: "Security Deposit",
				Required:    false,
				DataType:    "number",
				Description: "Security deposit amount in minor units (e.g., 100000000 = 1,000,000 XOF)",
				Example:     "100000000",
			},
			{
				Name:        "currency",
				DisplayName: "Currency",
				Required:    false,
				DataType:    "string",
				Description: "Currency code (defaults to XOF)",
				Example:     "XOF",
			},
			{
				Name:        "start_date",
				DisplayName: "Start Date",
				Required:    true,
				DataType:    "date",
				Description: "Lease start date (YYYY-MM-DD)",
				Example:     "2024-01-01",
			},
			{
				Name:        "end_date",
				DisplayName: "End Date",
				Required:    true,
				DataType:    "date",
				Description: "Lease end date (YYYY-MM-DD)",
				Example:     "2024-12-31",
			},
			{
				Name:        "withholds_tax",
				DisplayName: "Renter Withholds Tax",
				Required:    false,
				DataType:    "boolean",
				Description: "true when the renter keeps the owner's tax instalment out of the rent and pays the tax authority itself (false otherwise; yes/no is read too). Only renters the country allows (not individuals); otherwise the lease is created without it, with a warning.",
				Example:     "false",
			},
			{
				Name:        "withholding_from",
				DisplayName: "Withholding From",
				Required:    false,
				DataType:    "date",
				Description: "First day the renter withholds (YYYY-MM-DD). Defaults to the lease start date.",
				Example:     "2026-01-01",
			},
			{
				Name:        "payment_day",
				DisplayName: "Payment Day",
				Required:    false,
				DataType:    "number",
				Description: "Day of month rent is due (1-28, defaults to 1)",
				Example:     "1",
			},
			{
				Name:        "one_time_fees",
				DisplayName: "One-Time Fees",
				Required:    false,
				DataType:    "string",
				Description: "One-time fees in format: name:amount:refundable;... Amount in minor units (5000000 = 50,000 XOF)",
				Example:     "Application Fee:5000000:false;Key Deposit:2000000:true",
			},
			{
				Name:        "recurring_fees",
				DisplayName: "Recurring Fees",
				Required:    false,
				DataType:    "string",
				Description: "Recurring fees in format: name:amount:frequency;... Amount in minor units (2500000 = 25,000 XOF). Frequency: monthly/quarterly/annually",
				Example:     "Maintenance:2500000:monthly;Garbage:1000000:monthly",
			},
		},
		SampleData: []map[string]string{
			// Example 1: Individual renter with fees (500,000 XOF/month rent)
			{
				"property_code":        "ABC12-XY345-K",
				"unit_number":          "A101",
				"renter_type":          "individual",
				"renter_first_name":    "Amadou",
				"renter_last_name":     "Diallo",
				"company_name":         "",
				"registration_number":  "",
				"contact_person_name":  "",
				"renter_email":         "amadou.diallo@example.com",
				"renter_phone":         "+221771234567",
				"monthly_rent":         "50000000",
				"security_deposit":     "100000000",
				"currency":             "XOF",
				"start_date":           "2024-01-01",
				"end_date":             "2024-12-31",
				"payment_day":          "1",
				"one_time_fees":        "Application Fee:5000000:false;Key Deposit:2000000:true",
				"recurring_fees":       "Maintenance:2500000:monthly",
			},
			// Example 2: Individual renter (implicit type, no fees) (350,000 XOF/month rent)
			{
				"property_code":        "DEF45-AB678-L",
				"unit_number":          "",
				"renter_type":          "",
				"renter_first_name":    "Fatou",
				"renter_last_name":     "Sow",
				"company_name":         "",
				"registration_number":  "",
				"contact_person_name":  "",
				"renter_email":         "fatou.sow@example.com",
				"renter_phone":         "+221769876543",
				"monthly_rent":         "35000000",
				"security_deposit":     "70000000",
				"currency":             "XOF",
				"start_date":           "2024-02-01",
				"end_date":             "2025-01-31",
				"payment_day":          "5",
				"one_time_fees":        "",
				"recurring_fees":       "",
			},
			// Example 3: Company renter with fees (800,000 XOF/month rent)
			{
				"property_code":        "GHI23-CD456-N",
				"unit_number":          "B201",
				"renter_type":          "company",
				"renter_first_name":    "",
				"renter_last_name":     "",
				"company_name":         "Senegal Tech Solutions SARL",
				"registration_number":  "SN12345678901234",
				"contact_person_name":  "Moussa Diop",
				"renter_email":         "info@sentech.sn",
				"renter_phone":         "+221338001234",
				"monthly_rent":         "80000000",
				"security_deposit":     "160000000",
				"currency":             "XOF",
				"start_date":           "2024-04-01",
				"end_date":             "2026-03-31",
				"payment_day":          "5",
				"one_time_fees":        "Legal Fee:10000000:false",
				"recurring_fees":       "Maintenance:5000000:monthly;Security:3000000:monthly",
			},
			// Example 4: Association (nonprofit) renter (450,000 XOF/month rent)
			{
				"property_code":        "JKL89-EF012-P",
				"unit_number":          "",
				"renter_type":          "nonprofit",
				"renter_first_name":    "",
				"renter_last_name":     "",
				"company_name":         "Association des Jeunes de Dakar",
				"registration_number":  "ASC-2024-001",
				"contact_person_name":  "Ibrahima Fall",
				"renter_email":         "contact@ajd.sn",
				"renter_phone":         "+221776001234",
				"monthly_rent":         "45000000",
				"security_deposit":     "90000000",
				"currency":             "XOF",
				"start_date":           "2024-06-01",
				"end_date":             "2025-05-31",
				"payment_day":          "1",
				"one_time_fees":        "",
				"recurring_fees":       "Maintenance:2000000:monthly",
			},
		},
		SupportedFormats: []string{"csv"},
	}
	// Phase 2: append shared cadence + first-payment columns.
	tmpl.Fields = append(tmpl.Fields, CadenceTemplateFields()...)
	return tmpl
}

// ValidateRecord validates a single lease onboarding record
func (p *LeaseOnboardingImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// Validate always-required fields
	alwaysRequiredFields := []string{"renter_phone", "monthly_rent", "start_date", "end_date"}
	for _, field := range alwaysRequiredFields {
		if strings.TrimSpace(record[field]) == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  field,
				Message: fmt.Sprintf("%s is required", field),
			})
		}
	}

	// Determine renter type (default to individual)
	renterType, _ := importRenterCategory(ctx, record["renter_type"])

	// Validate renter type value
	var renterTypeOK bool
	renterType, renterTypeOK = importRenterCategory(ctx, renterType)
	if !renterTypeOK {
		errors = append(errors, importDomain.ValidationError{
			Column:  "renter_type",
			Value:   renterType,
			Message: invalidRenterTypeMessage,
		})
	}

	// Validate type-specific required fields
	isCompanyType := isOrganizationCategory(renterType)
	if isCompanyType {
		// Company types require company_name
		if companyName := strings.TrimSpace(record["company_name"]); companyName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "company_name",
				Message: fmt.Sprintf("company_name is required for %s renters", renterType),
			})
		}
	} else {
		// Individual renters require first_name and last_name
		if firstName := strings.TrimSpace(record["renter_first_name"]); firstName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "renter_first_name",
				Message: "renter_first_name is required for individual renters",
			})
		}
		if lastName := strings.TrimSpace(record["renter_last_name"]); lastName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "renter_last_name",
				Message: "renter_last_name is required for individual renters",
			})
		}
	}

	// Must have property_id or property_code
	propertyID := strings.TrimSpace(record["property_id"])
	propertyCode := strings.TrimSpace(record["property_code"])
	if propertyID == "" && propertyCode == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "property_id/property_code",
			Message: "Either property_id or property_code is required",
		})
	}

	// Validate property_id format if provided
	if propertyID != "" {
		if _, err := domain.ParseID(propertyID); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "property_id",
				Value:   propertyID,
				Message: "invalid UUID format",
			})
		}
	}

	// Validate dates
	startDate := strings.TrimSpace(record["start_date"])
	endDate := strings.TrimSpace(record["end_date"])
	if startDate != "" {
		if _, err := time.Parse("2006-01-02", startDate); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "start_date",
				Value:   startDate,
				Message: "invalid date format, expected YYYY-MM-DD",
			})
		}
	}
	if endDate != "" {
		if _, err := time.Parse("2006-01-02", endDate); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "end_date",
				Value:   endDate,
				Message: "invalid date format, expected YYYY-MM-DD",
			})
		}
	}

	// Validate monthly_rent is a number
	rent := strings.TrimSpace(record["monthly_rent"])
	if rent != "" {
		if _, err := strconv.ParseInt(rent, 10, 64); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "monthly_rent",
				Value:   rent,
				Message: "must be a valid number",
			})
		}
	}

	// Validate one-time fees format if provided
	if oneTimeFees := strings.TrimSpace(record["one_time_fees"]); oneTimeFees != "" {
		if _, err := ParseOneTimeFees(oneTimeFees, "XOF"); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "one_time_fees",
				Value:   oneTimeFees,
				Message: fmt.Sprintf("invalid one_time_fees format: %s", err.Error()),
			})
		}
	}

	// Validate recurring fees format if provided (support both column name variants)
	recurringFeesVal := strings.TrimSpace(record["recurring_fees"])
	if recurringFeesVal == "" {
		recurringFeesVal = strings.TrimSpace(record["lease_recurring_fees"])
	}
	if recurringFeesVal != "" {
		if _, err := ParseRecurringFees(recurringFeesVal, "XOF"); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "recurring_fees",
				Value:   recurringFeesVal,
				Message: fmt.Sprintf("invalid recurring_fees format: %s", err.Error()),
			})
		}
	}

	// Phase 2: cadence + first-payment column validation (shared helper).
	errors = append(errors, ValidateCadenceFields(0, record)...)

	return errors
}

// ProcessRecord processes a single lease onboarding record
func (p *LeaseOnboardingImportProcessor) ProcessRecord(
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
	result := &importDomain.ProcessResult{
		Success:  false,
		Action:   importDomain.ImportActionFailed,
		Metadata: make(map[string]interface{}),
	}

	// DEBUG: Log the record being processed
	propertyCode := record["property_code"]
	fmt.Printf("[LeaseOnboarding] Processing record: property_code=%s, renter_phone=%s\n", propertyCode, record["renter_phone"])

	// Validate record first
	validationErrors := p.ValidateRecord(ctx, record)
	if len(validationErrors) > 0 {
		fmt.Printf("[LeaseOnboarding] Validation failed for %s: %+v\n", propertyCode, validationErrors)
		result.ValidationErrors = validationErrors
		return result, nil
	}

	if options.ValidateOnly {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	// 1. Resolve property (using same logic as LeaseImportProcessor)
	propertyResolution, err := p.resolvePropertyID(ctx, record, tenantID, userID)
	if err != nil {
		fmt.Printf("[LeaseOnboarding] Property resolution failed for %s: %v\n", propertyCode, err)
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorNotFound, Message: fmt.Sprintf("property resolution failed: %v", err)},
		}
		return result, nil
	}
	fmt.Printf("[LeaseOnboarding] Property resolved: %s -> %s\n", propertyCode, propertyResolution.PropertyID.String())

	// 2. Find or create renter
	renter, created, err := p.findOrCreateRenter(ctx, record, tenantID, userID, result)
	if err != nil {
		fmt.Printf("[LeaseOnboarding] Renter creation failed for %s: %v\n", propertyCode, err)
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("failed to create/find renter: %v", err)},
		}
		return result, nil
	}
	fmt.Printf("[LeaseOnboarding] Renter %s: %s\n", map[bool]string{true: "created", false: "found"}[created], renter.ID.String())

	renterAction := "found"
	if created {
		renterAction = "created"
	}
	result.Metadata["renter_action"] = renterAction
	result.Metadata["renter_id"] = renter.ID.String()

	// 3. Create lease
	leaseReq := p.buildLeaseRequest(record, propertyResolution, renter.ID)
	fmt.Printf("[LeaseOnboarding] Creating lease for property %s, renter %s\n", propertyResolution.PropertyID.String(), renter.ID.String())

	withholding, wErr := importedRentWithholding(record, leaseReq.StartDate)
	if wErr != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorValidation, Message: wErr.Error()},
		}
		return result, nil
	}
	leaseReq.RentWithholding = withholding

	leaseResponse, withholdingWarning, err := createLeaseWithWithholding(ctx, p.leaseService, leaseReq, tenantID, userID)
	if withholdingWarning != "" {
		result.Metadata[warningRentWithholding] = withholdingWarning
	}
	if err != nil {
		fmt.Printf("[LeaseOnboarding] Lease creation failed for %s: %v\n", propertyCode, err)
		// Check for duplicate
		if options.SkipDuplicates && (strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "already leased")) {
			result.Action = importDomain.ImportActionSkipped
			result.ProcessingErrors = []importDomain.ProcessingError{
				{Code: importDomain.ProcessingErrorDuplicate, Message: err.Error()},
			}
			return result, nil
		}
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("failed to create lease: %v", err)},
		}
		return result, nil
	}

	fmt.Printf("[LeaseOnboarding] SUCCESS: Lease created %s for property %s\n", leaseResponse.Lease.ID.String(), propertyCode)
	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &leaseResponse.Lease.ID
	result.Metadata["lease_id"] = leaseResponse.Lease.ID.String()

	return result, nil
}

// PropertyResolution contains the resolved property ID, owner ID, and optional unit ID
type LeaseOnboardingPropertyResolution struct {
	PropertyID domain.ID
	OwnerID    domain.ID
	UnitID     *domain.ID
}

// resolvePropertyID resolves a property ID, owner ID, and optional unit ID
func (p *LeaseOnboardingImportProcessor) resolvePropertyID(ctx context.Context, record map[string]string, tenantID, userID domain.ID) (*LeaseOnboardingPropertyResolution, error) {
	var resolution *LeaseOnboardingPropertyResolution

	// 1. Try property_id first (direct ID)
	if propertyIDStr := strings.TrimSpace(record["property_id"]); propertyIDStr != "" {
		propertyID, err := domain.ParseID(propertyIDStr)
		if err == nil && p.propertyService != nil {
			property, err := p.propertyService.GetProperty(ctx, propertyID, userID, tenantID)
			if err == nil && property != nil && property.Property != nil {
				resolution = &LeaseOnboardingPropertyResolution{
					PropertyID: property.Property.ID,
					OwnerID:    property.Property.OwnerID,
				}
			}
		}
		if resolution == nil {
			resolution = &LeaseOnboardingPropertyResolution{PropertyID: propertyID}
		}
	}

	// 2. Try property_code lookup if we don't have a resolution yet
	if resolution == nil {
		if propertyCode := strings.TrimSpace(record["property_code"]); propertyCode != "" {
			if p.propertyService == nil {
				return nil, fmt.Errorf("property_code provided but property service not configured for lookup")
			}

			property, err := p.propertyService.FindPropertyByCode(ctx, propertyCode)
			if err != nil {
				return nil, fmt.Errorf("property not found with code: %s", propertyCode)
			}
			if property == nil || property.Property == nil {
				return nil, fmt.Errorf("property not found with code: %s", propertyCode)
			}
			resolution = &LeaseOnboardingPropertyResolution{
				PropertyID: property.Property.ID,
				OwnerID:    property.Property.OwnerID,
			}
		}
	}

	if resolution == nil {
		return nil, fmt.Errorf("could not resolve property: provide property_id or property_code")
	}

	// 3. Resolve unit if unit_number is provided
	if unitNumber := strings.TrimSpace(record["unit_number"]); unitNumber != "" {
		if p.unitService == nil {
			return nil, fmt.Errorf("unit_number provided but unit service not configured for lookup")
		}

		unit, err := p.unitService.GetUnitByPropertyAndNumber(ctx, resolution.PropertyID, unitNumber, tenantID)
		if err != nil || unit == nil || unit.Unit == nil {
			// Unit not found - try to auto-create if property is multi-unit
			if p.propertyService != nil {
				property, propErr := p.propertyService.GetProperty(ctx, resolution.PropertyID, userID, tenantID)
				if propErr == nil && property != nil && property.Property != nil && property.Property.IsMultiUnit {
					// Auto-create unit for multi-unit property with default type "apartment"
					createReq := propertyServices.CreateUnitRequest{
						UnitNumber: unitNumber,
						UnitType:   propertyDomain.UnitTypeApartment,
					}
					createdUnit, createErr := p.unitService.CreateUnit(ctx, resolution.PropertyID, createReq, userID, tenantID)
					if createErr != nil {
						// If creation failed due to duplicate (race condition), try to fetch again
						if strings.Contains(createErr.Error(), "already exists") {
							unit, err = p.unitService.GetUnitByPropertyAndNumber(ctx, resolution.PropertyID, unitNumber, tenantID)
							if err == nil && unit != nil && unit.Unit != nil {
								resolution.UnitID = &unit.Unit.ID
								return resolution, nil
							}
						}
						return nil, fmt.Errorf("failed to auto-create unit %s for multi-unit property: %v", unitNumber, createErr)
					}
					resolution.UnitID = &createdUnit.Unit.ID
					return resolution, nil
				}
			}
			return nil, fmt.Errorf("unit not found: %s for property %s (note: auto-creation only available for multi-unit properties)", unitNumber, resolution.PropertyID.String())
		}
		resolution.UnitID = &unit.Unit.ID
	}

	return resolution, nil
}

// findOrCreateRenter finds an existing renter or creates a new one
func (p *LeaseOnboardingImportProcessor) findOrCreateRenter(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	result *importDomain.ProcessResult,
) (*rentalDomain.RenterProfile, bool, error) {
	email := strings.TrimSpace(record["renter_email"])
	phone := strings.TrimSpace(record["renter_phone"])
	// renter_salutation: a bad value warns and is dropped; a renter that already
	// exists takes the file's salutation.
	salutation := importRenterSalutation(record, result)

	// Try to find by email first
	if email != "" {
		renter, err := p.lookupRenterByEmail(ctx, email, tenantID)
		if err == nil && renter != nil {
			applyRenterSalutationToExisting(ctx, p.renterService, renter.ID, tenantID, userID, salutation)
			return renter, false, nil
		}
	}

	// Try to find by phone
	if phone != "" {
		renter, err := p.lookupRenterByPhone(ctx, phone, tenantID)
		if err == nil && renter != nil {
			applyRenterSalutationToExisting(ctx, p.renterService, renter.ID, tenantID, userID, salutation)
			return renter, false, nil
		}
	}

	// Determine renter type (default to individual)
	renterType, _ := importRenterCategory(ctx, record["renter_type"])

	// Build create request based on renter type
	createReq := rentalServices.CreateRenterProfileRequest{
		RenterType: renterType,
		Email:      email,
		Phone:      phone,
		Salutation: salutation,
	}

	// Set type-specific fields
	isCompanyType := isOrganizationCategory(renterType)
	if isCompanyType {
		// Company fields
		createReq.CompanyName = strings.TrimSpace(record["company_name"])
		createReq.RegistrationNumber = strings.TrimSpace(record["registration_number"])
		createReq.ContactPersonName = strings.TrimSpace(record["contact_person_name"])
		createReq.LegalForm = importLegalForm(ctx, record, renterType, result, "legal_form", "renter_legal_form")
	} else {
		// Individual fields
		createReq.FirstName = strings.TrimSpace(record["renter_first_name"])
		createReq.LastName = strings.TrimSpace(record["renter_last_name"])
	}

	response, err := p.renterService.CreateRenterProfile(ctx, createReq, tenantID, userID)
	if err != nil {
		return nil, false, err
	}

	return response.RenterProfile, true, nil
}

// lookupRenterByEmail looks up a renter by email address
func (p *LeaseOnboardingImportProcessor) lookupRenterByEmail(ctx context.Context, email string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	criteria := rentalDomain.RenterSearchCriteria{
		TenantID: tenantID,
		Email:    &email,
	}

	response, err := p.renterService.SearchRenterProfiles(ctx, criteria)
	if err != nil {
		return nil, err
	}

	if response == nil || len(response.RenterProfiles) == 0 {
		return nil, fmt.Errorf("renter not found with email: %s", email)
	}

	return response.RenterProfiles[0], nil
}

// lookupRenterByPhone looks up a renter by phone number
func (p *LeaseOnboardingImportProcessor) lookupRenterByPhone(ctx context.Context, phone string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	criteria := rentalDomain.RenterSearchCriteria{
		TenantID: tenantID,
		Phone:    &phone,
	}

	response, err := p.renterService.SearchRenterProfiles(ctx, criteria)
	if err != nil {
		return nil, err
	}

	if response == nil || len(response.RenterProfiles) == 0 {
		return nil, fmt.Errorf("renter not found with phone: %s", phone)
	}

	return response.RenterProfiles[0], nil
}

// buildLeaseRequest creates a lease request from record data
func (p *LeaseOnboardingImportProcessor) buildLeaseRequest(
	record map[string]string,
	propertyResolution *LeaseOnboardingPropertyResolution,
	renterID domain.ID,
) rentalServices.CreateLeaseRequest {
	// Parse rent amount
	rent, _ := strconv.ParseInt(strings.TrimSpace(record["monthly_rent"]), 10, 64)

	// Parse security deposit
	var deposit int64 = 0
	if depositStr := strings.TrimSpace(record["security_deposit"]); depositStr != "" {
		deposit, _ = strconv.ParseInt(depositStr, 10, 64)
	}

	// Parse payment day
	paymentDay := 1
	if dayStr := strings.TrimSpace(record["payment_day"]); dayStr != "" {
		if day, err := strconv.Atoi(dayStr); err == nil && day >= 1 && day <= 28 {
			paymentDay = day
		}
	}

	// Parse dates
	startDate, _ := time.Parse("2006-01-02", strings.TrimSpace(record["start_date"]))
	endDate, _ := time.Parse("2006-01-02", strings.TrimSpace(record["end_date"]))

	// Parse currency
	currency := strings.TrimSpace(record["currency"])
	if currency == "" {
		currency = "XOF"
	}

	req := rentalServices.CreateLeaseRequest{
		PropertyID: &propertyResolution.PropertyID,
		UnitID:     propertyResolution.UnitID,
		RenterID:   &renterID,
		// Note: LandlordID is derived from property owner, not stored on lease
		MonthlyRent: domain.Money{
			Amount:   rent,
			Currency: currency,
		},
		SecurityDeposit: domain.Money{
			Amount:   deposit,
			Currency: currency,
		},
		StartDate: startDate,
		EndDate:   endDate,
		LeaseTerms: &rentalDomain.LeaseTerms{
			PaymentDay:        paymentDay,
			GracePeriodDays:   5,
			LateFeePercentage: 5,
			MaxOccupants:      1, // Default to 1 occupant for imports
		},
		// Imported leases bypass the activation gate's signed_at +
		// first-payment checks (legacy data). See F5.
		ImportGrandfathered: true,
	}

	// Parse and set fees
	var rentalConditions rentalDomain.RentalConditions
	var fees rentalDomain.RentalFees

	// Parse one-time fees (support both "one_time_fees" and "lease_one_time_fees" column names)
	oneTimeFeeRaw := strings.TrimSpace(record["one_time_fees"])
	if oneTimeFeeRaw == "" {
		oneTimeFeeRaw = strings.TrimSpace(record["lease_one_time_fees"])
	}
	if oneTimeFeeStr := oneTimeFeeRaw; oneTimeFeeStr != "" {
		oneTimeFees, err := ParseOneTimeFees(oneTimeFeeStr, currency)
		if err == nil {
			fees.OneTimeFees = oneTimeFees
		}
	}

	// Parse recurring fees (support both "recurring_fees" and "lease_recurring_fees" column names)
	recurringFeeRaw := strings.TrimSpace(record["recurring_fees"])
	if recurringFeeRaw == "" {
		recurringFeeRaw = strings.TrimSpace(record["lease_recurring_fees"])
	}
	if recurringFeeStr := recurringFeeRaw; recurringFeeStr != "" {
		recurringFees, err := ParseRecurringFees(recurringFeeStr, currency)
		if err == nil {
			fees.RecurringFees = recurringFees
		}
	}

	// Only set RentalConditions if we have fees
	if len(fees.OneTimeFees) > 0 || len(fees.RecurringFees) > 0 {
		rentalConditions.Fees = fees
		req.RentalConditions = &rentalConditions
	}

	// Phase 2: sparse cadence + first-payment override from the CSV record.
	// Returns nil if no cadence columns were populated, leaving the request's
	// Settings nil so the resolver inherits tenant defaults at creation time.
	req.Settings = ParseCadenceOverride(record)

	return req
}

// PreProcess is called before processing starts
func (p *LeaseOnboardingImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	return nil
}

// PostProcess is called after processing completes
func (p *LeaseOnboardingImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	return nil
}

// SupportsOperation checks if an operation is supported
func (p *LeaseOnboardingImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}
