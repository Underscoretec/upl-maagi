package domain

import (
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"maagi/internal/shared/domain"
)

// User represents a user in the system with unified role-based authorization
type User struct {
	domain.AggregateRoot
	Email           domain.Email `json:"email"`
	PasswordHash    string       `json:"-"`
	FirstName       string       `json:"first_name"`
	LastName        string       `json:"last_name"`
	Phone           domain.Phone `json:"phone,omitempty"`
	Status          UserStatus   `json:"status"`
	LastLoginAt     *time.Time   `json:"last_login_at,omitempty"`
	EmailVerifiedAt *time.Time   `json:"email_verified_at,omitempty"`

	// Unified Role-based authorization
	Roles         []Role     `json:"roles"`
	PrimaryRoleID *domain.ID `json:"primary_role_id,omitempty"` // Main role for UI determination
	PrimaryRole   *Role      `json:"primary_role,omitempty"`
	DepartmentID  *domain.ID `json:"department_id,omitempty"`

	// Metadata
	PreferredLanguage string         `json:"preferred_language"`
	Metadata          domain.JSONMap `json:"metadata"`
}

// UserStatus represents the status of a user
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusPending   UserStatus = "pending"
)

// NewUser creates a new user with role-based authorization
func NewUser(email domain.Email, password, firstName, lastName string, tenantID domain.ID) (*User, error) {
	if firstName == "" {
		return nil, domain.NewValidationError("first_name", "first name is required")
	}

	if lastName == "" {
		return nil, domain.NewValidationError("last_name", "last name is required")
	}

	if password == "" {
		return nil, domain.NewValidationError("password", "password is required")
	}

	if len(password) < 6 {
		return nil, domain.NewValidationError("password", "password must be at least 6 characters")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, domain.NewDomainError("password_hashing_failed", "failed to hash password").WithError(err)
	}

	user := &User{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Email:             email,
		PasswordHash:      string(hashedPassword),
		FirstName:         firstName,
		LastName:          lastName,
		Status:            UserStatusActive,
		Roles:             make([]Role, 0),
		PreferredLanguage: "fr",
		Metadata:          make(domain.JSONMap),
	}

	// Emit domain event (no longer includes user type)
	user.AddEvent(NewUserRegisteredEvent(user.ID, user.TenantID, user.Email.String()))

	return user, nil
}

