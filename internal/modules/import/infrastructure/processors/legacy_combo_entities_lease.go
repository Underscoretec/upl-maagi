package processors

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	engagementServices "maagi/internal/modules/engagement/application/services"
	engagementDomain "maagi/internal/modules/engagement/domain"
	importDomain "maagi/internal/modules/import/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/emailutil"
	"maagi/internal/shared/infrastructure/database"
)

// persistRenterMetadata writes legacy_renter_id (and import_source) into
// rental.renters.metadata using a targeted JSONB merge. Runs silently on error
// (logs only) so a metadata failure never aborts a successful renter creation.
func (p *LegacyComboImportProcessor) persistRenterMetadata(ctx context.Context, renterID domain.ID, legacyRenterID string) {
	if p.pool == nil || legacyRenterID == "" {
		return
	}
	meta := map[string]interface{}{
		"legacy_renter_id": legacyRenterID,
		"import_source":    "legacy_combo_import",
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		fmt.Printf("[LegacyComboImport] Warning: failed to marshal renter metadata for %s: %v\n", renterID, err)
		return
	}
	if _, err := database.PgxExecutorFromContext(ctx, p.pool).Exec(ctx,
		"UPDATE rental.renters SET metadata = metadata || $1::jsonb WHERE id = $2::uuid",
		string(metaJSON), renterID.String(),
	); err != nil {
		fmt.Printf("[LegacyComboImport] Warning: failed to persist renter metadata for %s: %v\n", renterID, err)
	}
}

// persistLeaseMetadata writes legacy_lease_id, legacy_lease_number,
// legacy_unit_id, and the source row's unit_number into rental.leases.metadata
// using a targeted JSONB merge.
//
// legacy_unit_id is per-lease (not per-unit) because the customer's legacy
// data has many-to-one relationships between legacy unit IDs and physical
// units (e.g. unit "6" on prop=21 appears with legacy_unit_ids 68 AND 69 on
// different rows). Storing it on the lease preserves source-row fidelity for
// the export round-trip; storing it on the unit cannot, since the unit row
// can hold only one value.
func (p *LegacyComboImportProcessor) persistLeaseMetadata(
	ctx context.Context, leaseID domain.ID,
	legacyLeaseID, legacyLeaseNumber, legacyUnitID, sourceUnitNumber string,
) {
	if p.pool == nil {
		return
	}
	if legacyLeaseID == "" && legacyLeaseNumber == "" && legacyUnitID == "" && sourceUnitNumber == "" {
		return
	}
	meta := map[string]interface{}{
		"import_source": "legacy_combo_import",
	}
	if legacyLeaseID != "" {
		meta["legacy_lease_id"] = legacyLeaseID
	}
	if legacyLeaseNumber != "" {
		meta["legacy_lease_number"] = legacyLeaseNumber
	}
	if legacyUnitID != "" {
		meta["legacy_unit_id"] = legacyUnitID
	}
	if sourceUnitNumber != "" {
		meta["source_unit_number"] = sourceUnitNumber
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		fmt.Printf("[LegacyComboImport] Warning: failed to marshal lease metadata for %s: %v\n", leaseID, err)
		return
	}
	if _, err := database.PgxExecutorFromContext(ctx, p.pool).Exec(ctx,
		"UPDATE rental.leases SET metadata = metadata || $1::jsonb WHERE id = $2::uuid",
		string(metaJSON), leaseID.String(),
	); err != nil {
		fmt.Printf("[LegacyComboImport] Warning: failed to persist lease metadata for %s: %v\n", leaseID, err)
	}
}

// generateSyntheticEmail generates a synthetic email from phone number
func (p *LegacyComboImportProcessor) generateSyntheticEmail(phone, firstName, lastName, companyName, ownerType string) string {
	// Normalize phone for email usage
	normalized := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)

	var identifier string
	if !isOrganizationCategory(ownerType) && firstName != "" && lastName != "" {
		identifier = fmt.Sprintf("%s.%s", strings.ToLower(firstName), strings.ToLower(lastName))
	} else if companyName != "" {
		identifier = strings.ToLower(strings.ReplaceAll(companyName, " ", "_"))
	} else {
		identifier = "owner"
	}

	return fmt.Sprintf("%s.%s@%s", identifier, normalized, p.syntheticEmailDomain)
}

