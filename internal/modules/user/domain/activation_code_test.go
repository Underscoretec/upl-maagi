package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestNewActivationCode(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	tenantID := domain.NewID()

	tests := []struct {
		name      string
		email     domain.Email
		tenantID  domain.ID
		wantErr   bool
	}{
		{
			name:     "valid activation code creation",
			email:    email,
			tenantID: tenantID,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			activationCode, plainCode, err := NewActivationCode(tt.email, tt.tenantID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, activationCode)
				assert.Empty(t, plainCode)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, activationCode)
				assert.NotEmpty(t, plainCode)

				// Verify activation code properties
				assert.Equal(t, tt.email, activationCode.UserEmail)
				assert.Equal(t, tt.tenantID, activationCode.TenantID)
				assert.Equal(t, ActivationStatusActive, activationCode.Status)
				assert.Equal(t, 0, activationCode.AttemptCount)
				assert.Nil(t, activationCode.UsedAt)
				assert.False(t, activationCode.ID.IsEmpty())
				assert.NotEmpty(t, activationCode.CodeHash)
				assert.NotNil(t, activationCode.Metadata)

				// Verify expiration is set correctly
				expectedExpiration := time.Now().Add(ActivationCodeExpiration)
				assert.WithinDuration(t, expectedExpiration, activationCode.ExpiresAt, time.Second)

				// Verify code format and length
				assert.Len(t, plainCode, ActivationCodeLength)
				assert.Regexp(t, "^[23456789ABCDEFGHJKLMNPQRSTUVWXYZ]+$", plainCode)

				// Verify code hash is not the same as plain code
				assert.NotEqual(t, plainCode, activationCode.CodeHash)

				// Verify activation code creation event was emitted
				events := activationCode.GetEvents()
				assert.Len(t, events, 1)
				assert.Equal(t, "activation_code.created", events[0].GetEventType())

				// Verify event data
				createdEvent, ok := events[0].(*ActivationCodeCreatedEvent)
				assert.True(t, ok)
				assert.Equal(t, tt.email.String(), createdEvent.UserEmail)
				assert.Equal(t, activationCode.ExpiresAt, createdEvent.ExpiresAt)
			}
		})
	}
}

func TestActivationCode_ValidateCode(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	tenantID := domain.NewID()

	tests := []struct {
		name         string
		setupFunc    func() (*ActivationCode, string)
		providedCode string
		wantErr      bool
		expectedErr  string
		expectStatus ActivationStatus
		expectEvents int
	}{
		{
			name: "valid code validation",
			setupFunc: func() (*ActivationCode, string) {
				ac, code, _ := NewActivationCode(email, tenantID)
				ac.ClearEvents() // Clear creation event for cleaner testing
				return ac, code
			},
			providedCode: "", // Will be set by setupFunc
			wantErr:      false,
			expectStatus: ActivationStatusActive,
			expectEvents: 0,
		},
		{
			name: "invalid code validation",
			setupFunc: func() (*ActivationCode, string) {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.ClearEvents()
				return ac, ""
			},
			providedCode: "INVALID8",
			wantErr:      true,
			expectedErr:  "invalid activation code",
			expectStatus: ActivationStatusActive,
			expectEvents: 1, // Failed attempt event
		},
		{
			name: "used activation code",
			setupFunc: func() (*ActivationCode, string) {
				ac, code, _ := NewActivationCode(email, tenantID)
				ac.Status = ActivationStatusUsed
				now := time.Now()
				ac.UsedAt = &now
				ac.ClearEvents()
				return ac, code
			},
			providedCode: "", // Will be set by setupFunc
			wantErr:      true,
			expectedErr:  "activation code is used",
			expectStatus: ActivationStatusUsed,
			expectEvents: 0,
		},
		{
			name: "expired activation code",
			setupFunc: func() (*ActivationCode, string) {
				ac, code, _ := NewActivationCode(email, tenantID)
				ac.ExpiresAt = time.Now().Add(-time.Hour) // Expired 1 hour ago
				ac.ClearEvents()
				return ac, code
			},
			providedCode: "", // Will be set by setupFunc
			wantErr:      true,
			expectedErr:  "activation code has expired",
			expectStatus: ActivationStatusExpired,
			expectEvents: 1, // Expired event
		},
		{
			name: "suspended activation code",
			setupFunc: func() (*ActivationCode, string) {
				ac, code, _ := NewActivationCode(email, tenantID)
				ac.AttemptCount = MaxActivationAttempts
				ac.ClearEvents()
				return ac, code
			},
			providedCode: "", // Will be set by setupFunc
			wantErr:      true,
			expectedErr:  "maximum activation attempts exceeded",
			expectStatus: ActivationStatusSuspended,
			expectEvents: 1, // Suspended event
		},
		{
			name: "revoked activation code",
			setupFunc: func() (*ActivationCode, string) {
				ac, code, _ := NewActivationCode(email, tenantID)
				ac.Status = ActivationStatusRevoked
				ac.ClearEvents()
				return ac, code
			},
			providedCode: "", // Will be set by setupFunc
			wantErr:      true,
			expectedErr:  "activation code is revoked",
			expectStatus: ActivationStatusRevoked,
			expectEvents: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			activationCode, plainCode := tt.setupFunc()

			// Use the real code if provided code is empty
			codeToValidate := tt.providedCode
			if codeToValidate == "" {
				codeToValidate = plainCode
			}

			initialAttemptCount := activationCode.AttemptCount
			err := activationCode.ValidateCode(codeToValidate)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != "" {
					assert.Contains(t, err.Error(), tt.expectedErr)
				}
				// Check that attempt count is incremented for invalid codes (not for status errors)
				if tt.name == "invalid code validation" {
					assert.Equal(t, initialAttemptCount+1, activationCode.AttemptCount)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, initialAttemptCount, activationCode.AttemptCount)
			}

			assert.Equal(t, tt.expectStatus, activationCode.Status)

			// Check events
			events := activationCode.GetEvents()
			assert.Len(t, events, tt.expectEvents)
		})
	}
}

