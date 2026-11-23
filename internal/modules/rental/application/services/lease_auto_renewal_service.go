package services

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/events"
)

// AutoRenewalMode constants
const (
	AutoRenewalModeNewLease      = "new_lease"
	AutoRenewalModeExtendInPlace = "extend_in_place"
)

var (
	ErrAutoRenewalNotEnabled   = fmt.Errorf("auto-renewal is not enabled for this lease")
	ErrLeaseAlreadyRenewed     = fmt.Errorf("lease has already been renewed")
	ErrAutoRenewalOptedOut     = fmt.Errorf("auto-renewal has been opted out")
	ErrLeaseNotExpiringSoon    = fmt.Errorf("lease is not expiring within the renewal notice period")
)

// AutoRenewalConfig contains configuration for the auto-renewal service
type AutoRenewalConfig struct {
	DefaultRenewalDurationMonths int  // Default: 12
	MaxConsecutiveAutoRenewals   int  // Safety cap, e.g. 5
	RequireAgencyConfirmation    bool // If true, create in "pending" instead of auto-activating
}

// AutoRenewalResult contains the result of an auto-renewal operation
type AutoRenewalResult struct {
	OldLeaseID   domain.ID    `json:"old_lease_id"`
	NewLeaseID   *domain.ID   `json:"new_lease_id,omitempty"`   // set for new_lease mode
	AmendmentID  *domain.ID   `json:"amendment_id,omitempty"`   // set for extend_in_place mode
	Mode         string       `json:"mode"`
	PreviousRent domain.Money `json:"previous_rent"`
	NewRent      domain.Money `json:"new_rent"`
	RentChanged  bool         `json:"rent_changed"`
	NewEndDate   time.Time    `json:"new_end_date"`
}

// OptOutRenewalRequest contains the data for opting out of auto-renewal
type OptOutRenewalRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// LeaseAutoRenewalService handles automatic lease renewal processing
type LeaseAutoRenewalService struct {
	leaseRepo        rentalDomain.LeaseRepository
	amendmentRepo    rentalDomain.LeaseAmendmentRepository
	leaseService     *LeaseService
	amendmentService *LeaseAmendmentService
	eventPublisher   *events.EventPublisherService
	config           AutoRenewalConfig
}

// NewLeaseAutoRenewalService creates a new auto-renewal service
func NewLeaseAutoRenewalService(
	leaseRepo rentalDomain.LeaseRepository,
	amendmentRepo rentalDomain.LeaseAmendmentRepository,
	leaseService *LeaseService,
	amendmentService *LeaseAmendmentService,
	eventPublisher *events.EventPublisherService,
	config AutoRenewalConfig,
) *LeaseAutoRenewalService {
	if config.DefaultRenewalDurationMonths == 0 {
		config.DefaultRenewalDurationMonths = 12
	}
	if config.MaxConsecutiveAutoRenewals == 0 {
		config.MaxConsecutiveAutoRenewals = 5
	}
	return &LeaseAutoRenewalService{
		leaseRepo:        leaseRepo,
		amendmentRepo:    amendmentRepo,
		leaseService:     leaseService,
		amendmentService: amendmentService,
		eventPublisher:   eventPublisher,
		config:           config,
	}
}

// FindAutoRenewableLeases finds leases eligible for auto-renewal within a given tenant
func (s *LeaseAutoRenewalService) FindAutoRenewableLeases(
	ctx context.Context,
	tenantID domain.ID,
) ([]*rentalDomain.Lease, error) {
	// Find active leases that are expiring soon
	leases, err := s.leaseRepo.FindExpiringLeases(ctx, 60, tenantID) // Look 60 days ahead
	if err != nil {
		return nil, fmt.Errorf("failed to find expiring leases: %w", err)
	}

	var eligible []*rentalDomain.Lease
	now := time.Now()

	for _, lease := range leases {
		if !lease.LeaseTerms.AutoRenewal {
			continue
		}
		if lease.Status != rentalDomain.LeaseStatusActive {
			continue
		}

		// Check if within the renewal notice window
		noticeDays := lease.LeaseTerms.RenewalNoticePeriodDays
		if noticeDays <= 0 {
			noticeDays = 30 // default
		}
		renewalWindowStart := lease.EndDate.AddDate(0, 0, -noticeDays)
		if now.Before(renewalWindowStart) {
			continue
		}

		// Skip already-renewed leases
		if lease.RenewedToLeaseID != nil {
			continue
		}

		eligible = append(eligible, lease)
	}

	return eligible, nil
}