// ensureRenterExists creates or retrieves a renter.
// When options.DryRun is true the function short-circuits before any write:
//   - Cache hit: records "would_use_existing".
//   - Cache miss: mints a synthetic UUID, caches it, records "would_create".
//   - The DB search (SearchRenterProfiles) is skipped in dry-run to avoid side-effects
//     such as auto-verification mutations.
func (p *LegacyComboImportProcessor) ensureRenterExists(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
	result *importDomain.ProcessResult,
) (domain.ID, error) {
	renterPhone := strings.TrimSpace(record["renter_phone"])
	renterEmail := strings.TrimSpace(record["renter_email"])

	// Determine cache key - prefer phone, fall back to email. The name is part
	// of the key: renters may share a phone or email, and a row reuses a renter
	// only when the names also match.
	rowNames := rowRenterNameKeys(record)
	cacheKey := renterPhone
	if cacheKey == "" {
		cacheKey = "email:" + renterEmail
	}
	hasContactKey := cacheKey != "" && cacheKey != "email:"
	if len(rowNames) > 0 {
		cacheKey += "|" + rowNames[0]
	}

	// The source's own renter id is the strongest match: rows sharing it are
	// the same renter even when their phone differs (a renter with two leases).
	legacyKey := ""
	if lid := strings.TrimSpace(record["legacy_renter_id"]); lid != "" {
		legacyKey = "legacy:" + lid
	}

	// Check cache first
	p.cacheMutex.RLock()
	if legacyKey != "" {
		if id, ok := p.renterCache[legacyKey]; ok {
			p.cacheMutex.RUnlock()
			if options.DryRun && result != nil {
				markWouldUseExisting(result, "renter", id)
			}
			return id, nil
		}
	}
	if hasContactKey {
		if id, ok := p.renterCache[cacheKey]; ok {
			p.cacheMutex.RUnlock()
			if options.DryRun && result != nil {
				markWouldUseExisting(result, "renter", id)
			}
			return id, nil
		}
	}
	p.cacheMutex.RUnlock()

	// renter_salutation: the renter's title, or the contact person's for a company.
	// A bad value warns (once per renter, on its first row) and is stored empty.
	salutation := importRenterSalutation(record, result)

	// Dry-run short-circuit: mint a synthetic renter ID without DB lookup or creation.
	if options.DryRun {
		syntheticID := domain.NewID()
		p.cacheMutex.Lock()
		if hasContactKey {
			p.renterCache[cacheKey] = syntheticID
		}
		if legacyKey != "" {
			p.renterCache[legacyKey] = syntheticID
		}
		p.cacheMutex.Unlock()
		if result != nil {
			markWouldCreate(result, "renter", syntheticID, map[string]interface{}{
				"phone":      renterPhone,
				"email":      renterEmail,
				"first_name": strings.TrimSpace(record["renter_first_name"]),
				"last_name":  strings.TrimSpace(record["renter_last_name"]),
			})
		}
		return syntheticID, nil
	}

	if p.renterService == nil {
		return domain.ID{}, fmt.Errorf("renter service not configured")
	}

	// Try to find an existing renter by phone, then email, with the same name.
	var existingRenter *rentalDomain.RenterProfile
	emailTaken := false
	if renterPhone != "" {
		criteria := rentalDomain.RenterSearchCriteria{
			TenantID: tenantID,
			Phone:    &renterPhone,
		}
		if res, err := p.renterService.SearchRenterProfiles(ctx, criteria); err == nil && res != nil {
			for _, rp := range res.RenterProfiles {
				if sameProfileName(rowNames, rp) {
					existingRenter = rp
					break
				}
			}
		}
	}
	if existingRenter == nil && renterEmail != "" {
		criteria := rentalDomain.RenterSearchCriteria{
			TenantID: tenantID,
			Email:    &renterEmail,
		}
		if res, err := p.renterService.SearchRenterProfiles(ctx, criteria); err == nil && res != nil {
			for _, rp := range res.RenterProfiles {
				if sameProfileName(rowNames, rp) {
					existingRenter = rp
					break
				}
				if strings.EqualFold(rp.Email, renterEmail) {
					emailTaken = true
				}
			}
		}
	}

	if existingRenter != nil {
		renterID := existingRenter.ID

		// A reused renter takes the file's salutation; other fields stay as stored.
		applyRenterSalutationToExisting(ctx, p.renterService, renterID, tenantID, userID, salutation)

		// Auto-verify existing unverified renters for legacy imports
		if !existingRenter.IsVerified() {
			verifyReq := rentalServices.VerifyRenterRequest{
				Notes: "Auto-verified during legacy import",
			}
			_, verifyErr := p.renterService.VerifyRenter(ctx, renterID, verifyReq, tenantID, userID)
			if verifyErr != nil {
				fmt.Printf("[LegacyComboImport] Warning: failed to auto-verify existing renter %s: %v\n", renterID, verifyErr)
			}
		}

		if hasContactKey {
			p.cacheMutex.Lock()
			p.renterCache[cacheKey] = renterID
			if legacyKey != "" {
				p.renterCache[legacyKey] = renterID
			}
			p.cacheMutex.Unlock()
		}
		return renterID, nil
	}

	// Create new renter
	renterType, _ := importRenterCategory(ctx, record["renter_type"])

	// Generate email if not provided
	email := renterEmail
	if emailTaken && !emailutil.IsDeliverable(email) {
		// Another renter with a different name already holds this placeholder
		// (the source derives it from a shared phone): give this renter its own.
		email = ""
	}
	if email == "" && renterPhone != "" {
		// Generate placeholder email from phone
		normalized := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, renterPhone)
		email = fmt.Sprintf("%s@imported.local", normalized)
		if emailTaken || (renterEmail == "" && p.placeholderTaken(ctx, tenantID, email)) {
			email = fmt.Sprintf("%s.%s@imported.local", normalized, placeholderSuffix(record))
		}
	} else if email == "" {
		// No phone or email - generate from name or timestamp
		firstName := strings.TrimSpace(record["renter_first_name"])
		lastName := strings.TrimSpace(record["renter_last_name"])
		companyName := strings.TrimSpace(record["renter_company_name"])
		if companyName != "" {
			sanitized := strings.ReplaceAll(strings.ToLower(companyName), " ", "_")
			email = fmt.Sprintf("%s_%d@imported.local", sanitized, time.Now().UnixNano())
		} else if firstName != "" || lastName != "" {
			email = fmt.Sprintf("%s_%s_%d@imported.local", firstName, lastName, time.Now().UnixNano())
		} else {
			email = fmt.Sprintf("renter_%d@imported.local", time.Now().UnixNano())
		}
	}

	// Generate synthetic phone if not provided (for historical renters)
	phone := renterPhone
	if phone == "" {
		// Generate a synthetic phone number for historical data
		// Format: +225 00 00 XX XXXX where XX XXXX is based on timestamp
		phone = fmt.Sprintf("+2250000%06d", time.Now().UnixNano()%1000000)
	}

	createReq := rentalServices.CreateRenterProfileRequest{
		RenterType:     renterType,
		Email:          email,
		Phone:          normalizeLeasePhone(phone),
		SecondaryPhone: strings.TrimSpace(record["renter_secondary_phone"]),
		Salutation:     salutation,
	}

	// Parse date of birth
	if dobStr := strings.TrimSpace(record["renter_date_of_birth"]); dobStr != "" {
		if dob, err := time.Parse("2006-01-02", dobStr); err == nil {
			createReq.DateOfBirth = &dob
		}
	}

	createReq.PostalAddress, _ = importPostalAddress(ctx, record, result, "renter_postal_address", "")
	isCompanyType := isOrganizationCategory(renterType)
	if isCompanyType {
		createReq.CompanyName = strings.TrimSpace(record["renter_company_name"])
		createReq.RegistrationNumber = strings.TrimSpace(record["renter_registration_number"])
		createReq.ContactPersonName = strings.TrimSpace(record["renter_contact_person"])
		createReq.LegalForm = importLegalForm(ctx, record, renterType, result, "renter_legal_form")
		createReq.TaxNumber = importRenterTaxNumber(ctx, record, result, "renter_tax_number")
	} else {
		createReq.FirstName = strings.TrimSpace(record["renter_first_name"])
		createReq.LastName = strings.TrimSpace(record["renter_last_name"])
	}

	response, err := p.renterService.CreateRenterProfile(ctx, createReq, tenantID, userID)
	if err != nil {
		if errors.Is(err, rentalServices.ErrDuplicateEmail) {
			return domain.ID{}, fmt.Errorf("failed to create renter: email %s already belongs to a renter with a different name", email)
		}
		return domain.ID{}, fmt.Errorf("failed to create renter: %w", err)
	}

	// Persist legacy_renter_id into renters.metadata so the payment pre-processor
	// can look up this MAAGI renter by its legacy ID without DB access.
	if legacyRenterID := strings.TrimSpace(record["legacy_renter_id"]); legacyRenterID != "" {
		p.persistRenterMetadata(ctx, response.RenterProfile.ID, legacyRenterID)
	}

	// Auto-verify the renter for legacy imports (required for lease creation)
	verifyReq := rentalServices.VerifyRenterRequest{
		Notes: "Auto-verified during legacy import",
	}
	_, verifyErr := p.renterService.VerifyRenter(ctx, response.RenterProfile.ID, verifyReq, tenantID, userID)
	if verifyErr != nil {
		// Log but don't fail - renter is created, just not verified
		fmt.Printf("[LegacyComboImport] Warning: failed to auto-verify renter %s: %v\n", response.RenterProfile.ID, verifyErr)
	}

	// Cache the mapping using the original cache key
	if hasContactKey {
		p.cacheMutex.Lock()
		p.renterCache[cacheKey] = response.RenterProfile.ID
		if legacyKey != "" {
			p.renterCache[legacyKey] = response.RenterProfile.ID
		}
		p.cacheMutex.Unlock()
	}

	return response.RenterProfile.ID, nil
}

