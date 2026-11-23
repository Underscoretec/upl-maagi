package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CreateLegalProceeding creates a new legal proceeding
func (s *ConsolidatedTaxService) CreateLegalProceeding(ctx context.Context, req CreateLegalProceedingRequest, userID, tenantID sharedDomain.ID) (*LegalProceedingResponse, error) {
	// Generate case number if not supplied by the caller.
	caseNumber := req.CaseNumber
	if caseNumber == "" {
		caseNumber = fmt.Sprintf("CASE-%s-%s", time.Now().Format("20060102"), sharedDomain.NewID().String()[:8])
	}

	proceeding := &domain.TaxLegalProceeding{
		BaseEntity:          sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, userID),
		TaxAccountID:        req.TaxAccountID,
		CaseNumber:          caseNumber,
		CaseType:            req.CaseType,
		InitiatedBy:         req.InitiatedBy,
		TaxAuthority:        req.TaxAuthority,
		LegalRepresentative: req.LegalRepresentative,
		DisputedAmount:      req.DisputedAmount,
		PenaltyAmount:       req.PenaltyAmount,
		InterestAmount:      req.InterestAmount,
		Status:              "open",
		FilingDate:          req.FilingDate,
		HearingDate:         req.HearingDate,
		AppealDeadline:      req.AppealDeadline,
		PaymentPlan:         req.PaymentPlan,
		CaseDocuments:       req.CaseDocuments,
		Notes:               req.Notes,
		Metadata:            req.Metadata,
	}

	if err := s.store.LegalProceeding.Save(ctx, proceeding); err != nil {
		return nil, fmt.Errorf("failed to create legal proceeding: %w", err)
	}

	return s.mapLegalProceedingToResponse(proceeding), nil
}

// GetLegalProceeding retrieves a legal proceeding by ID
func (s *ConsolidatedTaxService) GetLegalProceeding(ctx context.Context, id, tenantID sharedDomain.ID) (*LegalProceedingResponse, error) {
	proceeding, err := s.store.LegalProceeding.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get legal proceeding: %w", err)
	}

	return s.mapLegalProceedingToResponse(proceeding), nil
}

// UpdateLegalProceeding updates an existing legal proceeding
func (s *ConsolidatedTaxService) UpdateLegalProceeding(ctx context.Context, id sharedDomain.ID, req UpdateLegalProceedingRequest, userID, tenantID sharedDomain.ID) (*LegalProceedingResponse, error) {
	proceeding, err := s.store.LegalProceeding.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find legal proceeding: %w", err)
	}

	// Update fields if provided
	if req.Status != nil {
		proceeding.Status = *req.Status
		// When the case reaches a terminal state, stamp the decision date if the
		// caller did not supply one explicitly.
		if (*req.Status == "settled" || *req.Status == "closed") && req.DecisionDate == nil && proceeding.DecisionDate == nil {
			now := time.Now().UTC()
			proceeding.DecisionDate = &now
		}
	}
	if req.CaseType != nil {
		proceeding.CaseType = *req.CaseType
	}
	if req.LegalRepresentative != nil {
		proceeding.LegalRepresentative = req.LegalRepresentative
	}
	if req.DisputedAmount != nil {
		proceeding.DisputedAmount = *req.DisputedAmount
	}
	if req.PenaltyAmount != nil {
		proceeding.PenaltyAmount = *req.PenaltyAmount
	}
	if req.InterestAmount != nil {
		proceeding.InterestAmount = *req.InterestAmount
	}
	if req.SettlementAmount != nil {
		proceeding.SettlementAmount = *req.SettlementAmount
	}
	if req.HearingDate != nil {
		proceeding.HearingDate = req.HearingDate
	}
	if req.DecisionDate != nil {
		proceeding.DecisionDate = req.DecisionDate
	}
	if req.AppealDeadline != nil {
		proceeding.AppealDeadline = req.AppealDeadline
	}
	if req.Outcome != nil {
		proceeding.Outcome = req.Outcome
	}
	if req.PaymentPlan != nil {
		proceeding.PaymentPlan = req.PaymentPlan
	}
	if req.CaseDocuments != nil {
		proceeding.CaseDocuments = req.CaseDocuments
	}
	if req.Notes != nil {
		proceeding.Notes = req.Notes
	}
	proceeding.UpdatedBy = userID

	if err := s.store.LegalProceeding.Update(ctx, proceeding); err != nil {
		return nil, fmt.Errorf("failed to update legal proceeding: %w", err)
	}

	return s.mapLegalProceedingToResponse(proceeding), nil
}

