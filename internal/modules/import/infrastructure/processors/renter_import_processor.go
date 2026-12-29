package processors

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// RenterImportProcessor implements ImportProcessor for renter imports
type RenterImportProcessor struct {
	partyVocabularyAware
	renterService *rentalServices.RenterProfileService
}

func (p *RenterImportProcessor) normalizeRecord(record map[string]string) map[string]string {
	normalized := make(map[string]string, len(record)+8)
	for k, v := range record {
		normalized[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}

	setIfEmpty := func(dst, src string) {
		if strings.TrimSpace(normalized[dst]) != "" {
			return
		}
		if v := strings.TrimSpace(normalized[src]); v != "" {
			normalized[dst] = v
		}
	}

	// Denormalized migration CSV: map renter_* fields into the standard keys.
	setIfEmpty("renter_type", "renter_type")
	setIfEmpty("first_name", "renter_first_name")
	setIfEmpty("last_name", "renter_last_name")
	setIfEmpty("company_name", "renter_company_name")
	setIfEmpty("registration_number", "renter_registration_number")
	setIfEmpty("contact_person_name", "renter_contact_person")
	setIfEmpty("phone", "renter_phone")
	setIfEmpty("email", "renter_email")
	setIfEmpty("secondary_phone", "renter_secondary_phone")
	setIfEmpty("date_of_birth", "renter_date_of_birth")
	setIfEmpty("id_type", "renter_id_type")
	setIfEmpty("id_number", "renter_id_number")

	return normalized
}

// NewRenterImportProcessor creates a new renter import processor
func NewRenterImportProcessor(renterService *rentalServices.RenterProfileService) *RenterImportProcessor {
	return &RenterImportProcessor{
		renterService: renterService,
	}
}

// GetEntityType returns the entity type this processor handles
func (p *RenterImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeRenter
}

// GetTemplate returns the import template for renters
func (p *RenterImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeRenter,
		DisplayName: "Renters",
		Description: "Import renter profiles (individuals or companies) with contact information",
		Fields: []importDomain.TemplateField{
			// Renter type field
			{
				Name:        "renter_type",
				DisplayName: "Renter Type",
				Required:    false,
				DataType:    "string",
				Description: "Renter category: individual (default), individual_enterprise, company, nonprofit, public_body, other_organization, or their labels in the agency's country (country pack).",
				Example:     "individual",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"individual", "individual_enterprise", "company", "nonprofit", "public_body", "other_organization"},
				},
			},
			// Individual renter fields (required for individual type)
			{
				Name:        "first_name",
				DisplayName: "First Name",
				Required:    true,
				DataType:    "string",
				Description: "Renter's first name (required for individual renters)",
				Example:     "Amadou",
			},
			{
				Name:        "last_name",
				DisplayName: "Last Name",
				Required:    true,
				DataType:    "string",
				Description: "Renter's last name (required for individual renters)",
				Example:     "Diallo",
			},
			// Company renter fields (required for company types)
			{
				Name:        "company_name",
				DisplayName: "Company Name",
				Required:    false, // Conditionally required for company types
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
				Description: "Name of person to ask for when calling the company",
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
			// Common required field
			{
				Name:        "phone",
				DisplayName: "Phone Number",
				Required:    true,
				DataType:    "string",
				Description: "Primary phone number (serves as identifier if no email)",
				Example:     "+221771234567",
			},
			// Optional fields
			{
				Name:        "email",
				DisplayName: "Email",
				Required:    false,
				DataType:    "email",
				Description: "Email address (optional - some renters may not have email)",
				Example:     "amadou@example.com",
			},
			{
				Name:        "secondary_phone",
				DisplayName: "Secondary Phone",
				Required:    false,
				DataType:    "string",
				Description: "Alternative phone number",
				Example:     "+221338001234",
			},
			{
				Name:        "date_of_birth",
				DisplayName: "Date of Birth",
				Required:    false,
				DataType:    "date",
				Description: "Date of birth (YYYY-MM-DD format)",
				Example:     "1985-03-15",
			},
			// Identity documents
			{
				Name:        "id_type",
				DisplayName: "ID Type",
				Required:    false,
				DataType:    "string",
				Description: "Type of government ID",
				Example:     "national_id",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"passport", "national_id", "driver_license", "voter_card", "other"},
				},
			},
			{
				Name:        "id_number",
				DisplayName: "ID Number",
				Required:    false,
				DataType:    "string",
				Description: "Government ID number (encrypted at rest)",
				Example:     "SN123456789",
			},
			// Employment information
			{
				Name:        "employer_name",
				DisplayName: "Employer Name",
				Required:    false,
				DataType:    "string",
				Description: "Current employer name",
				Example:     "Sonatel",
			},
			{
				Name:        "job_title",
				DisplayName: "Job Title",
				Required:    false,
				DataType:    "string",
				Description: "Current job title",
				Example:     "Software Engineer",
			},
			{
				Name:        "monthly_income",
				DisplayName: "Monthly Income",
				Required:    false,
				DataType:    "integer",
				Description: "Monthly income in minor currency units (e.g., 500000 = 5000.00 XOF)",
				Example:     "500000",
			},
			{
				Name:        "income_currency",
				DisplayName: "Income Currency",
				Required:    false,
				DataType:    "string",
				Description: "Currency code for income (default: XOF)",
				Example:     "XOF",
			},
			// Emergency contact
			{
				Name:        "emergency_contact_name",
				DisplayName: "Emergency Contact Name",
				Required:    false,
				DataType:    "string",
				Description: "Name of emergency contact person",
				Example:     "Fatou Diallo",
			},
			{
				Name:        "emergency_contact_phone",
				DisplayName: "Emergency Contact Phone",
				Required:    false,
				DataType:    "string",
				Description: "Phone number of emergency contact",
				Example:     "+221771234568",
			},
			{
				Name:        "emergency_contact_relationship",
				DisplayName: "Emergency Contact Relationship",
				Required:    false,
				DataType:    "string",
				Description: "Relationship to emergency contact",
				Example:     "spouse",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"spouse", "parent", "sibling", "child", "friend", "other"},
				},
			},
		},
		SampleData: []map[string]string{
			{
				"renter_type":                    "individual",
				"first_name":                     "Amadou",
				"last_name":                      "Diallo",
				"company_name":                   "",
				"registration_number":            "",
				"contact_person_name":            "",
				"phone":                          "+221771234567",
				"email":                          "amadou@example.com",
				"secondary_phone":                "",
				"date_of_birth":                  "1985-03-15",
				"id_type":                        "national_id",
				"id_number":                      "SN123456789",
				"employer_name":                  "Sonatel",
				"job_title":                      "Software Engineer",
				"monthly_income":                 "500000",
				"income_currency":                "XOF",
				"emergency_contact_name":         "Fatou Diallo",
				"emergency_contact_phone":        "+221771234568",
				"emergency_contact_relationship": "spouse",
			},
			{
				"renter_type":                    "company",
				"first_name":                     "",
				"last_name":                      "",
				"company_name":                   "Senegal Tech Solutions SARL",
				"registration_number":            "SN12345678901234",
				"contact_person_name":            "Fatou Sow",
				"phone":                          "+221338001234",
				"email":                          "info@sentech.sn",
				"secondary_phone":                "",
				"date_of_birth":                  "",
				"id_type":                        "",
				"id_number":                      "",
				"employer_name":                  "",
				"job_title":                      "",
				"monthly_income":                 "",
				"income_currency":                "",
				"emergency_contact_name":         "",
				"emergency_contact_phone":        "",
				"emergency_contact_relationship": "",
			},
			{
				"renter_type":                    "individual",
				"first_name":                     "Moussa",
				"last_name":                      "Ndiaye",
				"company_name":                   "",
				"registration_number":            "",
				"contact_person_name":            "",
				"phone":                          "+221776543210",
				"email":                          "moussa.ndiaye@mail.sn",
				"secondary_phone":                "",
				"date_of_birth":                  "",
				"id_type":                        "",
				"id_number":                      "",
				"employer_name":                  "Bank of Africa",
				"job_title":                      "Manager",
				"monthly_income":                 "800000",
				"income_currency":                "XOF",
				"emergency_contact_name":         "",
				"emergency_contact_phone":        "",
				"emergency_contact_relationship": "",
			},
		},
		SupportedFormats: []string{"csv"},
	}
}

