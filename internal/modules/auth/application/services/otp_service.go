package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"maagi/internal/modules/auth/application/interfaces"
	authDomain "maagi/internal/modules/auth/domain"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// OTPService handles OTP-based authentication operations
type OTPService struct {
	otpRepo     interfaces.OTPRepository
	userRepo    interfaces.UserRepository
	smsService  notificationInterfaces.SMSService
	authService *AuthenticationService
	logger      domain.Logger
}

// NewOTPService creates a new OTP service
func NewOTPService(
	otpRepo interfaces.OTPRepository,
	userRepo interfaces.UserRepository,
	smsService notificationInterfaces.SMSService,
	authService *AuthenticationService,
	logger domain.Logger,
) *OTPService {
	return &OTPService{
		otpRepo:     otpRepo,
		userRepo:    userRepo,
		smsService:  smsService,
		authService: authService,
		logger:      logger,
	}
}

// SendOTPRequest represents a request to send an OTP
type SendOTPRequest struct {
	PhoneNumber string                `json:"phone_number" validate:"required"`
	Purpose     authDomain.OTPPurpose `json:"purpose"`
	IPAddress   string                `json:"ip_address,omitempty"`
	UserAgent   string                `json:"user_agent,omitempty"`
}

// SendOTPResponse represents the response from sending an OTP
type SendOTPResponse struct {
	SessionID       string `json:"session_id"`
	ExpiresIn       int    `json:"expires_in"`       // Seconds until expiry
	ResendCooldown  int    `json:"resend_cooldown"`  // Seconds until resend allowed
	AttemptsAllowed int    `json:"attempts_allowed"` // Max verification attempts
}

// VerifyOTPRequest represents a request to verify an OTP
type VerifyOTPRequest struct {
	SessionID string `json:"session_id" validate:"required"`
	Code      string `json:"code" validate:"required,len=6"`
	IPAddress string `json:"ip_address,omitempty"`
	UserAgent string `json:"user_agent,omitempty"`
}

// VerifyOTPResponse represents the response from verifying an OTP
type VerifyOTPResponse struct {
	Success           bool        `json:"success"`
	User              interface{} `json:"user,omitempty"` // User data if authenticated
	AccessToken       string      `json:"access_token,omitempty"`
	RefreshToken      string      `json:"refresh_token,omitempty"`
	ExpiresIn         int64       `json:"expires_in,omitempty"`
	AttemptsRemaining int         `json:"attempts_remaining,omitempty"` // If failed
	Message           string      `json:"message,omitempty"`
}