// createEngagementsForProperty creates engagements for a property row.
// If an explicit engagement_type column is provided, only those types are created.
// Otherwise, the types are auto-derived from property_status and owner_tax_id.
func (p *LegacyComboImportProcessor) createEngagementsForProperty(
	ctx context.Context,
	record map[string]string,
	ownerID, propertyID domain.ID,
	tenantID, userID domain.ID,
	result *importDomain.ProcessResult,
) {
	currency := strings.TrimSpace(record["lease_currency"])
	if currency == "" {
		currency = "XOF"
	}
	rentalSpec := parseCommissionSpec(record, "rental_commission_rate", currency)
	taxSpec := parseCommissionSpec(record, "tax_commission_rate", currency)

	// Determine the target status for rental engagements based on property_status.
	// Terminated or inactive properties get a closed engagement (history is preserved but
	// the engagement is not active). Sales and tax engagements are unaffected by this rule.
	propertyStatus := strings.ToLower(strings.TrimSpace(record["property_status"]))
	rentalTargetStatus := engagementDomain.EngagementStatusActive
	if propertyStatus == "terminated" || propertyStatus == "inactive" {
		rentalTargetStatus = engagementDomain.EngagementStatusClosed
	}

	explicitTypes := parseEngagementTypes(record)
	if explicitTypes != nil {
		// Explicit engagement types specified — create only these
		if explicitTypes["rental"] {
			rentalEngagementID := p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeRental, tenantID, userID, nil, rentalTargetStatus)
			if rentalEngagementID != nil {
				result.Metadata["engagement_id"] = rentalEngagementID.String()
				p.noteEngagementCommission(*rentalEngagementID, rentalSpec)
			}
		}
		if explicitTypes["tax"] {
			taxEngagementID := p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeTax, tenantID, userID, nil, engagementDomain.EngagementStatusActive)
			if taxEngagementID != nil {
				result.Metadata["tax_engagement_id"] = taxEngagementID.String()
				p.noteEngagementCommission(*taxEngagementID, taxSpec)
			}
		}
		if explicitTypes["sales"] {
			salesEngagementID := p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeSales, tenantID, userID, nil, engagementDomain.EngagementStatusActive)
			if salesEngagementID != nil {
				result.Metadata["sales_engagement_id"] = salesEngagementID.String()
			}
		}
		// The owner's tax number goes to its tax profile whatever the engagements.
		p.recordOwnerTaxProfile(ctx, record, ownerID, tenantID, userID, result)
		return
	}

	// Auto-derive engagement types (legacy behavior)
	if propertyStatus == "sold" {
		salesEngagementID := p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeSales, tenantID, userID, nil, engagementDomain.EngagementStatusActive)
		if salesEngagementID != nil {
			result.Metadata["sales_engagement_id"] = salesEngagementID.String()
		}
	} else {
		rentalEngagementID := p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeRental, tenantID, userID, nil, rentalTargetStatus)
		if rentalEngagementID != nil {
			result.Metadata["engagement_id"] = rentalEngagementID.String()
			p.noteEngagementCommission(*rentalEngagementID, rentalSpec)
		}
	}

	// Tax engagement and tax account when owner has a tax ID.
	// Tax engagements are independent of property occupancy and always activate normally.
	if taxID := strings.TrimSpace(record["owner_tax_id"]); taxID != "" {
		taxEngagementID := p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeTax, tenantID, userID, nil, engagementDomain.EngagementStatusActive)
		if taxEngagementID != nil {
			result.Metadata["tax_engagement_id"] = taxEngagementID.String()
			p.noteEngagementCommission(*taxEngagementID, taxSpec)
		}

		taxAccountID := p.ensurePropertyTaxAccountExists(ctx, ownerID, taxID, tenantID, userID)
		if taxAccountID != nil {
			result.Metadata["tax_account_id"] = taxAccountID.String()
		}
	}
}

