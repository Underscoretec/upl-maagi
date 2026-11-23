package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

var (
	ErrContractorNotFound           = errors.New("contractor not found")
	ErrContractorAlreadyExists      = errors.New("contractor already exists")
	ErrInvalidContractorData        = errors.New("invalid contractor data")
	ErrUnauthorizedContractorAccess = errors.New("unauthorized access to contractor")
	ErrContractorCannotBeDeleted    = errors.New("contractor cannot be deleted")
	ErrContractorNotActive          = errors.New("contractor is not active")
	ErrContractorAlreadyActive      = errors.New("contractor is already active")
	ErrContractorIsBlacklisted      = errors.New("contractor is blacklisted")
	ErrInvalidContractorTransition  = errors.New("invalid contractor status transition")
	ErrInvalidAvailabilityData      = errors.New("invalid availability data")
	ErrInvalidRatingData            = errors.New("invalid rating data")
	ErrDuplicateContractorEmail     = errors.New("contractor with this email already exists")
	ErrDuplicateContractorPhone     = errors.New("contractor with this phone already exists")
	ErrDuplicateContractorLicense   = errors.New("contractor with this license already exists")
)

// ContractorVendorSyncer keeps a contractor's paired financial vendor row in sync.
// It is maintenance's consumer-owned port over the financial module (WS F): the
// wiring adapter (which may import financial/domain) implements it, so this package
// no longer imports financial/domain. nil-safe: a nil syncer disables vendor sync
// (e.g. unit tests that don't exercise it).
type ContractorVendorSyncer interface {
	SyncVendorFromContractor(ctx context.Context, c *maintenanceDomain.Contractor, operation string, tenantID, actorID domain.ID) error
}

type ContractorService struct {
	contractorRepo maintenanceDomain.ContractorRepository
	workOrderRepo  maintenanceDomain.WorkOrderRepository
	eventPublisher domain.EventPublisher
	vendorSync     ContractorVendorSyncer
}

// NewContractorService creates a new contractor service
func NewContractorService(
	contractorRepo maintenanceDomain.ContractorRepository,
	workOrderRepo maintenanceDomain.WorkOrderRepository,
	eventPublisher domain.EventPublisher,
	vendorSync ContractorVendorSyncer,
) *ContractorService {
	return &ContractorService{
		contractorRepo: contractorRepo,
		workOrderRepo:  workOrderRepo,
		eventPublisher: eventPublisher,
		vendorSync:     vendorSync,
	}
}

// Request/Response DTOs

type CreateContractorRequest struct {
	// Required fields
	CompanyName  string                                  `json:"company_name" binding:"required"`
	ContactName  string                                  `json:"contact_name" binding:"required"`
	Email        string                                  `json:"email" binding:"required,email"`
	Phone        string                                  `json:"phone" binding:"required"`
	BusinessType maintenanceDomain.BusinessType          `json:"business_type" binding:"required"`
	Specialties  []maintenanceDomain.MaintenanceCategory `json:"specialties" binding:"required"`

	// Optional basic info
	AlternatePhone string                               `json:"alternate_phone,omitempty"`
	Website        string                               `json:"website,omitempty"`
	Address        *maintenanceDomain.ContractorAddress `json:"address,omitempty"`

	// Optional business info
	LicenseNumber  string                                 `json:"license_number,omitempty"`
	LicenseExpiry  *time.Time                             `json:"license_expiry,omitempty"`
	InsuranceInfo  *maintenanceDomain.ContractorInsurance `json:"insurance_info,omitempty"`
	TaxID          string                                 `json:"tax_id,omitempty"`
	Certifications []maintenanceDomain.Certification      `json:"certifications,omitempty"`

	// Optional service info
	ServiceAreas         []string                                  `json:"service_areas,omitempty"`
	AvailabilitySchedule *maintenanceDomain.ContractorAvailability `json:"availability_schedule,omitempty"`
	EmergencyAvailable   bool                                      `json:"emergency_available,omitempty"`

	// Optional financial info
	HourlyRate    *float64 `json:"hourly_rate,omitempty"`
	MinimumCharge *float64 `json:"minimum_charge,omitempty"`
	PaymentTerms  string   `json:"payment_terms,omitempty"`

	// Optional contract info
	ContractStartDate *time.Time `json:"contract_start_date,omitempty"`
	ContractEndDate   *time.Time `json:"contract_end_date,omitempty"`
	PreferredVendor   bool       `json:"preferred_vendor,omitempty"`

	// Optional communication
	PreferredContactMethod maintenanceDomain.ContactMethod `json:"preferred_contact_method,omitempty"`

	// Optional documents and notes
	Documents []maintenanceDomain.ContractorDocument `json:"documents,omitempty"`
	Notes     string                                 `json:"notes,omitempty"`
	Tags      []string                               `json:"tags,omitempty"`
}

