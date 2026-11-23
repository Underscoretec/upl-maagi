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

// MagicLinkEmailService implements the EmailService interface for magic link emails
type MagicLinkEmailService struct {
	emailService notificationInterfaces.EmailService
	userRepo     UserRepository
	logger       domain.Logger
	baseURL      string
}

// NewMagicLinkEmailService creates a new magic link email service
func NewMagicLinkEmailService(
	emailService notificationInterfaces.EmailService,
	userRepo UserRepository,
	logger domain.Logger,
	baseURL string,
) *MagicLinkEmailService {
	return &MagicLinkEmailService{
		emailService: emailService,
		userRepo:     userRepo,
		logger:       logger,
		baseURL:      baseURL,
	}
}

// SendMagicLinkEmail sends a magic link email to the user with i18n support
func (s *MagicLinkEmailService) SendMagicLinkEmail(ctx context.Context, email, magicLinkURL string) error {
	s.logger.Info("Sending magic link email",
		domain.Field{Key: "email", Value: email})

	// Determine user's preferred language
	language := s.determineUserLanguage(ctx, email)

	// Calculate expiration time
	expirationTime := time.Now().Add(15 * time.Minute)

	// Prepare template data
	templateData := map[string]interface{}{
		"MagicLinkURL": magicLinkURL,
		"ExpiresAt":    expirationTime.Format("15:04 MST"),
		"ExpiresIn":    "15 minutes",
		"SupportEmail": getSupportEmail(),
		"CurrentYear":  time.Now().Year(),
	}

	// Get localized subject
	subject := s.getLocalizedSubject(language)

	// Send via centralized email service with i18n support
	_, err := s.emailService.SendLocalizedTemplatedEmail(
		ctx,
		"magic_link",  // Base template ID
		language,      // "en" or "fr"
		subject,
		email,
		templateData,
	)

	if err != nil {
		s.logger.Error("Failed to send magic link email",
			domain.Field{Key: "email", Value: email},
			domain.Field{Key: "language", Value: language},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to send email: %w", err)
	}

	s.logger.Info("Magic link email sent successfully",
		domain.Field{Key: "email", Value: email},
		domain.Field{Key: "language", Value: language})

	return nil
}

// determineUserLanguage determines the user's preferred language for email communication
func (s *MagicLinkEmailService) determineUserLanguage(ctx context.Context, email string) string {
	// Try to find user by email (without tenant ID for magic link flow)
	emailVO, err := domain.NewEmail(email)
	if err != nil {
		s.logger.Warn("Invalid email format for language detection, using default",
			domain.Field{Key: "email", Value: email})
		return "en"
	}

	// Try to get user from database globally (since magic links don't have tenant context yet)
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
func (s *MagicLinkEmailService) getLocalizedSubject(language string) string {
	subjects := map[string]string{
		"en": "Your Magic Link to Access MAAGI",
		"fr": "Votre lien magique pour accéder à MAAGI",
	}

	subject, exists := subjects[language]
	if !exists {
		return subjects["en"] // Fallback to English
	}
	return subject
}
