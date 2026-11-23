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
	ErrTransferNotFound       = fmt.Errorf("transfer not found")
	ErrTransferLeaseNotActive = fmt.Errorf("lease must be active to create a transfer")
	ErrTransferNotEditable    = fmt.Errorf("transfer is not in an editable status")
	ErrTransferNotApprovable  = fmt.Errorf("transfer cannot be approved from its current status")
	ErrTransferSameRenter     = fmt.Errorf("from and to renter must be different")
)

// LeaseTransferService handles CRUD and workflow for lease transfers
type LeaseTransferService struct {
	transferRepo   rentalDomain.LeaseTransferRepository
	leaseRepo      rentalDomain.LeaseRepository
	eventPublisher *events.EventPublisherService
}

// NewLeaseTransferService creates a new lease transfer service
func NewLeaseTransferService(
	transferRepo rentalDomain.LeaseTransferRepository,
	leaseRepo rentalDomain.LeaseRepository,
	eventPublisher *events.EventPublisherService,
) *LeaseTransferService {
	return &LeaseTransferService{
		transferRepo:   transferRepo,
		leaseRepo:      leaseRepo,
		eventPublisher: eventPublisher,
	}
}

// CreateTransferRequest contains the data to create a new transfer
type CreateTransferRequest struct {
	LeaseID        domain.ID                  `json:"lease_id" binding:"required"`
	ToRenterID     domain.ID                  `json:"to_renter_id" binding:"required"`
	TransferType   rentalDomain.TransferType  `json:"transfer_type" binding:"required"`
	EffectiveDate  time.Time                  `json:"effective_date" binding:"required"`
	Description    string                     `json:"description" binding:"required"`
	DepositAction  rentalDomain.DepositAction `json:"deposit_action,omitempty"`
	NewMonthlyRent *domain.Money              `json:"new_monthly_rent,omitempty"`
	TransferFee    *domain.Money              `json:"transfer_fee,omitempty"`
}

// UpdateTransferRequest contains the data to update a draft transfer
type UpdateTransferRequest struct {
	Description       *string                     `json:"description,omitempty"`
	EffectiveDate     *time.Time                  `json:"effective_date,omitempty"`
	DepositAction     *rentalDomain.DepositAction `json:"deposit_action,omitempty"`
	NewMonthlyRent    *domain.Money               `json:"new_monthly_rent,omitempty"`
	TransferFee       *domain.Money               `json:"transfer_fee,omitempty"`
	SignedContractURL *string                     `json:"signed_contract_url,omitempty"`
}

// RejectTransferRequest contains the rejection data
type RejectTransferRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// CreateTransfer creates a new lease transfer in draft status
func (s *LeaseTransferService) CreateTransfer(
	ctx context.Context,
	req CreateTransferRequest,
	tenantID, userID domain.ID,
) (*rentalDomain.LeaseTransfer, error) {
	// Validate lease exists and is active
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, req.LeaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}
	if lease.Status != rentalDomain.LeaseStatusActive {
		return nil, ErrTransferLeaseNotActive
	}

	// Determine from_renter_id from the lease
	fromRenterID := domain.ID{}
	if lease.RenterID != nil {
		fromRenterID = *lease.RenterID
	}
	if fromRenterID.IsEmpty() {
		return nil, fmt.Errorf("lease has no primary renter to transfer from")
	}
	if fromRenterID == req.ToRenterID {
		return nil, ErrTransferSameRenter
	}

	// Create the transfer entity
	transfer, err := rentalDomain.NewLeaseTransfer(
		req.LeaseID, tenantID, fromRenterID, req.ToRenterID, userID,
		req.TransferType, req.EffectiveDate, req.Description,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid transfer data: %w", err)
	}

	// Set optional fields
	if req.DepositAction != "" {
		if err := transfer.SetDepositAction(req.DepositAction); err != nil {
			return nil, err
		}
	}
	if req.NewMonthlyRent != nil {
		transfer.NewMonthlyRent = req.NewMonthlyRent
	}
	if req.TransferFee != nil {
		transfer.TransferFee = req.TransferFee
	}

	if err := transfer.Validate(); err != nil {
		return nil, fmt.Errorf("transfer validation failed: %w", err)
	}

	if err := s.transferRepo.Create(ctx, transfer); err != nil {
		return nil, fmt.Errorf("failed to create transfer: %w", err)
	}

	return transfer, nil
}

// GetTransfer retrieves a single transfer by ID
func (s *LeaseTransferService) GetTransfer(
	ctx context.Context,
	transferID, tenantID domain.ID,
) (*rentalDomain.LeaseTransfer, error) {
	transfer, err := s.transferRepo.GetByIDWithTenant(ctx, transferID, tenantID)
	if err != nil {
		return nil, ErrTransferNotFound
	}
	return transfer, nil
}

// ListTransfers retrieves all transfers for a lease
func (s *LeaseTransferService) ListTransfers(
	ctx context.Context,
	leaseID, tenantID domain.ID,
) ([]*rentalDomain.LeaseTransfer, error) {
	return s.transferRepo.FindByLeaseID(ctx, leaseID, tenantID)
}