// ValidateRecord validates a renter import record
func (p *RenterImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	record = p.normalizeRecord(record)

	var errors []importDomain.ValidationError

	// Determine renter type (default to individual)
	renterType, _ := importRenterCategory(ctx, record["renter_type"])

	// Validate renter type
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
		if firstName := strings.TrimSpace(record["first_name"]); firstName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "first_name",
				Message: "first_name is required for individual renters",
			})
		}

		if lastName := strings.TrimSpace(record["last_name"]); lastName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "last_name",
				Message: "last_name is required for individual renters",
			})
		}
	}

	// Phone is always required (serves as identifier when email is not available)
	phone := strings.TrimSpace(record["phone"])
	if phone == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "phone",
			Message: "phone is required",
		})
	} else if !isValidRenterPhone(phone) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "phone",
			Value:   phone,
			Message: "invalid phone format (expected international format: +XXXXXXXXXXXX or local 8-10 digits)",
		})
	}

	// Validate email format if provided
	if email := strings.TrimSpace(record["email"]); email != "" {
		if !isValidEmail(email) {
			errors = append(errors, importDomain.ValidationError{
				Column:  "email",
				Value:   email,
				Message: "invalid email format",
			})
		}
	}

	// Validate secondary phone format if provided
	if secondaryPhone := strings.TrimSpace(record["secondary_phone"]); secondaryPhone != "" {
		if !isValidRenterPhone(secondaryPhone) {
			errors = append(errors, importDomain.ValidationError{
				Column:  "secondary_phone",
				Value:   secondaryPhone,
				Message: "invalid phone format",
			})
		}
	}

	// Validate date of birth format if provided
	if dob := strings.TrimSpace(record["date_of_birth"]); dob != "" {
		if _, err := time.Parse("2006-01-02", dob); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "date_of_birth",
				Value:   dob,
				Message: "invalid date format (expected YYYY-MM-DD)",
			})
		}
	}

	// Validate ID type if provided
	if idType := strings.TrimSpace(record["id_type"]); idType != "" {
		validIDTypes := map[string]bool{
			"passport":       true,
			"national_id":    true,
			"driver_license": true,
			"voter_card":     true,
			"other":          true,
		}
		if !validIDTypes[idType] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "id_type",
				Value:   idType,
				Message: fmt.Sprintf("invalid id_type: %s (must be: passport, national_id, driver_license, voter_card, or other)", idType),
			})
		}
	}

	// Validate monthly income if provided
	if incomeStr := strings.TrimSpace(record["monthly_income"]); incomeStr != "" {
		income, err := strconv.ParseInt(incomeStr, 10, 64)
		if err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "monthly_income",
				Value:   incomeStr,
				Message: "monthly_income must be a valid integer",
			})
		} else if income < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "monthly_income",
				Value:   incomeStr,
				Message: "monthly_income must be positive",
			})
		}
	}

	// Validate emergency contact relationship if provided
	if relationship := strings.TrimSpace(record["emergency_contact_relationship"]); relationship != "" {
		validRelationships := map[string]bool{
			"spouse":  true,
			"parent":  true,
			"sibling": true,
			"child":   true,
			"friend":  true,
			"other":   true,
		}
		if !validRelationships[relationship] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "emergency_contact_relationship",
				Value:   relationship,
				Message: fmt.Sprintf("invalid relationship: %s", relationship),
			})
		}
	}

	return errors
}

