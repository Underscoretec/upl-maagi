package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"time"

	userServices "maagi/internal/modules/user/application/services"
)

// EmailAlertChannel sends alerts via email
type EmailAlertChannel struct {
	smtpHost     string
	smtpPort     int
	username     string
	password     string
	fromAddress  string
	recipients   []string
	templates    map[string]string
}

// NewEmailAlertChannel creates a new email alert channel
func NewEmailAlertChannel(smtpHost string, smtpPort int, username, password, fromAddress string, recipients []string) *EmailAlertChannel {
	return &EmailAlertChannel{
		smtpHost:    smtpHost,
		smtpPort:    smtpPort,
		username:    username,
		password:    password,
		fromAddress: fromAddress,
		recipients:  recipients,
		templates:   getEmailTemplates(),
	}
}

func (e *EmailAlertChannel) SendAlert(ctx context.Context, alert userServices.SecurityAlert) error {
	subject := fmt.Sprintf("[SECURITY ALERT] %s - %s", alert.Severity, alert.Title)
	
	// Get email template based on alert type
	template, exists := e.templates[alert.AlertType]
	if !exists {
		template = e.templates["default"]
	}
	
	// Format email body
	body := e.formatEmailBody(template, alert)
	
	// Create email message
	message := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		e.fromAddress,
		joinStrings(e.recipients, ", "),
		subject,
		body,
	)
	
	// Send email
	// Only use auth if credentials are provided (Mailhog doesn't need auth)
	var auth smtp.Auth
	if e.username != "" && e.password != "" {
		auth = smtp.PlainAuth("", e.username, e.password, e.smtpHost)
	}
	addr := fmt.Sprintf("%s:%d", e.smtpHost, e.smtpPort)

	err := smtp.SendMail(addr, auth, e.fromAddress, e.recipients, []byte(message))
	if err != nil {
		log.Printf("Failed to send email alert: %v", err)
		return fmt.Errorf("failed to send email: %w", err)
	}
	
	log.Printf("Email alert sent successfully for alert %s", alert.ID.String())
	return nil
}

func (e *EmailAlertChannel) GetChannelType() string {
	return "email"
}

func (e *EmailAlertChannel) formatEmailBody(template string, alert userServices.SecurityAlert) string {
	replacements := map[string]string{
		"{{alert_title}}":       alert.Title,
		"{{alert_description}}": alert.Description,
		"{{alert_severity}}":    string(alert.Severity),
		"{{alert_type}}":        alert.AlertType,
		"{{created_at}}":        alert.CreatedAt.Format("2006-01-02 15:04:05 UTC"),
		"{{tenant_id}}":         alert.TenantID.String(),
		"{{alert_id}}":          alert.ID.String(),
	}
	
	// Add activity details if available
	if alert.Activity != nil {
		replacements["{{user_id}}"] = alert.Activity.UserID.String()
		replacements["{{action}}"] = alert.Activity.Action
		replacements["{{resource}}"] = alert.Activity.Resource
		replacements["{{ip_address}}"] = alert.Activity.IPAddress
		replacements["{{user_agent}}"] = alert.Activity.UserAgent
	} else {
		replacements["{{user_id}}"] = "N/A"
		replacements["{{action}}"] = "N/A"
		replacements["{{resource}}"] = "N/A"
		replacements["{{ip_address}}"] = "N/A"
		replacements["{{user_agent}}"] = "N/A"
	}
	
	// Add metadata
	if len(alert.Metadata) > 0 {
		metadataHTML := "<ul>"
		for key, value := range alert.Metadata {
			metadataHTML += fmt.Sprintf("<li><strong>%s:</strong> %v</li>", key, value)
		}
		metadataHTML += "</ul>"
		replacements["{{metadata}}"] = metadataHTML
	} else {
		replacements["{{metadata}}"] = "<p>No additional metadata available.</p>"
	}
	
	// Apply replacements
	result := template
	for placeholder, replacement := range replacements {
		result = replaceAll(result, placeholder, replacement)
	}
	
	return result
}

// SlackAlertChannel sends alerts to Slack
type SlackAlertChannel struct {
	webhookURL string
	channel    string
	username   string
}

// NewSlackAlertChannel creates a new Slack alert channel
func NewSlackAlertChannel(webhookURL, channel, username string) *SlackAlertChannel {
	return &SlackAlertChannel{
		webhookURL: webhookURL,
		channel:    channel,
		username:   username,
	}
}

