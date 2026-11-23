package services

import (
	"context"
	"fmt"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/repositories"
)

// userTxWriter persists a user (create or update) together with its pending
// domain events to the outbox in a single transaction. The transaction boundary
// lives in infrastructure (repositories.UserTxWriter), keeping this service free
// of a persistence driver.
type userTxWriter interface {
	CreateUserWithEvents(ctx context.Context, user *userDomain.User) error
	UpdateUserWithEvents(ctx context.Context, user *userDomain.User) error
}

// UserService handles core user business logic
type UserService struct {
	userRepo repositories.UserRepository
	roleRepo repositories.RoleRepository
	eventBus domain.EventBus
	logger   domain.Logger
	txWriter userTxWriter
	quota    QuotaChecker
}

// QuotaChecker enforces the tenant's subscription-plan "users" (agency-staff seat)
// quota. Driver-free port satisfied by an adapter over the shared EntitlementService
// (wired in bootstrap). Optional / nil-safe — unset = not plan-gated.
type QuotaChecker interface {
	WithinQuota(ctx context.Context, tenantID domain.ID, quotaKey string, currentCount int64) (ok bool, err error)
}

// SetQuotaChecker wires the subscription-plan quota enforcer. Optional; nil-safe.
func (s *UserService) SetQuotaChecker(q QuotaChecker) {
	s.quota = q
}

// CreateUserRequest represents a request to create a new user
type CreateUserRequest struct {
	Email           string    `json:"email" validate:"required,email"`
	Password        string    `json:"password" validate:"required,min=6"`
	FirstName       string    `json:"first_name" validate:"required"`
	LastName        string    `json:"last_name" validate:"required"`
	Phone           string    `json:"phone"`
	InitialRoleSlug string    `json:"initial_role_slug" validate:"required"`
	TenantID        domain.ID `json:"tenant_id" validate:"required"`
}

// UpdateUserRequest represents a request to update user information
type UpdateUserRequest struct {
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Phone     *string `json:"phone,omitempty"`
	Status    *string `json:"status,omitempty"`
}

// ChangePasswordRequest represents a request to change user password
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6"`
}

// UserDTO represents user data transfer object
// RoleDTO contains role details for API responses
type RoleDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type UserDTO struct {
	ID                string    `json:"id"`
	Email             string    `json:"email"`
	FirstName         string    `json:"first_name"`
	LastName          string    `json:"last_name"`
	Phone             string    `json:"phone,omitempty"`
	PrimaryRole       *string   `json:"primary_role,omitempty"`
	PrimaryRoleID     *string   `json:"primary_role_id,omitempty"`
	Roles             []RoleDTO `json:"roles"`
	UIProfile         string    `json:"ui_profile"`
	Status            string    `json:"status"`
	TenantID          string    `json:"tenant_id"`
	LastLoginAt       *string   `json:"last_login_at,omitempty"`
	EmailVerifiedAt   *string   `json:"email_verified_at,omitempty"`
	PreferredLanguage string    `json:"preferred_language"`
	CreatedAt         string    `json:"created_at"`
	UpdatedAt         string    `json:"updated_at"`
}