// NewUserWithRole creates a new user and assigns a primary role
func NewUserWithRole(email domain.Email, password, firstName, lastName string, role Role, tenantID domain.ID) (*User, error) {
	user, err := NewUser(email, password, firstName, lastName, tenantID)
	if err != nil {
		return nil, err
	}

	// Add the role
	err = user.AddRole(role)
	if err != nil {
		return nil, err
	}

	// Set as primary role
	err = user.SetPrimaryRole(role)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// NewUserPasswordless creates a new passwordless user (for magic link / passkey authentication)
// The user will not have a password hash and must authenticate via magic link or passkey
func NewUserPasswordless(email domain.Email, firstName, lastName string, tenantID domain.ID) (*User, error) {
	if firstName == "" {
		return nil, domain.NewValidationError("first_name", "first name is required")
	}

	if lastName == "" {
		return nil, domain.NewValidationError("last_name", "last name is required")
	}

	user := &User{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
		Email:             email,
		PasswordHash:      "", // No password for passwordless users
		FirstName:         firstName,
		LastName:          lastName,
		Status:            UserStatusActive,
		Roles:             make([]Role, 0),
		PreferredLanguage: "fr",
		Metadata:          make(domain.JSONMap),
	}

	// Emit domain event
	user.AddEvent(NewUserRegisteredEvent(user.ID, user.TenantID, user.Email.String()))

	return user, nil
}

// NewUserPasswordlessWithRole creates a new passwordless user and assigns a primary role
func NewUserPasswordlessWithRole(email domain.Email, firstName, lastName string, role Role, tenantID domain.ID) (*User, error) {
	user, err := NewUserPasswordless(email, firstName, lastName, tenantID)
	if err != nil {
		return nil, err
	}

	// Add the role
	err = user.AddRole(role)
	if err != nil {
		return nil, err
	}

	// Set as primary role
	err = user.SetPrimaryRole(role)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// VerifyPassword verifies the user's password
func (u *User) VerifyPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// ChangePassword changes the user's password
func (u *User) ChangePassword(oldPassword, newPassword string) error {
	if !u.VerifyPassword(oldPassword) {
		return domain.NewDomainError("invalid_password", "current password is incorrect")
	}

	if newPassword == "" {
		return domain.NewValidationError("new_password", "new password is required")
	}

	if len(newPassword) < 6 {
		return domain.NewValidationError("new_password", "new password must be at least 6 characters")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return domain.NewDomainError("password_hashing_failed", "failed to hash new password").WithError(err)
	}

	u.PasswordHash = string(hashedPassword)
	u.IncrementVersion()

	// Emit domain event
	u.AddEvent(NewUserPasswordChangedEvent(u.ID, u.TenantID))

	return nil
}

// ResetPassword resets the user's password without requiring the old password
// This is used in the password reset flow after token validation
func (u *User) ResetPassword(newPassword string) error {
	if newPassword == "" {
		return domain.NewValidationError("new_password", "new password is required")
	}

	if len(newPassword) < 6 {
		return domain.NewValidationError("new_password", "new password must be at least 6 characters")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return domain.NewDomainError("password_hashing_failed", "failed to hash new password").WithError(err)
	}

	u.PasswordHash = string(hashedPassword)
	u.IncrementVersion()

	// Emit domain event (same as ChangePassword - password was changed)
	u.AddEvent(NewUserPasswordChangedEvent(u.ID, u.TenantID))

	return nil
}

// UpdateProfile updates the user's profile information
func (u *User) UpdateProfile(firstName, lastName string, phone domain.Phone) error {
	if firstName == "" {
		return domain.NewValidationError("first_name", "first name is required")
	}

	if lastName == "" {
		return domain.NewValidationError("last_name", "last name is required")
	}

	u.FirstName = firstName
	u.LastName = lastName
	u.Phone = phone
	u.IncrementVersion()

	// Emit domain event
	u.AddEvent(NewUserProfileUpdatedEvent(u.ID, u.TenantID))

	return nil
}

// AdoptPhoneIfEmpty gives an account without a phone number the phone of the
// renter or owner record it is linked to, so the person can sign in by phone.
// A phone the account already has is never replaced, and an invalid number is
// ignored. Reports whether the account changed.
func (u *User) AdoptPhoneIfEmpty(raw string) bool {
	if !u.Phone.IsEmpty() {
		return false
	}
	phone, err := domain.NewPhone(raw)
	if err != nil {
		return false
	}
	u.Phone = phone
	u.IncrementVersion()
	return true
}

// SetPreferredLanguage sets the user's own UI language preference. This is the
// per-user override — it wins over the tenant/country-pack default. Only the
// supported locales are accepted.
func (u *User) SetPreferredLanguage(lang string) error {
	switch lang {
	case "en", "fr":
		u.PreferredLanguage = lang
		u.IncrementVersion()
		return nil
	default:
		return domain.NewValidationError("preferred_language", "must be 'en' or 'fr'")
	}
}

// Activate activates the user account
func (u *User) Activate() error {
	if u.Status == UserStatusActive {
		return domain.NewDomainError("user_already_active", "user is already active")
	}

	u.Status = UserStatusActive
	u.IncrementVersion()

	// Emit domain event
	u.AddEvent(NewUserActivatedEvent(u.ID, u.TenantID))

	return nil
}

// Deactivate deactivates the user account
func (u *User) Deactivate() error {
	if u.Status == UserStatusInactive {
		return domain.NewDomainError("user_already_inactive", "user is already inactive")
	}

	u.Status = UserStatusInactive
	u.IncrementVersion()

	// Emit domain event
	u.AddEvent(NewUserDeactivatedEvent(u.ID, u.TenantID))

	return nil
}

// Suspend suspends the user account
func (u *User) Suspend(reason string) error {
	if u.Status == UserStatusSuspended {
		return domain.NewDomainError("user_already_suspended", "user is already suspended")
	}

	u.Status = UserStatusSuspended
	u.IncrementVersion()

	// Emit domain event
	u.AddEvent(NewUserSuspendedEvent(u.ID, u.TenantID, reason))

	return nil
}

// RecordLogin records a successful login
func (u *User) RecordLogin() {
	now := time.Now().UTC()
	u.LastLoginAt = &now
	u.IncrementVersion()

	// Emit domain event
	u.AddEvent(NewUserLoggedInEvent(u.ID, u.TenantID))
}

// VerifyEmail marks the user's email as verified
func (u *User) VerifyEmail() {
	if u.EmailVerifiedAt != nil {
		return // Already verified
	}

	now := time.Now().UTC()
	u.EmailVerifiedAt = &now
	u.IncrementVersion()

	// Emit domain event
	u.AddEvent(NewUserEmailVerifiedEvent(u.ID, u.TenantID))
}

// IsEmailVerified returns true if the user's email is verified
func (u *User) IsEmailVerified() bool {
	return u.EmailVerifiedAt != nil
}

// IsActive returns true if the user is active
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// FullName returns the user's full name
func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// TableName returns the table name for GORM
func (User) TableName() string {
	return "identity.users"
}

// Getter methods for interface compliance

// GetID returns the user's ID
func (u *User) GetID() domain.ID {
	return u.ID
}

// GetTenantID returns the user's tenant ID
func (u *User) GetTenantID() domain.ID {
	return u.TenantID
}

// GetEmail returns the user's email
func (u *User) GetEmail() domain.Email {
	return u.Email
}

// GetFirstName returns the user's first name
func (u *User) GetFirstName() string {
	return u.FirstName
}

// GetLastName returns the user's last name
func (u *User) GetLastName() string {
	return u.LastName
}

// GetLegacyUserType returns the legacy user type from metadata for backward compatibility
func (u *User) GetLegacyUserType() string {
	if u.Metadata != nil {
		if legacyType, exists := u.Metadata["legacy_user_type"]; exists {
			if typeStr, ok := legacyType.(string); ok {
				return typeStr
			}
		}
	}

	// Fallback: try to determine from primary role
	primaryRole := u.GetPrimaryRole()
	if primaryRole != nil && primaryRole.Metadata != nil {
		if legacyType, exists := primaryRole.Metadata["legacy_user_type"]; exists {
			if typeStr, ok := legacyType.(string); ok {
				return typeStr
			}
		}
	}

	return "tenant" // Default fallback
}

// GetStatus returns the user's status
func (u *User) GetStatus() UserStatus {
	return u.Status
}

// GetLastLoginAt returns the user's last login time
func (u *User) GetLastLoginAt() *time.Time {
	return u.LastLoginAt
}

// Role management methods

// AddRole adds a role to the user
func (u *User) AddRole(role Role) error {
	// Check if user already has this role
	for _, existingRole := range u.Roles {
		if existingRole.ID == role.ID {
			return domain.NewDomainError("role_already_assigned", "user already has this role")
		}
	}

	// Validate tenant alignment between user and role
	if err := ValidateUserRoleAssignment(u, role); err != nil {
		return err
	}

	u.Roles = append(u.Roles, role)
	u.IncrementVersion()

	// Emit domain event
	u.AddEvent(NewUserRoleAddedEvent(u.ID, u.TenantID, role.ID, role.Name))

	return nil
}

// RemoveRole removes a role from the user
func (u *User) RemoveRole(roleID domain.ID) error {
	for i, role := range u.Roles {
		if role.ID == roleID {
			u.Roles = append(u.Roles[:i], u.Roles[i+1:]...)
			u.IncrementVersion()

			// Emit domain event
			u.AddEvent(NewUserRoleRemovedEvent(u.ID, u.TenantID, roleID, role.Name))
			return nil
		}
	}

	return domain.NewDomainError("role_not_found", "user does not have this role")
}

// GetRoleNames returns the names of all roles assigned to the user
func (u *User) GetRoleNames() []string {
	roleNames := make([]string, len(u.Roles))
	for i, role := range u.Roles {
		roleNames[i] = role.Name
	}
	return roleNames
}

// HasRole checks if the user has a specific role by name
func (u *User) HasRole(roleName string) bool {
	for _, role := range u.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}

// HasRoleSlug checks if the user has a specific role by slug
func (u *User) HasRoleSlug(slug string) bool {
	for _, role := range u.Roles {
		if role.Slug == slug {
			return true
		}
	}
	return false
}

// GetPermissions returns all permissions granted to the user through roles
func (u *User) GetPermissions() map[string][]string {
	permissions := make(map[string][]string)

	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			if _, exists := permissions[permission.Resource]; !exists {
				permissions[permission.Resource] = make([]string, 0)
			}

			// Add action if not already present
			actions := permissions[permission.Resource]
			found := false
			for _, action := range actions {
				if action == permission.Action {
					found = true
					break
				}
			}
			if !found {
				permissions[permission.Resource] = append(actions, permission.Action)
			}
		}
	}

	return permissions
}

