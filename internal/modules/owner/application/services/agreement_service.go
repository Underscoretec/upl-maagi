package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// AgreementService handles agreement business operations
type AgreementService struct {
	agreementRepo domain.AgreementRepository
	ownerRepo     domain.OwnerRepository
}

// NewAgreementService creates a new agreement service
func NewAgreementService(
	agreementRepo domain.AgreementRepository,
	ownerRepo domain.OwnerRepository,
) *AgreementService {
	return &AgreementService{
		agreementRepo: agreementRepo,
		ownerRepo:     ownerRepo,
	}
}

// CreateAgreement creates a new management agreement
func (s *AgreementService) CreateAgreement(
	ctx context.Context,
	req CreateAgreementRequest,
	userID, tenantID sharedDomain.ID,
) (*AgreementResponse, error) {
	// Validate owner exists and belongs to tenant
	owner, err := s.ownerRepo.GetByID(ctx, tenantID, req.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch owner: %w", err)
	}
	if owner == nil {
		return nil, fmt.Errorf("owner not found")
	}

	// Check if agreement number is unique
	existing, err := s.agreementRepo.GetByNumber(ctx, tenantID, req.AgreementNumber)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("agreement number already exists")
	}

	// Create domain entity
	agreement := req.ToDomain(tenantID, userID)

	// Validate the agreement
	if err := agreement.Validate(); err != nil {
		return nil, fmt.Errorf("agreement validation failed: %w", err)
	}

	// Save to repository
	if err := s.agreementRepo.Create(ctx, agreement); err != nil {
		return nil, fmt.Errorf("failed to create agreement: %w", err)
	}

	// Return response
	response := AgreementToResponse(agreement)
	response.Owner = OwnerToResponse(owner)
	
	return response, nil
}

// GetAgreement retrieves an agreement by ID
func (s *AgreementService) GetAgreement(
	ctx context.Context,
	agreementID, userID, tenantID sharedDomain.ID,
) (*AgreementResponse, error) {
	agreement, err := s.agreementRepo.GetByID(ctx, tenantID, agreementID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch agreement: %w", err)
	}
	if agreement == nil {
		return nil, fmt.Errorf("agreement not found")
	}

	// Load related owner information
	owner, err := s.ownerRepo.GetByID(ctx, tenantID, agreement.OwnerID)
	if err == nil && owner != nil {
		agreement.Owner = owner
	}

	return AgreementToResponse(agreement), nil
}

