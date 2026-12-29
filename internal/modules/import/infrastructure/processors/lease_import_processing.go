package processors

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	propertyServices "maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ValidateRecord validates a lease import record
func (p *LeaseImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// Validate property identifier - at least one of: property_id or property_code
	propertyID := strings.TrimSpace(record["property_id"])
	propertyCode := strings.TrimSpace(record["property_code"])

	hasPropertyIdentifier := propertyID != "" || propertyCode != ""
	if !hasPropertyIdentifier {
		errors = append(errors, importDomain.ValidationError{
			Column:  "property_id",
			Message: "at least one property identifier is required (property_id or property_code)",
		})
	}

	// Validate property_id format if provided
	if propertyID != "" {
		if _, err := domain.ParseID(propertyID); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "property_id",
				Value:   propertyID,
				Message: "invalid UUID format for property_id",
			})
		}
	}

	// Validate owner_id format if provided (optional - can be derived from property)
	if value := strings.TrimSpace(record["owner_id"]); value != "" {
		if _, err := domain.ParseID(value); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "owner_id",
				Value:   value,
				Message: "invalid UUID format for owner_id",
			})
		}
	}

	// Validate renter identifier - at least one of: renter_id, renter_email, or renter_phone
	renterID := strings.TrimSpace(record["renter_id"])
	renterEmail := strings.TrimSpace(record["renter_email"])
	renterPhone := strings.TrimSpace(record["renter_phone"])

	hasRenterIdentifier := renterID != "" || renterEmail != "" || renterPhone != ""
	if !hasRenterIdentifier {
		errors = append(errors, importDomain.ValidationError{
			Column:  "renter_id",
			Message: "at least one renter identifier is required (renter_id, renter_email, or renter_phone)",
		})
	}

	// Validate renter_id format if provided
	if renterID != "" {
		if _, err := domain.ParseID(renterID); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "renter_id",
				Value:   renterID,
				Message: "invalid UUID format for renter_id",
			})
		}
	}

	// Validate renter_email format if provided
	if renterEmail != "" && !isValidEmail(renterEmail) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "renter_email",
			Value:   renterEmail,
			Message: "invalid email format",
		})
	}

	// Validate renter_phone format if provided (international format)
	if renterPhone != "" && !isValidLeaseRenterPhone(renterPhone) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "renter_phone",
			Value:   renterPhone,
			Message: "invalid phone format (expected international format: +XXXXXXXXXXXX or local 8-10 digits)",
		})
	}

	// Validate renter creation fields if renter_type is specified (indicates new renter creation)
	renterType := strings.TrimSpace(record["renter_type"])
	if renterType != "" {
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

		// Phone is required for new renter creation
		if renterPhone == "" {
			errors = append(errors, importDomain.ValidationError{
				Column:  "renter_phone",
				Message: "renter_phone is required when creating a new renter",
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
		} else if renterTypeOK {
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
	}

	// Validate monthly rent
	if rentStr := strings.TrimSpace(record["monthly_rent"]); rentStr == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "monthly_rent",
			Message: "monthly_rent is required",
		})
	} else if rent, err := strconv.ParseInt(rentStr, 10, 64); err != nil || rent <= 0 {
		errors = append(errors, importDomain.ValidationError{
			Column:  "monthly_rent",
			Value:   rentStr,
			Message: "monthly_rent must be a positive number",
		})
	}

	// Validate security deposit (optional - defaults to 0 if not provided)
	if depositStr := strings.TrimSpace(record["security_deposit"]); depositStr != "" {
		if deposit, err := strconv.ParseInt(depositStr, 10, 64); err != nil || deposit < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "security_deposit",
				Value:   depositStr,
				Message: "security_deposit must be a non-negative number",
			})
		}
	}

	// Validate dates
	dateFormat := "2006-01-02"
	var startDate, endDate time.Time
	var startErr, endErr error

	if startStr := strings.TrimSpace(record["start_date"]); startStr == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "start_date",
			Message: "start_date is required",
		})
	} else {
		startDate, startErr = time.Parse(dateFormat, startStr)
		if startErr != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "start_date",
				Value:   startStr,
				Message: "start_date must be in YYYY-MM-DD format",
			})
		}
	}

	if endStr := strings.TrimSpace(record["end_date"]); endStr == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "end_date",
			Message: "end_date is required",
		})
	} else {
		endDate, endErr = time.Parse(dateFormat, endStr)
		if endErr != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "end_date",
				Value:   endStr,
				Message: "end_date must be in YYYY-MM-DD format",
			})
		}
	}

	// Validate end date is after start date
	if startErr == nil && endErr == nil && !endDate.After(startDate) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "end_date",
			Message: "end_date must be after start_date",
		})
	}

	// Validate payment day if provided
	if paymentDayStr := strings.TrimSpace(record["payment_day"]); paymentDayStr != "" {
		if day, err := strconv.Atoi(paymentDayStr); err != nil || day < 1 || day > 28 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "payment_day",
				Value:   paymentDayStr,
				Message: "payment_day must be between 1 and 28",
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

	// Validate recurring fees format if provided
	if recurringFees := strings.TrimSpace(record["recurring_fees"]); recurringFees != "" {
		if _, err := ParseRecurringFees(recurringFees, "XOF"); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "recurring_fees",
				Value:   recurringFees,
				Message: fmt.Sprintf("invalid recurring_fees format: %s", err.Error()),
			})
		}
	}

	// Phase 2: validate the 7 cadence/first-payment columns. Empty fields are
	// silently skipped (inherit tenant default). Format errors surface as
	// individual ValidationErrors with the offending column/value.
	errors = append(errors, ValidateCadenceFields(0, record)...)

	return errors
}

