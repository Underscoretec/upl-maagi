package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/modules/rental/application/interfaces"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedServices "maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
)

// Error definitions for ProspectService
var (
	ErrProspectNotFound             = errors.New("prospect not found")
	ErrProspectAlreadyExists        = errors.New("prospect with this email already exists")
	ErrInvalidProspectData          = errors.New("invalid prospect data")
	ErrUnauthorizedProspectAccess   = errors.New("unauthorized access to prospect")
	ErrProspectCannotBeDeleted      = errors.New("prospect cannot be deleted")
	ErrInvalidStatusTransition      = errors.New("invalid prospect status transition")
	ErrDuplicateProspectEmail       = errors.New("email address already in use by another prospect")
	ErrDuplicateProspectPhone       = errors.New("phone number already in use by another prospect")
	ErrProspectNotApproved          = errors.New("prospect is not in approved status")
	ErrProspectAlreadyConverted     = errors.New("prospect has already been converted to renter")
	ErrVettingNotComplete           = errors.New("vetting workflow not complete")
	ErrApplicationAlreadySubmitted  = errors.New("application has already been submitted")
	ErrApplicationNotSubmitted      = errors.New("application has not been submitted")
	ErrProspectAlreadyInVetting     = errors.New("prospect is already in vetting process")
	ErrTransitionActionNotAvailable = errors.New("transition action not available for current prospect status")
)

// ProspectService handles all business logic for prospect management
type ProspectService struct {
	prospectRepo               rentalDomain.ProspectRepository
	vettingRepo                rentalDomain.VettingWorkflowRepository
	renterProfileRepo          rentalDomain.RenterProfileRepository
	workflowService            *sharedServices.WorkflowConfigService
	stageDocumentGenerator     interfaces.StageDocumentGenerator
	leaseDocumentGenerator     interfaces.LeaseAgreementGenerator
	firstInvoiceDraftGenerator interfaces.FirstInvoiceDraftGenerator
	leaseService               *LeaseService
	unitRepo                   propertyDomain.UnitRepository

	// Proforma lifecycle (create-lease UX consolidation, increment 5). See prospect_proforma_service.go.
	proformaRepo     rentalDomain.ProspectProformaRepository
	proformaComposer ProformaSnapshotComposer
	proformaDocs     ProformaAgreedDocumentGenerator
	proformaApproval ProformaApprovalEvaluator
	proformaValidity ProformaValidityResolver
}

// SetStageDocumentGenerator sets the synchronous document generator for workflow stage transitions.
func (s *ProspectService) SetStageDocumentGenerator(gen interfaces.StageDocumentGenerator) {
	s.stageDocumentGenerator = gen
}

// SetLeaseDocumentGenerator sets the synchronous lease agreement (contract)
// generator, called at the create_lease transition so the unsigned contract
// is produced as soon as the draft lease + renter exist.
func (s *ProspectService) SetLeaseDocumentGenerator(gen interfaces.LeaseAgreementGenerator) {
	s.leaseDocumentGenerator = gen
}

// SetFirstInvoiceDraftGenerator sets the synchronous pre-activation DRAFT
// First Invoice generator (Phase 2 — prospect-to-renter migration), called
// right after AssociateRenter at the create_lease transition so the draft
// exists (ledger-neutral — no invoice.created event) as soon as the lease's
// client_id is set. Nil-safe: leaving it unset means create_lease never
// drafts a First Invoice (the pre-Phase-2 behaviour — it is still generated
// at sign/activation).
func (s *ProspectService) SetFirstInvoiceDraftGenerator(gen interfaces.FirstInvoiceDraftGenerator) {
	s.firstInvoiceDraftGenerator = gen
}

// SetLeaseService sets the lease service for auto-creating draft leases during prospect transitions.
func (s *ProspectService) SetLeaseService(svc *LeaseService) {
	s.leaseService = svc
}

// SetUnitRepo sets the unit repository for resolving property → unit during lease creation.
func (s *ProspectService) SetUnitRepo(repo propertyDomain.UnitRepository) {
	s.unitRepo = repo
}

// prospectStageToActionMap translates a workflow stage ID to the action name
// exposed on the API. Used when building the available-transitions list.
var prospectStageToActionMap = map[string]string{
	"visiting":         "schedule_visit",
	"applicant":        "submit_application",
	"in_vetting":       "start_vetting",
	"approved":         "approve",
	"lease_created":    "create_lease",
	"payment_received": "record_payment",
	"pre_delivery":     "schedule_inspection",
	"delivering":       "start_delivery",
	"keys_handed_over": "hand_over_keys",
	"renter":           "convert_to_renter",
}

// prospectActionToStageMap is the reverse of prospectStageToActionMap.
// Used in TransitionProspect to determine the target status from an action name.
var prospectActionToStageMap = map[string]string{
	"schedule_visit":      "visiting",
	"submit_application":  "applicant",
	"start_vetting":       "in_vetting",
	"approve":             "approved",
	"create_lease":        "lease_created",
	"record_payment":      "payment_received",
	"schedule_inspection": "pre_delivery",
	"start_delivery":      "delivering",
	"hand_over_keys":      "keys_handed_over",
	"convert_to_renter":   "renter",
}

// Request/Response DTOs

type CreateProspectRequest struct {
	Email                string                   `json:"email" binding:"required,email"`
	FirstName            string                   `json:"first_name" binding:"required"`
	LastName             string                   `json:"last_name" binding:"required"`
	PhoneNumber          string                   `json:"phone_number" binding:"required"`
	Salutation           string                   `json:"salutation,omitempty"`      // title code: mr, mrs, miss, dr, me, pr
	EngagementType       string                   `json:"engagement_type,omitempty"` // rental (default) | sales | tax
	InterestedProperties []domain.ID              `json:"interested_properties,omitempty"`
	DesiredMoveDate      *time.Time               `json:"desired_move_date,omitempty"`
	BudgetRange          *rentalDomain.MoneyRange `json:"budget_range,omitempty"`
	Source               string                   `json:"source,omitempty"` // website, agent, referral, walk_in
	SourceDetails        map[string]interface{}   `json:"source_details,omitempty"`
	ReferrerID           *domain.ID               `json:"referrer_id,omitempty"`
	Notes                string                   `json:"notes,omitempty"`
	Tags                 []string                 `json:"tags,omitempty"`
}