type UpdateContractorRequest struct {
	CompanyName            *string                                   `json:"company_name,omitempty"`
	ContactName            *string                                   `json:"contact_name,omitempty"`
	Email                  *string                                   `json:"email,omitempty"`
	Phone                  *string                                   `json:"phone,omitempty"`
	AlternatePhone         *string                                   `json:"alternate_phone,omitempty"`
	Website                *string                                   `json:"website,omitempty"`
	Address                *maintenanceDomain.ContractorAddress      `json:"address,omitempty"`
	LicenseNumber          *string                                   `json:"license_number,omitempty"`
	LicenseExpiry          *time.Time                                `json:"license_expiry,omitempty"`
	InsuranceInfo          *maintenanceDomain.ContractorInsurance    `json:"insurance_info,omitempty"`
	TaxID                  *string                                   `json:"tax_id,omitempty"`
	BusinessType           *maintenanceDomain.BusinessType           `json:"business_type,omitempty"`
	Specialties            []maintenanceDomain.MaintenanceCategory   `json:"specialties,omitempty"`
	ServiceAreas           []string                                  `json:"service_areas,omitempty"`
	Certifications         []maintenanceDomain.Certification         `json:"certifications,omitempty"`
	AvailabilitySchedule   *maintenanceDomain.ContractorAvailability `json:"availability_schedule,omitempty"`
	EmergencyAvailable     *bool                                     `json:"emergency_available,omitempty"`
	HourlyRate             *float64                                  `json:"hourly_rate,omitempty"`
	MinimumCharge          *float64                                  `json:"minimum_charge,omitempty"`
	PaymentTerms           *string                                   `json:"payment_terms,omitempty"`
	ContractStartDate      *time.Time                                `json:"contract_start_date,omitempty"`
	ContractEndDate        *time.Time                                `json:"contract_end_date,omitempty"`
	PreferredVendor        *bool                                     `json:"preferred_vendor,omitempty"`
	PreferredContactMethod *maintenanceDomain.ContactMethod          `json:"preferred_contact_method,omitempty"`
	Documents              []maintenanceDomain.ContractorDocument    `json:"documents,omitempty"`
	Notes                  *string                                   `json:"notes,omitempty"`
	Tags                   []string                                  `json:"tags,omitempty"`
}

type UpdateContractorRatingRequest struct {
	QualityRating         float64 `json:"quality_rating" binding:"required,min=1,max=5"`
	TimelinessRating      float64 `json:"timeliness_rating" binding:"required,min=1,max=5"`
	CommunicationRating   float64 `json:"communication_rating" binding:"required,min=1,max=5"`
	ProfessionalismRating float64 `json:"professionalism_rating" binding:"required,min=1,max=5"`
}

type UpdateAvailabilityRequest struct {
	IsActive           bool                               `json:"is_active"`
	WorkingHours       maintenanceDomain.WorkingHours     `json:"working_hours"`
	EmergencyAvailable bool                               `json:"emergency_available"`
	MaxConcurrentJobs  int                                `json:"max_concurrent_jobs"`
	BookedUntil        *time.Time                         `json:"booked_until,omitempty"`
	Blackout           []maintenanceDomain.BlackoutPeriod `json:"blackout,omitempty"`
}

type ContractorResponse struct {
	*maintenanceDomain.Contractor
	IsAvailable            bool                              `json:"is_available"`
	CurrentWorkOrders      int64                             `json:"current_work_orders"`
	CompletedThisMonth     int64                             `json:"completed_this_month"`
	AvgCompletionTime      *float64                          `json:"avg_completion_time_hours,omitempty"`
	OnTimeRate             *float64                          `json:"on_time_rate,omitempty"`
	InsuranceStatus        string                            `json:"insurance_status"`
	ExpiringCertifications []maintenanceDomain.Certification `json:"expiring_certifications,omitempty"`
}