// ProcessRecord processes a single lease import record
func (p *LeaseImportProcessor) ProcessRecord(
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

	// Resolve property ID and owner ID from property_id or property_code
	propertyResolution, err := p.resolvePropertyID(ctx, record, tenantID, userID)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorValidation,
				Message: err.Error(),
			},
		}
		return result, nil
	}

	// Resolve owner ID: use explicit owner_id if provided, otherwise derive from property
	ownerID, err := p.resolveOwnerID(record, propertyResolution)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorValidation,
				Message: err.Error(),
			},
		}
		return result, nil
	}

	// Resolve renter ID from various identifiers (or create new renter if not found)
	renterID, err := p.resolveRenterID(ctx, record, tenantID, userID, result)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorValidation,
				Message: err.Error(),
			},
		}
		return result, nil
	}

	// Convert to create request with resolved IDs
	createReq, err := p.convertToCreateRequest(record, propertyResolution.PropertyID, renterID, ownerID, propertyResolution.UnitID)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorValidation,
				Message: err.Error(),
			},
		}
		return result, nil
	}

	// Create the lease using the service
	response, withholdingWarning, err := createLeaseWithWithholding(ctx, p.leaseService, createReq, tenantID, userID)
	if err != nil {
		// Check if it's a duplicate error
		if options.SkipDuplicates && (strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "already leased")) {
			result.Action = importDomain.ImportActionSkipped
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorDuplicate,
					Message: fmt.Sprintf("Property %s already has an active lease", record["property_id"]),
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
	result.EntityID = &response.Lease.ID
	if withholdingWarning != "" {
		if result.Metadata == nil {
			result.Metadata = map[string]interface{}{}
		}
		result.Metadata[warningRentWithholding] = withholdingWarning
	}

	return result, nil
}