type UpdateProspectRequest struct {
	FirstName            *string                  `json:"first_name,omitempty"`
	LastName             *string                  `json:"last_name,omitempty"`
	PhoneNumber          *string                  `json:"phone_number,omitempty"`
	Salutation           *string                  `json:"salutation,omitempty"` // nil = unchanged; "" clears
	InterestedProperties *[]domain.ID             `json:"interested_properties,omitempty"`
	DesiredMoveDate      *time.Time               `json:"desired_move_date,omitempty"`
	BudgetRange          *rentalDomain.MoneyRange `json:"budget_range,omitempty"`
	Notes                *string                  `json:"notes,omitempty"`
	Tags                 *[]string                `json:"tags,omitempty"`
	EngagementType       *string                  `json:"engagement_type,omitempty"`
}

// SalutationValid reports whether the salutation code is valid (or empty).
func (r CreateProspectRequest) SalutationValid() bool {
	return domain.IsValidSalutationCode(r.Salutation)
}

// SalutationValid reports whether the provided salutation code is valid (or empty).
func (r UpdateProspectRequest) SalutationValid() bool {
	return r.Salutation == nil || domain.IsValidSalutationCode(*r.Salutation)
}

type SubmitApplicationRequest struct {
	PersonalInfo       rentalDomain.PersonalInformation   `json:"personal_info" binding:"required"`
	EmploymentInfo     rentalDomain.EmploymentInformation `json:"employment_info" binding:"required"`
	References         []rentalDomain.Reference           `json:"references,omitempty"`
	Documents          []rentalDomain.Document            `json:"documents,omitempty"`
	ConsentCreditCheck bool                               `json:"consent_credit_check"`
}

type ApproveProspectRequest struct {
	Reason      string `json:"reason,omitempty"`
	ApprovedBy  domain.ID
	AutoConvert bool `json:"auto_convert"` // Automatically convert to renter
}

type RejectProspectRequest struct {
	Reason     string `json:"reason" binding:"required"`
	RejectedBy domain.ID
}

type ConvertToRenterRequest struct {
	LeaseID     *domain.ID `json:"lease_id,omitempty"`
	PropertyID  domain.ID  `json:"property_id" binding:"required"`
	MoveInDate  time.Time  `json:"move_in_date" binding:"required"`
	Notes       string     `json:"notes,omitempty"`
	ConvertedBy domain.ID
}

type TransitionProspectRequest struct {
	// Action is the transition action to perform (e.g. "approve", "reject", "schedule_visit").
	// Required. The set of allowed actions for a given prospect is returned by
	// GetAvailableTransitions.
	Action string `json:"action" binding:"required"`

	// Reason is an optional human-readable explanation for the transition.
	// Some actions (e.g. "reject") treat a non-empty Reason as mandatory at the
	// domain level.
	Reason string `json:"reason,omitempty"`

	// Lease, when present on a create_lease transition, carries the operator's
	// create-lease wizard inputs (rent, deposit, dates, lease type, composition
	// choice, commission override, fees, cadence). The prospect flow forces the
	// unit (resolved from the prospect), the renter (linked later at conversion)
	// and draft status; everything else is honoured. Omitted = budget-derived
	// defaults, so the bare transition keeps working unchanged.
	Lease *CreateLeaseRequest `json:"lease,omitempty"`
}

type ProspectResponse struct {
	Prospect *rentalDomain.Prospect `json:"prospect"`
}

type ProspectsListResponse struct {
	Prospects []*rentalDomain.Prospect `json:"prospects"`
	Total     int64                    `json:"total"`
	Page      int                      `json:"page"`
	PageSize  int                      `json:"page_size"`
}

type ProspectStatusResponse struct {
	ProspectID             domain.ID                       `json:"prospect_id"`
	Status                 rentalDomain.ProspectStatus     `json:"status"`
	StatusHistory          []rentalDomain.StatusTransition `json:"status_history"`
	ApplicationSubmittedAt *time.Time                      `json:"application_submitted_at,omitempty"`
	VettingStartedAt       *time.Time                      `json:"vetting_started_at,omitempty"`
	ApprovedAt             *time.Time                      `json:"approved_at,omitempty"`
	ConvertedToRenterAt    *time.Time                      `json:"converted_to_renter_at,omitempty"`
	RejectedAt             *time.Time                      `json:"rejected_at,omitempty"`
	CanSubmitApplication   bool                            `json:"can_submit_application"`
	CanBeApproved          bool                            `json:"can_be_approved"`
	CanBeRejected          bool                            `json:"can_be_rejected"`
	CanBeConvertedToRenter bool                            `json:"can_be_converted_to_renter"`
}

type VettingStatusResponse struct {
	ProspectID        domain.ID                  `json:"prospect_id"`
	VettingWorkflowID *domain.ID                 `json:"vetting_workflow_id,omitempty"`
	Status            rentalDomain.VettingStatus `json:"status"`
	OverallScore      float64                    `json:"overall_score"`
	PassThreshold     float64                    `json:"pass_threshold"`
	CompletedSteps    int                        `json:"completed_steps"`
	TotalSteps        int                        `json:"total_steps"`
	EstimatedDuration *time.Duration             `json:"estimated_duration,omitempty"`
	ActualDuration    *time.Duration             `json:"actual_duration,omitempty"`
	StartedAt         *time.Time                 `json:"started_at,omitempty"`
	CompletedAt       *time.Time                 `json:"completed_at,omitempty"`
	Passed            bool                       `json:"passed"`
	FailureReasons    []string                   `json:"failure_reasons,omitempty"`
}