// NewUserService creates a new user service
func NewUserService(
	userRepo repositories.UserRepository,
	roleRepo repositories.RoleRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
	txWriter userTxWriter,
) *UserService {
	return &UserService{
		userRepo: userRepo,
		roleRepo: roleRepo,
		eventBus: eventBus,
		logger:   logger,
		txWriter: txWriter,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, req CreateUserRequest) (*UserDTO, error) {
	s.logger.Info("Creating new user", domain.Field{Key: "email", Value: req.Email})

	// Validate email
	email, err := domain.NewEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	// Check if user already exists
	existing, err := s.userRepo.FindByEmailGlobal(ctx, email)
	if err == nil && existing != nil {
		return nil, domain.NewValidationError("email", "user with this email already exists")
	}

	// Create user
	user, err := userDomain.NewUser(email, req.Password, req.FirstName, req.LastName, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Assign initial role if provided
	isAgencyStaff := false
	if req.InitialRoleSlug != "" {
		role, err := s.roleRepo.FindBySlug(ctx, req.TenantID, req.InitialRoleSlug)
		if err != nil {
			return nil, fmt.Errorf("invalid initial role: %w", err)
		}

		// An agency-category role (other than the agency owner) means this user
		// consumes an agency-staff seat and is subject to the plan "users" quota.
		// External portal roles (owner/renter/vendor) are gated by their own
		// entity quotas, never here — so the counts never mix.
		isAgencyStaff = role.Category == "agency" && role.Slug != "agency_owner"

		if err := user.AddRole(*role); err != nil {
			return nil, fmt.Errorf("failed to assign role: %w", err)
		}

		// Set as primary role if first role
		if user.PrimaryRoleID == nil {
			if err := user.SetPrimaryRole(*role); err != nil {
				return nil, fmt.Errorf("failed to set primary role: %w", err)
			}
		}
	}

	// Enforce the agency-staff seat quota before persisting (only for staff users).
	if s.quota != nil && isAgencyStaff {
		count, cErr := s.userRepo.CountAgencyStaff(ctx, req.TenantID)
		if cErr != nil {
			return nil, fmt.Errorf("failed to count agency staff for quota check: %w", cErr)
		}
		ok, qErr := s.quota.WithinQuota(ctx, req.TenantID, "users", count)
		if qErr != nil {
			return nil, fmt.Errorf("failed to check users quota: %w", qErr)
		}
		if !ok {
			return nil, userDomain.ErrUserQuotaExceeded
		}
	}

	// Set phone if provided
	if req.Phone != "" {
		phone, err := domain.NewPhone(req.Phone)
		if err != nil {
			return nil, fmt.Errorf("invalid phone: %w", err)
		}
		user.Phone = phone
	}

	// Persist the user + flush its events to the outbox atomically (tx boundary
	// owned by the infra writer).
	if err := s.txWriter.CreateUserWithEvents(ctx, user); err != nil {
		s.logger.Error("Failed to save user", domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("User created successfully", domain.Field{Key: "user_id", Value: user.ID.String()})

	return s.userToDTO(user), nil
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(ctx context.Context, id domain.ID) (*UserDTO, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return nil, domain.NewNotFoundError("user", "user not found")
	}

	return s.userToDTO(user), nil
}

// GetUserByEmail retrieves a user by email
func (s *UserService) GetUserByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*UserDTO, error) {
	user, err := s.userRepo.FindByEmail(ctx, email, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}
	if user == nil {
		return nil, domain.NewNotFoundError("user", "user not found")
	}

	return s.userToDTO(user), nil
}

// UpdateUser updates user information
func (s *UserService) UpdateUser(ctx context.Context, id domain.ID, req UpdateUserRequest) (*UserDTO, error) {
	s.logger.Info("Updating user", domain.Field{Key: "user_id", Value: id.String()})

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return nil, domain.NewNotFoundError("user", "user not found")
	}

	// Update fields if provided
	firstName := user.FirstName
	lastName := user.LastName
	phone := user.Phone

	if req.FirstName != nil {
		firstName = *req.FirstName
	}
	if req.LastName != nil {
		lastName = *req.LastName
	}
	if req.Phone != nil {
		newPhone, err := domain.NewPhone(*req.Phone)
		if err != nil {
			return nil, fmt.Errorf("invalid phone: %w", err)
		}
		phone = newPhone
	}

	// Update profile
	if err := user.UpdateProfile(firstName, lastName, phone); err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	// Update status if provided
	if req.Status != nil {
		newStatus := userDomain.UserStatus(*req.Status)
		if user.Status != newStatus {
			switch newStatus {
			case userDomain.UserStatusActive:
				if err := user.Activate(); err != nil {
					return nil, fmt.Errorf("failed to activate user: %w", err)
				}
			case userDomain.UserStatusInactive:
				if err := user.Deactivate(); err != nil {
					return nil, fmt.Errorf("failed to deactivate user: %w", err)
				}
			case userDomain.UserStatusSuspended:
				if err := user.Suspend("status changed by admin"); err != nil {
					return nil, fmt.Errorf("failed to suspend user: %w", err)
				}
			case userDomain.UserStatusPending:
				user.Status = userDomain.UserStatusPending
				user.IncrementVersion()
			default:
				return nil, domain.NewValidationError("status", "invalid status: "+*req.Status)
			}
		}
	}

	// Start transaction for atomic user update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	if err := s.txWriter.UpdateUserWithEvents(ctx, user); err != nil {
		s.logger.Error("Failed to update user", domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("User updated successfully", domain.Field{Key: "user_id", Value: user.ID.String()})

	return s.userToDTO(user), nil
}

// ChangePassword changes user password
func (s *UserService) ChangePassword(ctx context.Context, id domain.ID, req ChangePasswordRequest) error {
	s.logger.Info("Changing user password", domain.Field{Key: "user_id", Value: id.String()})

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return domain.NewNotFoundError("user", "user not found")
	}

	// Change password
	if err := user.ChangePassword(req.CurrentPassword, req.NewPassword); err != nil {
		return fmt.Errorf("failed to change password: %w", err)
	}

	// Start transaction for atomic user update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	if err := s.txWriter.UpdateUserWithEvents(ctx, user); err != nil {
		s.logger.Error("Failed to update user password", domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("User password changed successfully", domain.Field{Key: "user_id", Value: user.ID.String()})

	return nil
}

// ActivateUser activates a user account
func (s *UserService) ActivateUser(ctx context.Context, id domain.ID) error {
	s.logger.Info("Activating user", domain.Field{Key: "user_id", Value: id.String()})

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return domain.NewNotFoundError("user", "user not found")
	}

	if err := user.Activate(); err != nil {
		return fmt.Errorf("failed to activate user: %w", err)
	}

	// Start transaction for atomic user update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	if err := s.txWriter.UpdateUserWithEvents(ctx, user); err != nil {
		s.logger.Error("Failed to update activated user", domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("User activated successfully", domain.Field{Key: "user_id", Value: user.ID.String()})
	return nil
}

// DeactivateUser deactivates a user account
func (s *UserService) DeactivateUser(ctx context.Context, id domain.ID) error {
	s.logger.Info("Deactivating user", domain.Field{Key: "user_id", Value: id.String()})

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return domain.NewNotFoundError("user", "user not found")
	}

	if err := user.Deactivate(); err != nil {
		return fmt.Errorf("failed to deactivate user: %w", err)
	}

	// Start transaction for atomic user update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	if err := s.txWriter.UpdateUserWithEvents(ctx, user); err != nil {
		s.logger.Error("Failed to update deactivated user", domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("User deactivated successfully", domain.Field{Key: "user_id", Value: user.ID.String()})
	return nil
}

// SuspendUser suspends a user account
func (s *UserService) SuspendUser(ctx context.Context, id domain.ID, reason string) error {
	s.logger.Info("Suspending user",
		domain.Field{Key: "user_id", Value: id.String()},
		domain.Field{Key: "reason", Value: reason})

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return domain.NewNotFoundError("user", "user not found")
	}

	if err := user.Suspend(reason); err != nil {
		return fmt.Errorf("failed to suspend user: %w", err)
	}

	// Start transaction for atomic user update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	if err := s.txWriter.UpdateUserWithEvents(ctx, user); err != nil {
		s.logger.Error("Failed to update suspended user", domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("User suspended successfully", domain.Field{Key: "user_id", Value: user.ID.String()})
	return nil
}

// VerifyEmail marks user email as verified
func (s *UserService) VerifyEmail(ctx context.Context, id domain.ID) error {
	s.logger.Info("Verifying user email", domain.Field{Key: "user_id", Value: id.String()})

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return domain.NewNotFoundError("user", "user not found")
	}

	user.VerifyEmail()

	// Start transaction for atomic user update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	if err := s.txWriter.UpdateUserWithEvents(ctx, user); err != nil {
		s.logger.Error("Failed to update user email verification", domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("User email verified successfully", domain.Field{Key: "user_id", Value: user.ID.String()})
	return nil
}

// RecordLogin records user login
func (s *UserService) RecordLogin(ctx context.Context, id domain.ID) error {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return domain.NewNotFoundError("user", "user not found")
	}

	user.RecordLogin()

	// Start transaction for atomic user update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	if err := s.txWriter.UpdateUserWithEvents(ctx, user); err != nil {
		s.logger.Error("Failed to update user login time", domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("transaction failed: %w", err)
	}

	return nil
}

// ListUsers retrieves a paginated list of users
func (s *UserService) ListUsers(ctx context.Context, limit, offset int) ([]*UserDTO, int64, error) {
	users, err := s.userRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	total, err := s.userRepo.Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	userDTOs := make([]*UserDTO, len(users))
	for i, user := range users {
		userDTOs[i] = s.userToDTO(user)
	}

	return userDTOs, total, nil
}

// FindUsersByTenant retrieves users by tenant ID
func (s *UserService) FindUsersByTenant(ctx context.Context, tenantID domain.ID) ([]*UserDTO, error) {
	users, err := s.userRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find users by tenant: %w", err)
	}

	userDTOs := make([]*UserDTO, len(users))
	for i, user := range users {
		userDTOs[i] = s.userToDTO(user)
	}

	return userDTOs, nil
}

// userToDTO converts a user domain model to DTO
func (s *UserService) userToDTO(user *userDomain.User) *UserDTO {
	dto := &UserDTO{
		ID:                user.ID.String(),
		Email:             user.Email.String(),
		FirstName:         user.FirstName,
		LastName:          user.LastName,
		Phone:             user.Phone.String(),
		UIProfile:         user.GetUIProfile(),
		Status:            string(user.Status),
		TenantID:          user.TenantID.String(),
		PreferredLanguage: user.PreferredLanguage,
		CreatedAt:         user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:         user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	// Populate roles with IDs and names
	roles := make([]RoleDTO, len(user.Roles))
	for i, role := range user.Roles {
		roles[i] = RoleDTO{
			ID:   role.ID.String(),
			Name: role.Name,
			Slug: role.Slug,
		}
	}
	dto.Roles = roles

	// Set primary role name and ID if exists
	if user.PrimaryRoleID != nil {
		primaryRoleID := user.PrimaryRoleID.String()
		dto.PrimaryRoleID = &primaryRoleID
		primaryRole := user.GetPrimaryRole()
		if primaryRole != nil {
			primaryRoleName := primaryRole.Name
			dto.PrimaryRole = &primaryRoleName
		}
	}

	if user.LastLoginAt != nil {
		lastLogin := user.LastLoginAt.Format("2006-01-02T15:04:05Z07:00")
		dto.LastLoginAt = &lastLogin
	}

	if user.EmailVerifiedAt != nil {
		emailVerified := user.EmailVerifiedAt.Format("2006-01-02T15:04:05Z07:00")
		dto.EmailVerifiedAt = &emailVerified
	}

	return dto
}
