package handlers

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// VettingSagaCoordinator coordinates the vetting workflow saga
// Monitors all vetting steps and makes final approval/rejection decisions
// Listens to VettingWorkflowStartedEvent and step update events
type VettingSagaCoordinator struct {
	vettingService  *rentalServices.VettingWorkflowService
	prospectService *rentalServices.ProspectService
	logger          domain.Logger
	checkInterval   time.Duration // How often to check workflow status
}

// NewVettingSagaCoordinator creates a new vetting saga coordinator
func NewVettingSagaCoordinator(
	vettingService *rentalServices.VettingWorkflowService,
	prospectService *rentalServices.ProspectService,
	logger domain.Logger,
) *VettingSagaCoordinator {
	return &VettingSagaCoordinator{
		vettingService:  vettingService,
		prospectService: prospectService,
		logger:          logger,
		checkInterval:   30 * time.Second, // Check every 30 seconds
	}
}

// HandleVettingStarted processes the VettingWorkflowStartedEvent
// Initiates monitoring of the vetting workflow
func (c *VettingSagaCoordinator) HandleVettingStarted(ctx context.Context, event rentalDomain.VettingWorkflowStartedEvent) error {
	c.logger.Info(fmt.Sprintf("VettingSagaCoordinator: Monitoring vetting workflow %s for prospect %s",
		event.VettingID.String(), event.ProspectID.String()))

	// Start monitoring in background
	go c.monitorVettingWorkflow(context.Background(), event.VettingID, event.ProspectID, domain.ID{} /* tenantID */)

	return nil
}

// monitorVettingWorkflow monitors a vetting workflow until completion
func (c *VettingSagaCoordinator) monitorVettingWorkflow(ctx context.Context, vettingID, prospectID, tenantID domain.ID) {
	startTime := time.Now()
	maxDuration := 24 * time.Hour // Maximum time to wait for vetting completion

	ticker := time.NewTicker(c.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Check if workflow is complete
			complete, err := c.checkWorkflowStatus(ctx, vettingID, tenantID)
			if err != nil {
				c.logger.Error(fmt.Sprintf("Error checking vetting workflow %s: %v", vettingID.String(), err))
				continue
			}

			if complete {
				c.logger.Info(fmt.Sprintf("Vetting workflow %s completed", vettingID.String()))
				return
			}

			// Check for timeout
			if time.Since(startTime) > maxDuration {
				c.logger.Warn(fmt.Sprintf("Vetting workflow %s timed out after 24 hours", vettingID.String()))
				_ = c.handleVettingTimeout(ctx, vettingID, prospectID, tenantID)
				return
			}

		case <-ctx.Done():
			c.logger.Info(fmt.Sprintf("Monitoring cancelled for vetting workflow %s", vettingID.String()))
			return
		}
	}
}

// checkWorkflowStatus checks if all vetting steps are complete and aggregates results
func (c *VettingSagaCoordinator) checkWorkflowStatus(ctx context.Context, vettingID, tenantID domain.ID) (bool, error) {
	// Get current vetting workflow progress
	progress, err := c.vettingService.GetVettingProgress(ctx, vettingID, tenantID)
	if err != nil {
		return false, err
	}

	// Check if all steps are completed (or failed/skipped)
	if progress.ProgressPercentage < 100 {
		c.logger.Debug(fmt.Sprintf("Vetting workflow %s at %.1f%% completion", vettingID.String(), progress.ProgressPercentage))
		return false, nil
	}

	// All steps complete - aggregate results and make final decision
	c.logger.Info(fmt.Sprintf("All vetting steps complete for workflow %s, aggregating results", vettingID.String()))

	err = c.aggregateResultsAndComplete(ctx, vettingID, tenantID)
	if err != nil {
		c.logger.Error(fmt.Sprintf("Failed to aggregate vetting results for workflow %s: %v", vettingID.String(), err))
		return false, err
	}

	return true, nil
}

