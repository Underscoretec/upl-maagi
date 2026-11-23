package processors

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	importDomain "maagi/internal/modules/import/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ProcessRecord processes a single combo import record
func (p *LegacyComboImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{
		Success:  false,
		Action:   importDomain.ImportActionFailed,
		Metadata: make(map[string]interface{}),
	}

	// Debug: Show first record's keys to diagnose header mapping issues
	if p.processedCount < 3 {
		p.processedCount++
		keys := make([]string, 0, len(record))
		for k := range record {
			keys = append(keys, k)
		}
		showKeys := keys
		if len(showKeys) > 15 {
			showKeys = showKeys[:15]
		}
		fmt.Printf("[LegacyComboImport] Record %d keys (%d total): %v\n", p.processedCount, len(keys), showKeys)
		fmt.Printf("[LegacyComboImport] Record %d: legacy_owner_id=%q, owner_email=%q, owner_phone=%q\n",
			p.processedCount, record["legacy_owner_id"], record["owner_email"], record["owner_phone"])
	}

	// Validate record first
	validationErrors := p.ValidateRecord(ctx, record)
	if len(validationErrors) > 0 {
		// Log first few validation failures for debugging
		legacyID := strings.TrimSpace(record["legacy_owner_id"])
		fmt.Printf("[LegacyComboImport] Validation failed for owner=%s: %v\n", legacyID, validationErrors)
		result.ValidationErrors = validationErrors
		return result, nil
	}

	// Skip processing if validate-only mode
	if options.ValidateOnly {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	rowType := p.DetectRowType(record)
	result.Metadata["row_type"] = string(rowType)

	// Debug: Log row type detection
	legacyOwnerID := strings.TrimSpace(record["legacy_owner_id"])
	legacyPropertyID := strings.TrimSpace(record["legacy_property_id"])
	renterPhone := strings.TrimSpace(record["renter_phone"])
	renterEmail := strings.TrimSpace(record["renter_email"])
	renterFirstName := strings.TrimSpace(record["renter_first_name"])
	renterLastName := strings.TrimSpace(record["renter_last_name"])
	renterCompany := strings.TrimSpace(record["renter_company_name"])
	leaseStatus := strings.TrimSpace(record["lease_status"])
	if renterPhone != "" || leaseStatus != "" || renterEmail != "" {
		fmt.Printf("[LegacyComboImport] Row detected as %s: owner=%s, property=%s, phone=%s, email=%s, name=%s %s, company=%s, status=%s\n",
			rowType, legacyOwnerID, legacyPropertyID, renterPhone, renterEmail, renterFirstName, renterLastName, renterCompany, leaseStatus)
	}

	// Process based on row type
	switch rowType {
	case RowTypeOwnerOnly:
		return p.processOwnerOnly(ctx, record, tenantID, userID, options)
	case RowTypePropertyOnly:
		return p.processPropertyOnly(ctx, record, tenantID, userID, options)
	case RowTypeRenterOnly:
		return p.processRenterOnly(ctx, record, tenantID, userID, options)
	case RowTypeFullLease:
		return p.processFullLease(ctx, record, tenantID, userID, options, false)
	case RowTypeHistorical:
		return p.processFullLease(ctx, record, tenantID, userID, options, true)
	case RowTypeUnknown:
		// Empty/unknown rows are skipped gracefully for legacy imports
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		result.Metadata["skip_reason"] = "empty row - no identifiers"
		return result, nil
	default:
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorValidation,
				Message: "unable to process row: unknown row type",
			},
		}
		return result, nil
	}
}

