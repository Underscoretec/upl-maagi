package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/shared/domain"
)

// UserRegisteredHandler handles UserRegistered events
type UserRegisteredHandler struct {
	logger domain.Logger
}

// NewUserRegisteredHandler creates a new UserRegisteredHandler
func NewUserRegisteredHandler(logger domain.Logger) *UserRegisteredHandler {
	return &UserRegisteredHandler{
		logger: logger,
	}
}

// Handle processes UserRegistered events
func (h *UserRegisteredHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing UserRegistered event",
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
			domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
	}

	// Here you could:
	// - Send welcome email to new user
	// - Create user profile in external systems
	// - Set up default user preferences
	// - Initialize user analytics tracking
	// - Send notifications to administrators
	// - Trigger onboarding workflows

	payload := event.GetPayload()
	if payloadBytes, err := json.Marshal(payload); err == nil {
		if h.logger != nil {
			h.logger.Debug("UserRegistered event payload",
				domain.Field{Key: "payload", Value: string(payloadBytes)})
		}
	}

	return nil
}

// GetEventType returns the event type this handler processes
func (h *UserRegisteredHandler) GetEventType() string {
	return "user.registered"
}

// UserLoggedInHandler handles UserLoggedIn events
type UserLoggedInHandler struct {
	logger domain.Logger
}

// NewUserLoggedInHandler creates a new UserLoggedInHandler
func NewUserLoggedInHandler(logger domain.Logger) *UserLoggedInHandler {
	return &UserLoggedInHandler{
		logger: logger,
	}
}

// Handle processes UserLoggedIn events
func (h *UserLoggedInHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing UserLoggedIn event",
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
			domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
	}

	// Here you could:
	// - Update user last login timestamp
	// - Track login analytics
	// - Check for suspicious login patterns
	// - Send security notifications if needed
	// - Update user activity status
	// - Initialize user session data

	return nil
}

// GetEventType returns the event type this handler processes
func (h *UserLoggedInHandler) GetEventType() string {
	return "user.logged_in"
}

// UserSuspendedHandler handles UserSuspended events
type UserSuspendedHandler struct {
	logger domain.Logger
}

// NewUserSuspendedHandler creates a new UserSuspendedHandler
func NewUserSuspendedHandler(logger domain.Logger) *UserSuspendedHandler {
	return &UserSuspendedHandler{
		logger: logger,
	}
}

// Handle processes UserSuspended events
func (h *UserSuspendedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing UserSuspended event",
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
			domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
	}

	// Here you could:
	// - Revoke all active user sessions
	// - Send notification to user about suspension
	// - Update user access in external systems
	// - Log security events
	// - Notify administrators
	// - Trigger compliance workflows

	return nil
}

// GetEventType returns the event type this handler processes
func (h *UserSuspendedHandler) GetEventType() string {
	return "user.suspended"
}

// UserRoleAddedHandler handles UserRoleAdded events
type UserRoleAddedHandler struct {
	logger domain.Logger
}

// NewUserRoleAddedHandler creates a new UserRoleAddedHandler
func NewUserRoleAddedHandler(logger domain.Logger) *UserRoleAddedHandler {
	return &UserRoleAddedHandler{
		logger: logger,
	}
}

// Handle processes UserRoleAdded events
func (h *UserRoleAddedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing UserRoleAdded event",
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
			domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
	}

	// Here you could:
	// - Update user permissions cache
	// - Send notification about new role
	// - Update access in external systems
	// - Log authorization changes
	// - Update user profile data
	// - Trigger role-based workflows

	return nil
}

// GetEventType returns the event type this handler processes
func (h *UserRoleAddedHandler) GetEventType() string {
	return "user.role_added"
}

// RoleCreatedHandler handles RoleCreated events
type RoleCreatedHandler struct {
	logger domain.Logger
}

// NewRoleCreatedHandler creates a new RoleCreatedHandler
func NewRoleCreatedHandler(logger domain.Logger) *RoleCreatedHandler {
	return &RoleCreatedHandler{
		logger: logger,
	}
}

// Handle processes RoleCreated events
func (h *RoleCreatedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing RoleCreated event",
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
			domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
	}

	// Here you could:
	// - Update authorization cache
	// - Notify administrators
	// - Update role-based UI components
	// - Log compliance events
	// - Synchronize with external systems
	// - Update documentation systems

	return nil
}

// GetEventType returns the event type this handler processes
func (h *RoleCreatedHandler) GetEventType() string {
	return "role.created"
}

// RegisterAuthEventHandlers registers all authentication event handlers with the event bus
func RegisterAuthEventHandlers(eventBus domain.EventBus, logger domain.Logger) error {
	handlers := []domain.EventHandler{
		NewUserRegisteredHandler(logger),
		NewUserLoggedInHandler(logger),
		NewUserSuspendedHandler(logger),
		NewUserRoleAddedHandler(logger),
		NewRoleCreatedHandler(logger),
	}

	for _, handler := range handlers {
		if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
			return fmt.Errorf("failed to subscribe handler %s: %w", handler.GetEventType(), err)
		}
	}

	if logger != nil {
		logger.Info("Authentication event handlers registered",
			domain.Field{Key: "handlers_count", Value: len(handlers)})
	}

	return nil
}