type ContractorAvailabilityResponse struct {
	ContractorID          domain.ID                               `json:"contractor_id"`
	CompanyName           string                                  `json:"company_name"`
	IsAvailable           bool                                    `json:"is_available"`
	AvailableForEmergency bool                                    `json:"available_for_emergency"`
	CurrentWorkload       int                                     `json:"current_workload"`
	MaxConcurrentJobs     int                                     `json:"max_concurrent_jobs"`
	BookedUntil           *time.Time                              `json:"booked_until,omitempty"`
	Rating                float64                                 `json:"rating"`
	Specialties           []maintenanceDomain.MaintenanceCategory `json:"specialties"`
	HourlyRate            *float64                                `json:"hourly_rate,omitempty"`
	EstimatedResponseTime *float64                                `json:"estimated_response_time_hours,omitempty"`
}

// Core service methods

// CreateContractor creates a new contractor
func (s *ContractorService) CreateContractor(ctx context.Context, req *CreateContractorRequest, tenantID domain.ID) (*ContractorResponse, error) {
	// Validate request
	if err := s.validateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidContractorData, err)
	}

	// Check for duplicates
	if err := s.checkForDuplicates(ctx, req.Email, req.Phone, req.LicenseNumber, tenantID); err != nil {
		return nil, err
	}

	// Create contractor entity
	// Note: In a real implementation, createdBy should be extracted from the authenticated user context
	createdBy := domain.NewID() // Placeholder - should be from authenticated user
	contractor := &maintenanceDomain.Contractor{
		AggregateRoot:          domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		CompanyName:            req.CompanyName,
		ContactName:            req.ContactName,
		Email:                  req.Email,
		Phone:                  req.Phone,
		AlternatePhone:         req.AlternatePhone,
		Website:                req.Website,
		Address:                req.Address,
		LicenseNumber:          req.LicenseNumber,
		LicenseExpiry:          req.LicenseExpiry,
		InsuranceInfo:          req.InsuranceInfo,
		TaxID:                  req.TaxID,
		BusinessType:           req.BusinessType,
		Specialties:            req.Specialties,
		ServiceAreas:           req.ServiceAreas,
		Certifications:         req.Certifications,
		AvailabilitySchedule:   req.AvailabilitySchedule,
		EmergencyAvailable:     req.EmergencyAvailable,
		Rating:                 0.0,
		CompletedJobs:          0,
		Status:                 maintenanceDomain.ContractorStatusPending,
		Verified:               false,
		HourlyRate:             req.HourlyRate,
		MinimumCharge:          req.MinimumCharge,
		PaymentTerms:           req.PaymentTerms,
		ContractStartDate:      req.ContractStartDate,
		ContractEndDate:        req.ContractEndDate,
		PreferredVendor:        req.PreferredVendor,
		PreferredContactMethod: req.PreferredContactMethod,
		Documents:              req.Documents,
		Notes:                  req.Notes,
		Tags:                   req.Tags,
	}

	// Validate the domain entity
	if err := contractor.IsValid(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidContractorData, err)
	}

	// Save to repository
	if err := s.contractorRepo.Create(ctx, contractor); err != nil {
		return nil, fmt.Errorf("failed to create contractor: %w", err)
	}

	// Sync the matching financial.vendors row (same actor ID used for both).
	if err := s.syncVendorFromContractor(ctx, contractor, "create", tenantID, createdBy); err != nil {
		return nil, fmt.Errorf("failed to sync vendor for contractor: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		eventCreatedBy := domain.NewID() // Placeholder - should be from authenticated user
		event := maintenanceDomain.NewContractorCreatedEvent(
			contractor.ID, tenantID, eventCreatedBy,
			contractor.CompanyName, contractor.Email, contractor.Specialties,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(ctx, contractor, tenantID), nil
}

// GetContractor retrieves a contractor by ID
func (s *ContractorService) GetContractor(ctx context.Context, contractorID, tenantID domain.ID) (*ContractorResponse, error) {
	contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, contractorID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrContractorNotFound
		}
		return nil, fmt.Errorf("failed to get contractor: %w", err)
	}

	return s.toResponse(ctx, contractor, tenantID), nil
}