// NewProspectService creates a new ProspectService instance.
// workflowService may be nil; when nil the GetAvailableTransitions and
// TransitionProspect methods will return an error indicating that the workflow
// service is not configured.
func NewProspectService(
	prospectRepo rentalDomain.ProspectRepository,
	vettingRepo rentalDomain.VettingWorkflowRepository,
	renterProfileRepo rentalDomain.RenterProfileRepository,
	workflowService *sharedServices.WorkflowConfigService,
) *ProspectService {
	return &ProspectService{
		prospectRepo:      prospectRepo,
		vettingRepo:       vettingRepo,
		renterProfileRepo: renterProfileRepo,
		workflowService:   workflowService,
	}
}

// CreateProspect creates a new prospect with initial status "prospect"
func (s *ProspectService) CreateProspect(ctx context.Context, req CreateProspectRequest, tenantID, createdBy domain.ID) (*ProspectResponse, error) {
	if !req.SalutationValid() {
		return nil, fmt.Errorf("%w: salutation", ErrInvalidProspectData)
	}

	// Check for duplicate email
	existingByEmail, err := s.prospectRepo.GetByEmail(ctx, req.Email, tenantID)
	if err == nil && existingByEmail != nil {
		return nil, ErrDuplicateProspectEmail
	}

	// Check for duplicate phone
	existingByPhone, err := s.prospectRepo.GetByPhone(ctx, req.PhoneNumber, tenantID)
	if err == nil && existingByPhone != nil {
		return nil, ErrDuplicateProspectPhone
	}

	// Create new prospect using domain factory
	prospect, err := rentalDomain.NewProspect(
		req.Email,
		req.FirstName,
		req.LastName,
		req.PhoneNumber,
		tenantID,
		createdBy,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidProspectData, err)
	}

	// Set optional fields
	prospect.Salutation = domain.SalutationPtr(req.Salutation)
	if req.EngagementType != "" {
		prospect.SetEngagementType(rentalDomain.ProspectEngagementType(req.EngagementType))
	}
	if len(req.InterestedProperties) > 0 {
		prospect.InterestedProperties = req.InterestedProperties
	}
	if req.DesiredMoveDate != nil {
		prospect.DesiredMoveDate = req.DesiredMoveDate
	}
	if req.BudgetRange != nil {
		prospect.BudgetRange = *req.BudgetRange
	}
	if req.Source != "" {
		prospect.Source = req.Source
	}
	if req.SourceDetails != nil {
		prospect.SourceDetails = req.SourceDetails
	}
	if req.ReferrerID != nil {
		prospect.ReferrerID = req.ReferrerID
	}
	if req.Notes != "" {
		prospect.Notes = req.Notes
	}
	if len(req.Tags) > 0 {
		prospect.Tags = req.Tags
	}

	// Save prospect (will publish domain events via outbox)
	if err := s.prospectRepo.Save(ctx, prospect); err != nil {
		return nil, fmt.Errorf("failed to create prospect: %w", err)
	}

	return &ProspectResponse{Prospect: prospect}, nil
}

// GetProspectByID retrieves a prospect by ID with tenant isolation
func (s *ProspectService) GetProspectByID(ctx context.Context, id, tenantID domain.ID) (*ProspectResponse, error) {
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, id, tenantID)
	if err != nil {
		return nil, ErrProspectNotFound
	}

	return &ProspectResponse{Prospect: prospect}, nil
}

// UpdateProspect updates an existing prospect's information
func (s *ProspectService) UpdateProspect(ctx context.Context, id, tenantID, updatedBy domain.ID, req UpdateProspectRequest) (*ProspectResponse, error) {
	// Retrieve existing prospect
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, id, tenantID)
	if err != nil {
		return nil, ErrProspectNotFound
	}

	if !req.SalutationValid() {
		return nil, fmt.Errorf("%w: salutation", ErrInvalidProspectData)
	}

	// Update fields if provided
	if req.Salutation != nil {
		prospect.Salutation = domain.SalutationPtr(*req.Salutation)
	}
	if req.FirstName != nil {
		prospect.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		prospect.LastName = *req.LastName
	}
	if req.PhoneNumber != nil {
		// Check for duplicate phone
		existingByPhone, err := s.prospectRepo.GetByPhone(ctx, *req.PhoneNumber, tenantID)
		if err == nil && existingByPhone != nil && existingByPhone.ID != prospect.ID {
			return nil, ErrDuplicateProspectPhone
		}
		prospect.PhoneNumber = *req.PhoneNumber
	}
	if req.InterestedProperties != nil {
		prospect.InterestedProperties = *req.InterestedProperties
	}
	if req.DesiredMoveDate != nil {
		prospect.DesiredMoveDate = req.DesiredMoveDate
	}
	if req.BudgetRange != nil {
		prospect.BudgetRange = *req.BudgetRange
	}
	if req.Notes != nil {
		prospect.Notes = *req.Notes
	}
	if req.Tags != nil {
		prospect.Tags = *req.Tags
	}
	if req.EngagementType != nil {
		prospect.SetEngagementType(rentalDomain.NormalizeProspectEngagementType(rentalDomain.ProspectEngagementType(*req.EngagementType)))
	}

	prospect.UpdatedBy = updatedBy
	prospect.UpdatedAt = time.Now()

	// Save updated prospect
	if err := s.prospectRepo.Save(ctx, prospect); err != nil {
		return nil, fmt.Errorf("failed to update prospect: %w", err)
	}

	return &ProspectResponse{Prospect: prospect}, nil
}

// DeleteProspect soft deletes a prospect
func (s *ProspectService) DeleteProspect(ctx context.Context, id, tenantID domain.ID) error {
	// Retrieve prospect to validate existence and status
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, id, tenantID)
	if err != nil {
		return ErrProspectNotFound
	}

	// Check if prospect can be deleted
	// Cannot delete if already converted to renter or if currently in vetting
	if prospect.Status == rentalDomain.ProspectStatusRenter ||
		prospect.Status == rentalDomain.ProspectStatusInVetting {
		return ErrProspectCannotBeDeleted
	}

	return s.prospectRepo.Delete(ctx, id)
}