// ProcessRecord processes a single renter import record
func (p *RenterImportProcessor) ProcessRecord(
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

	// renter_salutation: the renter's title, or the contact person's for a company.
	// A bad value warns and is stored empty; it never rejects the row.
	salutation := importRenterSalutation(record, result)

	// Convert to create request
	createReq, err := p.convertToCreateRequest(ctx, record, userID)
	createReq.LegalForm = importLegalForm(ctx, p.normalizeRecord(record), createReq.RenterType, result, "legal_form", "renter_legal_form")
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorValidation,
				Message: err.Error(),
			},
		}
		return result, nil
	}

	createReq.Salutation = salutation

	// Create the renter using the service
	response, err := p.renterService.CreateRenterProfile(ctx, createReq, tenantID, userID)
	if err != nil {
		// Log the error for debugging
		fmt.Printf("❌ Failed to create renter: phone=%s, email=%s, error=%v\n",
			record["phone"], record["email"], err)

		// Check if it's a duplicate error
		if options.SkipDuplicates && isDuplicateError(err) {
			result.Action = importDomain.ImportActionSkipped
			// A reused renter takes the file's salutation; other fields stay as stored.
			if salutation != "" && !options.DryRun {
				nameKeys := nonEmptyKeys(
					nameKey(record["first_name"], record["last_name"]),
					nameKey(record["company_name"]),
				)
				if id, ok := findExistingRenterID(ctx, p.renterService, tenantID, createReq.Phone, record["email"], nameKeys); ok {
					applyRenterSalutationToExisting(ctx, p.renterService, id, tenantID, userID, salutation)
				}
			}
			identifier := record["email"]
			if identifier == "" {
				identifier = record["phone"]
			}
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorDuplicate,
					Message: fmt.Sprintf("Renter with identifier %s already exists", identifier),
				},
			}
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

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &response.RenterProfile.ID
	mirrorSalutationWarnings(result)

	return result, nil
}

// PreProcess is called before processing starts (optional hook)
func (p *RenterImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	// No pre-processing needed for renters
	return nil
}

