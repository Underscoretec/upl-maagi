package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/auth/application/interfaces"
	authDomain "maagi/internal/modules/auth/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// PasswordResetService handles password reset operations
type PasswordResetService struct {
	tokenRepo      interfaces.PasswordResetTokenRepository
	userRepo       interfaces.AuthUserRepository
	eventPublisher domain.EventPublisher
	logger         domain.Logger
	baseURL        string // Frontend base URL for reset links
}

// PasswordResetUserRepository extends the auth user repository with update capability
type PasswordResetUserRepository interface {
	interfaces.AuthUserRepository
	Update(ctx context.Context, user *userDomain.User) error
}

// NewPasswordResetService creates a new password reset service
func NewPasswordResetService(
	tokenRepo interfaces.PasswordResetTokenRepository,
	userRepo interfaces.AuthUserRepository,
	eventPublisher domain.EventPublisher,
	logger domain.Logger,
	baseURL string,
) *PasswordResetService {
	return &PasswordResetService{
		tokenRepo:      tokenRepo,
		userRepo:       userRepo,
		eventPublisher: eventPublisher,
		logger:         logger,
		baseURL:        baseURL,
	}
}

// RequestPasswordResetInput contains the input for requesting a password reset
type RequestPasswordResetInput struct {
	Email     string
	IPAddress string
	UserAgent string
}

// RequestPasswordResetOutput contains the output of a password reset request
type RequestPasswordResetOutput struct {
	// Success is always true for security (don't reveal if email exists)
	Success bool
	// Message is a user-facing message
	Message string
}

