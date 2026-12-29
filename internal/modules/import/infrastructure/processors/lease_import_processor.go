package processors

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	propertyServices "maagi/internal/modules/property/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// LeaseImportProcessor implements ImportProcessor for lease imports
type LeaseImportProcessor struct {
	partyVocabularyAware
	leaseService    *rentalServices.LeaseService
	renterService   *rentalServices.RenterProfileService
	propertyService *propertyServices.PropertyService
	unitService     *propertyServices.UnitService // For multi-unit property support
}

// NewLeaseImportProcessor creates a new lease import processor
func NewLeaseImportProcessor(leaseService *rentalServices.LeaseService) *LeaseImportProcessor {
	return &LeaseImportProcessor{
		leaseService: leaseService,
	}
}

// NewLeaseImportProcessorWithRenterLookup creates a lease import processor with renter lookup support
func NewLeaseImportProcessorWithRenterLookup(leaseService *rentalServices.LeaseService, renterService *rentalServices.RenterProfileService) *LeaseImportProcessor {
	return &LeaseImportProcessor{
		leaseService:  leaseService,
		renterService: renterService,
	}
}

// NewLeaseImportProcessorFull creates a fully configured lease import processor
func NewLeaseImportProcessorFull(leaseService *rentalServices.LeaseService, renterService *rentalServices.RenterProfileService, propertyService *propertyServices.PropertyService) *LeaseImportProcessor {
	return &LeaseImportProcessor{
		leaseService:    leaseService,
		renterService:   renterService,
		propertyService: propertyService,
	}
}

// NewLeaseImportProcessorWithUnits creates a fully configured lease import processor with unit support
func NewLeaseImportProcessorWithUnits(
	leaseService *rentalServices.LeaseService,
	renterService *rentalServices.RenterProfileService,
	propertyService *propertyServices.PropertyService,
	unitService *propertyServices.UnitService,
) *LeaseImportProcessor {
	return &LeaseImportProcessor{
		leaseService:    leaseService,
		renterService:   renterService,
		propertyService: propertyService,
		unitService:     unitService,
	}
}

// GetEntityType returns the entity type this processor handles
func (p *LeaseImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeLease
}

