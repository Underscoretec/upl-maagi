package domain

import (
	"maagi/internal/shared/domain"
	"regexp"
	"strings"
)

// Role represents a role in the RBAC system with enhanced capabilities
type Role struct {
	domain.AggregateRoot
	Name        string       `json:"name"`
	Slug        string       `json:"slug"`
	Description string       `json:"description"`
	IsSystem    bool         `json:"is_system"` // System roles cannot be deleted
	IsCustom    bool         `json:"is_custom"` // true = tenant-added via the API (counts against the custom_roles quota); false = template-provisioned
	Permissions []Permission `json:"permissions"`

	// Enhanced Role System Fields
	Category          string         `json:"category"`                 // system, agency, external, service
	UIProfile         string         `json:"ui_profile"`               // UI profile for frontend routing
	OrganizationLevel int            `json:"organization_level"`       // Hierarchy level (1-9)
	ParentRoleID      *domain.ID     `json:"parent_role_id,omitempty"` // For role hierarchy
	ParentRole        *Role          `json:"parent_role,omitempty"`
	ChildRoles        []Role         `json:"child_roles,omitempty"`
	Department        string         `json:"department,omitempty"` // Organizational department
	Metadata          domain.JSONMap `json:"metadata"`             // Extensible metadata

	// Note: Users relationship is handled by User entity to avoid circular dependency
}

// Permission represents a permission in the RBAC system
type Permission struct {
	domain.Entity
	Name        string `json:"name"`
	Slug        string `json:"slug"` // Added slug field to match database
	Description string `json:"description"`
	Category    string `json:"category"` // Added category field to match database
	Resource    string `json:"resource"` // Computed from slug, not stored
	Action      string `json:"action"`   // Computed from slug, not stored
	Scope       string `json:"scope"`    // tenant, own, all
	Roles       []Role `json:"roles"`
}

// PolicyEffect represents the effect of a policy
type PolicyEffect string

const (
	PolicyEffectAllow PolicyEffect = "allow"
	PolicyEffectDeny  PolicyEffect = "deny"
)

// Policy represents a policy in the PBAC system
type Policy struct {
	domain.AggregateRoot
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Effect      PolicyEffect           `json:"effect"`
	Rules       []PolicyRule           `json:"rules"`
	Conditions  map[string]interface{} `json:"conditions"`
	IsActive    bool                   `json:"is_active"`
}

// PolicyRule represents a rule within a policy
type PolicyRule struct {
	Resources []string `json:"resources"`
	Actions   []string `json:"actions"`
}

// NewRole creates a new role
func NewRole(name, description string, tenantID domain.ID) (*Role, error) {
	if name == "" {
		return nil, domain.NewValidationError("name", "role name is required")
	}

	role := &Role{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Name:          name,
		Slug:          GenerateSlug(name),
		Description:   description,
		IsSystem:      false,
		Permissions:   make([]Permission, 0),
	}

	// Emit domain event
	role.AddEvent(NewRoleCreatedEvent(role.ID, role.TenantID, name))

	return role, nil
}

// NewSystemRole creates a new system role
func NewSystemRole(name, description string, tenantID domain.ID) (*Role, error) {
	role, err := NewRole(name, description, tenantID)
	if err != nil {
		return nil, err
	}

	role.IsSystem = true
	role.Category = "system"
	return role, nil
}

// UpdateRole updates the role details
func (r *Role) UpdateRole(name, description string) error {
	if name == "" {
		return domain.NewValidationError("name", "role name is required")
	}

	r.Name = name
	r.Slug = GenerateSlug(name)
	r.Description = description
	r.IncrementVersion()

	// Emit domain event
	r.AddEvent(NewRoleUpdatedEvent(r.ID, r.TenantID, name))

	return nil
}

// AddPermission adds a permission to the role
func (r *Role) AddPermission(permission Permission) error {
	// Check if role already has this permission
	for _, existingPermission := range r.Permissions {
		if existingPermission.ID == permission.ID {
			return domain.NewDomainError("permission_already_assigned", "role already has this permission")
		}
	}

	r.Permissions = append(r.Permissions, permission)
	r.IncrementVersion()

	// Emit domain event
	r.AddEvent(NewRolePermissionAddedEvent(r.ID, r.TenantID, permission.ID, permission.Name))

	return nil
}

