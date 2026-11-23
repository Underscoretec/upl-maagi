package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// ActivationCode represents a secure activation code for user account activation
type ActivationCode struct {
	domain.AggregateRoot
	UserEmail    domain.Email     `json:"user_email"`
	CodeHash     string           `json:"-"` // SHA-256 hash of the code
	TenantID     domain.ID        `json:"tenant_id"`
	ExpiresAt    time.Time        `json:"expires_at"`
	UsedAt       *time.Time       `json:"used_at,omitempty"`
	Status       ActivationStatus `json:"status"`
	AttemptCount int              `json:"attempt_count"`
	Metadata     domain.JSONMap   `json:"metadata"`
}

// ActivationStatus represents the status of an activation code
type ActivationStatus string

const (
	ActivationStatusActive    ActivationStatus = "active"
	ActivationStatusUsed      ActivationStatus = "used"
	ActivationStatusExpired   ActivationStatus = "expired"
	ActivationStatusRevoked   ActivationStatus = "revoked"
	ActivationStatusSuspended ActivationStatus = "suspended"
)

// Constants for activation code configuration
const (
	ActivationCodeLength     = 8              // 8 characters for user-friendly codes
	ActivationCodeExpiration = 24 * time.Hour // 24 hours expiration
	MaxActivationAttempts    = 5              // Maximum failed attempts before suspension
)

// NewActivationCode creates a new activation code for a user
func NewActivationCode(userEmail domain.Email, tenantID domain.ID) (*ActivationCode, string, error) {
	// Generate secure random activation code
	code, err := generateSecureCode()
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate activation code: %w", err)
	}

	// Hash the code for storage
	codeHash := hashCode(code)

	activationCode := &ActivationCode{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.ID{}),
		UserEmail:     userEmail,
		CodeHash:      codeHash,
		TenantID:      tenantID,
		ExpiresAt:     time.Now().Add(ActivationCodeExpiration),
		Status:        ActivationStatusActive,
		AttemptCount:  0,
		Metadata:      make(domain.JSONMap),
	}

	// Add domain event for activation code creation
	activationCode.AddEvent(NewActivationCodeCreatedEvent(
		activationCode.ID,
		tenantID,
		userEmail.String(),
		activationCode.ExpiresAt,
	))

	return activationCode, code, nil
}

// ValidateCode validates if the provided code matches this activation code
func (ac *ActivationCode) ValidateCode(providedCode string) error {
	// Check if code is still active
	if ac.Status != ActivationStatusActive {
		return domain.NewValidationError("activation_code", fmt.Sprintf("activation code is %s", ac.Status))
	}

	// Check if code has expired
	if time.Now().After(ac.ExpiresAt) {
		ac.Status = ActivationStatusExpired
		ac.AddEvent(NewActivationCodeExpiredEvent(ac.ID, ac.TenantID, ac.UserEmail.String()))
		return domain.NewValidationError("activation_code", "activation code has expired")
	}

	// Check if maximum attempts exceeded
	if ac.AttemptCount >= MaxActivationAttempts {
		ac.Status = ActivationStatusSuspended
		ac.AddEvent(NewActivationCodeSuspendedEvent(ac.ID, ac.TenantID, ac.UserEmail.String(), "maximum attempts exceeded"))
		return domain.NewValidationError("activation_code", "maximum activation attempts exceeded")
	}

	// Validate the code hash
	providedHash := hashCode(providedCode)
	if providedHash != ac.CodeHash {
		ac.AttemptCount++
		ac.AddEvent(NewActivationCodeAttemptFailedEvent(ac.ID, ac.TenantID, ac.UserEmail.String(), ac.AttemptCount))

		// Check if we've now reached the maximum attempts and suspend if so
		if ac.AttemptCount >= MaxActivationAttempts {
			ac.Status = ActivationStatusSuspended
			ac.AddEvent(NewActivationCodeSuspendedEvent(ac.ID, ac.TenantID, ac.UserEmail.String(), "maximum attempts exceeded"))
			return domain.NewValidationError("activation_code", "maximum activation attempts exceeded")
		}

		return domain.NewValidationError("activation_code", "invalid activation code")
	}

	return nil
}

// UseCode marks the activation code as used
func (ac *ActivationCode) UseCode() error {
	if ac.Status != ActivationStatusActive {
		return domain.NewValidationError("activation_code", fmt.Sprintf("activation code is %s", ac.Status))
	}

	if time.Now().After(ac.ExpiresAt) {
		ac.Status = ActivationStatusExpired
		ac.AddEvent(NewActivationCodeExpiredEvent(ac.ID, ac.TenantID, ac.UserEmail.String()))
		return domain.NewValidationError("activation_code", "activation code has expired")
	}

	now := time.Now()
	ac.Status = ActivationStatusUsed
	ac.UsedAt = &now

	ac.AddEvent(NewActivationCodeUsedEvent(ac.ID, ac.TenantID, ac.UserEmail.String()))

	return nil
}

// RevokeCode revokes the activation code
func (ac *ActivationCode) RevokeCode(reason string) {
	ac.Status = ActivationStatusRevoked
	if ac.Metadata == nil {
		ac.Metadata = make(domain.JSONMap)
	}
	ac.Metadata["revocation_reason"] = reason
	ac.Metadata["revoked_at"] = time.Now()

	ac.AddEvent(NewActivationCodeRevokedEvent(ac.ID, ac.TenantID, ac.UserEmail.String(), reason))
}

// IsExpired checks if the activation code has expired
func (ac *ActivationCode) IsExpired() bool {
	return time.Now().After(ac.ExpiresAt)
}

// IsUsable checks if the activation code can be used
func (ac *ActivationCode) IsUsable() bool {
	return ac.Status == ActivationStatusActive &&
		!ac.IsExpired() &&
		ac.AttemptCount < MaxActivationAttempts
}

// generateSecureCode generates a cryptographically secure activation code
func generateSecureCode() (string, error) {
	// Use a character set that avoids confusion (no 0, O, 1, I, etc.)
	const charset = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

	bytes := make([]byte, ActivationCodeLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	code := make([]byte, ActivationCodeLength)
	for i, b := range bytes {
		code[i] = charset[int(b)%len(charset)]
	}

	return string(code), nil
}

// hashCode creates a SHA-256 hash of the activation code
func hashCode(code string) string {
	hash := sha256.Sum256([]byte(code))
	return hex.EncodeToString(hash[:])
}

// HashCode exposes the hash function for external use (e.g., in services)
func HashCode(code string) string {
	return hashCode(code)
}

// FormatCodeForDisplay formats the activation code for user-friendly display
func FormatCodeForDisplay(code string) string {
	if len(code) != ActivationCodeLength {
		return code
	}
	// Format as XXXX-XXXX for better readability
	return fmt.Sprintf("%s-%s", code[:4], code[4:])
}

// CleanupExpiredCodes removes expired activation codes (to be called by cleanup service)
func (ac *ActivationCode) MarkAsExpiredIfNeeded() bool {
	if ac.Status == ActivationStatusActive && ac.IsExpired() {
		ac.Status = ActivationStatusExpired
		ac.AddEvent(NewActivationCodeExpiredEvent(ac.ID, ac.TenantID, ac.UserEmail.String()))
		return true
	}
	return false
}

// TableName returns the table name for GORM
func (ActivationCode) TableName() string {
	return "identity.activation_codes"
}
