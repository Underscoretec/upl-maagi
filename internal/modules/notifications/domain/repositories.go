package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// NotificationRepository defines the interface for notification data access
type NotificationRepository interface {
	// Create creates a new notification
	Create(ctx context.Context, notification *Notification) error

	// GetByID retrieves a notification by its ID
	GetByID(ctx context.Context, id domain.ID) (*Notification, error)

	// Update updates a notification
	Update(ctx context.Context, notification *Notification) error

	// Delete deletes a notification
	Delete(ctx context.Context, id domain.ID) error

	// Query operations
	GetByRecipient(ctx context.Context, recipientID, tenantID domain.ID, limit, offset int) ([]*Notification, int64, error)
	GetUnreadByRecipient(ctx context.Context, recipientID, tenantID domain.ID, limit, offset int) ([]*Notification, int64, error)
	GetByTenant(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*Notification, int64, error)
	GetByStatus(ctx context.Context, status NotificationStatus, tenantID domain.ID, limit, offset int) ([]*Notification, int64, error)
	GetByChannel(ctx context.Context, channel NotificationChannel, tenantID domain.ID, limit, offset int) ([]*Notification, int64, error)
	GetByType(ctx context.Context, notificationType NotificationType, tenantID domain.ID, limit, offset int) ([]*Notification, int64, error)
	GetByContext(ctx context.Context, contextType string, contextID, tenantID domain.ID) ([]*Notification, error)
	GetByBatch(ctx context.Context, batchID string, tenantID domain.ID) ([]*Notification, error)

	// Delivery operations
	GetPendingNotifications(ctx context.Context, channel NotificationChannel, limit int) ([]*Notification, error)
	GetRetryableNotifications(ctx context.Context, channel NotificationChannel, limit int) ([]*Notification, error)
	GetExpiredNotifications(ctx context.Context) ([]*Notification, error)

	// Statistics
	GetNotificationStats(ctx context.Context, tenantID domain.ID, from, to time.Time) (*NotificationStats, error)
	GetUnreadCount(ctx context.Context, recipientID, tenantID domain.ID) (int64, error)
	GetDeliveryStats(ctx context.Context, channel NotificationChannel, tenantID domain.ID, from, to time.Time) (*ChannelStats, error)

	// Bulk operations
	BulkCreate(ctx context.Context, notifications []*Notification) error
	BulkUpdateStatus(ctx context.Context, ids []domain.ID, status NotificationStatus) error
	BulkMarkAsRead(ctx context.Context, recipientID, tenantID domain.ID, ids []domain.ID) error

	// Cleanup operations
	DeleteOldNotifications(ctx context.Context, olderThan time.Time, limit int) (int64, error)
	DeleteByRecipient(ctx context.Context, recipientID, tenantID domain.ID) error
}

// NotificationStats represents notification statistics
type NotificationStats struct {
	TenantID           domain.ID                      `json:"tenant_id"`
	Period             string                         `json:"period"`
	TotalSent          int64                          `json:"total_sent"`
	TotalDelivered     int64                          `json:"total_delivered"`
	TotalRead          int64                          `json:"total_read"`
	TotalFailed        int64                          `json:"total_failed"`
	DeliveryRate       float64                        `json:"delivery_rate"`
	ReadRate           float64                        `json:"read_rate"`
	FailureRate        float64                        `json:"failure_rate"`
	ByType             map[NotificationType]int64     `json:"by_type"`
	ByChannel          map[NotificationChannel]int64  `json:"by_channel"`
	ByStatus           map[NotificationStatus]int64   `json:"by_status"`
	ByPriority         map[NotificationPriority]int64 `json:"by_priority"`
	TopRecipients      []RecipientStats               `json:"top_recipients"`
	HourlyDistribution []HourlyStats                  `json:"hourly_distribution"`
}

