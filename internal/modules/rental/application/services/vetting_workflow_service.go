package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// Error definitions for VettingWorkflowService
var (
	ErrVettingWorkflowNotFound          = errors.New("vetting workflow not found")
	ErrVettingAlreadyInProgress         = errors.New("vetting workflow already in progress")
	ErrVettingNotInProgress             = errors.New("vetting workflow not in progress")
	ErrVettingAlreadyCompleted          = errors.New("vetting workflow already completed")
	ErrInvalidVettingStep               = errors.New("invalid vetting step")
	ErrVettingStepNotFound              = errors.New("vetting step not found")
	ErrVettingCannotBeStarted           = errors.New("vetting workflow cannot be started")
	ErrVettingCannotBePaused            = errors.New("vetting workflow cannot be paused")
	ErrVettingCannotBeResumed           = errors.New("vetting workflow cannot be resumed")
	ErrVettingCannotBeCancelled         = errors.New("vetting workflow cannot be cancelled")
	ErrManualReviewRequired             = errors.New("manual review required before completion")
	ErrInsufficientVettingScore         = errors.New("vetting score below pass threshold")
)

// VettingWorkflowService handles all business logic for vetting workflows
type VettingWorkflowService struct {
	vettingRepo   rentalDomain.VettingWorkflowRepository
	prospectRepo  rentalDomain.ProspectRepository
}

// Request/Response DTOs

type StartVettingRequest struct {
	ProspectID      domain.ID                         `json:"prospect_id" binding:"required"`
	WorkflowType    rentalDomain.VettingWorkflowType  `json:"workflow_type" binding:"required"`
	VettingRules    rentalDomain.VettingRules         `json:"vetting_rules"`
	AutoApprove     bool                              `json:"auto_approve"`
	StartedBy       domain.ID
}

type UpdateVettingStepRequest struct {
	StepName   string                 `json:"step_name" binding:"required"`
	Status     string                 `json:"status" binding:"required"` // pending, in_progress, completed, failed
	Score      *float64               `json:"score,omitempty"`
	ResultData map[string]interface{} `json:"result_data,omitempty"`
	UpdatedBy  domain.ID
}

type CompleteVettingRequest struct {
	OverallScore      float64                       `json:"overall_score"`
	Results           rentalDomain.VettingResults   `json:"results" binding:"required"`
	ManualReviewNotes *string                       `json:"manual_review_notes,omitempty"`
	CompletedBy       domain.ID
}

type ManualReviewRequest struct {
	Decision    rentalDomain.ReviewDecision `json:"decision" binding:"required"` // approve, reject
	Notes       string                      `json:"notes" binding:"required"`
	ReviewedBy  domain.ID
}

type PauseVettingRequest struct {
	Reason    string    `json:"reason" binding:"required"`
	PausedBy  domain.ID
}

type ResumeVettingRequest struct {
	ResumedBy domain.ID
}

type CancelVettingRequest struct {
	Reason      string    `json:"reason" binding:"required"`
	CancelledBy domain.ID
}

type VettingWorkflowResponse struct {
	VettingWorkflow *rentalDomain.VettingWorkflow `json:"vetting_workflow"`
}

type VettingWorkflowsListResponse struct {
	VettingWorkflows []*rentalDomain.VettingWorkflow `json:"vetting_workflows"`
	Total            int64                           `json:"total"`
	Page             int                             `json:"page"`
	PageSize         int                             `json:"page_size"`
}

type VettingProgressResponse struct {
	WorkflowID         domain.ID                   `json:"workflow_id"`
	ProspectID         domain.ID                   `json:"prospect_id"`
	Status             rentalDomain.VettingStatus  `json:"status"`
	CompletedSteps     int                         `json:"completed_steps"`
	TotalSteps         int                         `json:"total_steps"`
	ProgressPercentage float64                     `json:"progress_percentage"`
	CurrentStep        *rentalDomain.VerificationStep `json:"current_step,omitempty"`
	EstimatedTimeRemaining *time.Duration         `json:"estimated_time_remaining,omitempty"`
	OverallScore       float64                     `json:"overall_score"`
	PassThreshold      float64                     `json:"pass_threshold"`
	OnTrackToPass      bool                        `json:"on_track_to_pass"`
}