// HasPermission checks if the user has a specific permission
func (u *User) HasPermission(resource, action string) bool {
	permissions := u.GetPermissions()
	if actions, exists := permissions[resource]; exists {
		for _, a := range actions {
			if a == action || a == "*" {
				return true
			}
		}
	}
	return false
}

// GetRoles returns all roles assigned to the user
func (u *User) GetRoles() []Role {
	return u.Roles
}

// Enhanced Role Management Methods for Unified System

// SetPrimaryRole sets the primary role for UI determination
func (u *User) SetPrimaryRole(role Role) error {
	// Ensure user has this role
	hasRole := false
	for _, r := range u.Roles {
		if r.ID == role.ID {
			hasRole = true
			break
		}
	}

	if !hasRole {
		return domain.NewDomainError("role_not_assigned", "cannot set primary role that is not assigned to user")
	}

	u.PrimaryRoleID = &role.ID
	u.PrimaryRole = &role
	u.IncrementVersion()

	// Emit domain event
	u.AddEvent(NewUserPrimaryRoleChangedEvent(u.ID, u.TenantID, role.ID, role.Name))

	return nil
}

// GetPrimaryRole returns the primary role for UI determination
func (u *User) GetPrimaryRole() *Role {
	if u.PrimaryRole != nil {
		return u.PrimaryRole
	}

	// Fallback: return first role if no primary role set
	if len(u.Roles) > 0 {
		return &u.Roles[0]
	}

	return nil
}

