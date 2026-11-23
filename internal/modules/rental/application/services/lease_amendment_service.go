package services

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/events"
)

var (
	ErrAmendmentNotFound        = fmt.Errorf("amendment not found")
	ErrAmendmentLeaseNotActive  = fmt.Errorf("lease must be active to create an amendment")
	ErrAmendmentNotEditable     = fmt.Errorf("amendment is not in an editable status")
)

// LeaseAmendmentService handles CRUD and workflow for lease amendments
type LeaseAmendmentService struct {
	amendmentRepo  rentalDomain.LeaseAmendmentRepository
	leaseRepo      rentalDomain.LeaseRepository
	eventPublisher *events.EventPublisherService
}

func NewLeaseAmendmentService(
	amendmentRepo rentalDomain.LeaseAmendmentRepository,
	leaseRepo rentalDomain.LeaseRepository,
	eventPublisher *events.EventPublisherService,
) *LeaseAmendmentService {
	return &LeaseAmendmentService{
		amendmentRepo:  amendmentRepo,
		leaseRepo:      leaseRepo,
		eventPublisher: eventPublisher,
	}
}

// CreateAmendmentRequest contains the data needed to create a new amendment
type CreateAmendmentRequest struct {
	LeaseID       domain.ID                   `json:"lease_id" binding:"required"`
	AmendmentType rentalDomain.AmendmentType  `json:"amendment_type" binding:"required"`
	EffectiveDate time.Time                   `json:"effective_date" binding:"required"`
	Description   string                      `json:"description" binding:"required"`
	NewRent       *domain.Money               `json:"new_rent,omitempty"`
	NewEndDate    *time.Time                  `json:"new_end_date,omitempty"`
	TermChanges   domain.JSONMap              `json:"term_changes,omitempty"`
}

// UpdateAmendmentRequest contains the data that can be updated on a draft amendment
type UpdateAmendmentRequest struct {
	Description       *string                     `json:"description,omitempty"`
	EffectiveDate     *time.Time                  `json:"effective_date,omitempty"`
	NewRent           *domain.Money               `json:"new_rent,omitempty"`
	NewEndDate        *time.Time                  `json:"new_end_date,omitempty"`
	TermChanges       domain.JSONMap              `json:"term_changes,omitempty"`
	SignedContractURL *string                     `json:"signed_contract_url,omitempty"`
}

// ApproveAmendmentRequest contains the approval data
type ApproveAmendmentRequest struct {
	SignedContractURL *string `json:"signed_contract_url,omitempty"`
}

// RejectAmendmentRequest contains the rejection data
type RejectAmendmentRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// CreateAmendment creates a new lease amendment in draft status
func (s *LeaseAmendmentService) CreateAmendment(
	ctx context.Context,
	req CreateAmendmentRequest,
	tenantID, userID domain.ID,
) (*rentalDomain.LeaseAmendment, error) {
	// Validate lease exists and is active
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, req.LeaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}
	if lease.Status != rentalDomain.LeaseStatusActive {
		return nil, ErrAmendmentLeaseNotActive
	}

	// Create the amendment entity
	amendment, err := rentalDomain.NewLeaseAmendment(
		req.LeaseID, tenantID, userID,
		req.AmendmentType, req.EffectiveDate, req.Description,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid amendment data: %w", err)
	}

	// Set optional change fields
	if req.NewRent != nil {
		if err := amendment.SetRentChange(lease.MonthlyRent, *req.NewRent); err != nil {
			return nil, fmt.Errorf("invalid rent change: %w", err)
		}
	}
	if req.NewEndDate != nil {
		if err := amendment.SetEndDateChange(lease.EndDate, *req.NewEndDate); err != nil {
			return nil, fmt.Errorf("invalid end date change: %w", err)
		}
	}
	if req.TermChanges != nil {
		amendment.SetTermChanges(req.TermChanges)
	}

	// Validate the full amendment
	if err := amendment.Validate(); err != nil {
		return nil, fmt.Errorf("amendment validation failed: %w", err)
	}

	// Persist
	if err := s.amendmentRepo.Create(ctx, amendment); err != nil {
		return nil, fmt.Errorf("failed to create amendment: %w", err)
	}

	return amendment, nil
}

// GetAmendment retrieves a single amendment by ID
func (s *LeaseAmendmentService) GetAmendment(
	ctx context.Context,
	amendmentID, tenantID domain.ID,
) (*rentalDomain.LeaseAmendment, error) {
	amendment, err := s.amendmentRepo.GetByIDWithTenant(ctx, amendmentID, tenantID)
	if err != nil {
		return nil, ErrAmendmentNotFound
	}
	return amendment, nil
}

// ListAmendments retrieves all amendments for a lease
func (s *LeaseAmendmentService) ListAmendments(
	ctx context.Context,
	leaseID, tenantID domain.ID,
) ([]*rentalDomain.LeaseAmendment, error) {
	return s.amendmentRepo.FindByLeaseID(ctx, leaseID, tenantID)
}