// UpdateContractor updates an existing contractor
func (s *ContractorService) UpdateContractor(ctx context.Context, contractorID domain.ID, req *UpdateContractorRequest, tenantID domain.ID) (*ContractorResponse, error) {
	// Retrieve existing contractor
	contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, contractorID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrContractorNotFound
		}
		return nil, fmt.Errorf("failed to get contractor: %w", err)
	}

	// Check for duplicates on changed fields
	if req.Email != nil && *req.Email != contractor.Email {
		if err := s.checkEmailDuplicate(ctx, *req.Email, tenantID); err != nil {
			return nil, err
		}
	}
	if req.Phone != nil && *req.Phone != contractor.Phone {
		if err := s.checkPhoneDuplicate(ctx, *req.Phone, tenantID); err != nil {
			return nil, err
		}
	}
	if req.LicenseNumber != nil && *req.LicenseNumber != contractor.LicenseNumber {
		if err := s.checkLicenseDuplicate(ctx, *req.LicenseNumber, tenantID); err != nil {
			return nil, err
		}
	}

	// Apply updates
	if req.CompanyName != nil {
		contractor.CompanyName = *req.CompanyName
	}
	if req.ContactName != nil {
		contractor.ContactName = *req.ContactName
	}
	if req.Email != nil {
		contractor.Email = *req.Email
	}
	if req.Phone != nil {
		contractor.Phone = *req.Phone
	}
	if req.AlternatePhone != nil {
		contractor.AlternatePhone = *req.AlternatePhone
	}
	if req.Website != nil {
		contractor.Website = *req.Website
	}
	if req.Address != nil {
		contractor.Address = req.Address
	}
	if req.LicenseNumber != nil {
		contractor.LicenseNumber = *req.LicenseNumber
	}
	if req.LicenseExpiry != nil {
		contractor.LicenseExpiry = req.LicenseExpiry
	}
	if req.InsuranceInfo != nil {
		contractor.InsuranceInfo = req.InsuranceInfo
	}
	if req.TaxID != nil {
		contractor.TaxID = *req.TaxID
	}
	if req.BusinessType != nil {
		contractor.BusinessType = *req.BusinessType
	}
	if req.Specialties != nil {
		contractor.Specialties = req.Specialties
	}
	if req.ServiceAreas != nil {
		contractor.ServiceAreas = req.ServiceAreas
	}
	if req.Certifications != nil {
		contractor.Certifications = req.Certifications
	}
	if req.AvailabilitySchedule != nil {
		contractor.AvailabilitySchedule = req.AvailabilitySchedule
	}
	if req.EmergencyAvailable != nil {
		contractor.EmergencyAvailable = *req.EmergencyAvailable
	}
	if req.HourlyRate != nil {
		contractor.HourlyRate = req.HourlyRate
	}
	if req.MinimumCharge != nil {
		contractor.MinimumCharge = req.MinimumCharge
	}
	if req.PaymentTerms != nil {
		contractor.PaymentTerms = *req.PaymentTerms
	}
	if req.ContractStartDate != nil {
		contractor.ContractStartDate = req.ContractStartDate
	}
	if req.ContractEndDate != nil {
		contractor.ContractEndDate = req.ContractEndDate
	}
	if req.PreferredVendor != nil {
		contractor.PreferredVendor = *req.PreferredVendor
	}
	if req.PreferredContactMethod != nil {
		contractor.PreferredContactMethod = *req.PreferredContactMethod
	}
	if req.Documents != nil {
		contractor.Documents = req.Documents
	}
	if req.Notes != nil {
		contractor.Notes = *req.Notes
	}
	if req.Tags != nil {
		contractor.Tags = req.Tags
	}

	// Validate updated entity
	if err := contractor.IsValid(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidContractorData, err)
	}

	// Save changes
	if err := s.contractorRepo.Update(ctx, contractor); err != nil {
		return nil, fmt.Errorf("failed to update contractor: %w", err)
	}

	// Sync the matching financial.vendors row.
	updatedBy := domain.NewID() // Placeholder - should be from authenticated user
	if err := s.syncVendorFromContractor(ctx, contractor, "update", tenantID, updatedBy); err != nil {
		return nil, fmt.Errorf("failed to sync vendor for contractor update: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		event := maintenanceDomain.NewContractorUpdatedEvent(
			contractor.ID, tenantID, updatedBy,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(ctx, contractor, tenantID), nil
}

// ActivateContractor activates a contractor
func (s *ContractorService) ActivateContractor(ctx context.Context, contractorID, tenantID domain.ID) (*ContractorResponse, error) {
	contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, contractorID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrContractorNotFound
		}
		return nil, fmt.Errorf("failed to get contractor: %w", err)
	}

	if err := contractor.Activate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidContractorTransition, err)
	}

	if err := s.contractorRepo.Update(ctx, contractor); err != nil {
		return nil, fmt.Errorf("failed to activate contractor: %w", err)
	}

	activatedBy := domain.NewID() // Placeholder - should be from authenticated user

	// Sync the matching financial.vendors row.
	if err := s.syncVendorFromContractor(ctx, contractor, "status_change", tenantID, activatedBy); err != nil {
		return nil, fmt.Errorf("failed to sync vendor for contractor activation: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		event := maintenanceDomain.NewContractorActivatedEvent(
			contractor.ID, tenantID, activatedBy,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(ctx, contractor, tenantID), nil
}

// DeactivateContractor deactivates a contractor
func (s *ContractorService) DeactivateContractor(ctx context.Context, contractorID, tenantID domain.ID, reason string) (*ContractorResponse, error) {
	contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, contractorID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrContractorNotFound
		}
		return nil, fmt.Errorf("failed to get contractor: %w", err)
	}

	contractor.Deactivate(reason)

	if err := s.contractorRepo.Update(ctx, contractor); err != nil {
		return nil, fmt.Errorf("failed to deactivate contractor: %w", err)
	}

	deactivatedBy := domain.NewID() // Placeholder - should be from authenticated user

	// Sync the matching financial.vendors row.
	if err := s.syncVendorFromContractor(ctx, contractor, "status_change", tenantID, deactivatedBy); err != nil {
		return nil, fmt.Errorf("failed to sync vendor for contractor deactivation: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		event := maintenanceDomain.NewContractorDeactivatedEvent(
			contractor.ID, tenantID, deactivatedBy, reason,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(ctx, contractor, tenantID), nil
}

// SuspendContractor suspends a contractor
func (s *ContractorService) SuspendContractor(ctx context.Context, contractorID, tenantID domain.ID, reason string) (*ContractorResponse, error) {
	contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, contractorID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrContractorNotFound
		}
		return nil, fmt.Errorf("failed to get contractor: %w", err)
	}

	contractor.Suspend(reason)

	if err := s.contractorRepo.Update(ctx, contractor); err != nil {
		return nil, fmt.Errorf("failed to suspend contractor: %w", err)
	}

	suspendedBy := domain.NewID() // Placeholder - should be from authenticated user

	// Sync the matching financial.vendors row.
	if err := s.syncVendorFromContractor(ctx, contractor, "status_change", tenantID, suspendedBy); err != nil {
		return nil, fmt.Errorf("failed to sync vendor for contractor suspension: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		event := maintenanceDomain.NewContractorSuspendedEvent(
			contractor.ID, tenantID, suspendedBy, reason,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(ctx, contractor, tenantID), nil
}

// BlacklistContractor blacklists a contractor
func (s *ContractorService) BlacklistContractor(ctx context.Context, contractorID, tenantID domain.ID, reason string) (*ContractorResponse, error) {
	contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, contractorID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrContractorNotFound
		}
		return nil, fmt.Errorf("failed to get contractor: %w", err)
	}

	contractor.Blacklist(reason)

	if err := s.contractorRepo.Update(ctx, contractor); err != nil {
		return nil, fmt.Errorf("failed to blacklist contractor: %w", err)
	}

	blacklistedBy := domain.NewID() // Placeholder - should be from authenticated user

	// Sync the matching financial.vendors row.
	if err := s.syncVendorFromContractor(ctx, contractor, "status_change", tenantID, blacklistedBy); err != nil {
		return nil, fmt.Errorf("failed to sync vendor for contractor blacklisting: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		event := maintenanceDomain.NewContractorBlacklistedEvent(
			contractor.ID, tenantID, blacklistedBy, reason,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(ctx, contractor, tenantID), nil
}

// UpdateContractorRating updates a contractor's rating
func (s *ContractorService) UpdateContractorRating(ctx context.Context, contractorID, tenantID domain.ID, req *UpdateContractorRatingRequest) (*ContractorResponse, error) {
	contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, contractorID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrContractorNotFound
		}
		return nil, fmt.Errorf("failed to get contractor: %w", err)
	}

	contractor.UpdateRating(req.QualityRating, req.TimelinessRating, req.CommunicationRating, req.ProfessionalismRating)

	if err := s.contractorRepo.Update(ctx, contractor); err != nil {
		return nil, fmt.Errorf("failed to update contractor rating: %w", err)
	}

	return s.toResponse(ctx, contractor, tenantID), nil
}

