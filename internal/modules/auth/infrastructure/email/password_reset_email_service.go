package email

import (
	"context"
	"fmt"
	"time"

	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// PasswordResetUserRepository interface for user operations needed by email service
type PasswordResetUserRepository interface {
	FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error)
	FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error)
}

// PasswordResetEmailService handles sending password reset emails
type PasswordResetEmailService struct {
	emailService notificationInterfaces.EmailService
	userRepo     PasswordResetUserRepository
	logger       domain.Logger
	baseURL      string
}

// NewPasswordResetEmailService creates a new password reset email service
func NewPasswordResetEmailService(
	emailService notificationInterfaces.EmailService,
	userRepo PasswordResetUserRepository,
	logger domain.Logger,
	baseURL string,
) *PasswordResetEmailService {
	return &PasswordResetEmailService{
		emailService: emailService,
		userRepo:     userRepo,
		logger:       logger,
		baseURL:      baseURL,
	}
}

// SendPasswordResetEmail sends a password reset email to the user with i18n support
func (s *PasswordResetEmailService) SendPasswordResetEmail(
	ctx context.Context,
	email string,
	resetURL string,
	expiresAt time.Time,
	firstName string,
	language string,
) error {
	s.logger.Info("Sending password reset email",
		domain.Field{Key: "email", Value: email},
		domain.Field{Key: "language", Value: language})

	// If language not provided, determine from user preferences
	if language == "" {
		language = s.determineUserLanguage(ctx, email)
	}

	// Calculate remaining time
	remainingMinutes := int(time.Until(expiresAt).Minutes())
	if remainingMinutes < 1 {
		remainingMinutes = 1
	}

	// Prepare template data
	templateData := map[string]interface{}{
		"ResetURL":       resetURL,
		"FirstName":      firstName,
		"ExpiresAt":      expiresAt.Format("15:04 MST"),
		"ExpiresIn":      fmt.Sprintf("%d minutes", remainingMinutes),
		"ExpiresInHours": "1 hour",
		"SupportEmail":   getSupportEmail(),
		"CurrentYear":    time.Now().Year(),
	}

	// Get localized subject
	subject := s.getLocalizedSubject(language)

	// Send via centralized email service with i18n support
	_, err := s.emailService.SendLocalizedTemplatedEmail(
		ctx,
		"password_reset", // Base template ID
		language,         // "en" or "fr"
		subject,
		email,
		templateData,
	)

	if err != nil {
		s.logger.Error("Failed to send password reset email",
			domain.Field{Key: "email", Value: email},
			domain.Field{Key: "language", Value: language},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to send password reset email: %w", err)
	}

	s.logger.Info("Password reset email sent successfully",
		domain.Field{Key: "email", Value: email},
		domain.Field{Key: "language", Value: language})

	return nil
}

// SendPasswordResetConfirmationEmail sends a confirmation email after password has been reset
func (s *PasswordResetEmailService) SendPasswordResetConfirmationEmail(
	ctx context.Context,
	email string,
	firstName string,
	language string,
) error {
	s.logger.Info("Sending password reset confirmation email",
		domain.Field{Key: "email", Value: email})

	// If language not provided, determine from user preferences
	if language == "" {
		language = s.determineUserLanguage(ctx, email)
	}

	// Prepare template data
	templateData := map[string]interface{}{
		"FirstName":    firstName,
		"SupportEmail": getSupportEmail(),
		"CurrentYear":  time.Now().Year(),
		"LoginURL":     fmt.Sprintf("%s/login", s.baseURL),
	}

	// Get localized subject
	subject := s.getLocalizedConfirmationSubject(language)

	// Send via centralized email service with i18n support
	_, err := s.emailService.SendLocalizedTemplatedEmail(
		ctx,
		"password_reset_confirmation", // Base template ID
		language,                      // "en" or "fr"
		subject,
		email,
		templateData,
	)

	if err != nil {
		s.logger.Error("Failed to send password reset confirmation email",
			domain.Field{Key: "email", Value: email},
			domain.Field{Key: "language", Value: language},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to send password reset confirmation email: %w", err)
	}

	s.logger.Info("Password reset confirmation email sent successfully",
		domain.Field{Key: "email", Value: email},
		domain.Field{Key: "language", Value: language})

	return nil
}

// determineUserLanguage determines the user's preferred language for email communication
func (s *PasswordResetEmailService) determineUserLanguage(ctx context.Context, email string) string {
	// Try to find user by email
	emailVO, err := domain.NewEmail(email)
	if err != nil {
		s.logger.Warn("Invalid email format for language detection, using default",
			domain.Field{Key: "email", Value: email})
		return "en"
	}

	// Try to get user from database globally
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

// getLocalizedSubject returns the localized email subject for password reset request
func (s *PasswordResetEmailService) getLocalizedSubject(language string) string {
	subjects := map[string]string{
		"en": "Reset Your MAAGI Password",
		"fr": "Réinitialisez votre mot de passe MAAGI",
	}

	subject, exists := subjects[language]
	if !exists {
		return subjects["en"] // Fallback to English
	}
	return subject
}

// getLocalizedConfirmationSubject returns the localized email subject for password reset confirmation
func (s *PasswordResetEmailService) getLocalizedConfirmationSubject(language string) string {
	subjects := map[string]string{
		"en": "Your MAAGI Password Has Been Reset",
		"fr": "Votre mot de passe MAAGI a été réinitialisé",
	}

	subject, exists := subjects[language]
	if !exists {
		return subjects["en"] // Fallback to English
	}
	return subject
}