func TestActivationCode_UseCode(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	tenantID := domain.NewID()

	tests := []struct {
		name         string
		setupFunc    func() *ActivationCode
		wantErr      bool
		expectedErr  string
		expectStatus ActivationStatus
		expectUsedAt bool
	}{
		{
			name: "valid use of active code",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.ClearEvents()
				return ac
			},
			wantErr:      false,
			expectStatus: ActivationStatusUsed,
			expectUsedAt: true,
		},
		{
			name: "use already used code",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.Status = ActivationStatusUsed
				now := time.Now()
				ac.UsedAt = &now
				ac.ClearEvents()
				return ac
			},
			wantErr:      true,
			expectedErr:  "activation code is used",
			expectStatus: ActivationStatusUsed,
			expectUsedAt: true,
		},
		{
			name: "use expired code",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.ExpiresAt = time.Now().Add(-time.Hour)
				ac.ClearEvents()
				return ac
			},
			wantErr:      true,
			expectedErr:  "activation code has expired",
			expectStatus: ActivationStatusExpired,
			expectUsedAt: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			activationCode := tt.setupFunc()

			err := activationCode.UseCode()

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != "" {
					assert.Contains(t, err.Error(), tt.expectedErr)
				}
			} else {
				assert.NoError(t, err)

				// Check that used event was emitted
				events := activationCode.GetEvents()
				assert.Len(t, events, 1)
				assert.Equal(t, "activation_code.used", events[0].GetEventType())
			}

			assert.Equal(t, tt.expectStatus, activationCode.Status)

			if tt.expectUsedAt {
				assert.NotNil(t, activationCode.UsedAt)
				if !tt.wantErr {
					assert.WithinDuration(t, time.Now(), *activationCode.UsedAt, time.Second)
				}
			} else {
				assert.Nil(t, activationCode.UsedAt)
			}
		})
	}
}

