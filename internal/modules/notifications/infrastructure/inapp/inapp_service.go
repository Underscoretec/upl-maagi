package inapp

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/notifications/application/interfaces"
	notificationDomain "maagi/internal/modules/notifications/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// InAppNotificationService handles in-app notification operations
type InAppNotificationService struct {
	notificationRepo notificationDomain.NotificationRepository
	logger           sharedDomain.Logger
}

// NewInAppNotificationService creates a new in-app notification service
func NewInAppNotificationService(
	notificationRepo notificationDomain.NotificationRepository,
	logger sharedDomain.Logger,
) *InAppNotificationService {
	return &InAppNotificationService{
		notificationRepo: notificationRepo,
		logger:           logger,
	}
}

// NewInAppService creates a simple in-app service for basic functionality
func NewInAppService(logger sharedDomain.Logger) *InAppNotificationService {
	return &InAppNotificationService{
		logger: logger,
	}
}

// InAppNotificationRequest represents a request to create an in-app notification
type InAppNotificationRequest struct {
	Title       string                 `json:"title"`
	Message     string                 `json:"message"`
	Type        notificationDomain.NotificationType `json:"type"`
	Priority    notificationDomain.NotificationPriority `json:"priority,omitempty"`
	RecipientID sharedDomain.ID              `json:"recipient_id"`
	TenantID    sharedDomain.ID              `json:"tenant_id"`
	SenderID    sharedDomain.ID              `json:"sender_id"`
	ContextType string                 `json:"context_type,omitempty"`
	ContextID   sharedDomain.ID              `json:"context_id,omitempty"`
	Data        map[string]interface{} `json:"data,omitempty"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty"`
	ActionURL   string                 `json:"action_url,omitempty"`
	ActionText  string                 `json:"action_text,omitempty"`
	ImageURL    string                 `json:"image_url,omitempty"`
	Category    string                 `json:"category,omitempty"`
}

