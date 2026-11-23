package events

import (
	"context"
	"encoding/json"
	"fmt"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/modules/user/application/eventhandlers"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"

	"github.com/jackc/pgx/v5/pgxpool"
)

// UserProvisioningInterface defines the interface for user provisioning service
type UserProvisioningInterface interface {
	ProvisionUserFromTenantCreation(ctx context.Context, event *tenantDomain.TenantCreatedEvent) error
}

// TenantCreatedHandler handles TenantCreated events for user provisioning
type TenantCreatedHandler struct {
	userProvisioningService UserProvisioningInterface
	logger                  domain.Logger
	inboxStore              inbox.Store
	rlsRunner               *userRepos.BackgroundRLSRunner
}

// NewTenantCreatedHandler creates a new TenantCreatedHandler. rlsRunner may be
// nil (non-RLS fallback path); when set it runs provisioning inside a background
// tenant-scoped pgx transaction on the pilot pool (GORM-exit Phase 3).
func NewTenantCreatedHandler(userProvisioningService UserProvisioningInterface, logger domain.Logger, inboxStore inbox.Store, rlsRunner *userRepos.BackgroundRLSRunner) *TenantCreatedHandler {
	return &TenantCreatedHandler{
		userProvisioningService: userProvisioningService,
		logger:                  logger,
		inboxStore:              inboxStore,
		rlsRunner:               rlsRunner,
	}
}

// Handle processes TenantCreated events
func (h *TenantCreatedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "TenantCreatedHandler.Handle"

	// Marshal payload to JSON
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.GetTenantID().String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			if h.logger != nil {
				h.logger.Info("📧 TenantCreatedHandler received event - STARTING PROCESSING",
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: "event_type", Value: event.GetEventType()},
					domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
					domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
			}

			// Convert the generic domain event to TenantCreatedEvent
			tenantCreatedEvent, err := h.convertToTenantCreatedEvent(event)
			if err != nil {
				if h.logger != nil {
					h.logger.Error("📧 Failed to convert event to TenantCreatedEvent",
						domain.Field{Key: "event_id", Value: event.GetEventID().String()},
						domain.Field{Key: "event_type", Value: event.GetEventType()},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return fmt.Errorf("failed to convert event: %w", err)
			}

			if h.logger != nil {
				h.logger.Info("📧 Event converted successfully, calling user provisioning service",
					domain.Field{Key: "tenant_id", Value: tenantCreatedEvent.AggregateID.String()},
					domain.Field{Key: "admin_email", Value: tenantCreatedEvent.AdminEmail})
			}

			// Call the user provisioning service with proper RLS context.
			// Event handlers run in background goroutines without RLS context,
			// so we must set app.current_tenant_id on the DB session.
			tenantID := tenantCreatedEvent.GetAggregateID().String()
			var provisionErr error
			if h.rlsRunner != nil {
				provisionErr = h.rlsRunner.RunInBackgroundRLS(ctx, tenantID, func(rlsCtx context.Context) error {
					return h.userProvisioningService.ProvisionUserFromTenantCreation(rlsCtx, tenantCreatedEvent)
				})
			} else {
				provisionErr = h.userProvisioningService.ProvisionUserFromTenantCreation(ctx, tenantCreatedEvent)
			}
			if provisionErr != nil {
				if h.logger != nil {
					h.logger.Error("📧 Failed to provision user from tenant creation",
						domain.Field{Key: "tenant_id", Value: tenantCreatedEvent.AggregateID.String()},
						domain.Field{Key: "admin_email", Value: tenantCreatedEvent.AdminEmail},
						domain.Field{Key: "error", Value: provisionErr.Error()})
				}
				return fmt.Errorf("failed to provision user: %w", provisionErr)
			}

			if h.logger != nil {
				h.logger.Info("📧 Successfully provisioned user from tenant creation - PROCESS COMPLETE",
					domain.Field{Key: "tenant_id", Value: tenantCreatedEvent.AggregateID.String()},
					domain.Field{Key: "admin_email", Value: tenantCreatedEvent.AdminEmail})
			}

			return nil
		},
	)
}

// GetEventType returns the event type this handler processes
func (h *TenantCreatedHandler) GetEventType() string {
	return "tenant.created"
}

// GetHandlerName returns the handler name for consumer identification
func (h *TenantCreatedHandler) GetHandlerName() string {
	return "TenantCreatedHandler"
}

