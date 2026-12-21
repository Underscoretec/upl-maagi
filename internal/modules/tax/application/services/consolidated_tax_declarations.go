package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// CreateTaxDeclaration creates a new tax declaration for a tax account and year
func (s *ConsolidatedTaxService) CreateTaxDeclaration(ctx context.Context, req CreateTaxDeclarationRequest, userID, tenantID sharedDomain.ID) (*TaxDeclarationResponse, error) {
	// Generate filing reference
	filingRef := fmt.Sprintf("DECL-%s-%d-%s", tenantID.String()[:8], req.TaxYear, sharedDomain.NewID().String()[:8])

	// Set filing deadline if not provided (default: end of year)
	filingDeadline := req.FilingDeadline
	if filingDeadline.IsZero() {
		filingDeadline = time.Date(req.TaxYear, 12, 31, 23, 59, 59, 0, time.UTC)
	}

	// Calculate total due: declared amount + previous arrears + penalties
	totalDue := sharedDomain.Money{
		Amount:   req.DeclaredAmount.Amount + req.PreviousArrears.Amount + req.Penalties.Amount,
		Currency: req.DeclaredAmount.Currency,
	}

	// Calculate period dates for the tax year
	periodStart := time.Date(req.TaxYear, time.January, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(req.TaxYear, time.December, 31, 23, 59, 59, 0, time.UTC)
	filingDate := time.Now()

	declaration := &domain.TaxDeclaration{
		TaxAccountID:      req.TaxAccountID,
		PropertyID:        req.PropertyID,
		PropertyCode:      req.PropertyCode,
		TaxCenter:         req.TaxCenter,      // Property-specific tax center
		AccountingPost:    req.AccountingPost, // Property-specific accounting post
		DeclarationNumber: filingRef,          // Use same value as FilingReference
		FilingReference:   filingRef,
		TaxYear:           req.TaxYear,
		PeriodStart:       periodStart,
		PeriodEnd:         periodEnd,
		DeclarationType:   domain.DeclarationTypeAnnual,
		FilingDate:        filingDate,
		FilingDeadline:    filingDeadline,
		Status:            domain.DeclarationStatusAccepted, // Auto-accept for imports
		DeclaredAmount:    req.DeclaredAmount,
		PreviousArrears:   req.PreviousArrears,
		Penalties:         req.Penalties,
		AssessedAmount:    totalDue, // Use total due as assessed amount
		Notes:             req.Notes,
	}
	declaration.ID = sharedDomain.NewID()
	declaration.CreatedAt = time.Now()
	declaration.UpdatedAt = time.Now()
	declaration.CreatedBy = userID
	declaration.TenantID = tenantID

	// Save declaration
	if err := s.store.Declaration.Save(ctx, declaration); err != nil {
		return nil, fmt.Errorf("failed to save tax declaration: %w", err)
	}

	// Create quarterly installments for the declaration
	// This allows tracking payments against Q1-Q4 due dates
	_, err := s.CreateQuarterlyInstallments(ctx, req.TaxAccountID, req.TaxYear, totalDue, tenantID)
	if err != nil {
		// Log but don't fail - declaration was created successfully
		// Installments can be created later if needed
		fmt.Printf("Warning: failed to create quarterly installments for declaration %s: %v\n", declaration.ID, err)
	}

	return s.mapTaxDeclarationToResponse(declaration, sharedDomain.Money{}, totalDue), nil
}

// GetTaxDeclarationByAccountAndYear retrieves a tax declaration by account and year
func (s *ConsolidatedTaxService) GetTaxDeclarationByAccountAndYear(ctx context.Context, accountID sharedDomain.ID, year int, tenantID sharedDomain.ID) (*TaxDeclarationResponse, error) {
	declarations, err := s.store.Declaration.FindByTaxAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to find declarations: %w", err)
	}

	for _, decl := range declarations {
		if decl.TaxYear == year {
			// Calculate total paid from multiple sources
			totalPaid := sharedDomain.Money{Currency: decl.DeclaredAmount.Currency}

			// 1. Sum from installments (if any)
			installments, _ := s.store.Installment.FindByTaxAccountID(ctx, accountID)
			installmentPaid := int64(0)
			for _, inst := range installments {
				if inst.TaxYear == year {
					installmentPaid += inst.PaidAmount.Amount
				}
			}

			// 2. Sum from direct payments in tax_payments table
			paymentsPaid := int64(0)
			payments, _ := s.store.Payment.FindByTaxAccountID(ctx, accountID)
			for _, payment := range payments {
				if payment.TaxYear == year {
					paymentsPaid += payment.Amount.Amount
				}
			}

			// Use the maximum of the two (to avoid double counting)
			if paymentsPaid > installmentPaid {
				totalPaid.Amount = paymentsPaid
			} else {
				totalPaid.Amount = installmentPaid
			}

			balance := sharedDomain.Money{
				Amount:   decl.AssessedAmount.Amount - totalPaid.Amount,
				Currency: decl.DeclaredAmount.Currency,
			}
			return s.mapTaxDeclarationToResponse(decl, totalPaid, balance), nil
		}
	}

	return nil, fmt.Errorf("declaration not found for account %s year %d", accountID.String(), year)
}