// ProcessAutoRenewal processes auto-renewal for a single lease
func (s *LeaseAutoRenewalService) ProcessAutoRenewal(
	ctx context.Context,
	leaseID, tenantID domain.ID,
) (*AutoRenewalResult, error) {
	// Load the lease
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Validate eligibility
	if !lease.LeaseTerms.AutoRenewal {
		return nil, ErrAutoRenewalNotEnabled
	}
	if lease.Status != rentalDomain.LeaseStatusActive {
		return nil, fmt.Errorf("lease status must be active, got %s", lease.Status)
	}
	if lease.RenewedToLeaseID != nil {
		return nil, ErrLeaseAlreadyRenewed
	}

	// Determine renewal mode
	mode := lease.LeaseTerms.AutoRenewalMode
	if mode == "" {
		mode = AutoRenewalModeNewLease
	}

	// Compute new rent
	newRent := lease.MonthlyRent
	rentChanged := false
	if lease.LeaseTerms.RentIncreaseOnRenewal != nil && *lease.LeaseTerms.RentIncreaseOnRenewal > 0 {
		increaseBPS := int64(*lease.LeaseTerms.RentIncreaseOnRenewal)
		newRentAmount := lease.MonthlyRent.Amount + (lease.MonthlyRent.Amount * increaseBPS / 10000)
		newRent = domain.Money{Amount: newRentAmount, Currency: lease.MonthlyRent.Currency}
		rentChanged = true
	}

	// Compute new end date (same duration as original lease)
	originalDuration := lease.EndDate.Sub(lease.StartDate)
	durationMonths := int(originalDuration.Hours() / (24 * 30.44)) // approximate months
	if durationMonths <= 0 {
		durationMonths = s.config.DefaultRenewalDurationMonths
	}
	newEndDate := lease.EndDate.AddDate(0, durationMonths, 0)

	switch mode {
	case AutoRenewalModeExtendInPlace:
		return s.processExtendInPlace(ctx, lease, tenantID, newRent, newEndDate, rentChanged)
	default:
		return s.processNewLease(ctx, lease, tenantID, newRent, newEndDate, rentChanged)
	}
}

// processNewLease creates a new lease via the existing RenewLease flow
func (s *LeaseAutoRenewalService) processNewLease(
	ctx context.Context,
	lease *rentalDomain.Lease,
	tenantID domain.ID,
	newRent domain.Money,
	newEndDate time.Time,
	rentChanged bool,
) (*AutoRenewalResult, error) {
	// Use system ID for automated renewals
	systemUserID := domain.ID{} // empty = system action

	renewReq := RenewLeaseRequest{
		NewEndDate:     newEndDate,
		NewMonthlyRent: &newRent,
	}

	renewResult, err := s.leaseService.RenewLease(ctx, lease.ID, renewReq, tenantID, systemUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to auto-renew lease: %w", err)
	}

	newLeaseID := renewResult.Lease.ID
	result := &AutoRenewalResult{
		OldLeaseID:   lease.ID,
		NewLeaseID:   &newLeaseID,
		Mode:         AutoRenewalModeNewLease,
		PreviousRent: lease.MonthlyRent,
		NewRent:      newRent,
		RentChanged:  rentChanged,
		NewEndDate:   newEndDate,
	}

	// Publish auto-renewed event
	if s.eventPublisher != nil {
		renterID := domain.ID{}
		if lease.RenterID != nil {
			renterID = *lease.RenterID
		}
		event := rentalDomain.LeaseAutoRenewedEvent{
			OldLeaseID:       lease.ID,
			NewLeaseID:       newLeaseID,
			PropertyID:       lease.PropertyID,
			TenantID:         tenantID,
			RenterID:         renterID,
			PreviousRent:     lease.MonthlyRent,
			NewRent:          newRent,
			RentChanged:      rentChanged,
			NewStartDate:     renewResult.Lease.StartDate,
			NewEndDate:       newEndDate,
			WasAutoActivated: !s.config.RequireAgencyConfirmation,
			CreatedAt:        time.Now(),
		}
		s.eventPublisher.PublishEvent(ctx, event)
	}

	return result, nil
}

