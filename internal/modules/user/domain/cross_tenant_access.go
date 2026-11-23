package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// CrossTenantAccessType represents the type of cross-tenant access
type CrossTenantAccessType string

const (
	CrossTenantAccessFullAdmin CrossTenantAccessType = "full_admin"
	CrossTenantAccessReadOnly  CrossTenantAccessType = "read_only"
	CrossTenantAccessSupport   CrossTenantAccessType = "support"
	CrossTenantAccessAudit     CrossTenantAccessType = "audit"
)

// CrossTenantAccess represents a grant allowing a system admin to access an agency tenant
type CrossTenantAccess struct {
	domain.BaseEntity
	UserID         domain.ID             ` json:"user_id"`
	SourceTenantID domain.ID             ` json:"source_tenant_id"`
	TargetTenantID domain.ID             ` json:"target_tenant_id"`
	AccessType     CrossTenantAccessType ` json:"access_type"`
	Permissions    []byte                ` json:"permissions,omitempty"`
	GrantedBy      domain.ID             ` json:"granted_by"`
	GrantedAt      time.Time             ` json:"granted_at"`
	ExpiresAt      *time.Time            ` json:"expires_at,omitempty"`
	RevokedAt      *time.Time            ` json:"revoked_at,omitempty"`
	RevokedBy      *domain.ID            ` json:"revoked_by,omitempty"`
	IsActive       bool                  ` json:"is_active"`
	Metadata       domain.JSONMap        ` json:"metadata,omitempty"`
}

// TableName specifies the database table name
func (CrossTenantAccess) TableName() string {
	return "identity.cross_tenant_access"
}

// NewCrossTenantAccess creates a new cross-tenant access grant
func NewCrossTenantAccess(
	userID domain.ID,
	targetTenantID domain.ID,
	accessType CrossTenantAccessType,
	grantedBy domain.ID,
	expiresAt *time.Time,
) *CrossTenantAccess {
	// System tenant ID is well-known
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")

	now := time.Now().UTC()
	accessID := domain.NewID()

	access := &CrossTenantAccess{
		BaseEntity:     domain.NewBaseEntity(accessID, systemTenantID, domain.ID{}),
		UserID:         userID,
		SourceTenantID: systemTenantID,
		TargetTenantID: targetTenantID,
		AccessType:     accessType,
		Permissions:    []byte("[]"),
		GrantedBy:      grantedBy,
		GrantedAt:      now,
		ExpiresAt:      expiresAt,
		IsActive:       true,
		Metadata:       make(domain.JSONMap),
	}

	return access
}

// IsExpired checks if the access grant has expired
func (a *CrossTenantAccess) IsExpired() bool {
	if a.ExpiresAt == nil {
		return false // No expiration
	}
	return time.Now().After(*a.ExpiresAt)
}

// IsValid checks if the access grant is currently valid
func (a *CrossTenantAccess) IsValid() bool {
	return a.IsActive && !a.IsExpired() && a.RevokedAt == nil
}

// Revoke revokes the cross-tenant access
func (a *CrossTenantAccess) Revoke(revokedBy domain.ID, reason string) error {
	if !a.IsActive {
		return domain.NewValidationError("access", "access is already revoked")
	}

	now := time.Now().UTC()
	a.IsActive = false
	a.RevokedAt = &now
	a.RevokedBy = &revokedBy

	if reason != "" {
		a.Metadata["revocation_reason"] = reason
	}

	return nil
}

// Extend extends the expiration time of the access grant
func (a *CrossTenantAccess) Extend(newExpiresAt *time.Time, extendedBy domain.ID) error {
	if !a.IsActive {
		return domain.NewValidationError("access", "cannot extend revoked access")
	}

	if newExpiresAt != nil && newExpiresAt.Before(time.Now()) {
		return domain.NewValidationError("expires_at", "expiration time cannot be in the past")
	}

	oldExpiresAt := a.ExpiresAt
	a.ExpiresAt = newExpiresAt
	a.Metadata["extended_by"] = extendedBy.String()
	a.Metadata["extended_at"] = time.Now().UTC().Format(time.RFC3339)

	if oldExpiresAt != nil {
		a.Metadata["previous_expires_at"] = oldExpiresAt.Format(time.RFC3339)
	}

	return nil
}