// SubmitApplication transitions prospect to applicant status and starts vetting
func (s *ProspectService) SubmitApplication(ctx context.Context, prospectID, tenantID, submittedBy domain.ID, req SubmitApplicationRequest) (*ProspectResponse, error) {
	// Retrieve prospect
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, prospectID, tenantID)
	if err != nil {
		return nil, ErrProspectNotFound
	}

	// Validate status transition
	if prospect.ApplicationSubmittedAt != nil {
		return nil, ErrApplicationAlreadySubmitted
	}

	if !prospect.Status.CanTransitionTo(rentalDomain.ProspectStatusApplicant) {
		return nil, ErrInvalidStatusTransition
	}

	// Call domain method to submit application
	if err := prospect.SubmitApplication(
		req.PersonalInfo,
		req.EmploymentInfo,
		req.References,
		req.ConsentCreditCheck,
		submittedBy,
	); err != nil {
		// Input-validation failures surface as-is (mapped to HTTP 400 by the
		// handler); everything else is an internal failure.
		if errors.Is(err, rentalDomain.ErrApplicationValidation) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to submit application: %w", err)
	}

	// Add documents separately if provided
	if len(req.Documents) > 0 {
		prospect.Documents = append(prospect.Documents, req.Documents...)
	}

	// Save prospect (will publish ApplicationSubmittedEvent via outbox)
	if err := s.prospectRepo.Save(ctx, prospect); err != nil {
		return nil, fmt.Errorf("failed to save prospect after application submission: %w", err)
	}

	// Note: Vetting workflow will be started by the event handler responding to ApplicationSubmittedEvent
	// This keeps the service lean and follows event-driven architecture

	return &ProspectResponse{Prospect: prospect}, nil
}

// ApproveProspect manually approves a prospect after vetting
func (s *ProspectService) ApproveProspect(ctx context.Context, prospectID, tenantID domain.ID, req ApproveProspectRequest) (*ProspectResponse, error) {
	// Retrieve prospect
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, prospectID, tenantID)
	if err != nil {
		return nil, ErrProspectNotFound
	}

	// Validate status transition
	if !prospect.Status.CanTransitionTo(rentalDomain.ProspectStatusApproved) {
		return nil, ErrInvalidStatusTransition
	}

	// Call domain method to approve
	if err := prospect.Approve(req.ApprovedBy, req.Reason); err != nil {
		return nil, fmt.Errorf("failed to approve prospect: %w", err)
	}

	// Save prospect (will publish ProspectApprovedEvent via outbox)
	if err := s.prospectRepo.Save(ctx, prospect); err != nil {
		return nil, fmt.Errorf("failed to save approved prospect: %w", err)
	}

	// Synchronous document generation for the approval stage
	if s.stageDocumentGenerator != nil {
		entityRef := fmt.Sprintf("prospect:%s", prospect.ID.String())
		if genErr := s.stageDocumentGenerator.GenerateStageDocuments(
			ctx, prospect.TenantID, "prospect_to_renter", "approved", entityRef, req.ApprovedBy,
		); genErr != nil {
			log.Printf("WARN: synchronous document generation failed for approval (prospect %s): %v — NATS handler will retry",
				prospect.ID.String(), genErr)
		}
	}

	return &ProspectResponse{Prospect: prospect}, nil
}

// RejectProspect manually rejects a prospect
func (s *ProspectService) RejectProspect(ctx context.Context, prospectID, tenantID domain.ID, req RejectProspectRequest) (*ProspectResponse, error) {
	// Retrieve prospect
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, prospectID, tenantID)
	if err != nil {
		return nil, ErrProspectNotFound
	}

	// Validate status transition
	if !prospect.Status.CanTransitionTo(rentalDomain.ProspectStatusRejected) {
		return nil, ErrInvalidStatusTransition
	}

	// Call domain method to reject
	if err := prospect.Reject(req.RejectedBy, req.Reason); err != nil {
		return nil, fmt.Errorf("failed to reject prospect: %w", err)
	}

	// Save prospect (will publish ProspectRejectedEvent via outbox)
	if err := s.prospectRepo.Save(ctx, prospect); err != nil {
		return nil, fmt.Errorf("failed to save rejected prospect: %w", err)
	}

	return &ProspectResponse{Prospect: prospect}, nil
}

// ConvertToRenter converts a prospect to an active renter.
// Creates a renter profile, links it to the draft lease, and activates the lease.
func (s *ProspectService) ConvertToRenter(ctx context.Context, prospectID, tenantID domain.ID, req ConvertToRenterRequest) (*ProspectResponse, error) {
	// Retrieve prospect
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, prospectID, tenantID)
	if err != nil {
		return nil, ErrProspectNotFound
	}

	// Validate prospect can be converted (any post-approval status)
	convertibleStatuses := map[rentalDomain.ProspectStatus]bool{
		rentalDomain.ProspectStatusApproved:        true,
		rentalDomain.ProspectStatusLeaseCreated:    true,
		rentalDomain.ProspectStatusPaymentReceived: true,
		rentalDomain.ProspectStatusPreDelivery:     true,
		rentalDomain.ProspectStatusDelivering:      true,
		rentalDomain.ProspectStatusKeysHandedOver:  true,
	}
	if !convertibleStatuses[prospect.Status] {
		return nil, ErrProspectNotApproved
	}

	// Check if already converted. Note: RenterProfileID is set at create_lease now,
	// so it is NOT a "converted" signal — the converted timestamp is the one that
	// is set only when the prospect actually transitions to renter.
	if prospect.ConvertedToRenterAt != nil {
		return nil, ErrProspectAlreadyConverted
	}

	// Get-or-create the renter profile. It is normally created (status Upcoming)
	// at create_lease; this reuses it. It only creates one here as a fallback for
	// leases created outside the normal flow (e.g. the New Lease orchestrator, or
	// a direct approved → renter shortcut with no draft lease). Idempotent.
	renterProfile, err := s.ensureRenterProfile(ctx, prospect, tenantID, req.ConvertedBy)
	if err != nil {
		return nil, err
	}

	// Link renter to the lease and capture signature, stopping at "ready to
	// activate" — conversion does NOT activate (that is a separate, gated step).
	// A link failure is now fatal (previously swallowed as a WARN, which could
	// leave a converted prospect pointing at an unlinked lease).
	//
	// Prefer an explicitly-supplied lease (the New Lease orchestrator passes a
	// freshly-created lease when the prospect had none); otherwise reuse the
	// prospect's own draft lease. An explicit lease is also attached to the
	// prospect so Save persists the linkage.
	linkLeaseID := prospect.LeaseID
	if req.LeaseID != nil {
		linkLeaseID = req.LeaseID
		prospect.LeaseID = req.LeaseID
	}
	if linkLeaseID != nil && s.leaseService != nil {
		var moveIn *time.Time
		if !req.MoveInDate.IsZero() {
			moveIn = &req.MoveInDate
		}
		if linkErr := s.leaseService.LinkRenter(ctx, *linkLeaseID, tenantID, renterProfile.ID, req.ConvertedBy, moveIn); linkErr != nil {
			return nil, fmt.Errorf("failed to link renter to lease %s: %w", linkLeaseID.String(), linkErr)
		}
		log.Printf("INFO: lease %s linked to renter %s (ready to activate; renter upcoming)", linkLeaseID.String(), renterProfile.ID.String())
	}

	// Mark prospect as converted
	if err := prospect.ConvertToRenter(renterProfile.ID, req.ConvertedBy); err != nil {
		return nil, fmt.Errorf("failed to convert prospect to renter: %w", err)
	}

	// Save prospect (will publish RenterActivatedEvent via outbox)
	if err := s.prospectRepo.Save(ctx, prospect); err != nil {
		return nil, fmt.Errorf("failed to save converted prospect: %w", err)
	}

	return &ProspectResponse{Prospect: prospect}, nil
}

