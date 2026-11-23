package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// UserCommunication represents communication records with users
type UserCommunication struct {
	domain.Entity
	UserID domain.ID `json:"user_id"`

	// Communication Details
	Type      CommunicationType `json:"type"`
	Channel   Channel           `json:"channel"`
	Direction Direction         `json:"direction"`
	Status    MessageStatus     `json:"status"`

	// Message Content
	Subject   string                 `json:"subject"`
	Content   string                 `json:"content"`
	Template  string                 `json:"template"`
	Variables map[string]interface{} `json:"variables"`

	// Recipients and Sender
	FromAddress  string   `json:"from_address"`
	ToAddress    string   `json:"to_address"`
	CCAddresses  []string `json:"cc_addresses"`
	BCCAddresses []string `json:"bcc_addresses"`

	// Related Entities
	PropertyID  *domain.ID `json:"property_id,omitempty"`
	LeaseID     *domain.ID `json:"lease_id,omitempty"`
	WorkOrderID *domain.ID `json:"work_order_id,omitempty"`
	InvoiceID   *domain.ID `json:"invoice_id,omitempty"`

	// Delivery Information
	SentAt      *time.Time `json:"sent_at,omitempty"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
	ClickedAt   *time.Time `json:"clicked_at,omitempty"`
	BouncedAt   *time.Time `json:"bounced_at,omitempty"`

	// Error Handling
	FailureReason string     `json:"failure_reason"`
	RetryCount    int        `json:"retry_count"`
	MaxRetries    int        `json:"max_retries"`
	NextRetryAt   *time.Time `json:"next_retry_at,omitempty"`

	// Threading and Context
	ThreadID string     `json:"thread_id"`
	ParentID *domain.ID `json:"parent_id,omitempty"`
	Priority Priority   `json:"priority"`

	// Metadata
	Attachments []Attachment           `json:"attachments"`
	Tags        []string               `json:"tags"`
	Metadata    map[string]interface{} `json:"metadata"`

	// External Integration
	ExternalID   string `json:"external_id"`
	ProviderID   string `json:"provider_id"`
	ProviderType string `json:"provider_type"` // sendgrid, mailgun, etc.
}

// CommunicationType represents the type of communication
type CommunicationType string

const (
	CommunicationTypeWelcome           CommunicationType = "welcome"
	CommunicationTypeVerification      CommunicationType = "verification"
	CommunicationTypePasswordReset     CommunicationType = "password_reset"
	CommunicationTypeInvoiceGenerated  CommunicationType = "invoice_generated"
	CommunicationTypePaymentReceived   CommunicationType = "payment_received"
	CommunicationTypePaymentOverdue    CommunicationType = "payment_overdue"
	CommunicationTypeLeaseExpiring     CommunicationType = "lease_expiring"
	CommunicationTypeMaintenanceUpdate CommunicationType = "maintenance_update"
	CommunicationTypePropertyUpdate    CommunicationType = "property_update"
	CommunicationTypeSystemAlert       CommunicationType = "system_alert"
	CommunicationTypeMarketing         CommunicationType = "marketing"
	CommunicationTypeCustom            CommunicationType = "custom"
)

// Channel represents the communication channel
type Channel string

const (
	ChannelEmail   Channel = "email"
	ChannelSMS     Channel = "sms"
	ChannelPush    Channel = "push"
	ChannelInApp   Channel = "in_app"
	ChannelWebhook Channel = "webhook"
)

// Direction represents the communication direction
type Direction string

const (
	DirectionOutbound Direction = "outbound"
	DirectionInbound  Direction = "inbound"
)

// MessageStatus represents the status of the message
type MessageStatus string

const (
	MessageStatusDraft     MessageStatus = "draft"
	MessageStatusPending   MessageStatus = "pending"
	MessageStatusSending   MessageStatus = "sending"
	MessageStatusSent      MessageStatus = "sent"
	MessageStatusDelivered MessageStatus = "delivered"
	MessageStatusRead      MessageStatus = "read"
	MessageStatusClicked   MessageStatus = "clicked"
	MessageStatusBounced   MessageStatus = "bounced"
	MessageStatusFailed    MessageStatus = "failed"
	MessageStatusCancelled MessageStatus = "cancelled"
)

// Priority represents message priority
type Priority string

const (
	PriorityLow      Priority = "low"
	PriorityNormal   Priority = "normal"
	PriorityHigh     Priority = "high"
	PriorityCritical Priority = "critical"
)

// Attachment represents a file attachment
type Attachment struct {
	ID          string    `json:"id"`
	FileName    string    `json:"file_name"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	URL         string    `json:"url"`
	StoragePath string    `json:"storage_path"`
	CreatedAt   time.Time `json:"created_at"`
}