// convertToTenantCreatedEvent converts a generic domain event to TenantCreatedEvent
func (h *TenantCreatedHandler) convertToTenantCreatedEvent(event domain.DomainEvent) (*tenantDomain.TenantCreatedEvent, error) {
	// Try direct type assertion first
	if tenantEvent, ok := event.(*tenantDomain.TenantCreatedEvent); ok {
		return tenantEvent, nil
	}

	// If that fails, try to construct from payload
	payload := event.GetPayload()

	// Debug logging to see what payload contains
	if h.logger != nil {
		h.logger.Info("📧 DEBUG: Event payload contents",
			domain.Field{Key: "payload", Value: payload},
			domain.Field{Key: "payload_type", Value: fmt.Sprintf("%T", payload)})
	}

	// Marshal and unmarshal to convert the payload to TenantCreatedEvent
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event payload: %w", err)
	}

	// Debug logging to see marshaled JSON
	if h.logger != nil {
		h.logger.Info("📧 DEBUG: Marshaled payload JSON",
			domain.Field{Key: "json", Value: string(payloadBytes)})
	}

	var tenantEvent tenantDomain.TenantCreatedEvent
	if err := json.Unmarshal(payloadBytes, &tenantEvent); err != nil {
		return nil, fmt.Errorf("failed to unmarshal to TenantCreatedEvent: %w", err)
	}

	// Set the base event fields from the original event
	tenantEvent.BaseDomainEvent = domain.NewBaseDomainEvent(
		event.GetEventType(),
		event.GetAggregateID(),
		event.GetAggregateType(),
		event.GetUserID(),
		event.GetTenantID(),
	)
	tenantEvent.OccurredAt = event.GetOccurredAt()

	return &tenantEvent, nil
}

// RoleTemplateServiceInterface defines the interface for role template service
type RoleTemplateServiceInterface interface {
	ProvisionRoles(ctx context.Context, tenantID domain.ID, templateType, planType string) error
	CountRolesForTenant(ctx context.Context, tenantID domain.ID) (int, error)
}

// RegisterUserEventHandlers registers all user-related event handlers with the event bus
func RegisterUserEventHandlers(eventBus domain.EventBus, userProvisioningService UserProvisioningInterface, logger domain.Logger, inboxStore inbox.Store, pool *pgxpool.Pool) error {
	if logger != nil {
		logger.Info("📧 RegisterUserEventHandlers: Starting registration")
	}

	// Wrap the RLS-fenced pilot pool in the background runner so provisioning runs
	// in a tenant-scoped pgx tx (GORM-exit Phase 3). A nil pool → nil runner → the
	// handler's non-RLS fallback path.
	var rlsRunner *userRepos.BackgroundRLSRunner
	if pool != nil {
		rlsRunner = userRepos.NewBackgroundRLSRunner(pool)
	}

	handlers := []domain.EventHandler{
		NewTenantCreatedHandler(userProvisioningService, logger, inboxStore, rlsRunner),
	}

	for _, handler := range handlers {
		eventType := handler.GetEventType()
		if logger != nil {
			logger.Info("📧 RegisterUserEventHandlers: Subscribing handler",
				domain.Field{Key: "handler", Value: "TenantCreatedHandler"},
				domain.Field{Key: "event_type", Value: eventType})
		}
		if err := eventBus.Subscribe(eventType, handler); err != nil {
			if logger != nil {
				logger.Error("📧 RegisterUserEventHandlers: FAILED to subscribe handler",
					domain.Field{Key: "handler", Value: "TenantCreatedHandler"},
					domain.Field{Key: "event_type", Value: eventType},
					domain.Field{Key: "error", Value: err.Error()})
			}
			return fmt.Errorf("failed to subscribe handler %s: %w", eventType, err)
		}
		if logger != nil {
			logger.Info("📧 RegisterUserEventHandlers: Successfully subscribed handler",
				domain.Field{Key: "handler", Value: "TenantCreatedHandler"},
				domain.Field{Key: "event_type", Value: eventType})
		}
	}

	if logger != nil {
		logger.Info("📧 User event handlers registered successfully",
			domain.Field{Key: "handlers_count", Value: len(handlers)})
	}

	return nil
}

// RegisterRoleProvisioningHandler registers the role provisioning handler with the event bus
func RegisterRoleProvisioningHandler(eventBus domain.EventBus, roleTemplateService RoleTemplateServiceInterface, logger domain.Logger, inboxStore inbox.Store, pool *pgxpool.Pool) error {
	// Wrap the RLS-fenced pilot pool in the background runner. Pass an untyped nil
	// interface (not a typed-nil *BackgroundRLSRunner) when the pool is absent so
	// the handler takes its non-RLS fallback path instead of dereferencing nil.
	var handler *eventhandlers.RoleProvisioningHandler
	if pool != nil {
		handler = eventhandlers.NewRoleProvisioningHandler(roleTemplateService, logger, inboxStore, userRepos.NewBackgroundRLSRunner(pool))
	} else {
		handler = eventhandlers.NewRoleProvisioningHandler(roleTemplateService, logger, inboxStore, nil)
	}

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe role provisioning handler: %w", err)
	}

	if logger != nil {
		logger.Info("Role provisioning handler registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()})
	}

	return nil
}
