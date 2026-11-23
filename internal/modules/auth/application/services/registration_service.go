package services

import (
	"context"
	"errors"
	"fmt"

	"maagi/internal/modules/auth/application/interfaces"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
)

// registrationTxWriter persists a new user + its outbox events atomically. The
// transaction boundary lives in infrastructure (repositories.RegistrationTxWriter),
// keeping this service free of a persistence driver. Nil in the test/fallback
// path, which publishes events directly on the event bus.
type registrationTxWriter interface {
	CreateUserWithEvents(ctx context.Context, user *userDomain.User) error
}

// RegistrationService handles user registration operations
type RegistrationService struct {
	userRepo interfaces.AuthUserRepository
	roleRepo interfaces.RoleRepository
	eventBus domain.EventBus
	logger   domain.Logger
	txWriter registrationTxWriter
}

// RegistrationService uses shared types from types.go

// NewRegistrationService creates a new registration service. A nil txWriter
// selects the test/fallback path (direct create + event-bus publish).
func NewRegistrationService(
	userRepo interfaces.AuthUserRepository,
	roleRepo interfaces.RoleRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
	txWriter registrationTxWriter,
) *RegistrationService {
	return &RegistrationService{
		userRepo: userRepo,
		roleRepo: roleRepo,
		eventBus: eventBus,
		logger:   logger,
		txWriter: txWriter,
	}
}

// RegisterUser registers a new user
func (s *RegistrationService) RegisterUser(ctx context.Context, req RegisterUserRequest) (*userDomain.User, error) {
	s.logger.Info("Registering new user", domain.Field{Key: "email", Value: req.Email})

	// Validate email
	email, err := domain.NewEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	// Check if user already exists
	existing, err := s.userRepo.FindByEmailGlobal(ctx, email)
	if err == nil && existing != nil {
		return nil, ErrUserAlreadyExists
	}

	// Create user
	user, err := userDomain.NewUser(email, req.Password, req.FirstName, req.LastName, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Assign initial role if provided
	if req.InitialRoleSlug != "" {
		role, err := s.roleRepo.FindBySlug(ctx, req.TenantID, req.InitialRoleSlug)
		if err != nil {
			return nil, fmt.Errorf("invalid initial role: %w", err)
		}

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

	// Set phone if provided
	if req.Phone != "" {
		phone, err := domain.NewPhone(req.Phone)
		if err != nil {
			return nil, fmt.Errorf("invalid phone: %w", err)
		}
		user.Phone = phone
	}

	// Save user and events in a transaction (production) or fallback to event bus (tests)
	if s.txWriter != nil {
		// Production path: persist the user + flush its events to the outbox in one
		// transaction (boundary owned by the infra writer).
		if err := s.txWriter.CreateUserWithEvents(ctx, user); err != nil {
			s.logger.Error("Failed to save user", domain.Field{Key: "error", Value: err.Error()})
			return nil, fmt.Errorf("transaction failed: %w", err)
		}

		// Assign roles if specified (best-effort — roles can be assigned later).
		if len(req.RoleNames) > 0 {
			if err := s.assignRolesToUser(ctx, user, req.RoleNames); err != nil {
				s.logger.Error("Failed to assign roles", domain.Field{Key: "error", Value: err.Error()})
			}
		}
	} else {
		// Test/fallback path: Direct event bus publishing (for backward compatibility)
		if err := s.userRepo.Create(ctx, user); err != nil {
			s.logger.Error("Failed to save user", domain.Field{Key: "error", Value: err.Error()})
			return nil, fmt.Errorf("failed to save user: %w", err)
		}

		// Assign roles if specified
		if len(req.RoleNames) > 0 {
			if err := s.assignRolesToUser(ctx, user, req.RoleNames); err != nil {
				s.logger.Error("Failed to assign roles", domain.Field{Key: "error", Value: err.Error()})
				// Don't fail registration for this, roles can be assigned later
			}
		}

		// Publish events directly (test mode)
		for _, event := range user.GetEvents() {
			if publishErr := s.eventBus.Publish(ctx, event); publishErr != nil {
				s.logger.Warn("Failed to publish user event",
					domain.Field{Key: "event_type", Value: event.GetEventType()},
					domain.Field{Key: "error", Value: publishErr.Error()},
				)
			}
		}
		user.ClearEvents()
	}

	s.logger.Info("User registered successfully", domain.Field{Key: "user_id", Value: user.GetID().String()})

	return user, nil
}

// assignRolesToUser assigns roles to a user
func (s *RegistrationService) assignRolesToUser(ctx context.Context, user *userDomain.User, roleNames []string) error {
	for _, roleName := range roleNames {
		role, err := s.roleRepo.FindByName(ctx, roleName)
		if err != nil {
			s.logger.Warn("Role not found", domain.Field{Key: "role_name", Value: roleName})
			continue
		}

		if err := user.AddRole(*role); err != nil {
			s.logger.Warn("Failed to add role to user",
				domain.Field{Key: "role_name", Value: roleName},
				domain.Field{Key: "error", Value: err.Error()})
			continue
		}
	}

	// Update user with roles
	return s.userRepo.Update(ctx, user)
}
