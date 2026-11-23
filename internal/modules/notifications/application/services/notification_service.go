package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/modules/notifications/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// NotificationService handles notification operations
type NotificationService struct {
	notificationRepo domain.NotificationRepository
	preferencesRepo  domain.NotificationPreferencesRepository
	emailService     interfaces.EmailService
	smsService       interfaces.SMSService
	pushService      interfaces.PushService
	templateService  interfaces.TemplateService
	logger           sharedDomain.Logger
}

// NotificationServiceConfig represents notification service configuration
type NotificationServiceConfig struct {
	DefaultRetries   int           `json:"default_retries"`
	RetryDelay       time.Duration `json:"retry_delay"`
	BatchSize        int           `json:"batch_size"`
	EnableRateLimit  bool          `json:"enable_rate_limit"`
	RateLimit        int           `json:"rate_limit"` // notifications per minute
}

// NewNotificationService creates a new notification service
func NewNotificationService(
	notificationRepo domain.NotificationRepository,
	preferencesRepo domain.NotificationPreferencesRepository,
	emailService interfaces.EmailService,
	smsService interfaces.SMSService,
	pushService interfaces.PushService,
	templateService interfaces.TemplateService,
	config NotificationServiceConfig,
	logger sharedDomain.Logger,
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		preferencesRepo:  preferencesRepo,
		emailService:     emailService,
		smsService:       smsService,
		pushService:      pushService,
		templateService:  templateService,
		logger:           logger,
	}
}