// GetTemplate returns the import template for leases
func (p *LeaseImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	tmpl := &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeLease,
		DisplayName: "Leases",
		Description: "Import lease agreements with rental terms and fees",
		Fields: []importDomain.TemplateField{
			{
				Name:        "property_id",
				DisplayName: "Property ID",
				Required:    false,
				DataType:    "uuid",
				Description: "ID of the property being leased (provide either property_id or property_code)",
				Example:     "550e8400-e29b-41d4-a716-446655440000",
			},
			{
				Name:        "property_code",
				DisplayName: "Property Code",
				Required:    false,
				DataType:    "string",
				Description: "Human-readable property code for lookup (alternative to property_id)",
				Example:     "ABC12-XY345-K",
			},
			{
				Name:        "unit_number",
				DisplayName: "Unit Number",
				Required:    false,
				DataType:    "string",
				Description: "Unit number for multi-unit properties (e.g., A101, G-A). Used with property_id or property_code to identify specific unit.",
				Example:     "A101",
			},
			{
				Name:        "renter_id",
				DisplayName: "Renter ID",
				Required:    false,
				DataType:    "uuid",
				Description: "ID of the renter (provide renter_id, renter_email, or renter_phone)",
				Example:     "550e8400-e29b-41d4-a716-446655440001",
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
				Description: "Email of the renter for lookup (alternative to renter_id)",
				Example:     "amadou@example.com",
			},
			{
				Name:        "renter_phone",
				DisplayName: "Renter Phone",
				Required:    false,
				DataType:    "string",
				Description: "Phone of the renter for lookup or creation (required if creating new renter)",
				Example:     "+221771234567",
			},
			// Renter creation fields - used when renter doesn't exist and needs to be created
			{
				Name:        "renter_type",
				DisplayName: "Renter Type",
				Required:    false,
				DataType:    "string",
				Description: "Renter category: individual (default), individual_enterprise, company, nonprofit, public_body, other_organization, or their labels in the agency's country (country pack). Required when creating a new renter.",
				Example:     "individual",
			},
			{
				Name:        "renter_first_name",
				DisplayName: "Renter First Name",
				Required:    false,
				DataType:    "string",
				Description: "First name of the renter (required for individual renter type when creating)",
				Example:     "Amadou",
			},
			{
				Name:        "renter_last_name",
				DisplayName: "Renter Last Name",
				Required:    false,
				DataType:    "string",
				Description: "Last name of the renter (required for individual renter type when creating)",
				Example:     "Diallo",
			},
			{
				Name:        "company_name",
				DisplayName: "Company Name",
				Required:    false,
				DataType:    "string",
				Description: "Legal or trading name (required for an organisation renter when creating)",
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
				Name:        "owner_id",
				DisplayName: "Owner ID",
				Required:    false,
				DataType:    "uuid",
				Description: "ID of the property owner (optional - derived from property if not provided)",
				Example:     "550e8400-e29b-41d4-a716-446655440002",
			},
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
				Description: "Security deposit in minor units (e.g., 100000000 = 1,000,000 XOF). Defaults to 0",
				Example:     "100000000",
			},
			{
				Name:        "currency",
				DisplayName: "Currency",
				Required:    false,
				DataType:    "string",
				Description: "Currency code (default: XOF)",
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
				Description: "Day of month rent is due (1-28, default: 1)",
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
			{
				Name:        "utilities_included",
				DisplayName: "Utilities Included",
				Required:    false,
				DataType:    "string",
				Description: "Comma-separated list of included utilities",
				Example:     "water,electricity",
			},
			{
				Name:        "pets_allowed",
				DisplayName: "Pets Allowed",
				Required:    false,
				DataType:    "boolean",
				Description: "Whether pets are allowed",
				Example:     "false",
			},
		},
		// Phase 2: 7 cadence + first-payment columns are appended below via
		// CadenceTemplateFields so the same set lives across all three
		// lease-import processors without duplication.
		SampleData: []map[string]string{
			// Example 1: Existing renter lookup by email (500,000 XOF/month)
			{
				"property_id":         "",
				"property_code":       "ABC12-XY345-K",
				"unit_number":         "",
				"renter_id":           "",
				"renter_email":        "amadou@example.com",
				"renter_phone":        "",
				"renter_type":         "",
				"renter_first_name":   "",
				"renter_last_name":    "",
				"company_name":        "",
				"registration_number": "",
				"contact_person_name": "",
				"owner_id":            "",
				"monthly_rent":        "50000000",
				"security_deposit":    "100000000",
				"currency":            "XOF",
				"start_date":          "2024-01-01",
				"end_date":            "2024-12-31",
				"payment_day":         "1",
				"one_time_fees":       "Application Fee:5000000:false;Key Deposit:2000000:true",
				"recurring_fees":      "Maintenance:2500000:monthly",
				"utilities_included":  "water,electricity",
				"pets_allowed":        "false",
			},
			// Example 2: Existing renter lookup by ID with unit (350,000 XOF/month)
			{
				"property_id":         "550e8400-e29b-41d4-a716-446655440003",
				"property_code":       "",
				"unit_number":         "A101",
				"renter_id":           "550e8400-e29b-41d4-a716-446655440004",
				"renter_email":        "",
				"renter_phone":        "",
				"renter_type":         "",
				"renter_first_name":   "",
				"renter_last_name":    "",
				"company_name":        "",
				"registration_number": "",
				"contact_person_name": "",
				"owner_id":            "550e8400-e29b-41d4-a716-446655440005",
				"monthly_rent":        "35000000",
				"security_deposit":    "70000000",
				"currency":            "XOF",
				"start_date":          "2024-03-01",
				"end_date":            "2025-02-28",
				"payment_day":         "5",
				"one_time_fees":       "",
				"recurring_fees":      "",
				"utilities_included":  "",
				"pets_allowed":        "true",
			},
			// Example 3: Create new individual renter during lease import (450,000 XOF/month)
			{
				"property_id":         "",
				"property_code":       "DEF67-AB890-M",
				"unit_number":         "",
				"renter_id":           "",
				"renter_email":        "fatou@example.com",
				"renter_phone":        "+221776543210",
				"renter_type":         "individual",
				"renter_first_name":   "Fatou",
				"renter_last_name":    "Sow",
				"company_name":        "",
				"registration_number": "",
				"contact_person_name": "",
				"owner_id":            "",
				"monthly_rent":        "45000000",
				"security_deposit":    "90000000",
				"currency":            "XOF",
				"start_date":          "2024-06-01",
				"end_date":            "2025-05-31",
				"payment_day":         "1",
				"one_time_fees":       "",
				"recurring_fees":      "",
				"utilities_included":  "",
				"pets_allowed":        "false",
			},
			// Example 4: Create new company renter during lease import (800,000 XOF/month)
			{
				"property_id":         "",
				"property_code":       "GHI23-CD456-N",
				"unit_number":         "B201",
				"renter_id":           "",
				"renter_email":        "info@sentech.sn",
				"renter_phone":        "+221338001234",
				"renter_type":         "company",
				"renter_first_name":   "",
				"renter_last_name":    "",
				"company_name":        "Senegal Tech Solutions SARL",
				"registration_number": "SN12345678901234",
				"contact_person_name": "Moussa Diop",
				"owner_id":            "",
				"monthly_rent":        "80000000",
				"security_deposit":    "160000000",
				"currency":            "XOF",
				"start_date":          "2024-04-01",
				"end_date":            "2026-03-31",
				"payment_day":         "5",
				"one_time_fees":       "Legal Fee:10000000:false",
				"recurring_fees":      "Maintenance:5000000:monthly",
				"utilities_included":  "water",
				"pets_allowed":        "false",
			},
		},
		SupportedFormats: []string{"csv"},
	}
	// Phase 2: append the 7 cadence/first-payment columns shared across
	// the three lease-import processors.
	tmpl.Fields = append(tmpl.Fields, CadenceTemplateFields()...)
	return tmpl
}