func (s *SlackAlertChannel) SendAlert(ctx context.Context, alert userServices.SecurityAlert) error {
	// Create Slack message
	message := s.formatSlackMessage(alert)
	
	// Send to Slack webhook
	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal Slack message: %w", err)
	}
	
	resp, err := http.Post(s.webhookURL, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to send Slack alert: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Slack webhook returned non-200 status: %d", resp.StatusCode)
	}
	
	log.Printf("Slack alert sent successfully for alert %s", alert.ID.String())
	return nil
}

func (s *SlackAlertChannel) GetChannelType() string {
	return "slack"
}

func (s *SlackAlertChannel) formatSlackMessage(alert userServices.SecurityAlert) map[string]interface{} {
	// Get color based on severity
	color := s.getColorForSeverity(alert.Severity)
	
	// Create attachment
	attachment := map[string]interface{}{
		"color":      color,
		"title":      alert.Title,
		"text":       alert.Description,
		"timestamp":  alert.CreatedAt.Unix(),
		"footer":     "MAAGI Security Monitoring",
		"footer_icon": "https://example.com/security-icon.png",
		"fields": []map[string]interface{}{
			{
				"title": "Severity",
				"value": string(alert.Severity),
				"short": true,
			},
			{
				"title": "Alert Type",
				"value": alert.AlertType,
				"short": true,
			},
			{
				"title": "Tenant ID",
				"value": alert.TenantID.String(),
				"short": true,
			},
		},
	}
	
	// Add activity details if available
	if alert.Activity != nil {
		fields := attachment["fields"].([]map[string]interface{})
		fields = append(fields, map[string]interface{}{
			"title": "User ID",
			"value": alert.Activity.UserID.String(),
			"short": true,
		})
		fields = append(fields, map[string]interface{}{
			"title": "Action",
			"value": alert.Activity.Action,
			"short": true,
		})
		fields = append(fields, map[string]interface{}{
			"title": "IP Address",
			"value": alert.Activity.IPAddress,
			"short": true,
		})
		attachment["fields"] = fields
	}
	
	message := map[string]interface{}{
		"channel":     s.channel,
		"username":    s.username,
		"text":        fmt.Sprintf("🚨 Security Alert: %s", alert.Title),
		"attachments": []map[string]interface{}{attachment},
	}
	
	return message
}

func (s *SlackAlertChannel) getColorForSeverity(severity userServices.AlertSeverity) string {
	switch severity {
	case userServices.AlertSeverityCritical:
		return "#FF0000" // Red
	case userServices.AlertSeverityHigh:
		return "#FF6600" // Orange
	case userServices.AlertSeverityMedium:
		return "#FFCC00" // Yellow
	case userServices.AlertSeverityLow:
		return "#00CC66" // Green
	default:
		return "#CCCCCC" // Gray
	}
}

// SMSAlertChannel sends alerts via SMS (using Twilio or similar service)
type SMSAlertChannel struct {
	apiURL    string
	apiKey    string
	apiSecret string
	fromPhone string
	toPhones  []string
}

// NewSMSAlertChannel creates a new SMS alert channel
func NewSMSAlertChannel(apiURL, apiKey, apiSecret, fromPhone string, toPhones []string) *SMSAlertChannel {
	return &SMSAlertChannel{
		apiURL:    apiURL,
		apiKey:    apiKey,
		apiSecret: apiSecret,
		fromPhone: fromPhone,
		toPhones:  toPhones,
	}
}

func (sms *SMSAlertChannel) SendAlert(ctx context.Context, alert userServices.SecurityAlert) error {
	// Format SMS message (keep it short)
	message := fmt.Sprintf("SECURITY ALERT: %s - %s. Alert ID: %s", 
		alert.Severity, 
		alert.Title,
		alert.ID.String()[:8], // First 8 chars of ID
	)
	
	// Send SMS to all recipients
	for _, phone := range sms.toPhones {
		err := sms.sendSMS(phone, message)
		if err != nil {
			log.Printf("Failed to send SMS to %s: %v", phone, err)
			// Continue with other recipients
		}
	}
	
	log.Printf("SMS alerts sent for alert %s", alert.ID.String())
	return nil
}

func (sms *SMSAlertChannel) GetChannelType() string {
	return "sms"
}

func (sms *SMSAlertChannel) sendSMS(toPhone, message string) error {
	// This is a simplified example - in practice, you'd use a service like Twilio
	payload := map[string]string{
		"from":    sms.fromPhone,
		"to":      toPhone,
		"message": message,
	}
	
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal SMS payload: %w", err)
	}
	
	req, err := http.NewRequest("POST", sms.apiURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to create SMS request: %w", err)
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(sms.apiKey, sms.apiSecret)
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send SMS: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("SMS API returned status %d", resp.StatusCode)
	}
	
	return nil
}