// ensureEngagementExists finds or creates an engagement for the given property/owner/type.
// Returns nil if the engagement service is not configured (nil-safe).
// commissionRate is optional — pass nil to use the service default.
// targetStatus controls the post-creation state: EngagementStatusActive (normal path) or
// EngagementStatusClosed (used for terminated/inactive properties so history is preserved
// without marking the engagement active). If an engagement already exists in the database
// (found by GetByPropertyAndType) it is returned as-is regardless of targetStatus — we do
// not flip the status of pre-existing data on re-import.
func (p *LegacyComboImportProcessor) ensureEngagementExists(
	ctx context.Context,
	ownerID, propertyID domain.ID,
	engType engagementDomain.EngagementType,
	tenantID, userID domain.ID,
	commissionRate *float64,
	targetStatus engagementDomain.EngagementStatus,
) *domain.ID {
	if p.engagementService == nil {
		return nil
	}

	cacheKey := fmt.Sprintf("%s:%s:%s", ownerID.String(), propertyID.String(), engType.String())

	// Check cache first
	p.cacheMutex.RLock()
	if id, ok := p.engagementCache[cacheKey]; ok {
		p.cacheMutex.RUnlock()
		return &id
	}
	p.cacheMutex.RUnlock()

	// Try to find an existing engagement (any status — idempotency guard).
	// If one already exists we leave it untouched; the bug fix only applies to fresh creations.
	resp, err := p.engagementService.GetByPropertyAndType(ctx, tenantID, propertyID, engType.String())
	if err == nil && resp != nil {
		p.cacheMutex.Lock()
		p.engagementCache[cacheKey] = resp.ID
		p.cacheMutex.Unlock()
		return &resp.ID
	}

	// Create a new engagement (starts in draft)
	createReq := engagementServices.CreateEngagementRequest{
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		EngagementType: engType.String(),
		CommissionRate: commissionRate,
	}
	createResp, createErr := p.engagementService.CreateEngagement(ctx, tenantID, userID, createReq)
	if createErr != nil {
		fmt.Printf("[LegacyComboImport] Warning: failed to create %s engagement for property %s: %v\n",
			engType, propertyID, createErr)
		return nil
	}

	// Transition the draft engagement to the desired target status.
	switch targetStatus {
	case engagementDomain.EngagementStatusActive:
		// The import opens the owner's account itself (name, contact, commission rate, status).
		activateResp, activateErr := p.engagementService.ActivateEngagement(engagementServices.WithoutOwnerAccountOpening(ctx), tenantID, createResp.ID, userID)
		if activateErr != nil {
			fmt.Printf("[LegacyComboImport] Warning: failed to activate engagement %s: %v\n", createResp.ID, activateErr)
			// Still return the draft engagement ID so downstream steps can reference it.
			p.cacheMutex.Lock()
			p.engagementCache[cacheKey] = createResp.ID
			p.cacheMutex.Unlock()
			return &createResp.ID
		}
		p.cacheMutex.Lock()
		p.engagementCache[cacheKey] = activateResp.ID
		p.cacheMutex.Unlock()
		fmt.Printf("[LegacyComboImport] Created and activated %s engagement %s for property %s\n",
			engType, activateResp.ID, propertyID)
		return &activateResp.ID

	case engagementDomain.EngagementStatusClosed:
		closeResp, closeErr := p.engagementService.CloseEngagement(ctx, tenantID, createResp.ID, userID)
		if closeErr != nil {
			fmt.Printf("[LegacyComboImport] Warning: failed to close engagement %s (property_status=terminated/inactive): %v\n", createResp.ID, closeErr)
			// Still return the draft engagement ID.
			p.cacheMutex.Lock()
			p.engagementCache[cacheKey] = createResp.ID
			p.cacheMutex.Unlock()
			return &createResp.ID
		}
		p.cacheMutex.Lock()
		p.engagementCache[cacheKey] = closeResp.ID
		p.cacheMutex.Unlock()
		fmt.Printf("[LegacyComboImport] Created and closed %s engagement %s for property %s (property_status=terminated/inactive)\n",
			engType, closeResp.ID, propertyID)
		return &closeResp.ID

	default:
		fmt.Printf("[LegacyComboImport] Warning: unexpected targetStatus %q for %s engagement %s — leaving in draft\n",
			targetStatus, engType, createResp.ID)
		p.cacheMutex.Lock()
		p.engagementCache[cacheKey] = createResp.ID
		p.cacheMutex.Unlock()
		return &createResp.ID
	}
}

