package email

import (
	"bytes"
	"embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"mime"
	"strings"
	"time"

	"maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/shared/domain"
)

//go:embed templates
var templateFS embed.FS

// EmailService implements email sending functionality
type EmailService struct {
	smtpHost     string
	smtpPort     string
	smtpUsername string
	smtpPassword string
	fromEmail    string
	fromName     string
	templates    map[string]*template.Template
	logger       domain.Logger
}

// EmailConfig represents email service configuration
type EmailConfig struct {
	SMTPHost     string `json:"smtp_host"`
	SMTPPort     string `json:"smtp_port"`
	SMTPUsername string `json:"smtp_username"`
	SMTPPassword string `json:"smtp_password"`
	FromEmail    string `json:"from_email"`
	FromName     string `json:"from_name"`
}

// NewEmailService creates a new email service
func NewEmailService(config EmailConfig, logger domain.Logger) *EmailService {
	return &EmailService{
		smtpHost:     config.SMTPHost,
		smtpPort:     config.SMTPPort,
		smtpUsername: config.SMTPUsername,
		smtpPassword: config.SMTPPassword,
		fromEmail:    config.FromEmail,
		fromName:     config.FromName,
		templates:    make(map[string]*template.Template),
		logger:       logger,
	}
}

// Helper methods

func (s *EmailService) validateEmailRequest(req interfaces.EmailRequest) error {
	if req.To == "" {
		return domain.NewValidationError("to", "recipient email is required")
	}

	if !s.isValidEmail(req.To) {
		return domain.NewValidationError("to", "invalid recipient email format")
	}

	if req.Subject == "" {
		return domain.NewValidationError("subject", "email subject is required")
	}

	if req.Body == "" {
		return domain.NewValidationError("body", "email body is required")
	}

	return nil
}

func (s *EmailService) prepareMessage(req interfaces.EmailRequest) ([]byte, error) {
	var message bytes.Buffer

	// Headers
	from := s.fromEmail
	if s.fromName != "" {
		from = fmt.Sprintf("%s <%s>", s.fromName, s.fromEmail)
	}

	message.WriteString(fmt.Sprintf("From: %s\r\n", from))
	message.WriteString(fmt.Sprintf("To: %s\r\n", req.To))
	message.WriteString(fmt.Sprintf("Subject: %s\r\n", req.Subject))

	// Add CC if provided
	if len(req.CC) > 0 {
		message.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(req.CC, ", ")))
	}

	message.WriteString("MIME-Version: 1.0\r\n")

	// Add custom headers
	for key, value := range req.Headers {
		message.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}

	bodyType := "text/plain; charset=UTF-8"
	if req.IsHTML {
		bodyType = "text/html; charset=UTF-8"
	}
	if len(req.Attachments) == 0 {
		message.WriteString("Content-Type: " + bodyType + "\r\n\r\n")
		message.WriteString(req.Body)
		return message.Bytes(), nil
	}

	// With attachments: multipart/mixed, the body first, then each file in base64.
	boundary := "maagi-" + s.generateMessageID()
	message.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=%q\r\n\r\n", boundary))
	message.WriteString("--" + boundary + "\r\n")
	message.WriteString("Content-Type: " + bodyType + "\r\n\r\n")
	message.WriteString(req.Body)
	message.WriteString("\r\n")
	for _, a := range req.Attachments {
		contentType := a.ContentType
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		name := mime.QEncoding.Encode("utf-8", a.Filename)
		message.WriteString("--" + boundary + "\r\n")
		message.WriteString(fmt.Sprintf("Content-Type: %s; name=\"%s\"\r\n", contentType, name))
		message.WriteString("Content-Transfer-Encoding: base64\r\n")
		message.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n\r\n", name))
		encoded := base64.StdEncoding.EncodeToString(a.Content)
		for len(encoded) > 76 {
			message.WriteString(encoded[:76] + "\r\n")
			encoded = encoded[76:]
		}
		message.WriteString(encoded + "\r\n")
	}
	message.WriteString("--" + boundary + "--\r\n")
	return message.Bytes(), nil
}

func (s *EmailService) isValidEmail(email string) bool {
	// Basic email validation
	if email == "" {
		return false
	}

	// Must contain @ symbol
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}

	// Local and domain parts must not be empty
	local, domain := parts[0], parts[1]
	if local == "" || domain == "" {
		return false
	}

	// Domain must contain at least one dot
	if !strings.Contains(domain, ".") {
		return false
	}

	// Basic length checks
	if len(email) > 254 || len(local) > 64 {
		return false
	}

	return true
}

func (s *EmailService) generateMessageID() string {
	// Simple message ID generation
	// In production, you might want to use a more sophisticated approach
	return fmt.Sprintf("%d@%s", time.Now().UnixNano(), s.smtpHost)
}