// PropertyResolution contains the resolved property ID, owner ID, and optional unit ID
type PropertyResolution struct {
	PropertyID domain.ID
	OwnerID    domain.ID
	UnitID     *domain.ID // Optional unit ID for multi-unit properties
}

// normalizeLeasePhone normalizes phone number to standard format
func normalizeLeasePhone(phone string) string {
	// Remove spaces and dashes
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")

	// If it already starts with +, return as-is
	if strings.HasPrefix(phone, "+") {
		return phone
	}

	// If it starts with a country code without +, add +
	// Common country codes: 221 (Senegal), 225 (Côte d'Ivoire), 223 (Mali), etc.
	if len(phone) >= 11 && (strings.HasPrefix(phone, "221") || strings.HasPrefix(phone, "225") ||
		strings.HasPrefix(phone, "223") || strings.HasPrefix(phone, "226") || strings.HasPrefix(phone, "227") ||
		strings.HasPrefix(phone, "228") || strings.HasPrefix(phone, "229") || strings.HasPrefix(phone, "220")) {
		return "+" + phone
	}

	// Return as-is for local numbers
	return phone
}

// normalizePhoneForLeaseEmail creates an email-safe string from phone
func normalizePhoneForLeaseEmail(phone string) string {
	// Remove all non-alphanumeric characters
	result := strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return r
		}
		return -1
	}, phone)
	return result
}

// ParseOneTimeFees parses a semicolon-separated string of one-time fees
// Format: name:amount:refundable;name:amount:refundable
func ParseOneTimeFees(feeStr string, currency string) ([]rentalDomain.RentalFee, error) {
	var fees []rentalDomain.RentalFee

	if feeStr == "" {
		return fees, nil
	}

	entries := strings.Split(feeStr, ";")
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		parts := strings.Split(entry, ":")
		if len(parts) < 2 || len(parts) > 3 {
			return nil, fmt.Errorf("invalid fee format '%s': expected name:amount or name:amount:refundable", entry)
		}

		name := strings.TrimSpace(parts[0])
		if name == "" {
			return nil, fmt.Errorf("fee name cannot be empty")
		}

		amount, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if err != nil || amount < 0 {
			return nil, fmt.Errorf("invalid fee amount '%s': must be a non-negative number", parts[1])
		}

		refundable := false
		if len(parts) == 3 {
			refundableStr := strings.ToLower(strings.TrimSpace(parts[2]))
			refundable = refundableStr == "true" || refundableStr == "1" || refundableStr == "yes"
		}

		fees = append(fees, rentalDomain.RentalFee{
			Name:       name,
			Amount:     domain.Money{Amount: amount, Currency: currency},
			FeeType:    rentalDomain.FeeTypeOneTime,
			Refundable: refundable,
			Mandatory:  true,
		})
	}

	return fees, nil
}

// ParseRecurringFees parses a semicolon-separated string of recurring fees
// Format: name:amount:frequency;name:amount:frequency (frequency: monthly/quarterly/annually)
func ParseRecurringFees(feeStr string, currency string) ([]rentalDomain.RentalFee, error) {
	var fees []rentalDomain.RentalFee

	if feeStr == "" {
		return fees, nil
	}

	validFrequencies := map[string]rentalDomain.RecurringFrequency{
		"monthly":   rentalDomain.RecurringFrequencyMonthly,
		"quarterly": rentalDomain.RecurringFrequencyQuarterly,
		"annually":  rentalDomain.RecurringFrequencyAnnually,
	}

	entries := strings.Split(feeStr, ";")
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		parts := strings.Split(entry, ":")
		if len(parts) != 3 {
			return nil, fmt.Errorf("invalid recurring fee format '%s': expected name:amount:frequency", entry)
		}

		name := strings.TrimSpace(parts[0])
		if name == "" {
			return nil, fmt.Errorf("fee name cannot be empty")
		}

		amount, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if err != nil || amount < 0 {
			return nil, fmt.Errorf("invalid fee amount '%s': must be a non-negative number", parts[1])
		}

		frequencyStr := strings.ToLower(strings.TrimSpace(parts[2]))
		frequency, ok := validFrequencies[frequencyStr]
		if !ok {
			return nil, fmt.Errorf("invalid frequency '%s': must be monthly, quarterly, or annually", frequencyStr)
		}

		fees = append(fees, rentalDomain.RentalFee{
			Name:       name,
			Amount:     domain.Money{Amount: amount, Currency: currency},
			FeeType:    rentalDomain.FeeTypeRecurring,
			Frequency:  frequency,
			Refundable: false,
			Mandatory:  true,
		})
	}

	return fees, nil
}

// PreProcess performs any pre-processing before importing lease records
func (p *LeaseImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	// No pre-processing needed for leases
	return nil
}

// PostProcess performs any post-processing after importing lease records
func (p *LeaseImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	// No post-processing needed for leases
	return nil
}

// SupportsOperation returns true if the processor supports the given operation
func (p *LeaseImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}
