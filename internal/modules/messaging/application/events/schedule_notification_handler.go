package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/infrastructure/scheduler"
)

// ScheduleNotificationHandler handles scheduled notification events
// This handler is responsible for processing ScheduleTriggeredEvent for notification-type schedules
type ScheduleNotificationHandler struct {
	executionService   *services.ScheduleExecutionService
	tenantScheduleRepo scheduling.TenantScheduleRepository
	notificationService NotificationService
	logger             domain.Logger
}

// NotificationService defines the interface for sending notifications
type NotificationService interface {
	SendNotification(ctx context.Context, req SendNotificationRequest) (*SendNotificationResponse, error)
	SendBulkNotifications(ctx context.Context, req SendBulkNotificationRequest) (*SendBulkNotificationResponse, error)
}

// SendNotificationRequest represents a notification request
type SendNotificationRequest struct {
	Type           string
	Channel        string
	Priority       string
	Title          string
	Message        string
	RecipientID    *domain.ID
	RecipientEmail *string
	RecipientPhone *string
	TenantID       domain.ID
	SenderID       domain.ID
	ContextType    *string
	ContextID      *domain.ID
	Data           map[string]interface{}
	TemplateID     *string
	ExpiresAt      *interface{}
}

// SendNotificationResponse represents a notification response
type SendNotificationResponse struct {
	NotificationID domain.ID
	Status         string
	SentAt         interface{}
}

// SendBulkNotificationRequest represents a bulk notification request
type SendBulkNotificationRequest struct {
	Notifications []SendNotificationRequest
	BatchSize     int
}

// SendBulkNotificationResponse represents a bulk notification response
type SendBulkNotificationResponse struct {
	TotalSent     int
	TotalFailed   int
	NotificationIDs []domain.ID
}

// NewScheduleNotificationHandler creates a new schedule notification handler
func NewScheduleNotificationHandler(
	executionService *services.ScheduleExecutionService,
	tenantScheduleRepo scheduling.TenantScheduleRepository,
	notificationService NotificationService,
	logger domain.Logger,
) *ScheduleNotificationHandler {
	return &ScheduleNotificationHandler{
		executionService:    executionService,
		tenantScheduleRepo:  tenantScheduleRepo,
		notificationService: notificationService,
		logger:              logger,
	}
}

// HandleScheduleTriggered handles the ScheduleTriggeredEvent for notification schedules
// This is called when a notification schedule (rent_reminder, lease_expiry, etc.) is triggered by cron
func (h *ScheduleNotificationHandler) HandleScheduleTriggered(ctx context.Context, event scheduler.ScheduleTriggeredEvent) error {
	if h.logger != nil {
		h.logger.Info("Handling ScheduleTriggered event for notification",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID},
			domain.Field{Key: "schedule_type", Value: event.ScheduleType},
			domain.Field{Key: "execution_id", Value: event.ExecutionID})
	}

	// Route to specific handler based on schedule type
	var err error
	switch event.ScheduleType {
	case "rent_reminder":
		err = h.handleRentReminder(ctx, event)
	case "lease_expiry_notice":
		err = h.handleLeaseExpiryNotice(ctx, event)
	case "payment_confirmation":
		err = h.handlePaymentConfirmation(ctx, event)
	case "maintenance_update":
		err = h.handleMaintenanceUpdate(ctx, event)
	default:
		if h.logger != nil {
			h.logger.Warn("Unknown schedule type for notification handler",
				domain.Field{Key: "schedule_type", Value: event.ScheduleType})
		}
		return fmt.Errorf("unknown schedule type: %s", event.ScheduleType)
	}

	if err != nil {
		// Mark execution as failed
		failReq := services.FailExecutionRequest{
			ExecutionID:  event.ExecutionID,
			ErrorMessage: fmt.Sprintf("Failed to process scheduled notification: %v", err),
			Retryable:    true, // Most notification failures are retryable
		}

		if failErr := h.executionService.FailExecution(ctx, failReq); failErr != nil {
			if h.logger != nil {
				h.logger.Error("Failed to mark execution as failed",
					domain.Field{Key: "error", Value: failErr.Error()},
					domain.Field{Key: "execution_id", Value: event.ExecutionID})
			}
		}

		return err
	}

	// Mark execution as completed
	completeReq := services.CompleteExecutionRequest{
		ExecutionID: event.ExecutionID,
		NextRunAt:   nil, // Will be calculated by the schedule
	}

	if completeErr := h.executionService.CompleteExecution(ctx, completeReq); completeErr != nil {
		if h.logger != nil {
			h.logger.Error("Failed to mark execution as completed",
				domain.Field{Key: "error", Value: completeErr.Error()},
				domain.Field{Key: "execution_id", Value: event.ExecutionID})
		}
		return completeErr
	}

	return nil
}