// processOwnerOnly processes an owner-only row
func (p *LegacyComboImportProcessor) processOwnerOnly(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{
		Success:  false,
		Action:   importDomain.ImportActionFailed,
		Metadata: make(map[string]interface{}),
	}

	ownerID, err := p.ensureOwnerExists(ctx, record, tenantID, userID, options, result)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: err.Error()},
		}
		return result, nil
	}

	// For owner-only rows there are no engagements yet; the account defaults to
	// "active" which is the correct behaviour for a newly onboarded owner.
	if !options.DryRun {
		p.ensureOwnerAccountExists(ctx, ownerID, record, tenantID, userID, result)
	}

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &ownerID
	result.Metadata["entity_type"] = "owner"
	result.Metadata["legacy_owner_id"] = record["legacy_owner_id"]

	return result, nil
}

// processPropertyOnly processes a property-only row (with owner creation)
func (p *LegacyComboImportProcessor) processPropertyOnly(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{
		Success:  false,
		Action:   importDomain.ImportActionFailed,
		Metadata: make(map[string]interface{}),
	}

	// Ensure owner exists
	ownerID, err := p.ensureOwnerExists(ctx, record, tenantID, userID, options, result)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("owner creation failed: %v", err)},
		}
		return result, nil
	}

	// Create property
	propertyID, unitID, err := p.ensurePropertyAndUnitExist(ctx, record, ownerID, tenantID, userID, options, result)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("property creation failed: %v", err)},
		}
		return result, nil
	}

	// Create engagements based on property status and available data (non-blocking).
	// Guarded like processFullLease's Phase-2.5 block + ensureOwnerAccountExists below:
	// these helpers persist (engagements and now the engagement-scope commission rule),
	// so a dry-run must not run them (see the Phase-2.5 note in processFullLease).
	if !options.DryRun {
		p.createEngagementsForProperty(ctx, record, ownerID, propertyID, tenantID, userID, result)
	}

	// Create owner financial account AFTER engagements so the engagement-state check
	// sees the correct active-engagement count and sets account status correctly.
	if !options.DryRun {
		p.ensureOwnerAccountExists(ctx, ownerID, record, tenantID, userID, result)
	}

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &propertyID
	result.Metadata["entity_type"] = "property"
	result.Metadata["legacy_property_id"] = record["legacy_property_id"]
	result.Metadata["owner_id"] = ownerID.String()
	if unitID != nil {
		result.Metadata["unit_id"] = unitID.String()
	}

	return result, nil
}

// processRenterOnly processes a renter-only row (no lease)
func (p *LegacyComboImportProcessor) processRenterOnly(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{
		Success:  false,
		Action:   importDomain.ImportActionFailed,
		Metadata: make(map[string]interface{}),
	}

	renterID, err := p.ensureRenterExists(ctx, record, tenantID, userID, options, result)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: err.Error()},
		}
		return result, nil
	}

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &renterID
	result.Metadata["entity_type"] = "renter"
	result.Metadata["renter_phone"] = record["renter_phone"]

	return result, nil
}