// SendOTP generates and sends an OTP to the provided phone number
func (s *OTPService) SendOTP(ctx context.Context, req SendOTPRequest) (*SendOTPResponse, error) {
	s.logger.Info("Sending OTP",
		domain.Field{Key: "phone_number", Value: maskPhoneNumber(req.PhoneNumber)},
		domain.Field{Key: "purpose", Value: string(req.Purpose)})

	// Validate phone number format
	if err := validatePhoneNumber(req.PhoneNumber); err != nil {
		return nil, err
	}

	// Set default purpose if not provided
	if req.Purpose == "" {
		req.Purpose = authDomain.OTPPurposeLogin
	}

	// Check rate limiting: max OTPs per hour
	count, err := s.otpRepo.CountByPhoneInLastHour(ctx, req.PhoneNumber)
	if err != nil {
		s.logger.Error("Failed to check OTP rate limit",
			domain.Field{Key: "error", Value: err.Error()})
		return nil, domain.NewDomainError("rate_limit_check_failed", "failed to check rate limit")
	}

	if count >= int64(authDomain.OTPHourlyLimit) {
		s.logger.Warn("OTP rate limit exceeded",
			domain.Field{Key: "phone_number", Value: maskPhoneNumber(req.PhoneNumber)},
			domain.Field{Key: "count", Value: count})
		return nil, authDomain.ErrOTPRateLimited
	}

	// Check cooldown: if recent OTP exists, enforce resend cooldown
	latestOTP, err := s.otpRepo.FindLatestByPhone(ctx, req.PhoneNumber)
	if err == nil && latestOTP != nil {
		timeSinceCreation := time.Since(latestOTP.CreatedAt)
		if timeSinceCreation < authDomain.OTPResendCooldown {
			remainingCooldown := authDomain.OTPResendCooldown - timeSinceCreation
			s.logger.Warn("OTP cooldown active",
				domain.Field{Key: "phone_number", Value: maskPhoneNumber(req.PhoneNumber)},
				domain.Field{Key: "remaining_seconds", Value: int(remainingCooldown.Seconds())})
			return nil, authDomain.ErrOTPCooldownActive
		}
	}

	// Create new OTP
	otp, err := authDomain.NewOTP(req.PhoneNumber, req.Purpose, req.IPAddress, req.UserAgent)
	if err != nil {
		s.logger.Error("Failed to create OTP",
			domain.Field{Key: "error", Value: err.Error()})
		return nil, err
	}

	// Try to find user by phone to set tenant ID
	// Note: For new signups, tenant might not be set yet
	user, err := s.findUserByPhone(ctx, req.PhoneNumber)
	if err == nil && user != nil {
		otp.SetTenantID(user.TenantID)
	}

	// Save OTP to database
	if err := s.otpRepo.Create(ctx, otp); err != nil {
		s.logger.Error("Failed to save OTP",
			domain.Field{Key: "error", Value: err.Error()})
		return nil, domain.NewDomainError("otp_save_failed", "failed to save OTP")
	}

	// Send OTP via SMS
	smsMessage := fmt.Sprintf("Your MAAGI verification code is: %s. It expires in %d minutes.",
		otp.Code, authDomain.OTPExpirationMins)

	smsReq := notificationInterfaces.SMSRequest{
		To:      req.PhoneNumber,
		Message: smsMessage,
	}

	if s.smsService != nil {
		smsResp, err := s.smsService.SendSMS(ctx, smsReq)
		if err != nil {
			s.logger.Error("Failed to send OTP SMS",
				domain.Field{Key: "phone_number", Value: maskPhoneNumber(req.PhoneNumber)},
				domain.Field{Key: "error", Value: err.Error()})
			// Don't fail completely - OTP is saved, could be resent
			// In production, you might want to handle this differently
		} else {
			s.logger.Info("OTP SMS sent successfully",
				domain.Field{Key: "message_id", Value: smsResp.MessageID})
		}
	} else {
		// SMS service not configured - log for development
		s.logger.Warn("SMS service not configured - OTP code for development",
			domain.Field{Key: "code", Value: otp.Code},
			domain.Field{Key: "session_id", Value: otp.SessionID})
	}

	s.logger.Info("OTP sent successfully",
		domain.Field{Key: "phone_number", Value: maskPhoneNumber(req.PhoneNumber)},
		domain.Field{Key: "session_id", Value: otp.SessionID})

	return &SendOTPResponse{
		SessionID:       otp.SessionID,
		ExpiresIn:       otp.SecondsUntilExpiry(),
		ResendCooldown:  int(authDomain.OTPResendCooldown.Seconds()),
		AttemptsAllowed: otp.MaxAttempts,
	}, nil
}