// InAppNotificationResponse represents the response from creating an in-app notification
type InAppNotificationResponse struct {
	NotificationID sharedDomain.ID  `json:"notification_id"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
}

// GetInAppNotificationsRequest represents a request to get in-app notifications
type GetInAppNotificationsRequest struct {
	UserID     sharedDomain.ID `json:"user_id"`
	TenantID   sharedDomain.ID `json:"tenant_id"`
	UnreadOnly bool      `json:"unread_only"`
	Category   string    `json:"category,omitempty"`
	Type       string    `json:"type,omitempty"`
	Limit      int       `json:"limit,omitempty"`
	Offset     int       `json:"offset,omitempty"`
	SortBy     string    `json:"sort_by,omitempty"`     // created_at, priority, type
	SortOrder  string    `json:"sort_order,omitempty"`  // asc, desc
}

// GetInAppNotificationsResponse represents the response from getting in-app notifications
type GetInAppNotificationsResponse struct {
	Notifications []*InAppNotificationItem `json:"notifications"`
	Total         int64                    `json:"total"`
	UnreadCount   int64                    `json:"unread_count"`
	Page          int                      `json:"page"`
	PageSize      int                      `json:"page_size"`
	HasMore       bool                     `json:"has_more"`
}

// InAppNotificationItem represents an in-app notification item for display
type InAppNotificationItem struct {
	ID          sharedDomain.ID               `json:"id"`
	Title       string                  `json:"title"`
	Message     string                  `json:"message"`
	Type        notificationDomain.NotificationType `json:"type"`
	Priority    notificationDomain.NotificationPriority `json:"priority"`
	Status      notificationDomain.NotificationStatus `json:"status"`
	IsRead      bool                    `json:"is_read"`
	CreatedAt   time.Time               `json:"created_at"`
	ReadAt      *time.Time              `json:"read_at,omitempty"`
	ExpiresAt   *time.Time              `json:"expires_at,omitempty"`
	ActionURL   string                  `json:"action_url,omitempty"`
	ActionText  string                  `json:"action_text,omitempty"`
	ImageURL    string                  `json:"image_url,omitempty"`
	Category    string                  `json:"category,omitempty"`
	ContextType string                  `json:"context_type,omitempty"`
	ContextID   *sharedDomain.ID              `json:"context_id,omitempty"`
	Data        map[string]interface{}  `json:"data,omitempty"`
	Age         string                  `json:"age"` // Human readable age like "2 minutes ago"
}

// CreateInAppNotification creates a new in-app notification
func (s *InAppNotificationService) CreateInAppNotification(ctx context.Context, req InAppNotificationRequest) (*InAppNotificationResponse, error) {
	// Validate request
	if err := s.validateInAppNotificationRequest(req); err != nil {
		return nil, err
	}

	// Create notification entity
	notification, err := notificationDomain.NewNotification(
		req.Type,
		notificationDomain.NotificationChannelInApp,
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
		if err := notification.SetPriority(req.Priority); err != nil {
			if s.logger != nil {
				s.logger.Warn("Invalid priority specified", sharedDomain.Field{Key: "priority", Value: string(req.Priority)})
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

	// Set in-app specific data
	data := notificationDomain.NotificationData{
		CustomData: req.Data,
	}

	if req.ActionURL != "" {
		if data.CustomData == nil {
			data.CustomData = make(map[string]interface{})
		}
		data.CustomData["action_url"] = req.ActionURL
		data.CustomData["action_text"] = req.ActionText
	}

	if req.ImageURL != "" {
		if data.CustomData == nil {
			data.CustomData = make(map[string]interface{})
		}
		data.CustomData["image_url"] = req.ImageURL
	}

	if req.Category != "" {
		if data.CustomData == nil {
			data.CustomData = make(map[string]interface{})
		}
		data.CustomData["category"] = req.Category
	}

	if err := notification.SetData(data); err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to set notification data", sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	}

	// For in-app notifications, mark as delivered immediately since they're stored in the database
	if err := notification.MarkAsDelivered("", "Stored for in-app display"); err != nil {
		return nil, fmt.Errorf("failed to mark notification as delivered: %w", err)
	}

	// Save notification to database
	if err := s.notificationRepo.Create(ctx, notification); err != nil {
		return nil, fmt.Errorf("failed to save notification: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("In-app notification created",
			sharedDomain.Field{Key: "notification_id", Value: notification.ID.String()},
			sharedDomain.Field{Key: "recipient_id", Value: req.RecipientID.String()},
			sharedDomain.Field{Key: "type", Value: string(req.Type)})
	}

	return &InAppNotificationResponse{
		NotificationID: notification.ID,
		Status:         string(notification.Status),
		CreatedAt:      notification.CreatedAt,
		ExpiresAt:      notification.ExpiresAt,
	}, nil
}

// GetInAppNotifications retrieves in-app notifications for a user
func (s *InAppNotificationService) GetInAppNotifications(ctx context.Context, req GetInAppNotificationsRequest) (*GetInAppNotificationsResponse, error) {
	// Validate request
	if err := s.validateGetInAppNotificationsRequest(req); err != nil {
		return nil, err
	}

	// Set defaults
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	offset := req.Offset
	if offset < 0 {
		offset = 0
	}

	// Get notifications
	var notifications []*notificationDomain.Notification
	var total int64
	var err error

	if req.UnreadOnly {
		notifications, total, err = s.notificationRepo.GetUnreadByRecipient(ctx, req.UserID, req.TenantID, limit, offset)
	} else {
		notifications, total, err = s.notificationRepo.GetByRecipient(ctx, req.UserID, req.TenantID, limit, offset)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get notifications: %w", err)
	}

	// Get unread count
	unreadCount, err := s.notificationRepo.GetUnreadCount(ctx, req.UserID, req.TenantID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to get unread count", sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		unreadCount = 0
	}

	// Filter by in-app channel only and convert to display items
	inAppItems := make([]*InAppNotificationItem, 0)
	for _, notification := range notifications {
		if notification.Channel != notificationDomain.NotificationChannelInApp {
			continue
		}

		// Apply additional filters
		if req.Category != "" {
			if notification.Data.CustomData["category"] != req.Category {
				continue
			}
		}

		if req.Type != "" {
			if string(notification.Type) != req.Type {
				continue
			}
		}

		item := s.convertToInAppItem(notification)
		inAppItems = append(inAppItems, item)
	}

	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}

	hasMore := total > int64(offset+limit)

	response := &GetInAppNotificationsResponse{
		Notifications: inAppItems,
		Total:         int64(len(inAppItems)), // Adjusted for filtered results
		UnreadCount:   unreadCount,
		Page:          page,
		PageSize:      limit,
		HasMore:       hasMore,
	}

	if s.logger != nil {
		s.logger.Info("Retrieved in-app notifications",
			sharedDomain.Field{Key: "user_id", Value: req.UserID.String()},
			sharedDomain.Field{Key: "count", Value: len(inAppItems)},
			sharedDomain.Field{Key: "unread_only", Value: req.UnreadOnly})
	}

	return response, nil
}

// MarkAsRead marks an in-app notification as read
func (s *InAppNotificationService) MarkAsRead(ctx context.Context, notificationID, userID, tenantID sharedDomain.ID) error {
	notification, err := s.notificationRepo.GetByID(ctx, notificationID)
	if err != nil {
		return fmt.Errorf("notification not found: %w", err)
	}

	// Check access permissions
	if notification.TenantID != tenantID {
		return fmt.Errorf("notification not found")
	}

	if notification.RecipientID != userID {
		return fmt.Errorf("notification not found")
	}

	// Check if it's an in-app notification
	if notification.Channel != notificationDomain.NotificationChannelInApp {
		return fmt.Errorf("notification is not an in-app notification")
	}

	if err := notification.MarkAsRead(); err != nil {
		return err
	}

	if err := s.notificationRepo.Update(ctx, notification); err != nil {
		return fmt.Errorf("failed to update notification: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("In-app notification marked as read",
			sharedDomain.Field{Key: "notification_id", Value: notificationID.String()},
			sharedDomain.Field{Key: "user_id", Value: userID.String()})
	}

	return nil
}

// MarkAllAsRead marks all in-app notifications as read for a user
func (s *InAppNotificationService) MarkAllAsRead(ctx context.Context, userID, tenantID sharedDomain.ID, category string) (*interfaces.BulkOperationResult, error) {
	// Get unread in-app notifications
	notifications, _, err := s.notificationRepo.GetUnreadByRecipient(ctx, userID, tenantID, 1000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get unread notifications: %w", err)
	}

	result := &interfaces.BulkOperationResult{
		Total:      0,
		Successful: 0,
		Failed:     0,
		Results:    make([]interfaces.BulkItemResult, 0),
	}

	for _, notification := range notifications {
		// Only process in-app notifications
		if notification.Channel != notificationDomain.NotificationChannelInApp {
			continue
		}

		// Apply category filter if provided
		if category != "" && notification.Data.CustomData["category"] != category {
			continue
		}

		result.Total++
		itemResult := interfaces.BulkItemResult{
			ItemID: notification.ID.String(),
		}

		if err := notification.MarkAsRead(); err != nil {
			itemResult.Success = false
			itemResult.Error = err.Error()
			result.Failed++
		} else {
			if err := s.notificationRepo.Update(ctx, notification); err != nil {
				itemResult.Success = false
				itemResult.Error = err.Error()
				result.Failed++
			} else {
				itemResult.Success = true
				result.Successful++
			}
		}

		result.Results = append(result.Results, itemResult)
	}

	if s.logger != nil {
		s.logger.Info("Bulk mark as read completed",
			sharedDomain.Field{Key: "user_id", Value: userID.String()},
			sharedDomain.Field{Key: "category", Value: category},
			sharedDomain.Field{Key: "total", Value: result.Total},
			sharedDomain.Field{Key: "successful", Value: result.Successful})
	}

	return result, nil
}

// DeleteNotification deletes an in-app notification
func (s *InAppNotificationService) DeleteNotification(ctx context.Context, notificationID, userID, tenantID sharedDomain.ID) error {
	notification, err := s.notificationRepo.GetByID(ctx, notificationID)
	if err != nil {
		return fmt.Errorf("notification not found: %w", err)
	}

	// Check access permissions
	if notification.TenantID != tenantID || notification.RecipientID != userID {
		return fmt.Errorf("notification not found")
	}

	// Check if it's an in-app notification
	if notification.Channel != notificationDomain.NotificationChannelInApp {
		return fmt.Errorf("notification is not an in-app notification")
	}

	if err := s.notificationRepo.Delete(ctx, notificationID); err != nil {
		return fmt.Errorf("failed to delete notification: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("In-app notification deleted",
			sharedDomain.Field{Key: "notification_id", Value: notificationID.String()},
			sharedDomain.Field{Key: "user_id", Value: userID.String()})
	}

	return nil
}

// GetNotificationStats gets notification statistics for in-app notifications
func (s *InAppNotificationService) GetNotificationStats(ctx context.Context, userID, tenantID sharedDomain.ID) (*interfaces.InAppNotificationStats, error) {
	unreadCount, err := s.notificationRepo.GetUnreadCount(ctx, userID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get unread count: %w", err)
	}

	// Get notifications by category (simplified implementation)
	stats := &interfaces.InAppNotificationStats{
		UnreadCount:      unreadCount,
		TotalCount:       unreadCount, // Simplified - would need separate query for total
		Categories:       make(map[string]int64),
		Types:            make(map[string]int64),
		LastNotification: nil,
	}

	// Get recent notifications to populate categories and types
	notifications, _, err := s.notificationRepo.GetByRecipient(ctx, userID, tenantID, 100, 0)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to get notifications for stats", sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return stats, nil
	}

	var lastNotificationTime *time.Time
	for _, notification := range notifications {
		if notification.Channel != notificationDomain.NotificationChannelInApp {
			continue
		}

		// Count by type
		stats.Types[string(notification.Type)]++

		// Count by category
		if category, ok := notification.Data.CustomData["category"].(string); ok {
			stats.Categories[category]++
		}

		// Track last notification
		if lastNotificationTime == nil || notification.CreatedAt.After(*lastNotificationTime) {
			lastNotificationTime = &notification.CreatedAt
		}
	}

	stats.LastNotification = lastNotificationTime
	stats.TotalCount = int64(len(notifications))

	return stats, nil
}

// Helper methods

func (s *InAppNotificationService) validateInAppNotificationRequest(req InAppNotificationRequest) error {
	if req.Title == "" {
		return sharedDomain.NewValidationError("title", "title is required")
	}

	if req.Message == "" {
		return sharedDomain.NewValidationError("message", "message is required")
	}

	if req.Type == "" {
		return sharedDomain.NewValidationError("type", "notification type is required")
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

	// Validate expiration time
	if req.ExpiresAt != nil && req.ExpiresAt.Before(time.Now()) {
		return sharedDomain.NewValidationError("expires_at", "expiration time cannot be in the past")
	}

	return nil
}

func (s *InAppNotificationService) validateGetInAppNotificationsRequest(req GetInAppNotificationsRequest) error {
	if req.UserID.IsEmpty() {
		return sharedDomain.NewValidationError("user_id", "user ID is required")
	}

	if req.TenantID.IsEmpty() {
		return sharedDomain.NewValidationError("tenant_id", "tenant ID is required")
	}

	if req.Limit < 0 || req.Limit > 100 {
		return sharedDomain.NewValidationError("limit", "limit must be between 0 and 100")
	}

	if req.Offset < 0 {
		return sharedDomain.NewValidationError("offset", "offset cannot be negative")
	}

	return nil
}

func (s *InAppNotificationService) convertToInAppItem(notification *notificationDomain.Notification) *InAppNotificationItem {
	item := &InAppNotificationItem{
		ID:        notification.ID,
		Title:     notification.Title,
		Message:   notification.Message,
		Type:      notification.Type,
		Priority:  notification.Priority,
		Status:    notification.Status,
		IsRead:    notification.IsRead(),
		CreatedAt: notification.CreatedAt,
		ReadAt:    notification.ReadAt,
		ExpiresAt: notification.ExpiresAt,
		Data:      notification.Data.CustomData,
		Age:       s.calculateAge(notification.CreatedAt),
	}

	// Extract in-app specific data
	if notification.Data.CustomData != nil {
		if actionURL, ok := notification.Data.CustomData["action_url"].(string); ok {
			item.ActionURL = actionURL
		}
		if actionText, ok := notification.Data.CustomData["action_text"].(string); ok {
			item.ActionText = actionText
		}
		if imageURL, ok := notification.Data.CustomData["image_url"].(string); ok {
			item.ImageURL = imageURL
		}
		if category, ok := notification.Data.CustomData["category"].(string); ok {
			item.Category = category
		}
	}

	// Set context information
	if notification.ContextType != nil {
		item.ContextType = *notification.ContextType
	}
	if notification.ContextID != nil {
		item.ContextID = notification.ContextID
	}

	return item
}

func (s *InAppNotificationService) calculateAge(createdAt time.Time) string {
	duration := time.Since(createdAt)

	if duration < time.Minute {
		return "Just now"
	} else if duration < time.Hour {
		minutes := int(duration.Minutes())
		if minutes == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", minutes)
	} else if duration < 24*time.Hour {
		hours := int(duration.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	} else if duration < 7*24*time.Hour {
		days := int(duration.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	} else if duration < 30*24*time.Hour {
		weeks := int(duration.Hours() / (24 * 7))
		if weeks == 1 {
			return "1 week ago"
		}
		return fmt.Sprintf("%d weeks ago", weeks)
	} else {
		months := int(duration.Hours() / (24 * 30))
		if months == 1 {
			return "1 month ago"
		}
		return fmt.Sprintf("%d months ago", months)
	}
}