// GetProspectStatus retrieves detailed status information for a prospect
func (s *ProspectService) GetProspectStatus(ctx context.Context, prospectID, tenantID domain.ID) (*ProspectStatusResponse, error) {
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, prospectID, tenantID)
	if err != nil {
		return nil, ErrProspectNotFound
	}

	response := &ProspectStatusResponse{
		ProspectID:             prospect.ID,
		Status:                 prospect.Status,
		StatusHistory:          prospect.StatusHistory,
		ApplicationSubmittedAt: prospect.ApplicationSubmittedAt,
		VettingStartedAt:       prospect.VettingStartedAt,
		ApprovedAt:             prospect.ApprovedAt,
		ConvertedToRenterAt:    prospect.ConvertedToRenterAt,
		RejectedAt:             prospect.RejectedAt,

		// Calculate action permissions
		CanSubmitApplication:   prospect.Status == rentalDomain.ProspectStatusProspect && prospect.ApplicationSubmittedAt == nil,
		CanBeApproved:          prospect.Status.CanTransitionTo(rentalDomain.ProspectStatusApproved),
		CanBeRejected:          prospect.Status.CanTransitionTo(rentalDomain.ProspectStatusRejected),
		CanBeConvertedToRenter: prospect.Status == rentalDomain.ProspectStatusApproved && prospect.ConvertedToRenterAt == nil,
	}

	return response, nil
}

// GetVettingStatus retrieves vetting workflow status for a prospect
func (s *ProspectService) GetVettingStatus(ctx context.Context, prospectID, tenantID domain.ID) (*VettingStatusResponse, error) {
	// Check if prospect exists
	_, err := s.prospectRepo.GetByIDWithTenant(ctx, prospectID, tenantID)
	if err != nil {
		return nil, ErrProspectNotFound
	}

	// Retrieve vetting workflow
	vetting, err := s.vettingRepo.GetByProspectID(ctx, prospectID, tenantID)
	if err != nil {
		// No vetting workflow found
		return &VettingStatusResponse{
			ProspectID: prospectID,
			Status:     rentalDomain.VettingStatusPending,
		}, nil
	}

	response := &VettingStatusResponse{
		ProspectID:        prospectID,
		VettingWorkflowID: &vetting.ID,
		Status:            vetting.Status,
		OverallScore:      vetting.OverallScore,
		PassThreshold:     vetting.PassThreshold,
		CompletedSteps:    vetting.CompletedSteps,
		TotalSteps:        vetting.TotalSteps,
		EstimatedDuration: vetting.EstimatedDuration,
		ActualDuration:    vetting.ActualDuration,
		StartedAt:         vetting.StartedAt,
		CompletedAt:       vetting.CompletedAt,
		Passed:            vetting.Results.Passed,
		FailureReasons:    vetting.FailureReasons,
	}

	return response, nil
}

// ListProspects retrieves a paginated list of prospects with filtering
func (s *ProspectService) ListProspects(ctx context.Context, tenantID domain.ID, offset, limit int) (*ProspectsListResponse, error) {
	prospects, err := s.prospectRepo.List(ctx, tenantID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list prospects: %w", err)
	}

	total, err := s.prospectRepo.Count(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to count prospects: %w", err)
	}

	return &ProspectsListResponse{
		Prospects: prospects,
		Total:     total,
		Page:      (offset / limit) + 1,
		PageSize:  limit,
	}, nil
}

// SearchProspects performs advanced search with filtering
func (s *ProspectService) SearchProspects(ctx context.Context, criteria rentalDomain.ProspectSearchCriteria) (*ProspectsListResponse, error) {
	prospects, err := s.prospectRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search prospects: %w", err)
	}

	// Get total count for pagination
	total, err := s.prospectRepo.Count(ctx, criteria.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to count prospects: %w", err)
	}

	return &ProspectsListResponse{
		Prospects: prospects,
		Total:     total,
		Page:      (criteria.Offset / criteria.Limit) + 1,
		PageSize:  criteria.Limit,
	}, nil
}

// FindProspectsByStatus retrieves all prospects with a specific status
func (s *ProspectService) FindProspectsByStatus(ctx context.Context, status rentalDomain.ProspectStatus, tenantID domain.ID) (*ProspectsListResponse, error) {
	prospects, err := s.prospectRepo.FindByStatus(ctx, status, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find prospects by status: %w", err)
	}

	count, err := s.prospectRepo.CountByStatus(ctx, status, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to count prospects by status: %w", err)
	}

	return &ProspectsListResponse{
		Prospects: prospects,
		Total:     count,
		Page:      1,
		PageSize:  len(prospects),
	}, nil
}

