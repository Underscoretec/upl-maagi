package processors

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	engagementDomain "maagi/internal/modules/engagement/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	propertyServices "maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	taxServices "maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// ensureOwnerExists creates or retrieves an owner.
// When options.DryRun is true the function short-circuits before any write:
//   - If the owner is already cached, it records "would_use_existing" on result.
//   - If not cached, it mints a synthetic UUID, caches it, and records "would_create".
func (p *LegacyComboImportProcessor) ensureOwnerExists(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
	result *importDomain.ProcessResult,
) (domain.ID, error) {
	legacyOwnerID := strings.TrimSpace(record["legacy_owner_id"])

	// Check cache first
	p.cacheMutex.RLock()
	if id, ok := p.ownerCache[legacyOwnerID]; ok {
		p.cacheMutex.RUnlock()
		if options.DryRun && result != nil {
			markWouldUseExisting(result, "owner", id)
		}
		return id, nil
	}
	p.cacheMutex.RUnlock()

	email := strings.TrimSpace(record["owner_email"])
	phone := strings.TrimSpace(record["owner_phone"])

	// owner_salutation / owner_manager_salutation: bad values warn (once per owner,
	// on its first row) and are stored empty; they never reject the row.
	ownerCategory, _ := importOwnerCategory(ctx, record["owner_type"])
	salutation, managerSalutation := importOwnerSalutations(
		record, ownerCategory, record["owner_manager_name"], result)

	// Dry-run short-circuit: we ran the Find (cache check above). Since the owner
	// was not found, mint a synthetic UUID and track it as "would_create".
	if options.DryRun {
		syntheticID := domain.NewID()
		p.cacheMutex.Lock()
		p.ownerCache[legacyOwnerID] = syntheticID
		p.cacheMutex.Unlock()
		if result != nil {
			markWouldCreate(result, "owner", syntheticID, map[string]interface{}{
				"legacy_owner_id": legacyOwnerID,
				"email":           email,
				"phone":           phone,
				"first_name":      strings.TrimSpace(record["owner_first_name"]),
				"last_name":       strings.TrimSpace(record["owner_last_name"]),
			})
		}
		return syntheticID, nil
	}

	// Debug: Log first few owners to verify field mapping
	fmt.Printf("[LegacyComboImport] ensureOwnerExists: legacy_owner_id=%q, email=%q, phone=%q, record_keys=%d\n",
		legacyOwnerID, email, phone, len(record))

	ownerType, _ := importOwnerCategory(ctx, record["owner_type"])

	firstName := strings.TrimSpace(record["owner_first_name"])
	lastName := strings.TrimSpace(record["owner_last_name"])
	companyName := strings.TrimSpace(record["owner_company_name"])

	// Note: We intentionally do NOT look up owners by phone here.
	// Different legacy_owner_ids represent distinct owners even if they share
	// a phone number (e.g., family members, placeholder phones like +2250000000000).
	// The legacy_owner_id cache is the correct dedup mechanism for combo imports.

	// Generate synthetic email if needed
	if email == "" && phone != "" {
		email = p.generateSyntheticEmail(phone, firstName, lastName, companyName, ownerType)
		fmt.Printf("[LegacyComboImport] Owner %s: No email provided, generated synthetic: %s\n", legacyOwnerID, email)
	} else if email != "" {
		fmt.Printf("[LegacyComboImport] Owner %s: Using provided email: %s\n", legacyOwnerID, email)
	}

	// Create owner request
	status := strings.TrimSpace(record["owner_status"])
	if status == "" {
		status = "active"
	}

	// Build metadata
	metadata := map[string]interface{}{
		"legacy_owner_id": legacyOwnerID,
		"import_source":   "legacy_combo_import",
	}

	// A post office box typed in the street column is the owner's postal address.
	ownerPostal, ownerStreet := importPostalAddress(ctx, record, result, "owner_postal_address", "owner_address_street")
	createReq := ownerServices.CreateOwnerRequest{
		Email:             email,
		FirstName:         firstName,
		LastName:          lastName,
		OwnerType:         ownerType,
		CompanyName:       companyName,
		ManagerName:       strings.TrimSpace(record["owner_manager_name"]),
		ManagerCapacity:   importRepresentativeCapacity(ctx, record, result, "owner_manager_capacity", "owner_manager_name"),
		Salutation:        salutation,
		ManagerSalutation: managerSalutation,
		LegalForm:         importLegalForm(ctx, record, ownerType, result, "owner_legal_form"),
		Phone:             phone,
		SecondaryPhone:    strings.TrimSpace(record["owner_secondary_phone"]),
		Status:            status,
		PassportNumber:    strings.TrimSpace(record["owner_passport_number"]),
		NationalID:        strings.TrimSpace(record["owner_national_id"]),
		PostalAddress:     ownerPostal,
		Address: &ownerServices.AddressRequest{
			Street:     ownerStreet,
			City:       strings.TrimSpace(record["owner_address_city"]),
			PostalCode: strings.TrimSpace(record["owner_address_postal_code"]),
			Country:    strings.TrimSpace(record["owner_address_country"]),
		},
		Metadata: metadata,
		// A migrated estate opens verified: no checks on import.
		SuccessionImport: importSuccession(record, ownerType, "owner_deceased_name", "owner_death_date", result),
	}

	response, err := p.getOwnerService().CreateOwner(ctx, createReq, userID, tenantID)
	if err != nil {
		// If the error is a duplicate (same email+name or DB unique constraint), look up existing owner and reuse
		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "already exists") || strings.Contains(errMsg, "duplicate key") || strings.Contains(errMsg, "unique constraint") {
			// Use the facade's ListOwners to search by email (repository may not be available)
			if email != "" {
				listResult, lookupErr := p.getOwnerService().ListOwners(ctx, tenantID, 10, 0, email, "", "", "")
				if lookupErr == nil && listResult != nil && len(listResult.Owners) > 0 {
					// Find exact email match (search may return partial matches)
					for _, candidate := range listResult.Owners {
						if strings.EqualFold(candidate.Email, email) {
							fmt.Printf("[LegacyComboImport] Owner %s: duplicate, reusing existing owner %s (email=%s)\n", legacyOwnerID, candidate.ID, email)
							p.cacheMutex.Lock()
							p.ownerCache[legacyOwnerID] = candidate.ID
							p.cacheMutex.Unlock()
							// A reused owner takes the file's salutations; other fields stay as stored.
							applyOwnerSalutationsToExisting(ctx, p.getOwnerService(), candidate.ID, tenantID, userID, salutation, managerSalutation)
							return candidate.ID, nil
						}
					}
				}
			}
		}
		return domain.ID{}, fmt.Errorf("failed to create owner: %w", err)
	}

	// Note: PropertyTaxAccount creation is now handled in the main processing flow
	// (Phase 3.6) via ensurePropertyTaxAccountExists, which runs regardless of
	// whether the owner was freshly created or already existed.

	// Note: OwnerAccount creation is intentionally NOT done here. It is the caller's
	// responsibility to invoke ensureOwnerAccountExists AFTER engagements have been
	// created, so the engagement-state check in that method sees the correct data.

	// Cache the mapping
	p.cacheMutex.Lock()
	p.ownerCache[legacyOwnerID] = response.ID
	p.cacheMutex.Unlock()

	return response.ID, nil
}