// UpdateAgreement updates an existing agreement
func (s *AgreementService) UpdateAgreement(
	ctx context.Context,
	agreementID sharedDomain.ID,
	req UpdateAgreementRequest,
	userID, tenantID sharedDomain.ID,
) (*AgreementResponse, error) {
	// Get existing agreement
	agreement, err := s.agreementRepo.GetByID(ctx, tenantID, agreementID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch agreement: %w", err)
	}
	if agreement == nil {
		return nil, fmt.Errorf("agreement not found")
	}

	// Check if agreement can be updated
	if agreement.Status == domain.AgreementStatusActive {
		return nil, fmt.Errorf("active agreements cannot be updated directly - create an amendment instead")
	}

	// Apply updates
	if req.PropertyIDs != nil {
		agreement.PropertyIDs = req.PropertyIDs
	}
	if req.EndDate != nil {
		agreement.EndDate = req.EndDate
	}
	if req.DurationMonths != nil {
		agreement.DurationMonths = req.DurationMonths
	}
	if req.AutoRenewal != nil {
		agreement.AutoRenewal = *req.AutoRenewal
	}
	if req.RenewalNoticeDays != nil {
		agreement.RenewalNoticeDays = *req.RenewalNoticeDays
	}
	if req.ManagementFeeType != nil {
		agreement.ManagementFeeType = *req.ManagementFeeType
	}
	if req.ManagementFeePercentage != nil {
		agreement.ManagementFeePercentage = req.ManagementFeePercentage
	}
	if req.ManagementFeeFixedAmount != nil {
		agreement.ManagementFeeFixedAmount = req.ManagementFeeFixedAmount
	}
	if req.ManagementFeeCurrency != nil {
		agreement.ManagementFeeCurrency = *req.ManagementFeeCurrency
	}
	if req.LettingCommissionPercentage != nil {
		agreement.LettingCommissionPercentage = req.LettingCommissionPercentage
	}
	if req.RenewalCommissionPercentage != nil {
		agreement.RenewalCommissionPercentage = req.RenewalCommissionPercentage
	}
	if req.SaleCommissionPercentage != nil {
		agreement.SaleCommissionPercentage = req.SaleCommissionPercentage
	}
	if req.ServicesIncluded != nil {
		agreement.ServicesIncluded = sharedDomain.JSONMap(req.ServicesIncluded)
	}
	if req.ServiceExclusions != nil {
		agreement.ServiceExclusions = sharedDomain.JSONMap(req.ServiceExclusions)
	}
	if req.PaymentFrequency != nil {
		agreement.PaymentFrequency = *req.PaymentFrequency
	}
	if req.PaymentDueDays != nil {
		agreement.PaymentDueDays = *req.PaymentDueDays
	}
	if req.LatePaymentFee != nil {
		agreement.LatePaymentFee = req.LatePaymentFee
	}
	if req.TerminationNoticeDays != nil {
		agreement.TerminationNoticeDays = *req.TerminationNoticeDays
	}
	if req.EarlyTerminationFee != nil {
		agreement.EarlyTerminationFee = req.EarlyTerminationFee
	}
	if req.TerminationConditions != nil {
		agreement.TerminationConditions = *req.TerminationConditions
	}
	if req.Notes != nil {
		agreement.Notes = *req.Notes
	}
	if req.SpecialTerms != nil {
		agreement.SpecialTerms = *req.SpecialTerms
	}
	if req.Metadata != nil {
		agreement.Metadata = sharedDomain.JSONMap(req.Metadata)
	}

	// Update tracking fields
	agreement.UpdatedBy = userID
	agreement.UpdatedAt = time.Now()
	agreement.IncrementVersion()

	// Validate updated agreement
	if err := agreement.Validate(); err != nil {
		return nil, fmt.Errorf("agreement validation failed: %w", err)
	}

	// Save to repository
	if err := s.agreementRepo.Update(ctx, agreement); err != nil {
		return nil, fmt.Errorf("failed to update agreement: %w", err)
	}

	return AgreementToResponse(agreement), nil
}

// DeleteAgreement deletes an agreement (soft delete)
func (s *AgreementService) DeleteAgreement(
	ctx context.Context,
	agreementID sharedDomain.ID,
	userID, tenantID sharedDomain.ID,
) error {
	// Get existing agreement
	agreement, err := s.agreementRepo.GetByID(ctx, tenantID, agreementID)
	if err != nil {
		return fmt.Errorf("failed to fetch agreement: %w", err)
	}
	if agreement == nil {
		return fmt.Errorf("agreement not found")
	}

	// Check if agreement can be deleted
	if agreement.Status == domain.AgreementStatusActive {
		return fmt.Errorf("active agreements cannot be deleted - terminate instead")
	}

	// Delete from repository (soft delete)
	if err := s.agreementRepo.Delete(ctx, tenantID, agreementID); err != nil {
		return fmt.Errorf("failed to delete agreement: %w", err)
	}

	return nil
}

// ListAgreements lists agreements with pagination and filtering
func (s *AgreementService) ListAgreements(
	ctx context.Context,
	tenantID sharedDomain.ID,
	req ListAgreementsRequest,
) (*AgreementsResponse, error) {
	// Convert request to domain filters
	filters := domain.AgreementFilters{
		Page:  req.Page,
		Limit: req.Limit,
	}

	if req.AgreementType != "" {
		filters.AgreementType = domain.AgreementType(req.AgreementType)
	}
	if req.Status != "" {
		filters.Status = domain.AgreementStatus(req.Status)
	}
	if req.OwnerID != nil {
		filters.OwnerID = req.OwnerID
	}
	if req.PropertyID != nil {
		filters.PropertyID = req.PropertyID
	}
	if req.StartDateFrom != nil {
		filters.StartDateFrom = req.StartDateFrom
	}
	if req.StartDateTo != nil {
		filters.StartDateTo = req.StartDateTo
	}
	if req.EndDateFrom != nil {
		filters.EndDateFrom = req.EndDateFrom
	}
	if req.EndDateTo != nil {
		filters.EndDateTo = req.EndDateTo
	}
	if req.SignedOnly != nil {
		filters.SignedOnly = req.SignedOnly
	}
	if req.ExpiringInDays != nil {
		filters.ExpiringInDays = req.ExpiringInDays
	}
	
	filters.Search = req.Search
	filters.SortBy = req.SortBy
	filters.SortOrder = req.SortOrder

	// Default pagination
	if filters.Limit <= 0 {
		filters.Limit = 20
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}
	if filters.Page <= 0 {
		filters.Page = 1
	}

	// Get agreements from repository
	paginatedResult, err := s.agreementRepo.List(ctx, tenantID, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to list agreements: %w", err)
	}

	// Convert to response format
	agreements := make([]AgreementResponse, len(paginatedResult.Agreements))
	for i, agreement := range paginatedResult.Agreements {
		agreements[i] = *AgreementToResponse(&agreement)
	}

	return &AgreementsResponse{
		Agreements:  agreements,
		Total:       paginatedResult.Total,
		Page:        paginatedResult.Page,
		Limit:       paginatedResult.Limit,
		TotalPages:  paginatedResult.TotalPages,
		HasNext:     paginatedResult.HasNext,
		HasPrevious: paginatedResult.HasPrevious,
	}, nil
}