// VerifyOTP verifies an OTP code and returns authentication result if successful
func (s *OTPService) VerifyOTP(ctx context.Context, req VerifyOTPRequest) (*VerifyOTPResponse, error) {
	s.logger.Info("Verifying OTP",
		domain.Field{Key: "session_id", Value: req.SessionID})

	// Find OTP by session ID
	otp, err := s.otpRepo.FindBySessionID(ctx, req.SessionID)
	if err != nil {
		s.logger.Warn("OTP not found",
			domain.Field{Key: "session_id", Value: req.SessionID},
			domain.Field{Key: "error", Value: err.Error()})
		return &VerifyOTPResponse{
			Success: false,
			Message: "Invalid or expired verification code",
		}, nil
	}

	// Validate the OTP code
	validationErr := otp.Validate(req.Code)

	// Always save the updated OTP (attempts counter)
	if err := s.otpRepo.Update(ctx, otp); err != nil {
		s.logger.Error("Failed to update OTP after validation",
			domain.Field{Key: "error", Value: err.Error()})
	}

	if validationErr != nil {
		s.logger.Warn("OTP validation failed",
			domain.Field{Key: "session_id", Value: req.SessionID},
			domain.Field{Key: "error", Value: validationErr.Error()},
			domain.Field{Key: "attempts", Value: otp.Attempts})

		// Return appropriate response based on error type
		attemptsRemaining := otp.AttemptsRemaining()

		switch validationErr {
		case authDomain.ErrOTPExpired:
			return &VerifyOTPResponse{
				Success: false,
				Message: "Verification code has expired. Please request a new one.",
			}, nil
		case authDomain.ErrOTPAlreadyUsed:
			return &VerifyOTPResponse{
				Success: false,
				Message: "Verification code has already been used.",
			}, nil
		case authDomain.ErrOTPMaxAttempts:
			return &VerifyOTPResponse{
				Success:           false,
				AttemptsRemaining: 0,
				Message:           "Maximum verification attempts exceeded. Please request a new code.",
			}, nil
		case authDomain.ErrOTPInvalidCode:
			return &VerifyOTPResponse{
				Success:           false,
				AttemptsRemaining: attemptsRemaining,
				Message:           fmt.Sprintf("Invalid code. %d attempts remaining.", attemptsRemaining),
			}, nil
		default:
			return &VerifyOTPResponse{
				Success: false,
				Message: "Verification failed. Please try again.",
			}, nil
		}
	}

	// OTP is valid - mark as used
	otp.MarkUsed()
	if err := s.otpRepo.Update(ctx, otp); err != nil {
		s.logger.Error("Failed to mark OTP as used",
			domain.Field{Key: "error", Value: err.Error()})
		// Continue - the OTP was valid
	}

	// Handle authentication based on purpose
	switch otp.Purpose {
	case authDomain.OTPPurposeLogin:
		return s.handleLoginOTP(ctx, otp)
	case authDomain.OTPPurposeVerification:
		return &VerifyOTPResponse{
			Success: true,
			Message: "Phone number verified successfully",
		}, nil
	case authDomain.OTPPurposePasswordReset:
		return &VerifyOTPResponse{
			Success: true,
			Message: "Verification successful. You can now reset your password.",
		}, nil
	default:
		return &VerifyOTPResponse{
			Success: true,
			Message: "Verification successful",
		}, nil
	}
}

// ResendOTP resends an OTP for an existing session
func (s *OTPService) ResendOTP(ctx context.Context, sessionID string, ipAddress string, userAgent string) (*SendOTPResponse, error) {
	s.logger.Info("Resending OTP",
		domain.Field{Key: "session_id", Value: sessionID})

	// Find the original OTP to get the phone number
	originalOTP, err := s.otpRepo.FindBySessionID(ctx, sessionID)
	if err != nil {
		s.logger.Warn("Original OTP not found for resend",
			domain.Field{Key: "session_id", Value: sessionID})
		return nil, domain.NewNotFoundError("OTP session", sessionID)
	}

	// Create new OTP request with the same phone number
	return s.SendOTP(ctx, SendOTPRequest{
		PhoneNumber: originalOTP.PhoneNumber,
		Purpose:     originalOTP.Purpose,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
	})
}