// NewUserCommunication creates a new user communication record
func NewUserCommunication(
	userID, tenantID domain.ID,
	communicationType CommunicationType,
	channel Channel,
	direction Direction,
	toAddress string,
	subject, content string,
) *UserCommunication {
	return &UserCommunication{
		Entity:      domain.NewEntity(domain.NewID(), tenantID, userID),
		UserID:      userID,
		Type:        communicationType,
		Channel:     channel,
		Direction:   direction,
		Status:      MessageStatusDraft,
		Subject:     subject,
		Content:     content,
		ToAddress:   toAddress,
		Priority:    PriorityNormal,
		RetryCount:  0,
		MaxRetries:  3,
		Attachments: make([]Attachment, 0),
		Tags:        make([]string, 0),
		Metadata:    make(map[string]interface{}),
	}
}

// MarkAsPending marks the communication as pending
func (c *UserCommunication) MarkAsPending() error {
	if c.Status != MessageStatusDraft {
		return domain.NewDomainError("invalid_status_transition", "can only mark draft messages as pending")
	}

	c.Status = MessageStatusPending
	c.UpdatedAt = time.Now().UTC()
	return nil
}

// MarkAsSending marks the communication as sending
func (c *UserCommunication) MarkAsSending() error {
	if c.Status != MessageStatusPending {
		return domain.NewDomainError("invalid_status_transition", "can only mark pending messages as sending")
	}

	c.Status = MessageStatusSending
	c.UpdatedAt = time.Now().UTC()
	return nil
}

// MarkAsSent marks the communication as sent
func (c *UserCommunication) MarkAsSent(externalID string) error {
	if c.Status != MessageStatusSending {
		return domain.NewDomainError("invalid_status_transition", "can only mark sending messages as sent")
	}

	now := time.Now().UTC()
	c.Status = MessageStatusSent
	c.SentAt = &now
	c.ExternalID = externalID
	c.UpdatedAt = now
	return nil
}

// MarkAsDelivered marks the communication as delivered
func (c *UserCommunication) MarkAsDelivered() error {
	if c.Status != MessageStatusSent {
		return domain.NewDomainError("invalid_status_transition", "can only mark sent messages as delivered")
	}

	now := time.Now().UTC()
	c.Status = MessageStatusDelivered
	c.DeliveredAt = &now
	c.UpdatedAt = now
	return nil
}

// MarkAsRead marks the communication as read
func (c *UserCommunication) MarkAsRead() error {
	if c.Status != MessageStatusDelivered && c.Status != MessageStatusRead {
		return domain.NewDomainError("invalid_status_transition", "can only mark delivered messages as read")
	}

	if c.ReadAt != nil {
		return nil // Already read
	}

	now := time.Now().UTC()
	c.Status = MessageStatusRead
	c.ReadAt = &now
	c.UpdatedAt = now
	return nil
}

// MarkAsClicked marks the communication as clicked
func (c *UserCommunication) MarkAsClicked() error {
	if c.Status != MessageStatusDelivered && c.Status != MessageStatusRead && c.Status != MessageStatusClicked {
		return domain.NewDomainError("invalid_status_transition", "can only mark delivered/read messages as clicked")
	}

	now := time.Now().UTC()
	c.Status = MessageStatusClicked
	c.ClickedAt = &now
	c.UpdatedAt = now
	return nil
}

// MarkAsBounced marks the communication as bounced
func (c *UserCommunication) MarkAsBounced(reason string) error {
	now := time.Now().UTC()
	c.Status = MessageStatusBounced
	c.BouncedAt = &now
	c.FailureReason = reason
	c.UpdatedAt = now
	return nil
}

// MarkAsFailed marks the communication as failed
func (c *UserCommunication) MarkAsFailed(reason string) error {
	c.Status = MessageStatusFailed
	c.FailureReason = reason
	c.UpdatedAt = time.Now().UTC()
	return nil
}

// ScheduleRetry schedules a retry for failed communication
func (c *UserCommunication) ScheduleRetry(retryAfter time.Duration) error {
	if c.Status != MessageStatusFailed {
		return domain.NewDomainError("invalid_status", "can only retry failed messages")
	}

	if c.RetryCount >= c.MaxRetries {
		return domain.NewDomainError("max_retries_exceeded", "maximum retry attempts exceeded")
	}

	c.RetryCount++
	c.Status = MessageStatusPending
	nextRetry := time.Now().UTC().Add(retryAfter)
	c.NextRetryAt = &nextRetry
	c.UpdatedAt = time.Now().UTC()

	return nil
}

// AddAttachment adds an attachment to the communication
func (c *UserCommunication) AddAttachment(fileName, contentType, url, storagePath string, size int64) {
	attachment := Attachment{
		ID:          domain.NewID().String(),
		FileName:    fileName,
		ContentType: contentType,
		Size:        size,
		URL:         url,
		StoragePath: storagePath,
		CreatedAt:   time.Now().UTC(),
	}

	c.Attachments = append(c.Attachments, attachment)
	c.UpdatedAt = time.Now().UTC()
}