// WebhookAlertChannel sends alerts to custom webhooks
type WebhookAlertChannel struct {
	webhookURL string
	headers    map[string]string
	timeout    time.Duration
}

// NewWebhookAlertChannel creates a new webhook alert channel
func NewWebhookAlertChannel(webhookURL string, headers map[string]string, timeout time.Duration) *WebhookAlertChannel {
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &WebhookAlertChannel{
		webhookURL: webhookURL,
		headers:    headers,
		timeout:    timeout,
	}
}

func (w *WebhookAlertChannel) SendAlert(ctx context.Context, alert userServices.SecurityAlert) error {
	// Serialize alert to JSON
	payload, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("failed to marshal alert: %w", err)
	}
	
	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "POST", w.webhookURL, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to create webhook request: %w", err)
	}
	
	// Set headers
	req.Header.Set("Content-Type", "application/json")
	for key, value := range w.headers {
		req.Header.Set(key, value)
	}
	
	// Send request
	client := &http.Client{Timeout: w.timeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send webhook alert: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}
	
	log.Printf("Webhook alert sent successfully for alert %s", alert.ID.String())
	return nil
}

func (w *WebhookAlertChannel) GetChannelType() string {
	return "webhook"
}

// Helper functions

func getEmailTemplates() map[string]string {
	return map[string]string{
		"default": `
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .alert-header { background-color: #f8f9fa; padding: 20px; border-left: 5px solid #007bff; }
        .alert-critical { border-left-color: #dc3545; }
        .alert-high { border-left-color: #fd7e14; }
        .alert-medium { border-left-color: #ffc107; }
        .alert-low { border-left-color: #28a745; }
        .details { margin: 20px 0; }
        .metadata { background-color: #f8f9fa; padding: 15px; border-radius: 5px; }
    </style>
</head>
<body>
    <div class="alert-header alert-{{alert_severity}}">
        <h1>🚨 Security Alert: {{alert_title}}</h1>
        <p><strong>Severity:</strong> {{alert_severity}}</p>
        <p><strong>Alert Type:</strong> {{alert_type}}</p>
        <p><strong>Time:</strong> {{created_at}}</p>
    </div>
    
    <div class="details">
        <h2>Description</h2>
        <p>{{alert_description}}</p>
        
        <h2>Activity Details</h2>
        <ul>
            <li><strong>User ID:</strong> {{user_id}}</li>
            <li><strong>Action:</strong> {{action}}</li>
            <li><strong>Resource:</strong> {{resource}}</li>
            <li><strong>IP Address:</strong> {{ip_address}}</li>
            <li><strong>User Agent:</strong> {{user_agent}}</li>
        </ul>
        
        <h2>Additional Information</h2>
        <div class="metadata">
            {{metadata}}
        </div>
        
        <p><em>Alert ID: {{alert_id}}</em></p>
    </div>
</body>
</html>
`,
		"failed-auth-attempts": `
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .alert-header { background-color: #f8d7da; padding: 20px; border-left: 5px solid #dc3545; }
        .action-required { background-color: #fff3cd; padding: 15px; border: 1px solid #ffeaa7; border-radius: 5px; margin: 20px 0; }
    </style>
</head>
<body>
    <div class="alert-header">
        <h1>🔒 Authentication Security Alert</h1>
        <p><strong>Multiple failed login attempts detected</strong></p>
    </div>
    
    <div class="action-required">
        <h2>⚠️ Immediate Action Required</h2>
        <p>Multiple failed authentication attempts have been detected from IP address {{ip_address}}.</p>
        <p><strong>Recommended Actions:</strong></p>
        <ul>
            <li>Review user account for {{user_id}}</li>
            <li>Check if IP address should be blocked</li>
            <li>Verify if this is legitimate user activity</li>
            <li>Consider enabling additional security measures</li>
        </ul>
    </div>
    
    <div class="metadata">
        {{metadata}}
    </div>
</body>
</html>
`,
	}
}

func joinStrings(slice []string, separator string) string {
	if len(slice) == 0 {
		return ""
	}
	if len(slice) == 1 {
		return slice[0]
	}
	
	result := slice[0]
	for i := 1; i < len(slice); i++ {
		result += separator + slice[i]
	}
	return result
}

func replaceAll(s, old, new string) string {
	result := s
	for {
		newResult := replaceFirst(result, old, new)
		if newResult == result {
			break
		}
		result = newResult
	}
	return result
}

func replaceFirst(s, old, new string) string {
	index := findSubstring(s, old)
	if index == -1 {
		return s
	}
	return s[:index] + new + s[index+len(old):]
}

func findSubstring(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}