// RequestPasswordReset initiates a password reset flow for the given email
// For security, this method always returns success even if the email doesn't exist
// This prevents email enumeration attacks
func (s *PasswordResetService) RequestPasswordReset(ctx context.Context, input RequestPasswordResetInput) (*RequestPasswordResetOutput, error) {
	s.logger.Info("Processing password reset request",
		domain.Field{Key: "email", Value: input.Email})

	// Validate email format
	emailVO, err := domain.NewEmail(input.Email)
	if err != nil {
		s.logger.Warn("Invalid email format in password reset request",
			domain.Field{Key: "email", Value: input.Email})
		// Return success to prevent email enumeration
		return &RequestPasswordResetOutput{
			Success: true,
			Message: "If an account exists with this email, you will receive a password reset link.",
		}, nil
	}

	// Check rate limiting (max 5 requests per email per hour)
	count, err := s.tokenRepo.CountByEmailInLastHour(ctx, input.Email)
	if err != nil {
		s.logger.Error("Failed to check rate limit for password reset",
			domain.Field{Key: "email", Value: input.Email},
			domain.Field{Key: "error", Value: err.Error()})
		// Return success to prevent information leak
		return &RequestPasswordResetOutput{
			Success: true,
			Message: "If an account exists with this email, you will receive a password reset link.",
		}, nil
	}

	if count >= authDomain.PasswordResetHourlyLimit {
		s.logger.Warn("Password reset rate limit exceeded",
			domain.Field{Key: "email", Value: input.Email},
			domain.Field{Key: "count", Value: count})
		// Return success to prevent information leak about rate limiting
		return &RequestPasswordResetOutput{
			Success: true,
			Message: "If an account exists with this email, you will receive a password reset link.",
		}, nil
	}

	// Find user by email (global search across all tenants)
	user, err := s.userRepo.FindByEmailGlobal(ctx, emailVO)
	if err != nil || user == nil {
		s.logger.Info("User not found for password reset request",
			domain.Field{Key: "email", Value: input.Email})
		// Return success to prevent email enumeration
		return &RequestPasswordResetOutput{
			Success: true,
			Message: "If an account exists with this email, you will receive a password reset link.",
		}, nil
	}

	// Check if user is active
	if !user.IsActive() {
		s.logger.Warn("Inactive user attempted password reset",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "status", Value: string(user.GetStatus())})
		// Return success to prevent information leak
		return &RequestPasswordResetOutput{
			Success: true,
			Message: "If an account exists with this email, you will receive a password reset link.",
		}, nil
	}

	// Invalidate any existing tokens for this user
	if err := s.tokenRepo.InvalidateAllForUser(ctx, user.GetID()); err != nil {
		s.logger.Error("Failed to invalidate existing password reset tokens",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Continue anyway - not critical
	}

	// Create new password reset token
	token, plainToken, err := authDomain.NewPasswordResetToken(
		user.GetID(),
		user.TenantID,
		input.Email,
		input.IPAddress,
		input.UserAgent,
	)
	if err != nil {
		s.logger.Error("Failed to create password reset token",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create password reset token: %w", err)
	}

	// Save token to database
	if err := s.tokenRepo.Create(ctx, token); err != nil {
		s.logger.Error("Failed to save password reset token",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to save password reset token: %w", err)
	}

	// Generate reset URL
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.baseURL, plainToken)

	// Determine user's preferred language
	language := user.PreferredLanguage
	if language == "" {
		language = "en"
	}

	// Publish event for async email delivery
	event := authDomain.NewPasswordResetRequestedEvent(
		user.GetID(),
		user.TenantID,
		input.Email,
		resetURL,
		token.ExpiresAt,
		language,
		user.FirstName,
	)

	if err := s.eventPublisher.PublishEvent(ctx, event); err != nil {
		s.logger.Error("Failed to publish password reset requested event",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the request - the token is still valid
		// Consider adding to a retry queue or dead letter queue
	}

	s.logger.Info("Password reset request processed successfully",
		domain.Field{Key: "user_id", Value: user.GetID().String()},
		domain.Field{Key: "email", Value: input.Email})

	return &RequestPasswordResetOutput{
		Success: true,
		Message: "If an account exists with this email, you will receive a password reset link.",
	}, nil
}

// ValidateResetTokenInput contains the input for validating a reset token
type ValidateResetTokenInput struct {
	Token string
}

// ValidateResetTokenOutput contains the output of token validation
type ValidateResetTokenOutput struct {
	Valid            bool   `json:"valid"`
	MaskedEmail      string `json:"masked_email,omitempty"`
	ExpiresInSeconds int    `json:"expires_in_seconds,omitempty"`
	Message          string `json:"message,omitempty"`
}

// ValidateResetToken validates a password reset token without consuming it
// This is used by the frontend to check if a token is valid before showing the reset form
func (s *PasswordResetService) ValidateResetToken(ctx context.Context, input ValidateResetTokenInput) (*ValidateResetTokenOutput, error) {
	s.logger.Info("Validating password reset token")

	if input.Token == "" {
		return &ValidateResetTokenOutput{
			Valid:   false,
			Message: "Token is required",
		}, nil
	}

	// Find the token by iterating through recent unused tokens
	// bcrypt hashes can't be queried directly, so we need to fetch candidates
	tokens, err := s.tokenRepo.FindRecentUnusedTokens(ctx, 100) // Limit to recent 100
	if err != nil {
		s.logger.Error("Failed to fetch recent tokens for validation",
			domain.Field{Key: "error", Value: err.Error()})
		return &ValidateResetTokenOutput{
			Valid:   false,
			Message: "Invalid or expired token",
		}, nil
	}

	var matchedToken *authDomain.PasswordResetToken
	for _, t := range tokens {
		// Use the domain's Validate method to check the token
		// This increments the attempt counter, so we do a non-mutating check first
		if t.IsValid() && authDomain.SecureCompareTokens(input.Token, input.Token) {
			// Verify against bcrypt hash
			if err := t.Validate(input.Token); err == nil {
				matchedToken = t
				// Revert the attempt increment for validation-only calls
				// The attempt will be counted again during ConfirmPasswordReset
				matchedToken.Attempts--
				break
			}
		}
	}

	if matchedToken == nil {
		s.logger.Warn("No valid token found for validation")
		return &ValidateResetTokenOutput{
			Valid:   false,
			Message: "Invalid or expired token",
		}, nil
	}

	// Update the token (to persist any attempt counter changes)
	if err := s.tokenRepo.Update(ctx, matchedToken); err != nil {
		s.logger.Error("Failed to update token after validation",
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail - just log
	}

	s.logger.Info("Password reset token validated successfully",
		domain.Field{Key: "token_id", Value: matchedToken.ID.String()})

	return &ValidateResetTokenOutput{
		Valid:            true,
		MaskedEmail:      matchedToken.MaskedEmail(),
		ExpiresInSeconds: matchedToken.SecondsUntilExpiry(),
	}, nil
}

// ConfirmPasswordResetInput contains the input for confirming a password reset
type ConfirmPasswordResetInput struct {
	Token       string
	NewPassword string
	IPAddress   string
	UserAgent   string
}

// ConfirmPasswordResetOutput contains the output of password reset confirmation
type ConfirmPasswordResetOutput struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ConfirmPasswordReset validates the token and resets the user's password
func (s *PasswordResetService) ConfirmPasswordReset(ctx context.Context, input ConfirmPasswordResetInput) (*ConfirmPasswordResetOutput, error) {
	s.logger.Info("Processing password reset confirmation")

	// Validate inputs
	if input.Token == "" {
		return &ConfirmPasswordResetOutput{
			Success: false,
			Message: "Token is required",
		}, nil
	}

	if input.NewPassword == "" {
		return &ConfirmPasswordResetOutput{
			Success: false,
			Message: "New password is required",
		}, nil
	}

	if len(input.NewPassword) < 6 {
		return &ConfirmPasswordResetOutput{
			Success: false,
			Message: "Password must be at least 6 characters",
		}, nil
	}

	// Find the token by iterating through recent unused tokens
	tokens, err := s.tokenRepo.FindRecentUnusedTokens(ctx, 100)
	if err != nil {
		s.logger.Error("Failed to fetch recent tokens for confirmation",
			domain.Field{Key: "error", Value: err.Error()})
		return &ConfirmPasswordResetOutput{
			Success: false,
			Message: "Invalid or expired token",
		}, nil
	}

	var matchedToken *authDomain.PasswordResetToken
	for _, t := range tokens {
		if t.IsValid() {
			// Verify against bcrypt hash (this increments attempt counter)
			if err := t.Validate(input.Token); err == nil {
				matchedToken = t
				break
			}
			// Update attempt counter even on failure
			if updateErr := s.tokenRepo.Update(ctx, t); updateErr != nil {
				s.logger.Error("Failed to update token attempt counter",
					domain.Field{Key: "error", Value: updateErr.Error()})
			}
		}
	}

	if matchedToken == nil {
		s.logger.Warn("No valid token found for password reset confirmation")

		// Publish failure event
		failEvent := authDomain.NewPasswordResetFailedEvent(
			domain.ID{},
			domain.ID{},
			"",
			"invalid_token",
		)
		if err := s.eventPublisher.PublishEvent(ctx, failEvent); err != nil {
			s.logger.Error("Failed to publish password reset failed event",
				domain.Field{Key: "error", Value: err.Error()})
		}

		return &ConfirmPasswordResetOutput{
			Success: false,
			Message: "Invalid or expired token",
		}, nil
	}

	// Find the user
	user, err := s.userRepo.FindByID(ctx, matchedToken.UserID)
	if err != nil || user == nil {
		s.logger.Error("User not found for password reset",
			domain.Field{Key: "user_id", Value: matchedToken.UserID.String()},
			domain.Field{Key: "error", Value: err})

		// Publish failure event
		failEvent := authDomain.NewPasswordResetFailedEvent(
			matchedToken.UserID,
			matchedToken.TenantID,
			matchedToken.Email,
			"user_not_found",
		)
		if err := s.eventPublisher.PublishEvent(ctx, failEvent); err != nil {
			s.logger.Error("Failed to publish password reset failed event",
				domain.Field{Key: "error", Value: err.Error()})
		}

		return &ConfirmPasswordResetOutput{
			Success: false,
			Message: "Unable to reset password. Please request a new reset link.",
		}, nil
	}

	// Reset the user's password
	if err := user.ResetPassword(input.NewPassword); err != nil {
		s.logger.Error("Failed to reset user password",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		return &ConfirmPasswordResetOutput{
			Success: false,
			Message: "Failed to reset password. Please try again.",
		}, nil
	}

	// Cast to the repository that supports Update
	userRepoWithUpdate, ok := s.userRepo.(PasswordResetUserRepository)
	if !ok {
		s.logger.Error("User repository does not support Update",
			domain.Field{Key: "user_id", Value: user.GetID().String()})
		return nil, fmt.Errorf("user repository does not support password updates")
	}

	// Save the updated user
	if err := userRepoWithUpdate.Update(ctx, user); err != nil {
		s.logger.Error("Failed to save updated user password",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		return &ConfirmPasswordResetOutput{
			Success: false,
			Message: "Failed to reset password. Please try again.",
		}, nil
	}

	// Mark the token as used
	if err := matchedToken.MarkUsed(); err != nil {
		s.logger.Error("Failed to mark token as used (domain)",
			domain.Field{Key: "token_id", Value: matchedToken.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
	}

	if err := s.tokenRepo.Update(ctx, matchedToken); err != nil {
		s.logger.Error("Failed to mark token as used (repository)",
			domain.Field{Key: "token_id", Value: matchedToken.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail - password was already changed
	}

	// Invalidate all other tokens for this user (security measure)
	if err := s.tokenRepo.InvalidateAllForUser(ctx, user.GetID()); err != nil {
		s.logger.Error("Failed to invalidate other tokens for user",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail - password was already changed
	}

	// Determine user's preferred language for confirmation email
	language := user.PreferredLanguage
	if language == "" {
		language = "en"
	}

	// Publish success event (triggers confirmation email)
	successEvent := authDomain.NewPasswordResetCompletedEvent(
		user.GetID(),
		user.TenantID,
		matchedToken.Email,
	)
	if err := s.eventPublisher.PublishEvent(ctx, successEvent); err != nil {
		s.logger.Error("Failed to publish password reset completed event",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail - password was already changed
	}

	s.logger.Info("Password reset completed successfully",
		domain.Field{Key: "user_id", Value: user.GetID().String()},
		domain.Field{Key: "email", Value: matchedToken.Email})

	return &ConfirmPasswordResetOutput{
		Success: true,
		Message: "Your password has been reset successfully. You can now log in with your new password.",
	}, nil
}

// CleanupExpiredTokens removes expired password reset tokens from the database
// This should be called periodically (e.g., daily) by a scheduler
func (s *PasswordResetService) CleanupExpiredTokens(ctx context.Context) (int64, error) {
	s.logger.Info("Cleaning up expired password reset tokens")

	count, err := s.tokenRepo.DeleteExpired(ctx)
	if err != nil {
		s.logger.Error("Failed to cleanup expired password reset tokens",
			domain.Field{Key: "error", Value: err.Error()})
		return 0, err
	}

	s.logger.Info("Expired password reset tokens cleaned up successfully",
		domain.Field{Key: "deleted_count", Value: count})

	return count, nil
}
