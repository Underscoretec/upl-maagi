package domain

import (
	"time"
	
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// AuthenticatableUser defines the interface for users that can be authenticated
type AuthenticatableUser interface {
	// Core identity
	GetID() domain.ID
	GetTenantID() domain.ID
	GetEmail() domain.Email
	GetFirstName() string
	GetLastName() string
	GetLegacyUserType() string
	GetStatus() userDomain.UserStatus
	
	// Authentication methods
	VerifyPassword(password string) bool
	RecordLogin()
	GetLastLoginAt() *time.Time
	
	// Status checks
	IsActive() bool
	IsEmailVerified() bool
	
	// Profile
	FullName() string
	
	// Domain events
	GetEvents() []domain.DomainEvent
	ClearEvents()
	IncrementVersion()
	AddEvent(event domain.DomainEvent)
}

// AuthorizableUser defines the interface for users with authorization capabilities
type AuthorizableUser interface {
	AuthenticatableUser
	
	// Role management
	AddRole(role userDomain.Role) error
	RemoveRole(roleID domain.ID) error
	GetRoleNames() []string
	
	// Permissions
	GetPermissions() map[string][]string
	HasPermission(resource, action string) bool
}