// FindProspectsNeedingFollowUp retrieves prospects that need attention
func (s *ProspectService) FindProspectsNeedingFollowUp(ctx context.Context, tenantID domain.ID) (*ProspectsListResponse, error) {
	prospects, err := s.prospectRepo.FindProspectsNeedingFollowUp(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find prospects needing follow-up: %w", err)
	}

	return &ProspectsListResponse{
		Prospects: prospects,
		Total:     int64(len(prospects)),
		Page:      1,
		PageSize:  len(prospects),
	}, nil
}

// universalExitTarget is the status a universal exit action ("reject" or "rejected",
// "close" or "closed") leads to.
func universalExitTarget(action string) (rentalDomain.ProspectStatus, bool) {
	switch action {
	case "reject", "rejected":
		return rentalDomain.ProspectStatusRejected, true
	case "close", "closed":
		return rentalDomain.ProspectStatusClosed, true
	}
	return "", false
}

// GetAvailableTransitions returns the list of action names that are valid for
// a prospect in the given status, resolved against the effective workflow for
// the tenant.
//
// Three categories of actions are included:
//   - Forward: the single next enabled stage translated via prospectStageToActionMap.
//   - Universal: built-in exit transitions (e.g. "reject", "close") allowed from
//     any non-terminal state.
//   - Reopen: the "reopen" action when the current state is listed as reopenable.
func (s *ProspectService) GetAvailableTransitions(
	ctx context.Context,
	status rentalDomain.ProspectStatus,
	tenantID domain.ID,
) ([]string, error) {
	if s.workflowService == nil {
		return nil, fmt.Errorf("workflow service is not configured")
	}

	workflow, err := s.workflowService.ResolveWorkflow(ctx, tenantID, "prospect_to_renter")
	if err != nil {
		return nil, err
	}

	var actions []string

	// Forward transition: the single next active stage (if one exists).
	if next := workflow.NextActiveStage(string(status)); next != "" {
		if action, ok := prospectStageToActionMap[next]; ok {
			actions = append(actions, action)
		}
	}

	// Universal transitions are allowed from every non-terminal state.
	if !workflow.IsTerminal(string(status)) {
		for _, a := range workflow.UniversalTransitions {
			// An exit the prospect's status no longer allows is not offered: once a lease is paid
			// for, a prospect can be closed but not rejected.
			if target, ok := universalExitTarget(a); ok && !status.CanTransitionTo(target) {
				continue
			}
			actions = append(actions, a)
		}
	}

	// Reopenable states (e.g. rejected, closed) expose the "reopen" action.
	if workflow.IsReopenable(string(status)) {
		actions = append(actions, "reopen")
	}

	return actions, nil
}