// RemovePermission removes a permission from the role
func (r *Role) RemovePermission(permissionID domain.ID) error {
	for i, permission := range r.Permissions {
		if permission.ID == permissionID {
			r.Permissions = append(r.Permissions[:i], r.Permissions[i+1:]...)
			r.IncrementVersion()

			// Emit domain event
			r.AddEvent(NewRolePermissionRemovedEvent(r.ID, r.TenantID, permissionID, permission.Name))
			return nil
		}
	}

	return domain.NewDomainError("permission_not_found", "role does not have this permission")
}

// CanBeDeleted returns true if the role can be deleted
// Note: User count checking will be handled by services to avoid circular dependency
func (r *Role) CanBeDeleted() bool {
	return !r.IsSystem
}

// Delete marks the role for deletion
func (r *Role) Delete() error {
	if !r.CanBeDeleted() {
		return domain.NewDomainError("cannot_delete_system_role", "system roles cannot be deleted")
	}

	// Emit domain event
	r.AddEvent(NewRoleDeletedEvent(r.ID, r.TenantID, r.Name))

	return nil
}

// NewPermission creates a new permission
func NewPermission(name, description, resource, action, scope string) (*Permission, error) {
	if name == "" {
		return nil, domain.NewValidationError("name", "permission name is required")
	}

	if resource == "" {
		return nil, domain.NewValidationError("resource", "resource is required")
	}

	if action == "" {
		return nil, domain.NewValidationError("action", "action is required")
	}

	if scope == "" {
		scope = "tenant" // Default scope
	}

	permission := &Permission{
		Entity: domain.Entity{
			ID: domain.NewID(),
		},
		Name:        name,
		Description: description,
		Resource:    resource,
		Action:      action,
		Scope:       scope,
	}

	return permission, nil
}

// NewPolicy creates a new policy
func NewPolicy(name, description string, effect PolicyEffect, tenantID domain.ID) (*Policy, error) {
	if name == "" {
		return nil, domain.NewValidationError("name", "policy name is required")
	}

	policy := &Policy{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Name:          name,
		Description:   description,
		Effect:        effect,
		Rules:         make([]PolicyRule, 0),
		Conditions:    make(map[string]interface{}),
		IsActive:      true,
	}

	// Emit domain event
	policy.AddEvent(NewPolicyCreatedEvent(policy.ID, policy.TenantID, name, string(effect)))

	return policy, nil
}

// AddRule adds a rule to the policy
func (p *Policy) AddRule(resources, actions []string) error {
	if len(resources) == 0 {
		return domain.NewValidationError("resources", "at least one resource is required")
	}

	if len(actions) == 0 {
		return domain.NewValidationError("actions", "at least one action is required")
	}

	rule := PolicyRule{
		Resources: resources,
		Actions:   actions,
	}

	p.Rules = append(p.Rules, rule)
	p.IncrementVersion()

	return nil
}

// AddCondition adds a condition to the policy
func (p *Policy) AddCondition(key string, value interface{}) error {
	if key == "" {
		return domain.NewValidationError("key", "condition key is required")
	}

	p.Conditions[key] = value
	p.IncrementVersion()

	return nil
}

// Activate activates the policy
func (p *Policy) Activate() {
	if !p.IsActive {
		p.IsActive = true
		p.IncrementVersion()

		// Emit domain event
		p.AddEvent(NewPolicyActivatedEvent(p.ID, p.TenantID, p.Name))
	}
}

// Deactivate deactivates the policy
func (p *Policy) Deactivate() {
	if p.IsActive {
		p.IsActive = false
		p.IncrementVersion()

		// Emit domain event
		p.AddEvent(NewPolicyDeactivatedEvent(p.ID, p.TenantID, p.Name))
	}
}

// TableName returns the table name for GORM
func (Role) TableName() string {
	return "identity.roles"
}

// TableName returns the table name for GORM
func (Permission) TableName() string {
	return "identity.permissions"
}

