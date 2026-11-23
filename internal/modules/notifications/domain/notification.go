package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// Notification represents a system notification
type Notification struct {
	domain.AggregateRoot

	// Basic Information
	Type     NotificationType     `json:"type"`
	Priority NotificationPriority `json:"priority"`
	Channel  NotificationChannel  `json:"channel"`
	Status   NotificationStatus   `json:"status"`

	// Content
	Title   string           `json:"title"`
	Message string           `json:"message"`
	Data    NotificationData `json:"data,omitempty"`

	// Recipients
	RecipientID    domain.ID `json:"recipient_id"`
	RecipientEmail *string   `json:"recipient_email,omitempty"`
	RecipientPhone *string   `json:"recipient_phone,omitempty"`

	// Context
	TenantID    domain.ID  `json:"tenant_id"`
	ContextType *string    `json:"context_type,omitempty"` // property, user, listing, etc.
	ContextID   *domain.ID `json:"context_id,omitempty"`

	// Delivery Information
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`

	// Retry Information
	Attempts    int        `json:"attempts"`
	MaxAttempts int        `json:"max_attempts"`
	NextRetryAt *time.Time `json:"next_retry_at,omitempty"`
	LastError   *string    `json:"last_error,omitempty"`

	// External References
	ExternalID       *string `json:"external_id,omitempty"` // Provider-specific ID
	ProviderResponse *string `json:"provider_response,omitempty"`

	// Metadata
	CreatedBy domain.ID `json:"created_by"`
	BatchID   *string   `json:"batch_id,omitempty"` // For bulk notifications
}

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeInfo                NotificationType = "info"
	NotificationTypeSuccess             NotificationType = "success"
	NotificationTypeWarning             NotificationType = "warning"
	NotificationTypeError               NotificationType = "error"
	NotificationTypePropertyAlert       NotificationType = "property_alert"
	NotificationTypeListingUpdate       NotificationType = "listing_update"
	NotificationTypeViewingReminder     NotificationType = "viewing_reminder"
	NotificationTypePaymentReminder     NotificationType = "payment_reminder"
	NotificationTypeMaintenanceRequest  NotificationType = "maintenance_request"
	NotificationTypeWelcome             NotificationType = "welcome"
	NotificationTypePasswordReset       NotificationType = "password_reset"
	NotificationTypeAccountVerification NotificationType = "account_verification"
	NotificationTypeSystemAlert         NotificationType = "system_alert"
)

// NotificationPriority represents the priority level
type NotificationPriority string

const (
	NotificationPriorityLow    NotificationPriority = "low"
	NotificationPriorityMedium NotificationPriority = "medium"
	NotificationPriorityHigh   NotificationPriority = "high"
	NotificationPriorityUrgent NotificationPriority = "urgent"
)

// NotificationChannel represents the delivery channel
type NotificationChannel string

const (
	NotificationChannelEmail   NotificationChannel = "email"
	NotificationChannelSMS     NotificationChannel = "sms"
	NotificationChannelInApp   NotificationChannel = "in_app"
	NotificationChannelPush    NotificationChannel = "push"
	NotificationChannelWebhook NotificationChannel = "webhook"
)

// NotificationStatus represents the delivery status
type NotificationStatus string

const (
	NotificationStatusPending   NotificationStatus = "pending"
	NotificationStatusDelivered NotificationStatus = "delivered"
	NotificationStatusRead      NotificationStatus = "read"
	NotificationStatusFailed    NotificationStatus = "failed"
	NotificationStatusExpired   NotificationStatus = "expired"
	NotificationStatusCancelled NotificationStatus = "cancelled"
)

// NotificationData represents additional notification data
type NotificationData struct {
	// Action-related data
	ActionURL  string `json:"action_url,omitempty"`
	ActionText string `json:"action_text,omitempty"`

	// Template data
	TemplateID string            `json:"template_id,omitempty"`
	Variables  map[string]string `json:"variables,omitempty"`

	// Property-related data
	PropertyID    string `json:"property_id,omitempty"`
	PropertyTitle string `json:"property_title,omitempty"`
	PropertyImage string `json:"property_image,omitempty"`

	// User-related data
	UserID    string `json:"user_id,omitempty"`
	UserName  string `json:"user_name,omitempty"`
	UserEmail string `json:"user_email,omitempty"`

	// Listing-related data
	ListingID    string `json:"listing_id,omitempty"`
	ListingPrice string `json:"listing_price,omitempty"`
	ListingType  string `json:"listing_type,omitempty"`

	// Generic data
	CustomData map[string]interface{} `json:"custom_data,omitempty"`
}

// GORM integration for JSONB
func (nd *NotificationData) Scan(value interface{}) error {
	if value == nil {
		*nd = NotificationData{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, nd)
	}

	return fmt.Errorf("cannot scan %T into NotificationData", value)
}

func (nd NotificationData) Value() (driver.Value, error) {
	return json.Marshal(nd)
}

// NewNotification creates a new notification
func NewNotification(
	notificationType NotificationType,
	channel NotificationChannel,
	title, message string,
	recipientID, tenantID, createdBy domain.ID,
) (*Notification, error) {
	if notificationType == "" {
		return nil, domain.NewValidationError("type", "notification type is required")
	}

	if channel == "" {
		return nil, domain.NewValidationError("channel", "notification channel is required")
	}

	if title == "" {
		return nil, domain.NewValidationError("title", "notification title is required")
	}

	if message == "" {
		return nil, domain.NewValidationError("message", "notification message is required")
	}

	if recipientID.IsEmpty() {
		return nil, domain.NewValidationError("recipient_id", "recipient ID is required")
	}

	if tenantID.IsEmpty() {
		return nil, domain.NewValidationError("tenant_id", "tenant ID is required")
	}

	if createdBy.IsEmpty() {
		return nil, domain.NewValidationError("created_by", "created by is required")
	}

	notification := &Notification{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		Type:          notificationType,
		Priority:      NotificationPriorityMedium,
		Channel:       channel,
		Status:        NotificationStatusPending,
		Title:         title,
		Message:       message,
		Data:          NotificationData{},
		RecipientID:   recipientID,
		TenantID:      tenantID,
		Attempts:      0,
		MaxAttempts:   3,
		CreatedBy:     createdBy,
	}

	return notification, nil
}

// SetPriority sets the notification priority
func (n *Notification) SetPriority(priority NotificationPriority) error {
	n.Priority = priority
	n.IncrementVersion()
	return nil
}

// SetRecipientContact sets the recipient contact information
func (n *Notification) SetRecipientContact(email, phone string) error {
	if email != "" {
		n.RecipientEmail = &email
	}
	if phone != "" {
		n.RecipientPhone = &phone
	}
	n.IncrementVersion()
	return nil
}

// SetContext sets the notification context
func (n *Notification) SetContext(contextType string, contextID domain.ID) error {
	if contextType != "" {
		n.ContextType = &contextType
	}
	if !contextID.IsEmpty() {
		n.ContextID = &contextID
	}
	n.IncrementVersion()
	return nil
}

// SetData sets the notification data
func (n *Notification) SetData(data NotificationData) error {
	n.Data = data
	n.IncrementVersion()
	return nil
}

// SetExpiration sets the notification expiration
func (n *Notification) SetExpiration(expiresAt time.Time) error {
	n.ExpiresAt = &expiresAt
	n.IncrementVersion()
	return nil
}

// SetBatchID sets the batch ID for bulk notifications
func (n *Notification) SetBatchID(batchID string) error {
	if batchID != "" {
		n.BatchID = &batchID
	}
	n.IncrementVersion()
	return nil
}

// SetExternalID sets the external provider ID
func (n *Notification) SetExternalID(externalID string) error {
	if externalID != "" {
		n.ExternalID = &externalID
	}
	n.IncrementVersion()
	return nil
}

// MarkAsDelivered marks the notification as delivered
func (n *Notification) MarkAsDelivered(externalID, providerResponse string) error {
	now := time.Now()
	n.Status = NotificationStatusDelivered
	n.DeliveredAt = &now

	if externalID != "" {
		n.ExternalID = &externalID
	}
	if providerResponse != "" {
		n.ProviderResponse = &providerResponse
	}

	n.IncrementVersion()
	return nil
}

// MarkAsRead marks the notification as read
func (n *Notification) MarkAsRead() error {
	if n.Status != NotificationStatusDelivered && n.Status != NotificationStatusRead {
		return domain.NewDomainError("invalid_status", "notification must be delivered before it can be marked as read")
	}

	now := time.Now()
	n.Status = NotificationStatusRead
	n.ReadAt = &now
	n.IncrementVersion()
	return nil
}

// MarkAsFailed marks the notification as failed
func (n *Notification) MarkAsFailed(errorMsg string) error {
	n.Status = NotificationStatusFailed
	n.Attempts++

	if errorMsg != "" {
		n.LastError = &errorMsg
	}

	// Schedule retry if we haven't exceeded max attempts
	if n.Attempts < n.MaxAttempts {
		n.Status = NotificationStatusPending
		nextRetry := time.Now().Add(time.Duration(n.Attempts*5) * time.Minute) // Exponential backoff
		n.NextRetryAt = &nextRetry
	}

	n.IncrementVersion()
	return nil
}

// Cancel cancels the notification
func (n *Notification) Cancel(reason string) error {
	if n.Status == NotificationStatusDelivered || n.Status == NotificationStatusRead {
		return domain.NewDomainError("cannot_cancel", "cannot cancel delivered or read notification")
	}

	n.Status = NotificationStatusCancelled
	if reason != "" {
		n.LastError = &reason
	}
	n.IncrementVersion()
	return nil
}

// IsExpired checks if the notification has expired
func (n *Notification) IsExpired() bool {
	if n.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*n.ExpiresAt)
}

// ShouldRetry checks if the notification should be retried
func (n *Notification) ShouldRetry() bool {
	if n.Status != NotificationStatusPending {
		return false
	}

	if n.Attempts >= n.MaxAttempts {
		return false
	}

	if n.NextRetryAt == nil {
		return true
	}

	return time.Now().After(*n.NextRetryAt)
}

// IsDelivered checks if the notification has been delivered
func (n *Notification) IsDelivered() bool {
	return n.Status == NotificationStatusDelivered || n.Status == NotificationStatusRead
}

// IsRead checks if the notification has been read
func (n *Notification) IsRead() bool {
	return n.Status == NotificationStatusRead
}

// IsFailed checks if the notification has failed
func (n *Notification) IsFailed() bool {
	return n.Status == NotificationStatusFailed
}

// GetAge returns how long ago the notification was created
func (n *Notification) GetAge() time.Duration {
	return time.Since(n.CreatedAt)
}

// TableName returns the table name for GORM
func (Notification) TableName() string {
	return "notifications.notifications"
}
