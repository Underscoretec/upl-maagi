package domain

import (
	"crypto/rand"
	"encoding/base64"
	"time"

	"maagi/internal/shared/domain"
)

// MagicLink represents a passwordless authentication token
type MagicLink struct {
	ID        domain.ID    `json:"id"`
	TenantID  *domain.ID   `json:"tenant_id,omitempty"` // Nullable for new agency signups
	Email     domain.Email `json:"email"`
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
	UsedAt    *time.Time   `json:"used_at,omitempty"`
	UserAgent string       `json:"user_agent,omitempty"`
	IPAddress string       `json:"ip_address,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	CreatedBy domain.ID    `json:"created_by"`
	UpdatedBy domain.ID    `json:"updated_by"`
}

// TableName overrides the table name
func (MagicLink) TableName() string {
	return "identity.magic_links"
}

// NewMagicLink creates a new magic link with cryptographically secure token
// For new agency signups, tenantID can be empty (will be created during verification)
func NewMagicLink(email domain.Email, tenantID domain.ID, createdBy domain.ID) (*MagicLink, error) {
	if email.IsEmpty() {
		return nil, domain.NewValidationError("email", "email is required")
	}

	// Generate cryptographically secure token (64 bytes = 512 bits)
	token, err := generateSecureToken(64)
	if err != nil {
		return nil, domain.NewDomainError("token_generation_failed", "failed to generate secure token")
	}

	// tenant_id is optional for new agency signups - use pointer to allow NULL
	var tenantPtr *domain.ID
	if !tenantID.IsEmpty() {
		tenantPtr = &tenantID
	}

	link := &MagicLink{
		ID:        domain.NewID(),
		TenantID:  tenantPtr,
		Email:     email,
		Token:     token,
		ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		CreatedBy: createdBy,
		UpdatedBy: createdBy,
	}

	return link, nil
}

// Validate checks if magic link is valid and marks it as used
func (m *MagicLink) Validate() error {
	if m.IsExpired() {
		return domain.NewBusinessLogicError("magic_link_expired", "magic link has expired")
	}

	if m.IsUsed() {
		return domain.NewBusinessLogicError("magic_link_used", "magic link has already been used")
	}

	// Mark as used to prevent replay attacks
	now := time.Now().UTC()
	m.UsedAt = &now

	return nil
}

// IsExpired checks if the magic link has expired
func (m *MagicLink) IsExpired() bool {
	return time.Now().UTC().After(m.ExpiresAt)
}

// IsUsed checks if the magic link has been used
func (m *MagicLink) IsUsed() bool {
	return m.UsedAt != nil
}

// IsValid checks if the magic link is valid (not expired and not used)
func (m *MagicLink) IsValid() bool {
	return !m.IsExpired() && !m.IsUsed()
}

// SetMetadata sets user agent and IP address for audit trail
func (m *MagicLink) SetMetadata(userAgent, ipAddress string) {
	m.UserAgent = userAgent
	m.IPAddress = ipAddress
}

// generateSecureToken generates a cryptographically secure random token
func generateSecureToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}