// processFullLease processes a full lease row (creates all entities)
func (p *LegacyComboImportProcessor) processFullLease(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
	isHistorical bool,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{
		Success:  false,
		Action:   importDomain.ImportActionFailed,
		Metadata: make(map[string]interface{}),
	}

	// Phase 1: Ensure owner exists
	ownerID, err := p.ensureOwnerExists(ctx, record, tenantID, userID, options, result)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("owner creation failed: %v", err)},
		}
		return result, nil
	}
	result.Metadata["owner_id"] = ownerID.String()

	// Phase 2: Ensure property and unit exist
	propertyID, unitID, err := p.ensurePropertyAndUnitExist(ctx, record, ownerID, tenantID, userID, options, result)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("property/unit creation failed: %v", err)},
		}
		return result, nil
	}
	result.Metadata["property_id"] = propertyID.String()
	if unitID != nil {
		result.Metadata["unit_id"] = unitID.String()
	}

	// Phase 2.5: Ensure engagements and tax accounts exist (non-blocking, idempotent)
	// These run BEFORE renter/lease creation so they succeed even on re-import when
	// renter/lease already exist and would cause duplicate errors.
	//
	// SKIPPED entirely in DryRun mode — these helpers persist to the DB
	// without a dry-run branch of their own. Without this guard, a dry-run
	// would create real engagement + tax_account rows. Observed bug
	// 2026-05-16: dry-run on a tenant populated the financial ledger.

	commissionCurrency := strings.TrimSpace(record["lease_currency"])
	if commissionCurrency == "" {
		commissionCurrency = "XOF"
	}
	rentalSpec := parseCommissionSpec(record, "rental_commission_rate", commissionCurrency)
	taxSpec := parseCommissionSpec(record, "tax_commission_rate", commissionCurrency)

	// Determine the target status for rental engagements based on property_status.
	// Terminated or inactive properties get a closed engagement (history is preserved but
	// the engagement is not active). Sales and tax engagements are unaffected by this rule.
	fullLeasePropertyStatus := strings.ToLower(strings.TrimSpace(record["property_status"]))
	fullLeaseRentalTargetStatus := engagementDomain.EngagementStatusActive
	if fullLeasePropertyStatus == "terminated" || fullLeasePropertyStatus == "inactive" {
		fullLeaseRentalTargetStatus = engagementDomain.EngagementStatusClosed
	}

	var engagementID *domain.ID
	if !options.DryRun {
		explicitTypes := parseEngagementTypes(record)
		if explicitTypes != nil {
			// Explicit engagement types — create only what the CSV specifies
			if explicitTypes["rental"] {
				engagementID = p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeRental, tenantID, userID, nil, fullLeaseRentalTargetStatus)
				if engagementID != nil {
					result.Metadata["engagement_id"] = engagementID.String()
					p.noteEngagementCommission(*engagementID, rentalSpec)
				}
			}
			if explicitTypes["tax"] {
				taxEngagementID := p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeTax, tenantID, userID, nil, engagementDomain.EngagementStatusActive)
				if taxEngagementID != nil {
					result.Metadata["tax_engagement_id"] = taxEngagementID.String()
					p.noteEngagementCommission(*taxEngagementID, taxSpec)
				}
				if taxID := strings.TrimSpace(record["owner_tax_id"]); taxID != "" {
					taxAccountID := p.ensurePropertyTaxAccountExists(ctx, ownerID, taxID, tenantID, userID)
					if taxAccountID != nil {
						result.Metadata["tax_account_id"] = taxAccountID.String()
					}
				}
			}
			if explicitTypes["sales"] {
				salesEngagementID := p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeSales, tenantID, userID, nil, engagementDomain.EngagementStatusActive)
				if salesEngagementID != nil {
					result.Metadata["sales_engagement_id"] = salesEngagementID.String()
				}
			}
		} else {
			// Auto-derive engagement types (legacy behavior)
			engagementID = p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeRental, tenantID, userID, nil, fullLeaseRentalTargetStatus)
			if engagementID != nil {
				result.Metadata["engagement_id"] = engagementID.String()
				p.noteEngagementCommission(*engagementID, rentalSpec)
			}

			if taxID := strings.TrimSpace(record["owner_tax_id"]); taxID != "" {
				// Tax engagements are independent of property occupancy and always activate normally.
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

			if fullLeasePropertyStatus == "sold" {
				salesEngagementID := p.ensureEngagementExists(ctx, ownerID, propertyID, engagementDomain.EngagementTypeSales, tenantID, userID, nil, engagementDomain.EngagementStatusActive)
				if salesEngagementID != nil {
					result.Metadata["sales_engagement_id"] = salesEngagementID.String()
				}
			}
		}
	} // end of !options.DryRun guard for Phase 2.5

	// Create owner financial account AFTER engagements (Phase 2.5) so the
	// engagement-state check in ensureOwnerAccountExists sees the correct count.
	if !options.DryRun {
		p.ensureOwnerAccountExists(ctx, ownerID, record, tenantID, userID, result)
	}

	// Phase 3: Ensure renter exists
	renterID, err := p.ensureRenterExists(ctx, record, tenantID, userID, options, result)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("renter creation failed: %v", err)},
		}
		return result, nil
	}
	result.Metadata["renter_id"] = renterID.String()

	// Track renter-to-lease-status for PostProcess (mark renters with no active leases as "former")
	leaseStatusStr := strings.ToLower(strings.TrimSpace(record["lease_status"]))
	if leaseStatusStr == "" {
		leaseStatusStr = "active"
	}
	isActiveLease := leaseStatusStr == "active"
	fmt.Printf("[LegacyComboImport] Tracking renter %s lease_status=%s isActive=%v mapSize=%d\n",
		renterID.String(), leaseStatusStr, isActiveLease, len(p.renterHasActiveLease))
	p.cacheMutex.Lock()
	if isActiveLease {
		p.renterHasActiveLease[renterID] = true
	} else if _, exists := p.renterHasActiveLease[renterID]; !exists {
		p.renterHasActiveLease[renterID] = false
	}
	p.cacheMutex.Unlock()

	// Phase 4: Create lease
	fmt.Printf("[LegacyComboImport] Phase 4: Creating lease for property=%s, renter=%s, isHistorical=%v\n",
		propertyID.String(), renterID.String(), isHistorical)
	leaseID, leaseWarnings, err := p.createLease(ctx, record, propertyID, unitID, renterID, ownerID, tenantID, userID, isHistorical, engagementID, options, result)
	if err != nil {
		fmt.Printf("[LegacyComboImport] Lease creation error: %v\n", err)
		// Check for duplicate active lease
		if options.SkipDuplicates && (strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "already leased")) {
			result.Action = importDomain.ImportActionSkipped
			result.ProcessingErrors = []importDomain.ProcessingError{
				{Code: importDomain.ProcessingErrorDuplicate, Message: err.Error()},
			}
			return result, nil
		}
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("lease creation failed: %v", err)},
		}
		return result, nil
	}
	// Merge any non-fatal warnings from lease creation into result metadata.
	for k, v := range leaseWarnings {
		result.Metadata[k] = v
	}

	// Phase 5: Create renter financial account (non-blocking).
	// SKIPPED in DryRun mode — CreateRenterAccount persists to the ledger
	// without a dry-run branch. Without this guard, a dry-run would create
	// real renter_account rows. Bug observed 2026-05-16.
	if p.renterAccountService != nil && !options.DryRun {
		currency := strings.TrimSpace(record["lease_currency"])
		if currency == "" {
			currency = "XOF"
		}

		// Parse security deposit
		var securityDeposit domain.Money
		if depositStr := strings.TrimSpace(record["lease_security_deposit"]); depositStr != "" {
			if depositVal, parseErr := strconv.ParseInt(depositStr, 10, 64); parseErr == nil {
				securityDeposit = domain.Money{Amount: depositVal, Currency: currency}
			}
		}

		// Build display name with company-type awareness: companies/associations/
		// governments store their identity in renter_company_name; first_name+last_name
		// is blank for them. Without this branch, the renter_account row gets a blank
		// renter_name and the Account Ledger UI shows an empty name. Bug observed in
		// Butler Homes prod (2026-05-16).
		renterType := strings.ToLower(strings.TrimSpace(record["renter_type"]))
		var renterName string
		if renterType == "company" || renterType == "association" || renterType == "government" {
			renterName = strings.TrimSpace(record["renter_company_name"])
		}
		if renterName == "" {
			fn := strings.TrimSpace(record["renter_first_name"])
			ln := strings.TrimSpace(record["renter_last_name"])
			renterName = strings.TrimSpace(fn + " " + ln)
		}

		// The lease was just created in this job's GORM tx, so the renter-account
		// service's pgx billing-mode reader can't see it. Pass the mode we created
		// it with (invoice when payment-schedule generation is suppressed, i.e.
		// invoice-first) as an internal-only hint so the account lands in the
		// correct mode and the invoice-first ledger poster actually posts.
		billingModeHint := string(rentalDomain.BillingModeSchedule)
		if options.SkipPaymentSchedule {
			billingModeHint = string(rentalDomain.BillingModeInvoice)
		}
		renterAccountReq := financialServices.CreateRenterAccountRequest{
			RenterID:        renterID,
			LeaseID:         leaseID,
			PropertyID:      propertyID,
			OwnerID:         ownerID,
			UnitID:          unitID,
			EngagementID:    engagementID,
			SecurityDeposit: securityDeposit,
			Currency:        currency,
			RenterName:      renterName,
			RenterEmail:     strings.TrimSpace(record["renter_email"]),
			RenterPhone:     strings.TrimSpace(record["renter_phone"]),
			BillingModeHint: billingModeHint,
		}
		renterAccountResp, renterAccountErr := p.renterAccountService.CreateRenterAccount(ctx, renterAccountReq, tenantID, userID)
		if renterAccountErr != nil {
			fmt.Printf("[LegacyComboImport] Warning: failed to create RenterAccount for renter %s, lease %s: %v\n", renterID, leaseID, renterAccountErr)
			result.Metadata["warning_renter_account"] = fmt.Sprintf(
				"renter_id=%s lease_id=%s: %v", renterID, leaseID, renterAccountErr)
		} else if renterAccountResp != nil && renterAccountResp.Account != nil {
			fmt.Printf("[LegacyComboImport] Created RenterAccount %s for renter %s, lease %s\n", renterAccountResp.Account.ID, renterID, leaseID)
			result.Metadata["renter_account_id"] = renterAccountResp.Account.ID.String()

			// For terminated/expired leases, transition account to settled status
			if !isActiveLease {
				accountID := renterAccountResp.Account.ID
				if _, settleErr := p.renterAccountService.InitiateSettlement(ctx, accountID, tenantID, time.Now().UTC()); settleErr != nil {
					fmt.Printf("[LegacyComboImport] Warning: failed to initiate settlement for RenterAccount %s: %v\n", accountID, settleErr)
				} else if _, completeErr := p.renterAccountService.CompleteSettlement(ctx, accountID, tenantID); completeErr != nil {
					fmt.Printf("[LegacyComboImport] Warning: failed to complete settlement for RenterAccount %s: %v\n", accountID, completeErr)
				}
			}
		}
	}

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &leaseID
	result.Metadata["entity_type"] = "lease"
	result.Metadata["lease_id"] = leaseID.String()
	result.Metadata["is_historical"] = isHistorical

	// Persist legacy identifiers into leases.metadata. legacy_unit_id and the
	// source unit_number are written PER-LEASE (not per-unit) because the
	// customer's legacy data has many-to-one relationships between legacy unit
	// IDs and physical units — see persistLeaseMetadata for the rationale.
	legacyLeaseID := strings.TrimSpace(record["legacy_lease_id"])
	legacyLeaseNumber := strings.TrimSpace(record["legacy_lease_number"])
	legacyUnitID := strings.TrimSpace(record["legacy_unit_id"])
	sourceUnitNumber := strings.TrimSpace(record["unit_number"])
	if legacyLeaseID != "" {
		result.Metadata["legacy_lease_id"] = legacyLeaseID
	}
	if legacyLeaseNumber != "" {
		result.Metadata["legacy_lease_number"] = legacyLeaseNumber
	}
	if legacyUnitID != "" {
		result.Metadata["legacy_unit_id"] = legacyUnitID
	}
	p.persistLeaseMetadata(ctx, leaseID, legacyLeaseID, legacyLeaseNumber, legacyUnitID, sourceUnitNumber)

	// The commission cell belongs to this lease row: a lease-scope rule keeps it
	// exact even when the engagement's other leases carry different rates.
	if !options.DryRun {
		p.authorLeaseCommission(ctx, leaseID, tenantID, userID, rentalSpec)
	}

	return result, nil
}
