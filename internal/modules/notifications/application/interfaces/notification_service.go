package interfaces

import (
	"context"
	"time"
)

// EmailService defines the interface for email operations
type EmailService interface {
	// SendEmail sends a single email
	SendEmail(ctx context.Context, req EmailRequest) (*EmailResponse, error)
	
	// SendBulkEmail sends multiple emails
	SendBulkEmail(ctx context.Context, requests []EmailRequest) ([]*EmailResponse, error)
	
	// SendTemplatedEmail sends an email using a template
	SendTemplatedEmail(ctx context.Context, req TemplatedEmailRequest) (*EmailResponse, error)

	// SendLocalizedTemplatedEmail sends an email using a localized template
	SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*EmailResponse, error)

	// LoadTemplate loads an email template
	LoadTemplate(templateID, templateContent string) error

	// LoadEmbeddedTemplates loads email templates from embedded HTML files
	LoadEmbeddedTemplates() error

	// LoadDefaultTemplates loads the default email templates (legacy, use LoadEmbeddedTemplates instead)
	LoadDefaultTemplates() error

	// GetDeliveryStatus gets the delivery status of an email
	GetDeliveryStatus(ctx context.Context, messageID string) (*EmailDeliveryStatus, error)
	
	// ValidateEmail validates an email address
	ValidateEmail(ctx context.Context, email string) (*EmailValidation, error)
}

// SMSService defines the interface for SMS operations
type SMSService interface {
	// SendSMS sends a single SMS
	SendSMS(ctx context.Context, req SMSRequest) (*SMSResponse, error)
	
	// SendBulkSMS sends multiple SMS messages
	SendBulkSMS(ctx context.Context, requests []SMSRequest) ([]*SMSResponse, error)
	
	// GetDeliveryStatus gets the delivery status of an SMS
	GetDeliveryStatus(ctx context.Context, messageID string) (*SMSDeliveryStatus, error)
	
	// ValidatePhoneNumber validates a phone number
	ValidatePhoneNumber(ctx context.Context, phoneNumber string) (*PhoneValidation, error)
	
	// GetBalance gets the current account balance (if applicable)
	GetBalance(ctx context.Context) (*SMSBalance, error)
}

// PushService defines the interface for push notification operations
type PushService interface {
	// SendPushNotification sends a push notification
	SendPushNotification(ctx context.Context, req PushRequest) (*PushResponse, error)
	
	// SendBulkPushNotifications sends multiple push notifications
	SendBulkPushNotifications(ctx context.Context, requests []PushRequest) ([]*PushResponse, error)
	
	// RegisterDevice registers a device for push notifications
	RegisterDevice(ctx context.Context, req DeviceRegistrationRequest) error
	
	// UnregisterDevice unregisters a device from push notifications
	UnregisterDevice(ctx context.Context, deviceToken string) error
}

// TemplateService defines the interface for template operations
type TemplateService interface {
	// RenderTemplate renders a template with given data
	RenderTemplate(ctx context.Context, templateID string, data map[string]interface{}) (string, error)
	
	// ValidateTemplate validates a template
	ValidateTemplate(ctx context.Context, template string) error
	
	// GetTemplate retrieves a template by ID
	GetTemplate(ctx context.Context, templateID string) (string, error)
}

// Email request/response types

type EmailRequest struct {
	To      string            `json:"to"`
	CC      []string          `json:"cc,omitempty"`
	BCC     []string          `json:"bcc,omitempty"`
	Subject string            `json:"subject"`
	Body    string            `json:"body"`
	IsHTML  bool              `json:"is_html"`
	Headers map[string]string `json:"headers,omitempty"`
	Attachments []Attachment  `json:"attachments,omitempty"`
}

type TemplatedEmailRequest struct {
	To         string                 `json:"to"`
	Subject    string                 `json:"subject"`
	TemplateID string                 `json:"template_id"`
	Data       map[string]interface{} `json:"data"`
	IsHTML     bool                   `json:"is_html"`
}

type EmailResponse struct {
	MessageID    string        `json:"message_id"`
	Status       string        `json:"status"`
	Error        string        `json:"error,omitempty"`
	DeliveryTime time.Duration `json:"delivery_time"`
	Provider     string        `json:"provider"`
}

type EmailDeliveryStatus struct {
	MessageID string    `json:"message_id"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Error     string    `json:"error,omitempty"`
}

type EmailValidation struct {
	Email   string `json:"email"`
	IsValid bool   `json:"is_valid"`
	Error   string `json:"error,omitempty"`
}

// LocalizedAttachmentEmailSender is implemented by an EmailService that can
// attach files to a localized templated email (the SMTP service does).
type LocalizedAttachmentEmailSender interface {
	SendLocalizedTemplatedEmailWithAttachments(ctx context.Context, baseTemplateID, language, subject, to string, data map[string]interface{}, attachments []Attachment) (*EmailResponse, error)
}

type Attachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Content     []byte `json:"content"`
}

// WhatsAppService sends WhatsApp messages through one platform-wide provider
// (WHATSAPP_PROVIDER). Outside a 24-hour conversation the real WhatsApp
// Business Platform only accepts pre-approved templates; Template carries the
// template name and its parameters for providers that need them, Text is the
// rendered message (what the mock delivers).
type WhatsAppService interface {
	Send(ctx context.Context, msg WhatsAppMessage) (*WhatsAppResponse, error)
}

type WhatsAppMessage struct {
	To       string            `json:"to"`
	Text     string            `json:"text"`
	Template string            `json:"template,omitempty"`
	Language string            `json:"language,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
}