// GetTaxDeclaration retrieves a tax declaration by ID
func (s *ConsolidatedTaxService) GetTaxDeclaration(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) (*TaxDeclarationResponse, error) {
	declaration, err := s.store.Declaration.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find declaration: %w", err)
	}
	if declaration == nil {
		return nil, fmt.Errorf("declaration not found: %s", id.String())
	}

	// Calculate total paid from multiple sources
	totalPaid := sharedDomain.Money{Currency: declaration.DeclaredAmount.Currency}

	// 1. Sum from installments (if any)
	installments, _ := s.store.Installment.FindByTaxAccountID(ctx, declaration.TaxAccountID)
	installmentPaid := int64(0)
	for _, inst := range installments {
		if inst.TaxYear == declaration.TaxYear {
			installmentPaid += inst.PaidAmount.Amount
		}
	}

	// 2. Sum from direct payments in tax_payments table
	paymentsPaid := int64(0)
	payments, _ := s.store.Payment.FindByTaxAccountID(ctx, declaration.TaxAccountID)
	for _, payment := range payments {
		if payment.TaxYear == declaration.TaxYear {
			paymentsPaid += payment.Amount.Amount
		}
	}

	// Use the maximum of the two (to avoid double counting if both are tracked)
	// In most cases, either installments OR payments will have the data, not both
	if paymentsPaid > installmentPaid {
		totalPaid.Amount = paymentsPaid
	} else {
		totalPaid.Amount = installmentPaid
	}

	balance := sharedDomain.Money{
		Amount:   declaration.AssessedAmount.Amount - totalPaid.Amount,
		Currency: declaration.DeclaredAmount.Currency,
	}

	// Get owner info and tax center from PropertyTaxAccount
	var ownerCode, ownerName, ownerSalutation, taxCenter string
	propTaxAccount, err := s.store.Tax.GetPropertyTaxAccountByID(ctx, declaration.TaxAccountID, tenantID)
	if err == nil && propTaxAccount != nil {
		if propTaxAccount.OwnerCode != nil {
			ownerCode = *propTaxAccount.OwnerCode
			ownerName = s.lookupOwnerNameByCode(ctx, tenantID, ownerCode)
			ownerSalutation = s.lookupOwnerSalutationByCode(ctx, tenantID, ownerCode)
		}
		if propTaxAccount.TaxCenter != nil {
			taxCenter = *propTaxAccount.TaxCenter
		}
	}

	// Get property name if property is linked
	var propertyName string
	if declaration.PropertyID != nil {
		propertyName = s.lookupPropertyNameByID(ctx, tenantID, *declaration.PropertyID)
	}

	resp := s.mapTaxDeclarationToResponse(declaration, totalPaid, balance)
	resp.OwnerCode = ownerCode
	resp.OwnerName = ownerName
	resp.OwnerSalutation = ownerSalutation
	resp.TaxCenter = taxCenter
	resp.PropertyName = propertyName
	return resp, nil
}