// DeriveResourceAction parses the slug into Resource and Action (resource:action[:scope]).
// Resource/Action are gorm:"-" (computed, not stored); the sqlc/pgx PermissionRepository
// applies this same derivation on read (permission_repository_impl.go). Formerly a GORM
// AfterFind hook — kept as a plain method so this file no longer imports gorm.io/gorm.
// (The gorm:"..." struct tags remain: several integration-test harnesses still AutoMigrate
// User/Role/Permission/Policy and depend on them; per the master plan Cat-D tags are removed
// only after every repo AND test harness for the entity is GORM-free.)
func (p *Permission) DeriveResourceAction() {
	if p.Slug != "" {
		parts := strings.Split(p.Slug, ":")
		if len(parts) >= 2 {
			p.Resource = parts[0]
			p.Action = parts[1]
		}
	}
}

// TableName returns the table name for GORM
func (Policy) TableName() string {
	return "identity.policies"
}

// GenerateSlug creates a URL-friendly slug from a role name
func GenerateSlug(name string) string {
	// Convert to lowercase
	slug := strings.ToLower(name)

	// Replace spaces and special characters with underscores
	re := regexp.MustCompile(`[^a-z0-9]+`)
	slug = re.ReplaceAllString(slug, "_")

	// Remove leading and trailing underscores
	slug = strings.Trim(slug, "_")

	return slug
}

// Enhanced Role Management Methods for Unified System

// SetHierarchy sets the parent role for role hierarchy
func (r *Role) SetHierarchy(parentRole *Role) error {
	if parentRole != nil {
		// Prevent circular dependencies
		if r.ID == parentRole.ID {
			return domain.NewDomainError("circular_hierarchy", "role cannot be its own parent")
		}

		// Check for circular dependency in parent chain
		if r.wouldCreateCircularDependency(parentRole) {
			return domain.NewDomainError("circular_hierarchy", "would create circular dependency in role hierarchy")
		}

		r.ParentRoleID = &parentRole.ID
		r.ParentRole = parentRole

		// Inherit organization level (parent level + 1)
		r.OrganizationLevel = parentRole.OrganizationLevel + 1
	} else {
		r.ParentRoleID = nil
		r.ParentRole = nil
	}

	r.IncrementVersion()

	// Emit domain event
	parentRoleID := domain.NewID() // Empty ID
	parentRoleName := ""
	if parentRole != nil {
		parentRoleID = parentRole.ID
		parentRoleName = parentRole.Name
	}
	r.AddEvent(NewRoleHierarchyChangedEvent(r.ID, r.TenantID, r.Name, parentRoleID, parentRoleName))

	return nil
}

// wouldCreateCircularDependency checks if setting a parent would create a circular dependency
func (r *Role) wouldCreateCircularDependency(potentialParent *Role) bool {
	current := potentialParent
	maxDepth := 10 // Prevent infinite loops

	for current != nil && maxDepth > 0 {
		if current.ID == r.ID {
			return true
		}
		current = current.ParentRole
		maxDepth--
	}

	return false
}

// GetEffectivePermissions returns all permissions including inherited ones from parent roles
func (r *Role) GetEffectivePermissions() map[string][]string {
	permissions := make(map[string][]string)

	// Add own permissions
	for _, permission := range r.Permissions {
		if _, exists := permissions[permission.Resource]; !exists {
			permissions[permission.Resource] = make([]string, 0)
		}
		permissions[permission.Resource] = append(permissions[permission.Resource], permission.Action)
	}

	// Add inherited permissions from parent roles
	if r.ParentRole != nil {
		parentPermissions := r.ParentRole.GetEffectivePermissions()
		for resource, actions := range parentPermissions {
			if _, exists := permissions[resource]; !exists {
				permissions[resource] = make([]string, 0)
			}

			// Merge actions, avoiding duplicates
			for _, action := range actions {
				found := false
				for _, existingAction := range permissions[resource] {
					if existingAction == action {
						found = true
						break
					}
				}
				if !found {
					permissions[resource] = append(permissions[resource], action)
				}
			}
		}
	}

	return permissions
}

