package services

import (
	"context"

	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
)

// EmailServiceAdapter adapts the notification email service to the tenant email service interface
type EmailServiceAdapter struct {
	emailService interface {
		SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*notificationInterfaces.EmailResponse, error)
	}
}

// NewEmailServiceAdapter creates a new email service adapter
func NewEmailServiceAdapter(emailService interface {
	SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*notificationInterfaces.EmailResponse, error)
}) *EmailServiceAdapter {
	return &EmailServiceAdapter{
		emailService: emailService,
	}
}

// SendLocalizedTemplatedEmail sends a localized templated email
func (a *EmailServiceAdapter) SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*EmailResponse, error) {
	resp, err := a.emailService.SendLocalizedTemplatedEmail(ctx, baseTemplateID, language, subject, to, data)
	if err != nil {
		return nil, err
	}

	// Convert response
	return &EmailResponse{
		MessageID:    resp.MessageID,
		Status:       resp.Status,
		DeliveryTime: resp.DeliveryTime,
	}, nil
}