// aggregateResultsAndComplete aggregates all step results and completes the vetting workflow
func (c *VettingSagaCoordinator) aggregateResultsAndComplete(ctx context.Context, vettingID, tenantID domain.ID) error {
	// Get full vetting workflow details
	vettingResp, err := c.vettingService.GetVettingWorkflow(ctx, vettingID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to retrieve vetting workflow: %w", err)
	}

	vetting := vettingResp.VettingWorkflow

	// Analyze all verification steps
	analysis := c.analyzeVettingResults(vetting)

	// Build VettingResults from analysis
	vettingResults := rentalDomain.VettingResults{
		Passed:          analysis.Passed,
		FailedChecks:    []string{},
		Recommendations: []string{analysis.Recommendation},
		RiskFactors:     analysis.RedFlags,
		PositiveFactors: analysis.PositiveFactors,
		DetailedScores:  map[string]float64{},
	}

	// Extract failed checks from analysis
	if analysis.FailedSteps > 0 {
		for stepName, stepData := range analysis.StepResults {
			if stepMap, ok := stepData.(map[string]interface{}); ok {
				if status, ok := stepMap["status"].(rentalDomain.VerificationStepStatus); ok {
					if status == rentalDomain.StepStatusFailed {
						vettingResults.FailedChecks = append(vettingResults.FailedChecks, stepName)
					}
				}
			}
		}
	}

	// Prepare completion request
	completeReq := rentalServices.CompleteVettingRequest{
		OverallScore:      float64(analysis.OverallScore),
		Results:           vettingResults,
		ManualReviewNotes: &analysis.Notes,
		CompletedBy:       domain.ID{}, // System-completed
	}

	// Complete the vetting workflow
	_, err = c.vettingService.CompleteVetting(ctx, vettingID, tenantID, completeReq)
	if err != nil {
		return fmt.Errorf("failed to complete vetting workflow: %w", err)
	}

	// Update prospect status based on vetting result
	err = c.updateProspectStatus(ctx, vetting.ProspectID, tenantID, analysis)
	if err != nil {
		c.logger.Error(fmt.Sprintf("Failed to update prospect status: %v", err))
		// Don't return error - vetting is still complete
	}

	c.logger.Info(fmt.Sprintf("Vetting workflow %s completed. Score: %d, Passed: %v, Recommendation: %s",
		vettingID.String(), analysis.OverallScore, analysis.Passed, analysis.Recommendation))

	return nil
}

// VettingAnalysis represents the aggregated analysis of all vetting steps
type VettingAnalysis struct {
	OverallScore          int
	Passed                bool
	Recommendation        string // approve, reject, manual_review
	Notes                 string
	StepResults           map[string]interface{}
	RequiresManualReview  bool
	RedFlags              []string
	PositiveFactors       []string
	CompletedSteps        int
	FailedSteps           int
	PassedSteps           int
}

