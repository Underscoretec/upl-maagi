package email

import (
	"bytes"
	"context"
	"fmt"
	"net/smtp"
	"time"

	"maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/shared/domain"
)

// SendEmail sends an email
func (s *EmailService) SendEmail(ctx context.Context, req interfaces.EmailRequest) (*interfaces.EmailResponse, error) {
	// Validate request
	if err := s.validateEmailRequest(req); err != nil {
		return nil, err
	}

	// Prepare message
	message, err := s.prepareMessage(req)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare email message: %w", err)
	}

	// Send email
	// Only use auth if credentials are provided (Mailhog doesn't need auth)
	var auth smtp.Auth
	if s.smtpUsername != "" && s.smtpPassword != "" {
		auth = smtp.PlainAuth("", s.smtpUsername, s.smtpPassword, s.smtpHost)
	}
	addr := s.smtpHost + ":" + s.smtpPort

	startTime := time.Now()
	err = smtp.SendMail(addr, auth, s.fromEmail, []string{req.To}, message)
	deliveryTime := time.Since(startTime)

	if err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to send email",
				domain.Field{Key: "to", Value: req.To},
				domain.Field{Key: "subject", Value: req.Subject},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return nil, fmt.Errorf("failed to send email: %w", err)
	}

	response := &interfaces.EmailResponse{
		MessageID:    s.generateMessageID(),
		Status:       "sent",
		DeliveryTime: deliveryTime,
		Provider:     "smtp",
	}

	if s.logger != nil {
		s.logger.Info("Email sent successfully",
			domain.Field{Key: "to", Value: req.To},
			domain.Field{Key: "subject", Value: req.Subject},
			domain.Field{Key: "message_id", Value: response.MessageID},
			domain.Field{Key: "delivery_time", Value: deliveryTime.String()})
	}

	return response, nil
}

// SendBulkEmail sends multiple emails
func (s *EmailService) SendBulkEmail(ctx context.Context, requests []interfaces.EmailRequest) ([]*interfaces.EmailResponse, error) {
	responses := make([]*interfaces.EmailResponse, 0, len(requests))

	if s.logger != nil {
		s.logger.Info("Starting bulk email send",
			domain.Field{Key: "count", Value: len(requests)})
	}

	for i, req := range requests {
		resp, err := s.SendEmail(ctx, req)
		if err != nil {
			// Create failed response
			resp = &interfaces.EmailResponse{
				MessageID: s.generateMessageID(),
				Status:    "failed",
				Error:     err.Error(),
				Provider:  "smtp",
			}
		}
		responses = append(responses, resp)

		// Add small delay between emails to avoid overwhelming SMTP server
		if i < len(requests)-1 {
			time.Sleep(100 * time.Millisecond)
		}
	}

	if s.logger != nil {
		successCount := 0
		for _, resp := range responses {
			if resp.Status == "sent" {
				successCount++
			}
		}
		s.logger.Info("Bulk email send completed",
			domain.Field{Key: "total", Value: len(requests)},
			domain.Field{Key: "successful", Value: successCount},
			domain.Field{Key: "failed", Value: len(requests) - successCount})
	}

	return responses, nil
}

// SendTemplatedEmail sends an email using a template
func (s *EmailService) SendTemplatedEmail(ctx context.Context, req interfaces.TemplatedEmailRequest) (*interfaces.EmailResponse, error) {
	// Get template
	tmpl, exists := s.templates[req.TemplateID]
	if !exists {
		return nil, fmt.Errorf("template not found: %s", req.TemplateID)
	}

	// Execute template
	var bodyBuf bytes.Buffer
	if err := tmpl.Execute(&bodyBuf, req.Data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	// Create email request
	emailReq := interfaces.EmailRequest{
		To:      req.To,
		Subject: req.Subject,
		Body:    bodyBuf.String(),
		IsHTML:  req.IsHTML,
	}

	return s.SendEmail(ctx, emailReq)
}

// SendLocalizedTemplatedEmail sends an email using a template with language selection
func (s *EmailService) SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*interfaces.EmailResponse, error) {
	return s.SendLocalizedTemplatedEmailWithAttachments(ctx, baseTemplateID, language, subject, to, data, nil)
}

// SendLocalizedTemplatedEmailWithAttachments is SendLocalizedTemplatedEmail
// with files attached (e.g. a receipt PDF).
func (s *EmailService) SendLocalizedTemplatedEmailWithAttachments(ctx context.Context, baseTemplateID, language, subject, to string, data map[string]interface{}, attachments []interfaces.Attachment) (*interfaces.EmailResponse, error) {
	// Determine template ID based on language (default to 'en' if not 'fr')
	templateID := baseTemplateID + "_en"
	if language == "fr" {
		templateID = baseTemplateID + "_fr"
	}

	// Get template
	tmpl, exists := s.templates[templateID]
	if !exists {
		// Fallback to English template
		templateID = baseTemplateID + "_en"
		tmpl, exists = s.templates[templateID]
		if !exists {
			return nil, fmt.Errorf("template not found: %s (tried both languages)", baseTemplateID)
		}
		if s.logger != nil {
			s.logger.Warn("Template not found for language, using English fallback",
				domain.Field{Key: "base_template", Value: baseTemplateID},
				domain.Field{Key: "language", Value: language})
		}
	}

	// Execute template
	var bodyBuf bytes.Buffer
	if err := tmpl.Execute(&bodyBuf, data); err != nil {
		return nil, fmt.Errorf("failed to execute template %s: %w", templateID, err)
	}

	// Create email request
	emailReq := interfaces.EmailRequest{
		To:          to,
		Subject:     subject,
		Body:        bodyBuf.String(),
		IsHTML:      true,
		Attachments: attachments,
	}

	return s.SendEmail(ctx, emailReq)
}

// GetDeliveryStatus gets the delivery status of an email (simplified implementation)
func (s *EmailService) GetDeliveryStatus(ctx context.Context, messageID string) (*interfaces.EmailDeliveryStatus, error) {
	// In a real implementation, you would query the email provider's API
	// For SMTP, this is limited - we'll return a basic status
	return &interfaces.EmailDeliveryStatus{
		MessageID: messageID,
		Status:    "delivered", // Simplified - SMTP doesn't provide delivery confirmation
		Timestamp: time.Now(),
	}, nil
}

// ValidateEmail validates an email address (basic validation)
func (s *EmailService) ValidateEmail(ctx context.Context, email string) (*interfaces.EmailValidation, error) {
	validation := &interfaces.EmailValidation{
		Email:   email,
		IsValid: s.isValidEmail(email),
	}

	if !validation.IsValid {
		validation.Error = "Invalid email format"
	}

	return validation, nil
}
