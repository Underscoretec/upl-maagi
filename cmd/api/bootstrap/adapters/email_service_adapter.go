package adapters

import (
	"context"
	"fmt"

	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	userServices "maagi/internal/modules/user/application/services"
)

// UserEmailServiceAdapter adapts the Notification module's EmailService
// to implement the User module's EmailService interface
//
// This adapter bridges the interface mismatch between:
// - Notification module: comprehensive EmailService with SendTemplatedEmail, SendLocalizedTemplatedEmail, etc.
// - User module: simple EmailService with SendActivationEmail method
type UserEmailServiceAdapter struct {
	notificationEmailService notificationInterfaces.EmailService
	frontendBaseURL          string
}

// NewUserEmailServiceAdapter creates a new adapter for user email service
func NewUserEmailServiceAdapter(notificationEmailService notificationInterfaces.EmailService, frontendBaseURL string) userServices.EmailService {
	return &UserEmailServiceAdapter{
		notificationEmailService: notificationEmailService,
		frontendBaseURL:          frontendBaseURL,
	}
}

// SendActivationEmail implements userServices.EmailService interface
// It adapts the call to use the notification module's SendLocalizedTemplatedEmail method
func (a *UserEmailServiceAdapter) SendActivationEmail(
	ctx context.Context,
	email, activationCode, tenantName, firstName, lastName, locale string,
) error {
	// Use the notification service's templated email method
	// Template ID for activation emails - matches "registration_activation_en/fr" in email_service.go
	templateID := "registration_activation"

	// Build subject based on locale
	subject := fmt.Sprintf("Welcome to %s - Activate Your Account", tenantName)
	if locale == "fr" {
		subject = fmt.Sprintf("Bienvenue chez %s - Activez votre compte", tenantName)
	}

	// Build activation URL (frontend activation page)
	activationURL := fmt.Sprintf("%s/activate?email=%s&code=%s", a.frontendBaseURL, email, activationCode)

	// Prepare template data - matches fields expected by registration_activation template
	templateData := map[string]interface{}{
		"FirstName":        firstName,
		"LastName":         lastName,
		"OrganizationName": tenantName,
		"ActivationCode":   activationCode,
		"ActivationURL":    activationURL,
		"Email":            email,
		"PlanType":         "Starter", // Default plan type for display
	}

	// Send the localized templated email
	response, err := a.notificationEmailService.SendLocalizedTemplatedEmail(
		ctx,
		templateID,
		locale,
		subject,
		email,
		templateData,
	)

	if err != nil {
		return fmt.Errorf("failed to send activation email via notification service: %w", err)
	}

	_ = response // response logged by notification service internally
	return nil
}