// ensureOwnerAccountExists creates the financial account for the given owner when it does
// not yet exist. It must be called AFTER ensureEngagementExists (or
// createEngagementsForProperty) so that the engagement-state check correctly reflects the
// owner's active engagements and sets the initial account status to "active" or "closed".
//
// This is a non-blocking helper: errors are logged and stored in result.Metadata but do
// not cause the caller to abort.
func (p *LegacyComboImportProcessor) ensureOwnerAccountExists(
	ctx context.Context,
	ownerID domain.ID,
	record map[string]string,
	tenantID, userID domain.ID,
	result *importDomain.ProcessResult,
) {
	if p.ownerAccountService == nil {
		return
	}

	// Already created or found earlier in this job: an owner with many properties
	// reaches here once per row, and the lookup below may not see an account this
	// job created but has not committed yet.
	p.cacheMutex.RLock()
	_, cached := p.ownerAccountCache[ownerID]
	p.cacheMutex.RUnlock()
	if cached {
		return
	}

	// Check idempotency — skip if account already exists
	existingAccount, _ := p.ownerAccountService.GetAccountByOwner(ctx, ownerID, tenantID)
	if existingAccount != nil && existingAccount.Account != nil {
		fmt.Printf("[LegacyComboImport] Owner %s already has financial account %s, skipping creation\n", ownerID, existingAccount.Account.ID)
		p.cacheMutex.Lock()
		p.ownerAccountCache[ownerID] = existingAccount.Account.ID
		p.cacheMutex.Unlock()
		return
	}

	ownerType := strings.TrimSpace(record["owner_type"])
	firstName := strings.TrimSpace(record["owner_first_name"])
	lastName := strings.TrimSpace(record["owner_last_name"])
	companyName := strings.TrimSpace(record["owner_company_name"])
	email := strings.TrimSpace(record["owner_email"])
	phone := strings.TrimSpace(record["owner_phone"])

	ownerName := firstName
	if lastName != "" {
		ownerName = firstName + " " + lastName
	}
	if companyName != "" {
		ownerName = companyName
	}
	_ = ownerType // available if needed by future extensions

	// Owner-account rate defaults to 5.0. The owner account can only hold a
	// percentage (it is a deep fallback behind the engagement-scope commission
	// rule), so a typed fixed/tiered cell leaves the default — the authored rule
	// carries the real value; a percentage (bare or pct:) sets it.
	commissionRate := financialServices.DefaultOwnerCommissionRate
	if spec := parseCommissionSpec(record, "rental_commission_rate", "XOF"); spec != nil {
		if dr := spec.displayRate(); dr != nil {
			commissionRate = *dr
		}
	}

	// P2 task 2.2: determine the correct initial account status by looking up
	// the owner's engagements at the import snapshot date.
	//
	// If the owner has at least one active engagement the account is "active".
	// If there are NO active engagements the account is created as "closed"
	// to accurately reflect that the owner is no longer actively managed.
	//
	// The engagement repo is optional (nil-safe); when not wired the account
	// defaults to "active" (preserves legacy behaviour).
	initialStatus := financialDomain.OwnerAccountStatusActive // default
	if p.engagementRepo != nil {
		ownerEngagements, engLookupErr := p.engagementRepo.FindByOwnerID(ctx, ownerID, tenantID)
		if engLookupErr != nil {
			fmt.Printf("[LegacyComboImport] Warning: failed to look up engagements for owner %s during account creation: %v\n", ownerID, engLookupErr)
			// Defensive: fall through with the default active status.
		} else {
			hasActive := false
			for _, eng := range ownerEngagements {
				if eng.Status == engagementDomain.EngagementStatusActive {
					hasActive = true
					break
				}
			}
			if !hasActive {
				initialStatus = financialDomain.OwnerAccountStatusClosed
				fmt.Printf("[LegacyComboImport] Owner %s has no active engagements — creating account with status 'closed'\n", ownerID)
			}
		}
	}

	ownerAccountReq := financialServices.CreateOwnerAccountRequest{
		OwnerID:        ownerID,
		Currency:       "", // the agency's currency
		CommissionType: "percentage",
		CommissionRate: commissionRate,
		OwnerName:      ownerName,
		OwnerEmail:     email,
		OwnerPhone:     phone,
		InitialStatus:  initialStatus,
	}
	ownerAccountResp, ownerAccountErr := p.ownerAccountService.OpenAccount(ctx, ownerAccountReq, tenantID, userID)
	if ownerAccountErr != nil {
		fmt.Printf("[LegacyComboImport] Warning: failed to create OwnerAccount for owner %s: %v\n", ownerID, ownerAccountErr)
		if result != nil {
			result.Metadata["warning_owner_account"] = fmt.Sprintf(
				"owner_id=%s: %v", ownerID, ownerAccountErr)
		}
	} else if ownerAccountResp != nil && ownerAccountResp.Account != nil {
		fmt.Printf("[LegacyComboImport] Created OwnerAccount %s for owner %s\n", ownerAccountResp.Account.ID, ownerID)
		p.cacheMutex.Lock()
		p.ownerAccountCache[ownerID] = ownerAccountResp.Account.ID
		p.cacheMutex.Unlock()
	}
}