// GetAgreementsByOwner gets all agreements for a specific owner
func (s *AgreementService) GetAgreementsByOwner(
	ctx context.Context,
	ownerID, tenantID sharedDomain.ID,
	page, limit int,
) (*AgreementsResponse, error) {
	filters := domain.AgreementFilters{
		OwnerID: &ownerID,
		Page:    page,
		Limit:   limit,
	}

	// Default pagination
	if filters.Limit <= 0 {
		filters.Limit = 20
	}
	if filters.Page <= 0 {
		filters.Page = 1
	}

	paginatedResult, err := s.agreementRepo.GetByOwner(ctx, tenantID, ownerID, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get agreements by owner: %w", err)
	}

	agreements := make([]AgreementResponse, len(paginatedResult.Agreements))
	for i, agreement := range paginatedResult.Agreements {
		agreements[i] = *AgreementToResponse(&agreement)
	}

	return &AgreementsResponse{
		Agreements:  agreements,
		Total:       paginatedResult.Total,
		Page:        paginatedResult.Page,
		Limit:       paginatedResult.Limit,
		TotalPages:  paginatedResult.TotalPages,
		HasNext:     paginatedResult.HasNext,
		HasPrevious: paginatedResult.HasPrevious,
	}, nil
}

// SubmitAgreementForSignature submits an agreement for signature
func (s *AgreementService) SubmitAgreementForSignature(
	ctx context.Context,
	agreementID, userID, tenantID sharedDomain.ID,
) (*AgreementResponse, error) {
	agreement, err := s.agreementRepo.GetByID(ctx, tenantID, agreementID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch agreement: %w", err)
	}
	if agreement == nil {
		return nil, fmt.Errorf("agreement not found")
	}

	if err := agreement.SubmitForSignature(userID); err != nil {
		return nil, fmt.Errorf("failed to submit agreement for signature: %w", err)
	}

	if err := s.agreementRepo.Update(ctx, agreement); err != nil {
		return nil, fmt.Errorf("failed to update agreement: %w", err)
	}

	return AgreementToResponse(agreement), nil
}

// SignAgreementByOwner records owner's signature on agreement
func (s *AgreementService) SignAgreementByOwner(
	ctx context.Context,
	agreementID, userID, tenantID sharedDomain.ID,
	req SignAgreementRequest,
) (*AgreementResponse, error) {
	agreement, err := s.agreementRepo.GetByID(ctx, tenantID, agreementID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch agreement: %w", err)
	}
	if agreement == nil {
		return nil, fmt.Errorf("agreement not found")
	}

	if err := agreement.SignByOwner(userID, req.SignatureURL); err != nil {
		return nil, fmt.Errorf("failed to sign agreement: %w", err)
	}

	if err := s.agreementRepo.Update(ctx, agreement); err != nil {
		return nil, fmt.Errorf("failed to update agreement: %w", err)
	}

	return AgreementToResponse(agreement), nil
}

// SignAgreementByAgency records agency's signature on agreement
func (s *AgreementService) SignAgreementByAgency(
	ctx context.Context,
	agreementID, userID, tenantID sharedDomain.ID,
	req SignAgreementRequest,
) (*AgreementResponse, error) {
	agreement, err := s.agreementRepo.GetByID(ctx, tenantID, agreementID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch agreement: %w", err)
	}
	if agreement == nil {
		return nil, fmt.Errorf("agreement not found")
	}

	if err := agreement.SignByAgency(userID, req.SignatureURL); err != nil {
		return nil, fmt.Errorf("failed to sign agreement: %w", err)
	}

	if err := s.agreementRepo.Update(ctx, agreement); err != nil {
		return nil, fmt.Errorf("failed to update agreement: %w", err)
	}

	return AgreementToResponse(agreement), nil
}

