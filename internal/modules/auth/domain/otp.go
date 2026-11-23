package domain

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// OTP Configuration constants
const (
	OTPCodeLength     = 6
	OTPExpirationMins = 10
	OTPMaxAttempts    = 5
	OTPResendCooldown = 60 * time.Second
	OTPHourlyLimit    = 3
)

// OTP error types
var (
	ErrOTPExpired        = errors.New("OTP has expired")
	ErrOTPAlreadyUsed    = errors.New("OTP has already been used")
	ErrOTPMaxAttempts    = errors.New("maximum verification attempts exceeded")
	ErrOTPInvalidCode    = errors.New("invalid OTP code")
	ErrOTPRateLimited    = errors.New("too many OTP requests, please wait")
	ErrOTPCooldownActive = errors.New("please wait before requesting another code")
)

// OTPPurpose represents the purpose of an OTP
type OTPPurpose string

const (
	OTPPurposeLogin         OTPPurpose = "login"
	OTPPurposeVerification  OTPPurpose = "verification"
	OTPPurposePasswordReset OTPPurpose = "password_reset"
)

// OTP represents a one-time password for phone-based authentication
type OTP struct {
	ID          domain.ID  `json:"id"`
	TenantID    *domain.ID `json:"tenant_id,omitempty"` // Nullable for new signups
	PhoneNumber string     `json:"phone_number"`
	Code        string     `json:"code"`
	SessionID   string     `json:"session_id"`
	Purpose     OTPPurpose `json:"purpose"`
	ExpiresAt   time.Time  `json:"expires_at"`
	UsedAt      *time.Time `json:"used_at,omitempty"`
	Attempts    int        `json:"attempts"`
	MaxAttempts int        `json:"max_attempts"`
	IPAddress   string     `json:"ip_address,omitempty"`
	UserAgent   string     `json:"user_agent,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName overrides the table name
func (OTP) TableName() string {
	return "identity.otp_codes"
}

// NewOTP creates a new OTP entity with a cryptographically secure code
func NewOTP(phoneNumber string, purpose OTPPurpose, ipAddress, userAgent string) (*OTP, error) {
	if phoneNumber == "" {
		return nil, domain.NewValidationError("phone_number", "phone number is required")
	}

	// Generate cryptographically secure 6-digit code
	code, err := generateSecureOTPCode(OTPCodeLength)
	if err != nil {
		return nil, domain.NewDomainError("code_generation_failed", "failed to generate OTP code")
	}

	// Generate unique session ID
	sessionID, err := generateOTPSessionID()
	if err != nil {
		return nil, domain.NewDomainError("session_generation_failed", "failed to generate session ID")
	}

	return &OTP{
		ID:          domain.NewID(),
		PhoneNumber: phoneNumber,
		Code:        code,
		SessionID:   sessionID,
		Purpose:     purpose,
		ExpiresAt:   time.Now().UTC().Add(OTPExpirationMins * time.Minute),
		Attempts:    0,
		MaxAttempts: OTPMaxAttempts,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}, nil
}

// Validate checks if the provided code matches and OTP is still valid
// It increments the attempt counter regardless of success/failure
func (o *OTP) Validate(code string) error {
	// Check if already used
	if o.IsUsed() {
		return ErrOTPAlreadyUsed
	}

	// Check expiration
	if o.IsExpired() {
		return ErrOTPExpired
	}

	// Check max attempts
	if o.Attempts >= o.MaxAttempts {
		return ErrOTPMaxAttempts
	}

	// Increment attempts before validation (to prevent timing attacks)
	o.Attempts++
	o.UpdatedAt = time.Now().UTC()

	// Constant-time comparison to prevent timing attacks
	if !secureCompareOTP(o.Code, code) {
		return ErrOTPInvalidCode
	}

	return nil
}

// MarkUsed marks the OTP as used
func (o *OTP) MarkUsed() {
	now := time.Now().UTC()
	o.UsedAt = &now
	o.UpdatedAt = now
}

// IsExpired checks if the OTP has expired
func (o *OTP) IsExpired() bool {
	return time.Now().UTC().After(o.ExpiresAt)
}

// IsUsed checks if the OTP has been used
func (o *OTP) IsUsed() bool {
	return o.UsedAt != nil
}

// IsValid checks if the OTP is valid (not expired and not used)
func (o *OTP) IsValid() bool {
	return !o.IsExpired() && !o.IsUsed() && o.Attempts < o.MaxAttempts
}

// AttemptsRemaining returns the number of remaining attempts
func (o *OTP) AttemptsRemaining() int {
	remaining := o.MaxAttempts - o.Attempts
	if remaining < 0 {
		return 0
	}
	return remaining
}

// SecondsUntilExpiry returns seconds until OTP expires
func (o *OTP) SecondsUntilExpiry() int {
	remaining := time.Until(o.ExpiresAt).Seconds()
	if remaining < 0 {
		return 0
	}
	return int(remaining)
}

// SetTenantID sets the tenant ID (used when user is found)
func (o *OTP) SetTenantID(tenantID domain.ID) {
	if !tenantID.IsEmpty() {
		o.TenantID = &tenantID
	}
}

// generateSecureOTPCode generates a cryptographically secure numeric code
func generateSecureOTPCode(length int) (string, error) {
	const digits = "0123456789"
	code := make([]byte, length)

	for i := 0; i < length; i++ {
		b := make([]byte, 1)
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		code[i] = digits[int(b[0])%len(digits)]
	}

	return string(code), nil
}

// generateOTPSessionID generates a unique session identifier
func generateOTPSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("otp_%x", b), nil
}

// secureCompareOTP performs constant-time string comparison to prevent timing attacks
func secureCompareOTP(a, b string) bool {
	// Ensure same length comparison
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