// GetOrCreateTaxDeclaration gets an existing declaration or creates a new one
// Declarations are unique per: TaxAccountID + TaxYear + PropertyCode (or PropertyID)
// This allows multiple declarations per owner per year (one per property)
func (s *ConsolidatedTaxService) GetOrCreateTaxDeclaration(ctx context.Context, req CreateTaxDeclarationRequest, userID, tenantID sharedDomain.ID) (*TaxDeclarationResponse, bool, error) {
	// Try to find existing declaration by account + year + property
	// This supports owners with multiple properties
	var existing *TaxDeclarationResponse

	// Get all declarations for this account and year
	declarations, err := s.store.Declaration.FindByTaxAccountID(ctx, req.TaxAccountID)
	if err == nil && len(declarations) > 0 {
		for _, decl := range declarations {
			if decl.TaxYear != req.TaxYear {
				continue
			}
			// Match by property_code if provided
			if req.PropertyCode != "" && decl.PropertyCode == req.PropertyCode {
				existing = s.mapTaxDeclarationToResponseBasic(decl)
				break
			}
			// Match by property_id if provided
			if req.PropertyID != nil && decl.PropertyID != nil && *decl.PropertyID == *req.PropertyID {
				existing = s.mapTaxDeclarationToResponseBasic(decl)
				break
			}
			// If no property specified, match any declaration without property for backward compatibility
			if req.PropertyCode == "" && req.PropertyID == nil && decl.PropertyCode == "" && decl.PropertyID == nil {
				existing = s.mapTaxDeclarationToResponseBasic(decl)
				break
			}
		}
	}

	if existing != nil {
		// Update property info if provided and different
		needsUpdate := false
		if req.PropertyID != nil && (existing.PropertyID == nil || *existing.PropertyID != *req.PropertyID) {
			needsUpdate = true
		}
		if req.PropertyCode != "" && existing.PropertyCode != req.PropertyCode {
			needsUpdate = true
		}

		if needsUpdate {
			// Update the existing declaration with property info
			err := s.UpdateDeclarationPropertyLink(ctx, existing.ID, req.PropertyID, req.PropertyCode, tenantID)
			if err != nil {
				fmt.Printf("Warning: failed to update property link on existing declaration %s: %v\n", existing.ID, err)
			} else {
				existing.PropertyID = req.PropertyID
				existing.PropertyCode = req.PropertyCode
				fmt.Printf("[TaxDeclaration] Updated property link: declaration=%s, propertyID=%v, propertyCode=%s\n",
					existing.ID, req.PropertyID, req.PropertyCode)
			}
		}
		return existing, false, nil // Found existing
	}

	// Create new declaration (one per property per year)
	created, err := s.CreateTaxDeclaration(ctx, req, userID, tenantID)
	if err != nil {
		return nil, false, err
	}
	fmt.Printf("[TaxDeclaration] Created new declaration for account=%s, year=%d, propertyCode=%s\n",
		req.TaxAccountID, req.TaxYear, req.PropertyCode)
	return created, true, nil
}

// UpdateDeclarationPropertyLink updates the property link on an existing declaration
func (s *ConsolidatedTaxService) UpdateDeclarationPropertyLink(ctx context.Context, declarationID sharedDomain.ID, propertyID *sharedDomain.ID, propertyCode string, tenantID sharedDomain.ID) error {
	declaration, err := s.store.Declaration.FindByID(ctx, declarationID)
	if err != nil {
		return fmt.Errorf("failed to find declaration: %w", err)
	}
	if declaration == nil {
		return fmt.Errorf("declaration not found: %s", declarationID.String())
	}
	if declaration.TenantID != tenantID {
		return fmt.Errorf("declaration does not belong to tenant")
	}

	// Update property fields
	if propertyID != nil {
		declaration.PropertyID = propertyID
	}
	if propertyCode != "" {
		declaration.PropertyCode = propertyCode
	}
	declaration.UpdatedAt = time.Now()

	return s.store.Declaration.Save(ctx, declaration)
}