// HasPermission checks if the access grant includes a specific permission
func (a *CrossTenantAccess) HasPermission(permission string) bool {
	if !a.IsValid() {
		return false
	}

	// Full admin has all permissions
	if a.AccessType == CrossTenantAccessFullAdmin {
		return true
	}

	// For other access types, would need to parse JSON permissions
	// For now, return false for non-full-admin access types
	return false
}

// Domain Events

// CrossTenantAccessGrantedEvent is raised when cross-tenant access is granted
type CrossTenantAccessGrantedEvent struct {
	domain.BaseDomainEvent
	AccessID       domain.ID
	UserID         domain.ID
	TargetTenantID domain.ID
	AccessType     CrossTenantAccessType
	GrantedBy      domain.ID
}

// NewCrossTenantAccessGrantedEvent creates a new access granted event
func NewCrossTenantAccessGrantedEvent(
	accessID domain.ID,
	userID domain.ID,
	targetTenantID domain.ID,
	accessType CrossTenantAccessType,
	grantedBy domain.ID,
) *CrossTenantAccessGrantedEvent {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")

	return &CrossTenantAccessGrantedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"cross_tenant_access.granted",
			accessID,
			"CrossTenantAccess",
			userID,
			systemTenantID,
		),
		AccessID:       accessID,
		UserID:         userID,
		TargetTenantID: targetTenantID,
		AccessType:     accessType,
		GrantedBy:      grantedBy,
	}
}

// CrossTenantAccessRevokedEvent is raised when cross-tenant access is revoked
type CrossTenantAccessRevokedEvent struct {
	domain.BaseDomainEvent
	AccessID       domain.ID
	UserID         domain.ID
	TargetTenantID domain.ID
	RevokedBy      domain.ID
	Reason         string
}

// NewCrossTenantAccessRevokedEvent creates a new access revoked event
func NewCrossTenantAccessRevokedEvent(
	accessID domain.ID,
	userID domain.ID,
	targetTenantID domain.ID,
	revokedBy domain.ID,
	reason string,
) *CrossTenantAccessRevokedEvent {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")

	return &CrossTenantAccessRevokedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"cross_tenant_access.revoked",
			accessID,
			"CrossTenantAccess",
			userID,
			systemTenantID,
		),
		AccessID:       accessID,
		UserID:         userID,
		TargetTenantID: targetTenantID,
		RevokedBy:      revokedBy,
		Reason:         reason,
	}
}

// CrossTenantAccessRepository defines the repository interface
type CrossTenantAccessRepository interface {
	// Create creates a new cross-tenant access grant
	Create(ctx context.Context, access *CrossTenantAccess) error

	// Update updates an existing cross-tenant access grant
	Update(ctx context.Context, access *CrossTenantAccess) error

	// FindByID finds an access grant by ID
	FindByID(ctx context.Context, id domain.ID) (*CrossTenantAccess, error)

	// FindByUserAndTarget finds an access grant for a user to a specific tenant
	FindByUserAndTarget(ctx context.Context, userID domain.ID, targetTenantID domain.ID) (*CrossTenantAccess, error)

	// FindActiveByUser finds all active access grants for a user
	FindActiveByUser(ctx context.Context, userID domain.ID) ([]*CrossTenantAccess, error)

	// FindByTargetTenant finds all access grants to a specific tenant
	FindByTargetTenant(ctx context.Context, targetTenantID domain.ID) ([]*CrossTenantAccess, error)

	// RevokeExpired revokes all expired access grants
	RevokeExpired(ctx context.Context) (int, error)

	// Delete deletes an access grant
	Delete(ctx context.Context, id domain.ID) error
}
