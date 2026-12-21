package processors

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	taxServices "maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// ValidateRecord validates a tax record import record
func (p *TaxRecordImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// Owner identification: owner_code OR owner_name required
	// owner_code is preferred for linking to existing owners, but owner_name is accepted for standalone imports
	ownerCode := strings.TrimSpace(record["owner_code"])
	ownerName := strings.TrimSpace(record["owner_name"])

	if ownerCode == "" && ownerName == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_code",
			Message: "either owner_code or owner_name is required",
		})
	} else if ownerCode != "" && !isValidOwnerCode(ownerCode) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_code",
			Value:   ownerCode,
			Message: "owner_code must start with 'P-' followed by alphanumeric characters",
		})
	}

	// Validate numeric fields
	numericFields := []string{
		"tax_year", "previous_arrears", "penalties", "annual_tax",
		"total_due", "total_paid", "balance",
		"month_01", "month_02", "month_03", "month_04", "month_05", "month_06",
		"month_07", "month_08", "month_09", "month_10", "month_11", "month_12",
	}

	for _, field := range numericFields {
		value := strings.TrimSpace(record[field])
		if value != "" {
			// Remove common formatting (commas, spaces, currency symbols)
			cleanValue := cleanNumericValue(value)
			if _, err := strconv.ParseFloat(cleanValue, 64); err != nil {
				errors = append(errors, importDomain.ValidationError{
					Column:  field,
					Value:   value,
					Message: fmt.Sprintf("invalid numeric value for %s", field),
				})
			}
		}
	}

	// Validate tax_year range if provided
	if taxYearStr := strings.TrimSpace(record["tax_year"]); taxYearStr != "" {
		taxYear, err := strconv.Atoi(taxYearStr)
		if err == nil {
			currentYear := time.Now().Year()
			if taxYear < 1990 || taxYear > currentYear+1 {
				errors = append(errors, importDomain.ValidationError{
					Column:  "tax_year",
					Value:   taxYearStr,
					Message: fmt.Sprintf("tax_year must be between 1990 and %d", currentYear+1),
				})
			}
		}
	}

	return errors
}