// UpdateTransfer updates a draft transfer
func (s *LeaseTransferService) UpdateTransfer(
	ctx context.Context,
	transferID, tenantID, userID domain.ID,
	req UpdateTransferRequest,
) (*rentalDomain.LeaseTransfer, error) {
	transfer, err := s.transferRepo.GetByIDWithTenant(ctx, transferID, tenantID)
	if err != nil {
		return nil, ErrTransferNotFound
	}
	if transfer.Status != rentalDomain.TransferStatusDraft {
		return nil, ErrTransferNotEditable
	}

	if req.Description != nil {
		transfer.Description = *req.Description
	}
	if req.EffectiveDate != nil {
		transfer.EffectiveDate = *req.EffectiveDate
	}
	if req.DepositAction != nil {
		if err := transfer.SetDepositAction(*req.DepositAction); err != nil {
			return nil, err
		}
	}
	if req.NewMonthlyRent != nil {
		transfer.NewMonthlyRent = req.NewMonthlyRent
	}
	if req.TransferFee != nil {
		transfer.TransferFee = req.TransferFee
	}
	if req.SignedContractURL != nil {
		transfer.SignedContractURL = req.SignedContractURL
	}
	transfer.UpdatedBy = userID

	if err := s.transferRepo.Update(ctx, transfer); err != nil {
		return nil, fmt.Errorf("failed to update transfer: %w", err)
	}
	return transfer, nil
}

// ApproveTransfer approves a transfer and applies changes to the lease
func (s *LeaseTransferService) ApproveTransfer(
	ctx context.Context,
	transferID, tenantID, approvedBy domain.ID,
) (*rentalDomain.LeaseTransfer, error) {
	transfer, err := s.transferRepo.GetByIDWithTenant(ctx, transferID, tenantID)
	if err != nil {
		return nil, ErrTransferNotFound
	}

	// Submit first if still in draft
	if transfer.Status == rentalDomain.TransferStatusDraft {
		if err := transfer.Submit(); err != nil {
			return nil, fmt.Errorf("cannot submit transfer: %w", err)
		}
	}

	// Approve
	if err := transfer.Approve(approvedBy); err != nil {
		return nil, fmt.Errorf("cannot approve transfer: %w", err)
	}

	// Load and update the lease
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, transfer.LeaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}
	if lease.Status != rentalDomain.LeaseStatusActive {
		return nil, ErrTransferLeaseNotActive
	}

	// Apply transfer to lease: change renter
	lease.RenterID = &transfer.ToRenterID
	if transfer.NewMonthlyRent != nil {
		lease.MonthlyRent = *transfer.NewMonthlyRent
	}
	lease.UpdatedBy = approvedBy

	// Complete the transfer
	if err := transfer.Complete(approvedBy); err != nil {
		return nil, fmt.Errorf("cannot complete transfer: %w", err)
	}

	// Persist both
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return nil, fmt.Errorf("failed to update lease: %w", err)
	}
	if err := s.transferRepo.Update(ctx, transfer); err != nil {
		return nil, fmt.Errorf("failed to update transfer: %w", err)
	}

	// Publish event
	if s.eventPublisher != nil {
		event := rentalDomain.LeaseTransferCompletedEvent{
			TransferID:    transfer.ID,
			LeaseID:       transfer.LeaseID,
			PropertyID:    lease.PropertyID,
			TenantID:      tenantID,
			FromRenterID:  transfer.FromRenterID,
			ToRenterID:    transfer.ToRenterID,
			TransferType:  string(transfer.TransferType),
			EffectiveDate: transfer.EffectiveDate,
			DepositAction: string(transfer.DepositAction),
			NewRent:       transfer.NewMonthlyRent,
			CompletedAt:   *transfer.CompletedAt,
		}
		s.eventPublisher.PublishEvent(ctx, event)
	}

	return transfer, nil
}

// RejectTransfer rejects a transfer
func (s *LeaseTransferService) RejectTransfer(
	ctx context.Context,
	transferID, tenantID, rejectedBy domain.ID,
	req RejectTransferRequest,
) (*rentalDomain.LeaseTransfer, error) {
	transfer, err := s.transferRepo.GetByIDWithTenant(ctx, transferID, tenantID)
	if err != nil {
		return nil, ErrTransferNotFound
	}

	// Submit first if still in draft
	if transfer.Status == rentalDomain.TransferStatusDraft {
		if err := transfer.Submit(); err != nil {
			return nil, fmt.Errorf("cannot submit transfer: %w", err)
		}
	}

	if err := transfer.Reject(rejectedBy, req.Reason); err != nil {
		return nil, fmt.Errorf("cannot reject transfer: %w", err)
	}

	if err := s.transferRepo.Update(ctx, transfer); err != nil {
		return nil, fmt.Errorf("failed to update transfer: %w", err)
	}

	return transfer, nil
}

// CancelTransfer cancels a transfer
func (s *LeaseTransferService) CancelTransfer(
	ctx context.Context,
	transferID, tenantID, cancelledBy domain.ID,
) (*rentalDomain.LeaseTransfer, error) {
	transfer, err := s.transferRepo.GetByIDWithTenant(ctx, transferID, tenantID)
	if err != nil {
		return nil, ErrTransferNotFound
	}

	if err := transfer.Cancel(cancelledBy); err != nil {
		return nil, fmt.Errorf("cannot cancel transfer: %w", err)
	}

	if err := s.transferRepo.Update(ctx, transfer); err != nil {
		return nil, fmt.Errorf("failed to update transfer: %w", err)
	}

	return transfer, nil
}
