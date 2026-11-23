package domain

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"maagi/internal/shared/domain"
)

// Password Reset Token Configuration constants
const (
	PasswordResetTokenLength     = 32            // 32 bytes = 256 bits of entropy
	PasswordResetTokenExpiration = 1 * time.Hour // 1 hour expiration
	PasswordResetMaxAttempts     = 10            // Max validation attempts per token
	PasswordResetHourlyLimit     = 5             // Max reset requests per email per hour
)

// Password Reset Token error types
var (
	ErrPasswordResetTokenExpired     = errors.New("password reset token has expired")
	ErrPasswordResetTokenUsed        = errors.New("password reset token has already been used")
	ErrPasswordResetTokenInvalid     = errors.New("invalid password reset token")
	ErrPasswordResetTokenMaxAttempts = errors.New("maximum validation attempts exceeded")
	ErrPasswordResetTokenRateLimited = errors.New("too many password reset requests, please wait")
)

// PasswordResetToken represents a secure token for password reset functionality
type PasswordResetToken struct {
	ID          domain.ID  `json:"id"`
	TenantID    domain.ID  `json:"tenant_id"`
	UserID      domain.ID  `json:"user_id"`
	TokenHash   string     `json:"-"`     // bcrypt hash of token (never expose)
	Email       string     `json:"email"` // Email at time of request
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
func (PasswordResetToken) TableName() string {
	return "identity.password_reset_tokens"
}

// NewPasswordResetToken creates a new password reset token with a cryptographically secure token
// Returns the token entity and the plain text token (to be sent via email)
func NewPasswordResetToken(userID, tenantID domain.ID, email string, ipAddress, userAgent string) (*PasswordResetToken, string, error) {
	if userID.IsEmpty() {
		return nil, "", domain.NewValidationError("user_id", "user ID is required")
	}

	if tenantID.IsEmpty() {
		return nil, "", domain.NewValidationError("tenant_id", "tenant ID is required")
	}

	if email == "" {
		return nil, "", domain.NewValidationError("email", "email is required")
	}

	// Generate cryptographically secure token
	plainToken, err := generatePasswordResetToken(PasswordResetTokenLength)
	if err != nil {
		return nil, "", domain.NewDomainError("token_generation_failed", "failed to generate secure token")
	}

	// Hash the token for storage (using bcrypt for secure one-way hashing)
	tokenHash, err := hashPasswordResetToken(plainToken)
	if err != nil {
		return nil, "", domain.NewDomainError("token_hash_failed", "failed to hash token")
	}

	token := &PasswordResetToken{
		ID:          domain.NewID(),
		TenantID:    tenantID,
		UserID:      userID,
		TokenHash:   tokenHash,
		Email:       email,
		ExpiresAt:   time.Now().UTC().Add(PasswordResetTokenExpiration),
		Attempts:    0,
		MaxAttempts: PasswordResetMaxAttempts,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	return token, plainToken, nil
}

// Validate checks if the provided plain token matches and the reset token is still valid
// It increments the attempt counter regardless of success/failure
func (t *PasswordResetToken) Validate(plainToken string) error {
	// Check if already used
	if t.IsUsed() {
		return ErrPasswordResetTokenUsed
	}

	// Check expiration
	if t.IsExpired() {
		return ErrPasswordResetTokenExpired
	}

	// Check max attempts
	if t.Attempts >= t.MaxAttempts {
		return ErrPasswordResetTokenMaxAttempts
	}

	// Increment attempts before validation (to prevent timing attacks)
	t.Attempts++
	t.UpdatedAt = time.Now().UTC()

	// Verify the token against the stored hash
	if !verifyPasswordResetToken(plainToken, t.TokenHash) {
		return ErrPasswordResetTokenInvalid
	}

	return nil
}

// MarkUsed marks the token as used (consumed)
func (t *PasswordResetToken) MarkUsed() error {
	if t.IsUsed() {
		return ErrPasswordResetTokenUsed
	}

	now := time.Now().UTC()
	t.UsedAt = &now
	t.UpdatedAt = now

	return nil
}

// IsExpired checks if the token has expired
func (t *PasswordResetToken) IsExpired() bool {
	return time.Now().UTC().After(t.ExpiresAt)
}

// IsUsed checks if the token has been used
func (t *PasswordResetToken) IsUsed() bool {
	return t.UsedAt != nil
}

// IsValid checks if the token is valid (not expired, not used, attempts not exceeded)
func (t *PasswordResetToken) IsValid() bool {
	return !t.IsExpired() && !t.IsUsed() && t.Attempts < t.MaxAttempts
}

// AttemptsRemaining returns the number of remaining validation attempts
func (t *PasswordResetToken) AttemptsRemaining() int {
	remaining := t.MaxAttempts - t.Attempts
	if remaining < 0 {
		return 0
	}
	return remaining
}

// SecondsUntilExpiry returns seconds until token expires
func (t *PasswordResetToken) SecondsUntilExpiry() int {
	remaining := time.Until(t.ExpiresAt).Seconds()
	if remaining < 0 {
		return 0
	}
	return int(remaining)
}

// MaskedEmail returns a masked version of the email for display purposes
// e.g., "user@example.com" becomes "u***@example.com"
func (t *PasswordResetToken) MaskedEmail() string {
	return maskEmail(t.Email)
}

// generatePasswordResetToken generates a cryptographically secure random token
func generatePasswordResetToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	// Use URL-safe base64 encoding for safe use in URLs
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// hashPasswordResetToken creates a bcrypt hash of the token for secure storage
func hashPasswordResetToken(plainToken string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainToken), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// verifyPasswordResetToken verifies a plain token against a bcrypt hash
func verifyPasswordResetToken(plainToken, tokenHash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(tokenHash), []byte(plainToken))
	return err == nil
}

// maskEmail masks an email address for privacy
// "user@example.com" -> "u***@example.com"
// "ab@example.com" -> "a***@example.com"
func maskEmail(email string) string {
	if email == "" {
		return ""
	}

	atIndex := -1
	for i, c := range email {
		if c == '@' {
			atIndex = i
			break
		}
	}

	if atIndex <= 0 {
		return "***"
	}

	// Keep first character, mask the rest before @
	localPart := email[:atIndex]
	domainPart := email[atIndex:]

	if len(localPart) <= 1 {
		return localPart + "***" + domainPart
	}

	return string(localPart[0]) + "***" + domainPart
}

// SecureCompareTokens performs constant-time comparison of two tokens
// This is used when comparing tokens in memory (not against bcrypt hash)
func SecureCompareTokens(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