func TestActivationCode_RevokeCode(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	tenantID := domain.NewID()

	activationCode, _, err := NewActivationCode(email, tenantID)
	require.NoError(t, err)

	activationCode.ClearEvents()

	reason := "Security breach"
	before := time.Now()

	activationCode.RevokeCode(reason)

	after := time.Now()

	// Check status and metadata
	assert.Equal(t, ActivationStatusRevoked, activationCode.Status)
	assert.Equal(t, reason, activationCode.Metadata["revocation_reason"])

	revokedAt, ok := activationCode.Metadata["revoked_at"].(time.Time)
	assert.True(t, ok)
	assert.True(t, revokedAt.After(before) && revokedAt.Before(after))

	// Check event
	events := activationCode.GetEvents()
	assert.Len(t, events, 1)
	assert.Equal(t, "activation_code.revoked", events[0].GetEventType())

	revokedEvent, ok := events[0].(*ActivationCodeRevokedEvent)
	assert.True(t, ok)
	assert.Equal(t, email.String(), revokedEvent.UserEmail)
	assert.Equal(t, reason, revokedEvent.Reason)
}

func TestActivationCode_IsExpired(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	tenantID := domain.NewID()

	tests := []struct {
		name       string
		expiresAt  time.Time
		wantExpired bool
	}{
		{
			name:       "not expired - future date",
			expiresAt:  time.Now().Add(time.Hour),
			wantExpired: false,
		},
		{
			name:       "expired - past date",
			expiresAt:  time.Now().Add(-time.Hour),
			wantExpired: true,
		},
		{
			name:       "just expired - past by seconds",
			expiresAt:  time.Now().Add(-time.Second),
			wantExpired: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			activationCode, _, err := NewActivationCode(email, tenantID)
			require.NoError(t, err)

			activationCode.ExpiresAt = tt.expiresAt

			assert.Equal(t, tt.wantExpired, activationCode.IsExpired())
		})
	}
}

func TestActivationCode_IsUsable(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	tenantID := domain.NewID()

	tests := []struct {
		name         string
		setupFunc    func() *ActivationCode
		wantUsable   bool
	}{
		{
			name: "usable - active, not expired, no attempts",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				return ac
			},
			wantUsable: true,
		},
		{
			name: "not usable - expired",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.ExpiresAt = time.Now().Add(-time.Hour)
				return ac
			},
			wantUsable: false,
		},
		{
			name: "not usable - used status",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.Status = ActivationStatusUsed
				return ac
			},
			wantUsable: false,
		},
		{
			name: "not usable - max attempts reached",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.AttemptCount = MaxActivationAttempts
				return ac
			},
			wantUsable: false,
		},
		{
			name: "usable - one attempt but not max",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.AttemptCount = 1
				return ac
			},
			wantUsable: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			activationCode := tt.setupFunc()
			assert.Equal(t, tt.wantUsable, activationCode.IsUsable())
		})
	}
}

func TestActivationCode_MarkAsExpiredIfNeeded(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	tenantID := domain.NewID()

	tests := []struct {
		name           string
		setupFunc      func() *ActivationCode
		expectMarked   bool
		expectStatus   ActivationStatus
		expectEvents   int
	}{
		{
			name: "mark expired - active but past expiration",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.ExpiresAt = time.Now().Add(-time.Hour)
				ac.ClearEvents()
				return ac
			},
			expectMarked: true,
			expectStatus: ActivationStatusExpired,
			expectEvents: 1,
		},
		{
			name: "no change - active and not expired",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.ClearEvents()
				return ac
			},
			expectMarked: false,
			expectStatus: ActivationStatusActive,
			expectEvents: 0,
		},
		{
			name: "no change - already expired status",
			setupFunc: func() *ActivationCode {
				ac, _, _ := NewActivationCode(email, tenantID)
				ac.Status = ActivationStatusExpired
				ac.ExpiresAt = time.Now().Add(-time.Hour)
				ac.ClearEvents()
				return ac
			},
			expectMarked: false,
			expectStatus: ActivationStatusExpired,
			expectEvents: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			activationCode := tt.setupFunc()

			marked := activationCode.MarkAsExpiredIfNeeded()

			assert.Equal(t, tt.expectMarked, marked)
			assert.Equal(t, tt.expectStatus, activationCode.Status)

			events := activationCode.GetEvents()
			assert.Len(t, events, tt.expectEvents)

			if tt.expectEvents > 0 {
				assert.Equal(t, "activation_code.expired", events[0].GetEventType())
			}
		})
	}
}

