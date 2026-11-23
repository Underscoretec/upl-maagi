package dto

import (
	"time"

	"maagi/internal/modules/notifications/application/services"
	"maagi/internal/modules/notifications/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// SendNotificationRequest represents a request to send a notification
type SendNotificationRequest struct {
	Type           string                 `json:"type" binding:"required"`
	Channel        string                 `json:"channel" binding:"required"`
	Priority       string                 `json:"priority,omitempty"`
	Title          string                 `json:"title" binding:"required"`
	Message        string                 `json:"message" binding:"required"`
	RecipientID    sharedDomain.ID        `json:"recipient_id" binding:"required"`
	RecipientEmail string                 `json:"recipient_email,omitempty"`
	RecipientPhone string                 `json:"recipient_phone,omitempty"`
	ContextType    string                 `json:"context_type,omitempty"`
	ContextID      sharedDomain.ID        `json:"context_id,omitempty"`
	Data           map[string]interface{} `json:"data,omitempty"`
	TemplateID     string                 `json:"template_id,omitempty"`
	ExpiresAt      *time.Time             `json:"expires_at,omitempty"`
}

// SendBulkNotificationRequest represents a request to send multiple notifications
type SendBulkNotificationRequest struct {
	Notifications []SendNotificationRequest `json:"notifications" binding:"required"`
	BatchSize     int                       `json:"batch_size,omitempty"`
}

// BulkMarkAsReadRequest represents a request to mark multiple notifications as read
type BulkMarkAsReadRequest struct {
	NotificationIDs []string `json:"notification_ids" binding:"required"`
}

// SendNotificationResponse represents the response from sending a notification
type SendNotificationResponse struct {
	NotificationID string     `json:"notification_id"`
	Status         string     `json:"status"`
	Message        string     `json:"message"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
}

// SendBulkNotificationResponse represents the response from sending bulk notifications
type SendBulkNotificationResponse struct {
	BatchID      string                     `json:"batch_id"`
	Total        int                        `json:"total"`
	SuccessCount int                        `json:"success_count"`
	FailureCount int                        `json:"failure_count"`
	Results      []SendNotificationResponse `json:"results"`
	Summary      string                     `json:"summary"`
}

// NotificationResponse represents a notification in API responses
type NotificationResponse struct {
	ID             string                 `json:"id"`
	Type           string                 `json:"type"`
	Priority       string                 `json:"priority"`
	Channel        string                 `json:"channel"`
	Status         string                 `json:"status"`
	Title          string                 `json:"title"`
	Message        string                 `json:"message"`
	Data           map[string]interface{} `json:"data,omitempty"`
	RecipientID    string                 `json:"recipient_id"`
	RecipientEmail *string                `json:"recipient_email,omitempty"`
	RecipientPhone *string                `json:"recipient_phone,omitempty"`
	ContextType    *string                `json:"context_type,omitempty"`
	ContextID      *string                `json:"context_id,omitempty"`
	DeliveredAt    *time.Time             `json:"delivered_at,omitempty"`
	ReadAt         *time.Time             `json:"read_at,omitempty"`
	ExpiresAt      *time.Time             `json:"expires_at,omitempty"`
	Attempts       int                    `json:"attempts"`
	MaxAttempts    int                    `json:"max_attempts"`
	LastError      *string                `json:"last_error,omitempty"`
	BatchID        *string                `json:"batch_id,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// GetNotificationsResponse represents the response from getting notifications
type GetNotificationsResponse struct {
	Notifications []NotificationResponse `json:"notifications"`
	Total         int64                  `json:"total"`
	UnreadCount   int64                  `json:"unread_count"`
	Page          int                    `json:"page"`
	PageSize      int                    `json:"page_size"`
}

// NotificationStatsResponse represents notification statistics
type NotificationStatsResponse struct {
	TenantID         string                                `json:"tenant_id"`
	Period           string                                `json:"period"`
	TotalSent        int64                                 `json:"total_sent"`
	TotalDelivered   int64                                 `json:"total_delivered"`
	TotalRead        int64                                 `json:"total_read"`
	TotalFailed      int64                                 `json:"total_failed"`
	DeliveryRate     float64                               `json:"delivery_rate"`
	ReadRate         float64                               `json:"read_rate"`
	FailureRate      float64                               `json:"failure_rate"`
	ByType           map[string]int64                      `json:"by_type"`
	ByChannel        map[string]int64                      `json:"by_channel"`
	ByStatus         map[string]int64                      `json:"by_status"`
	ByPriority       map[string]int64                      `json:"by_priority"`
	TopRecipients    []RecipientStatsResponse              `json:"top_recipients"`
	HourlyDistribution []HourlyStatsResponse               `json:"hourly_distribution"`
}

// RecipientStatsResponse represents statistics for a recipient
type RecipientStatsResponse struct {
	RecipientID   string    `json:"recipient_id"`
	TotalReceived int64     `json:"total_received"`
	TotalRead     int64     `json:"total_read"`
	ReadRate      float64   `json:"read_rate"`
	LastActivity  time.Time `json:"last_activity"`
}

// HourlyStatsResponse represents hourly notification statistics
type HourlyStatsResponse struct {
	Hour      int   `json:"hour"`
	Count     int64 `json:"count"`
	Delivered int64 `json:"delivered"`
	Failed    int64 `json:"failed"`
}

// Conversion functions

// FromSendNotificationResponse converts service response to DTO
func FromSendNotificationResponse(response *services.SendNotificationResponse) SendNotificationResponse {
	return SendNotificationResponse{
		NotificationID: response.NotificationID.String(),
		Status:         response.Status,
		Message:        response.Message,
		DeliveredAt:    response.DeliveredAt,
	}
}

// FromSendBulkNotificationResponse converts service response to DTO
func FromSendBulkNotificationResponse(response *services.SendBulkNotificationResponse) SendBulkNotificationResponse {
	results := make([]SendNotificationResponse, 0, len(response.Results))
	for _, result := range response.Results {
		results = append(results, FromSendNotificationResponse(&result))
	}

	return SendBulkNotificationResponse{
		BatchID:      response.BatchID,
		Total:        response.Total,
		SuccessCount: response.SuccessCount,
		FailureCount: response.FailureCount,
		Results:      results,
		Summary:      response.Summary,
	}
}

// FromNotification converts domain notification to DTO
func FromNotification(notification *domain.Notification) NotificationResponse {
	response := NotificationResponse{
		ID:             notification.ID.String(),
		Type:           string(notification.Type),
		Priority:       string(notification.Priority),
		Channel:        string(notification.Channel),
		Status:         string(notification.Status),
		Title:          notification.Title,
		Message:        notification.Message,
		Data:           notification.Data.CustomData,
		RecipientID:    notification.RecipientID.String(),
		RecipientEmail: notification.RecipientEmail,
		RecipientPhone: notification.RecipientPhone,
		DeliveredAt:    notification.DeliveredAt,
		ReadAt:         notification.ReadAt,
		ExpiresAt:      notification.ExpiresAt,
		Attempts:       notification.Attempts,
		MaxAttempts:    notification.MaxAttempts,
		LastError:      notification.LastError,
		BatchID:        notification.BatchID,
		CreatedAt:      notification.CreatedAt,
		UpdatedAt:      notification.UpdatedAt,
	}

	if notification.ContextType != nil {
		contextType := *notification.ContextType
		response.ContextType = &contextType
	}

	if notification.ContextID != nil {
		contextID := notification.ContextID.String()
		response.ContextID = &contextID
	}

	return response
}

// FromGetNotificationsResponse converts service response to DTO
func FromGetNotificationsResponse(response *services.GetNotificationsResponse) GetNotificationsResponse {
	notifications := make([]NotificationResponse, 0, len(response.Notifications))
	for _, notification := range response.Notifications {
		notifications = append(notifications, FromNotification(notification))
	}

	return GetNotificationsResponse{
		Notifications: notifications,
		Total:         response.Total,
		UnreadCount:   response.UnreadCount,
		Page:          response.Page,
		PageSize:      response.PageSize,
	}
}

// FromNotificationStats converts domain stats to DTO
func FromNotificationStats(stats *domain.NotificationStats) NotificationStatsResponse {
	// Convert type stats
	byType := make(map[string]int64)
	for k, v := range stats.ByType {
		byType[string(k)] = v
	}

	// Convert channel stats
	byChannel := make(map[string]int64)
	for k, v := range stats.ByChannel {
		byChannel[string(k)] = v
	}

	// Convert status stats
	byStatus := make(map[string]int64)
	for k, v := range stats.ByStatus {
		byStatus[string(k)] = v
	}

	// Convert priority stats
	byPriority := make(map[string]int64)
	for k, v := range stats.ByPriority {
		byPriority[string(k)] = v
	}

	// Convert recipient stats
	topRecipients := make([]RecipientStatsResponse, 0, len(stats.TopRecipients))
	for _, recipient := range stats.TopRecipients {
		topRecipients = append(topRecipients, RecipientStatsResponse{
			RecipientID:   recipient.RecipientID.String(),
			TotalReceived: recipient.TotalReceived,
			TotalRead:     recipient.TotalRead,
			ReadRate:      recipient.ReadRate,
			LastActivity:  recipient.LastActivity,
		})
	}

	// Convert hourly stats
	hourlyDistribution := make([]HourlyStatsResponse, 0, len(stats.HourlyDistribution))
	for _, hourly := range stats.HourlyDistribution {
		hourlyDistribution = append(hourlyDistribution, HourlyStatsResponse{
			Hour:      hourly.Hour,
			Count:     hourly.Count,
			Delivered: hourly.Delivered,
			Failed:    hourly.Failed,
		})
	}

	return NotificationStatsResponse{
		TenantID:           stats.TenantID.String(),
		Period:             stats.Period,
		TotalSent:          stats.TotalSent,
		TotalDelivered:     stats.TotalDelivered,
		TotalRead:          stats.TotalRead,
		TotalFailed:        stats.TotalFailed,
		DeliveryRate:       stats.DeliveryRate,
		ReadRate:           stats.ReadRate,
		FailureRate:        stats.FailureRate,
		ByType:             byType,
		ByChannel:          byChannel,
		ByStatus:           byStatus,
		ByPriority:         byPriority,
		TopRecipients:      topRecipients,
		HourlyDistribution: hourlyDistribution,
	}
}