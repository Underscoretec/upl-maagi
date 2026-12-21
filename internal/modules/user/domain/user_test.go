package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestNewUser(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	
	tenantID := domain.NewID()

	tests := []struct {
		name        string
		email       domain.Email
		password    string
		firstName   string
		lastName    string
		tenantID    domain.ID
		wantErr     bool
		expectedErr string
	}{
		{
			name:      "valid user",
			email:     email,
			password:  "password123",
			firstName: "John",
			lastName:  "Doe",
			tenantID:  tenantID,
			wantErr:   false,
		},
		{
			name:        "empty first name",
			email:       email,
			password:    "password123",
			firstName:   "",
			lastName:    "Doe",
			tenantID:    tenantID,
			wantErr:     true,
			expectedErr: "first name is required",
		},
		{
			name:        "empty last name",
			email:       email,
			password:    "password123",
			firstName:   "John",
			lastName:    "",
			tenantID:    tenantID,
			wantErr:     true,
			expectedErr: "last name is required",
		},
		{
			name:        "empty password",
			email:       email,
			password:    "",
			firstName:   "John",
			lastName:    "Doe",
			tenantID:    tenantID,
			wantErr:     true,
			expectedErr: "password is required",
		},
		{
			name:        "password too short",
			email:       email,
			password:    "123",
			firstName:   "John",
			lastName:    "Doe",
			tenantID:    tenantID,
			wantErr:     true,
			expectedErr: "password must be at least 6 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := NewUser(tt.email, tt.password, tt.firstName, tt.lastName, tt.tenantID)
			
			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != "" {
					assert.Contains(t, err.Error(), tt.expectedErr)
				}
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.email, user.Email)
				assert.Equal(t, tt.firstName, user.FirstName)
				assert.Equal(t, tt.lastName, user.LastName)
				assert.Equal(t, tt.tenantID, user.TenantID)
				assert.Equal(t, UserStatusActive, user.Status)
				assert.False(t, user.ID.IsEmpty())
				assert.NotEmpty(t, user.PasswordHash)
				assert.NotEqual(t, tt.password, user.PasswordHash) // Password should be hashed
				
				// Check that an event was emitted
				events := user.GetEvents()
				assert.Len(t, events, 1)
				assert.Equal(t, "user.registered", events[0].GetEventType())
				
				// Verify user has empty roles initially
				assert.Empty(t, user.Roles)
				assert.Nil(t, user.PrimaryRoleID)
				assert.Nil(t, user.PrimaryRole)
			}
		})
	}
}

func TestUser_VerifyPassword(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	
	password := "password123"
	user, err := NewUser(email, password, "John", "Doe", domain.NewID())
	require.NoError(t, err)

	// Test correct password
	assert.True(t, user.VerifyPassword(password))

	// Test incorrect password
	assert.False(t, user.VerifyPassword("wrongpassword"))
}

func TestUser_ChangePassword(t *testing.T) {
	tests := []struct {
		name        string
		oldPassword string
		newPassword string
		wantErr     bool
		expectedErr string
	}{
		{
			name:        "valid password change",
			oldPassword: "oldpassword123",
			newPassword: "newpassword123",
			wantErr:     false,
		},
		{
			name:        "incorrect old password",
			oldPassword: "wrongpassword",
			newPassword: "newpassword123",
			wantErr:     true,
			expectedErr: "current password is incorrect",
		},
		{
			name:        "empty new password",
			oldPassword: "oldpassword123",
			newPassword: "",
			wantErr:     true,
			expectedErr: "new password is required",
		},
		{
			name:        "new password too short",
			oldPassword: "oldpassword123",
			newPassword: "123",
			wantErr:     true,
			expectedErr: "new password must be at least 6 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fresh user for each test case
			email, err := domain.NewEmail("test@example.com")
			require.NoError(t, err)
			
			user, err := NewUser(email, "oldpassword123", "John", "Doe", domain.NewID())
			require.NoError(t, err)
			
			initialVersion := user.Version
			user.ClearEvents() // Clear registration event
			
			err = user.ChangePassword(tt.oldPassword, tt.newPassword)
			
			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != "" {
					assert.Contains(t, err.Error(), tt.expectedErr)
				}
			} else {
				assert.NoError(t, err)
				assert.True(t, user.VerifyPassword(tt.newPassword))
				assert.False(t, user.VerifyPassword("oldpassword123"))
				assert.Greater(t, user.Version, initialVersion)
				
				// Check that an event was emitted
				events := user.GetEvents()
				assert.Len(t, events, 1)
				assert.Equal(t, "user.password_changed", events[0].GetEventType())
			}
		})
	}
}