// handleRentReminder processes rent reminder notifications
func (h *ScheduleNotificationHandler) handleRentReminder(ctx context.Context, event scheduler.ScheduleTriggeredEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing rent reminder notification",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID})
	}

	// Parse schedule config (will be used in future implementation)
	_, err := h.parseScheduleConfig(event.Config)
	if err != nil {
		return fmt.Errorf("failed to parse schedule config: %w", err)
	}

	// Start processing the execution
	if err := h.executionService.StartProcessing(ctx, event.ExecutionID); err != nil {
		return fmt.Errorf("failed to start processing: %w", err)
	}

	// TODO: Fetch renters from database based on config
	// For now, this is a placeholder - actual implementation would:
	// 1. Query rental_management schema for active leases
	// 2. Filter by payment due date (e.g., within next 7 days)
	// 3. Get renter contact information
	// 4. Build notification list

	// Example pseudo-code:
	// renters := h.rentalRepo.FindRentersWithUpcomingRent(ctx, event.TenantID, config)
	// notifications := h.buildRentReminderNotifications(renters, config)
	// result := h.notificationService.SendBulkNotifications(ctx, notifications)

	// Update execution progress
	updateReq := services.UpdateProgressRequest{
		ExecutionID:     event.ExecutionID,
		ItemsProcessed:  0, // Number of renters processed
		ItemsSuccessful: 0, // Notifications sent successfully
		ItemsFailed:     0, // Notifications that failed
	}

	if err := h.executionService.UpdateProgress(ctx, updateReq); err != nil {
		if h.logger != nil {
			h.logger.Warn("Failed to update execution progress",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	if h.logger != nil {
		h.logger.Info("Rent reminder notifications processed",
			domain.Field{Key: "execution_id", Value: event.ExecutionID},
			domain.Field{Key: "processed", Value: updateReq.ItemsProcessed})
	}

	return nil
}

// handleLeaseExpiryNotice processes lease expiry notifications
func (h *ScheduleNotificationHandler) handleLeaseExpiryNotice(ctx context.Context, event scheduler.ScheduleTriggeredEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing lease expiry notice",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID})
	}

	// Parse schedule config (will be used in future implementation)
	_, err := h.parseScheduleConfig(event.Config)
	if err != nil {
		return fmt.Errorf("failed to parse schedule config: %w", err)
	}

	// Start processing
	if err := h.executionService.StartProcessing(ctx, event.ExecutionID); err != nil {
		return fmt.Errorf("failed to start processing: %w", err)
	}

	// TODO: Fetch leases expiring soon
	// 1. Query rental_management schema for leases expiring within configured days
	// 2. Get property owner and renter contact information
	// 3. Build notification list for both owners and renters
	// 4. Send notifications via configured channels

	// Update execution progress
	updateReq := services.UpdateProgressRequest{
		ExecutionID:     event.ExecutionID,
		ItemsProcessed:  0,
		ItemsSuccessful: 0,
		ItemsFailed:     0,
	}

	if err := h.executionService.UpdateProgress(ctx, updateReq); err != nil {
		if h.logger != nil {
			h.logger.Warn("Failed to update execution progress",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	if h.logger != nil {
		h.logger.Info("Lease expiry notices processed",
			domain.Field{Key: "execution_id", Value: event.ExecutionID},
			domain.Field{Key: "processed", Value: updateReq.ItemsProcessed})
	}

	return nil
}

// handlePaymentConfirmation processes payment confirmation notifications
func (h *ScheduleNotificationHandler) handlePaymentConfirmation(ctx context.Context, event scheduler.ScheduleTriggeredEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing payment confirmation notification",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID})
	}

	// Parse schedule config (will be used in future implementation)
	_, err := h.parseScheduleConfig(event.Config)
	if err != nil {
		return fmt.Errorf("failed to parse schedule config: %w", err)
	}

	// Start processing
	if err := h.executionService.StartProcessing(ctx, event.ExecutionID); err != nil {
		return fmt.Errorf("failed to start processing: %w", err)
	}

	// TODO: Fetch recent payments
	// 1. Query financial_management schema for payments received since last run
	// 2. Get payer contact information
	// 3. Build confirmation notification list
	// 4. Send confirmations via configured channels (email, SMS)

	// Update execution progress
	updateReq := services.UpdateProgressRequest{
		ExecutionID:     event.ExecutionID,
		ItemsProcessed:  0,
		ItemsSuccessful: 0,
		ItemsFailed:     0,
	}

	if err := h.executionService.UpdateProgress(ctx, updateReq); err != nil {
		if h.logger != nil {
			h.logger.Warn("Failed to update execution progress",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	if h.logger != nil {
		h.logger.Info("Payment confirmations processed",
			domain.Field{Key: "execution_id", Value: event.ExecutionID},
			domain.Field{Key: "processed", Value: updateReq.ItemsProcessed})
	}

	return nil
}

// handleMaintenanceUpdate processes maintenance update notifications
func (h *ScheduleNotificationHandler) handleMaintenanceUpdate(ctx context.Context, event scheduler.ScheduleTriggeredEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing maintenance update notification",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID})
	}

	// Parse schedule config (will be used in future implementation)
	_, err := h.parseScheduleConfig(event.Config)
	if err != nil {
		return fmt.Errorf("failed to parse schedule config: %w", err)
	}

	// Start processing
	if err := h.executionService.StartProcessing(ctx, event.ExecutionID); err != nil {
		return fmt.Errorf("failed to start processing: %w", err)
	}

	// TODO: Fetch maintenance requests with updates
	// 1. Query maintenance_management schema for work orders updated since last run
	// 2. Get requester and property owner contact information
	// 3. Build update notification list
	// 4. Send updates via configured channels

	// Update execution progress
	updateReq := services.UpdateProgressRequest{
		ExecutionID:     event.ExecutionID,
		ItemsProcessed:  0,
		ItemsSuccessful: 0,
		ItemsFailed:     0,
	}

	if err := h.executionService.UpdateProgress(ctx, updateReq); err != nil {
		if h.logger != nil {
			h.logger.Warn("Failed to update execution progress",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	if h.logger != nil {
		h.logger.Info("Maintenance updates processed",
			domain.Field{Key: "execution_id", Value: event.ExecutionID},
			domain.Field{Key: "processed", Value: updateReq.ItemsProcessed})
	}

	return nil
}

// parseScheduleConfig parses the JSONB config from the schedule
func (h *ScheduleNotificationHandler) parseScheduleConfig(configBytes []byte) (map[string]interface{}, error) {
	if len(configBytes) == 0 {
		return make(map[string]interface{}), nil
	}

	var config map[string]interface{}
	if err := json.Unmarshal(configBytes, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return config, nil
}

// Helper methods for building notifications (to be implemented)

func (h *ScheduleNotificationHandler) buildRentReminderNotifications(
	renters []interface{}, // TODO: Define proper Renter type
	config map[string]interface{},
) SendBulkNotificationRequest {
	// TODO: Implement notification building logic
	return SendBulkNotificationRequest{
		Notifications: []SendNotificationRequest{},
		BatchSize:     100,
	}
}

func (h *ScheduleNotificationHandler) buildLeaseExpiryNotifications(
	leases []interface{}, // TODO: Define proper Lease type
	config map[string]interface{},
) SendBulkNotificationRequest {
	// TODO: Implement notification building logic
	return SendBulkNotificationRequest{
		Notifications: []SendNotificationRequest{},
		BatchSize:     100,
	}
}
