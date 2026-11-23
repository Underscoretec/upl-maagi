package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Membership status constants
const (
	MembershipStatusActive    = "active"
	MembershipStatusSuspended = "suspended"
	MembershipStatusRemoved   = "removed"
)

// TenantMembership links a user identity to a tenant with per-tenant role and language.
// It does NOT embed BaseEntity because the membership itself IS the tenant link —
// embedding a TenantID inside a BaseEntity would be circular.
type TenantMembership struct {
	ID                domain.ID  `json:"id"`
	UserID            domain.ID  `json:"user_id"`
	TenantID          domain.ID  `json:"tenant_id"`
	RoleID            *domain.ID `json:"role_id,omitempty"`
	Status            string     `json:"status"`
	PreferredLanguage string     `json:"preferred_language"`
	JoinedAt          time.Time  `json:"joined_at"`
	InvitedBy         *domain.ID `json:"invited_by,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// TableName specifies the database table for GORM.
func (TenantMembership) TableName() string {
	return "identity.tenant_memberships"
}

// NewTenantMembership creates a new TenantMembership with sensible defaults.
// preferredLanguage defaults to "fr" when empty.
func NewTenantMembership(
	userID domain.ID,
	tenantID domain.ID,
	roleID *domain.ID,
	preferredLanguage string,
) *TenantMembership {
	if preferredLanguage == "" {
		preferredLanguage = "fr"
	}

	now := time.Now().UTC()
	return &TenantMembership{
		ID:                domain.NewID(),
		UserID:            userID,
		TenantID:          tenantID,
		RoleID:            roleID,
		Status:            MembershipStatusActive,
		PreferredLanguage: preferredLanguage,
		JoinedAt:          now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// IsActive returns true when the membership is in the active state.
func (m *TenantMembership) IsActive() bool {
	return m.Status == MembershipStatusActive
}

// Suspend marks the membership as suspended.
// Suspended memberships prevent the user from accessing the tenant until reinstated.
func (m *TenantMembership) Suspend() {
	m.Status = MembershipStatusSuspended
	m.UpdatedAt = time.Now().UTC()
}

// Remove marks the membership as removed.
// A removed membership is a soft-delete; the record is retained for audit purposes.
func (m *TenantMembership) Remove() {
	m.Status = MembershipStatusRemoved
	m.UpdatedAt = time.Now().UTC()
}
