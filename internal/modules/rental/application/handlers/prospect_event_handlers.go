package handlers

import (
	"context"
	"fmt"
	"log"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ProspectEventHandler handles prospect lifecycle events for workflow orchestration
type ProspectEventHandler struct {
	logger              domain.Logger
	userService         UserService            // Cross-module integration for user creation
	notificationService NotificationService    // Cross-module integration for notifications
	propertyService     PropertyService        // Cross-module integration for property updates
	paymentService      PaymentService         // Cross-module integration for payment setup
	vettingService      VettingService         // Internal vetting workflow orchestration
	vettingRepo         rentalDomain.VettingWorkflowRepository // Repository for vetting workflow updates
}

// Cross-module service interfaces for dependency injection
type UserService interface {
	CreateRenterAccount(ctx context.Context, prospect *rentalDomain.Prospect) (*domain.ID, error)
	ActivateRenterAccount(ctx context.Context, userID domain.ID, renterProfileID domain.ID) error
}

type NotificationService interface {
	SendWelcomeEmail(ctx context.Context, email, firstName, lastName string) error
	SendApplicationConfirmation(ctx context.Context, email, firstName, lastName string, applicationID domain.ID) error
	SendApprovalNotification(ctx context.Context, email, firstName, lastName string, reason string) error
	SendRejectionNotification(ctx context.Context, email, firstName, lastName string, reason string) error
	SendActivationEmail(ctx context.Context, email, firstName, lastName string, userAccountID domain.ID, autoLoginEnabled bool) error
}

type PropertyService interface {
	UpdatePropertyAvailability(ctx context.Context, propertyID domain.ID, available bool) error
	ReservePropertyForRenter(ctx context.Context, propertyID domain.ID, renterID domain.ID) error
}

type PaymentService interface {
	SetupRenterPaymentProfile(ctx context.Context, renterProfileID domain.ID, email, firstName, lastName string) error
	CreateInitialPaymentSchedule(ctx context.Context, renterProfileID domain.ID, leaseID domain.ID) error
}

type VettingService interface {
	StartAutomatedVetting(ctx context.Context, prospectID domain.ID) error
	ProcessVettingResult(ctx context.Context, vettingID domain.ID, result string) error
}

// NewProspectEventHandler creates a new prospect event handler
func NewProspectEventHandler(
	logger domain.Logger,
	userService UserService,
	notificationService NotificationService,
	propertyService PropertyService,
	paymentService PaymentService,
	vettingService VettingService,
	vettingRepo rentalDomain.VettingWorkflowRepository,
) *ProspectEventHandler {
	return &ProspectEventHandler{
		logger:              logger,
		userService:         userService,
		notificationService: notificationService,
		propertyService:     propertyService,
		paymentService:      paymentService,
		vettingService:      vettingService,
		vettingRepo:         vettingRepo,
	}
}

// HandleProspectCreated handles the prospect creation event
// Workflow: ProspectCreated → NotificationService (welcome email)
func (h *ProspectEventHandler) HandleProspectCreated(ctx context.Context, event domain.DomainEvent) error {
	h.logEvent("ProspectCreated", event.GetAggregateID())

	// Extract event payload - in a real implementation, you'd unmarshal the specific event
	payload := event.GetPayload()
	eventData, ok := payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid event payload format")
	}

	email, _ := eventData["email"].(string)
	firstName, _ := eventData["first_name"].(string)
	lastName, _ := eventData["last_name"].(string)

	if email == "" || firstName == "" || lastName == "" {
		return fmt.Errorf("missing required prospect information")
	}

	// Send welcome email
	if err := h.notificationService.SendWelcomeEmail(ctx, email, firstName, lastName); err != nil {
		h.logger.Error("Failed to send welcome email",
			domain.Field{Key: "prospect_id", Value: event.GetAggregateID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	h.logger.Info("Welcome email sent successfully",
		domain.Field{Key: "prospect_id", Value: event.GetAggregateID().String()},
		domain.Field{Key: "email", Value: email})

	return nil
}

// HandleApplicationSubmitted handles the application submission event
// Workflow: ApplicationSubmitted → VettingService (start automated checks)
func (h *ProspectEventHandler) HandleApplicationSubmitted(ctx context.Context, event domain.DomainEvent) error {
	h.logEvent("ApplicationSubmitted", event.GetAggregateID())

	payload := event.GetPayload()
	eventData, ok := payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid event payload format")
	}

	prospectID := event.GetAggregateID()
	email, _ := eventData["email"].(string)
	firstName, _ := eventData["first_name"].(string)
	lastName, _ := eventData["last_name"].(string)

	// Send application confirmation
	if err := h.notificationService.SendApplicationConfirmation(ctx, email, firstName, lastName, prospectID); err != nil {
		h.logger.Error("Failed to send application confirmation",
			domain.Field{Key: "prospect_id", Value: prospectID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the workflow for notification errors
	}

	// Start automated vetting process
	if err := h.vettingService.StartAutomatedVetting(ctx, prospectID); err != nil {
		h.logger.Error("Failed to start automated vetting",
			domain.Field{Key: "prospect_id", Value: prospectID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to start vetting workflow: %w", err)
	}

	h.logger.Info("Automated vetting started successfully",
		domain.Field{Key: "prospect_id", Value: prospectID.String()})

	return nil
}

// HandleProspectApproved handles the prospect approval event
// Workflow: ProspectApproved → VettingWorkflow (mark as completed) + NotificationService (activation email)
func (h *ProspectEventHandler) HandleProspectApproved(ctx context.Context, event domain.DomainEvent) error {
	h.logEvent("ProspectApproved", event.GetAggregateID())

	payload := event.GetPayload()

	// Type assertion to ProspectApprovedEvent for proper access
	approvedEvent, ok := payload.(rentalDomain.ProspectApprovedEvent)
	if !ok {
		// Fallback to map for backwards compatibility
		eventData, mapOk := payload.(map[string]interface{})
		if !mapOk {
			return fmt.Errorf("invalid event payload format")
		}

		prospectID := event.GetAggregateID()
		email, _ := eventData["email"].(string)
		firstName, _ := eventData["first_name"].(string)
		lastName, _ := eventData["last_name"].(string)
		reason, _ := eventData["approval_reason"].(string)

		// Send approval notification
		if err := h.notificationService.SendApprovalNotification(ctx, email, firstName, lastName, reason); err != nil {
			h.logger.Error("Failed to send approval notification",
				domain.Field{Key: "prospect_id", Value: prospectID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			// Don't fail the workflow for notification errors
		}

		h.logger.Info("Prospect approved, notification sent",
			domain.Field{Key: "prospect_id", Value: prospectID.String()},
			domain.Field{Key: "email", Value: email})

		return nil
	}

	prospectID := approvedEvent.ProspectID

	// Send approval notification
	if err := h.notificationService.SendApprovalNotification(ctx, approvedEvent.Email, approvedEvent.FirstName, approvedEvent.LastName, approvedEvent.ApprovalReason); err != nil {
		h.logger.Error("Failed to send approval notification",
			domain.Field{Key: "prospect_id", Value: prospectID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the workflow for notification errors
	}

	// Update vetting workflow status to completed/approved
	// Note: We need the tenant_id to fetch the vetting workflow
	// Since ProspectApprovedEvent doesn't include tenant_id, we'll need to get it from context or event metadata
	// For now, we'll attempt to fetch without tenant filtering and rely on the repository to handle it
	tenantID := event.GetTenantID()

	if tenantID == (domain.ID{}) {
		h.logger.Warn("No tenant ID in event, skipping vetting workflow update",
			domain.Field{Key: "prospect_id", Value: prospectID.String()})
	} else {
		// Fetch the vetting workflow for this prospect
		vetting, err := h.vettingRepo.GetByProspectID(ctx, prospectID, tenantID)
		if err != nil {
			h.logger.Warn("No vetting workflow found for prospect, or error fetching",
				domain.Field{Key: "prospect_id", Value: prospectID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			// Don't fail if no vetting workflow exists - prospect might have been manually approved
		} else {
			// Update vetting workflow to completed status
			if err := h.updateVettingWorkflowToApproved(ctx, vetting, approvedEvent.ApprovedBy); err != nil {
				h.logger.Error("Failed to update vetting workflow status",
					domain.Field{Key: "prospect_id", Value: prospectID.String()},
					domain.Field{Key: "vetting_id", Value: vetting.ID.String()},
					domain.Field{Key: "error", Value: err.Error()})
				// Don't fail the entire workflow, but log the error
			} else {
				h.logger.Info("Vetting workflow updated to approved status",
					domain.Field{Key: "prospect_id", Value: prospectID.String()},
					domain.Field{Key: "vetting_id", Value: vetting.ID.String()})
			}
		}
	}

	h.logger.Info("Prospect approved, notification sent",
		domain.Field{Key: "prospect_id", Value: prospectID.String()},
		domain.Field{Key: "email", Value: approvedEvent.Email})

	return nil
}

// updateVettingWorkflowToApproved updates the vetting workflow to completed/approved status
func (h *ProspectEventHandler) updateVettingWorkflowToApproved(ctx context.Context, vetting *rentalDomain.VettingWorkflow, approvedBy domain.ID) error {
	// If workflow is already completed, no need to update
	if vetting.Status == rentalDomain.VettingStatusCompleted {
		h.logger.Info("Vetting workflow already completed",
			domain.Field{Key: "vetting_id", Value: vetting.ID.String()})
		return nil
	}

	// Start the workflow if it's not already started
	if vetting.Status == rentalDomain.VettingStatusPending {
		if err := vetting.Start(approvedBy); err != nil {
			return fmt.Errorf("failed to start vetting workflow: %w", err)
		}
	}

	// Complete all pending/in-progress verification steps with pass result
	for i := range vetting.VerificationSteps {
		step := &vetting.VerificationSteps[i]

		// Only update pending or in-progress steps
		if step.Status == rentalDomain.StepStatusPending || step.Status == rentalDomain.StepStatusInProgress {
			// Mark step as completed with perfect score
			score := 100.0
			result := map[string]interface{}{
				"status":         "pass",
				"approved_by":    approvedBy.String(),
				"approval_method": "manual_approval",
				"note":           "Automatically approved via manual prospect approval",
			}

			// Complete the step
			if err := vetting.CompleteStep(
				step.StepID,
				true, // success
				&score,
				result,
				"manual_approval",
				approvedBy,
			); err != nil {
				h.logger.Warn("Failed to complete verification step",
					domain.Field{Key: "vetting_id", Value: vetting.ID.String()},
					domain.Field{Key: "step_id", Value: step.StepID},
					domain.Field{Key: "error", Value: err.Error()})
				// Continue with other steps even if one fails
			}
		}
	}

	// Ensure the workflow is marked as completed
	// The CompleteStep method should have triggered this, but we'll verify
	if vetting.Status != rentalDomain.VettingStatusCompleted {
		// Manually mark as completed if not already
		vetting.Status = rentalDomain.VettingStatusCompleted
		now := time.Now()
		vetting.CompletedAt = &now

		if vetting.StartedAt != nil {
			duration := now.Sub(*vetting.StartedAt)
			vetting.ActualDuration = &duration
		}

		// Set overall score to 100 for manual approval
		vetting.OverallScore = 100.0
		vetting.Results.Passed = true
	}

	// Perform manual review to mark as approved
	reviewNotes := "Prospect manually approved, vetting workflow auto-completed"
	if err := vetting.PerformManualReview(rentalDomain.ReviewDecisionApprove, reviewNotes, approvedBy); err != nil {
		// Log but don't fail - the workflow is already in completed state
		h.logger.Warn("Failed to perform manual review",
			domain.Field{Key: "vetting_id", Value: vetting.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
	}

	// Save the updated vetting workflow
	if err := h.vettingRepo.Save(ctx, vetting); err != nil {
		return fmt.Errorf("failed to save vetting workflow: %w", err)
	}

	return nil
}

// HandleProspectRejected handles the prospect rejection event  
// Workflow: ProspectRejected → NotificationService (rejection notification)
func (h *ProspectEventHandler) HandleProspectRejected(ctx context.Context, event domain.DomainEvent) error {
	h.logEvent("ProspectRejected", event.GetAggregateID())

	payload := event.GetPayload()
	eventData, ok := payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid event payload format")
	}

	prospectID := event.GetAggregateID()
	email, _ := eventData["email"].(string)
	firstName, _ := eventData["first_name"].(string)
	lastName, _ := eventData["last_name"].(string)
	reason, _ := eventData["rejection_reason"].(string)

	// Send rejection notification
	if err := h.notificationService.SendRejectionNotification(ctx, email, firstName, lastName, reason); err != nil {
		h.logger.Error("Failed to send rejection notification",
			domain.Field{Key: "prospect_id", Value: prospectID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the workflow for notification errors
	}

	h.logger.Info("Prospect rejected, notification sent",
		domain.Field{Key: "prospect_id", Value: prospectID.String()},
		domain.Field{Key: "email", Value: email})

	return nil
}

// HandleVettingWorkflowCompleted handles the vetting workflow completion event
// Workflow: VettingCompleted → ProspectService (update status based on results)
func (h *ProspectEventHandler) HandleVettingWorkflowCompleted(ctx context.Context, event domain.DomainEvent) error {
	h.logEvent("VettingWorkflowCompleted", event.GetAggregateID())

	payload := event.GetPayload()
	eventData, ok := payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid event payload format")
	}

	vettingID := event.GetAggregateID()
	overallResult, _ := eventData["overall_result"].(string)
	
	// Process vetting result to update prospect status accordingly
	if err := h.vettingService.ProcessVettingResult(ctx, vettingID, overallResult); err != nil {
		h.logger.Error("Failed to process vetting result",
			domain.Field{Key: "vetting_id", Value: vettingID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to process vetting result: %w", err)
	}

	h.logger.Info("Vetting workflow processed successfully",
		domain.Field{Key: "vetting_id", Value: vettingID.String()},
		domain.Field{Key: "result", Value: overallResult})

	return nil
}

// HandleRenterActivated handles the renter activation event
// Workflow: RenterActivated → PropertyService (update availability) + PaymentService (setup profile) + UserService (create account)
func (h *ProspectEventHandler) HandleRenterActivated(ctx context.Context, event domain.DomainEvent) error {
	h.logEvent("RenterActivated", event.GetAggregateID())

	payload := event.GetPayload()
	eventData, ok := payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid event payload format")
	}

	renterProfileID := event.GetAggregateID()
	email, _ := eventData["email"].(string)
	firstName, _ := eventData["first_name"].(string)
	lastName, _ := eventData["last_name"].(string)
	autoLoginEnabled, _ := eventData["auto_login_enabled"].(bool)
	
	// Create user account if not exists
	userAccountIDInterface, exists := eventData["user_account_id"]
	var userAccountID *domain.ID
	if !exists || userAccountIDInterface == nil {
		// Create new user account
		// Note: This would be implemented with actual prospect data
		// For now, we'll simulate account creation
		h.logger.Info("Creating user account for activated renter",
			domain.Field{Key: "renter_profile_id", Value: renterProfileID.String()},
			domain.Field{Key: "email", Value: email})
	} else {
		if id, ok := userAccountIDInterface.(domain.ID); ok {
			userAccountID = &id
		}
	}

	// Setup payment profile for the renter
	if err := h.paymentService.SetupRenterPaymentProfile(ctx, renterProfileID, email, firstName, lastName); err != nil {
		h.logger.Error("Failed to setup payment profile",
			domain.Field{Key: "renter_profile_id", Value: renterProfileID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail activation for payment setup errors
	}

	// Send activation email with account information
	if userAccountID != nil {
		if err := h.notificationService.SendActivationEmail(ctx, email, firstName, lastName, *userAccountID, autoLoginEnabled); err != nil {
			h.logger.Error("Failed to send activation email",
				domain.Field{Key: "renter_profile_id", Value: renterProfileID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			// Don't fail activation for notification errors
		}
	}

	h.logger.Info("Renter activated successfully",
		domain.Field{Key: "renter_profile_id", Value: renterProfileID.String()},
		domain.Field{Key: "email", Value: email})

	return nil
}

// Helper method for consistent event logging
func (h *ProspectEventHandler) logEvent(eventType string, aggregateID domain.ID) {
	if h.logger != nil {
		h.logger.Info(fmt.Sprintf("Processing %s event", eventType),
			domain.Field{Key: "event_type", Value: eventType},
			domain.Field{Key: "aggregate_id", Value: aggregateID.String()})
	} else {
		log.Printf("Processing %s event for aggregate %s", eventType, aggregateID.String())
	}
}