type VettingResultsResponse struct {
	WorkflowID      domain.ID                   `json:"workflow_id"`
	ProspectID      domain.ID                   `json:"prospect_id"`
	Status          rentalDomain.VettingStatus  `json:"status"`
	OverallScore    float64                     `json:"overall_score"`
	PassThreshold   float64                     `json:"pass_threshold"`
	Passed          bool                        `json:"passed"`
	Results         rentalDomain.VettingResults `json:"results"`
	FailureReasons  []string                    `json:"failure_reasons,omitempty"`
	Warnings        []rentalDomain.VettingWarning `json:"warnings,omitempty"`
	CriticalIssues  []rentalDomain.VettingIssue   `json:"critical_issues,omitempty"`
	CompletedAt     *time.Time                  `json:"completed_at,omitempty"`
	ActualDuration  *time.Duration              `json:"actual_duration,omitempty"`
}

// NewVettingWorkflowService creates a new VettingWorkflowService instance
func NewVettingWorkflowService(
	vettingRepo rentalDomain.VettingWorkflowRepository,
	prospectRepo rentalDomain.ProspectRepository,
) *VettingWorkflowService {
	return &VettingWorkflowService{
		vettingRepo:  vettingRepo,
		prospectRepo: prospectRepo,
	}
}

// StartVetting starts a new vetting workflow for a prospect
func (s *VettingWorkflowService) StartVetting(ctx context.Context, req StartVettingRequest, tenantID domain.ID) (*VettingWorkflowResponse, error) {
	// Verify prospect exists and is in correct status
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, req.ProspectID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("prospect not found: %w", err)
	}

	// Check if prospect has application submitted.
	// For imported prospects, ApplicationSubmittedAt may be nil even though the
	// prospect is in applicant status. In that case, treat the current time as the
	// submission time so vetting can proceed.
	if prospect.ApplicationSubmittedAt == nil {
		if prospect.Status == rentalDomain.ProspectStatusApplicant {
			now := time.Now()
			prospect.ApplicationSubmittedAt = &now
			// Persist the backfilled timestamp
			if err := s.prospectRepo.Save(ctx, prospect); err != nil {
				return nil, fmt.Errorf("failed to backfill application submitted timestamp: %w", err)
			}
		} else {
			return nil, ErrVettingCannotBeStarted
		}
	}

	// Check if vetting is already in progress for this prospect
	existingVetting, err := s.vettingRepo.GetByProspectID(ctx, req.ProspectID, tenantID)
	if err == nil && existingVetting != nil {
		if existingVetting.Status == rentalDomain.VettingStatusInProgress ||
		   existingVetting.Status == rentalDomain.VettingStatusPending {
			return nil, ErrVettingAlreadyInProgress
		}
	}

	// Create new vetting workflow using domain factory
	// Signature: NewVettingWorkflow(prospectID, workflowType, vettingRules, tenantID, createdBy)
	vetting, err := rentalDomain.NewVettingWorkflow(
		req.ProspectID,
		req.WorkflowType,
		req.VettingRules,
		tenantID,
		req.StartedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create vetting workflow: %w", err)
	}

	vetting.AutoApprove = req.AutoApprove

	// Save vetting workflow (will publish VettingStartedEvent via outbox)
	if err := s.vettingRepo.Save(ctx, vetting); err != nil {
		return nil, fmt.Errorf("failed to save vetting workflow: %w", err)
	}

	// Update prospect status to in_vetting
	now := time.Now()
	prospect.Status = rentalDomain.ProspectStatusInVetting
	prospect.VettingStartedAt = &now
	prospect.UpdatedBy = req.StartedBy

	// Add status transition
	fromStatus := rentalDomain.ProspectStatusApplicant
	prospect.StatusHistory = append(prospect.StatusHistory, rentalDomain.StatusTransition{
		FromStatus:   &fromStatus,
		ToStatus:     rentalDomain.ProspectStatusInVetting,
		TransitionAt: now,
		TransitionBy: req.StartedBy,
		Reason:       "Vetting workflow started",
	})

	if err := s.prospectRepo.Save(ctx, prospect); err != nil {
		return nil, fmt.Errorf("failed to save prospect: %w", err)
	}

	return &VettingWorkflowResponse{VettingWorkflow: vetting}, nil
}