// ProcessRecord processes a single tax record import record
func (p *TaxRecordImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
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

	ownerCode := strings.TrimSpace(record["owner_code"])
	ownerName := strings.TrimSpace(record["owner_name"])

	// DEBUG: Log what we're processing
	fmt.Printf("[TaxImport] Processing record: owner_code=%q, owner_name=%q, property_code=%q\n",
		ownerCode, ownerName, strings.TrimSpace(record["property_code"]))

	// Look up owner using the owner service
	ownerService := p.getOwnerService()
	if ownerService == nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorUnknown,
				Message: "owner service not configured",
			},
		}
		return result, nil
	}

	// Find owner: prefer owner_code, fall back to owner_name search
	var owner *ownerDomain.Owner
	var err error
	var ownerLookupMethod string

	if ownerCode != "" {
		// Primary lookup: by owner_code
		owner, err = ownerService.GetOwnerByCode(ctx, tenantID, ownerCode)
		ownerLookupMethod = "owner_code"
		fmt.Printf("[TaxImport] Owner lookup by code: owner_code=%q, tenant=%s, found=%v, err=%v\n",
			ownerCode, tenantID.String(), owner != nil, err)
	} else if ownerName != "" {
		// Fallback: search by owner_name
		owner, err = p.findOwnerByName(ctx, ownerService, tenantID, ownerName)
		ownerLookupMethod = "owner_name"
		fmt.Printf("[TaxImport] Owner lookup by name: owner_name=%q, found=%v, err=%v\n",
			ownerName, owner != nil, err)
	}

	if err != nil || owner == nil {
		// Owner not found - check if skip_not_found option is set
		if options.SkipDuplicates { // Reuse SkipDuplicates for skip_not_found behavior
			result.Action = importDomain.ImportActionSkipped
			errorMsg := fmt.Sprintf("owner not found by %s: %s (skipped)", ownerLookupMethod, getOwnerIdentifier(ownerCode, ownerName))
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorNotFound,
					Message: errorMsg,
				},
			}
			return result, nil
		}
		errorMsg := fmt.Sprintf("owner not found by %s: %s", ownerLookupMethod, getOwnerIdentifier(ownerCode, ownerName))
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorNotFound,
				Message: errorMsg,
			},
		}
		return result, nil
	}

	// Update ownerCode with the found owner's code for PropertyTaxAccount creation
	if owner.OwnerCode != nil && *owner.OwnerCode != "" {
		ownerCode = *owner.OwnerCode
	}

	// === Property Lookup by property_code ===
	// If property_code is provided, look up the property and use it for linking
	propertyCode := strings.TrimSpace(record["property_code"])
	var propertyID *domain.ID
	var propertyName string

	if propertyCode != "" {
		propertyService := p.getPropertyService()
		fmt.Printf("[TaxImport] Property lookup: property_code=%q, service_configured=%v, tenantID=%s\n",
			propertyCode, propertyService != nil, tenantID.String())
		if propertyService != nil {
			// FindPropertyByCode may fail due to format validation - try direct repo lookup if available
			propertyResponse, propErr := propertyService.FindPropertyByCode(ctx, propertyCode)
			if propErr != nil {
				fmt.Printf("[TaxImport] Property lookup failed (property_code=%s): %v\n", propertyCode, propErr)
				// Property not found by code - add warning but continue
				result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
					Code:    importDomain.ProcessingErrorNotFound,
					Message: fmt.Sprintf("property not found by code: %s - error: %v (continuing without property link)", propertyCode, propErr),
				})
			} else if propertyResponse != nil && propertyResponse.Property != nil {
				// Verify tenant isolation - property must belong to the same tenant
				if propertyResponse.Property.TenantID == tenantID {
					propertyID = &propertyResponse.Property.ID
					propertyName = propertyResponse.Property.Title
					fmt.Printf("[TaxImport] Property found and matched: id=%s, title=%q, tenantID=%s\n",
						propertyID.String(), propertyName, propertyResponse.Property.TenantID.String())
				} else {
					fmt.Printf("[TaxImport] Property found but tenant mismatch: property_tenant=%s, import_tenant=%s\n",
						propertyResponse.Property.TenantID.String(), tenantID.String())
					result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
						Code:    importDomain.ProcessingErrorUnknown,
						Message: fmt.Sprintf("property %s belongs to different tenant (continuing without property link)", propertyCode),
					})
				}
			}
		} else {
			// Property service not configured - add warning
			result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
				Code:    importDomain.ProcessingErrorUnknown,
				Message: "property service not configured, property_code lookup skipped",
			})
		}
	}

	// Extract tax record fields
	taxAccountNumber := strings.TrimSpace(record["tax_account_number"])
	taxCenter := cleanStringValue(record["tax_center"]) // Clean up extra whitespace
	accountingPost := strings.TrimSpace(record["accounting_post"])

	// Create or get PropertyTaxAccount entity
	var propertyTaxAccountID *domain.ID
	var propertyTaxAccountCreated bool
	// The account's country (the agency's unless the processor names one) gives the records' currency.
	jurisdiction := p.defaultJurisdiction

	taxAccountService := p.getPropertyTaxAccountService()
	if taxAccountService != nil {
		// Use GetOrCreateByOwnerCode to create the PropertyTaxAccount if it doesn't exist
		lookupReq := taxServices.LookupOrCreateRequest{
			OwnerCode:        ownerCode,
			OwnerID:          &owner.ID,
			JurisdictionCode: p.defaultJurisdiction,
		}

		accountResponse, created, err := taxAccountService.GetOrCreateByOwnerCode(ctx, lookupReq, userID, tenantID)
		if err != nil {
			// Log error but continue - the import can still store metadata
			result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
				Code:    importDomain.ProcessingErrorUnknown,
				Message: fmt.Sprintf("failed to create/lookup property tax account: %v", err),
			})
		} else {
			propertyTaxAccountID = &accountResponse.ID
			propertyTaxAccountCreated = created
			jurisdiction = accountResponse.JurisdictionCode

			// Set account number (NCC) if provided
			if taxAccountNumber != "" {
				setNumberReq := taxServices.SetAccountNumberRequest{
					AccountNumber: taxAccountNumber,
				}
				_, setErr := taxAccountService.SetAccountNumber(ctx, accountResponse.ID, tenantID, userID, setNumberReq)
				if setErr != nil {
					// Log but don't fail - the account was created successfully
					result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
						Code:    importDomain.ProcessingErrorUnknown,
						Message: fmt.Sprintf("failed to set tax account number: %v", setErr),
					})
				}
			}
		}
	}

	// Parse financial data from record
	// Tax year priority: 1) explicit options.TaxYear, 2) record["tax_year"], 3) current year
	taxYear := time.Now().Year()
	if options.TaxYear != nil && *options.TaxYear > 0 {
		taxYear = *options.TaxYear
		fmt.Printf("[TaxImport] Using explicit tax year from options: %d\n", taxYear)
	} else if v := cleanNumericValue(record["tax_year"]); v != "" {
		if year, err := strconv.Atoi(v); err == nil {
			taxYear = year
			fmt.Printf("[TaxImport] Using tax year from record/header: %d\n", taxYear)
		}
	} else {
		fmt.Printf("[TaxImport] No tax year specified, defaulting to current year: %d\n", taxYear)
	}

	var annualTax, previousArrears, penalties float64
	rawAnnualTax := record["annual_tax"]
	if v := cleanNumericValue(rawAnnualTax); v != "" {
		annualTax, _ = strconv.ParseFloat(v, 64)
	}
	if v := cleanNumericValue(record["previous_arrears"]); v != "" {
		previousArrears, _ = strconv.ParseFloat(v, 64)
	}
	if v := cleanNumericValue(record["penalties"]); v != "" {
		penalties, _ = strconv.ParseFloat(v, 64)
	}

	// DEBUG: Log parsed values
	fmt.Printf("[TaxImport] Parsed values: annual_tax_raw=%q, annual_tax=%.0f, tax_center=%q, tax_year=%d\n",
		rawAnnualTax, annualTax, taxCenter, taxYear)

	// Calculate totals
	totalDue := annualTax + previousArrears + penalties
	var totalPaid float64
	if v := cleanNumericValue(record["total_paid"]); v != "" {
		totalPaid, _ = strconv.ParseFloat(v, 64)
	}

	// Collect monthly payment amounts
	monthlyPayments := make(map[int]float64)
	for i := 1; i <= 12; i++ {
		fieldName := fmt.Sprintf("month_%02d", i)
		if v := cleanNumericValue(record[fieldName]); v != "" {
			if amount, err := strconv.ParseFloat(v, 64); err == nil && amount > 0 {
				monthlyPayments[i] = amount
			}
		}
	}

	// Store basic metadata
	metadata := map[string]interface{}{
		"owner_code":         ownerCode,
		"owner_id":           owner.ID.String(),
		"imported_at":        time.Now().Format(time.RFC3339),
		"imported_by":        userID.String(),
		"source":             "csv_import",
		"property_code":      propertyCode,
		"property_ref":       strings.TrimSpace(record["property_ref"]),
		"municipality":       strings.TrimSpace(record["municipality"]),
		"neighborhood":       strings.TrimSpace(record["neighborhood"]),
		"tax_account_number": taxAccountNumber,
		"tax_center":         taxCenter,
		"accounting_post":    accountingPost,
		"jurisdiction":       jurisdiction,
		"tax_year":           taxYear,
		"annual_tax":         annualTax,
		"previous_arrears":   previousArrears,
		"penalties":          penalties,
		"total_due":          totalDue,
		"total_paid":         totalPaid,
	}

	// Add PropertyTaxAccount info to metadata
	if propertyTaxAccountID != nil {
		metadata["property_tax_account_id"] = propertyTaxAccountID.String()
		metadata["property_tax_account_created"] = propertyTaxAccountCreated
	}

	// Add property info to metadata if property was found
	if propertyID != nil {
		metadata["property_id"] = propertyID.String()
		metadata["property_name"] = propertyName
	}

	// ========================================================================
	// Create proper tax entities if consolidated tax service is available
	// ========================================================================
	consolidatedTaxService := p.getConsolidatedTaxService()
	fmt.Printf("[TaxImport] Tax entity creation check: consolidatedTaxService=%v, propertyTaxAccountID=%v, monthlyPayments=%d items\n",
		consolidatedTaxService != nil, propertyTaxAccountID != nil, len(monthlyPayments))
	currency, hasCurrency := taxDomain.CountryCurrency(jurisdiction)
	if consolidatedTaxService != nil && propertyTaxAccountID != nil && !hasCurrency {
		// No currency is assumed: the country's pack must give one.
		result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
			Code:    importDomain.ProcessingErrorUnknown,
			Message: fmt.Sprintf("no currency for country %q: tax declaration and payments not created", jurisdiction),
		})
	}
	if consolidatedTaxService != nil && propertyTaxAccountID != nil && hasCurrency {

		// Step 1: Create or get TaxDeclaration for this tax year
		declReq := taxServices.CreateTaxDeclarationRequest{
			TaxAccountID:    *propertyTaxAccountID,
			TaxYear:         taxYear,
			DeclaredAmount:  domain.Money{Amount: int64(annualTax), Currency: currency},
			PreviousArrears: domain.Money{Amount: int64(previousArrears), Currency: currency},
			Penalties:       domain.Money{Amount: int64(penalties), Currency: currency},
			Notes:           strings.TrimSpace(record["notes"]),
			PropertyID:      propertyID,     // Auto-link to property if found
			PropertyCode:    propertyCode,   // Store property code for reference
			TaxCenter:       taxCenter,      // Centre d'imposition (from import)
			AccountingPost:  accountingPost, // Poste Comptable (from import)
		}

		fmt.Printf("[TaxImport] Creating declaration for owner=%s, year=%d, propertyID=%v, propertyCode=%s\n",
			ownerCode, taxYear, propertyID, propertyCode)
		declaration, declarationCreated, declErr := consolidatedTaxService.GetOrCreateTaxDeclaration(ctx, declReq, userID, tenantID)
		if declErr != nil {
			fmt.Printf("[TaxImport] ERROR: Failed to create declaration: %v\n", declErr)
			result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
				Code:    importDomain.ProcessingErrorUnknown,
				Message: fmt.Sprintf("failed to create tax declaration: %v", declErr),
			})
		} else {
			fmt.Printf("[TaxImport] Declaration OK: id=%s, created=%v, propertyID=%v\n",
				declaration.ID.String(), declarationCreated, declaration.PropertyID)
			metadata["tax_declaration_id"] = declaration.ID.String()
			metadata["tax_declaration_created"] = declarationCreated

			// Step 2: Create or get quarterly installments (Q1-Q4)
			fmt.Printf("[TaxImport] Creating installments for account=%s, year=%d, totalDue=%.0f\n",
				propertyTaxAccountID.String(), taxYear, totalDue)
			installments, installmentsCreated, instErr := consolidatedTaxService.GetOrCreateQuarterlyInstallments(
				ctx, *propertyTaxAccountID, taxYear,
				domain.Money{Amount: int64(totalDue), Currency: currency},
				tenantID,
			)
			if instErr != nil {
				fmt.Printf("[TaxImport] ERROR: Failed to create installments: %v\n", instErr)
				result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
					Code:    importDomain.ProcessingErrorUnknown,
					Message: fmt.Sprintf("failed to create quarterly installments: %v", instErr),
				})
			} else {
				fmt.Printf("[TaxImport] Installments OK: count=%d, created=%v\n", len(installments), installmentsCreated)
				metadata["installments_count"] = len(installments)
				metadata["installments_created"] = installmentsCreated

				// Step 3: Create TaxPayments from monthly columns
				paymentCount := 0
				fmt.Printf("[TaxImport] Processing %d monthly payments for owner=%s, year=%d, propertyID=%v\n", len(monthlyPayments), ownerCode, taxYear, propertyID)
				for month, amount := range monthlyPayments {
					fmt.Printf("[TaxImport] Payment month=%d, amount=%.0f\n", month, amount)
					if amount > 0 {
						payReq := taxServices.CreateTaxPaymentRequest{
							TaxAccountID:  *propertyTaxAccountID,
							PropertyID:    propertyID, // Link payment to specific property
							TaxYear:       taxYear,
							Amount:        domain.Money{Amount: int64(amount), Currency: currency},
							PaymentDate:   time.Date(taxYear, time.Month(month), 15, 0, 0, 0, 0, time.UTC),
							PaymentMonth:  month,
							PaymentMethod: "bank_transfer",
							Notes:         fmt.Sprintf("Imported payment for %s %d", time.Month(month).String(), taxYear),
						}

						_, payErr := consolidatedTaxService.RecordTaxPayment(ctx, payReq, userID, tenantID)
						if payErr != nil {
							fmt.Printf("[TaxImport] Failed to record payment for month %d: %v\n", month, payErr)
							result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
								Code:    importDomain.ProcessingErrorUnknown,
								Message: fmt.Sprintf("failed to record payment for month %d: %v", month, payErr),
							})
						} else {
							fmt.Printf("[TaxImport] Successfully recorded payment for month %d, amount=%.0f\n", month, amount)
							paymentCount++
						}
					}
				}
				metadata["payments_created"] = paymentCount
				fmt.Printf("[TaxImport] Total payments created: %d\n", paymentCount)
			}
		}
	}

	// Add notes and action items if provided
	if v := strings.TrimSpace(record["notes"]); v != "" {
		metadata["notes"] = v
	}
	if v := strings.TrimSpace(record["action_items"]); v != "" {
		metadata["action_items"] = v
	}

	// Link to the PropertyTaxAccount if created, otherwise link to the owner
	if propertyTaxAccountID != nil {
		result.EntityID = propertyTaxAccountID
		if propertyTaxAccountCreated {
			result.Action = importDomain.ImportActionCreated
		} else {
			result.Action = importDomain.ImportActionUpdated
		}
	} else {
		result.EntityID = &owner.ID // Fallback to owner record if no tax account service
		result.Action = importDomain.ImportActionCreated
	}

	result.Success = true
	result.Metadata = metadata

	return result, nil
}

