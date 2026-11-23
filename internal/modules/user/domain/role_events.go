package domain

import (
	"maagi/internal/shared/domain"
)

// Role-related domain events

// RoleCreatedEvent is emitted when a role is created
type RoleCreatedEvent struct {
	domain.BaseDomainEvent
	RoleID   domain.ID `json:"role_id"`
	TenantID domain.ID `json:"tenant_id"`
	RoleName string    `json:"role_name"`
}

func NewRoleCreatedEvent(roleID, tenantID domain.ID, roleName string) *RoleCreatedEvent {
	return &RoleCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.role.created", roleID, "role", domain.ID{}, tenantID),
		RoleID:          roleID,
		TenantID:        tenantID,
		RoleName:        roleName,
	}
}

// RoleUpdatedEvent is emitted when a role is updated
type RoleUpdatedEvent struct {
	domain.BaseDomainEvent
	RoleID   domain.ID `json:"role_id"`
	TenantID domain.ID `json:"tenant_id"`
	RoleName string    `json:"role_name"`
}

func NewRoleUpdatedEvent(roleID, tenantID domain.ID, roleName string) *RoleUpdatedEvent {
	return &RoleUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.role.updated", roleID, "role", domain.ID{}, tenantID),
		RoleID:          roleID,
		TenantID:        tenantID,
		RoleName:        roleName,
	}
}

// RoleDeletedEvent is emitted when a role is deleted
type RoleDeletedEvent struct {
	domain.BaseDomainEvent
	RoleID   domain.ID `json:"role_id"`
	TenantID domain.ID `json:"tenant_id"`
	RoleName string    `json:"role_name"`
}

func NewRoleDeletedEvent(roleID, tenantID domain.ID, roleName string) *RoleDeletedEvent {
	return &RoleDeletedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.role.deleted", roleID, "role", domain.ID{}, tenantID),
		RoleID:          roleID,
		TenantID:        tenantID,
		RoleName:        roleName,
	}
}

// RolePermissionAddedEvent is emitted when a permission is added to a role
type RolePermissionAddedEvent struct {
	domain.BaseDomainEvent
	RoleID         domain.ID `json:"role_id"`
	TenantID       domain.ID `json:"tenant_id"`
	PermissionID   domain.ID `json:"permission_id"`
	PermissionName string    `json:"permission_name"`
}

func NewRolePermissionAddedEvent(roleID, tenantID, permissionID domain.ID, permissionName string) *RolePermissionAddedEvent {
	return &RolePermissionAddedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.role.permission_added", roleID, "role", domain.ID{}, tenantID),
		RoleID:          roleID,
		TenantID:        tenantID,
		PermissionID:    permissionID,
		PermissionName:  permissionName,
	}
}

// RolePermissionRemovedEvent is emitted when a permission is removed from a role
type RolePermissionRemovedEvent struct {
	domain.BaseDomainEvent
	RoleID         domain.ID `json:"role_id"`
	TenantID       domain.ID `json:"tenant_id"`
	PermissionID   domain.ID `json:"permission_id"`
	PermissionName string    `json:"permission_name"`
}

func NewRolePermissionRemovedEvent(roleID, tenantID, permissionID domain.ID, permissionName string) *RolePermissionRemovedEvent {
	return &RolePermissionRemovedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.role.permission_removed", roleID, "role", domain.ID{}, tenantID),
		RoleID:          roleID,
		TenantID:        tenantID,
		PermissionID:    permissionID,
		PermissionName:  permissionName,
	}
}

// Policy-related domain events

// PolicyCreatedEvent is emitted when a policy is created
type PolicyCreatedEvent struct {
	domain.BaseDomainEvent
	PolicyID     domain.ID `json:"policy_id"`
	TenantID     domain.ID `json:"tenant_id"`
	PolicyName   string    `json:"policy_name"`
	PolicyEffect string    `json:"policy_effect"`
}

func NewPolicyCreatedEvent(policyID, tenantID domain.ID, policyName, policyEffect string) *PolicyCreatedEvent {
	return &PolicyCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.policy.created", policyID, "policy", domain.ID{}, tenantID),
		PolicyID:        policyID,
		TenantID:        tenantID,
		PolicyName:      policyName,
		PolicyEffect:    policyEffect,
	}
}

// PolicyActivatedEvent is emitted when a policy is activated
type PolicyActivatedEvent struct {
	domain.BaseDomainEvent
	PolicyID   domain.ID `json:"policy_id"`
	TenantID   domain.ID `json:"tenant_id"`
	PolicyName string    `json:"policy_name"`
}

func NewPolicyActivatedEvent(policyID, tenantID domain.ID, policyName string) *PolicyActivatedEvent {
	return &PolicyActivatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.policy.activated", policyID, "policy", domain.ID{}, tenantID),
		PolicyID:        policyID,
		TenantID:        tenantID,
		PolicyName:      policyName,
	}
}