// RemoveAttachment removes an attachment by ID
func (c *UserCommunication) RemoveAttachment(attachmentID string) error {
	for i, attachment := range c.Attachments {
		if attachment.ID == attachmentID {
			c.Attachments = append(c.Attachments[:i], c.Attachments[i+1:]...)
			c.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return domain.NewDomainError("attachment_not_found", "attachment not found")
}

// AddTag adds a tag to the communication
func (c *UserCommunication) AddTag(tag string) {
	if tag == "" {
		return
	}

	// Check if tag already exists
	for _, existingTag := range c.Tags {
		if existingTag == tag {
			return
		}
	}

	c.Tags = append(c.Tags, tag)
	c.UpdatedAt = time.Now().UTC()
}

// RemoveTag removes a tag from the communication
func (c *UserCommunication) RemoveTag(tag string) {
	for i, existingTag := range c.Tags {
		if existingTag == tag {
			c.Tags = append(c.Tags[:i], c.Tags[i+1:]...)
			c.UpdatedAt = time.Now().UTC()
			break
		}
	}
}

// SetRelatedProperty sets the related property ID
func (c *UserCommunication) SetRelatedProperty(propertyID domain.ID) {
	c.PropertyID = &propertyID
	c.UpdatedAt = time.Now().UTC()
}

// SetRelatedLease sets the related lease ID
func (c *UserCommunication) SetRelatedLease(leaseID domain.ID) {
	c.LeaseID = &leaseID
	c.UpdatedAt = time.Now().UTC()
}

// SetRelatedWorkOrder sets the related work order ID
func (c *UserCommunication) SetRelatedWorkOrder(workOrderID domain.ID) {
	c.WorkOrderID = &workOrderID
	c.UpdatedAt = time.Now().UTC()
}

// SetRelatedInvoice sets the related invoice ID
func (c *UserCommunication) SetRelatedInvoice(invoiceID domain.ID) {
	c.InvoiceID = &invoiceID
	c.UpdatedAt = time.Now().UTC()
}

// SetTemplate sets the template and variables
func (c *UserCommunication) SetTemplate(template string, variables map[string]interface{}) {
	c.Template = template
	c.Variables = variables
	c.UpdatedAt = time.Now().UTC()
}

// SetThreadID sets the thread ID for grouping related communications
func (c *UserCommunication) SetThreadID(threadID string) {
	c.ThreadID = threadID
	c.UpdatedAt = time.Now().UTC()
}

// SetParent sets the parent communication ID
func (c *UserCommunication) SetParent(parentID domain.ID) {
	c.ParentID = &parentID
	c.UpdatedAt = time.Now().UTC()
}

// SetPriority sets the communication priority
func (c *UserCommunication) SetPriority(priority Priority) {
	c.Priority = priority
	c.UpdatedAt = time.Now().UTC()
}

// IsDelivered checks if the communication was delivered
func (c *UserCommunication) IsDelivered() bool {
	return c.Status == MessageStatusDelivered ||
		c.Status == MessageStatusRead ||
		c.Status == MessageStatusClicked
}

// IsRead checks if the communication was read
func (c *UserCommunication) IsRead() bool {
	return c.Status == MessageStatusRead || c.Status == MessageStatusClicked
}

// IsClicked checks if the communication was clicked
func (c *UserCommunication) IsClicked() bool {
	return c.Status == MessageStatusClicked
}

// IsFailed checks if the communication failed
func (c *UserCommunication) IsFailed() bool {
	return c.Status == MessageStatusFailed ||
		c.Status == MessageStatusBounced ||
		(c.Status == MessageStatusPending && c.RetryCount >= c.MaxRetries)
}

// CanRetry checks if the communication can be retried
func (c *UserCommunication) CanRetry() bool {
	return (c.Status == MessageStatusFailed || c.Status == MessageStatusBounced) &&
		c.RetryCount < c.MaxRetries
}

// GetDeliveryMetrics returns delivery metrics
func (c *UserCommunication) GetDeliveryMetrics() map[string]interface{} {
	metrics := make(map[string]interface{})

	if c.SentAt != nil {
		metrics["sent_at"] = c.SentAt
	}

	if c.DeliveredAt != nil && c.SentAt != nil {
		deliveryTime := c.DeliveredAt.Sub(*c.SentAt)
		metrics["delivery_time_seconds"] = deliveryTime.Seconds()
	}

	if c.ReadAt != nil && c.DeliveredAt != nil {
		readTime := c.ReadAt.Sub(*c.DeliveredAt)
		metrics["read_time_seconds"] = readTime.Seconds()
	}

	if c.ClickedAt != nil && c.ReadAt != nil {
		clickTime := c.ClickedAt.Sub(*c.ReadAt)
		metrics["click_time_seconds"] = clickTime.Seconds()
	}

	metrics["retry_count"] = c.RetryCount
	metrics["status"] = string(c.Status)

	return metrics
}

// TableName returns the table name for GORM
func (UserCommunication) TableName() string {
	return "identity.user_communications"
}
