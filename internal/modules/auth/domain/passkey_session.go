package domain

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"maagi/internal/shared/domain"
)

// PasskeyOperation defines the type of passkey operation
type PasskeyOperation string

const (
	PasskeyOperationRegistration PasskeyOperation = "registration"
	PasskeyOperationLogin        PasskeyOperation = "login"
)

// PasskeySession stores temporary WebAuthn session data for registration/login challenges
type PasskeySession struct {
	ID       domain.ID  `json:"id"`
	UserID   *domain.ID `json:"user_id,omitempty"`   // Nullable during registration
	Email    string     `json:"email,omitempty"`     // Used during invitation registration
	TenantID *domain.ID `json:"tenant_id,omitempty"` // Nullable during invitation registration

	// Challenge data (base64url encoded string from WebAuthn library)
	Challenge   string         `json:"challenge"`
	SessionData domain.JSONMap `json:"session_data"` // Serialized webauthn.SessionData

	// Operation context
	Operation       PasskeyOperation `json:"operation"`
	InvitationToken string           `json:"invitation_token,omitempty"`
	FirstName       string           `json:"first_name,omitempty"`
	LastName        string           `json:"last_name,omitempty"`

	// Expiration
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName overrides the table name
func (PasskeySession) TableName() string {
	return "identity.passkey_sessions"
}

// Errors for passkey session operations
var (
	ErrSessionExpired  = errors.New("passkey session has expired")
	ErrSessionNotFound = errors.New("passkey session not found")
	ErrInvalidSession  = errors.New("invalid passkey session data")
)

// Default session duration (5 minutes)
const DefaultPasskeySessionDuration = 5 * time.Minute

// NewPasskeySessionForRegistration creates a new session for passkey registration during invitation acceptance
func NewPasskeySessionForRegistration(
	sessionData *webauthn.SessionData,
	email string,
	invitationToken string,
	firstName string,
	lastName string,
) (*PasskeySession, error) {
	if sessionData == nil {
		return nil, domain.NewValidationError("session_data", "session data is required")
	}
	if email == "" {
		return nil, domain.NewValidationError("email", "email is required for registration")
	}
	if invitationToken == "" {
		return nil, domain.NewValidationError("invitation_token", "invitation token is required")
	}

	serialized, err := serializeSessionData(sessionData)
	if err != nil {
		return nil, domain.NewDomainError("serialization_failed", "failed to serialize session data")
	}

	return &PasskeySession{
		ID:              domain.NewID(),
		Email:           email,
		Challenge:       sessionData.Challenge,
		SessionData:     serialized,
		Operation:       PasskeyOperationRegistration,
		InvitationToken: invitationToken,
		FirstName:       firstName,
		LastName:        lastName,
		ExpiresAt:       time.Now().UTC().Add(DefaultPasskeySessionDuration),
		CreatedAt:       time.Now().UTC(),
	}, nil
}

// NewPasskeySessionForAuthenticatedRegistration creates a new session for passkey registration for already authenticated users
func NewPasskeySessionForAuthenticatedRegistration(
	sessionData *webauthn.SessionData,
	userID domain.ID,
	tenantID domain.ID,
	email string,
	firstName string,
	lastName string,
) (*PasskeySession, error) {
	if sessionData == nil {
		return nil, domain.NewValidationError("session_data", "session data is required")
	}
	if userID.IsEmpty() {
		return nil, domain.NewValidationError("user_id", "user ID is required for authenticated registration")
	}
	if email == "" {
		return nil, domain.NewValidationError("email", "email is required for registration")
	}

	serialized, err := serializeSessionData(sessionData)
	if err != nil {
		return nil, domain.NewDomainError("serialization_failed", "failed to serialize session data")
	}

	tenantPtr := &tenantID
	if tenantID.IsEmpty() {
		tenantPtr = nil
	}

	return &PasskeySession{
		ID:          domain.NewID(),
		UserID:      &userID,
		TenantID:    tenantPtr,
		Email:       email,
		Challenge:   sessionData.Challenge,
		SessionData: serialized,
		Operation:   PasskeyOperationRegistration,
		FirstName:   firstName,
		LastName:    lastName,
		ExpiresAt:   time.Now().UTC().Add(DefaultPasskeySessionDuration),
		CreatedAt:   time.Now().UTC(),
	}, nil
}

// NewPasskeySessionForLogin creates a new session for passkey login
func NewPasskeySessionForLogin(
	userID domain.ID,
	tenantID domain.ID,
	sessionData *webauthn.SessionData,
) (*PasskeySession, error) {
	if userID.IsEmpty() {
		return nil, domain.NewValidationError("user_id", "user ID is required for login")
	}
	if sessionData == nil {
		return nil, domain.NewValidationError("session_data", "session data is required")
	}

	serialized, err := serializeSessionData(sessionData)
	if err != nil {
		return nil, domain.NewDomainError("serialization_failed", "failed to serialize session data")
	}

	tenantPtr := &tenantID
	if tenantID.IsEmpty() {
		tenantPtr = nil
	}

	return &PasskeySession{
		ID:          domain.NewID(),
		UserID:      &userID,
		TenantID:    tenantPtr,
		Challenge:   sessionData.Challenge,
		SessionData: serialized,
		Operation:   PasskeyOperationLogin,
		ExpiresAt:   time.Now().UTC().Add(DefaultPasskeySessionDuration),
		CreatedAt:   time.Now().UTC(),
	}, nil
}

// NewPasskeySessionForDiscoverableLogin creates a new session for discoverable credentials login
// This is used when no email is provided and the authenticator will provide the user handle
func NewPasskeySessionForDiscoverableLogin(
	sessionData *webauthn.SessionData,
) (*PasskeySession, error) {
	if sessionData == nil {
		return nil, domain.NewValidationError("session_data", "session data is required")
	}

	serialized, err := serializeSessionData(sessionData)
	if err != nil {
		return nil, domain.NewDomainError("serialization_failed", "failed to serialize session data")
	}

	return &PasskeySession{
		ID:          domain.NewID(),
		UserID:      nil, // No user ID for discoverable login - will be determined from credential
		TenantID:    nil, // No tenant ID either
		Challenge:   sessionData.Challenge,
		SessionData: serialized,
		Operation:   PasskeyOperationLogin,
		ExpiresAt:   time.Now().UTC().Add(DefaultPasskeySessionDuration),
		CreatedAt:   time.Now().UTC(),
	}, nil
}

// GetSessionData deserializes the WebAuthn session data
func (s *PasskeySession) GetSessionData() (*webauthn.SessionData, error) {
	if s.SessionData == nil {
		return nil, ErrInvalidSession
	}

	// Convert JSONMap back to bytes
	jsonBytes, err := json.Marshal(s.SessionData)
	if err != nil {
		return nil, ErrInvalidSession
	}

	var sessionData webauthn.SessionData
	if err := json.Unmarshal(jsonBytes, &sessionData); err != nil {
		return nil, ErrInvalidSession
	}

	return &sessionData, nil
}

// IsExpired checks if the session has expired
func (s *PasskeySession) IsExpired() bool {
	return time.Now().UTC().After(s.ExpiresAt)
}

// IsValid checks if the session is valid (not expired)
func (s *PasskeySession) IsValid() bool {
	return !s.IsExpired()
}

// Validate checks if the session is valid and returns an error if not
func (s *PasskeySession) Validate() error {
	if s.IsExpired() {
		return ErrSessionExpired
	}
	return nil
}

// IsRegistration returns true if this is a registration session
func (s *PasskeySession) IsRegistration() bool {
	return s.Operation == PasskeyOperationRegistration
}

// IsLogin returns true if this is a login session
func (s *PasskeySession) IsLogin() bool {
	return s.Operation == PasskeyOperationLogin
}

// IsDiscoverableLogin returns true if this is a discoverable credentials login session
// (i.e., no user ID was known at session creation time)
func (s *PasskeySession) IsDiscoverableLogin() bool {
	return s.Operation == PasskeyOperationLogin && s.UserID == nil
}

// GetDisplayName returns a display name for the user
func (s *PasskeySession) GetDisplayName() string {
	if s.FirstName != "" && s.LastName != "" {
		return s.FirstName + " " + s.LastName
	}
	if s.FirstName != "" {
		return s.FirstName
	}
	return s.Email
}

// serializeSessionData converts webauthn.SessionData to a JSONMap for storage
func serializeSessionData(sessionData *webauthn.SessionData) (domain.JSONMap, error) {
	// Serialize to JSON bytes first
	jsonBytes, err := json.Marshal(sessionData)
	if err != nil {
		return nil, err
	}

	// Unmarshal into a generic map
	var result domain.JSONMap
	if err := json.Unmarshal(jsonBytes, &result); err != nil {
		return nil, err
	}

	return result, nil
}