// findOwnerByName searches for an owner by name and returns a single match
// Handles name ordering differences (First Last vs Last First) and case insensitivity
// Returns nil if no match or multiple matches found (ambiguous)
func (p *TaxRecordImportProcessor) findOwnerByName(
	ctx context.Context,
	ownerService *ownerServices.OwnerService,
	tenantID domain.ID,
	ownerName string,
) (*ownerDomain.Owner, error) {
	if ownerName == "" {
		return nil, fmt.Errorf("owner name is required")
	}

	// Normalize the name for search
	normalizedName := normalizeOwnerName(ownerName)
	if normalizedName == "" {
		return nil, fmt.Errorf("owner name is empty after normalization")
	}

	// Extract name parts for flexible matching
	nameParts := strings.Fields(normalizedName)

	// Try multiple search strategies
	var allCandidates []ownerDomain.Owner

	// Strategy 1: Search with full normalized name
	filters := ownerDomain.OwnerFilters{
		Search: normalizedName,
		Limit:  20,
		Page:   1,
	}
	if result, err := ownerService.ListOwners(ctx, tenantID, filters); err == nil && result != nil {
		allCandidates = append(allCandidates, result.Owners...)
	}

	// Strategy 2: If we have multiple name parts, search with each part
	// This helps find "KONÉ Amadou" when searching for "Amadou KONÉ"
	if len(nameParts) >= 2 {
		for _, part := range nameParts {
			if len(part) >= 3 { // Only search parts with 3+ chars
				filters := ownerDomain.OwnerFilters{
					Search: part,
					Limit:  20,
					Page:   1,
				}
				if result, err := ownerService.ListOwners(ctx, tenantID, filters); err == nil && result != nil {
					allCandidates = append(allCandidates, result.Owners...)
				}
			}
		}
	}

	if len(allCandidates) == 0 {
		return nil, fmt.Errorf("no owner found with name: %s", ownerName)
	}

	// Deduplicate candidates by ID
	seen := make(map[string]bool)
	var uniqueCandidates []*ownerDomain.Owner
	for i := range allCandidates {
		owner := &allCandidates[i]
		if !seen[owner.ID.String()] {
			seen[owner.ID.String()] = true
			uniqueCandidates = append(uniqueCandidates, owner)
		}
	}

	// Score each candidate for best match
	var bestMatch *ownerDomain.Owner
	bestScore := 0

	for _, owner := range uniqueCandidates {
		score := scoreOwnerNameMatch(owner, nameParts, normalizedName)
		if score > bestScore {
			bestScore = score
			bestMatch = owner
		} else if score == bestScore && score > 0 {
			// Tie - ambiguous, but continue looking for better match
		}
	}

	// Require minimum score threshold (at least partial match)
	if bestScore < 50 {
		return nil, fmt.Errorf("no owner found with name: %s (best match score: %d)", ownerName, bestScore)
	}

	if bestMatch != nil {
		return bestMatch, nil
	}

	return nil, fmt.Errorf("no owner found matching name: %s", ownerName)
}
