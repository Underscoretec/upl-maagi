package domain

import (
	"maagi/internal/shared/domain"
)

// User Events

// UserRegisteredEvent is emitted when a new user is registered
type UserRegisteredEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
	Email    string    `json:"email"`
}

func NewUserRegisteredEvent(userID, tenantID domain.ID, email string) *UserRegisteredEvent {
	return &UserRegisteredEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.registered", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
		Email:           email,
	}
}

// UserPasswordChangedEvent is emitted when a user changes their password
type UserPasswordChangedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
}

func NewUserPasswordChangedEvent(userID, tenantID domain.ID) *UserPasswordChangedEvent {
	return &UserPasswordChangedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.password_changed", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
	}
}

// UserProfileUpdatedEvent is emitted when a user updates their profile
type UserProfileUpdatedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
}

func NewUserProfileUpdatedEvent(userID, tenantID domain.ID) *UserProfileUpdatedEvent {
	return &UserProfileUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.profile_updated", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
	}
}

// UserActivatedEvent is emitted when a user account is activated
type UserActivatedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
}

func NewUserActivatedEvent(userID, tenantID domain.ID) *UserActivatedEvent {
	return &UserActivatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.activated", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
	}
}

// UserDeactivatedEvent is emitted when a user account is deactivated
type UserDeactivatedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
}

func NewUserDeactivatedEvent(userID, tenantID domain.ID) *UserDeactivatedEvent {
	return &UserDeactivatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.deactivated", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
	}
}

// UserSuspendedEvent is emitted when a user account is suspended
type UserSuspendedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
	Reason   string    `json:"reason"`
}

func NewUserSuspendedEvent(userID, tenantID domain.ID, reason string) *UserSuspendedEvent {
	return &UserSuspendedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.suspended", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
		Reason:          reason,
	}
}

// UserLoggedInEvent is emitted when a user logs in
type UserLoggedInEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
}

func NewUserLoggedInEvent(userID, tenantID domain.ID) *UserLoggedInEvent {
	return &UserLoggedInEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.logged_in", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
	}
}

// UserEmailVerifiedEvent is emitted when a user's email is verified
type UserEmailVerifiedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
}

func NewUserEmailVerifiedEvent(userID, tenantID domain.ID) *UserEmailVerifiedEvent {
	return &UserEmailVerifiedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.email_verified", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
	}
}


// UserPrimaryRoleChangedEvent is emitted when a user's primary role is changed
type UserPrimaryRoleChangedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
	RoleID   domain.ID `json:"role_id"`
	RoleName string    `json:"role_name"`
}

func NewUserPrimaryRoleChangedEvent(userID, tenantID, roleID domain.ID, roleName string) *UserPrimaryRoleChangedEvent {
	return &UserPrimaryRoleChangedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.primary_role_changed", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
		RoleID:          roleID,
		RoleName:        roleName,
	}
}

// UserProvisionedEvent is emitted when a user is successfully provisioned from tenant creation
type UserProvisionedEvent struct {
	domain.BaseDomainEvent
	UserID         domain.ID `json:"user_id"`
	TenantID       domain.ID `json:"tenant_id"`
	Email          string    `json:"email"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	Role           string    `json:"role"`
	ActivationCode string    `json:"activation_code"`
	TenantName     string    `json:"tenant_name"`
}

func NewUserProvisionedEvent(userID, tenantID domain.ID, email, firstName, lastName, role, activationCode, tenantName string) *UserProvisionedEvent {
	return &UserProvisionedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("user.provisioned", userID, "user", userID, tenantID),
		UserID:          userID,
		TenantID:        tenantID,
		Email:           email,
		FirstName:       firstName,
		LastName:        lastName,
		Role:            role,
		ActivationCode:  activationCode,
		TenantName:      tenantName,
	}
}