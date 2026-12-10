package processors

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
)

// DetectRowType determines the type of row based on populated fields
func (p *LegacyComboImportProcessor) DetectRowType(record map[string]string) RowType {
	hasOwner := strings.TrimSpace(record["legacy_owner_id"]) != ""
	hasProperty := strings.TrimSpace(record["legacy_property_id"]) != ""
	// Check multiple renter fields - any of these indicates renter data
	hasRenter := strings.TrimSpace(record["renter_phone"]) != "" ||
		strings.TrimSpace(record["renter_first_name"]) != "" ||
		strings.TrimSpace(record["renter_last_name"]) != "" ||
		strings.TrimSpace(record["renter_company_name"]) != "" ||
		strings.TrimSpace(record["renter_email"]) != ""

	// Full lease requires start date, end date, and monthly rent
	hasFullLease := strings.TrimSpace(record["lease_start_date"]) != "" &&
		strings.TrimSpace(record["lease_end_date"]) != "" &&
		strings.TrimSpace(record["lease_monthly_rent"]) != ""

	// Historical lease is more lenient - but requires at least start date or rent
	// lease_status alone is NOT enough to classify as a lease row (it could be metadata on a property row)
	hasLeaseData := strings.TrimSpace(record["lease_start_date"]) != "" ||
		strings.TrimSpace(record["lease_monthly_rent"]) != ""

	leaseStatus := strings.ToLower(strings.TrimSpace(record["lease_status"]))
	isHistoricalByStatus := leaseStatus == "expired" || leaseStatus == "terminated" || leaseStatus == "cancelled" ||
		leaseStatus == "ended" || leaseStatus == "completed" || leaseStatus == "past"

	// Trust the CSV lease_status as authoritative. Many real-world leases are marked
	// "active" with past end dates (auto-renewed, rolling contracts). Only treat as
	// historical if the CSV status explicitly says so.
	isHistorical := isHistoricalByStatus

	// For historical data: if we have renter + property + any lease data, treat as historical
	hasHistoricalLease := hasRenter && hasProperty && hasLeaseData && isHistorical

	switch {
	case hasFullLease && isHistorical:
		return RowTypeHistorical
	case hasHistoricalLease:
		// Historical lease with partial data - still process it
		return RowTypeHistorical
	case hasFullLease:
		return RowTypeFullLease
	case hasRenter && hasProperty && hasLeaseData:
		// A current lease missing a field: classify it as a lease so validation
		// names what is missing, instead of importing only the property and
		// silently dropping the renter and the lease.
		return RowTypeFullLease
	case hasRenter && !hasProperty && !hasOwner:
		return RowTypeRenterOnly
	case hasProperty && !hasFullLease:
		return RowTypePropertyOnly
	case hasOwner && !hasProperty && !hasRenter:
		return RowTypeOwnerOnly
	default:
		if hasOwner || hasProperty || hasRenter {
			// Has some data but doesn't fit other categories
			if hasProperty {
				return RowTypePropertyOnly
			}
			if hasRenter {
				return RowTypeRenterOnly
			}
			return RowTypeOwnerOnly
		}
		return RowTypeUnknown
	}
}

// ValidateRecord validates a combo import record based on its row type
func (p *LegacyComboImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	rowType := p.DetectRowType(record)

	// Validate engagement fields for rows that create engagements
	if rowType == RowTypePropertyOnly || rowType == RowTypeFullLease || rowType == RowTypeHistorical {
		errors = append(errors, p.validateEngagementFields(record)...)
	}

	switch rowType {
	case RowTypeOwnerOnly:
		errors = append(errors, p.validateOwnerFields(record)...)
	case RowTypePropertyOnly:
		errors = append(errors, p.validateOwnerFields(record)...)
		errors = append(errors, p.validatePropertyFields(record)...)
	case RowTypeRenterOnly:
		errors = append(errors, p.validateRenterFields(record)...)
	case RowTypeFullLease, RowTypeHistorical:
		errors = append(errors, p.validateOwnerFields(record)...)
		errors = append(errors, p.validatePropertyFields(record)...)
		errors = append(errors, p.validateRenterFields(record)...)
		errors = append(errors, p.validateLeaseFields(record)...)
	case RowTypeUnknown:
		// For legacy imports, empty rows are common and should be skipped gracefully
		// Don't add validation error - the row will be skipped during processing
	}

	return errors
}

