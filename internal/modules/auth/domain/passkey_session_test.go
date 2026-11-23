package domain

import (
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestNewPasskeySessionForRegistration(t *testing.T) {
	validSessionData := &webauthn.SessionData{
		Challenge:        "dGVzdC1jaGFsbGVuZ2U", // base64url encoded "test-challenge"
		UserID:           []byte("user-id"),
		UserVerification: "required",
	}

	tests := []struct {
		name            string
		sessionData     *webauthn.SessionData
		email           string
		invitationToken string
		firstName       string
		lastName        string
		wantErr         bool
		errContains     string
	}{
		{
			name:            "valid registration session",
			sessionData:     validSessionData,
			email:           "test@example.com",
			invitationToken: "test-token",
			firstName:       "John",
			lastName:        "Doe",
			wantErr:         false,
		},
		{
			name:            "valid without names",
			sessionData:     validSessionData,
			email:           "test@example.com",
			invitationToken: "test-token",
			firstName:       "",
			lastName:        "",
			wantErr:         false,
		},
		{
			name:            "nil session data",
			sessionData:     nil,
			email:           "test@example.com",
			invitationToken: "test-token",
			wantErr:         true,
			errContains:     "session data",
		},
		{
			name:            "empty email",
			sessionData:     validSessionData,
			email:           "",
			invitationToken: "test-token",
			wantErr:         true,
			errContains:     "email",
		},
		{
			name:            "empty invitation token",
			sessionData:     validSessionData,
			email:           "test@example.com",
			invitationToken: "",
			wantErr:         true,
			errContains:     "invitation token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session, err := NewPasskeySessionForRegistration(
				tt.sessionData,
				tt.email,
				tt.invitationToken,
				tt.firstName,
				tt.lastName,
			)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				assert.Nil(t, session)
			} else {
				require.NoError(t, err)
				require.NotNil(t, session)
				assert.Equal(t, tt.email, session.Email)
				assert.Equal(t, tt.invitationToken, session.InvitationToken)
				assert.Equal(t, tt.firstName, session.FirstName)
				assert.Equal(t, tt.lastName, session.LastName)
				assert.Equal(t, PasskeyOperationRegistration, session.Operation)
				assert.True(t, session.IsRegistration())
				assert.False(t, session.IsLogin())
				assert.True(t, session.ExpiresAt.After(time.Now()))
				assert.NotEmpty(t, session.Challenge)
			}
		})
	}
}

func TestNewPasskeySessionForLogin(t *testing.T) {
	validSessionData := &webauthn.SessionData{
		Challenge:        "dGVzdC1jaGFsbGVuZ2U", // base64url encoded "test-challenge"
		UserID:           []byte("user-id"),
		UserVerification: "required",
	}

	tests := []struct {
		name        string
		userID      domain.ID
		tenantID    domain.ID
		sessionData *webauthn.SessionData
		wantErr     bool
		errContains string
	}{
		{
			name:        "valid login session",
			userID:      domain.NewID(),
			tenantID:    domain.NewID(),
			sessionData: validSessionData,
			wantErr:     false,
		},
		{
			name:        "valid without tenant ID",
			userID:      domain.NewID(),
			tenantID:    domain.ID{},
			sessionData: validSessionData,
			wantErr:     false,
		},
		{
			name:        "missing user ID",
			userID:      domain.ID{},
			tenantID:    domain.NewID(),
			sessionData: validSessionData,
			wantErr:     true,
			errContains: "user ID",
		},
		{
			name:        "nil session data",
			userID:      domain.NewID(),
			tenantID:    domain.NewID(),
			sessionData: nil,
			wantErr:     true,
			errContains: "session data",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session, err := NewPasskeySessionForLogin(tt.userID, tt.tenantID, tt.sessionData)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				assert.Nil(t, session)
			} else {
				require.NoError(t, err)
				require.NotNil(t, session)
				assert.NotNil(t, session.UserID)
				assert.Equal(t, tt.userID, *session.UserID)
				assert.Equal(t, PasskeyOperationLogin, session.Operation)
				assert.True(t, session.IsLogin())
				assert.False(t, session.IsRegistration())
			}
		})
	}
}

func TestPasskeySession_IsExpired(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt time.Time
		wantExp   bool
	}{
		{
			name:      "not expired",
			expiresAt: time.Now().UTC().Add(5 * time.Minute),
			wantExp:   false,
		},
		{
			name:      "just expired",
			expiresAt: time.Now().UTC().Add(-1 * time.Second),
			wantExp:   true,
		},
		{
			name:      "long expired",
			expiresAt: time.Now().UTC().Add(-1 * time.Hour),
			wantExp:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := &PasskeySession{
				ExpiresAt: tt.expiresAt,
			}
			assert.Equal(t, tt.wantExp, session.IsExpired())
			assert.Equal(t, !tt.wantExp, session.IsValid())
		})
	}
}

func TestPasskeySession_Validate(t *testing.T) {
	t.Run("valid session", func(t *testing.T) {
		session := &PasskeySession{
			ExpiresAt: time.Now().UTC().Add(5 * time.Minute),
		}
		err := session.Validate()
		assert.NoError(t, err)
	})

	t.Run("expired session", func(t *testing.T) {
		session := &PasskeySession{
			ExpiresAt: time.Now().UTC().Add(-1 * time.Minute),
		}
		err := session.Validate()
		assert.ErrorIs(t, err, ErrSessionExpired)
	})
}

func TestPasskeySession_GetDisplayName(t *testing.T) {
	tests := []struct {
		name            string
		firstName       string
		lastName        string
		email           string
		wantDisplayName string
	}{
		{
			name:            "full name",
			firstName:       "John",
			lastName:        "Doe",
			email:           "john@example.com",
			wantDisplayName: "John Doe",
		},
		{
			name:            "first name only",
			firstName:       "John",
			lastName:        "",
			email:           "john@example.com",
			wantDisplayName: "John",
		},
		{
			name:            "email fallback",
			firstName:       "",
			lastName:        "",
			email:           "john@example.com",
			wantDisplayName: "john@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := &PasskeySession{
				FirstName: tt.firstName,
				LastName:  tt.lastName,
				Email:     tt.email,
			}
			assert.Equal(t, tt.wantDisplayName, session.GetDisplayName())
		})
	}
}

func TestPasskeySession_GetSessionData(t *testing.T) {
	originalData := &webauthn.SessionData{
		Challenge:        "dGVzdC1jaGFsbGVuZ2U", // base64url encoded "test-challenge"
		UserID:           []byte("user-id"),
		UserVerification: "required",
	}

	session, err := NewPasskeySessionForRegistration(
		originalData,
		"test@example.com",
		"test-token",
		"John",
		"Doe",
	)
	require.NoError(t, err)

	// Retrieve the session data
	retrievedData, err := session.GetSessionData()
	require.NoError(t, err)

	// Verify the challenge matches
	assert.Equal(t, originalData.Challenge, retrievedData.Challenge)
	assert.Equal(t, string(originalData.UserVerification), string(retrievedData.UserVerification))
}

func TestPasskeySession_GetSessionData_NilData(t *testing.T) {
	session := &PasskeySession{
		SessionData: nil,
	}

	data, err := session.GetSessionData()
	assert.ErrorIs(t, err, ErrInvalidSession)
	assert.Nil(t, data)
}

func TestPasskeyOperation(t *testing.T) {
	assert.Equal(t, PasskeyOperation("registration"), PasskeyOperationRegistration)
	assert.Equal(t, PasskeyOperation("login"), PasskeyOperationLogin)
}