// handleLoginOTP handles the login flow after successful OTP verification
func (s *OTPService) handleLoginOTP(ctx context.Context, otp *authDomain.OTP) (*VerifyOTPResponse, error) {
	// Find user by phone number
	user, err := s.findUserByPhone(ctx, otp.PhoneNumber)
	if err != nil || user == nil {
		s.logger.Info("User not found for phone login - may need registration",
			domain.Field{Key: "phone_number", Value: maskPhoneNumber(otp.PhoneNumber)})
		return &VerifyOTPResponse{
			Success: true,
			Message: "Phone verified. No account found - please complete registration.",
		}, nil
	}

	// Check if user is active
	if !user.IsActive() {
		s.logger.Warn("Inactive user attempted OTP login",
			domain.Field{Key: "user_id", Value: user.GetID().String()})
		return &VerifyOTPResponse{
			Success: false,
			Message: "Account is not active. Please contact support.",
		}, nil
	}

	// Generate authentication tokens
	accessToken, refreshToken, err := s.authService.generateTokens(user)
	if err != nil {
		s.logger.Error("Failed to generate tokens for OTP login",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		if errors.Is(err, ErrPortalNotAvailable) {
			return nil, err
		}
		return nil, domain.NewDomainError("token_generation_failed", "failed to generate authentication tokens")
	}

	// Record login
	user.RecordLogin()
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("Failed to update last login for OTP auth",
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail authentication for this
	}
	s.authService.activateOnboardingTenant(ctx, user.GetTenantID())

	s.logger.Info("OTP authentication successful",
		domain.Field{Key: "user_id", Value: user.GetID().String()},
		domain.Field{Key: "phone_number", Value: maskPhoneNumber(otp.PhoneNumber)})

	// Build user data for response
	userData := map[string]interface{}{
		"id":         user.GetID().String(),
		"email":      user.GetEmail().String(),
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"tenant_id":  user.TenantID.String(),
		"status":     user.GetStatus(),
		"roles":      user.GetRoleNames(),
		"ui_profile": user.GetUIProfile(),
	}

	if role := user.GetPrimaryRole(); role != nil {
		userData["primary_role"] = role.Name
	}

	return &VerifyOTPResponse{
		Success:      true,
		User:         userData,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.authService.jwtExpiry.Seconds()),
		Message:      "Login successful",
	}, nil
}

// findUserByPhone finds a user by phone number across all tenants
func (s *OTPService) findUserByPhone(ctx context.Context, phoneNumber string) (*userDomain.User, error) {
	// This would need a FindByPhone method on the user repository
	// For now, return nil to indicate not found
	// TODO: Implement FindByPhone in UserRepository
	return nil, domain.NewNotFoundError("user", phoneNumber)
}

// CleanupExpiredOTPs removes expired OTPs from the database
func (s *OTPService) CleanupExpiredOTPs(ctx context.Context) (int64, error) {
	s.logger.Info("Cleaning up expired OTPs")

	count, err := s.otpRepo.DeleteExpired(ctx)
	if err != nil {
		s.logger.Error("Failed to cleanup expired OTPs",
			domain.Field{Key: "error", Value: err.Error()})
		return 0, err
	}

	s.logger.Info("Expired OTPs cleaned up",
		domain.Field{Key: "count", Value: count})
	return count, nil
}

// validatePhoneNumber validates phone number format
func validatePhoneNumber(phoneNumber string) error {
	if phoneNumber == "" {
		return domain.NewValidationError("phone_number", "phone number is required")
	}

	// Basic validation: should start with + and have at least 10 digits
	if len(phoneNumber) < 10 {
		return domain.NewValidationError("phone_number", "phone number must have at least 10 digits")
	}

	// E.164 format validation (basic)
	if phoneNumber[0] == '+' {
		if len(phoneNumber) < 11 || len(phoneNumber) > 16 {
			return domain.NewValidationError("phone_number", "invalid phone number format")
		}
	}

	return nil
}

// maskPhoneNumber masks a phone number for logging (shows last 4 digits)
func maskPhoneNumber(phoneNumber string) string {
	if len(phoneNumber) <= 4 {
		return "****"
	}
	return "***" + phoneNumber[len(phoneNumber)-4:]
}