// UpdateAvailability updates a contractor's availability
func (s *ContractorService) UpdateAvailability(ctx context.Context, contractorID, tenantID domain.ID, req *UpdateAvailabilityRequest) (*ContractorResponse, error) {
	contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, contractorID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrContractorNotFound
		}
		return nil, fmt.Errorf("failed to get contractor: %w", err)
	}

	// Update availability - initialize if nil
	if contractor.AvailabilitySchedule == nil {
		contractor.AvailabilitySchedule = &maintenanceDomain.ContractorAvailability{}
	}
	contractor.AvailabilitySchedule.IsActive = req.IsActive
	contractor.AvailabilitySchedule.WorkingHours = req.WorkingHours
	contractor.EmergencyAvailable = req.EmergencyAvailable
	contractor.AvailabilitySchedule.MaxConcurrentJobs = req.MaxConcurrentJobs
	contractor.AvailabilitySchedule.BookedUntil = req.BookedUntil
	if req.Blackout != nil {
		contractor.AvailabilitySchedule.Blackout = req.Blackout
	}

	if err := s.contractorRepo.Update(ctx, contractor); err != nil {
		return nil, fmt.Errorf("failed to update contractor availability: %w", err)
	}

	return s.toResponse(ctx, contractor, tenantID), nil
}

