package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CreateTaxAccount creates a new tax account with proper tenant separation
func (s *ConsolidatedTaxService) CreateTaxAccount(ctx context.Context, req CreateTaxAccountRequest, userID, tenantID sharedDomain.ID) (*TaxAccountResponse, error) {
	// Validate tenant access (ensure user belongs to tenant)
	if tenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant ID is required for multi-tenant operation")
	}

	// Check for existing tax account for this property
	existing, _ := s.store.Tax.GetTaxAccountByProperty(ctx, req.PropertyID, tenantID)
	if existing != nil {
		return nil, fmt.Errorf("tax account already exists for property")
	}

	// Create new tax account
	account, err := domain.NewTaxAccount(
		req.PropertyID,
		req.OwnerID,
		tenantID,
		userID,
		req.TaxIdentifier,
		req.Country,
		req.PaymentSchedule,
		req.YearlyTaxAmount,
		req.CurrentTaxYear,
		req.PropertyManagerID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create tax account: %w", err)
	}

	// Set optional fields
	if req.TaxJurisdiction != nil {
		account.TaxJurisdiction = *req.TaxJurisdiction
	}
	if req.LocalTaxCode != nil {
		account.LocalTaxCode = *req.LocalTaxCode
	}

	// Save to repository and publish events in a transaction
	if err = s.store.CreateTaxAccountWithEvents(ctx, account); err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	return s.mapTaxAccountToResponse(account), nil
}

// GetTaxAccount retrieves a tax account with tenant validation
func (s *ConsolidatedTaxService) GetTaxAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*TaxAccountResponse, error) {
	account, err := s.store.Tax.GetTaxAccountByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tax account: %w", err)
	}

	return s.mapTaxAccountToResponse(account), nil
}

// ListTaxAccountsByOwner retrieves all tax accounts for an owner with optional property manager filtering
func (s *ConsolidatedTaxService) ListTaxAccountsByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID, propertyManagerID *sharedDomain.ID, limit, offset int) ([]*TaxAccountResponse, int64, error) {
	var accounts []*domain.TaxAccount
	var total int64
	var err error

	if propertyManagerID != nil {
		// Property manager accessing owner's accounts - validate access
		accounts, total, err = s.store.Tax.ListTaxAccountsByPropertyManager(ctx, *propertyManagerID, tenantID, limit, offset)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to list tax accounts for property manager: %w", err)
		}

		// Filter to only include accounts for the specified owner
		var filteredAccounts []*domain.TaxAccount
		for _, account := range accounts {
			if account.OwnerID == ownerID {
				filteredAccounts = append(filteredAccounts, account)
			}
		}
		accounts = filteredAccounts
		total = int64(len(accounts))
	} else {
		// Direct owner access
		accounts, total, err = s.store.Tax.ListTaxAccountsByOwner(ctx, ownerID, tenantID, limit, offset)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to list tax accounts for owner: %w", err)
		}
	}

	responses := make([]*TaxAccountResponse, len(accounts))
	for i, account := range accounts {
		responses[i] = s.mapTaxAccountToResponse(account)
	}

	return responses, total, nil
}

// AssignPropertyManager assigns a property manager to tax accounts
func (s *ConsolidatedTaxService) AssignPropertyManager(ctx context.Context, taxAccountID, propertyManagerID, tenantID, userID sharedDomain.ID) error {
	account, err := s.store.Tax.GetTaxAccountByID(ctx, taxAccountID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get tax account: %w", err)
	}

	if err := account.AssignPropertyManager(propertyManagerID, userID); err != nil {
		return fmt.Errorf("failed to assign property manager: %w", err)
	}

	// Update account and publish event in a transaction
	event := domain.NewPropertyManagerTaxAccessGrantedEvent(
		propertyManagerID,
		account.OwnerID,
		tenantID,
		userID,
		[]sharedDomain.ID{taxAccountID},
		[]sharedDomain.ID{account.PropertyID},
		"full",
	)

	if err = s.store.UpdateTaxAccountWithEvent(ctx, account, &event); err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	return nil
}

// CreatePropertyTaxAssessment creates a new property tax assessment with tenant validation
func (s *ConsolidatedTaxService) CreatePropertyTaxAssessment(ctx context.Context, req CreatePropertyTaxAssessmentRequest, userID, tenantID sharedDomain.ID) (*PropertyTaxAssessmentResponse, error) {
	// Validate tenant access to tax account
	taxAccount, err := s.store.Tax.GetTaxAccountByID(ctx, req.TaxAccountID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tax account: %w", err)
	}

	// Verify property matches tax account
	if taxAccount.PropertyID != req.PropertyID {
		return nil, fmt.Errorf("property ID does not match tax account")
	}

	// Create assessment
	assessment, err := domain.NewPropertyTaxAssessment(
		req.TaxAccountID,
		req.PropertyID,
		tenantID,
		userID,
		req.AssessmentNumber,
		req.TaxYear,
		req.TaxPeriod,
		req.AssessedValue,
		req.TaxRate,
		req.TaxAuthority,
		req.AssessmentDate,
		req.IssuedDate,
		req.DueDate,
		req.OwnerID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create assessment: %w", err)
	}

	// Set optional fields
	assessment.TaxAuthorityReference = req.TaxAuthorityReference
	assessment.TaxJurisdiction = req.TaxJurisdiction
	assessment.PropertyTaxID = req.PropertyTaxID
	assessment.DelinquentDate = req.DelinquentDate
	assessment.PropertyType = req.PropertyType
	assessment.PropertyUse = req.PropertyUse
	assessment.LandArea = req.LandArea
	assessment.BuildingArea = req.BuildingArea
	assessment.Notes = req.Notes
	assessment.Metadata = req.Metadata

	// Publish domain event
	event := domain.NewPropertyTaxAssessmentCreatedEvent(
		req.TaxAccountID,
		assessment.ID,
		req.PropertyID,
		tenantID,
		userID,
		req.AssessmentNumber,
		req.TaxYear,
		req.TaxPeriod,
		req.AssessedValue,
		assessment.TaxAmount,
		req.TaxRate,
		req.DueDate,
		req.TaxAuthority,
		req.OwnerID,
	)

	// Save assessment and publish event in a transaction
	if err = s.store.CreateAssessmentWithEvent(ctx, assessment, &event); err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	return s.mapPropertyTaxAssessmentToResponse(assessment), nil
}