// SendNotification sends a single notification
func (s *NotificationService) SendNotification(ctx context.Context, req SendNotificationRequest) (*SendNotificationResponse, error) {
	// Validate request
	if err := s.validateNotificationRequest(req); err != nil {
		return nil, err
	}

	// Check user notification preferences
	prefs, err := s.preferencesRepo.GetByUser(ctx, req.RecipientID, req.TenantID)
	if err != nil {
		// Use default preferences if not found
		prefs = s.preferencesRepo.GetDefault()
		prefs.UserID = req.RecipientID
		prefs.TenantID = req.TenantID
	}

	// Check if this type of notification is enabled for the user
	if !s.isNotificationEnabled(req, prefs) {
		return &SendNotificationResponse{
			NotificationID: sharedDomain.NewID(),
			Status:         "skipped",
			Message:        "Notification disabled by user preferences",
		}, nil
	}

	// Create notification entity
	notification, err := domain.NewNotification(
		domain.NotificationType(req.Type),
		domain.NotificationChannel(req.Channel),
		req.Title,
		req.Message,
		req.RecipientID,
		req.TenantID,
		req.SenderID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	// Set optional properties
	if req.Priority != "" {
		if err := notification.SetPriority(domain.NotificationPriority(req.Priority)); err != nil {
			if s.logger != nil {
				s.logger.Warn("Invalid priority specified", sharedDomain.Field{Key: "priority", Value: req.Priority})
			}
		}
	}

	if req.ContextType != "" && !req.ContextID.IsEmpty() {
		if err := notification.SetContext(req.ContextType, req.ContextID); err != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to set context", sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	if req.ExpiresAt != nil {
		if err := notification.SetExpiration(*req.ExpiresAt); err != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to set expiration", sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	if len(req.Data) > 0 {
		data := domain.NotificationData{
			CustomData: req.Data,
		}
		if err := notification.SetData(data); err != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to set notification data", sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	// Set recipient contact info
	if req.RecipientEmail != "" || req.RecipientPhone != "" {
		if err := notification.SetRecipientContact(req.RecipientEmail, req.RecipientPhone); err != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to set recipient contact", sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	// Save notification to database
	if err := s.notificationRepo.Create(ctx, notification); err != nil {
		return nil, fmt.Errorf("failed to save notification: %w", err)
	}

	// Send notification
	if err := s.deliverNotification(ctx, notification); err != nil {
		// Mark as failed but don't return error - the notification is saved for retry
		if err := notification.MarkAsFailed(err.Error()); err != nil {
			if s.logger != nil {
				s.logger.Error("Failed to mark notification as failed", sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
		if err := s.notificationRepo.Update(ctx, notification); err != nil {
			if s.logger != nil {
				s.logger.Error("Failed to update failed notification", sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	return &SendNotificationResponse{
		NotificationID: notification.ID,
		Status:         string(notification.Status),
		Message:        "Notification processed successfully",
		DeliveredAt:    notification.DeliveredAt,
	}, nil
}

// SendBulkNotifications sends multiple notifications
func (s *NotificationService) SendBulkNotifications(ctx context.Context, req SendBulkNotificationRequest) (*SendBulkNotificationResponse, error) {
	if len(req.Notifications) == 0 {
		return nil, sharedDomain.NewValidationError("notifications", "at least one notification is required")
	}

	if len(req.Notifications) > 1000 {
		return nil, sharedDomain.NewValidationError("notifications", "cannot send more than 1000 notifications at once")
	}

	response := &SendBulkNotificationResponse{
		BatchID:      sharedDomain.NewID().String(),
		Total:        len(req.Notifications),
		Results:      make([]SendNotificationResponse, 0, len(req.Notifications)),
		SuccessCount: 0,
		FailureCount: 0,
	}

	if s.logger != nil {
		s.logger.Info("Starting bulk notification send",
			sharedDomain.Field{Key: "batch_id", Value: response.BatchID},
			sharedDomain.Field{Key: "count", Value: len(req.Notifications)})
	}

	// Process notifications in batches
	batchSize := 100
	if req.BatchSize > 0 && req.BatchSize < batchSize {
		batchSize = req.BatchSize
	}

	for i := 0; i < len(req.Notifications); i += batchSize {
		end := i + batchSize
		if end > len(req.Notifications) {
			end = len(req.Notifications)
		}

		batch := req.Notifications[i:end]
		for _, notifReq := range batch {
			// Set batch ID
			notifReq.BatchID = response.BatchID

			result, err := s.SendNotification(ctx, notifReq)
			if err != nil {
				result = &SendNotificationResponse{
					NotificationID: sharedDomain.NewID(),
					Status:         "failed",
					Message:        err.Error(),
				}
				response.FailureCount++
			} else {
				if result.Status == "delivered" || result.Status == "pending" {
					response.SuccessCount++
				} else {
					response.FailureCount++
				}
			}
			response.Results = append(response.Results, *result)
		}

		// Add delay between batches to avoid rate limiting
		if i+batchSize < len(req.Notifications) {
			time.Sleep(100 * time.Millisecond)
		}
	}

	response.Summary = fmt.Sprintf("Processed %d notifications: %d successful, %d failed",
		response.Total, response.SuccessCount, response.FailureCount)

	if s.logger != nil {
		s.logger.Info("Bulk notification send completed",
			sharedDomain.Field{Key: "batch_id", Value: response.BatchID},
			sharedDomain.Field{Key: "successful", Value: response.SuccessCount},
			sharedDomain.Field{Key: "failed", Value: response.FailureCount})
	}

	return response, nil
}

// GetNotification retrieves a notification by ID
func (s *NotificationService) GetNotification(ctx context.Context, notificationID, userID, tenantID sharedDomain.ID) (*domain.Notification, error) {
	notification, err := s.notificationRepo.GetByID(ctx, notificationID)
	if err != nil {
		return nil, err
	}

	// Check access permissions
	if notification.TenantID != tenantID {
		return nil, fmt.Errorf("notification not found")
	}

	// Non-admin users can only see their own notifications
	if notification.RecipientID != userID {
		// TODO: Check if user is admin
		return nil, fmt.Errorf("notification not found")
	}

	return notification, nil
}

// MarkAsRead marks a notification as read
func (s *NotificationService) MarkAsRead(ctx context.Context, notificationID, userID, tenantID sharedDomain.ID) error {
	notification, err := s.GetNotification(ctx, notificationID, userID, tenantID)
	if err != nil {
		return err
	}

	if err := notification.MarkAsRead(); err != nil {
		return err
	}

	return s.notificationRepo.Update(ctx, notification)
}

// GetUserNotifications retrieves notifications for a user
func (s *NotificationService) GetUserNotifications(ctx context.Context, userID, tenantID sharedDomain.ID, unreadOnly bool, limit, offset int) (*GetNotificationsResponse, error) {
	var notifications []*domain.Notification
	var total int64
	var err error

	if unreadOnly {
		notifications, total, err = s.notificationRepo.GetUnreadByRecipient(ctx, userID, tenantID, limit, offset)
	} else {
		notifications, total, err = s.notificationRepo.GetByRecipient(ctx, userID, tenantID, limit, offset)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get notifications: %w", err)
	}

	// Get unread count
	unreadCount, err := s.notificationRepo.GetUnreadCount(ctx, userID, tenantID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to get unread count", sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		unreadCount = 0
	}

	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}

	return &GetNotificationsResponse{
		Notifications: notifications,
		Total:         total,
		UnreadCount:   unreadCount,
		Page:          page,
		PageSize:      limit,
	}, nil
}

// GetNotificationStats gets notification statistics
func (s *NotificationService) GetNotificationStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.NotificationStats, error) {
	return s.notificationRepo.GetNotificationStats(ctx, tenantID, from, to)
}

// ProcessPendingNotifications processes pending notifications (used by background job)
func (s *NotificationService) ProcessPendingNotifications(ctx context.Context, channel domain.NotificationChannel, limit int) (*ProcessingResult, error) {
	// Get pending notifications
	notifications, err := s.notificationRepo.GetPendingNotifications(ctx, channel, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending notifications: %w", err)
	}

	result := &ProcessingResult{
		Total:      len(notifications),
		Successful: 0,
		Failed:     0,
		Results:    make([]ProcessingNotificationResult, 0, len(notifications)),
	}

	if s.logger != nil {
		s.logger.Info("Processing pending notifications",
			sharedDomain.Field{Key: "channel", Value: string(channel)},
			sharedDomain.Field{Key: "count", Value: len(notifications)})
	}

	for _, notification := range notifications {
		notifResult := ProcessingNotificationResult{
			NotificationID: notification.ID,
		}

		// Check if expired
		if notification.IsExpired() {
			if err := notification.Cancel("Notification expired"); err != nil {
				notifResult.Error = err.Error()
				result.Failed++
			} else {
				if err := s.notificationRepo.Update(ctx, notification); err != nil {
					notifResult.Error = err.Error()
					result.Failed++
				} else {
					notifResult.Success = true
					notifResult.Message = "Expired notification cancelled"
					result.Successful++
				}
			}
			result.Results = append(result.Results, notifResult)
			continue
		}

		// Check if should retry
		if !notification.ShouldRetry() {
			continue
		}

		// Deliver notification
		if err := s.deliverNotification(ctx, notification); err != nil {
			if err := notification.MarkAsFailed(err.Error()); err != nil {
				notifResult.Error = err.Error()
			} else {
				notifResult.Message = fmt.Sprintf("Delivery failed: %s", err.Error())
			}
			result.Failed++
		} else {
			notifResult.Success = true
			notifResult.Message = "Notification delivered successfully"
			result.Successful++
		}

		// Update notification
		if err := s.notificationRepo.Update(ctx, notification); err != nil {
			if s.logger != nil {
				s.logger.Error("Failed to update notification after processing",
					sharedDomain.Field{Key: "notification_id", Value: notification.ID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}

		result.Results = append(result.Results, notifResult)
	}

	if s.logger != nil {
		s.logger.Info("Pending notifications processing completed",
			sharedDomain.Field{Key: "channel", Value: string(channel)},
			sharedDomain.Field{Key: "successful", Value: result.Successful},
			sharedDomain.Field{Key: "failed", Value: result.Failed})
	}

	return result, nil
}

// CleanupOldNotifications cleans up old notifications
func (s *NotificationService) CleanupOldNotifications(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
	deleted, err := s.notificationRepo.DeleteOldNotifications(ctx, olderThan, limit)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old notifications: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("Old notifications cleaned up",
			sharedDomain.Field{Key: "deleted", Value: deleted},
			sharedDomain.Field{Key: "older_than", Value: olderThan.Format(time.RFC3339)})
	}

	return deleted, nil
}

// Helper methods

func (s *NotificationService) validateNotificationRequest(req SendNotificationRequest) error {
	if req.Type == "" {
		return sharedDomain.NewValidationError("type", "notification type is required")
	}

	if req.Channel == "" {
		return sharedDomain.NewValidationError("channel", "notification channel is required")
	}

	if req.Title == "" {
		return sharedDomain.NewValidationError("title", "notification title is required")
	}

	if req.Message == "" {
		return sharedDomain.NewValidationError("message", "notification message is required")
	}

	if req.RecipientID.IsEmpty() {
		return sharedDomain.NewValidationError("recipient_id", "recipient ID is required")
	}

	if req.TenantID.IsEmpty() {
		return sharedDomain.NewValidationError("tenant_id", "tenant ID is required")
	}

	if req.SenderID.IsEmpty() {
		return sharedDomain.NewValidationError("sender_id", "sender ID is required")
	}

	// Channel-specific validations
	switch req.Channel {
	case "email":
		if req.RecipientEmail == "" {
			return sharedDomain.NewValidationError("recipient_email", "recipient email is required for email notifications")
		}
	case "sms":
		if req.RecipientPhone == "" {
			return sharedDomain.NewValidationError("recipient_phone", "recipient phone is required for SMS notifications")
		}
	}

	return nil
}

func (s *NotificationService) isNotificationEnabled(req SendNotificationRequest, prefs *domain.NotificationPreferences) bool {
	// Check channel preferences
	switch req.Channel {
	case "email":
		if !prefs.EmailEnabled {
			return false
		}
	case "sms":
		if !prefs.SMSEnabled {
			return false
		}
	case "in_app":
		if !prefs.InAppEnabled {
			return false
		}
	case "push":
		if !prefs.PushEnabled {
			return false
		}
	}

	// Check type preferences
	switch req.Type {
	case "property_alert":
		return prefs.PropertyAlerts
	case "listing_update":
		return prefs.ListingUpdates
	case "viewing_reminder":
		return prefs.ViewingReminders
	case "payment_reminder":
		return prefs.PaymentReminders
	case "maintenance_request":
		return prefs.MaintenanceRequests
	case "system_alert":
		return prefs.SystemAlerts
	}

	// Default to enabled for unknown types
	return true
}

func (s *NotificationService) deliverNotification(ctx context.Context, notification *domain.Notification) error {
	switch notification.Channel {
	case domain.NotificationChannelEmail:
		return s.deliverEmailNotification(ctx, notification)
	case domain.NotificationChannelSMS:
		return s.deliverSMSNotification(ctx, notification)
	case domain.NotificationChannelPush:
		return s.deliverPushNotification(ctx, notification)
	case domain.NotificationChannelInApp:
		// In-app notifications are just stored in the database
		return notification.MarkAsDelivered("", "Stored for in-app display")
	default:
		return fmt.Errorf("unsupported notification channel: %s", notification.Channel)
	}
}

func (s *NotificationService) deliverEmailNotification(ctx context.Context, notification *domain.Notification) error {
	if s.emailService == nil {
		return fmt.Errorf("email service not configured")
	}

	if notification.RecipientEmail == nil || *notification.RecipientEmail == "" {
		return fmt.Errorf("recipient email not provided")
	}

	req := interfaces.EmailRequest{
		To:      *notification.RecipientEmail,
		Subject: notification.Title,
		Body:    notification.Message,
		IsHTML:  true, // Assume HTML for now
	}

	response, err := s.emailService.SendEmail(ctx, req)
	if err != nil {
		return err
	}

	return notification.MarkAsDelivered(response.MessageID, response.Status)
}

func (s *NotificationService) deliverSMSNotification(ctx context.Context, notification *domain.Notification) error {
	if s.smsService == nil {
		return fmt.Errorf("SMS service not configured")
	}

	if notification.RecipientPhone == nil || *notification.RecipientPhone == "" {
		return fmt.Errorf("recipient phone not provided")
	}

	// Combine title and message for SMS
	message := notification.Title
	if notification.Message != notification.Title {
		message = fmt.Sprintf("%s: %s", notification.Title, notification.Message)
	}

	// Truncate if too long (SMS limit is typically 160 characters)
	if len(message) > 160 {
		message = message[:157] + "..."
	}

	req := interfaces.SMSRequest{
		To:      *notification.RecipientPhone,
		Message: message,
	}

	response, err := s.smsService.SendSMS(ctx, req)
	if err != nil {
		return err
	}

	return notification.MarkAsDelivered(response.MessageID, response.Status)
}

func (s *NotificationService) deliverPushNotification(ctx context.Context, notification *domain.Notification) error {
	if s.pushService == nil {
		return fmt.Errorf("push service not configured")
	}

	// This is a simplified implementation
	// In reality, you would need to get the user's device tokens
	req := interfaces.PushRequest{
		DeviceTokens: []string{}, // Would need to get from device registration
		Title:        notification.Title,
		Body:         notification.Message,
		Data:         notification.Data.CustomData,
	}

	response, err := s.pushService.SendPushNotification(ctx, req)
	if err != nil {
		return err
	}

	return notification.MarkAsDelivered(response.MessageID, response.Status)
}

// Request/Response DTOs

type SendNotificationRequest struct {
	Type           string                 `json:"type"`
	Channel        string                 `json:"channel"`
	Priority       string                 `json:"priority,omitempty"`
	Title          string                 `json:"title"`
	Message        string                 `json:"message"`
	RecipientID    sharedDomain.ID        `json:"recipient_id"`
	RecipientEmail string                 `json:"recipient_email,omitempty"`
	RecipientPhone string                 `json:"recipient_phone,omitempty"`
	TenantID       sharedDomain.ID        `json:"tenant_id"`
	SenderID       sharedDomain.ID        `json:"sender_id"`
	ContextType    string                 `json:"context_type,omitempty"`
	ContextID      sharedDomain.ID        `json:"context_id,omitempty"`
	Data           map[string]interface{} `json:"data,omitempty"`
	TemplateID     string                 `json:"template_id,omitempty"`
	ExpiresAt      *time.Time             `json:"expires_at,omitempty"`
	BatchID        string                 `json:"batch_id,omitempty"`
}

type SendNotificationResponse struct {
	NotificationID sharedDomain.ID `json:"notification_id"`
	Status         string          `json:"status"`
	Message        string          `json:"message"`
	DeliveredAt    *time.Time      `json:"delivered_at,omitempty"`
}

type SendBulkNotificationRequest struct {
	Notifications []SendNotificationRequest `json:"notifications"`
	BatchSize     int                       `json:"batch_size,omitempty"`
}

type SendBulkNotificationResponse struct {
	BatchID      string                     `json:"batch_id"`
	Total        int                        `json:"total"`
	SuccessCount int                        `json:"success_count"`
	FailureCount int                        `json:"failure_count"`
	Results      []SendNotificationResponse `json:"results"`
	Summary      string                     `json:"summary"`
}

type GetNotificationsResponse struct {
	Notifications []*domain.Notification `json:"notifications"`
	Total         int64                  `json:"total"`
	UnreadCount   int64                  `json:"unread_count"`
	Page          int                    `json:"page"`
	PageSize      int                    `json:"page_size"`
}

type ProcessingResult struct {
	Total      int                             `json:"total"`
	Successful int                             `json:"successful"`
	Failed     int                             `json:"failed"`
	Results    []ProcessingNotificationResult  `json:"results"`
}

type ProcessingNotificationResult struct {
	NotificationID sharedDomain.ID `json:"notification_id"`
	Success        bool            `json:"success"`
	Error          string          `json:"error,omitempty"`
	Message        string          `json:"message,omitempty"`
}