// analyzeVettingResults analyzes all vetting step results and makes final decision
func (c *VettingSagaCoordinator) analyzeVettingResults(vetting *rentalDomain.VettingWorkflow) VettingAnalysis {
	var scores []int
	var redFlags []string
	var positiveFactors []string
	stepResults := make(map[string]interface{})
	completedSteps := 0
	failedSteps := 0
	passedSteps := 0

	requiresManualReview := false

	// Analyze each verification step
	for _, step := range vetting.VerificationSteps {
		stepName := step.StepName
		stepResults[stepName] = map[string]interface{}{
			"status":    step.Status,
			"result":    step.Result,
			"duration":  step.Duration,
			"completed": step.CompletedAt,
		}

		// Count step statuses
		switch step.Status {
		case rentalDomain.StepStatusCompleted:
			completedSteps++
			passedSteps++
		case rentalDomain.StepStatusFailed:
			completedSteps++
			failedSteps++
		case rentalDomain.StepStatusSkipped:
			completedSteps++
		}

		// Extract scores and recommendations from step results
		if step.Result != nil {
			// Extract aggregate score
			if score, ok := step.Result["aggregate_score"].(int); ok {
				scores = append(scores, score)
			} else if score, ok := step.Result["aggregate_score"].(float64); ok {
				scores = append(scores, int(score))
			}

			// Check if manual review is required
			if requiresReview, ok := step.Result["requires_manual_review"].(bool); ok && requiresReview {
				requiresManualReview = true
			}

			// Extract red flags
			if flags, ok := step.Result["red_flags"].([]interface{}); ok {
				for _, flag := range flags {
					if flagStr, ok := flag.(string); ok {
						redFlags = append(redFlags, fmt.Sprintf("[%s] %s", stepName, flagStr))
					}
				}
			} else if flags, ok := step.Result["red_flags"].([]string); ok {
				for _, flag := range flags {
					redFlags = append(redFlags, fmt.Sprintf("[%s] %s", stepName, flag))
				}
			}

			// Extract positive factors
			if factors, ok := step.Result["positive_factors"].([]interface{}); ok {
				for _, factor := range factors {
					if factorStr, ok := factor.(string); ok {
						positiveFactors = append(positiveFactors, fmt.Sprintf("[%s] %s", stepName, factorStr))
					}
				}
			} else if factors, ok := step.Result["positive_factors"].([]string); ok {
				for _, factor := range factors {
					positiveFactors = append(positiveFactors, fmt.Sprintf("[%s] %s", stepName, factor))
				}
			}
		}

		// Step failed
		if step.Status == rentalDomain.StepStatusFailed {
			redFlags = append(redFlags, fmt.Sprintf("%s check failed", stepName))
		}
	}

	// Calculate overall score (average of all step scores)
	overallScore := 0
	if len(scores) > 0 {
		sum := 0
		for _, score := range scores {
			sum += score
		}
		overallScore = sum / len(scores)
	}

	// Apply penalty for failed steps
	if failedSteps > 0 {
		penalty := failedSteps * 15 // -15 points per failed step
		overallScore -= penalty
		if overallScore < 0 {
			overallScore = 0
		}
	}

	// Determine recommendation based on overall score, failed steps, and manual review flag
	recommendation := "approve"
	passed := true

	if failedSteps > 2 {
		// More than 2 failed steps = automatic rejection
		recommendation = "reject"
		passed = false
	} else if failedSteps > 0 || requiresManualReview || overallScore < 70 {
		// Any failed steps, manual review flagged, or score below 70 = manual review
		recommendation = "manual_review"
		passed = false
	} else if overallScore < 60 {
		// Score below 60 = rejection
		recommendation = "reject"
		passed = false
	}

	// Check if score meets pass threshold
	if float64(overallScore) >= vetting.PassThreshold {
		passed = true
	} else {
		passed = false
		if recommendation == "approve" {
			recommendation = "manual_review"
		}
	}

	// Build notes
	notes := c.buildVettingNotes(overallScore, passedSteps, failedSteps, redFlags, positiveFactors)

	return VettingAnalysis{
		OverallScore:         overallScore,
		Passed:               passed,
		Recommendation:       recommendation,
		Notes:                notes,
		StepResults:          stepResults,
		RequiresManualReview: requiresManualReview,
		RedFlags:             redFlags,
		PositiveFactors:      positiveFactors,
		CompletedSteps:       completedSteps,
		FailedSteps:          failedSteps,
		PassedSteps:          passedSteps,
	}
}

