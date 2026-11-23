package domain

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"maagi/internal/shared/domain"
)

// PasskeyCredential represents a WebAuthn credential stored for a user
type PasskeyCredential struct {
	ID       domain.ID `json:"id"`
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`

	// WebAuthn credential data (stored as raw bytes)
	CredentialID    []byte `json:"credential_id"`
	PublicKey       []byte `json:"public_key"`
	AttestationType string `json:"attestation_type"`

	// Transport methods stored as JSON array
	Transport domain.JSONMap `json:"transport"`

	// Security counter for detecting cloned authenticators
	SignCount    uint32 `json:"sign_count"`
	AAGUID       []byte `json:"aaguid,omitempty"`
	CloneWarning bool   `json:"clone_warning"`

	// WebAuthn Level 2 backup flags (BE/BS)
	BackupEligible bool `json:"backup_eligible"`
	BackupState    bool `json:"backup_state"`

	// User-friendly identification
	Name string `json:"name,omitempty"`

	// Timestamps
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`

	// Audit fields
	CreatedBy *domain.ID `json:"created_by,omitempty"`
	UpdatedBy *domain.ID `json:"updated_by,omitempty"`

	// Status
	IsActive bool `json:"is_active"`
}

// TableName overrides the table name
func (PasskeyCredential) TableName() string {
	return "identity.passkey_credentials"
}

// Errors for passkey operations
var (
	ErrPossibleClonedAuthenticator = errors.New("possible cloned authenticator detected: sign count decreased")
	ErrCredentialNotFound          = errors.New("passkey credential not found")
	ErrCredentialInactive          = errors.New("passkey credential is inactive")
	ErrInvalidCredential           = errors.New("invalid passkey credential data")
)

// NewPasskeyCredential creates a new passkey credential from WebAuthn registration
func NewPasskeyCredential(
	userID domain.ID,
	tenantID domain.ID,
	credential *webauthn.Credential,
	name string,
) (*PasskeyCredential, error) {
	if userID.IsEmpty() {
		return nil, domain.NewValidationError("user_id", "user ID is required")
	}
	if tenantID.IsEmpty() {
		return nil, domain.NewValidationError("tenant_id", "tenant ID is required")
	}
	if credential == nil {
		return nil, domain.NewValidationError("credential", "credential is required")
	}

	// Convert transport array to JSON-compatible format
	transports := make([]string, len(credential.Transport))
	for i, t := range credential.Transport {
		transports[i] = string(t)
	}

	transportJSON := domain.JSONMap{}
	if len(transports) > 0 {
		transportBytes, _ := json.Marshal(transports)
		json.Unmarshal(transportBytes, &transportJSON)
	}

	if name == "" {
		name = "My Passkey"
	}

	return &PasskeyCredential{
		ID:              domain.NewID(),
		UserID:          userID,
		TenantID:        tenantID,
		CredentialID:    credential.ID,
		PublicKey:       credential.PublicKey,
		AttestationType: credential.AttestationType,
		Transport:       transportJSON,
		SignCount:       credential.Authenticator.SignCount,
		AAGUID:          credential.Authenticator.AAGUID,
		CloneWarning:    credential.Authenticator.CloneWarning,
		BackupEligible:  credential.Flags.BackupEligible,
		BackupState:     credential.Flags.BackupState,
		Name:            name,
		IsActive:        true,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}, nil
}

// ToWebAuthnCredential converts to go-webauthn library format for verification
func (p *PasskeyCredential) ToWebAuthnCredential() webauthn.Credential {
	transports := p.GetTransports()
	protoTransports := make([]protocol.AuthenticatorTransport, len(transports))
	for i, t := range transports {
		protoTransports[i] = protocol.AuthenticatorTransport(t)
	}

	return webauthn.Credential{
		ID:              p.CredentialID,
		PublicKey:       p.PublicKey,
		AttestationType: p.AttestationType,
		Transport:       protoTransports,
		Flags: webauthn.CredentialFlags{
			BackupEligible: p.BackupEligible,
			BackupState:    p.BackupState,
		},
		Authenticator: webauthn.Authenticator{
			AAGUID:       p.AAGUID,
			SignCount:    p.SignCount,
			CloneWarning: p.CloneWarning,
		},
	}
}

// GetTransports returns the transport methods as a string slice
func (p *PasskeyCredential) GetTransports() []string {
	if p.Transport == nil {
		return []string{}
	}

	// Transport might be stored as a JSON array directly or as a map
	transportBytes, err := json.Marshal(p.Transport)
	if err != nil {
		return []string{}
	}

	var transports []string
	if err := json.Unmarshal(transportBytes, &transports); err != nil {
		// If it's not an array, return empty
		return []string{}
	}

	return transports
}

// UpdateSignCount updates the sign count after successful authentication
// Returns an error if the count decreased (potential clone detection)
func (p *PasskeyCredential) UpdateSignCount(newCount uint32) error {
	if !p.IsActive {
		return ErrCredentialInactive
	}

	// Sign count should always increase (security check)
	// A lower count indicates a potential cloned authenticator
	if newCount > 0 && newCount <= p.SignCount {
		p.CloneWarning = true
		p.UpdatedAt = time.Now().UTC()
		return ErrPossibleClonedAuthenticator
	}

	p.SignCount = newCount
	now := time.Now().UTC()
	p.LastUsedAt = &now
	p.UpdatedAt = now

	return nil
}

// MarkUsed updates the last used timestamp
func (p *PasskeyCredential) MarkUsed() {
	now := time.Now().UTC()
	p.LastUsedAt = &now
	p.UpdatedAt = now
}

// Deactivate marks the credential as inactive (soft delete)
func (p *PasskeyCredential) Deactivate() {
	p.IsActive = false
	p.UpdatedAt = time.Now().UTC()
}

// Rename changes the user-friendly name of the credential
func (p *PasskeyCredential) Rename(name string) error {
	if name == "" {
		return domain.NewValidationError("name", "name cannot be empty")
	}
	p.Name = name
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// IsValid checks if the credential is valid for authentication
func (p *PasskeyCredential) IsValid() bool {
	return p.IsActive && !p.CloneWarning
}