// UpdateVettingStep updates the status and result of a specific vetting step
func (s *VettingWorkflowService) UpdateVettingStep(ctx context.Context, workflowID, tenantID domain.ID, req UpdateVettingStepRequest) (*VettingWorkflowResponse, error) {
	// Retrieve vetting workflow
	vetting, err := s.vettingRepo.GetByIDWithTenant(ctx, workflowID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	// Validate workflow is in progress
	if vetting.Status != rentalDomain.VettingStatusInProgress {
		return nil, ErrVettingNotInProgress
	}

	// Update the specific step using repository method
	if err := s.vettingRepo.UpdateStepStatus(ctx, workflowID, req.StepName, req.Status, req.ResultData); err != nil {
		return nil, fmt.Errorf("failed to update vetting step: %w", err)
	}

	// Retrieve updated vetting workflow
	vetting, err = s.vettingRepo.GetByIDWithTenant(ctx, workflowID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	// Check if all steps are complete
	allComplete := true
	for _, step := range vetting.VerificationSteps {
		if step.Status != rentalDomain.StepStatusCompleted &&
		   step.Status != rentalDomain.StepStatusSkipped &&
		   step.Status != rentalDomain.StepStatusFailed {
			allComplete = false
			break
		}
	}

	// If all steps complete, check if we should auto-complete the workflow
	if allComplete {
		// Calculate overall score and determine if passed
		overallScore := s.calculateOverallScore(vetting)
		passed := overallScore >= vetting.PassThreshold

		// If auto-approve is enabled and passed, complete the workflow
		if vetting.AutoApprove && passed && !vetting.RequiresManualReview {
			vetting.Status = rentalDomain.VettingStatusCompleted
			now := time.Now()
			vetting.CompletedAt = &now
			vetting.OverallScore = overallScore
			vetting.Results.Passed = true

			if err := s.vettingRepo.Save(ctx, vetting); err != nil {
				return nil, fmt.Errorf("failed to save completed vetting: %w", err)
			}
		}
	}

	return &VettingWorkflowResponse{VettingWorkflow: vetting}, nil
}

// CompleteVetting manually completes a vetting workflow
func (s *VettingWorkflowService) CompleteVetting(ctx context.Context, workflowID, tenantID domain.ID, req CompleteVettingRequest) (*VettingWorkflowResponse, error) {
	// Retrieve vetting workflow
	vetting, err := s.vettingRepo.GetByIDWithTenant(ctx, workflowID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	// Validate workflow can be completed
	if vetting.Status == rentalDomain.VettingStatusCompleted {
		return nil, ErrVettingAlreadyCompleted
	}

	// Complete the workflow by updating status and results directly
	// Note: VettingWorkflow.complete() is private, so we update fields directly
	vetting.Status = rentalDomain.VettingStatusCompleted
	now := time.Now()
	vetting.CompletedAt = &now
	vetting.Results = req.Results
	vetting.OverallScore = req.OverallScore
	vetting.UpdatedBy = req.CompletedBy
	vetting.UpdatedAt = now

	// Calculate actual duration
	if vetting.StartedAt != nil {
		duration := now.Sub(*vetting.StartedAt)
		vetting.ActualDuration = &duration
	}

	// Save vetting workflow (will publish VettingCompletedEvent via outbox)
	if err := s.vettingRepo.Save(ctx, vetting); err != nil {
		return nil, fmt.Errorf("failed to save completed vetting: %w", err)
	}

	return &VettingWorkflowResponse{VettingWorkflow: vetting}, nil
}

// PerformManualReview performs manual review of a vetting workflow
func (s *VettingWorkflowService) PerformManualReview(ctx context.Context, workflowID, tenantID domain.ID, req ManualReviewRequest) (*VettingWorkflowResponse, error) {
	// Retrieve vetting workflow
	vetting, err := s.vettingRepo.GetByIDWithTenant(ctx, workflowID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	// Perform manual review using domain method
	// Signature: PerformManualReview(decision ReviewDecision, notes string, reviewedBy domain.ID)
	if err := vetting.PerformManualReview(req.Decision, req.Notes, req.ReviewedBy); err != nil {
		return nil, fmt.Errorf("failed to perform manual review: %w", err)
	}

	// Save vetting workflow (will publish ManualReviewCompletedEvent via outbox)
	if err := s.vettingRepo.Save(ctx, vetting); err != nil {
		return nil, fmt.Errorf("failed to save vetting after manual review: %w", err)
	}

	return &VettingWorkflowResponse{VettingWorkflow: vetting}, nil
}

// PauseVetting pauses an in-progress vetting workflow
func (s *VettingWorkflowService) PauseVetting(ctx context.Context, workflowID, tenantID domain.ID, req PauseVettingRequest) (*VettingWorkflowResponse, error) {
	// Retrieve vetting workflow
	vetting, err := s.vettingRepo.GetByIDWithTenant(ctx, workflowID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	// Validate workflow can be paused
	if vetting.Status != rentalDomain.VettingStatusInProgress {
		return nil, ErrVettingCannotBePaused
	}

	// Pause the workflow
	vetting.Status = rentalDomain.VettingStatusPaused
	vetting.UpdatedBy = req.PausedBy
	vetting.UpdatedAt = time.Now()

	// Save vetting workflow
	if err := s.vettingRepo.Save(ctx, vetting); err != nil {
		return nil, fmt.Errorf("failed to save paused vetting: %w", err)
	}

	return &VettingWorkflowResponse{VettingWorkflow: vetting}, nil
}

// ResumeVetting resumes a paused vetting workflow
func (s *VettingWorkflowService) ResumeVetting(ctx context.Context, workflowID, tenantID domain.ID, req ResumeVettingRequest) (*VettingWorkflowResponse, error) {
	// Retrieve vetting workflow
	vetting, err := s.vettingRepo.GetByIDWithTenant(ctx, workflowID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	// Validate workflow can be resumed
	if vetting.Status != rentalDomain.VettingStatusPaused {
		return nil, ErrVettingCannotBeResumed
	}

	// Resume the workflow
	vetting.Status = rentalDomain.VettingStatusInProgress
	vetting.UpdatedBy = req.ResumedBy
	vetting.UpdatedAt = time.Now()

	// Save vetting workflow
	if err := s.vettingRepo.Save(ctx, vetting); err != nil {
		return nil, fmt.Errorf("failed to save resumed vetting: %w", err)
	}

	return &VettingWorkflowResponse{VettingWorkflow: vetting}, nil
}

// CancelVetting cancels a vetting workflow
func (s *VettingWorkflowService) CancelVetting(ctx context.Context, workflowID, tenantID domain.ID, req CancelVettingRequest) (*VettingWorkflowResponse, error) {
	// Retrieve vetting workflow
	vetting, err := s.vettingRepo.GetByIDWithTenant(ctx, workflowID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	// Validate workflow can be cancelled
	if vetting.Status == rentalDomain.VettingStatusCompleted ||
	   vetting.Status == rentalDomain.VettingStatusCancelled {
		return nil, ErrVettingCannotBeCancelled
	}

	// Cancel the workflow by updating status directly
	// Note: VettingWorkflow has no Cancel() method, so we update fields directly
	vetting.Status = rentalDomain.VettingStatusCancelled
	now := time.Now()
	vetting.CompletedAt = &now
	vetting.UpdatedBy = req.CancelledBy
	vetting.UpdatedAt = now

	// Add cancellation reason to failure reasons
	if req.Reason != "" {
		vetting.FailureReasons = append(vetting.FailureReasons, "Cancelled: "+req.Reason)
	}

	// Save vetting workflow (will publish VettingCancelledEvent via outbox)
	if err := s.vettingRepo.Save(ctx, vetting); err != nil {
		return nil, fmt.Errorf("failed to save cancelled vetting: %w", err)
	}

	return &VettingWorkflowResponse{VettingWorkflow: vetting}, nil
}

// GetVettingWorkflow retrieves a vetting workflow by ID
func (s *VettingWorkflowService) GetVettingWorkflow(ctx context.Context, workflowID, tenantID domain.ID) (*VettingWorkflowResponse, error) {
	vetting, err := s.vettingRepo.GetByIDWithTenant(ctx, workflowID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	return &VettingWorkflowResponse{VettingWorkflow: vetting}, nil
}

// GetVettingProgress retrieves progress information for a vetting workflow
func (s *VettingWorkflowService) GetVettingProgress(ctx context.Context, workflowID, tenantID domain.ID) (*VettingProgressResponse, error) {
	vetting, err := s.vettingRepo.GetByIDWithTenant(ctx, workflowID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	// Calculate progress percentage
	progressPercentage := 0.0
	if vetting.TotalSteps > 0 {
		progressPercentage = float64(vetting.CompletedSteps) / float64(vetting.TotalSteps) * 100
	}

	// Find current step (first in_progress or pending step)
	var currentStep *rentalDomain.VerificationStep
	for i := range vetting.VerificationSteps {
		if vetting.VerificationSteps[i].Status == rentalDomain.StepStatusInProgress ||
		   vetting.VerificationSteps[i].Status == rentalDomain.StepStatusPending {
			currentStep = &vetting.VerificationSteps[i]
			break
		}
	}

	// Calculate estimated time remaining
	var estimatedTimeRemaining *time.Duration
	if vetting.EstimatedDuration != nil && vetting.StartedAt != nil {
		elapsed := time.Since(*vetting.StartedAt)
		remaining := *vetting.EstimatedDuration - elapsed
		if remaining > 0 {
			estimatedTimeRemaining = &remaining
		}
	}

	// Determine if on track to pass
	onTrackToPass := vetting.OverallScore >= vetting.PassThreshold

	response := &VettingProgressResponse{
		WorkflowID:             vetting.ID,
		ProspectID:             vetting.ProspectID,
		Status:                 vetting.Status,
		CompletedSteps:         vetting.CompletedSteps,
		TotalSteps:             vetting.TotalSteps,
		ProgressPercentage:     progressPercentage,
		CurrentStep:            currentStep,
		EstimatedTimeRemaining: estimatedTimeRemaining,
		OverallScore:           vetting.OverallScore,
		PassThreshold:          vetting.PassThreshold,
		OnTrackToPass:          onTrackToPass,
	}

	return response, nil
}

// GetVettingResults retrieves final results for a completed vetting workflow
func (s *VettingWorkflowService) GetVettingResults(ctx context.Context, workflowID, tenantID domain.ID) (*VettingResultsResponse, error) {
	vetting, err := s.vettingRepo.GetByIDWithTenant(ctx, workflowID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	response := &VettingResultsResponse{
		WorkflowID:     vetting.ID,
		ProspectID:     vetting.ProspectID,
		Status:         vetting.Status,
		OverallScore:   vetting.OverallScore,
		PassThreshold:  vetting.PassThreshold,
		Passed:         vetting.Results.Passed,
		Results:        vetting.Results,
		FailureReasons: vetting.FailureReasons,
		Warnings:       vetting.Warnings,
		CriticalIssues: vetting.CriticalIssues,
		CompletedAt:    vetting.CompletedAt,
		ActualDuration: vetting.ActualDuration,
	}

	return response, nil
}

// GetVettingByProspectID retrieves the latest vetting workflow for a prospect
func (s *VettingWorkflowService) GetVettingByProspectID(ctx context.Context, prospectID, tenantID domain.ID) (*VettingWorkflowResponse, error) {
	vetting, err := s.vettingRepo.GetByProspectID(ctx, prospectID, tenantID)
	if err != nil {
		return nil, ErrVettingWorkflowNotFound
	}

	return &VettingWorkflowResponse{VettingWorkflow: vetting}, nil
}

// ListVettingWorkflows retrieves a paginated list of vetting workflows
func (s *VettingWorkflowService) ListVettingWorkflows(ctx context.Context, tenantID domain.ID, offset, limit int) (*VettingWorkflowsListResponse, error) {
	vettings, err := s.vettingRepo.List(ctx, tenantID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list vetting workflows: %w", err)
	}

	total, err := s.vettingRepo.Count(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to count vetting workflows: %w", err)
	}

	return &VettingWorkflowsListResponse{
		VettingWorkflows: vettings,
		Total:            total,
		Page:             (offset / limit) + 1,
		PageSize:         limit,
	}, nil
}

// FindPendingVetting retrieves all pending vetting workflows
func (s *VettingWorkflowService) FindPendingVetting(ctx context.Context, tenantID domain.ID) (*VettingWorkflowsListResponse, error) {
	vettings, err := s.vettingRepo.FindPendingVetting(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find pending vetting: %w", err)
	}

	return &VettingWorkflowsListResponse{
		VettingWorkflows: vettings,
		Total:            int64(len(vettings)),
		Page:             1,
		PageSize:         len(vettings),
	}, nil
}

// FindCompletedVetting retrieves all completed vetting workflows
func (s *VettingWorkflowService) FindCompletedVetting(ctx context.Context, tenantID domain.ID) (*VettingWorkflowsListResponse, error) {
	vettings, err := s.vettingRepo.FindCompletedVetting(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find completed vetting: %w", err)
	}

	return &VettingWorkflowsListResponse{
		VettingWorkflows: vettings,
		Total:            int64(len(vettings)),
		Page:             1,
		PageSize:         len(vettings),
	}, nil
}

// calculateOverallScore calculates the overall vetting score from completed steps
func (s *VettingWorkflowService) calculateOverallScore(vetting *rentalDomain.VettingWorkflow) float64 {
	if len(vetting.VerificationSteps) == 0 {
		return 0.0
	}

	totalScore := 0.0
	completedSteps := 0

	for _, step := range vetting.VerificationSteps {
		if step.Status == rentalDomain.StepStatusCompleted && step.Score != nil {
			totalScore += *step.Score
			completedSteps++
		}
	}

	if completedSteps == 0 {
		return 0.0
	}

	return totalScore / float64(completedSteps)
}