type WhatsAppResponse struct {
	MessageID string `json:"message_id"`
	Provider  string `json:"provider"`
}

// SMS request/response types

type SMSRequest struct {
	To      string `json:"to"`
	Message string `json:"message"`
	From    string `json:"from,omitempty"`
}

type SMSResponse struct {
	MessageID    string     `json:"message_id"`
	Status       string     `json:"status"`
	Provider     string     `json:"provider"`
	DeliveredAt  *time.Time `json:"delivered_at,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
	Cost         float64    `json:"cost,omitempty"`
}

type SMSDeliveryStatus struct {
	MessageID string    `json:"message_id"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Error     string    `json:"error,omitempty"`
}

type PhoneValidation struct {
	PhoneNumber   string `json:"phone_number"`
	IsValid       bool   `json:"is_valid"`
	CountryCode   string `json:"country_code,omitempty"`
	CarrierName   string `json:"carrier_name,omitempty"`
	PhoneType     string `json:"phone_type,omitempty"` // mobile, landline, voip
	Error         string `json:"error,omitempty"`
}

type SMSBalance struct {
	Balance  float64 `json:"balance"`
	Currency string  `json:"currency"`
	Provider string  `json:"provider"`
}

// Push notification request/response types

type PushRequest struct {
	DeviceTokens []string               `json:"device_tokens"`
	Title        string                 `json:"title"`
	Body         string                 `json:"body"`
	Data         map[string]interface{} `json:"data,omitempty"`
	Badge        int                    `json:"badge,omitempty"`
	Sound        string                 `json:"sound,omitempty"`
	Category     string                 `json:"category,omitempty"`
}

type PushResponse struct {
	MessageID     string        `json:"message_id"`
	Status        string        `json:"status"`
	Error         string        `json:"error,omitempty"`
	DeliveryTime  time.Duration `json:"delivery_time"`
	Provider      string        `json:"provider"`
	SuccessCount  int           `json:"success_count"`
	FailureCount  int           `json:"failure_count"`
}

type DeviceRegistrationRequest struct {
	DeviceToken string `json:"device_token"`
	Platform    string `json:"platform"` // ios, android
	UserID      string `json:"user_id"`
	AppVersion  string `json:"app_version,omitempty"`
}

// Webhook types for delivery status updates

type WebhookPayload struct {
	MessageID   string                 `json:"message_id"`
	Status      string                 `json:"status"`
	Channel     string                 `json:"channel"` // email, sms, push
	Timestamp   time.Time              `json:"timestamp"`
	Error       string                 `json:"error,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// Batch operation types

type BatchNotificationRequest struct {
	Notifications []NotificationRequest `json:"notifications"`
	BatchID       string                `json:"batch_id,omitempty"`
}

type NotificationRequest struct {
	Channel     string                 `json:"channel"` // email, sms, push, in_app
	RecipientID string                 `json:"recipient_id"`
	Type        string                 `json:"type"`
	Title       string                 `json:"title"`
	Message     string                 `json:"message"`
	Data        map[string]interface{} `json:"data,omitempty"`
	TemplateID  string                 `json:"template_id,omitempty"`
}

type BatchNotificationResponse struct {
	BatchID   string                     `json:"batch_id"`
	Total     int                        `json:"total"`
	Successful int                       `json:"successful"`
	Failed    int                        `json:"failed"`
	Results   []NotificationResult       `json:"results"`
}

type NotificationResult struct {
	NotificationID string `json:"notification_id"`
	Success        bool   `json:"success"`
	Error          string `json:"error,omitempty"`
	MessageID      string `json:"message_id,omitempty"`
}

// Additional SMS-specific types

type SMSStatusResponse struct {
	MessageID   string     `json:"message_id"`
	Status      string     `json:"status"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CountryInfo struct {
	CountryCode string   `json:"country_code"`
	CountryName string   `json:"country_name"`
	Operators   []string `json:"operators"`
	Supported   bool     `json:"supported"`
}

// In-app notification specific types

type BulkOperationResult struct {
	Total      int                `json:"total"`
	Successful int                `json:"successful"`
	Failed     int                `json:"failed"`
	Results    []BulkItemResult   `json:"results"`
}

type BulkItemResult struct {
	ItemID  string `json:"item_id"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

type InAppNotificationStats struct {
	UnreadCount      int64              `json:"unread_count"`
	TotalCount       int64              `json:"total_count"`
	Categories       map[string]int64   `json:"categories"`
	Types            map[string]int64   `json:"types"`
	LastNotification *time.Time         `json:"last_notification,omitempty"`
}

// Additional types for gRPC compatibility
type NotificationStatsResponse struct {
	TotalSent      int64              `json:"total_sent"`
	TotalDelivered int64              `json:"total_delivered"`
	TotalFailed    int64              `json:"total_failed"`
	TotalOpened    int64              `json:"total_opened"`
	TotalClicked   int64              `json:"total_clicked"`
	ByChannel      map[string]int64   `json:"by_channel"`
	ByType         map[string]int64   `json:"by_type"`
	DailyStats     []DailyStats       `json:"daily_stats"`
}

type DailyStats struct {
	Date      time.Time `json:"date"`
	Sent      int64     `json:"sent"`
	Delivered int64     `json:"delivered"`
	Failed    int64     `json:"failed"`
	Opened    int64     `json:"opened"`
	Clicked   int64     `json:"clicked"`
}