// TransitionProspect validates the requested action against the effective
// workflow and dispatches to the appropriate domain method.
//
// For actions that map to well-known domain methods (submit_application,
// start_vetting, approve, reject, convert_to_renter) the existing public
// domain methods are called so that domain events and business-rule
// enforcement remain consistent. For all other mapped stage transitions the
// public AdvanceStatus method is used, which delegates to the same underlying
// transitionStatus machinery.
func (s *ProspectService) TransitionProspect(
	ctx context.Context,
	prospectID, tenantID, userID domain.ID,
	req *TransitionProspectRequest,
) (*ProspectResponse, error) {
	// Fetch the prospect.
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, prospectID, tenantID)
	if err != nil {
		return nil, ErrProspectNotFound
	}

	// Validate the requested action against the config-driven available list.
	available, err := s.GetAvailableTransitions(ctx, prospect.Status, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve available transitions: %w", err)
	}

	actionAllowed := false
	for _, a := range available {
		if a == req.Action {
			actionAllowed = true
			break
		}
	}
	if !actionAllowed {
		return nil, ErrTransitionActionNotAvailable
	}

	// Dispatch to the correct domain method or AdvanceStatus for simple moves.
	switch req.Action {
	case "start_vetting":
		if err := prospect.StartVetting(userID, req.Reason); err != nil {
			return nil, fmt.Errorf("failed to start vetting: %w", err)
		}

	case "approve":
		if err := prospect.Approve(userID, req.Reason); err != nil {
			return nil, fmt.Errorf("failed to approve prospect: %w", err)
		}

	case "reject":
		if err := prospect.Reject(userID, req.Reason); err != nil {
			return nil, fmt.Errorf("failed to reject prospect: %w", err)
		}

	case "convert_to_renter":
		// ConvertToRenter requires a renterProfileID; for simple workflow
		// advances the prospect ID is used as a placeholder — callers that
		// need a proper renter profile should use the dedicated
		// ConvertToRenter endpoint instead.
		if err := prospect.ConvertToRenter(prospectID, userID); err != nil {
			return nil, fmt.Errorf("failed to convert prospect to renter: %w", err)
		}

	case "reopen":
		// Reopen transitions back to prospect status.
		if err := prospect.AdvanceStatus(rentalDomain.ProspectStatusProspect, req.Reason, userID); err != nil {
			return nil, fmt.Errorf("failed to reopen prospect: %w", err)
		}

	default:
		// All other actions are simple stage advances; derive the target status
		// from the action map.
		targetStageID, ok := prospectActionToStageMap[req.Action]
		if !ok {
			return nil, ErrTransitionActionNotAvailable
		}
		targetStatus := rentalDomain.ProspectStatus(targetStageID)
		reason := req.Reason
		if reason == "" {
			reason = req.Action
		}
		if err := prospect.AdvanceStatus(targetStatus, reason, userID); err != nil {
			return nil, fmt.Errorf("failed to advance prospect status: %w", err)
		}

		// Publish stage-specific domain events for new pipeline stages.
		now := time.Now()
		switch targetStatus {
		case rentalDomain.ProspectStatusLeaseCreated:
			prospect.AddEvent(rentalDomain.LeaseCreatedForProspectEvent{
				ProspectID: prospect.ID,
				TenantID:   prospect.TenantID,
				CreatedBy:  userID,
				CreatedAt:  now,
			})
		case rentalDomain.ProspectStatusPaymentReceived:
			prospect.AddEvent(rentalDomain.PaymentReceivedForProspectEvent{
				ProspectID: prospect.ID,
				TenantID:   prospect.TenantID,
				ReceivedBy: userID,
				ReceivedAt: now,
			})
		case rentalDomain.ProspectStatusKeysHandedOver:
			prospect.AddEvent(rentalDomain.KeysHandedOverEvent{
				ProspectID:   prospect.ID,
				TenantID:     prospect.TenantID,
				HandedOverBy: userID,
				HandedOverAt: now,
			})
		}

		// Auto-create draft lease when transitioning to lease_created, then the
		// renter profile (status Upcoming) so a client_id exists for downstream
		// billing (first invoice, settlement). The renter is created AFTER the
		// lease succeeds so a lease failure (e.g. an occupied unit) never leaves an
		// orphan renter; the renter is promoted to Active only on lease activation.
		if targetStatus == rentalDomain.ProspectStatusLeaseCreated && s.leaseService != nil {
			// Proforma flow: the agreed proforma's draft lease is finalized as-is (no new inputs). A
			// prospect with no proforma keeps the legacy path (lease built from the transition inputs).
			leaseID, viaProforma, pErr := s.agreedProformaLease(ctx, prospect, tenantID)
			if pErr != nil {
				return nil, pErr
			}
			if !viaProforma {
				var leaseErr error
				leaseID, leaseErr = s.createDraftLeaseForProspect(ctx, prospect, tenantID, userID, req.Lease)
				if leaseErr != nil {
					return nil, fmt.Errorf("failed to create draft lease: %w", leaseErr)
				}
			}
			prospect.LeaseID = &leaseID
			// The lease is committed: finish the transition (renter, first invoice, contract, prospect
			// save) even if the client goes away — a cancelled request must not leave a lease with no
			// first invoice or contract. Values (tenant, user, role) are kept.
			ctx = context.WithoutCancel(ctx)
			renter, renterErr := s.ensureRenterProfile(ctx, prospect, tenantID, userID)
			if renterErr != nil {
				return nil, fmt.Errorf("failed to create renter profile: %w", renterErr)
			}

			// Associate the new renter with the draft lease (no signature, no
			// activation — that happens later at convert_to_renter via
			// LinkRenter) so the renter is resolvable for document assembly
			// (the lease contract's tenant block). Best-effort: a failure here
			// must not undo the lease + renter that already persisted.
			if renter != nil {
				if assocErr := s.leaseService.AssociateRenter(ctx, leaseID, tenantID, renter.ID, userID); assocErr != nil {
					log.Printf("WARN: failed to associate renter %s with draft lease %s for prospect %s: %v",
						renter.ID.String(), leaseID.String(), prospect.ID.String(), assocErr)
				}

				// Phase 2 (prospect-to-renter migration) — materialize the
				// pre-activation DRAFT First Invoice now that the lease's
				// client_id (lease.RenterID) is set. Ledger-neutral: the draft
				// posts nothing (invoice-mode leases only; no-op for
				// schedule-mode / flag-off — same gates FirstInvoiceOnActivation
				// applies at sign). Best-effort: a failure here must not undo
				// the lease + renter + association that already persisted.
				if s.firstInvoiceDraftGenerator != nil {
					if draftErr := s.firstInvoiceDraftGenerator.GenerateFirstInvoiceDraft(ctx, tenantID, leaseID, userID); draftErr != nil {
						log.Printf("WARN: first-invoice draft generation failed for lease %s (prospect %s): %v",
							leaseID.String(), prospect.ID.String(), draftErr)
					}
				}
			}

			// Generate the unsigned lease agreement contract for signature.
			// Best-effort: a generation failure must only be logged — it must
			// never fail the create_lease transition (the lease + renter are
			// already persisted).
			if s.leaseDocumentGenerator != nil {
				if genErr := s.leaseDocumentGenerator.GenerateLeaseAgreement(ctx, tenantID, leaseID, userID); genErr != nil {
					log.Printf("WARN: lease agreement generation failed for lease %s (prospect %s): %v",
						leaseID.String(), prospect.ID.String(), genErr)
				}
			}
		}
	}

	// Persist the updated prospect (outbox publishes domain events).
	if err := s.prospectRepo.Save(ctx, prospect); err != nil {
		return nil, fmt.Errorf("failed to save prospect after transition: %w", err)
	}

	// Synchronous document generation for critical stages.
	// This runs after the transition is committed so the prospect is in the new state.
	// If generation fails, we return an error but the transition is already persisted —
	// the NATS event handler will retry asynchronously as a fallback.
	if s.stageDocumentGenerator != nil {
		stageID := string(prospect.Status)
		entityRef := fmt.Sprintf("prospect:%s", prospect.ID.String())

		switch prospect.Status {
		case rentalDomain.ProspectStatusApproved, rentalDomain.ProspectStatusLeaseCreated:
			if genErr := s.stageDocumentGenerator.GenerateStageDocuments(
				ctx, prospect.TenantID, "prospect_to_renter", stageID, entityRef, userID,
			); genErr != nil {
				log.Printf("WARN: synchronous document generation failed for stage %s (prospect %s): %v — NATS handler will retry",
					stageID, prospect.ID.String(), genErr)
				// Don't fail the transition — the async handler will retry
			}
		}
	}

	return &ProspectResponse{Prospect: prospect}, nil
}