// Query methods

// ListContractors retrieves contractors with pagination
func (s *ContractorService) ListContractors(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*ContractorResponse, error) {
	contractors, err := s.contractorRepo.List(ctx, tenantID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list contractors: %w", err)
	}

	// Initialize as empty slice to ensure JSON serializes as [] instead of null
	responses := make([]*ContractorResponse, 0, len(contractors))
	for _, contractor := range contractors {
		responses = append(responses, s.toResponse(ctx, contractor, tenantID))
	}

	return responses, nil
}

// SearchContractors searches for contractors based on criteria
func (s *ContractorService) SearchContractors(ctx context.Context, criteria maintenanceDomain.ContractorSearchCriteria) ([]*ContractorResponse, error) {
	contractors, err := s.contractorRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search contractors: %w", err)
	}

	// Initialize as empty slice to ensure JSON serializes as [] instead of null
	responses := make([]*ContractorResponse, 0, len(contractors))
	for _, contractor := range contractors {
		responses = append(responses, s.toResponse(ctx, contractor, criteria.TenantID))
	}

	return responses, nil
}

// FindAvailableContractors finds available contractors for a specific category
func (s *ContractorService) FindAvailableContractors(ctx context.Context, category maintenanceDomain.MaintenanceCategory, tenantID domain.ID) ([]*ContractorAvailabilityResponse, error) {
	contractors, err := s.contractorRepo.FindAvailableForCategory(ctx, category, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find available contractors: %w", err)
	}

	// Initialize as empty slice to ensure JSON serializes as [] instead of null
	responses := make([]*ContractorAvailabilityResponse, 0, len(contractors))
	for _, contractor := range contractors {
		responses = append(responses, s.toAvailabilityResponse(contractor))
	}

	return responses, nil
}