// DeleteTaxDeclaration deletes a tax declaration and its associated installments
func (s *ConsolidatedTaxService) DeleteTaxDeclaration(ctx context.Context, id, tenantID sharedDomain.ID) error {
	// First verify the declaration exists and belongs to the tenant
	declaration, err := s.store.Declaration.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find declaration: %w", err)
	}
	if declaration == nil {
		return fmt.Errorf("declaration not found: %s", id.String())
	}
	if declaration.TenantID != tenantID {
		return fmt.Errorf("declaration does not belong to tenant")
	}

	// Delete associated installments first
	installments, err := s.store.Installment.FindByTaxAccountID(ctx, declaration.TaxAccountID)
	if err == nil {
		for _, inst := range installments {
			if inst.TaxYear == declaration.TaxYear {
				_ = s.store.Installment.Delete(ctx, inst.ID) // Ignore errors on installment deletion
			}
		}
	}

	// Delete the declaration
	if err := s.store.Declaration.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete declaration: %w", err)
	}

	return nil
}

// BulkDeleteTaxDeclarations deletes multiple tax declarations
func (s *ConsolidatedTaxService) BulkDeleteTaxDeclarations(ctx context.Context, ids []sharedDomain.ID, tenantID sharedDomain.ID) (int, []error) {
	var deleted int
	var errors []error

	for _, id := range ids {
		if err := s.DeleteTaxDeclaration(ctx, id, tenantID); err != nil {
			errors = append(errors, fmt.Errorf("failed to delete %s: %w", id.String(), err))
		} else {
			deleted++
		}
	}

	return deleted, errors
}