// createLease creates a new lease
// createLease builds and submits the CreateLeaseRequest, returning the new lease ID,
// any non-fatal warnings (e.g. fee-parse failures, schedule generation issues) keyed by
// warning name, and any fatal error that aborts the row.
//
// When options.DryRun is true, no lease is created. Instead, a synthetic lease ID
// is minted to describe what WOULD be created.
// The result is recorded on result.WouldCreate["lease"] (result may be nil).
func (p *LegacyComboImportProcessor) createLease(
	ctx context.Context,
	record map[string]string,
	propertyID domain.ID,
	unitID *domain.ID,
	renterID, ownerID domain.ID,
	tenantID, userID domain.ID,
	isHistorical bool,
	engagementID *domain.ID,
	options importDomain.ProcessOptions,
	result *importDomain.ProcessResult,
) (domain.ID, map[string]interface{}, error) {
	if p.leaseService == nil {
		return domain.ID{}, nil, fmt.Errorf("lease service not configured")
	}

	warnings := map[string]interface{}{}

	currency := strings.TrimSpace(record["lease_currency"])
	if currency == "" {
		currency = "XOF"
	}

	monthlyRent, _ := strconv.ParseInt(strings.TrimSpace(record["lease_monthly_rent"]), 10, 64)
	securityDeposit, _ := strconv.ParseInt(strings.TrimSpace(record["lease_security_deposit"]), 10, 64)

	dateFormat := "2006-01-02"
	startDateStr := strings.TrimSpace(record["lease_start_date"])
	endDateStr := strings.TrimSpace(record["lease_end_date"])

	var startDate, endDate time.Time
	var parseErr error

	// Parse start date
	if startDateStr != "" {
		startDate, parseErr = time.Parse(dateFormat, startDateStr)
		if parseErr != nil {
			// Try alternative formats
			for _, format := range []string{"02/01/2006", "01/02/2006", "2006/01/02"} {
				if startDate, parseErr = time.Parse(format, startDateStr); parseErr == nil {
					break
				}
			}
		}
	}

	// If start date is still zero, default to a year ago for historical data
	if startDate.IsZero() && isHistorical {
		startDate = time.Now().AddDate(-1, 0, 0)
	} else if startDate.IsZero() {
		startDate = time.Now()
	}

	// Parse end date
	if endDateStr != "" {
		endDate, parseErr = time.Parse(dateFormat, endDateStr)
		if parseErr != nil {
			for _, format := range []string{"02/01/2006", "01/02/2006", "2006/01/02"} {
				if endDate, parseErr = time.Parse(format, endDateStr); parseErr == nil {
					break
				}
			}
		}
	}

	// If end date is still zero, calculate based on context
	if endDate.IsZero() {
		if isHistorical {
			// Historical lease with no end date - assume it ended before now
			// Default to start date + 1 year or today, whichever is earlier
			calculatedEnd := startDate.AddDate(1, 0, 0)
			if calculatedEnd.After(time.Now()) {
				endDate = time.Now().AddDate(0, 0, -1) // Yesterday
			} else {
				endDate = calculatedEnd
			}
		} else {
			// Active lease - default to 1 year from start
			endDate = startDate.AddDate(1, 0, 0)
		}
	}

	// Safety check: ensure end date is after start date (legacy data may have gaps)
	if !endDate.After(startDate) {
		endDate = startDate.AddDate(0, 0, 1) // Nudge to start + 1 day
	}

	leaseStatusStr := strings.ToLower(strings.TrimSpace(record["lease_status"]))
	if leaseStatusStr == "" {
		leaseStatusStr = "active"
	}

	// Map string status to domain status
	var leaseStatus rentalDomain.LeaseStatus
	switch leaseStatusStr {
	case "active":
		leaseStatus = rentalDomain.LeaseStatusActive
	case "expired":
		leaseStatus = rentalDomain.LeaseStatusExpired
	case "terminated":
		leaseStatus = rentalDomain.LeaseStatusTerminated
	case "cancelled":
		leaseStatus = rentalDomain.LeaseStatusCancelled
	case "renewed":
		leaseStatus = rentalDomain.LeaseStatusRenewed
	case "pending":
		leaseStatus = rentalDomain.LeaseStatusPending
	case "draft":
		leaseStatus = rentalDomain.LeaseStatusDraft
	default:
		leaseStatus = rentalDomain.LeaseStatusActive
	}

	// Trust the CSV lease_status as authoritative during import.
	// Many real-world leases have past end dates but remain active (auto-renewed, rolling contracts).

	// Parse payment day (default 1)
	paymentDay := 1
	if paymentDayStr := strings.TrimSpace(record["lease_payment_day"]); paymentDayStr != "" {
		if pd, err := strconv.Atoi(paymentDayStr); err == nil && pd >= 1 && pd <= 31 {
			paymentDay = pd
		}
	}

	// Parse auto renewal
	autoRenewal := false
	if autoRenewalStr := strings.ToLower(strings.TrimSpace(record["lease_auto_renewal"])); autoRenewalStr == "true" || autoRenewalStr == "yes" || autoRenewalStr == "1" {
		autoRenewal = true
	}

	// Parse utilities included (comma-separated list)
	var utilitiesIncluded []string
	if utilitiesStr := strings.TrimSpace(record["lease_utilities_included"]); utilitiesStr != "" {
		for _, util := range strings.Split(utilitiesStr, ",") {
			util = strings.TrimSpace(util)
			if util != "" {
				utilitiesIncluded = append(utilitiesIncluded, util)
			}
		}
	}

	createReq := rentalServices.CreateLeaseRequest{
		PropertyID:                &propertyID,
		UnitID:                    unitID,
		EngagementID:              engagementID,
		RenterID:                  &renterID,
		MonthlyRent:               domain.Money{Amount: monthlyRent, Currency: currency},
		SecurityDeposit:           domain.Money{Amount: securityDeposit, Currency: currency},
		DepositCustody:            importedDepositCustody(record),
		StartDate:                 startDate,
		EndDate:                   endDate,
		Status:                    leaseStatus,
		SkipVerification:          true, // Import bypasses renter verification
		SuppressPaymentGeneration: options.SkipPaymentSchedule,
		GenerateScheduleFromDate:  options.GenerateScheduleFromDate,
		SuppressScheduleEvents:    true, // Bulk backfill — don't fire a per-payment event/WS broadcast for every generated row (68k rows would flood NATS).
		ImportGrandfathered:       true, // Legacy import — activation gate relaxes signed_at + first-payment checks (F5)
		LeaseTerms: &rentalDomain.LeaseTerms{
			PaymentDay:        paymentDay,
			GracePeriodDays:   5,
			AutoRenewal:       autoRenewal,
			UtilitiesIncluded: utilitiesIncluded,
			MaxOccupants:      1, // Default for legacy imports
		},
		// Phase 2: sparse cadence + first-payment override from CSV (nil when
		// no cadence columns were populated → inherits tenant defaults).
		Settings: ParseCadenceOverride(record),
	}

	// Parse one-time and recurring fees; surface parse errors as non-fatal warnings.
	if oneTimeFeeStr := strings.TrimSpace(record["lease_one_time_fees"]); oneTimeFeeStr != "" {
		if createReq.RentalConditions == nil {
			createReq.RentalConditions = &rentalDomain.RentalConditions{}
		}
		oneTimeFees, err := ParseOneTimeFees(oneTimeFeeStr, currency)
		if err != nil {
			warnings["warning_one_time_fees"] = fmt.Sprintf(
				"failed to parse lease_one_time_fees=%q: %v (lease created without one-time fees)", oneTimeFeeStr, err)
		} else if len(oneTimeFees) > 0 {
			createReq.RentalConditions.Fees.OneTimeFees = oneTimeFees
		}
	}
	if recurringFeeStr := strings.TrimSpace(record["lease_recurring_fees"]); recurringFeeStr != "" {
		if createReq.RentalConditions == nil {
			createReq.RentalConditions = &rentalDomain.RentalConditions{}
		}
		recurringFees, err := ParseRecurringFees(recurringFeeStr, currency)
		if err != nil {
			warnings["warning_recurring_fees"] = fmt.Sprintf(
				"failed to parse lease_recurring_fees=%q: %v (lease created without recurring fees)", recurringFeeStr, err)
		} else if len(recurringFees) > 0 {
			createReq.RentalConditions.Fees.RecurringFees = recurringFees
		}
	}

	// Dry-run short-circuit: build a preview instead of persisting.
	if options.DryRun {
		syntheticLeaseID := domain.NewID()

		if result != nil {
			markWouldCreate(result, "lease", syntheticLeaseID, map[string]interface{}{
				"lease_id":     syntheticLeaseID.String(),
				"monthly_rent": monthlyRent,
				"currency":     currency,
				"start_date":   startDate.Format("2006-01-02"),
				"end_date":     endDate.Format("2006-01-02"),
				"status":       leaseStatus,
			})
		}

		fmt.Printf("[LegacyComboImport] DryRun: would create lease (synthetic=%s)\n",
			syntheticLeaseID.String())
		return syntheticLeaseID, warnings, nil
	}

	fmt.Printf("[LegacyComboImport] Creating lease: property=%s, renter=%s, rent=%d, start=%s, end=%s, status=%s\n",
		propertyID.String(), renterID.String(), monthlyRent, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), leaseStatus)

	// Import-only dup guard: refuse a second lease for the same (renter, unit)
	// whose dates overlap an already-imported lease. The operational overlap
	// check in lease_service.go skips terminated/expired/cancelled leases on
	// purpose (so units can be re-leased after move-out); that exemption lets
	// legacy CSVs silently load duplicates marked as terminated. Error message
	// contains "already exists" so the SkipDuplicates handler upstream treats
	// this as ProcessingErrorDuplicate.
	if unitID != nil && !renterID.IsEmpty() {
		existing, lookupErr := p.leaseService.GetLeasesByUnit(ctx, *unitID, tenantID)
		if lookupErr != nil {
			return domain.ID{}, warnings, fmt.Errorf("failed to check existing leases for unit: %w", lookupErr)
		}
		for _, lease := range existing {
			if lease.RenterID == nil || *lease.RenterID != renterID {
				continue
			}
			if lease.OverlapsWith(startDate, endDate) {
				return domain.ID{}, warnings, fmt.Errorf(
					"lease already exists for renter %s on unit %s with overlapping period %s to %s (existing lease %s, status %s, %s to %s)",
					renterID.String(), unitID.String(),
					startDate.Format("2006-01-02"), endDate.Format("2006-01-02"),
					lease.ID.String(), lease.Status,
					lease.StartDate.Format("2006-01-02"), lease.EndDate.Format("2006-01-02"),
				)
			}
		}
	}

	withholding, wErr := importedRentWithholding(record, startDate)
	if wErr != nil {
		return domain.ID{}, warnings, wErr
	}
	createReq.RentWithholding = withholding

	response, withholdingWarning, err := createLeaseWithWithholding(ctx, p.leaseService, createReq, tenantID, userID)
	if withholdingWarning != "" {
		warnings[warningRentWithholding] = withholdingWarning
	}
	if err != nil {
		fmt.Printf("[LegacyComboImport] Lease creation failed: %v\n", err)
		return domain.ID{}, warnings, fmt.Errorf("failed to create lease: %w", err)
	}

	fmt.Printf("[LegacyComboImport] Lease created successfully: %s\n", response.Lease.ID.String())

	return response.Lease.ID, warnings, nil
}

// sameProfileName applies sameRenterName to an existing renter profile.
func sameProfileName(rowKeys []string, rp *rentalDomain.RenterProfile) bool {
	deref := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	return sameRenterName(rowKeys, deref(rp.FirstName), deref(rp.LastName), deref(rp.CompanyName))
}

// placeholderTaken reports whether a generated placeholder email already
// belongs to a renter (two renters without an email can share a phone).
func (p *LegacyComboImportProcessor) placeholderTaken(ctx context.Context, tenantID domain.ID, email string) bool {
	res, err := p.renterService.SearchRenterProfiles(ctx, rentalDomain.RenterSearchCriteria{TenantID: tenantID, Email: &email})
	return err == nil && res != nil && len(res.RenterProfiles) > 0
}

// importedDepositCustody reads the optional deposit_custody column. Blank or
// unknown leaves it to the agency's default holder (the lease service applies it).
func importedDepositCustody(record map[string]string) rentalDomain.DepositCustody {
	c := rentalDomain.DepositCustody(strings.ToLower(strings.TrimSpace(record["deposit_custody"])))
	if c.IsValid() {
		return c
	}
	return ""
}