// FindContractorsForEmergency finds contractors available for emergency work
func (s *ContractorService) FindContractorsForEmergency(ctx context.Context, category maintenanceDomain.MaintenanceCategory, tenantID domain.ID) ([]*ContractorAvailabilityResponse, error) {
	contractors, err := s.contractorRepo.FindAvailableForEmergency(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find emergency contractors: %w", err)
	}

	// Filter by category
	filteredContractors := make([]*maintenanceDomain.Contractor, 0)
	for _, contractor := range contractors {
		if contractor.HasSpecialty(category) {
			filteredContractors = append(filteredContractors, contractor)
		}
	}

	// Initialize as empty slice to ensure JSON serializes as [] instead of null
	responses := make([]*ContractorAvailabilityResponse, 0, len(filteredContractors))
	for _, contractor := range filteredContractors {
		responses = append(responses, s.toAvailabilityResponse(contractor))
	}

	return responses, nil
}

// GetContractorsWithExpiringInsurance gets contractors with expiring insurance
func (s *ContractorService) GetContractorsWithExpiringInsurance(ctx context.Context, withinDays int, tenantID domain.ID) ([]*ContractorResponse, error) {
	contractors, err := s.contractorRepo.FindWithExpiringInsurance(ctx, withinDays, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get contractors with expiring insurance: %w", err)
	}

	// Initialize as empty slice to ensure JSON serializes as [] instead of null
	responses := make([]*ContractorResponse, 0, len(contractors))
	for _, contractor := range contractors {
		responses = append(responses, s.toResponse(ctx, contractor, tenantID))
	}

	return responses, nil
}

// GetContractorsWithExpiringCertifications gets contractors with expiring certifications
func (s *ContractorService) GetContractorsWithExpiringCertifications(ctx context.Context, withinDays int, tenantID domain.ID) ([]*ContractorResponse, error) {
	contractors, err := s.contractorRepo.FindWithExpiringCertifications(ctx, withinDays, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get contractors with expiring certifications: %w", err)
	}

	// Initialize as empty slice to ensure JSON serializes as [] instead of null
	responses := make([]*ContractorResponse, 0, len(contractors))
	for _, contractor := range contractors {
		responses = append(responses, s.toResponse(ctx, contractor, tenantID))
	}

	return responses, nil
}

// Helper methods

func (s *ContractorService) validateCreateRequest(req *CreateContractorRequest) error {
	if req.CompanyName == "" {
		return errors.New("company name is required")
	}
	if req.ContactName == "" {
		return errors.New("contact name is required")
	}
	if req.Email == "" {
		return errors.New("email is required")
	}
	if req.Phone == "" {
		return errors.New("phone is required")
	}
	if len(req.Specialties) == 0 {
		return errors.New("at least one specialty is required")
	}
	if !maintenanceDomain.IsValidBusinessType(req.BusinessType) {
		return errors.New("invalid business type")
	}

	// Validate specialties
	for _, specialty := range req.Specialties {
		if !maintenanceDomain.IsValidMaintenanceCategory(specialty) {
			return fmt.Errorf("invalid specialty: %s", specialty)
		}
	}

	return nil
}

func (s *ContractorService) checkForDuplicates(ctx context.Context, email, phone, license string, tenantID domain.ID) error {
	if err := s.checkEmailDuplicate(ctx, email, tenantID); err != nil {
		return err
	}
	if err := s.checkPhoneDuplicate(ctx, phone, tenantID); err != nil {
		return err
	}
	if license != "" {
		if err := s.checkLicenseDuplicate(ctx, license, tenantID); err != nil {
			return err
		}
	}
	return nil
}

func (s *ContractorService) checkEmailDuplicate(ctx context.Context, email string, tenantID domain.ID) error {
	_, err := s.contractorRepo.GetByEmail(ctx, email, tenantID)
	if err == nil {
		return ErrDuplicateContractorEmail
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("failed to check email duplicate: %w", err)
	}
	return nil
}

func (s *ContractorService) checkPhoneDuplicate(ctx context.Context, phone string, tenantID domain.ID) error {
	_, err := s.contractorRepo.GetByPhone(ctx, phone, tenantID)
	if err == nil {
		return ErrDuplicateContractorPhone
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("failed to check phone duplicate: %w", err)
	}
	return nil
}