// validateOwnerFields validates owner-specific fields
func (p *LegacyComboImportProcessor) validateOwnerFields(record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	legacyOwnerID := strings.TrimSpace(record["legacy_owner_id"])
	if legacyOwnerID == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "legacy_owner_id",
			Message: "legacy_owner_id is required",
		})
		return errors
	}

	if len(legacyOwnerID) > 255 {
		errors = append(errors, importDomain.ValidationError{
			Column:  "legacy_owner_id",
			Value:   legacyOwnerID,
			Message: "legacy_owner_id must be 255 characters or less",
		})
	}

	// Contact requirement
	email := strings.TrimSpace(record["owner_email"])
	phone := strings.TrimSpace(record["owner_phone"])
	if email == "" && phone == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_email",
			Message: "either owner_email or owner_phone is required",
		})
	}

	// Email format validation
	if email != "" && !isValidEmail(email) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_email",
			Value:   email,
			Message: "invalid email format",
		})
	}

	// Phone format validation - if phone is invalid but email exists, clear the phone (don't fail)
	if phone != "" && !isValidPhone(phone) {
		if email != "" {
			// Owner has email, so we can proceed without the invalid phone
			record["owner_phone"] = ""
			fmt.Printf("[LegacyComboImport] Owner validation: clearing invalid phone %q (has email %q)\n", phone, email)
		} else {
			errors = append(errors, importDomain.ValidationError{
				Column:  "owner_phone",
				Value:   phone,
				Message: "invalid phone format (must contain at least 6 digits)",
			})
		}
	}

	// Owner type validation with auto-detection for legacy data
	ownerType := strings.TrimSpace(record["owner_type"])
	firstName := strings.TrimSpace(record["owner_first_name"])
	lastName := strings.TrimSpace(record["owner_last_name"])
	companyName := strings.TrimSpace(record["owner_company_name"])

	// Auto-detect owner type based on available data for legacy imports
	// If company_name is present but first/last names are empty, treat as company
	if companyName != "" && firstName == "" && lastName == "" {
		ownerType = "company"
	} else if ownerType == "" {
		// Default to individual if no type specified and we have names
		if firstName != "" || lastName != "" {
			ownerType = "individual"
		} else if companyName != "" {
			ownerType = "company"
		} else {
			ownerType = "individual"
		}
	}

	validOwnerTypes := map[string]bool{
		"individual":    true,
		"company":       true,
		"trust":         true,
		"partnership":   true,
		"joint_tenancy": true,
	}
	if !validOwnerTypes[ownerType] {
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_type",
			Value:   ownerType,
			Message: "invalid owner_type (must be: individual, company, trust, partnership, or joint_tenancy)",
		})
		return errors
	}

	// Type-specific validation - be lenient for legacy data
	if ownerType == "individual" {
		// For individuals, require at least first OR last name (not both strictly)
		if firstName == "" && lastName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "owner_first_name",
				Message: "owner_first_name or owner_last_name is required for individual owners",
			})
		}
	} else {
		// For company/trust/etc., require company name
		if companyName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "owner_company_name",
				Message: fmt.Sprintf("owner_company_name is required for %s owners", ownerType),
			})
		}
	}

	return errors
}

// validatePropertyFields validates property-specific fields
func (p *LegacyComboImportProcessor) validatePropertyFields(record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	legacyPropertyID := strings.TrimSpace(record["legacy_property_id"])
	if legacyPropertyID == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "legacy_property_id",
			Message: "legacy_property_id is required for property rows",
		})
		return errors
	}

	if len(legacyPropertyID) > 255 {
		errors = append(errors, importDomain.ValidationError{
			Column:  "legacy_property_id",
			Value:   legacyPropertyID,
			Message: "legacy_property_id must be 255 characters or less",
		})
	}

	// Title validation - optional for legacy imports, will default to legacy_property_id
	// (no validation error, just skip)

	// Type validation - optional for legacy imports, will default to "residential"
	propertyType := strings.TrimSpace(record["property_type"])
	if propertyType == "" {
		// No error - will default to "residential" during processing
	} else {
		validTypes := map[string]bool{
			"residential": true, "apartment": true, "studio": true, "house": true,
			"villa": true, "building": true, "concession": true, "commercial": true,
			"land": true, "office": true, "warehouse": true, "retail": true, "venue": true,
			"unknown": true, // Accept "unknown" - will be mapped to "residential" during processing
		}
		if !validTypes[propertyType] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "property_type",
				Value:   propertyType,
				Message: "invalid property_type",
			})
		}
	}

	// Location validation
	if strings.TrimSpace(record["property_city"]) == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "property_city",
			Message: "property_city is required",
		})
	}
	if strings.TrimSpace(record["property_country"]) == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "property_country",
			Message: "property_country is required",
		})
	}

	return errors
}