func TestGenerateSecureCode(t *testing.T) {
	// Test multiple generations to ensure randomness
	codes := make(map[string]bool)

	for i := 0; i < 100; i++ {
		code, err := generateSecureCode()
		require.NoError(t, err)

		// Check length
		assert.Len(t, code, ActivationCodeLength)

		// Check character set (no confusing characters)
		assert.Regexp(t, "^[23456789ABCDEFGHJKLMNPQRSTUVWXYZ]+$", code)

		// Ensure uniqueness (very high probability)
		assert.False(t, codes[code], "Generated duplicate code: %s", code)
		codes[code] = true
	}
}

func TestHashCode(t *testing.T) {
	tests := []struct {
		name     string
		code1    string
		code2    string
		wantSame bool
	}{
		{
			name:     "same code produces same hash",
			code1:    "ABCD1234",
			code2:    "ABCD1234",
			wantSame: true,
		},
		{
			name:     "different codes produce different hashes",
			code1:    "ABCD1234",
			code2:    "EFGH5678",
			wantSame: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash1 := hashCode(tt.code1)
			hash2 := hashCode(tt.code2)

			// Hash should always be hex string
			assert.Regexp(t, "^[a-f0-9]+$", hash1)
			assert.Regexp(t, "^[a-f0-9]+$", hash2)

			if tt.wantSame {
				assert.Equal(t, hash1, hash2)
			} else {
				assert.NotEqual(t, hash1, hash2)
			}
		})
	}
}

func TestHashCodeExposed(t *testing.T) {
	code := "ABCD1234"

	// Test that exposed function works the same as internal
	internalHash := hashCode(code)
	exposedHash := HashCode(code)

	assert.Equal(t, internalHash, exposedHash)
}

func TestFormatCodeForDisplay(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		expected string
	}{
		{
			name:     "standard 8-character code",
			code:     "ABCD1234",
			expected: "ABCD-1234",
		},
		{
			name:     "wrong length code - no formatting",
			code:     "ABC123",
			expected: "ABC123",
		},
		{
			name:     "empty code",
			code:     "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatCodeForDisplay(tt.code)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestActivationCode_TableName(t *testing.T) {
	ac := ActivationCode{}
	assert.Equal(t, "identity.activation_codes", ac.TableName())
}

func TestActivationCodeConstants(t *testing.T) {
	// Test that constants have expected values
	assert.Equal(t, 8, ActivationCodeLength)
	assert.Equal(t, 24*time.Hour, ActivationCodeExpiration)
	assert.Equal(t, 5, MaxActivationAttempts)

	// Test activation status constants
	assert.Equal(t, ActivationStatus("active"), ActivationStatusActive)
	assert.Equal(t, ActivationStatus("used"), ActivationStatusUsed)
	assert.Equal(t, ActivationStatus("expired"), ActivationStatusExpired)
	assert.Equal(t, ActivationStatus("revoked"), ActivationStatusRevoked)
	assert.Equal(t, ActivationStatus("suspended"), ActivationStatusSuspended)
}

// Test scenario: Multiple failed attempts leading to suspension
func TestActivationCode_MultipleFailedAttempts(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	tenantID := domain.NewID()

	activationCode, _, err := NewActivationCode(email, tenantID)
	require.NoError(t, err)

	activationCode.ClearEvents()

	// Make multiple failed attempts
	for i := 1; i < MaxActivationAttempts; i++ {
		err := activationCode.ValidateCode("INVALID" + string(rune('0'+i)))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid activation code")
		assert.Equal(t, i, activationCode.AttemptCount)
		assert.Equal(t, ActivationStatusActive, activationCode.Status)
	}

	// Final attempt should suspend the code
	err = activationCode.ValidateCode("INVALID5")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "maximum activation attempts exceeded")
	assert.Equal(t, ActivationStatusSuspended, activationCode.Status)

	// Check that suspension event was emitted
	events := activationCode.GetEvents()
	foundSuspendedEvent := false
	for _, event := range events {
		if event.GetEventType() == "activation_code.suspended" {
			foundSuspendedEvent = true
			break
		}
	}
	assert.True(t, foundSuspendedEvent, "Should have emitted suspended event")
}