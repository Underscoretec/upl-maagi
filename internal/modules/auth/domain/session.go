package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Session represents a user session
type Session struct {
	domain.Entity
	UserID       domain.ID `json:"user_id"`
	SessionID    string    `json:"session_id"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	IsActive     bool      `json:"is_active"`
	UserAgent    string    `json:"user_agent,omitempty"`
	IPAddress    string    `json:"ip_address,omitempty"`
	LastUsedAt   time.Time `json:"last_used_at"`
}

// NewSession creates a new session
func NewSession(userID domain.ID, sessionID, refreshToken string, expiresAt time.Time) (*Session, error) {
	if sessionID == "" {
		return nil, domain.NewValidationError("session_id", "session ID is required")
	}

	if refreshToken == "" {
		return nil, domain.NewValidationError("refresh_token", "refresh token is required")
	}

	if expiresAt.Before(time.Now()) {
		return nil, domain.NewValidationError("expires_at", "expiration time must be in the future")
	}

	session := &Session{
		Entity: domain.Entity{
			ID: domain.NewID(),
		},
		UserID:       userID,
		SessionID:    sessionID,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
		IsActive:     true,
		LastUsedAt:   time.Now().UTC(),
	}

	return session, nil
}

// IsExpired returns true if the session has expired
func (s *Session) IsExpired() bool {
	return time.Now().UTC().After(s.ExpiresAt)
}

// IsValid returns true if the session is valid (active and not expired)
func (s *Session) IsValid() bool {
	return s.IsActive && !s.IsExpired()
}

// Use updates the last used time and returns error if session is invalid
func (s *Session) Use() error {
	if !s.IsValid() {
		if s.IsExpired() {
			return domain.NewDomainError("session_expired", "session has expired")
		}
		return domain.NewDomainError("session_inactive", "session is inactive")
	}

	s.LastUsedAt = time.Now().UTC()
	return nil
}

// Revoke revokes the session
func (s *Session) Revoke() {
	s.IsActive = false
}

// ExtendExpiration extends the session expiration time
func (s *Session) ExtendExpiration(duration time.Duration) error {
	if !s.IsActive {
		return domain.NewDomainError("session_inactive", "cannot extend inactive session")
	}

	newExpiration := time.Now().UTC().Add(duration)
	s.ExpiresAt = newExpiration

	return nil
}

// UpdateMetadata updates session metadata
func (s *Session) UpdateMetadata(userAgent, ipAddress string) {
	s.UserAgent = userAgent
	s.IPAddress = ipAddress
	s.LastUsedAt = time.Now().UTC()
}

// TableName returns the table name for GORM
func (Session) TableName() string {
	return "identity.sessions"
}