// validateRenterFields validates renter-specific fields
func (p *LegacyComboImportProcessor) validateRenterFields(record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// Check if this is a historical/terminated lease - be more flexible with phone
	leaseStatus := strings.ToLower(strings.TrimSpace(record["lease_status"]))
	isHistorical := leaseStatus == "expired" || leaseStatus == "terminated" ||
		leaseStatus == "cancelled" || leaseStatus == "ended" ||
		leaseStatus == "completed" || leaseStatus == "past"

	// Also check if end date is in the past
	if !isHistorical {
		if endDateStr := strings.TrimSpace(record["lease_end_date"]); endDateStr != "" {
			if endDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
				if endDate.Before(time.Now()) {
					isHistorical = true
				}
			}
		}
	}

	renterPhone := strings.TrimSpace(record["renter_phone"])
	renterEmail := strings.TrimSpace(record["renter_email"])
	hasName := strings.TrimSpace(record["renter_first_name"]) != "" ||
		strings.TrimSpace(record["renter_last_name"]) != "" ||
		strings.TrimSpace(record["renter_company_name"]) != ""

	if renterPhone == "" {
		// For historical leases, allow if we have email or name as identifier
		if isHistorical && (renterEmail != "" || hasName) {
			// OK - historical lease with alternative identifier
		} else {
			errors = append(errors, importDomain.ValidationError{
				Column:  "renter_phone",
				Message: "renter_phone is required (or renter_email/name for historical leases)",
			})
			return errors
		}
	}

	// Phone format validation (only if phone is provided)
	if renterPhone != "" && !isValidLeaseRenterPhone(renterPhone) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "renter_phone",
			Value:   renterPhone,
			Message: "invalid phone format",
		})
	}

	// Type validation
	renterType := strings.TrimSpace(record["renter_type"])
	if renterType == "" {
		renterType = "individual"
	}

	validTypes := map[string]bool{
		"individual":  true,
		"company":     true,
		"association": true,
		"government":  true,
	}
	if !validTypes[renterType] {
		errors = append(errors, importDomain.ValidationError{
			Column:  "renter_type",
			Value:   renterType,
			Message: "invalid renter_type (must be: individual, company, association, or government)",
		})
		return errors
	}

	// Type-specific validation
	isCompanyType := renterType == "company" || renterType == "association" || renterType == "government"
	if isCompanyType {
		if strings.TrimSpace(record["renter_company_name"]) == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "renter_company_name",
				Message: fmt.Sprintf("renter_company_name is required for %s renters", renterType),
			})
		}
	} else {
		// For individual renters, require at least first_name OR last_name
		firstName := strings.TrimSpace(record["renter_first_name"])
		lastName := strings.TrimSpace(record["renter_last_name"])
		if firstName == "" && lastName == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "renter_first_name",
				Message: "renter_first_name or renter_last_name is required for individual renters",
			})
		}
	}

	// Email format validation
	if email := strings.TrimSpace(record["renter_email"]); email != "" && !isValidEmail(email) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "renter_email",
			Value:   email,
			Message: "invalid email format",
		})
	}

	return errors
}