// DeleteLegalProceeding deletes a legal proceeding
func (s *ConsolidatedTaxService) DeleteLegalProceeding(ctx context.Context, id, tenantID sharedDomain.ID) error {
	if err := s.store.LegalProceeding.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete legal proceeding: %w", err)
	}
	return nil
}

// ListLegalProceedings lists legal proceedings with filters
func (s *ConsolidatedTaxService) ListLegalProceedings(ctx context.Context, filters ListLegalProceedingsFilters, tenantID sharedDomain.ID) ([]*LegalProceedingResponse, int64, error) {
	var proceedings []*domain.TaxLegalProceeding
	var err error

	// Filter by tax account if specified
	if filters.TaxAccountID != nil {
		proceedings, err = s.store.LegalProceeding.FindByTaxAccountID(ctx, *filters.TaxAccountID)
	} else if filters.Status != "" {
		proceedings, err = s.store.LegalProceeding.FindByStatus(ctx, tenantID, filters.Status)
	} else if filters.CaseType != "" {
		proceedings, err = s.store.LegalProceeding.FindByType(ctx, tenantID, filters.CaseType)
	} else {
		// Get all active proceedings
		proceedings, err = s.store.LegalProceeding.FindActive(ctx, tenantID)
	}

	if err != nil {
		return nil, 0, fmt.Errorf("failed to list legal proceedings: %w", err)
	}

	total := int64(len(proceedings))

	// Apply pagination
	start := filters.Offset
	end := filters.Offset + filters.Limit
	if filters.Limit == 0 {
		end = len(proceedings)
	}
	if start > len(proceedings) {
		start = len(proceedings)
	}
	if end > len(proceedings) {
		end = len(proceedings)
	}

	pageProceedings := proceedings[start:end]

	// Map to responses
	responses := make([]*LegalProceedingResponse, len(pageProceedings))
	for i, p := range pageProceedings {
		responses[i] = s.mapLegalProceedingToResponse(p)
	}

	return responses, total, nil
}

// GetLegalProceedingsByTaxAccount gets all legal proceedings for a tax account
func (s *ConsolidatedTaxService) GetLegalProceedingsByTaxAccount(ctx context.Context, taxAccountID, tenantID sharedDomain.ID) ([]*LegalProceedingResponse, error) {
	proceedings, err := s.store.LegalProceeding.FindByTaxAccountID(ctx, taxAccountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get legal proceedings: %w", err)
	}

	responses := make([]*LegalProceedingResponse, len(proceedings))
	for i, p := range proceedings {
		responses[i] = s.mapLegalProceedingToResponse(p)
	}

	return responses, nil
}

// GetLegalProceedingStats returns statistics about legal proceedings
func (s *ConsolidatedTaxService) GetLegalProceedingStats(ctx context.Context, tenantID sharedDomain.ID) (*domain.LegalProceedingStats, error) {
	return s.store.LegalProceeding.GetLegalProceedingStats(ctx, tenantID)
}

func (s *ConsolidatedTaxService) mapLegalProceedingToResponse(p *domain.TaxLegalProceeding) *LegalProceedingResponse {
	return &LegalProceedingResponse{
		ID:                  p.ID,
		TaxAccountID:        p.TaxAccountID,
		CaseNumber:          p.CaseNumber,
		CaseType:            p.CaseType,
		InitiatedBy:         p.InitiatedBy,
		TaxAuthority:        p.TaxAuthority,
		LegalRepresentative: p.LegalRepresentative,
		DisputedAmount:      p.DisputedAmount,
		PenaltyAmount:       p.PenaltyAmount,
		InterestAmount:      p.InterestAmount,
		SettlementAmount:    p.SettlementAmount,
		Status:              p.Status,
		FilingDate:          p.FilingDate,
		HearingDate:         p.HearingDate,
		DecisionDate:        p.DecisionDate,
		AppealDeadline:      p.AppealDeadline,
		Outcome:             p.Outcome,
		PaymentPlan:         p.PaymentPlan,
		CaseDocuments:       p.CaseDocuments,
		Notes:               p.Notes,
		Metadata:            p.Metadata,
		CreatedAt:           p.CreatedAt,
		UpdatedAt:           p.UpdatedAt,
	}
}

// FindTaxNoticeByNumber looks up a tax notice by notice number
func (s *ConsolidatedTaxService) FindTaxNoticeByNumber(ctx context.Context, noticeNumber string) (*domain.TaxNotice, error) {
	return s.store.Notice.FindByNoticeNumber(ctx, noticeNumber)
}
