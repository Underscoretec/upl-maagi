package domain

import (
	"testing"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestNewPasskeyCredential(t *testing.T) {
	tests := []struct {
		name        string
		userID      domain.ID
		tenantID    domain.ID
		credential  *webauthn.Credential
		credName    string
		wantErr     bool
		errContains string
	}{
		{
			name:     "valid credential",
			userID:   domain.NewID(),
			tenantID: domain.NewID(),
			credential: &webauthn.Credential{
				ID:              []byte("test-credential-id"),
				PublicKey:       []byte("test-public-key"),
				AttestationType: "none",
				Transport:       []protocol.AuthenticatorTransport{protocol.Internal},
				Authenticator: webauthn.Authenticator{
					AAGUID:    []byte("test-aaguid"),
					SignCount: 0,
				},
			},
			credName: "My Passkey",
			wantErr:  false,
		},
		{
			name:     "valid credential with empty name uses default",
			userID:   domain.NewID(),
			tenantID: domain.NewID(),
			credential: &webauthn.Credential{
				ID:        []byte("test-credential-id"),
				PublicKey: []byte("test-public-key"),
			},
			credName: "",
			wantErr:  false,
		},
		{
			name:        "missing user ID",
			userID:      domain.ID{},
			tenantID:    domain.NewID(),
			credential:  &webauthn.Credential{},
			credName:    "Test",
			wantErr:     true,
			errContains: "user ID",
		},
		{
			name:        "missing tenant ID",
			userID:      domain.NewID(),
			tenantID:    domain.ID{},
			credential:  &webauthn.Credential{},
			credName:    "Test",
			wantErr:     true,
			errContains: "tenant ID",
		},
		{
			name:        "nil credential",
			userID:      domain.NewID(),
			tenantID:    domain.NewID(),
			credential:  nil,
			credName:    "Test",
			wantErr:     true,
			errContains: "credential",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cred, err := NewPasskeyCredential(tt.userID, tt.tenantID, tt.credential, tt.credName)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				assert.Nil(t, cred)
			} else {
				require.NoError(t, err)
				require.NotNil(t, cred)
				assert.Equal(t, tt.userID, cred.UserID)
				assert.Equal(t, tt.tenantID, cred.TenantID)
				assert.True(t, cred.IsActive)
				assert.False(t, cred.CloneWarning)

				// Check default name
				if tt.credName == "" {
					assert.Equal(t, "My Passkey", cred.Name)
				} else {
					assert.Equal(t, tt.credName, cred.Name)
				}
			}
		})
	}
}

func TestPasskeyCredential_UpdateSignCount(t *testing.T) {
	cred := &PasskeyCredential{
		ID:        domain.NewID(),
		SignCount: 5,
		IsActive:  true,
	}

	tests := []struct {
		name         string
		newCount     uint32
		wantErr      error
		wantCloneWrn bool
		wantCount    uint32
	}{
		{
			name:         "normal increment",
			newCount:     10,
			wantErr:      nil,
			wantCloneWrn: false,
			wantCount:    10,
		},
		{
			name:         "same count triggers warning",
			newCount:     5,
			wantErr:      ErrPossibleClonedAuthenticator,
			wantCloneWrn: true,
			wantCount:    5,
		},
		{
			name:         "lower count triggers warning",
			newCount:     3,
			wantErr:      ErrPossibleClonedAuthenticator,
			wantCloneWrn: true,
			wantCount:    5, // Should not update
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset for each test
			cred.SignCount = 5
			cred.CloneWarning = false
			cred.IsActive = true

			err := cred.UpdateSignCount(tt.newCount)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantCount, cred.SignCount)
			}
			assert.Equal(t, tt.wantCloneWrn, cred.CloneWarning)
		})
	}
}

func TestPasskeyCredential_UpdateSignCount_Inactive(t *testing.T) {
	cred := &PasskeyCredential{
		ID:        domain.NewID(),
		SignCount: 5,
		IsActive:  false,
	}

	err := cred.UpdateSignCount(10)
	assert.ErrorIs(t, err, ErrCredentialInactive)
}

func TestPasskeyCredential_ToWebAuthnCredential(t *testing.T) {
	cred := &PasskeyCredential{
		ID:              domain.NewID(),
		CredentialID:    []byte("test-credential-id"),
		PublicKey:       []byte("test-public-key"),
		AttestationType: "none",
		SignCount:       5,
		AAGUID:          []byte("test-aaguid"),
		CloneWarning:    false,
		IsActive:        true,
	}

	webauthnCred := cred.ToWebAuthnCredential()

	assert.Equal(t, cred.CredentialID, webauthnCred.ID)
	assert.Equal(t, cred.PublicKey, webauthnCred.PublicKey)
	assert.Equal(t, cred.AttestationType, webauthnCred.AttestationType)
	assert.Equal(t, cred.SignCount, webauthnCred.Authenticator.SignCount)
	assert.Equal(t, cred.AAGUID, webauthnCred.Authenticator.AAGUID)
	assert.Equal(t, cred.CloneWarning, webauthnCred.Authenticator.CloneWarning)
}

func TestPasskeyCredential_Deactivate(t *testing.T) {
	cred := &PasskeyCredential{
		ID:       domain.NewID(),
		IsActive: true,
	}

	cred.Deactivate()

	assert.False(t, cred.IsActive)
}

func TestPasskeyCredential_Rename(t *testing.T) {
	cred := &PasskeyCredential{
		ID:   domain.NewID(),
		Name: "Old Name",
	}

	err := cred.Rename("New Name")
	assert.NoError(t, err)
	assert.Equal(t, "New Name", cred.Name)

	err = cred.Rename("")
	assert.Error(t, err)
	assert.Equal(t, "New Name", cred.Name) // Should not change
}

func TestPasskeyCredential_IsValid(t *testing.T) {
	tests := []struct {
		name         string
		isActive     bool
		cloneWarning bool
		wantValid    bool
	}{
		{"active and no warning", true, false, true},
		{"inactive", false, false, false},
		{"clone warning", true, true, false},
		{"both inactive and warning", false, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cred := &PasskeyCredential{
				IsActive:     tt.isActive,
				CloneWarning: tt.cloneWarning,
			}
			assert.Equal(t, tt.wantValid, cred.IsValid())
		})
	}
}

func TestPasskeyCredential_MarkUsed(t *testing.T) {
	cred := &PasskeyCredential{
		ID:         domain.NewID(),
		LastUsedAt: nil,
	}

	cred.MarkUsed()

	assert.NotNil(t, cred.LastUsedAt)
}
