package services

import (
	"context"
	"fmt"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// ContractorOnboardingService handles contractor registration and verification
type ContractorOnboardingService struct {
	contractorRepo   maintenanceDomain.ContractorRepository
	contractorService *ContractorService
	eventPublisher   domain.EventPublisher
}

// NewContractorOnboardingService creates a new contractor onboarding service
func NewContractorOnboardingService(
	contractorRepo maintenanceDomain.ContractorRepository,
	contractorService *ContractorService,
	eventPublisher domain.EventPublisher,
) *ContractorOnboardingService {
	return &ContractorOnboardingService{
		contractorRepo:   contractorRepo,
		contractorService: contractorService,
		eventPublisher:   eventPublisher,
	}
}

// OnboardingStage represents different stages of contractor onboarding
type OnboardingStage string

const (
	OnboardingStageInitialRegistration OnboardingStage = "initial_registration"
	OnboardingStageDocumentVerification OnboardingStage = "document_verification"
	OnboardingStageInsuranceVerification OnboardingStage = "insurance_verification"
	OnboardingStageSkillAssessment      OnboardingStage = "skill_assessment"
	OnboardingStageBackgroundCheck      OnboardingStage = "background_check"
	OnboardingStageContractSigning      OnboardingStage = "contract_signing"
	OnboardingStageTraining             OnboardingStage = "training"
	OnboardingStageCompleted            OnboardingStage = "completed"
)

// OnboardingStatus represents the status of the onboarding process
type OnboardingStatus string

const (
	OnboardingStatusPending    OnboardingStatus = "pending"
	OnboardingStatusInProgress OnboardingStatus = "in_progress"
	OnboardingStatusCompleted  OnboardingStatus = "completed"
	OnboardingStatusRejected   OnboardingStatus = "rejected"
	OnboardingStatusOnHold     OnboardingStatus = "on_hold"
)

// ContractorOnboardingRequest represents a contractor onboarding application
type ContractorOnboardingRequest struct {
	// Basic Information
	CompanyName         string                                     `json:"company_name" binding:"required"`
	ContactPersonName   string                                     `json:"contact_person_name" binding:"required"`
	Email               string                                     `json:"email" binding:"required,email"`
	Phone               string                                     `json:"phone" binding:"required"`
	Address             string                                     `json:"address" binding:"required"`
	BusinessRegistrationNumber string                              `json:"business_registration_number"`
	TaxID               string                                     `json:"tax_id"`
	
	// Service Information
	Specialties         []maintenanceDomain.MaintenanceCategory    `json:"specialties" binding:"required"`
	ServiceDescription  string                                     `json:"service_description"`
	YearsOfExperience   int                                        `json:"years_of_experience"`
	TeamSize            int                                        `json:"team_size"`
	ServiceRadius       int                                        `json:"service_radius"`
	
	// Certifications
	Certifications      []maintenanceDomain.Certification         `json:"certifications"`
	
	// Insurance Information
	InsuranceInfo       maintenanceDomain.ContractorInsurance     `json:"insurance_info" binding:"required"`
	
	// Availability
	WorkingHours        maintenanceDomain.WorkingHours            `json:"working_hours" binding:"required"`
	EmergencyAvailable  bool                                      `json:"emergency_available"`
	MaxConcurrentJobs   int                                       `json:"max_concurrent_jobs" binding:"min=1"`
	
	// References
	References          []ContractorReference                     `json:"references"`
	
	// Documents (file paths or URLs)
	Documents           []OnboardingDocument                      `json:"documents"`
	
	// Additional Information
	Notes               string                                    `json:"notes"`
}

// ContractorReference represents a professional reference
type ContractorReference struct {
	Name         string `json:"name" binding:"required"`
	Company      string `json:"company"`
	Position     string `json:"position"`
	Email        string `json:"email" binding:"email"`
	Phone        string `json:"phone" binding:"required"`
	Relationship string `json:"relationship"`
	YearsKnown   int    `json:"years_known"`
}

// OnboardingDocument represents a document in the onboarding process
type OnboardingDocument struct {
	Type        DocumentType `json:"type" binding:"required"`
	Name        string       `json:"name" binding:"required"`
	URL         string       `json:"url" binding:"required"`
	UploadedAt  time.Time    `json:"uploaded_at"`
	Verified    bool         `json:"verified"`
	VerifiedBy  *domain.ID   `json:"verified_by,omitempty"`
	VerifiedAt  *time.Time   `json:"verified_at,omitempty"`
	Comments    string       `json:"comments"`
}

// DocumentType represents different types of onboarding documents
type DocumentType string

const (
	DocumentTypeBusinessLicense       DocumentType = "business_license"
	DocumentTypeInsuranceCertificate  DocumentType = "insurance_certificate"
	DocumentTypeProfessionalLicense   DocumentType = "professional_license"
	DocumentTypeIdentification        DocumentType = "identification"
	DocumentTypeTaxRegistration       DocumentType = "tax_registration"
	DocumentTypeBankDetails          DocumentType = "bank_details"
	DocumentTypePortfolio            DocumentType = "portfolio"
	DocumentTypeContract             DocumentType = "contract"
	DocumentTypeOther                DocumentType = "other"
)

// ContractorOnboarding represents the complete onboarding record
type ContractorOnboarding struct {
	ID                domain.ID                    `json:"id"`
	ContractorID      *domain.ID                   `json:"contractor_id,omitempty"`
	TenantID          domain.ID                    `json:"tenant_id"`
	Request           *ContractorOnboardingRequest `json:"request"`
	CurrentStage      OnboardingStage              `json:"current_stage"`
	Status            OnboardingStatus             `json:"status"`
	Progress          int                          `json:"progress"` // Percentage
	StageHistory      []OnboardingStageEntry       `json:"stage_history"`
	AssignedReviewer  *domain.ID                   `json:"assigned_reviewer,omitempty"`
	Notes             []OnboardingNote             `json:"notes"`
	CreatedAt         time.Time                    `json:"created_at"`
	UpdatedAt         time.Time                    `json:"updated_at"`
	CompletedAt       *time.Time                   `json:"completed_at,omitempty"`
}

// OnboardingStageEntry represents a stage in the onboarding process
type OnboardingStageEntry struct {
	Stage       OnboardingStage `json:"stage"`
	Status      OnboardingStatus `json:"status"`
	StartedAt   time.Time       `json:"started_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	ReviewedBy  *domain.ID      `json:"reviewed_by,omitempty"`
	Comments    string          `json:"comments"`
	Documents   []domain.ID     `json:"documents"`
}

// OnboardingNote represents a note in the onboarding process
type OnboardingNote struct {
	ID        domain.ID  `json:"id"`
	Author    domain.ID  `json:"author"`
	Content   string     `json:"content"`
	CreatedAt time.Time  `json:"created_at"`
	Stage     OnboardingStage `json:"stage"`
}

// StartOnboarding initiates the contractor onboarding process
func (s *ContractorOnboardingService) StartOnboarding(
	ctx context.Context,
	request *ContractorOnboardingRequest,
	tenantID domain.ID,
) (*ContractorOnboarding, error) {
	// Validate request
	if err := s.validateOnboardingRequest(ctx, request, tenantID); err != nil {
		return nil, fmt.Errorf("invalid onboarding request: %w", err)
	}

	// Create onboarding record
	onboarding := &ContractorOnboarding{
		ID:           domain.NewID(),
		TenantID:     tenantID,
		Request:      request,
		CurrentStage: OnboardingStageInitialRegistration,
		Status:       OnboardingStatusInProgress,
		Progress:     10, // 10% for starting
		StageHistory: make([]OnboardingStageEntry, 0),
		Notes:        make([]OnboardingNote, 0),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Add initial stage entry
	initialStage := OnboardingStageEntry{
		Stage:     OnboardingStageInitialRegistration,
		Status:    OnboardingStatusCompleted,
		StartedAt: time.Now(),
		CompletedAt: &time.Time{},
		Comments:  "Initial registration completed",
	}
	*initialStage.CompletedAt = time.Now()
	onboarding.StageHistory = append(onboarding.StageHistory, initialStage)

	// Move to document verification stage
	onboarding.CurrentStage = OnboardingStageDocumentVerification
	onboarding.Progress = 20

	docStage := OnboardingStageEntry{
		Stage:     OnboardingStageDocumentVerification,
		Status:    OnboardingStatusPending,
		StartedAt: time.Now(),
		Comments:  "Awaiting document verification",
	}
	onboarding.StageHistory = append(onboarding.StageHistory, docStage)

	// In a real implementation, you would save this to a database
	// For now, we'll return the onboarding object

	return onboarding, nil
}

// validateOnboardingRequest validates the onboarding request
func (s *ContractorOnboardingService) validateOnboardingRequest(
	ctx context.Context,
	request *ContractorOnboardingRequest,
	tenantID domain.ID,
) error {
	// Check for duplicate email
	existing, err := s.contractorRepo.GetByEmail(ctx, request.Email, tenantID)
	if err == nil && existing != nil {
		return fmt.Errorf("contractor with email %s already exists", request.Email)
	}

	// Check for duplicate phone
	existing, err = s.contractorRepo.GetByPhone(ctx, request.Phone, tenantID)
	if err == nil && existing != nil {
		return fmt.Errorf("contractor with phone %s already exists", request.Phone)
	}

	// Validate specialties
	if len(request.Specialties) == 0 {
		return fmt.Errorf("at least one specialty is required")
	}

	// Validate insurance info
	if !request.InsuranceInfo.HasInsurance {
		return fmt.Errorf("active insurance is required")
	}

	if request.InsuranceInfo.ExpiryDate != nil && request.InsuranceInfo.ExpiryDate.Before(time.Now().AddDate(0, 3, 0)) {
		return fmt.Errorf("insurance must be valid for at least 3 months")
	}

	// Validate working hours
	hasAvailableDay := false
	workingHours := request.WorkingHours
	days := []maintenanceDomain.DaySchedule{
		workingHours.Monday,
		workingHours.Tuesday,
		workingHours.Wednesday,
		workingHours.Thursday,
		workingHours.Friday,
		workingHours.Saturday,
		workingHours.Sunday,
	}

	for _, day := range days {
		if day.IsWorkingDay {
			hasAvailableDay = true
			break
		}
	}

	if !hasAvailableDay {
		return fmt.Errorf("contractor must be available at least one day per week")
	}

	return nil
}

// AdvanceOnboardingStage moves the onboarding to the next stage
func (s *ContractorOnboardingService) AdvanceOnboardingStage(
	ctx context.Context,
	onboardingID domain.ID,
	reviewedBy domain.ID,
	comments string,
	tenantID domain.ID,
) (*ContractorOnboarding, error) {
	// In a real implementation, you would retrieve the onboarding from database
	// For this example, we'll simulate the advancement logic

	onboarding := &ContractorOnboarding{
		ID:           onboardingID,
		TenantID:     tenantID,
		CurrentStage: OnboardingStageDocumentVerification, // Current stage
		Status:       OnboardingStatusInProgress,
		Progress:     20,
		UpdatedAt:    time.Now(),
	}

	// Complete current stage
	currentStageIndex := len(onboarding.StageHistory) - 1
	if currentStageIndex >= 0 {
		now := time.Now()
		onboarding.StageHistory[currentStageIndex].Status = OnboardingStatusCompleted
		onboarding.StageHistory[currentStageIndex].CompletedAt = &now
		onboarding.StageHistory[currentStageIndex].ReviewedBy = &reviewedBy
		if comments != "" {
			onboarding.StageHistory[currentStageIndex].Comments = comments
		}
	}

	// Determine next stage
	nextStage, progress := s.getNextStage(onboarding.CurrentStage)
	onboarding.CurrentStage = nextStage
	onboarding.Progress = progress

	// Add new stage entry
	if nextStage != OnboardingStageCompleted {
		newStage := OnboardingStageEntry{
			Stage:     nextStage,
			Status:    OnboardingStatusPending,
			StartedAt: time.Now(),
			Comments:  fmt.Sprintf("Advanced to %s stage", nextStage),
		}
		onboarding.StageHistory = append(onboarding.StageHistory, newStage)
	} else {
		// Onboarding completed
		onboarding.Status = OnboardingStatusCompleted
		onboarding.Progress = 100
		now := time.Now()
		onboarding.CompletedAt = &now

		// Create the contractor
		err := s.createContractorFromOnboarding(ctx, onboarding)
		if err != nil {
			return nil, fmt.Errorf("failed to create contractor: %w", err)
		}
	}

	return onboarding, nil
}

// getNextStage determines the next stage in the onboarding process
func (s *ContractorOnboardingService) getNextStage(currentStage OnboardingStage) (OnboardingStage, int) {
	stages := []struct {
		stage    OnboardingStage
		progress int
	}{
		{OnboardingStageInitialRegistration, 10},
		{OnboardingStageDocumentVerification, 25},
		{OnboardingStageInsuranceVerification, 40},
		{OnboardingStageSkillAssessment, 55},
		{OnboardingStageBackgroundCheck, 70},
		{OnboardingStageContractSigning, 85},
		{OnboardingStageTraining, 95},
		{OnboardingStageCompleted, 100},
	}

	for i, stageInfo := range stages {
		if stageInfo.stage == currentStage && i < len(stages)-1 {
			next := stages[i+1]
			return next.stage, next.progress
		}
	}

	return OnboardingStageCompleted, 100
}

// createContractorFromOnboarding creates a contractor from completed onboarding
func (s *ContractorOnboardingService) createContractorFromOnboarding(
	ctx context.Context,
	onboarding *ContractorOnboarding,
) error {
	// Parse address string into ContractorAddress struct
	address := &maintenanceDomain.ContractorAddress{
		Street:  onboarding.Request.Address,
		City:    "Dakar", // Default city
		Country: "Senegal",
	}

	// Create availability with working hours
	availability := &maintenanceDomain.ContractorAvailability{
		IsActive:           true, // Available by default after onboarding
		WorkingHours:       onboarding.Request.WorkingHours,
		EmergencyAvailable: onboarding.Request.EmergencyAvailable,
		MaxConcurrentJobs:  onboarding.Request.MaxConcurrentJobs,
	}

	req := &CreateContractorRequest{
		CompanyName:          onboarding.Request.CompanyName,
		ContactName:          onboarding.Request.ContactPersonName,
		Email:                onboarding.Request.Email,
		Phone:                onboarding.Request.Phone,
		Address:              address,
		Specialties:          onboarding.Request.Specialties,
		Certifications:       onboarding.Request.Certifications,
		InsuranceInfo:        &onboarding.Request.InsuranceInfo,
		AvailabilitySchedule: availability,
		EmergencyAvailable:   onboarding.Request.EmergencyAvailable,
		TaxID:                onboarding.Request.TaxID,
		BusinessType:         maintenanceDomain.BusinessTypeIndividual, // Default to individual
	}

	result, err := s.contractorService.CreateContractor(ctx, req, onboarding.TenantID)
	if err != nil {
		return err
	}

	// Update onboarding with contractor ID
	onboarding.ContractorID = &result.Contractor.ID

	return nil
}

// RejectOnboarding rejects an onboarding application
func (s *ContractorOnboardingService) RejectOnboarding(
	ctx context.Context,
	onboardingID domain.ID,
	reviewedBy domain.ID,
	reason string,
	tenantID domain.ID,
) (*ContractorOnboarding, error) {
	// In a real implementation, you would retrieve and update the onboarding record
	onboarding := &ContractorOnboarding{
		ID:       onboardingID,
		TenantID: tenantID,
		Status:   OnboardingStatusRejected,
		UpdatedAt: time.Now(),
	}

	// Add rejection note
	note := OnboardingNote{
		ID:        domain.NewID(),
		Author:    reviewedBy,
		Content:   fmt.Sprintf("Application rejected: %s", reason),
		CreatedAt: time.Now(),
		Stage:     onboarding.CurrentStage,
	}
	onboarding.Notes = append(onboarding.Notes, note)

	// Update current stage status
	if len(onboarding.StageHistory) > 0 {
		currentStageIndex := len(onboarding.StageHistory) - 1
		onboarding.StageHistory[currentStageIndex].Status = OnboardingStatusRejected
		onboarding.StageHistory[currentStageIndex].ReviewedBy = &reviewedBy
		onboarding.StageHistory[currentStageIndex].Comments = reason
	}

	return onboarding, nil
}

// AddOnboardingNote adds a note to the onboarding process
func (s *ContractorOnboardingService) AddOnboardingNote(
	ctx context.Context,
	onboardingID domain.ID,
	author domain.ID,
	content string,
	tenantID domain.ID,
) error {
	// In a real implementation, you would update the onboarding record in database
	note := OnboardingNote{
		ID:        domain.NewID(),
		Author:    author,
		Content:   content,
		CreatedAt: time.Now(),
	}

	// Add note to onboarding record
	_ = note // Would be added to the onboarding.Notes slice

	return nil
}

// GetOnboardingStatus retrieves the current status of an onboarding
func (s *ContractorOnboardingService) GetOnboardingStatus(
	ctx context.Context,
	onboardingID domain.ID,
	tenantID domain.ID,
) (*ContractorOnboarding, error) {
	// In a real implementation, you would retrieve from database
	// For now, return a sample onboarding status
	onboarding := &ContractorOnboarding{
		ID:           onboardingID,
		TenantID:     tenantID,
		CurrentStage: OnboardingStageDocumentVerification,
		Status:       OnboardingStatusInProgress,
		Progress:     25,
		CreatedAt:    time.Now().AddDate(0, 0, -3), // Started 3 days ago
		UpdatedAt:    time.Now().AddDate(0, 0, -1), // Last updated yesterday
	}

	return onboarding, nil
}

// ListPendingOnboardings retrieves all pending onboarding applications
func (s *ContractorOnboardingService) ListPendingOnboardings(
	ctx context.Context,
	tenantID domain.ID,
) ([]*ContractorOnboarding, error) {
	// In a real implementation, you would query the database
	// For now, return empty list
	return []*ContractorOnboarding{}, nil
}