// GetPropertyTaxAssessment retrieves a property tax assessment with tenant validation
func (s *ConsolidatedTaxService) GetPropertyTaxAssessment(ctx context.Context, id, tenantID sharedDomain.ID) (*PropertyTaxAssessmentResponse, error) {
	assessment, err := s.store.Tax.GetPropertyTaxAssessmentByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get assessment: %w", err)
	}

	return s.mapPropertyTaxAssessmentToResponse(assessment), nil
}

// ListPropertyTaxAssessmentsByOwner retrieves assessments for an owner (with property manager filtering)
func (s *ConsolidatedTaxService) ListPropertyTaxAssessmentsByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID, propertyManagerID *sharedDomain.ID, limit, offset int) ([]*PropertyTaxAssessmentResponse, int64, error) {
	var assessments []*domain.PropertyTaxAssessment
	var total int64
	var err error

	if propertyManagerID != nil {
		// Property manager access
		assessments, total, err = s.store.Tax.ListPropertyTaxAssessmentsByPropertyManager(ctx, *propertyManagerID, tenantID, limit, offset)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to list assessments for property manager: %w", err)
		}

		// Filter by owner
		var filteredAssessments []*domain.PropertyTaxAssessment
		for _, assessment := range assessments {
			if assessment.OwnerID != nil && *assessment.OwnerID == ownerID {
				filteredAssessments = append(filteredAssessments, assessment)
			}
		}
		assessments = filteredAssessments
		total = int64(len(assessments))
	} else {
		// Direct owner access
		assessments, total, err = s.store.Tax.ListPropertyTaxAssessmentsByOwner(ctx, ownerID, tenantID, limit, offset)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to list assessments for owner: %w", err)
		}
	}

	responses := make([]*PropertyTaxAssessmentResponse, len(assessments))
	for i, assessment := range assessments {
		responses[i] = s.mapPropertyTaxAssessmentToResponse(assessment)
	}

	return responses, total, nil
}

// GetPropertyManagerDashboard retrieves comprehensive dashboard for property manager
func (s *ConsolidatedTaxService) GetPropertyManagerDashboard(ctx context.Context, propertyManagerID, tenantID sharedDomain.ID) (*PropertyManagerDashboardResponse, error) {
	// Get overall dashboard summary
	summary, err := s.store.Tax.GetPropertyManagerTaxDashboard(ctx, propertyManagerID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get dashboard summary: %w", err)
	}

	// Get tax accounts managed by this property manager
	accounts, _, err := s.store.Tax.ListTaxAccountsByPropertyManager(ctx, propertyManagerID, tenantID, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get managed accounts: %w", err)
	}

	// Build owner summaries
	ownerSummaries := make(map[sharedDomain.ID]*OwnerTaxSummary)
	currentYear := time.Now().Year()

	for _, account := range accounts {
		if _, exists := ownerSummaries[account.OwnerID]; !exists {
			ownerSummaries[account.OwnerID] = &OwnerTaxSummary{
				OwnerID: account.OwnerID,
			}
		}

		// Get tax summary for this owner
		ownerTaxSummary, err := s.store.Tax.GetOwnerTaxSummary(ctx, account.OwnerID, tenantID, &propertyManagerID, currentYear)
		if err == nil {
			summary := ownerSummaries[account.OwnerID]
			summary.TotalAssessed = ownerTaxSummary["total_assessed"].(int64)
			summary.TotalPaid = ownerTaxSummary["total_paid"].(int64)
			summary.TotalOwed = ownerTaxSummary["total_owed"].(int64)
			summary.PropertyCount = ownerTaxSummary["property_count"].(int)
			summary.OverdueCount = ownerTaxSummary["overdue_count"].(int)
			summary.ComplianceScore = ownerTaxSummary["compliance_score"].(float64)
		}
	}

	// Convert map to slice
	var ownerSummariesSlice []OwnerTaxSummary
	for _, summary := range ownerSummaries {
		ownerSummariesSlice = append(ownerSummariesSlice, *summary)
	}

	return &PropertyManagerDashboardResponse{
		TotalOwners:        summary["total_owners"].(int),
		TotalProperties:    summary["total_properties"].(int),
		TotalAssessments:   summary["total_assessments"].(int),
		TotalOutstanding:   summary["total_outstanding"].(int64),
		TotalOverdue:       summary["total_overdue"].(int64),
		OverdueAssessments: summary["overdue_assessments"].(int),
		AverageCompliance:  summary["average_compliance"].(float64),
		UpcomingPayments:   summary["upcoming_payments"].(int),
		OwnerSummaries:     ownerSummariesSlice,
	}, nil
}

// FindTaxAccountByIdentifier looks up a tax account by its tax identifier (NCC)
func (s *ConsolidatedTaxService) FindTaxAccountByIdentifier(ctx context.Context, identifier string) (*domain.TaxAccount, error) {
	return s.store.Tax.FindByTaxIdentifier(ctx, identifier)
}