// resolveOwnerID resolves the owner ID from explicit owner_id or derives from property
func (p *LeaseImportProcessor) resolveOwnerID(record map[string]string, propertyResolution *PropertyResolution) (domain.ID, error) {
	// 1. Try explicit owner_id first (takes precedence)
	if ownerIDStr := strings.TrimSpace(record["owner_id"]); ownerIDStr != "" {
		ownerID, err := domain.ParseID(ownerIDStr)
		if err != nil {
			return domain.ID{}, fmt.Errorf("invalid owner_id format: %w", err)
		}
		return ownerID, nil
	}

	// 2. Derive from property if available
	if propertyResolution != nil && !propertyResolution.OwnerID.IsEmpty() {
		return propertyResolution.OwnerID, nil
	}

	return domain.ID{}, fmt.Errorf("owner_id is required: provide owner_id explicitly or ensure property service is configured to derive from property")
}

// resolvePropertyID resolves a property ID, owner ID, and optional unit ID from property_id or property_code
// When property_code is used, owner_id can be derived from the property.
// When property_id is used directly, owner_id must be provided explicitly unless property service can fetch it.
// If unit_number is provided, the unit ID is also resolved.
func (p *LeaseImportProcessor) resolvePropertyID(ctx context.Context, record map[string]string, tenantID, userID domain.ID) (*PropertyResolution, error) {
	var resolution *PropertyResolution

	// 1. Try property_id first (direct ID)
	if propertyIDStr := strings.TrimSpace(record["property_id"]); propertyIDStr != "" {
		propertyID, err := domain.ParseID(propertyIDStr)
		if err == nil {
			// If we have property service, fetch the property to get owner ID
			if p.propertyService != nil {
				property, err := p.propertyService.GetProperty(ctx, propertyID, userID, tenantID)
				if err == nil && property != nil && property.Property != nil {
					resolution = &PropertyResolution{
						PropertyID: property.Property.ID,
						OwnerID:    property.Property.OwnerID,
					}
				}
			}
			// If we couldn't fetch the property, just return property ID
			if resolution == nil {
				resolution = &PropertyResolution{PropertyID: propertyID}
			}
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
			resolution = &PropertyResolution{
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

// resolveRenterID resolves a renter ID from various identifiers in the record
// Priority: renter_id > renter_email > renter_phone
// If renter is not found and renter_type is provided, creates a new renter
func (p *LeaseImportProcessor) resolveRenterID(ctx context.Context, record map[string]string, tenantID, userID domain.ID, result *importDomain.ProcessResult) (domain.ID, error) {
	renterEmail := strings.TrimSpace(record["renter_email"])
	renterPhone := strings.TrimSpace(record["renter_phone"])
	renterType := strings.TrimSpace(record["renter_type"])
	// renter_salutation: a bad value warns and is dropped; a renter found by id,
	// email or phone takes the file's salutation.
	salutation := importRenterSalutation(record, result)

	// 1. Try renter_id first (direct ID)
	if renterIDStr := strings.TrimSpace(record["renter_id"]); renterIDStr != "" {
		renterID, err := domain.ParseID(renterIDStr)
		if err == nil {
			applyRenterSalutationToExisting(ctx, p.renterService, renterID, tenantID, userID, salutation)
			return renterID, nil
		}
	}

	// 2. Try renter_email lookup
	if renterEmail != "" {
		if p.renterService == nil {
			return domain.ID{}, fmt.Errorf("renter_email provided but renter service not configured for lookup")
		}
		renter, err := p.lookupRenterByEmail(ctx, renterEmail, tenantID)
		if err == nil && renter != nil {
			applyRenterSalutationToExisting(ctx, p.renterService, renter.ID, tenantID, userID, salutation)
			return renter.ID, nil
		}
		// Email lookup failed - continue to try phone or create new renter
	}

	// 3. Try renter_phone lookup
	if renterPhone != "" {
		if p.renterService == nil {
			return domain.ID{}, fmt.Errorf("renter_phone provided but renter service not configured for lookup")
		}
		renter, err := p.lookupRenterByPhone(ctx, renterPhone, tenantID)
		if err == nil && renter != nil {
			applyRenterSalutationToExisting(ctx, p.renterService, renter.ID, tenantID, userID, salutation)
			return renter.ID, nil
		}
		// Phone lookup failed - continue to try to create new renter
	}

	// 4. If renter_type is provided, create a new renter
	if renterType != "" {
		if p.renterService == nil {
			return domain.ID{}, fmt.Errorf("renter_type provided but renter service not configured for creation")
		}

		// Build create request for new renter
		category, _ := importRenterCategory(ctx, renterType)
		createReq := p.buildRenterCreateRequest(record, renterEmail, renterPhone, category)
		createReq.LegalForm = importLegalForm(ctx, record, category, result, "legal_form", "renter_legal_form")
		createReq.Salutation = salutation

		// Create the renter
		response, err := p.renterService.CreateRenterProfile(ctx, createReq, tenantID, userID)
		if err != nil {
			return domain.ID{}, fmt.Errorf("failed to create renter: %w", err)
		}

		return response.RenterProfile.ID, nil
	}

	// If we got here, we couldn't find or create a renter
	if renterEmail != "" {
		return domain.ID{}, fmt.Errorf("renter not found with email: %s (provide renter_type to create new renter)", renterEmail)
	}
	if renterPhone != "" {
		return domain.ID{}, fmt.Errorf("renter not found with phone: %s (provide renter_type to create new renter)", renterPhone)
	}

	return domain.ID{}, fmt.Errorf("could not resolve renter: provide renter_id, renter_email, or renter_phone")
}

// buildRenterCreateRequest builds a renter creation request from the record fields
func (p *LeaseImportProcessor) buildRenterCreateRequest(record map[string]string, email, phone, renterType string) rentalServices.CreateRenterProfileRequest {
	// Normalize phone
	normalizedPhone := normalizeLeasePhone(phone)

	// Use placeholder email if empty
	if email == "" {
		email = fmt.Sprintf("%s@imported.local", normalizePhoneForLeaseEmail(normalizedPhone))
	}

	req := rentalServices.CreateRenterProfileRequest{
		UserID:         nil, // No user account for imported renters - linked later via invitation
		RenterType:     renterType,
		Email:          email,
		Phone:          normalizedPhone,
		SecondaryPhone: "",
		DateOfBirth:    nil,
	}

	// Set type-specific fields
	isCompanyType := isOrganizationCategory(renterType)
	if isCompanyType {
		// Company fields
		req.CompanyName = strings.TrimSpace(record["company_name"])
		req.RegistrationNumber = strings.TrimSpace(record["registration_number"])
		req.ContactPersonName = strings.TrimSpace(record["contact_person_name"])
	} else {
		// Individual fields
		req.FirstName = strings.TrimSpace(record["renter_first_name"])
		req.LastName = strings.TrimSpace(record["renter_last_name"])
	}

	return req
}

// lookupRenterByEmail looks up a renter by email address
func (p *LeaseImportProcessor) lookupRenterByEmail(ctx context.Context, email string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	if p.renterService == nil {
		return nil, fmt.Errorf("renter service not configured for email lookup")
	}

	// Use search criteria with email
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
func (p *LeaseImportProcessor) lookupRenterByPhone(ctx context.Context, phone string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	if p.renterService == nil {
		return nil, fmt.Errorf("renter service not configured for phone lookup")
	}

	// Use search criteria with phone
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

// convertToCreateRequest converts a CSV record to a CreateLeaseRequest
func (p *LeaseImportProcessor) convertToCreateRequest(record map[string]string, propertyID, renterID, ownerID domain.ID, unitID *domain.ID) (rentalServices.CreateLeaseRequest, error) {
	var req rentalServices.CreateLeaseRequest

	// Imported leases skip the activation gate's signed_at + first-payment
	// checks — legacy data typically can't reconstruct those artefacts.
	// See F5 in temporal-io-pilot/FOLLOW-UPS.md.
	req.ImportGrandfathered = true

	// Use resolved IDs
	req.PropertyID = &propertyID
	req.UnitID = unitID
	req.RenterID = &renterID
	// Note: LandlordID is derived from property owner, not stored on lease

	// Parse monetary values
	currency := strings.TrimSpace(record["currency"])
	if currency == "" {
		currency = "XOF"
	}

	monthlyRent, _ := strconv.ParseInt(strings.TrimSpace(record["monthly_rent"]), 10, 64)
	securityDeposit, _ := strconv.ParseInt(strings.TrimSpace(record["security_deposit"]), 10, 64)

	req.MonthlyRent = domain.Money{Amount: monthlyRent, Currency: currency}
	req.SecurityDeposit = domain.Money{Amount: securityDeposit, Currency: currency}

	// Parse dates
	dateFormat := "2006-01-02"
	req.StartDate, _ = time.Parse(dateFormat, strings.TrimSpace(record["start_date"]))
	req.EndDate, _ = time.Parse(dateFormat, strings.TrimSpace(record["end_date"]))

	withholding, err := importedRentWithholding(record, req.StartDate)
	if err != nil {
		return req, err
	}
	req.RentWithholding = withholding

	// Parse optional fields
	paymentDay := 1
	if paymentDayStr := strings.TrimSpace(record["payment_day"]); paymentDayStr != "" {
		paymentDay, _ = strconv.Atoi(paymentDayStr)
	}

	petsAllowed := false
	if petsStr := strings.TrimSpace(record["pets_allowed"]); petsStr != "" {
		petsAllowed = strings.ToLower(petsStr) == "true" || petsStr == "1"
	}

	// Parse utilities
	var utilitiesIncluded []string
	if utilitiesStr := strings.TrimSpace(record["utilities_included"]); utilitiesStr != "" {
		for _, utility := range strings.Split(utilitiesStr, ",") {
			if trimmed := strings.TrimSpace(utility); trimmed != "" {
				utilitiesIncluded = append(utilitiesIncluded, trimmed)
			}
		}
	}

	// Set lease terms
	req.LeaseTerms = &rentalDomain.LeaseTerms{
		PaymentDay:        paymentDay,
		GracePeriodDays:   5,
		LateFeePercentage: 5,
		PetsAllowed:       petsAllowed,
		UtilitiesIncluded: utilitiesIncluded,
	}

	// Parse and set fees
	var rentalConditions rentalDomain.RentalConditions
	var fees rentalDomain.RentalFees

	// Parse one-time fees (support both column name variants)
	oneTimeFeeStr := strings.TrimSpace(record["one_time_fees"])
	if oneTimeFeeStr == "" {
		oneTimeFeeStr = strings.TrimSpace(record["lease_one_time_fees"])
	}
	if oneTimeFeeStr != "" {
		oneTimeFees, err := ParseOneTimeFees(oneTimeFeeStr, currency)
		if err == nil {
			fees.OneTimeFees = oneTimeFees
		}
	}

	// Parse recurring fees (support both column name variants)
	recurringFeeStr := strings.TrimSpace(record["recurring_fees"])
	if recurringFeeStr == "" {
		recurringFeeStr = strings.TrimSpace(record["lease_recurring_fees"])
	}
	if recurringFeeStr != "" {
		recurringFees, err := ParseRecurringFees(recurringFeeStr, currency)
		if err == nil {
			fees.RecurringFees = recurringFees
		}
	}

	rentalConditions.Fees = fees
	req.RentalConditions = &rentalConditions
	fmt.Printf("[DEBUG lease_import] RentalConditions.Fees.RecurringFees count: %d\n", len(req.RentalConditions.Fees.RecurringFees))

	// Phase 2: parse the 7 cadence/first-payment override columns. Returns nil
	// (left as-is on the request) when every column is empty — the resolver
	// then walks platform → tenant defaults at lease-creation time. When any
	// column is set, the result becomes a sparse override on lease.Settings.
	req.Settings = ParseCadenceOverride(record)

	return req, nil
}