// processExtendInPlace creates a LeaseAmendment to extend the current lease
func (s *LeaseAutoRenewalService) processExtendInPlace(
	ctx context.Context,
	lease *rentalDomain.Lease,
	tenantID domain.ID,
	newRent domain.Money,
	newEndDate time.Time,
	rentChanged bool,
) (*AutoRenewalResult, error) {
	systemUserID := domain.ID{} // system action

	// Create the amendment
	createReq := CreateAmendmentRequest{
		LeaseID:       lease.ID,
		AmendmentType: rentalDomain.AmendmentType("auto_renewal_extension"),
		EffectiveDate: time.Now(),
		Description:   fmt.Sprintf("Auto-renewal extension: lease extended to %s", newEndDate.Format("2006-01-02")),
		NewEndDate:    &newEndDate,
	}
	if rentChanged {
		createReq.NewRent = &newRent
	}

	amendment, err := s.amendmentService.CreateAmendment(ctx, createReq, tenantID, systemUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to create auto-renewal amendment: %w", err)
	}

	// Auto-approve the amendment since the lease terms authorized it
	approveReq := ApproveAmendmentRequest{}
	amendment, err = s.amendmentService.ApproveAmendment(ctx, amendment.ID, tenantID, systemUserID, approveReq)
	if err != nil {
		return nil, fmt.Errorf("failed to auto-approve renewal amendment: %w", err)
	}

	amdID := amendment.ID
	return &AutoRenewalResult{
		OldLeaseID:   lease.ID,
		AmendmentID:  &amdID,
		Mode:         AutoRenewalModeExtendInPlace,
		PreviousRent: lease.MonthlyRent,
		NewRent:      newRent,
		RentChanged:  rentChanged,
		NewEndDate:   newEndDate,
	}, nil
}

// OptOutRenewal disables auto-renewal on a lease
func (s *LeaseAutoRenewalService) OptOutRenewal(
	ctx context.Context,
	leaseID, tenantID, userID domain.ID,
	req OptOutRenewalRequest,
) error {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return ErrLeaseNotFound
	}

	if !lease.LeaseTerms.AutoRenewal {
		return ErrAutoRenewalNotEnabled
	}

	if lease.Status != rentalDomain.LeaseStatusActive {
		return fmt.Errorf("can only opt out of active leases")
	}

	// Disable auto-renewal on the lease
	lease.LeaseTerms.AutoRenewal = false
	lease.UpdatedBy = userID
	lease.UpdatedAt = time.Now()

	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return fmt.Errorf("failed to update lease: %w", err)
	}

	// Publish opt-out event
	if s.eventPublisher != nil {
		renterID := domain.ID{}
		if lease.RenterID != nil {
			renterID = *lease.RenterID
		}
		event := rentalDomain.LeaseAutoRenewalOptedOutEvent{
			LeaseID:    leaseID,
			TenantID:   tenantID,
			RenterID:   renterID,
			OptedOutBy: userID,
			OptedOutAt: time.Now(),
			Reason:     req.Reason,
		}
		s.eventPublisher.PublishEvent(ctx, event)
	}

	return nil
}