// TerminateAgreement terminates an active agreement
func (s *AgreementService) TerminateAgreement(
	ctx context.Context,
	agreementID, userID, tenantID sharedDomain.ID,
	req TerminateAgreementRequest,
) (*AgreementResponse, error) {
	agreement, err := s.agreementRepo.GetByID(ctx, tenantID, agreementID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch agreement: %w", err)
	}
	if agreement == nil {
		return nil, fmt.Errorf("agreement not found")
	}

	if err := agreement.Terminate(userID, req.Reason); err != nil {
		return nil, fmt.Errorf("failed to terminate agreement: %w", err)
	}

	if err := s.agreementRepo.Update(ctx, agreement); err != nil {
		return nil, fmt.Errorf("failed to update agreement: %w", err)
	}

	return AgreementToResponse(agreement), nil
}

// GetExpiringAgreements gets agreements that are expiring within the specified number of days
func (s *AgreementService) GetExpiringAgreements(
	ctx context.Context,
	tenantID sharedDomain.ID,
	days int,
) ([]AgreementResponse, error) {
	agreements, err := s.agreementRepo.GetExpiringAgreements(ctx, tenantID, days)
	if err != nil {
		return nil, fmt.Errorf("failed to get expiring agreements: %w", err)
	}

	responses := make([]AgreementResponse, len(agreements))
	for i, agreement := range agreements {
		responses[i] = *AgreementToResponse(&agreement)
	}

	return responses, nil
}

// AddPropertyToAgreement adds a property to an agreement's scope
func (s *AgreementService) AddPropertyToAgreement(
	ctx context.Context,
	agreementID, propertyID, userID, tenantID sharedDomain.ID,
) (*AgreementResponse, error) {
	agreement, err := s.agreementRepo.GetByID(ctx, tenantID, agreementID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch agreement: %w", err)
	}
	if agreement == nil {
		return nil, fmt.Errorf("agreement not found")
	}

	if err := agreement.AddPropertyToScope(propertyID, userID); err != nil {
		return nil, fmt.Errorf("failed to add property to agreement: %w", err)
	}

	if err := s.agreementRepo.Update(ctx, agreement); err != nil {
		return nil, fmt.Errorf("failed to update agreement: %w", err)
	}

	return AgreementToResponse(agreement), nil
}

// RemovePropertyFromAgreement removes a property from an agreement's scope
func (s *AgreementService) RemovePropertyFromAgreement(
	ctx context.Context,
	agreementID, propertyID, userID, tenantID sharedDomain.ID,
) (*AgreementResponse, error) {
	agreement, err := s.agreementRepo.GetByID(ctx, tenantID, agreementID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch agreement: %w", err)
	}
	if agreement == nil {
		return nil, fmt.Errorf("agreement not found")
	}

	if err := agreement.RemovePropertyFromScope(propertyID, userID); err != nil {
		return nil, fmt.Errorf("failed to remove property from agreement: %w", err)
	}

	if err := s.agreementRepo.Update(ctx, agreement); err != nil {
		return nil, fmt.Errorf("failed to update agreement: %w", err)
	}

	return AgreementToResponse(agreement), nil
}

// CalculateManagementFee calculates management fee for a given rental amount
func (s *AgreementService) CalculateManagementFee(
	ctx context.Context,
	agreementID, tenantID sharedDomain.ID,
	rentalAmount float64,
) (float64, error) {
	agreement, err := s.agreementRepo.GetByID(ctx, tenantID, agreementID)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch agreement: %w", err)
	}
	if agreement == nil {
		return 0, fmt.Errorf("agreement not found")
	}

	return agreement.CalculateManagementFee(rentalAmount), nil
}

// Helper method to generate agreement number
func GenerateAgreementNumber(tenantID sharedDomain.ID) string {
	timestamp := time.Now().Format("20060102")
	return fmt.Sprintf("AGR-%s-%s", tenantID.String()[:8], timestamp)
}

// Helper method to validate agreement number format
func ValidateAgreementNumber(number string) error {
	if len(number) < 5 {
		return fmt.Errorf("agreement number too short")
	}
	// Additional validation logic can be added here
	return nil
}