// ensurePropertyAndUnitExist creates or retrieves a property and optionally a unit.
// When options.DryRun is true the function short-circuits before any write:
//   - For property: if cached, records "would_use_existing"; if not, mints a synthetic UUID.
//   - For unit: if cached, records "would_use_existing"; if not, mints a synthetic UUID.
func (p *LegacyComboImportProcessor) ensurePropertyAndUnitExist(
	ctx context.Context,
	record map[string]string,
	ownerID domain.ID,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
	result *importDomain.ProcessResult,
) (domain.ID, *domain.ID, error) {
	legacyPropertyID := strings.TrimSpace(record["legacy_property_id"])
	unitNumber := strings.TrimSpace(record["unit_number"])

	// Check property cache
	p.cacheMutex.RLock()
	propertyID, propertyExists := p.propertyCache[legacyPropertyID]
	p.cacheMutex.RUnlock()

	if !propertyExists {
		warnMissingPropertyTitle(record, result)
		if options.DryRun {
			// Dry-run: mint a synthetic property ID, cache it, track as would_create.
			syntheticPropertyID := domain.NewID()
			p.cacheMutex.Lock()
			p.propertyCache[legacyPropertyID] = syntheticPropertyID
			p.cacheMutex.Unlock()
			propertyID = syntheticPropertyID
			if result != nil {
				markWouldCreate(result, "property", syntheticPropertyID, map[string]interface{}{
					"legacy_property_id": legacyPropertyID,
					"owner_id":           ownerID.String(),
					"title":              strings.TrimSpace(record["property_title"]),
					"type":               strings.TrimSpace(record["property_type"]),
				})
			}
		} else {
			// Create property
			newPropertyID, err := p.createProperty(ctx, record, ownerID, tenantID, userID)
			if err != nil {
				return domain.ID{}, nil, err
			}
			propertyID = newPropertyID

			p.cacheMutex.Lock()
			p.propertyCache[legacyPropertyID] = propertyID
			p.cacheMutex.Unlock()
		}
	} else if options.DryRun && result != nil {
		markWouldUseExisting(result, "property", propertyID)
	}

	// Handle unit - either lookup by unit_number or resolve default unit for property
	var unitID *domain.ID
	if unitNumber != "" {
		unitCacheKey := fmt.Sprintf("%s:%s", legacyPropertyID, unitNumber)

		p.cacheMutex.RLock()
		cachedUnitID, unitExists := p.unitCache[unitCacheKey]
		p.cacheMutex.RUnlock()

		if unitExists {
			unitID = &cachedUnitID
			if options.DryRun && result != nil {
				markWouldUseExisting(result, "unit", cachedUnitID)
			}
		} else if options.DryRun {
			// Dry-run: mint a synthetic unit ID, cache it, track as would_create.
			syntheticUnitID := domain.NewID()
			p.cacheMutex.Lock()
			p.unitCache[unitCacheKey] = syntheticUnitID
			p.cacheMutex.Unlock()
			unitID = &syntheticUnitID
			if result != nil {
				markWouldCreate(result, "unit", syntheticUnitID, map[string]interface{}{
					"unit_number": unitNumber,
					"property_id": propertyID.String(),
				})
			}
		} else {
			// Try to find or create unit
			newUnitID, err := p.ensureUnitExists(ctx, record, propertyID, tenantID, userID)
			if err != nil {
				return domain.ID{}, nil, fmt.Errorf("unit creation failed: %w", err)
			}
			unitID = &newUnitID

			p.cacheMutex.Lock()
			p.unitCache[unitCacheKey] = newUnitID
			p.cacheMutex.Unlock()
		}
	} else if p.unitService != nil {
		// No unit_number in CSV - resolve the property's default/first unit
		// Single-unit properties have an auto-created default unit that leases must link to
		defaultCacheKey := fmt.Sprintf("%s:__default__", legacyPropertyID)

		p.cacheMutex.RLock()
		cachedUnitID, unitExists := p.unitCache[defaultCacheKey]
		p.cacheMutex.RUnlock()

		if unitExists {
			unitID = &cachedUnitID
			if options.DryRun && result != nil {
				markWouldUseExisting(result, "unit", cachedUnitID)
			}
		} else if options.DryRun {
			// Dry-run: default unit path — mint a synthetic unit ID (no DB lookup).
			syntheticUnitID := domain.NewID()
			p.cacheMutex.Lock()
			p.unitCache[defaultCacheKey] = syntheticUnitID
			p.cacheMutex.Unlock()
			unitID = &syntheticUnitID
			if result != nil {
				markWouldCreate(result, "unit", syntheticUnitID, map[string]interface{}{
					"unit_number": "__default__",
					"property_id": propertyID.String(),
				})
			}
		} else {
			unitsResp, err := p.unitService.GetUnitsByProperty(ctx, propertyID, tenantID)
			if err == nil && unitsResp != nil && len(unitsResp.Units) > 0 {
				defaultUnitID := unitsResp.Units[0].ID
				unitID = &defaultUnitID

				p.cacheMutex.Lock()
				p.unitCache[defaultCacheKey] = defaultUnitID
				p.cacheMutex.Unlock()
			}
		}

		// legacy_unit_id is now persisted on the LEASE (see persistLeaseMetadata)
		// rather than the unit, because the customer's legacy data has many-to-one
		// relationships between legacy unit IDs and physical units. The unit row
		// can hold only one value; the lease can faithfully record what its source
		// row carried.
	}

	return propertyID, unitID, nil
}