// GetUIProfile returns the UI profile based on primary role
func (u *User) GetUIProfile() string {
	primaryRole := u.GetPrimaryRole()
	if primaryRole != nil && primaryRole.UIProfile != "" {
		return primaryRole.UIProfile
	}

	// Fallback: try to determine from role category
	if primaryRole != nil {
		switch primaryRole.Category {
		case "system":
			return "admin_dashboard"
		case "agency":
			return "agency_dashboard"
		case "external":
			// Try to determine from role name/slug
			if strings.Contains(primaryRole.Slug, "owner") {
				return "owner_portal"
			}
			return "renter_portal"
		case "service":
			return "vendor_portal"
		default:
			return "agency_dashboard"
		}
	}

	// Ultimate fallback if no roles
	return "renter_portal"
}

// GetRolesByCategory returns roles filtered by category
func (u *User) GetRolesByCategory(category string) []Role {
	var filtered []Role
	for _, role := range u.Roles {
		if role.Category == category {
			filtered = append(filtered, role)
		}
	}
	return filtered
}

// HasRoleCategory checks if user has any role in the specified category
func (u *User) HasRoleCategory(category string) bool {
	for _, role := range u.Roles {
		if role.Category == category {
			return true
		}
	}
	return false
}

// GetOrganizationLevel returns the highest organization level from user's roles
func (u *User) GetOrganizationLevel() int {
	maxLevel := 0
	for _, role := range u.Roles {
		if role.OrganizationLevel > maxLevel {
			maxLevel = role.OrganizationLevel
		}
	}
	return maxLevel
}

// GetLowestOrgLevel returns the lowest organization level from user's roles
// Lower values = higher authority (e.g., level 1 = System Admin, level 9 = Renter)
// This is used for role assignment authorization checks
func (u *User) GetLowestOrgLevel() int {
	if len(u.Roles) == 0 {
		return 9999 // No roles = no authority
	}

	minLevel := 9999
	for _, role := range u.Roles {
		if role.OrganizationLevel < minLevel {
			minLevel = role.OrganizationLevel
		}
	}
	return minLevel
}

// GetDepartment returns the user's department
func (u *User) GetDepartment() string {
	primaryRole := u.GetPrimaryRole()
	if primaryRole != nil && primaryRole.Department != "" {
		return primaryRole.Department
	}
	return ""
}

// CanManageRole checks if this user can manage (assign/revoke) another role
func (u *User) CanManageRole(targetRoleSlug string) bool {
	for _, role := range u.Roles {
		if canManage, exists := role.Metadata["can_manage_roles"]; exists {
			if manageable, ok := canManage.([]interface{}); ok {
				for _, managedRole := range manageable {
					if managedRole.(string) == targetRoleSlug {
						return true
					}
				}
			}
		}
	}
	return false
}

// GetEffectivePermissions returns all permissions including inherited ones
func (u *User) GetEffectivePermissions() map[string][]string {
	permissions := make(map[string][]string)

	for _, role := range u.Roles {
		rolePermissions := role.GetEffectivePermissions()
		for resource, actions := range rolePermissions {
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

// HasEffectivePermission checks permission including role hierarchy
func (u *User) HasEffectivePermission(resource, action string) bool {
	permissions := u.GetEffectivePermissions()
	if actions, exists := permissions[resource]; exists {
		for _, a := range actions {
			if a == action || a == "*" {
				return true
			}
		}
	}
	return false
}

// IsMultiRole returns true if user has multiple roles
func (u *User) IsMultiRole() bool {
	return len(u.Roles) > 1
}

// GetRoleHierarchyLevel returns the role hierarchy level for the primary role
func (u *User) GetRoleHierarchyLevel() int {
	primaryRole := u.GetPrimaryRole()
	if primaryRole != nil {
		return primaryRole.OrganizationLevel
	}
	return 0
}