// ChannelStats represents statistics for a specific notification channel
type ChannelStats struct {
	Channel         NotificationChannel `json:"channel"`
	TotalSent       int64               `json:"total_sent"`
	TotalDelivered  int64               `json:"total_delivered"`
	TotalFailed     int64               `json:"total_failed"`
	DeliveryRate    float64             `json:"delivery_rate"`
	FailureRate     float64             `json:"failure_rate"`
	AvgDeliveryTime time.Duration       `json:"avg_delivery_time"`
	CommonErrors    []ErrorStats        `json:"common_errors"`
}

// RecipientStats represents statistics for a recipient
type RecipientStats struct {
	RecipientID   domain.ID `json:"recipient_id"`
	TotalReceived int64     `json:"total_received"`
	TotalRead     int64     `json:"total_read"`
	ReadRate      float64   `json:"read_rate"`
	LastActivity  time.Time `json:"last_activity"`
}

// ErrorStats represents error statistics
type ErrorStats struct {
	Error    string    `json:"error"`
	Count    int64     `json:"count"`
	LastSeen time.Time `json:"last_seen"`
}

// HourlyStats represents hourly notification statistics
type HourlyStats struct {
	Hour      int   `json:"hour"`
	Count     int64 `json:"count"`
	Delivered int64 `json:"delivered"`
	Failed    int64 `json:"failed"`
}

// NotificationPreferences represents user notification preferences
type NotificationPreferences struct {
	domain.AggregateRoot

	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`

	// Channel preferences
	EmailEnabled bool `json:"email_enabled"`
	SMSEnabled   bool `json:"sms_enabled"`
	InAppEnabled bool `json:"in_app_enabled"`
	PushEnabled  bool `json:"push_enabled"`

	// Type preferences
	PropertyAlerts      bool `json:"property_alerts"`
	ListingUpdates      bool `json:"listing_updates"`
	ViewingReminders    bool `json:"viewing_reminders"`
	PaymentReminders    bool `json:"payment_reminders"`
	MaintenanceRequests bool `json:"maintenance_requests"`
	SystemAlerts        bool `json:"system_alerts"`

	// Frequency preferences
	ImmediateDelivery bool `json:"immediate_delivery"`
	DailyDigest       bool `json:"daily_digest"`
	WeeklyDigest      bool `json:"weekly_digest"`

	// Time preferences
	QuietHoursEnabled bool    `json:"quiet_hours_enabled"`
	QuietHoursStart   *string `json:"quiet_hours_start,omitempty"` // HH:MM format
	QuietHoursEnd     *string `json:"quiet_hours_end,omitempty"`   // HH:MM format
	Timezone          string  `json:"timezone"`
}

// TableName tells GORM to use the notifications schema
func (NotificationPreferences) TableName() string {
	return "notifications.notification_preferences"
}

// NotificationPreferencesRepository defines the interface for notification preferences data access
type NotificationPreferencesRepository interface {
	// Create creates new notification preferences
	Create(ctx context.Context, prefs *NotificationPreferences) error

	// GetByUser retrieves preferences by user and tenant
	GetByUser(ctx context.Context, userID, tenantID domain.ID) (*NotificationPreferences, error)

	// Update updates notification preferences
	Update(ctx context.Context, prefs *NotificationPreferences) error

	// Delete deletes notification preferences
	Delete(ctx context.Context, userID, tenantID domain.ID) error

	// GetDefault returns default notification preferences
	GetDefault() *NotificationPreferences

	// GetOrCreateDefault gets preferences for a user, or creates default ones if not found
	GetOrCreateDefault(ctx context.Context, userID, tenantID domain.ID) (*NotificationPreferences, error)

	// UpdateChannelPreferences updates only channel preferences
	UpdateChannelPreferences(ctx context.Context, userID, tenantID domain.ID, channelPrefs map[string]bool) error

	// UpdateTypePreferences updates only notification type preferences
	UpdateTypePreferences(ctx context.Context, userID, tenantID domain.ID, typePrefs map[string]bool) error
}
