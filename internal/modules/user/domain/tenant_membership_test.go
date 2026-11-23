package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestNewTenantMembership_SetsDefaults(t *testing.T) {
	userID := domain.NewID()
	tenantID := domain.NewID()

	m := NewTenantMembership(userID, tenantID, nil, "")

	assert.False(t, m.ID.IsEmpty(), "ID should be generated")
	assert.Equal(t, userID, m.UserID)
	assert.Equal(t, tenantID, m.TenantID)
	assert.Nil(t, m.RoleID, "RoleID should be nil when not provided")
	assert.Equal(t, MembershipStatusActive, m.Status)
	assert.Equal(t, "fr", m.PreferredLanguage, "empty language should default to 'fr'")
	assert.False(t, m.JoinedAt.IsZero(), "JoinedAt should be set")
	assert.False(t, m.CreatedAt.IsZero(), "CreatedAt should be set")
	assert.False(t, m.UpdatedAt.IsZero(), "UpdatedAt should be set")
}

func TestNewTenantMembership_ExplicitLanguage(t *testing.T) {
	userID := domain.NewID()
	tenantID := domain.NewID()

	m := NewTenantMembership(userID, tenantID, nil, "en")

	assert.Equal(t, "en", m.PreferredLanguage)
}

func TestNewTenantMembership_WithRoleID(t *testing.T) {
	userID := domain.NewID()
	tenantID := domain.NewID()
	roleID := domain.NewID()

	m := NewTenantMembership(userID, tenantID, &roleID, "fr")

	require.NotNil(t, m.RoleID)
	assert.Equal(t, roleID, *m.RoleID)
}

func TestTenantMembership_IsActive(t *testing.T) {
	userID := domain.NewID()
	tenantID := domain.NewID()

	t.Run("active status returns true", func(t *testing.T) {
		m := NewTenantMembership(userID, tenantID, nil, "fr")
		assert.True(t, m.IsActive())
	})

	t.Run("suspended status returns false", func(t *testing.T) {
		m := NewTenantMembership(userID, tenantID, nil, "fr")
		m.Status = MembershipStatusSuspended
		assert.False(t, m.IsActive())
	})

	t.Run("removed status returns false", func(t *testing.T) {
		m := NewTenantMembership(userID, tenantID, nil, "fr")
		m.Status = MembershipStatusRemoved
		assert.False(t, m.IsActive())
	})
}

func TestTenantMembership_Suspend(t *testing.T) {
	userID := domain.NewID()
	tenantID := domain.NewID()

	m := NewTenantMembership(userID, tenantID, nil, "fr")
	require.True(t, m.IsActive())

	before := m.UpdatedAt
	m.Suspend()

	assert.Equal(t, MembershipStatusSuspended, m.Status)
	assert.False(t, m.IsActive())
	assert.True(t, m.UpdatedAt.Equal(before) || m.UpdatedAt.After(before),
		"UpdatedAt should be same or newer after Suspend")
}

func TestTenantMembership_Remove(t *testing.T) {
	userID := domain.NewID()
	tenantID := domain.NewID()

	m := NewTenantMembership(userID, tenantID, nil, "fr")
	require.True(t, m.IsActive())

	before := m.UpdatedAt
	m.Remove()

	assert.Equal(t, MembershipStatusRemoved, m.Status)
	assert.False(t, m.IsActive())
	assert.True(t, m.UpdatedAt.Equal(before) || m.UpdatedAt.After(before),
		"UpdatedAt should be same or newer after Remove")
}

func TestTenantMembership_TableName(t *testing.T) {
	m := TenantMembership{}
	assert.Equal(t, "identity.tenant_memberships", m.TableName())
}