func TestUser_UpdateProfile(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)
	
	phone, err := domain.NewPhone("+1234567890")
	require.NoError(t, err)

	user, err := NewUser(email, "password123", "John", "Doe", domain.NewID())
	require.NoError(t, err)
	
	initialVersion := user.Version
	user.ClearEvents() // Clear registration event

	err = user.UpdateProfile("Jane", "Smith", phone)
	require.NoError(t, err)

	assert.Equal(t, "Jane", user.FirstName)
	assert.Equal(t, "Smith", user.LastName)
	assert.Equal(t, phone, user.Phone)
	assert.Greater(t, user.Version, initialVersion)

	// Check that an event was emitted
	events := user.GetEvents()
	assert.Len(t, events, 1)
	assert.Equal(t, "user.profile_updated", events[0].GetEventType())
}

func TestUser_StatusManagement(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)

	user, err := NewUser(email, "password123", "John", "Doe", domain.NewID())
	require.NoError(t, err)
	
	user.ClearEvents() // Clear registration event

	// Test deactivation
	err = user.Deactivate()
	require.NoError(t, err)
	assert.Equal(t, UserStatusInactive, user.Status)
	assert.False(t, user.IsActive())

	// Test activation
	err = user.Activate()
	require.NoError(t, err)
	assert.Equal(t, UserStatusActive, user.Status)
	assert.True(t, user.IsActive())

	// Test suspension
	reason := "Policy violation"
	err = user.Suspend(reason)
	require.NoError(t, err)
	assert.Equal(t, UserStatusSuspended, user.Status)
	assert.False(t, user.IsActive())

	// Check events
	events := user.GetEvents()
	assert.Len(t, events, 3)
	assert.Equal(t, "user.deactivated", events[0].GetEventType())
	assert.Equal(t, "user.activated", events[1].GetEventType())
	assert.Equal(t, "user.suspended", events[2].GetEventType())
}

func TestUser_RecordLogin(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)

	user, err := NewUser(email, "password123", "John", "Doe", domain.NewID())
	require.NoError(t, err)
	
	user.ClearEvents() // Clear registration event

	assert.Nil(t, user.LastLoginAt)

	user.RecordLogin()

	assert.NotNil(t, user.LastLoginAt)
	assert.WithinDuration(t, time.Now().UTC(), *user.LastLoginAt, time.Second)

	// Check that an event was emitted
	events := user.GetEvents()
	assert.Len(t, events, 1)
	assert.Equal(t, "user.logged_in", events[0].GetEventType())
}

func TestUser_VerifyEmail(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)

	user, err := NewUser(email, "password123", "John", "Doe", domain.NewID())
	require.NoError(t, err)
	
	user.ClearEvents() // Clear registration event

	assert.False(t, user.IsEmailVerified())
	assert.Nil(t, user.EmailVerifiedAt)

	user.VerifyEmail()

	assert.True(t, user.IsEmailVerified())
	assert.NotNil(t, user.EmailVerifiedAt)
	assert.WithinDuration(t, time.Now().UTC(), *user.EmailVerifiedAt, time.Second)

	// Check that an event was emitted
	events := user.GetEvents()
	assert.Len(t, events, 1)
	assert.Equal(t, "user.email_verified", events[0].GetEventType())

	// Verify that calling VerifyEmail again doesn't change anything
	initialTime := *user.EmailVerifiedAt
	user.VerifyEmail()
	assert.Equal(t, initialTime, *user.EmailVerifiedAt)
	
	// Should still have only one event
	assert.Len(t, user.GetEvents(), 1)
}

func TestUser_FullName(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)

	user, err := NewUser(email, "password123", "John", "Doe", domain.NewID())
	require.NoError(t, err)

	assert.Equal(t, "John Doe", user.FullName())
}
func TestUser_SetPreferredLanguage(t *testing.T) {
	newUser := func(t *testing.T) *User {
		email, err := domain.NewEmail("lang@example.com")
		require.NoError(t, err)
		u, err := NewUser(email, "password123", "Test", "User", domain.NewID())
		require.NoError(t, err)
		return u
	}

	t.Run("accepts en", func(t *testing.T) {
		u := newUser(t)
		require.NoError(t, u.SetPreferredLanguage("en"))
		assert.Equal(t, "en", u.PreferredLanguage)
	})

	t.Run("accepts fr", func(t *testing.T) {
		u := newUser(t)
		require.NoError(t, u.SetPreferredLanguage("fr"))
		assert.Equal(t, "fr", u.PreferredLanguage)
	})

	t.Run("rejects unsupported locale and leaves value unchanged", func(t *testing.T) {
		u := newUser(t)
		before := u.PreferredLanguage
		err := u.SetPreferredLanguage("de")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "en")
		assert.Equal(t, before, u.PreferredLanguage)
	})
}

func TestUser_AdoptPhoneIfEmpty(t *testing.T) {
	u := &User{}
	if u.AdoptPhoneIfEmpty("123") {
		t.Fatal("an invalid number is ignored")
	}
	if !u.AdoptPhoneIfEmpty("+225 07 07 08 00 21") || u.Phone.String() != "+2250707080021" {
		t.Fatalf("expected the phone adopted, got %q", u.Phone.String())
	}
	if u.AdoptPhoneIfEmpty("+2250102030405") || u.Phone.String() != "+2250707080021" {
		t.Fatal("a phone the account has is never replaced")
	}
}
