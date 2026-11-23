package adapters

import (
	"context"
	"fmt"
	"time"

	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	rentalServices "maagi/internal/modules/rental/application/services"
)

// RenterInvitationEmailAdapter adapts the notification EmailService to the
// RenterInvitationEmailService interface used by the renter invitation service.
// Uses HTML templates (renter_invitation_en / renter_invitation_fr) loaded by the email service.
type RenterInvitationEmailAdapter struct {
	emailService notificationInterfaces.EmailService
}

// NewRenterInvitationEmailAdapter creates a new adapter.
func NewRenterInvitationEmailAdapter(emailService notificationInterfaces.EmailService) rentalServices.RenterInvitationEmailService {
	return &RenterInvitationEmailAdapter{emailService: emailService}
}

// SendRenterInvitationEmail sends a localized HTML renter portal invitation email.
// Uses the renter_invitation_{locale} template registered in the email service.
func (a *RenterInvitationEmailAdapter) SendRenterInvitationEmail(ctx context.Context, email, invitationURL, renterName, agencyName, locale string) error {
	if locale == "" {
		locale = "en"
	}
	if agencyName == "" {
		agencyName = "MAAGI"
	}

	subject := a.getSubject(locale, agencyName)
	expiresIn := "7 days"
	if locale == "fr" {
		expiresIn = "7 jours"
	}

	templateData := map[string]interface{}{
		"InvitationURL": invitationURL,
		"RenterName":    renterName,
		"AgencyName":    agencyName,
		"ExpiresIn":     expiresIn,
		"SupportEmail":  "support@maagi.com",
		"CurrentYear":   time.Now().Year(),
	}

	_, err := a.emailService.SendLocalizedTemplatedEmail(
		ctx,
		"renter_invitation", // Base template ID — service appends _en or _fr
		locale,
		subject,
		email,
		templateData,
	)
	return err
}

func (a *RenterInvitationEmailAdapter) getSubject(locale, agencyName string) string {
	switch locale {
	case "fr":
		return fmt.Sprintf("Vous êtes invité(e) au portail locataire %s", agencyName)
	default:
		return fmt.Sprintf("You're invited to the %s Renter Portal", agencyName)
	}
}