// validateLeaseFields validates lease-specific fields
func (p *LegacyComboImportProcessor) validateLeaseFields(record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// Check if this is a historical/terminated lease
	leaseStatus := strings.ToLower(strings.TrimSpace(record["lease_status"]))
	isHistorical := leaseStatus == "expired" || leaseStatus == "terminated" || leaseStatus == "cancelled" ||
		leaseStatus == "ended" || leaseStatus == "completed" || leaseStatus == "past"

	// Date validation
	dateFormat := "2006-01-02"
	var startDate, endDate time.Time
	var startErr, endErr error

	startStr := strings.TrimSpace(record["lease_start_date"])
	if startStr == "" {
		// Start date is required for active leases, optional for historical
		if !isHistorical {
			errors = append(errors, importDomain.ValidationError{
				Column:  "lease_start_date",
				Message: "lease_start_date is required",
			})
		}
	} else {
		startDate, startErr = time.Parse(dateFormat, startStr)
		if startErr != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "lease_start_date",
				Value:   startStr,
				Message: "lease_start_date must be in YYYY-MM-DD format",
			})
		}
	}

	endStr := strings.TrimSpace(record["lease_end_date"])
	if endStr == "" {
		// End date is required for active leases, optional for historical
		// (will be defaulted to start_date + 1 year or current date during processing)
		if !isHistorical {
			errors = append(errors, importDomain.ValidationError{
				Column:  "lease_end_date",
				Message: "lease_end_date is required",
			})
		}
	} else {
		endDate, endErr = time.Parse(dateFormat, endStr)
		if endErr != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "lease_end_date",
				Value:   endStr,
				Message: "lease_end_date must be in YYYY-MM-DD format",
			})
		}
	}

	// Only validate end > start if both dates are provided and valid
	if startStr != "" && endStr != "" && startErr == nil && endErr == nil && !endDate.After(startDate) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "lease_end_date",
			Message: "lease_end_date must be after lease_start_date",
		})
	}

	// Rent validation
	rentStr := strings.TrimSpace(record["lease_monthly_rent"])
	if rentStr == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "lease_monthly_rent",
			Message: "lease_monthly_rent is required",
		})
	} else if rent, err := strconv.ParseInt(rentStr, 10, 64); err != nil || rent <= 0 {
		errors = append(errors, importDomain.ValidationError{
			Column:  "lease_monthly_rent",
			Value:   rentStr,
			Message: "lease_monthly_rent must be a positive number",
		})
	}

	// Security deposit validation
	if depositStr := strings.TrimSpace(record["lease_security_deposit"]); depositStr != "" {
		if deposit, err := strconv.ParseInt(depositStr, 10, 64); err != nil || deposit < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "lease_security_deposit",
				Value:   depositStr,
				Message: "lease_security_deposit must be a non-negative number",
			})
		}
	}

	// Status validation
	status := strings.ToLower(strings.TrimSpace(record["lease_status"]))
	if status != "" {
		validStatuses := map[string]bool{
			"draft": true, "pending": true, "active": true,
			"expired": true, "terminated": true, "renewed": true, "cancelled": true,
		}
		if !validStatuses[status] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "lease_status",
				Value:   status,
				Message: "invalid lease_status",
			})
		}
	}

	// Recurring fees format validation (support both column name variants, matching other processors)
	recurringFeesVal := strings.TrimSpace(record["recurring_fees"])
	if recurringFeesVal == "" {
		recurringFeesVal = strings.TrimSpace(record["lease_recurring_fees"])
	}
	if recurringFeesVal != "" {
		if _, err := ParseRecurringFees(recurringFeesVal, "XOF"); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "lease_recurring_fees",
				Value:   recurringFeesVal,
				Message: fmt.Sprintf("invalid recurring fee format: %v", err),
			})
		}
	}

	// Phase 2: cadence + first-payment column validation.
	errors = append(errors, ValidateCadenceFields(0, record)...)

	return errors
}

// validateEngagementFields validates engagement-specific fields
func (p *LegacyComboImportProcessor) validateEngagementFields(record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// Validate engagement_type if provided
	engagementTypeRaw := strings.TrimSpace(record["engagement_type"])
	if engagementTypeRaw != "" {
		validTypes := map[string]bool{
			"rental": true,
			"tax":    true,
			"sales":  true,
		}
		parts := strings.Split(engagementTypeRaw, "|")
		for _, part := range parts {
			t := strings.TrimSpace(part)
			if t == "" {
				continue
			}
			if !validTypes[t] {
				errors = append(errors, importDomain.ValidationError{
					Column:  "engagement_type",
					Value:   t,
					Message: "invalid engagement_type value (must be: rental, tax, or sales)",
				})
			}
		}
	}

	// Validate the commission cells — percentage (bare or pct:), fixed:, or tiered:
	// (see parseCommissionSpec / commissionCellHelp). Empty is valid.
	if ve := validateCommissionCell("rental_commission_rate", record["rental_commission_rate"]); ve != nil {
		errors = append(errors, *ve)
	}
	if ve := validateCommissionCell("tax_commission_rate", record["tax_commission_rate"]); ve != nil {
		errors = append(errors, *ve)
	}

	return errors
}