// fallbackPropertyTitle names a property the import file left untitled.
func fallbackPropertyTitle(record map[string]string) string {
	if legacyID := strings.TrimSpace(record["legacy_property_id"]); legacyID != "" {
		return fmt.Sprintf("Property %s", legacyID)
	}
	return "Imported Property"
}

// warnMissingPropertyTitle flags a property about to be created without a
// title, so the import preview tells the agency to name it in its file first.
// Called once per property (on first creation), not for every row.
func warnMissingPropertyTitle(record map[string]string, result *importDomain.ProcessResult) {
	if result == nil || strings.TrimSpace(record["property_title"]) != "" {
		return
	}
	if result.Metadata == nil {
		result.Metadata = map[string]interface{}{}
	}
	legacyID := strings.TrimSpace(record["legacy_property_id"])
	fallback := fallbackPropertyTitle(record)
	result.Metadata["warning_property_title_missing"] = fmt.Sprintf(
		"legacy_property_id=%s has no property_title; it will be named %q", legacyID, fallback)
	result.Metadata["warning_property_title_missing_params"] = map[string]string{
		"legacy_property_id": legacyID,
		"title":              fallback,
	}
}

// createProperty creates a new property
func (p *LegacyComboImportProcessor) createProperty(
	ctx context.Context,
	record map[string]string,
	ownerID domain.ID,
	tenantID, userID domain.ID,
) (domain.ID, error) {
	if p.propertyService == nil {
		return domain.ID{}, fmt.Errorf("property service not configured")
	}

	propertyTypeStr := strings.TrimSpace(record["property_type"])
	if propertyTypeStr == "" || propertyTypeStr == "unknown" {
		propertyTypeStr = "residential" // Default for legacy imports
	}
	isMultiUnit := strings.ToLower(strings.TrimSpace(record["property_is_multi_unit"])) == "true" ||
		propertyTypeStr == "building" || propertyTypeStr == "concession"

	title := strings.TrimSpace(record["property_title"])
	if title == "" {
		title = fallbackPropertyTitle(record)
	}

	city := strings.TrimSpace(record["property_city"])
	country := strings.TrimSpace(record["property_country"])

	// Parse property status (default to available if empty)
	propertyStatusStr := strings.TrimSpace(strings.ToLower(record["property_status"]))
	var propertyStatus propertyDomain.PropertyStatus
	if propertyStatusStr != "" {
		propertyStatus = propertyDomain.PropertyStatus(propertyStatusStr)
	}

	createReq := propertyServices.CreatePropertyRequest{
		Title:              title,
		Description:        strings.TrimSpace(record["property_description"]),
		PropertyType:       propertyDomain.PropertyType(propertyTypeStr),
		Status:             propertyStatus,
		IsMultiUnit:        isMultiUnit,
		OwnerID:            ownerID,
		City:               city,
		Country:            country,
		District:           strings.TrimSpace(record["property_district"]),
		Region:             strings.TrimSpace(record["property_region"]),
		Neighborhood:       strings.TrimSpace(record["property_neighborhood"]),
		Municipality:       strings.TrimSpace(record["property_municipality"]),
		Department:         strings.TrimSpace(record["property_department"]),
		LotNumber:          strings.TrimSpace(record["property_lot_number"]),
		Section:            strings.TrimSpace(record["property_section"]),
		Parcel:             strings.TrimSpace(record["property_parcel"]),
		Block:              strings.TrimSpace(record["property_block"]),
		LandRegistryRef:    strings.TrimSpace(record["property_land_registry_ref"]),
		AddressDescription: strings.TrimSpace(record["property_address_description"]),
		PlusCode:           strings.TrimSpace(record["property_plus_code"]),
		What3Words:         strings.TrimSpace(record["property_what3words"]),
		Address: domain.Address{
			Street:     strings.TrimSpace(record["property_address_street"]),
			City:       city,
			District:   strings.TrimSpace(record["property_district"]),
			PostalCode: strings.TrimSpace(record["property_postal_code"]),
			Country:    country,
		},
		ImportMetadata: map[string]interface{}{
			"legacy_property_id": record["legacy_property_id"],
			"import_source":      "legacy_combo_import",
		},
	}

	// Add cadastral reference to legal info
	if cadastralRef := strings.TrimSpace(record["property_cadastral_reference"]); cadastralRef != "" {
		createReq.LegalInfo.LandCertificate = cadastralRef
	}

	// Parse GPS coordinates
	if latStr := strings.TrimSpace(record["property_latitude"]); latStr != "" {
		if lat, err := strconv.ParseFloat(latStr, 64); err == nil {
			if createReq.GPS == nil {
				createReq.GPS = &propertyDomain.GPSCoordinates{}
			}
			createReq.GPS.Latitude = lat
		}
	}
	if lonStr := strings.TrimSpace(record["property_longitude"]); lonStr != "" {
		if lon, err := strconv.ParseFloat(lonStr, 64); err == nil {
			if createReq.GPS == nil {
				createReq.GPS = &propertyDomain.GPSCoordinates{}
			}
			createReq.GPS.Longitude = lon
		}
	}

	// Parse characteristics
	if areaStr := strings.TrimSpace(record["property_total_area"]); areaStr != "" {
		if area, err := strconv.ParseFloat(areaStr, 64); err == nil {
			createReq.Characteristics.TotalArea = area
		}
	}
	if bedroomsStr := strings.TrimSpace(record["property_bedrooms"]); bedroomsStr != "" {
		if bedrooms, err := strconv.Atoi(bedroomsStr); err == nil {
			createReq.Characteristics.Bedrooms = bedrooms
		}
	}
	if bathroomsStr := strings.TrimSpace(record["property_bathrooms"]); bathroomsStr != "" {
		if bathrooms, err := strconv.Atoi(bathroomsStr); err == nil {
			createReq.Characteristics.Bathrooms = bathrooms
		}
	}

	response, err := p.propertyService.CreateProperty(ctx, createReq, userID, tenantID)
	if err != nil {
		return domain.ID{}, fmt.Errorf("failed to create property: %w", err)
	}

	return response.Property.ID, nil
}

