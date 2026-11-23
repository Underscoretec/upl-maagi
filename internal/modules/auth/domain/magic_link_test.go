package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMagicLink(t *testing.T) {
	t.Run("successfully creates magic link with valid data", func(t *testing.T) {
		email, err := domain.NewEmail("user@example.com")
		require.NoError(t, err)

		tenantID := domain.NewID()
		createdBy := domain.NewID()

		link, err := NewMagicLink(email, tenantID, createdBy)

		assert.NoError(t, err)
		assert.NotNil(t, link)
		assert.Equal(t, email, link.Email)
		assert.NotEmpty(t, link.Token)
		assert.NotNil(t, link.TenantID)
		assert.Equal(t, tenantID, *link.TenantID)
		assert.False(t, link.IsExpired())
		assert.False(t, link.IsUsed())
		assert.True(t, link.IsValid())

		// Token should be at least 64 characters (base64 encoded 64 bytes)
		assert.GreaterOrEqual(t, len(link.Token), 64)

		// Expiration should be ~15 minutes from now
		expectedExpiry := time.Now().UTC().Add(15 * time.Minute)
		assert.WithinDuration(t, expectedExpiry, link.ExpiresAt, 5*time.Second)
	})

	t.Run("returns error when email is empty", func(t *testing.T) {
		emptyEmail := domain.Email{}
		tenantID := domain.NewID()
		createdBy := domain.NewID()

		link, err := NewMagicLink(emptyEmail, tenantID, createdBy)

		assert.Error(t, err)
		assert.Nil(t, link)
		assert.Contains(t, err.Error(), "email is required")
	})

	t.Run("allows empty tenant ID for new agency signups", func(t *testing.T) {
		email, _ := domain.NewEmail("user@example.com")
		emptyTenantID := domain.ID{}
		createdBy := domain.NewID()

		link, err := NewMagicLink(email, emptyTenantID, createdBy)

		assert.NoError(t, err)
		assert.NotNil(t, link)
		assert.Nil(t, link.TenantID) // TenantID should be nil for new agency signups
		assert.Equal(t, email, link.Email)
	})

	t.Run("generates unique tokens for each magic link", func(t *testing.T) {
		email, _ := domain.NewEmail("user@example.com")
		tenantID := domain.NewID()
		createdBy := domain.NewID()

		link1, err1 := NewMagicLink(email, tenantID, createdBy)
		link2, err2 := NewMagicLink(email, tenantID, createdBy)

		assert.NoError(t, err1)
		assert.NoError(t, err2)
		assert.NotEqual(t, link1.Token, link2.Token)
	})
}

func TestMagicLink_Validate(t *testing.T) {
	t.Run("successfully validates and marks link as used", func(t *testing.T) {
		email, _ := domain.NewEmail("user@example.com")
		tenantID := domain.NewID()
		createdBy := domain.NewID()

		link, _ := NewMagicLink(email, tenantID, createdBy)
		assert.Nil(t, link.UsedAt)

		err := link.Validate()

		assert.NoError(t, err)
		assert.NotNil(t, link.UsedAt)
		assert.True(t, link.IsUsed())
		assert.WithinDuration(t, time.Now().UTC(), *link.UsedAt, time.Second)
	})

	t.Run("returns error when validating already used link", func(t *testing.T) {
		email, _ := domain.NewEmail("user@example.com")
		tenantID := domain.NewID()
		createdBy := domain.NewID()

		link, _ := NewMagicLink(email, tenantID, createdBy)

		// First validation succeeds
		err1 := link.Validate()
		assert.NoError(t, err1)

		// Second validation fails
		err2 := link.Validate()
		assert.Error(t, err2)
		assert.Contains(t, err2.Error(), "magic link has already been used")
	})

	t.Run("returns error when link is expired", func(t *testing.T) {
		email, _ := domain.NewEmail("user@example.com")
		tenantID := domain.NewID()
		createdBy := domain.NewID()

		link, _ := NewMagicLink(email, tenantID, createdBy)

		// Manually set expiration to past
		link.ExpiresAt = time.Now().UTC().Add(-1 * time.Hour)

		err := link.Validate()

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "magic link has expired")
		assert.Nil(t, link.UsedAt) // Should not mark as used if expired
	})
}