// PolicyDeactivatedEvent is emitted when a policy is deactivated
type PolicyDeactivatedEvent struct {
	domain.BaseDomainEvent
	PolicyID   domain.ID `json:"policy_id"`
	TenantID   domain.ID `json:"tenant_id"`
	PolicyName string    `json:"policy_name"`
}

func NewPolicyDeactivatedEvent(policyID, tenantID domain.ID, policyName string) *PolicyDeactivatedEvent {
	return &PolicyDeactivatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.policy.deactivated", policyID, "policy", domain.ID{}, tenantID),
		PolicyID:        policyID,
		TenantID:        tenantID,
		PolicyName:      policyName,
	}
}

// User-Role relationship events

// UserRoleAddedEvent is emitted when a role is assigned to a user
type UserRoleAddedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
	RoleID   domain.ID `json:"role_id"`
	RoleName string    `json:"role_name"`
}

func NewUserRoleAddedEvent(userID, tenantID, roleID domain.ID, roleName string) *UserRoleAddedEvent {
	return &UserRoleAddedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.role_added", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
		RoleID:          roleID,
		RoleName:        roleName,
	}
}

// UserRoleRemovedEvent is emitted when a role is removed from a user
type UserRoleRemovedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
	RoleID   domain.ID `json:"role_id"`
	RoleName string    `json:"role_name"`
}

func NewUserRoleRemovedEvent(userID, tenantID, roleID domain.ID, roleName string) *UserRoleRemovedEvent {
	return &UserRoleRemovedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.role_removed", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
		RoleID:          roleID,
		RoleName:        roleName,
	}
}

// Enhanced Role Events for Unified System

// RoleHierarchyChangedEvent is emitted when a role's hierarchy changes
type RoleHierarchyChangedEvent struct {
	domain.BaseDomainEvent
	RoleID         domain.ID `json:"role_id"`
	TenantID       domain.ID `json:"tenant_id"`
	RoleName       string    `json:"role_name"`
	ParentRoleID   domain.ID `json:"parent_role_id"`
	ParentRoleName string    `json:"parent_role_name"`
}

func NewRoleHierarchyChangedEvent(roleID, tenantID domain.ID, roleName string, parentRoleID domain.ID, parentRoleName string) *RoleHierarchyChangedEvent {
	return &RoleHierarchyChangedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("role.hierarchy_changed", roleID, "role", roleID, tenantID),
		RoleID:          roleID,
		TenantID:        tenantID,
		RoleName:        roleName,
		ParentRoleID:    parentRoleID,
		ParentRoleName:  parentRoleName,
	}
}

// RoleDepartmentChangedEvent is emitted when a role's department changes
type RoleDepartmentChangedEvent struct {
	domain.BaseDomainEvent
	RoleID     domain.ID `json:"role_id"`
	TenantID   domain.ID `json:"tenant_id"`
	RoleName   string    `json:"role_name"`
	Department string    `json:"department"`
}

func NewRoleDepartmentChangedEvent(roleID, tenantID domain.ID, roleName, department string) *RoleDepartmentChangedEvent {
	return &RoleDepartmentChangedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("role.department_changed", roleID, "role", roleID, tenantID),
		RoleID:          roleID,
		TenantID:        tenantID,
		RoleName:        roleName,
		Department:      department,
	}
}

// RoleCategoryChangedEvent is emitted when a role's category changes
type RoleCategoryChangedEvent struct {
	domain.BaseDomainEvent
	RoleID   domain.ID `json:"role_id"`
	TenantID domain.ID `json:"tenant_id"`
	RoleName string    `json:"role_name"`
	Category string    `json:"category"`
}

func NewRoleCategoryChangedEvent(roleID, tenantID domain.ID, roleName, category string) *RoleCategoryChangedEvent {
	return &RoleCategoryChangedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("role.category_changed", roleID, "role", roleID, tenantID),
		RoleID:          roleID,
		TenantID:        tenantID,
		RoleName:        roleName,
		Category:        category,
	}
}

// RoleUIProfileChangedEvent is emitted when a role's UI profile changes
type RoleUIProfileChangedEvent struct {
	domain.BaseDomainEvent
	RoleID    domain.ID `json:"role_id"`
	TenantID  domain.ID `json:"tenant_id"`
	RoleName  string    `json:"role_name"`
	UIProfile string    `json:"ui_profile"`
}

func NewRoleUIProfileChangedEvent(roleID, tenantID domain.ID, roleName, uiProfile string) *RoleUIProfileChangedEvent {
	return &RoleUIProfileChangedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("role.ui_profile_changed", roleID, "role", roleID, tenantID),
		RoleID:          roleID,
		TenantID:        tenantID,
		RoleName:        roleName,
		UIProfile:       uiProfile,
	}
}