func (s *ContractorService) checkLicenseDuplicate(ctx context.Context, license string, tenantID domain.ID) error {
	_, err := s.contractorRepo.GetByLicenseNumber(ctx, license, tenantID)
	if err == nil {
		return ErrDuplicateContractorLicense
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("failed to check license duplicate: %w", err)
	}
	return nil
}

func (s *ContractorService) toResponse(ctx context.Context, contractor *maintenanceDomain.Contractor, tenantID domain.ID) *ContractorResponse {
	response := &ContractorResponse{
		Contractor:  contractor,
		IsAvailable: contractor.CanAcceptJobs(),
	}

	// Get current work orders count (only if repository is available)
	if s.workOrderRepo != nil {
		if count, err := s.workOrderRepo.CountByContractor(ctx, contractor.ID, tenantID); err == nil {
			response.CurrentWorkOrders = count
		}

		// Get completed work orders this month
		startOfMonth := time.Now().Truncate(24*time.Hour).AddDate(0, 0, -time.Now().Day()+1)
		endOfMonth := startOfMonth.AddDate(0, 1, -1)
		if completed, err := s.workOrderRepo.FindCompletedInRange(ctx, startOfMonth, endOfMonth, tenantID); err == nil {
			var contractorCompleted int64
			for _, wo := range completed {
				if wo.ContractorID != nil && *wo.ContractorID == contractor.ID {
					contractorCompleted++
				}
			}
			response.CompletedThisMonth = contractorCompleted
		}
	}

	// Set insurance status (with nil check)
	if contractor.InsuranceInfo == nil || !contractor.InsuranceInfo.HasInsurance {
		response.InsuranceStatus = "none"
	} else if contractor.IsInsuranceExpired() {
		response.InsuranceStatus = "expired"
	} else if contractor.IsInsuranceExpiringSoon() {
		response.InsuranceStatus = "expiring_soon"
	} else {
		response.InsuranceStatus = "valid"
	}

	// Get expiring certifications
	response.ExpiringCertifications = contractor.GetExpiringSoonCertifications()

	return response
}

func (s *ContractorService) toAvailabilityResponse(contractor *maintenanceDomain.Contractor) *ContractorAvailabilityResponse {
	response := &ContractorAvailabilityResponse{
		ContractorID:          contractor.ID,
		CompanyName:           contractor.CompanyName,
		IsAvailable:           contractor.CanAcceptJobs(),
		AvailableForEmergency: contractor.IsAvailableForEmergency(),
		CurrentWorkload:       0,
		MaxConcurrentJobs:     5,
		BookedUntil:           nil,
		Rating:                contractor.Rating,
		Specialties:           contractor.Specialties,
		HourlyRate:            contractor.HourlyRate,
		EstimatedResponseTime: contractor.AverageResponseTime,
	}

	// Get availability details if available
	if contractor.AvailabilitySchedule != nil {
		response.CurrentWorkload = contractor.AvailabilitySchedule.CurrentWorkload
		response.MaxConcurrentJobs = contractor.AvailabilitySchedule.MaxConcurrentJobs
		response.BookedUntil = contractor.AvailabilitySchedule.BookedUntil
	}

	return response
} // syncVendorFromContractor delegates to the ContractorVendorSyncer port so the
// contractor and its paired financial vendor row stay in lockstep. It must be called
// after the contractor mutation has been persisted. operation must be one of
// "create", "update", or "status_change". nil-safe when no syncer is wired.
func (s *ContractorService) syncVendorFromContractor(
	ctx context.Context,
	c *maintenanceDomain.Contractor,
	operation string,
	tenantID, actorID domain.ID,
) error {
	if s.vendorSync == nil {
		// vendor sync not wired (e.g. unit tests that don't exercise it)
		return nil
	}
	// Tenant guard: the contractor must belong to the given tenant.
	if c.TenantID != tenantID {
		return fmt.Errorf("contractor tenant %s does not match expected tenant %s", c.TenantID, tenantID)
	}
	return s.vendorSync.SyncVendorFromContractor(ctx, c, operation, tenantID, actorID)
}