// HasEffectivePermission checks if role has permission including inherited permissions
func (r *Role) HasEffectivePermission(resource, action string) bool {
	permissions := r.GetEffectivePermissions()
	if actions, exists := permissions[resource]; exists {
		for _, a := range actions {
			if a == action || a == "*" {
				return true
			}
		}
	}
	return false
}

// GetHierarchyPath returns the full path from root to this role
func (r *Role) GetHierarchyPath() []Role {
	path := make([]Role, 0)
	current := r

	// Build path from current role up to root
	for current != nil {
		path = append([]Role{*current}, path...) // Prepend to maintain order
		current = current.ParentRole
	}

	return path
}

// GetAncestors returns all ancestor roles (parents, grandparents, etc.)
func (r *Role) GetAncestors() []Role {
	ancestors := make([]Role, 0)
	current := r.ParentRole

	for current != nil {
		ancestors = append(ancestors, *current)
		current = current.ParentRole
	}

	return ancestors
}

// IsDescendantOf checks if this role is a descendant of another role
func (r *Role) IsDescendantOf(ancestorRole Role) bool {
	current := r.ParentRole

	for current != nil {
		if current.ID == ancestorRole.ID {
			return true
		}
		current = current.ParentRole
	}

	return false
}

// CanManageRole checks if this role can manage (assign/revoke) another role
func (r *Role) CanManageRole(targetRole Role) bool {
	// Check metadata for explicit role management permissions
	if canManage, exists := r.Metadata["can_manage_roles"]; exists {
		if manageable, ok := canManage.([]interface{}); ok {
			for _, managedRole := range manageable {
				if managedRole.(string) == targetRole.Slug {
					return true
				}
			}
		}
	}

	// Default rule: can manage roles at same level or below in hierarchy
	return r.OrganizationLevel <= targetRole.OrganizationLevel
}

// IsSystemRole returns true if this is a protected system role
func (r *Role) IsSystemRole() bool {
	return r.IsSystem || r.Category == "system"
}

// GetUIProfile returns the UI profile for frontend routing
func (r *Role) GetUIProfile() string {
	if r.UIProfile != "" {
		return r.UIProfile
	}

	// Fallback based on category
	switch r.Category {
	case "system":
		return "admin_dashboard"
	case "agency":
		return "agency_dashboard"
	case "external":
		return "owner_portal"
	case "service":
		return "vendor_portal"
	default:
		return "agency_dashboard"
	}
}

// SetDepartment assigns the role to a department
func (r *Role) SetDepartment(department string) {
	r.Department = department
	r.IncrementVersion()

	// Emit domain event
	r.AddEvent(NewRoleDepartmentChangedEvent(r.ID, r.TenantID, r.Name, department))
}

// SetCategory sets the role category
func (r *Role) SetCategory(category string) error {
	validCategories := []string{"system", "agency", "external", "service"}

	isValid := false
	for _, valid := range validCategories {
		if category == valid {
			isValid = true
			break
		}
	}

	if !isValid {
		return domain.NewValidationError("category", "invalid role category")
	}

	r.Category = category
	r.IncrementVersion()

	// Emit domain event
	r.AddEvent(NewRoleCategoryChangedEvent(r.ID, r.TenantID, r.Name, category))

	return nil
}

// SetUIProfile sets the UI profile for the role
func (r *Role) SetUIProfile(profile string) {
	r.UIProfile = profile
	r.IncrementVersion()

	// Emit domain event
	r.AddEvent(NewRoleUIProfileChangedEvent(r.ID, r.TenantID, r.Name, profile))
}

// SetMetadata updates role metadata
func (r *Role) SetMetadata(key string, value interface{}) {
	if r.Metadata == nil {
		r.Metadata = make(domain.JSONMap)
	}

	r.Metadata[key] = value
	r.IncrementVersion()
}

// GetMetadata retrieves metadata value
func (r *Role) GetMetadata(key string) (interface{}, bool) {
	if r.Metadata == nil {
		return nil, false
	}

	value, exists := r.Metadata[key]
	return value, exists
}