func TestMagicLink_IsExpired(t *testing.T) {
	email, _ := domain.NewEmail("user@example.com")
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("returns false for non-expired link", func(t *testing.T) {
		link, _ := NewMagicLink(email, tenantID, createdBy)
		assert.False(t, link.IsExpired())
	})

	t.Run("returns true for expired link", func(t *testing.T) {
		link, _ := NewMagicLink(email, tenantID, createdBy)
		link.ExpiresAt = time.Now().UTC().Add(-1 * time.Minute)

		assert.True(t, link.IsExpired())
	})

	t.Run("returns true for link expiring exactly now", func(t *testing.T) {
		link, _ := NewMagicLink(email, tenantID, createdBy)
		link.ExpiresAt = time.Now().UTC()

		// Sleep a tiny bit to ensure we're past expiration
		time.Sleep(10 * time.Millisecond)
		assert.True(t, link.IsExpired())
	})
}

func TestMagicLink_IsUsed(t *testing.T) {
	email, _ := domain.NewEmail("user@example.com")
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("returns false for unused link", func(t *testing.T) {
		link, _ := NewMagicLink(email, tenantID, createdBy)
		assert.False(t, link.IsUsed())
	})

	t.Run("returns true for used link", func(t *testing.T) {
		link, _ := NewMagicLink(email, tenantID, createdBy)
		now := time.Now().UTC()
		link.UsedAt = &now

		assert.True(t, link.IsUsed())
	})
}

func TestMagicLink_IsValid(t *testing.T) {
	email, _ := domain.NewEmail("user@example.com")
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("returns true for fresh link", func(t *testing.T) {
		link, _ := NewMagicLink(email, tenantID, createdBy)
		assert.True(t, link.IsValid())
	})

	t.Run("returns false for used link", func(t *testing.T) {
		link, _ := NewMagicLink(email, tenantID, createdBy)
		now := time.Now().UTC()
		link.UsedAt = &now

		assert.False(t, link.IsValid())
	})

	t.Run("returns false for expired link", func(t *testing.T) {
		link, _ := NewMagicLink(email, tenantID, createdBy)
		link.ExpiresAt = time.Now().UTC().Add(-1 * time.Minute)

		assert.False(t, link.IsValid())
	})
}

func TestMagicLink_SetMetadata(t *testing.T) {
	t.Run("sets user agent and IP address", func(t *testing.T) {
		email, _ := domain.NewEmail("user@example.com")
		tenantID := domain.NewID()
		createdBy := domain.NewID()

		link, _ := NewMagicLink(email, tenantID, createdBy)

		userAgent := "Mozilla/5.0 (Windows NT 10.0; Win64; x64)"
		ipAddress := "192.168.1.1"

		link.SetMetadata(userAgent, ipAddress)

		assert.Equal(t, userAgent, link.UserAgent)
		assert.Equal(t, ipAddress, link.IPAddress)
	})
}

func TestMagicLink_TenantIsolation(t *testing.T) {
	t.Run("magic links are scoped to tenant", func(t *testing.T) {
		email, _ := domain.NewEmail("user@example.com")
		tenant1 := domain.NewID()
		tenant2 := domain.NewID()
		createdBy := domain.NewID()

		link1, _ := NewMagicLink(email, tenant1, createdBy)
		link2, _ := NewMagicLink(email, tenant2, createdBy)

		// Same email, different tenants, should have different IDs and tokens
		assert.NotEqual(t, link1.ID, link2.ID)
		assert.NotEqual(t, link1.Token, link2.Token)
		assert.NotNil(t, link1.TenantID)
		assert.NotNil(t, link2.TenantID)
		assert.Equal(t, tenant1, *link1.TenantID)
		assert.Equal(t, tenant2, *link2.TenantID)
	})
}
