package email

import (
	"context"
	"fmt"
	"os"
	"time"

	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// getSupportEmail returns the support email from SUPPORT_EMAIL env var, falling back to default
func getSupportEmail() string {
	if email := os.Getenv("SUPPORT_EMAIL"); email != "" {
		return email
	}
	return "support@maagi.com"
}

// UserRepository interface for user operations needed by email service
type UserRepository interface {
	FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error)
	FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error)
}

// TeamInvitationEmailService implements the TeamInvitationEmailService interface
type TeamInvitationEmailService struct {
	emailService notificationInterfaces.EmailService
	userRepo     UserRepository
	logger       domain.Logger
	baseURL      string
}

// NewTeamInvitationEmailService creates a new team invitation email service
func NewTeamInvitationEmailService(
	emailService notificationInterfaces.EmailService,
	userRepo UserRepository,
	logger domain.Logger,
	baseURL string,
) *TeamInvitationEmailService {
	return &TeamInvitationEmailService{
		emailService: emailService,
		userRepo:     userRepo,
		logger:       logger,
		baseURL:      baseURL,
	}
}

// SendInvitationEmail sends a team invitation email to the user with i18n support
// Language resolution priority: explicit locale > user's preferred language > "en"
func (s *TeamInvitationEmailService) SendInvitationEmail(ctx context.Context, email, invitationURL, inviterName, agencyName, roleName, locale string) error {
	s.logger.Info("Sending team invitation email",
		domain.Field{Key: "email", Value: email},
		domain.Field{Key: "inviter", Value: inviterName},
		domain.Field{Key: "role", Value: roleName},
		domain.Field{Key: "locale", Value: locale})

	// Use explicit locale if provided, otherwise try to determine from user profile
	language := locale
	if language == "" {
		language = s.determineUserLanguage(ctx, email)
	}

	// Calculate expiration time
	expirationTime := time.Now().Add(7 * 24 * time.Hour)

	// Localize role name and date for the target language
	localizedRoleName := localizeRoleName(roleName, language)
	localizedExpiry := localizeDate(expirationTime, language)

	// Prepare template data
	templateData := map[string]interface{}{
		"InvitationURL": invitationURL,
		"InviterName":   inviterName,
		"AgencyName":    agencyName,
		"RoleName":      localizedRoleName,
		"ExpiresAt":     localizedExpiry,
		"ExpiresIn":     localizeExpiresIn(language),
		"SupportEmail":  getSupportEmail(),
		"CurrentYear":   time.Now().Year(),
	}

	// Get localized subject
	subject := s.getLocalizedSubject(language, inviterName, agencyName)

	// Send via centralized email service with i18n support
	_, err := s.emailService.SendLocalizedTemplatedEmail(
		ctx,
		"team_invitation", // Base template ID
		language,          // "en" or "fr"
		subject,
		email,
		templateData,
	)

	if err != nil {
		s.logger.Error("Failed to send team invitation email",
			domain.Field{Key: "email", Value: email},
			domain.Field{Key: "language", Value: language},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to send email: %w", err)
	}

	s.logger.Info("Team invitation email sent successfully",
		domain.Field{Key: "email", Value: email},
		domain.Field{Key: "language", Value: language})

	return nil
}

// determineUserLanguage determines the user's preferred language for email communication
func (s *TeamInvitationEmailService) determineUserLanguage(ctx context.Context, email string) string {
	// Try to find user by email (check if user already exists)
	emailVO, err := domain.NewEmail(email)
	if err != nil {
		s.logger.Warn("Invalid email format for language detection, using default",
			domain.Field{Key: "email", Value: email})
		return "en"
	}

	// Try to get user from database globally (user might not have a tenant yet for invitations)
	user, err := s.userRepo.FindByEmailGlobal(ctx, emailVO)
	if err == nil && user.PreferredLanguage != "" {
		s.logger.Info("Using user's preferred language",
			domain.Field{Key: "email", Value: email},
			domain.Field{Key: "language", Value: user.PreferredLanguage})
		return user.PreferredLanguage
	}

	// Default to English if user not found or no preference set
	s.logger.Info("No user language preference found, using default",
		domain.Field{Key: "email", Value: email})
	return "en"
}

// getLocalizedSubject returns the localized email subject based on language
func (s *TeamInvitationEmailService) getLocalizedSubject(language, inviterName, agencyName string) string {
	if language == "fr" {
		return fmt.Sprintf("%s vous a invité à rejoindre %s sur MAAGI", inviterName, agencyName)
	}
	return fmt.Sprintf("%s invited you to join %s on MAAGI", inviterName, agencyName)
}

// localizeRoleName translates an English role display name to the target language
func localizeRoleName(roleName, language string) string {
	if language != "fr" {
		return roleName
	}

	frenchRoles := map[string]string{
		"Property Owner":         "Propriétaire",
		"Platform Administrator": "Administrateur de plateforme",
		"Agency Administrator":   "Administrateur d'agence",
		"Agency Manager":         "Gestionnaire d'agence",
		"Property Manager":       "Gestionnaire immobilier",
		"Finance Manager":        "Gestionnaire financier",
		"Maintenance Manager":    "Gestionnaire de maintenance",
		"Leasing Agent":          "Agent de location",
		"Service Provider":       "Prestataire de services",
		"Renter":                 "Locataire",
		"Tenant":                 "Locataire",
		"Vendor":                 "Fournisseur",
	}

	if fr, ok := frenchRoles[roleName]; ok {
		return fr
	}
	return roleName
}

// localizeDate formats a date in the target language
func localizeDate(t time.Time, language string) string {
	if language != "fr" {
		return t.Format("January 2, 2006")
	}

	frenchMonths := map[time.Month]string{
		time.January:   "janvier",
		time.February:  "février",
		time.March:     "mars",
		time.April:     "avril",
		time.May:       "mai",
		time.June:      "juin",
		time.July:      "juillet",
		time.August:    "août",
		time.September: "septembre",
		time.October:   "octobre",
		time.November:  "novembre",
		time.December:  "décembre",
	}

	return fmt.Sprintf("%d %s %d", t.Day(), frenchMonths[t.Month()], t.Year())
}

// localizeExpiresIn returns the "expires in" duration text in the target language
func localizeExpiresIn(language string) string {
	if language == "fr" {
		return "7 jours"
	}
	return "7 days"
}
