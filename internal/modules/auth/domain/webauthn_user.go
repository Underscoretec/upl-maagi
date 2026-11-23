package domain

import (
	"github.com/go-webauthn/webauthn/webauthn"

	"maagi/internal/shared/domain"
)

// WebAuthnUser implements the webauthn.User interface required by the go-webauthn library
// It wraps user information needed for WebAuthn registration and authentication
type WebAuthnUser struct {
	ID          domain.ID           // User's unique identifier
	TenantID    domain.ID           // Tenant/organization ID
	Email       string              // Email address (used as username)
	DisplayName string              // Human-readable display name
	Credentials []PasskeyCredential // User's registered passkey credentials
}

// Compile-time check that WebAuthnUser implements webauthn.User
var _ webauthn.User = (*WebAuthnUser)(nil)

// NewWebAuthnUser creates a new WebAuthn user wrapper
func NewWebAuthnUser(id domain.ID, tenantID domain.ID, email string, displayName string) *WebAuthnUser {
	if displayName == "" {
		displayName = email
	}

	return &WebAuthnUser{
		ID:          id,
		TenantID:    tenantID,
		Email:       email,
		DisplayName: displayName,
		Credentials: []PasskeyCredential{},
	}
}

// NewWebAuthnUserForRegistration creates a WebAuthn user for new user registration
// Used during invitation acceptance when the user doesn't exist yet
func NewWebAuthnUserForRegistration(email string, firstName string, lastName string) *WebAuthnUser {
	displayName := email
	if firstName != "" || lastName != "" {
		displayName = firstName
		if lastName != "" {
			if displayName != "" {
				displayName += " "
			}
			displayName += lastName
		}
	}

	return &WebAuthnUser{
		ID:          domain.NewID(), // Generate temporary ID for registration
		Email:       email,
		DisplayName: displayName,
		Credentials: []PasskeyCredential{},
	}
}

// NewWebAuthnUserWithID creates a WebAuthn user with a specific user ID
// Used for authenticated registration where the user already exists
func NewWebAuthnUserWithID(id domain.ID, email string, firstName string, lastName string) *WebAuthnUser {
	displayName := email
	if firstName != "" || lastName != "" {
		displayName = firstName
		if lastName != "" {
			if displayName != "" {
				displayName += " "
			}
			displayName += lastName
		}
	}

	return &WebAuthnUser{
		ID:          id,
		Email:       email,
		DisplayName: displayName,
		Credentials: []PasskeyCredential{},
	}
}

// WebAuthnID returns the user's ID as bytes
// This is the unique identifier for the user in WebAuthn operations
func (u *WebAuthnUser) WebAuthnID() []byte {
	uuid := u.ID.UUID()
	return uuid[:]
}

// WebAuthnName returns the user's email address
// This is the human-readable identifier (usually email or username)
func (u *WebAuthnUser) WebAuthnName() string {
	return u.Email
}

// WebAuthnDisplayName returns the user's display name
// This is the human-readable name shown to the user during authentication
func (u *WebAuthnUser) WebAuthnDisplayName() string {
	return u.DisplayName
}

// WebAuthnCredentials returns all registered credentials for the user
// This is used during authentication to validate against registered passkeys
func (u *WebAuthnUser) WebAuthnCredentials() []webauthn.Credential {
	creds := make([]webauthn.Credential, 0, len(u.Credentials))
	for _, c := range u.Credentials {
		if c.IsActive {
			creds = append(creds, c.ToWebAuthnCredential())
		}
	}
	return creds
}

// WebAuthnIcon returns an icon URL for the user
// This is optional and we return empty string (not used in modern WebAuthn)
func (u *WebAuthnUser) WebAuthnIcon() string {
	return ""
}

// AddCredential adds a passkey credential to the user
func (u *WebAuthnUser) AddCredential(credential PasskeyCredential) {
	u.Credentials = append(u.Credentials, credential)
}

// HasCredentials returns true if the user has at least one active credential
func (u *WebAuthnUser) HasCredentials() bool {
	for _, c := range u.Credentials {
		if c.IsActive {
			return true
		}
	}
	return false
}

// GetActiveCredentialCount returns the number of active credentials
func (u *WebAuthnUser) GetActiveCredentialCount() int {
	count := 0
	for _, c := range u.Credentials {
		if c.IsActive {
			count++
		}
	}
	return count
}

// FindCredentialByID finds a credential by its WebAuthn credential ID
func (u *WebAuthnUser) FindCredentialByID(credentialID []byte) *PasskeyCredential {
	for i := range u.Credentials {
		if bytesEqual(u.Credentials[i].CredentialID, credentialID) {
			return &u.Credentials[i]
		}
	}
	return nil
}

// bytesEqual compares two byte slices for equality
func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