// UpdateAmendment updates a draft amendment
func (s *LeaseAmendmentService) UpdateAmendment(
	ctx context.Context,
	amendmentID, tenantID, userID domain.ID,
	req UpdateAmendmentRequest,
) (*rentalDomain.LeaseAmendment, error) {
	amendment, err := s.amendmentRepo.GetByIDWithTenant(ctx, amendmentID, tenantID)
	if err != nil {
		return nil, ErrAmendmentNotFound
	}
	if amendment.Status != rentalDomain.AmendmentStatusDraft {
		return nil, ErrAmendmentNotEditable
	}

	// Apply updates
	if req.Description != nil {
		amendment.Description = *req.Description
	}
	if req.EffectiveDate != nil {
		amendment.EffectiveDate = *req.EffectiveDate
	}
	if req.NewRent != nil {
		// Fetch lease to get current rent
		lease, err := s.leaseRepo.GetByIDWithTenant(ctx, amendment.LeaseID, tenantID)
		if err != nil {
			return nil, ErrLeaseNotFound
		}
		if err := amendment.SetRentChange(lease.MonthlyRent, *req.NewRent); err != nil {
			return nil, fmt.Errorf("invalid rent change: %w", err)
		}
	}
	if req.NewEndDate != nil {
		// Fetch lease to get current end date
		lease, err := s.leaseRepo.GetByIDWithTenant(ctx, amendment.LeaseID, tenantID)
		if err != nil {
			return nil, ErrLeaseNotFound
		}
		if err := amendment.SetEndDateChange(lease.EndDate, *req.NewEndDate); err != nil {
			return nil, fmt.Errorf("invalid end date change: %w", err)
		}
	}
	if req.TermChanges != nil {
		amendment.SetTermChanges(req.TermChanges)
	}
	if req.SignedContractURL != nil {
		amendment.SignedContractURL = req.SignedContractURL
	}

	amendment.UpdatedBy = userID

	if err := s.amendmentRepo.Update(ctx, amendment); err != nil {
		return nil, fmt.Errorf("failed to update amendment: %w", err)
	}

	return amendment, nil
}

// ApproveAmendment approves an amendment and applies its changes to the lease
func (s *LeaseAmendmentService) ApproveAmendment(
	ctx context.Context,
	amendmentID, tenantID, approvedBy domain.ID,
	req ApproveAmendmentRequest,
) (*rentalDomain.LeaseAmendment, error) {
	// Load amendment
	amendment, err := s.amendmentRepo.GetByIDWithTenant(ctx, amendmentID, tenantID)
	if err != nil {
		return nil, ErrAmendmentNotFound
	}

	// Load lease
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, amendment.LeaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}
	if lease.Status != rentalDomain.LeaseStatusActive {
		return nil, ErrAmendmentLeaseNotActive
	}

	// Transition amendment to approved
	if err := amendment.Approve(approvedBy); err != nil {
		return nil, fmt.Errorf("cannot approve amendment: %w", err)
	}

	if req.SignedContractURL != nil {
		amendment.SignedContractURL = req.SignedContractURL
	}

	// Apply changes to the lease
	if amendment.NewRent != nil {
		lease.MonthlyRent = *amendment.NewRent
	}
	if amendment.NewEndDate != nil {
		lease.EndDate = *amendment.NewEndDate
	}
	lease.UpdatedBy = approvedBy

	// Persist both
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return nil, fmt.Errorf("failed to update lease: %w", err)
	}
	if err := s.amendmentRepo.Update(ctx, amendment); err != nil {
		return nil, fmt.Errorf("failed to update amendment: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		event := rentalDomain.LeaseAmendedEvent{
			AmendmentID:     amendment.ID,
			LeaseID:         amendment.LeaseID,
			PropertyID:      lease.PropertyID,
			TenantID:        tenantID,
			AmendmentType:   string(amendment.AmendmentType),
			EffectiveDate:   amendment.EffectiveDate,
			Description:     amendment.Description,
			PreviousRent:    amendment.PreviousRent,
			NewRent:         amendment.NewRent,
			PreviousEndDate: amendment.PreviousEndDate,
			NewEndDate:      amendment.NewEndDate,
			ApprovedBy:      approvedBy,
			ApprovedAt:      *amendment.ApprovedAt,
		}
		s.eventPublisher.PublishEvent(ctx, event)
	}

	return amendment, nil
}

// RejectAmendment rejects an amendment
func (s *LeaseAmendmentService) RejectAmendment(
	ctx context.Context,
	amendmentID, tenantID, rejectedBy domain.ID,
	req RejectAmendmentRequest,
) (*rentalDomain.LeaseAmendment, error) {
	amendment, err := s.amendmentRepo.GetByIDWithTenant(ctx, amendmentID, tenantID)
	if err != nil {
		return nil, ErrAmendmentNotFound
	}

	if err := amendment.Reject(rejectedBy, req.Reason); err != nil {
		return nil, fmt.Errorf("cannot reject amendment: %w", err)
	}

	if err := s.amendmentRepo.Update(ctx, amendment); err != nil {
		return nil, fmt.Errorf("failed to update amendment: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		event := rentalDomain.LeaseAmendmentRejectedEvent{
			AmendmentID: amendment.ID,
			LeaseID:     amendment.LeaseID,
			TenantID:    tenantID,
			Reason:      req.Reason,
			RejectedBy:  rejectedBy,
			RejectedAt:  *amendment.RejectedAt,
		}
		s.eventPublisher.PublishEvent(ctx, event)
	}

	return amendment, nil
}