// ensureUnitExists creates or retrieves a unit
func (p *LegacyComboImportProcessor) ensureUnitExists(
	ctx context.Context,
	record map[string]string,
	propertyID domain.ID,
	tenantID, userID domain.ID,
) (domain.ID, error) {
	if p.unitService == nil {
		return domain.ID{}, fmt.Errorf("unit service not configured")
	}

	unitNumber := strings.TrimSpace(record["unit_number"])

	// Try to find existing unit
	existingUnit, err := p.unitService.GetUnitByPropertyAndNumber(ctx, propertyID, unitNumber, tenantID)
	if err == nil && existingUnit != nil && existingUnit.Unit != nil {
		return existingUnit.Unit.ID, nil
	}

	// Create new unit
	unitType := strings.TrimSpace(record["unit_type"])
	if unitType == "" {
		unitType = "apartment"
	}

	createReq := propertyServices.CreateUnitRequest{
		UnitNumber:  unitNumber,
		UnitType:    propertyDomain.UnitType(unitType),
		Description: strings.TrimSpace(record["unit_description"]),
	}

	// Parse unit characteristics
	if bedroomsStr := strings.TrimSpace(record["unit_bedrooms"]); bedroomsStr != "" {
		if bedrooms, err := strconv.Atoi(bedroomsStr); err == nil {
			createReq.Bedrooms = bedrooms
		}
	}
	if bathroomsStr := strings.TrimSpace(record["unit_bathrooms"]); bathroomsStr != "" {
		if bathrooms, err := strconv.Atoi(bathroomsStr); err == nil {
			createReq.Bathrooms = bathrooms
		}
	}
	if areaStr := strings.TrimSpace(record["unit_total_area"]); areaStr != "" {
		if area, err := strconv.ParseFloat(areaStr, 64); err == nil {
			createReq.TotalArea = &area
		}
	}
	if rentStr := strings.TrimSpace(record["unit_market_rent"]); rentStr != "" {
		if rent, err := strconv.ParseInt(rentStr, 10, 64); err == nil {
			createReq.MarketRent = &domain.Money{Amount: rent, Currency: "XOF"}
		}
	}
	if floorStr := strings.TrimSpace(record["unit_floor_number"]); floorStr != "" {
		if floor, err := strconv.Atoi(floorStr); err == nil {
			createReq.FloorNumber = &floor
		}
	}

	// Handle unit-specific owner (for condo model)
	if unitLegacyOwnerID := strings.TrimSpace(record["unit_legacy_owner_id"]); unitLegacyOwnerID != "" {
		p.cacheMutex.RLock()
		if unitOwnerID, ok := p.ownerCache[unitLegacyOwnerID]; ok {
			createReq.OwnerID = &unitOwnerID
		}
		p.cacheMutex.RUnlock()
	}

	response, err := p.unitService.CreateUnit(ctx, propertyID, createReq, userID, tenantID)
	if err != nil {
		return domain.ID{}, fmt.Errorf("failed to create unit: %w", err)
	}

	// legacy_unit_id is persisted on the LEASE (see persistLeaseMetadata) rather
	// than the unit. The unit row can hold only one value, but the legacy data
	// has many-to-one relationships between legacy unit IDs and physical units.

	return response.Unit.ID, nil
}