// ListTaxDeclarations returns one page of the Declarations screen: the declarations of a tax
// year that match the filters, ordered by owner, with the number of matches, the per-status
// counts (every filter except status) and the year's tax centres. Filtering, counting and
// paging happen in SQL (ListTaxDeclarationsPage); the payment status rule is
// domain.DeclarationPaymentStatus. The page's installments load in one batch.
func (s *ConsolidatedTaxService) ListTaxDeclarations(ctx context.Context, filters ListTaxDeclarationsFilters, tenantID sharedDomain.ID) (*ListTaxDeclarationsResult, error) {
	if filters.Limit <= 0 {
		filters.Limit = 20
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}
	if filters.Year <= 0 {
		filters.Year = time.Now().Year()
	}
	asOf := filters.AsOf
	if asOf.IsZero() {
		asOf = time.Now()
	}

	page, err := s.store.Declaration.ListPage(ctx, repositories.DeclarationListFilter{
		TenantID:    tenantID,
		Year:        filters.Year,
		AsOf:        asOf,
		Search:      filters.Search,
		Status:      filters.Status,
		Quarter:     filters.Quarter,
		TaxCenter:   filters.TaxCenter,
		LegalStatus: filters.LegalStatus,
		OwnerCode:   filters.OwnerCode,
		Limit:       filters.Limit,
		Offset:      filters.Offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list declarations: %w", err)
	}

	taxCenters, err := s.store.Declaration.ListTaxCenters(ctx, tenantID, filters.Year)
	if err != nil {
		return nil, fmt.Errorf("failed to list tax centers: %w", err)
	}

	accountIDs := make([]sharedDomain.ID, 0, len(page.Rows))
	seen := make(map[sharedDomain.ID]bool, len(page.Rows))
	for _, row := range page.Rows {
		if !seen[row.TaxAccountID] {
			seen[row.TaxAccountID] = true
			accountIDs = append(accountIDs, row.TaxAccountID)
		}
	}
	installmentsByAccount, err := s.store.Installment.FindByTaxAccountsAndYear(ctx, tenantID, filters.Year, accountIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to load installments: %w", err)
	}

	items := make([]*TaxDeclarationWithInstallments, 0, len(page.Rows))
	for _, row := range page.Rows {
		installments := make([]*TaxInstallmentResponse, 0, 4)
		var totalPaid int64
		for _, inst := range installmentsByAccount[row.TaxAccountID] {
			installments = append(installments, s.mapTaxInstallmentToResponse(inst))
			totalPaid += inst.PaidAmount.Amount
		}

		// Masked account number: the number is encrypted at rest, so only its last 4
		// characters are shown, after decryption.
		var accountNumber, accountNumberLast4 string
		hasAccountNumber := len(row.AccountNumberEncrypted) > 0
		if hasAccountNumber {
			acct := &domain.PropertyTaxAccount{AccountNumberEncrypted: row.AccountNumberEncrypted}
			if err := s.store.Tax.DecryptAccountNumber(acct); err == nil {
				accountNumberLast4 = acct.GetAccountNumberLast4()
				accountNumber = acct.GetMaskedAccountNumber()
			} else {
				accountNumber = "****"
			}
		}

		currency := row.DeclaredAmount.Currency
		items = append(items, &TaxDeclarationWithInstallments{
			ID:                    row.ID,
			TaxAccountID:          row.TaxAccountID,
			AccountNumber:         accountNumber,
			HasAccountNumber:      hasAccountNumber,
			AccountNumberLast4:    accountNumberLast4,
			DeclarationNumber:     row.DeclarationNumber,
			FilingReference:       row.FilingReference,
			TaxYear:               row.TaxYear,
			DeclaredAmount:        row.DeclaredAmount,
			PreviousArrears:       row.PreviousArrears,
			Penalties:             row.Penalties,
			TotalDue:              row.AssessedAmount,
			TotalPaid:             sharedDomain.Money{Amount: totalPaid, Currency: currency},
			Balance:               sharedDomain.Money{Amount: row.AssessedAmount.Amount - totalPaid, Currency: currency},
			Status:                row.Status,
			PaymentStatus:         row.PaymentStatus,
			OwnerCode:             row.OwnerCode,
			OwnerName:             row.OwnerName,
			OwnerSalutation:       row.OwnerSalutation,
			OwnerDeclarationCount: row.OwnerDeclarationCount,
			TaxCenter:             row.TaxCenter,
			PropertyID:            row.PropertyID,
			PropertyCode:          row.PropertyCode,
			PropertyName:          row.PropertyName,
			HasLegalProceeding:    row.LegalCaseType != "",
			LegalProceedingType:   row.LegalCaseType,
			Installments:          installments,
			CreatedAt:             row.CreatedAt,
		})
	}

	if taxCenters == nil {
		taxCenters = []string{}
	}
	return &ListTaxDeclarationsResult{
		Items: items,
		Total: page.Total,
		StatusCounts: DeclarationStatusCounts{
			Paid: page.Counts.Paid, Partial: page.Counts.Partial, Due: page.Counts.Due, Overdue: page.Counts.Overdue,
		},
		TaxCenters: taxCenters,
	}, nil
}

// FindTaxDeclarationByNumber looks up a declaration by declaration_number or filing_reference
func (s *ConsolidatedTaxService) FindTaxDeclarationByNumber(ctx context.Context, identifier string) (*domain.TaxDeclaration, error) {
	// Try declaration_number first
	if decl, err := s.store.Declaration.FindByDeclarationNumber(ctx, identifier); err == nil {
		return decl, nil
	}
	// Fallback to filing_reference
	return s.store.Declaration.FindByFilingReference(ctx, identifier)
}