// PostProcess is called after processing completes (optional hook)
func (p *RenterImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	// No post-processing needed for renters
	return nil
}

// SupportsOperation checks if an operation is supported
func (p *RenterImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}

// convertToCreateRequest converts a CSV record to a renter create request
func (p *RenterImportProcessor) convertToCreateRequest(ctx context.Context, record map[string]string, createdBy domain.ID) (rentalServices.CreateRenterProfileRequest, error) {
	// Parse date of birth if provided
	var dateOfBirth *time.Time
	if dobStr := strings.TrimSpace(record["date_of_birth"]); dobStr != "" {
		dob, err := time.Parse("2006-01-02", dobStr)
		if err != nil {
			return rentalServices.CreateRenterProfileRequest{}, fmt.Errorf("invalid date_of_birth format: %w", err)
		}
		dateOfBirth = &dob
	}

	// Determine renter type (default to individual)
	renterType, _ := importRenterCategory(ctx, record["renter_type"])

	// Get email, use phone-based placeholder if empty
	email := strings.TrimSpace(record["email"])
	phone := normalizePhone(strings.TrimSpace(record["phone"]))
	if email == "" {
		email = fmt.Sprintf("%s@imported.local", normalizePhoneForEmail(phone))
	}

	// UserID is nil for bulk-imported renters
	// They don't have user accounts yet - user accounts are linked later via invitation flow
	// When they accept an invitation, their renter profile is linked to their new user account
	req := rentalServices.CreateRenterProfileRequest{
		UserID:         nil, // No user account for imported renters - linked later via invitation
		RenterType:     renterType,
		Email:          email,
		Phone:          phone,
		SecondaryPhone: strings.TrimSpace(record["secondary_phone"]),
		DateOfBirth:    dateOfBirth,
	}

	// Set type-specific fields
	if isOrganizationCategory(renterType) {
		// Company fields
		req.CompanyName = strings.TrimSpace(record["company_name"])
		req.RegistrationNumber = strings.TrimSpace(record["registration_number"])
		req.ContactPersonName = strings.TrimSpace(record["contact_person_name"])
	} else {
		// Individual fields
		req.FirstName = strings.TrimSpace(record["first_name"])
		req.LastName = strings.TrimSpace(record["last_name"])
	}

	return req, nil
}

// Helper functions

// isValidRenterPhone validates international phone numbers
func isValidRenterPhone(phone string) bool {
	// Remove spaces and dashes
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")

	// Count only digits (excluding +)
	digitsOnly := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)

	// Accept 8-15 digits for both "+" and non-"+" forms.
	// This matches common local (8-9 digits) and international (countrycode+subscriber) representations.
	return len(digitsOnly) >= 8 && len(digitsOnly) <= 15
}

// normalizePhone normalizes phone number to standard format
func normalizePhone(phone string) string {
	// Remove spaces and dashes
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")

	if phone == "" {
		return ""
	}

	// Keep only digits, preserve whether it had a leading plus.
	hasPlus := strings.HasPrefix(phone, "+")
	digitsOnly := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)

	if hasPlus {
		return "+" + digitsOnly
	}

	// Senegal common local format: 9-digit numbers (e.g., 77xxxxxxx, 33xxxxxxx)
	if len(digitsOnly) == 9 {
		return "+221" + digitsOnly
	}

	// If it starts with a country code without +, add +
	// Common country codes: 221 (Senegal), 225 (Côte d'Ivoire), 223 (Mali), etc.
	if len(digitsOnly) >= 11 && (strings.HasPrefix(digitsOnly, "221") || strings.HasPrefix(digitsOnly, "225") ||
		strings.HasPrefix(digitsOnly, "223") || strings.HasPrefix(digitsOnly, "226") || strings.HasPrefix(digitsOnly, "227") ||
		strings.HasPrefix(digitsOnly, "228") || strings.HasPrefix(digitsOnly, "229") || strings.HasPrefix(digitsOnly, "220")) {
		return "+" + digitsOnly
	}

	// Return digits as-is for other local formats
	return digitsOnly
}

// normalizePhoneForEmail creates an email-safe string from phone
func normalizePhoneForEmail(phone string) string {
	// Remove all non-alphanumeric characters
	result := strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return r
		}
		return -1
	}, phone)
	return result
}

// isDuplicateError checks if an error indicates a duplicate entry
func isDuplicateError(err error) bool {
	errStr := err.Error()
	return strings.Contains(errStr, "already exists") ||
		strings.Contains(errStr, "duplicate") ||
		strings.Contains(errStr, "already in use")
}