// warnSCIKindRefused flags an owner_sci_kind the country does not have, or one the owner cannot have (an
// SCI kind for an owner whose legal form is not SCI); the owner is kept without it.
const warnSCIKindRefused = "warning_sci_kind_refused"

// recordOwnerTaxProfile writes the row's owner_tax_id and owner_sci_kind to the owner's tax profile (its
// only tax identity), whatever engagements the row asks for. A refused SCI kind leaves a row warning.
func (p *LegacyComboImportProcessor) recordOwnerTaxProfile(ctx context.Context, record map[string]string, ownerID, tenantID, userID domain.ID, result *importDomain.ProcessResult) {
	if taxID := strings.TrimSpace(record["owner_tax_id"]); taxID != "" {
		if taxAccountID := p.ensurePropertyTaxAccountExists(ctx, ownerID, taxID, tenantID, userID); taxAccountID != nil {
			result.Metadata["tax_account_id"] = taxAccountID.String()
		}
	}
	kind := strings.TrimSpace(record["owner_sci_kind"])
	if kind == "" || p.propertyTaxAccountService == nil {
		return
	}
	if err := p.propertyTaxAccountService.SetOwnerTaxSubcategory(ctx, tenantID, userID, ownerID, kind); err != nil {
		setImportWarning(result, warnSCIKindRefused,
			fmt.Sprintf("owner_sci_kind %q is not an SCI kind of the country or does not fit the owner's legal form; it is left empty", kind),
			map[string]string{"column": "owner_sci_kind", "value": kind})
	}
}