// buildVettingNotes builds human-readable notes from vetting analysis
func (c *VettingSagaCoordinator) buildVettingNotes(
	score int,
	passedSteps, failedSteps int,
	redFlags, positiveFactors []string,
) string {
	notes := fmt.Sprintf("Overall Score: %d/100\n", score)
	notes += fmt.Sprintf("Passed Steps: %d, Failed Steps: %d\n\n", passedSteps, failedSteps)

	if len(redFlags) > 0 {
		notes += "Red Flags:\n"
		for _, flag := range redFlags {
			notes += fmt.Sprintf("  - %s\n", flag)
		}
		notes += "\n"
	}

	if len(positiveFactors) > 0 {
		notes += "Positive Factors:\n"
		for _, factor := range positiveFactors {
			notes += fmt.Sprintf("  - %s\n", factor)
		}
		notes += "\n"
	}

	return notes
}

// updateProspectStatus updates prospect status based on vetting results
func (c *VettingSagaCoordinator) updateProspectStatus(
	ctx context.Context,
	prospectID, tenantID domain.ID,
	analysis VettingAnalysis,
) error {

	// Update prospect based on vetting recommendation
	var err error
	switch analysis.Recommendation {
	case "approve":
		// Approve prospect
		approveReq := rentalServices.ApproveProspectRequest{
			Reason:      "Vetting completed successfully with passing score",
			ApprovedBy:  domain.ID{}, // System
			AutoConvert: false,
		}
		_, err = c.prospectService.ApproveProspect(ctx, prospectID, tenantID, approveReq)
		return err

	case "reject":
		// Reject prospect
		rejectReq := rentalServices.RejectProspectRequest{
			Reason:     fmt.Sprintf("Vetting failed. Score: %d. Red flags: %d", analysis.OverallScore, len(analysis.RedFlags)),
			RejectedBy: domain.ID{}, // System
		}
		_, err = c.prospectService.RejectProspect(ctx, prospectID, tenantID, rejectReq)
		return err

	case "manual_review":
		// Keep in vetting status for manual review
		// Log that manual review is required
		c.logger.Info(fmt.Sprintf("Prospect %s requires manual review. Score: %d, Red flags: %d",
			prospectID.String(), analysis.OverallScore, len(analysis.RedFlags)))

		// Prospect status remains "in_vetting" until manual review is performed
		return nil

	default:
		c.logger.Warn(fmt.Sprintf("Unknown recommendation '%s' for prospect %s", analysis.Recommendation, prospectID.String()))
		return nil
	}
}

// handleVettingTimeout handles vetting workflows that timeout
func (c *VettingSagaCoordinator) handleVettingTimeout(ctx context.Context, vettingID, prospectID, tenantID domain.ID) error {
	c.logger.Warn(fmt.Sprintf("Handling timeout for vetting workflow %s", vettingID.String()))

	// Get current vetting workflow
	vettingResp, err := c.vettingService.GetVettingWorkflow(ctx, vettingID, tenantID)
	if err != nil {
		return err
	}

	vetting := vettingResp.VettingWorkflow

	// Mark workflow as requiring manual review due to timeout
	timeoutNotes := fmt.Sprintf("Vetting workflow timed out after 24 hours. Completed: %d/%d steps", vetting.CompletedSteps, vetting.TotalSteps)

	vettingResults := rentalDomain.VettingResults{
		Passed:          false,
		FailedChecks:    []string{},
		Recommendations: []string{"manual_review"},
		RiskFactors:     []string{"Vetting workflow timed out"},
	}

	completeReq := rentalServices.CompleteVettingRequest{
		OverallScore:      0,
		Results:           vettingResults,
		ManualReviewNotes: &timeoutNotes,
		CompletedBy:       domain.ID{}, // System
	}

	_, err = c.vettingService.CompleteVetting(ctx, vettingID, tenantID, completeReq)
	return err
}

// GetHandlerName returns the name of this handler
func (c *VettingSagaCoordinator) GetHandlerName() string {
	return "VettingSagaCoordinator"
}

// GetEventTypes returns the event types this handler subscribes to
func (c *VettingSagaCoordinator) GetEventTypes() []string {
	return []string{"rental.vetting.workflow_started"}
}

// Helper function to create time pointer
func timePtr(t time.Time) *time.Time {
	return &t
}