// ensureRenterProfile returns the prospect's renter profile, creating it with
// status Upcoming (and setting prospect.RenterProfileID) if it does not yet
// exist. The renter is born Upcoming — it is promoted to Active only when the
// linked lease is activated (LeaseActivatedEvent → RenterStatusEventHandler).
//
// Idempotent: a prospect that already carries a RenterProfileID returns the
// existing renter without creating a second one. This lets create_lease create
// the renter early (so a client_id exists for billing) while convert_to_renter
// safely reuses it — and still creates one as a fallback for leases made outside
// the normal flow (the New Lease orchestrator, or a direct approved → renter).
func (s *ProspectService) ensureRenterProfile(
	ctx context.Context,
	prospect *rentalDomain.Prospect,
	tenantID, userID domain.ID,
) (*rentalDomain.Renter, error) {
	if prospect.RenterProfileID != nil {
		existing, err := s.renterProfileRepo.GetByIDWithTenant(ctx, *prospect.RenterProfileID, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to load existing renter profile %s: %w", prospect.RenterProfileID.String(), err)
		}
		// Carry the salutation over unless the renter already has one.
		if prospect.Salutation != nil && *prospect.Salutation != "" && (existing.Salutation == nil || *existing.Salutation == "") {
			existing.Salutation = domain.SalutationPtr(*prospect.Salutation)
			existing.UpdatedBy = userID
			if upErr := s.renterProfileRepo.Update(ctx, existing); upErr != nil {
				log.Printf("WARN: failed to carry salutation to renter %s: %v", existing.ID.String(), upErr)
			}
		}
		return existing, nil
	}

	firstName := prospect.FirstName
	lastName := prospect.LastName
	renter := &rentalDomain.Renter{
		Email:      prospect.Email,
		FirstName:  &firstName,
		LastName:   &lastName,
		Phone:      prospect.PhoneNumber,
		Salutation: prospect.Salutation,
		ProspectID: &prospect.ID,
		RenterType: rentalDomain.RenterTypeIndividual,
		Status:     rentalDomain.RenterStatusUpcoming,
	}
	renter.ID = domain.NewID()
	renter.TenantID = tenantID
	renter.CreatedBy = userID
	renter.UpdatedBy = userID

	if err := s.renterProfileRepo.Create(ctx, renter); err != nil {
		return nil, fmt.Errorf("failed to create renter profile: %w", err)
	}
	prospect.RenterProfileID = &renter.ID
	log.Printf("INFO: renter profile created (upcoming) for prospect %s: renter_id=%s",
		prospect.ID.String(), renter.ID.String())
	return renter, nil
}

// createDraftLeaseForProspect auto-creates a draft lease from the prospect's data.
// Uses the first interested property/unit, budget max as rent, and desired move date.
func (s *ProspectService) createDraftLeaseForProspect(
	ctx context.Context,
	prospect *rentalDomain.Prospect,
	tenantID, userID domain.ID,
	inputs *CreateLeaseRequest,
) (domain.ID, error) {
	// Resolve the unit. When the caller supplied lease inputs carrying a unit,
	// honour it (the create-lease wizard pre-fills the unit from the prospect's
	// interested property, read-only). Otherwise resolve the first available unit
	// of the prospect's first interested property.
	var unitID domain.ID
	if inputs != nil && inputs.UnitID != nil {
		unitID = *inputs.UnitID
	} else {
		if len(prospect.InterestedProperties) == 0 {
			return domain.ID{}, fmt.Errorf("prospect has no interested properties — cannot create lease")
		}
		// InterestedProperties stores property IDs. Resolve to the first available unit.
		propertyID := prospect.InterestedProperties[0]
		if s.unitRepo != nil {
			units, err := s.unitRepo.FindByPropertyID(ctx, propertyID)
			if err != nil || len(units) == 0 {
				// Fallback: in the Everything-is-a-Unit model, the property ID might BE the unit ID
				unitID = propertyID
			} else {
				// Pick the first available unit
				found := false
				for _, u := range units {
					if u.IsAvailable() {
						unitID = u.ID
						found = true
						break
					}
				}
				if !found {
					// No available units — use the first one anyway (lease service will validate)
					unitID = units[0].ID
				}
			}
		} else {
			// No unit repo — assume property ID is the unit ID
			unitID = propertyID
		}
	}

	// Build the create-lease request. When the operator supplied inputs through
	// the create-lease wizard (rent, deposit, dates, lease type, composition
	// choice, commission override, fees, cadence), honour them; otherwise fall
	// back to budget-derived defaults so the bare transition still works.
	var req CreateLeaseRequest
	if inputs != nil {
		req = *inputs
	} else {
		// Determine rent from budget or default
		var monthlyRent domain.Money
		if prospect.BudgetRange.Max != nil && prospect.BudgetRange.Max.Amount > 0 {
			monthlyRent = *prospect.BudgetRange.Max
		} else if prospect.BudgetRange.Min != nil && prospect.BudgetRange.Min.Amount > 0 {
			monthlyRent = *prospect.BudgetRange.Min
		} else {
			monthlyRent = domain.Money{Amount: 0, Currency: "XOF"}
		}
		// Determine start date
		startDate := time.Now()
		if prospect.DesiredMoveDate != nil {
			startDate = *prospect.DesiredMoveDate
		}
		req = CreateLeaseRequest{
			MonthlyRent: monthlyRent,
			// Default security deposit: 2 months rent
			SecurityDeposit: domain.Money{Amount: monthlyRent.Amount * 2, Currency: monthlyRent.Currency},
			StartDate:       startDate,
			// Default end date: 1 year from start
			EndDate: startDate.AddDate(1, 0, 0),
		}
	}

	// Force the prospect-controlled fields regardless of caller input: the unit is
	// resolved above, the renter is linked later at conversion (never supplied
	// here), and the lease is born a draft with verification skipped (no renter yet).
	req.UnitID = &unitID
	req.RenterID = nil
	req.NewRenter = nil
	req.ProspectID = nil
	req.Status = rentalDomain.LeaseStatusDraft
	req.SkipVerification = true

	lease, err := s.leaseService.CreateLease(ctx, req, tenantID, userID)
	if err != nil {
		return domain.ID{}, fmt.Errorf("lease creation failed: %w", err)
	}

	log.Printf("INFO: draft lease created for prospect %s: lease_id=%s, unit_id=%s, rent=%d %s",
		prospect.ID.String(), lease.Lease.ID.String(), unitID.String(), req.MonthlyRent.Amount, req.MonthlyRent.Currency)

	return lease.Lease.ID, nil
}