// ensurePropertyTaxAccountExists creates a property tax account for the owner if one doesn't exist.
// This is called from the main processing flow (Phase 3.6) so it runs regardless of whether
// the owner was freshly created or already existed (fixing the bug where tax accounts were
// only created on the fresh-creation path inside ensureOwnerExists).
func (p *LegacyComboImportProcessor) ensurePropertyTaxAccountExists(
	ctx context.Context,
	ownerID domain.ID,
	taxID string,
	tenantID, userID domain.ID,
) *domain.ID {
	if p.propertyTaxAccountService == nil {
		return nil
	}

	// Check cache first (one tax account per owner)
	p.cacheMutex.RLock()
	if id, ok := p.taxAccountCache[ownerID]; ok {
		p.cacheMutex.RUnlock()
		return &id
	}
	p.cacheMutex.RUnlock()

	// Check if owner already has a tax account in the database
	existing, err := p.propertyTaxAccountService.ListByOwner(ctx, ownerID, tenantID)
	if err == nil && len(existing) > 0 {
		accountID := existing[0].ID

		// If the existing account has no account number, update it with the tax ID
		if !existing[0].HasAccountNumber && taxID != "" {
			setReq := taxServices.SetAccountNumberRequest{AccountNumber: taxID}
			_, setErr := p.propertyTaxAccountService.SetAccountNumber(ctx, accountID, tenantID, userID, setReq)
			if setErr != nil {
				fmt.Printf("[LegacyComboImport] Warning: failed to set account number on existing tax account %s for owner %s: %v\n", accountID, ownerID, setErr)
			} else {
				fmt.Printf("[LegacyComboImport] Updated PropertyTaxAccount %s for owner %s with account number\n", accountID, ownerID)
			}
		}

		p.cacheMutex.Lock()
		p.taxAccountCache[ownerID] = accountID
		p.cacheMutex.Unlock()
		return &accountID
	}

	// Create new tax account
	agencyManagement := taxDomain.ManagementTypeAgency
	taxAccountReq := taxServices.CreatePropertyTaxAccountRequest{
		OwnerID: ownerID,
		// No jurisdiction: the profile is in the agency's country (never a hard-coded one).
		AccountNumber:         &taxID,
		CurrentManagementType: &agencyManagement,
	}
	resp, createErr := p.propertyTaxAccountService.CreateAccount(ctx, taxAccountReq, userID, tenantID)
	if createErr != nil {
		fmt.Printf("[LegacyComboImport] Warning: failed to create PropertyTaxAccount for owner %s: %v\n", ownerID, createErr)
		return nil
	}
	fmt.Printf("[LegacyComboImport] Created PropertyTaxAccount %s for owner %s (tax_id=%s)\n", resp.ID, ownerID, taxID)

	accountID := resp.ID
	p.cacheMutex.Lock()
	p.taxAccountCache[ownerID] = accountID
	p.cacheMutex.Unlock()

	return &accountID
}
