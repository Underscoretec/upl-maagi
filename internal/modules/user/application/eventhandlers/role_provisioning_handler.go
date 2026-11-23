package eventhandlers

import (
	"context"
	"encoding/json"
	"fmt"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// RoleTemplateServiceInterface defines the interface for role template service
type RoleTemplateServiceInterface interface {
	ProvisionRoles(ctx context.Context, tenantID domain.ID, templateType, planType string) error
	CountRolesForTenant(ctx context.Context, tenantID domain.ID) (int, error)
}

// backgroundRLSRunner runs a function inside a background RLS context scoped to a
// tenant. The concrete impl (repositories.BackgroundRLSRunner) owns the
// persistence driver, keeping this handler driver-free. Nil disables RLS-scoped
// execution (fallback path — runs the function directly).
type backgroundRLSRunner interface {
	RunInBackgroundRLS(ctx context.Context, tenantID string, fn func(ctx context.Context) error) error
}

// RoleProvisioningHandler handles tenant created events to provision roles
type RoleProvisioningHandler struct {
	roleTemplateService RoleTemplateServiceInterface
	logger              domain.Logger
	inboxStore          inbox.Store
	rlsRunner           backgroundRLSRunner
}

// NewRoleProvisioningHandler creates a new role provisioning handler
func NewRoleProvisioningHandler(
	roleTemplateService RoleTemplateServiceInterface,
	logger domain.Logger,
	inboxStore inbox.Store,
	rlsRunner backgroundRLSRunner,
) *RoleProvisioningHandler {
	return &RoleProvisioningHandler{
		roleTemplateService: roleTemplateService,
		logger:              logger,
		inboxStore:          inboxStore,
		rlsRunner:           rlsRunner,
	}
}

// Handle processes tenant created events and provisions roles
func (h *RoleProvisioningHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "RoleProvisioningHandler.Handle"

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
			// Convert the generic domain event to TenantCreatedEvent
			tenantCreatedEvent, err := h.convertToTenantCreatedEvent(event)
			if err != nil {
				h.logger.Error("Failed to convert event to TenantCreatedEvent",
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: "event_type", Value: event.GetEventType()},
					domain.Field{Key: "error", Value: err.Error()})
				return fmt.Errorf("failed to convert event: %w", err)
			}

			h.logger.Info("Handling tenant created event for role provisioning",
				domain.Field{Key: "tenant_id", Value: tenantCreatedEvent.GetAggregateID().String()},
				domain.Field{Key: "tenant_name", Value: tenantCreatedEvent.TenantName},
				domain.Field{Key: "plan_type", Value: tenantCreatedEvent.PlanType},
				domain.Field{Key: "template", Value: tenantCreatedEvent.Template})

			// Determine template type
			templateType := tenantCreatedEvent.Template
			if templateType == "" {
				templateType = "real-estate" // Default template
				h.logger.Warn("No template specified in event, using default",
					domain.Field{Key: "default_template", Value: templateType})
			}

			// Determine plan type
			planType := tenantCreatedEvent.PlanType
			if planType == "" {
				planType = "starter" // Default plan
				h.logger.Warn("No plan type specified in event, using default",
					domain.Field{Key: "default_plan", Value: planType})
			}

			// Convert plan type (handle variations)
			planType = h.normalizePlanType(planType)

			// Provision roles using template
			// CRITICAL: Event handlers run in background goroutines without RLS context.
			// We must set up tenant context on the DB session so that RLS policies allow
			// INSERTs into tenant-isolated tables like identity.roles.
			tenantID := tenantCreatedEvent.GetAggregateID()

			provisionFn := func(fnCtx context.Context) error {
				return h.roleTemplateService.ProvisionRoles(fnCtx, tenantID, templateType, planType)
			}

			if h.rlsRunner != nil {
				err = h.rlsRunner.RunInBackgroundRLS(ctx, tenantID.String(), provisionFn)
			} else {
				err = provisionFn(ctx)
			}
			if err != nil {
				h.logger.Error("Failed to provision roles for new tenant",
					domain.Field{Key: "tenant_id", Value: tenantID.String()},
					domain.Field{Key: "error", Value: err.Error()})
				return fmt.Errorf("failed to provision roles: %w", err)
			}

			h.logger.Info("Successfully provisioned roles for new tenant",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "template_type", Value: templateType},
				domain.Field{Key: "plan_type", Value: planType})

			// Count roles created
			var roleCount int
			countFn := func(fnCtx context.Context) error {
				var countErr error
				roleCount, countErr = h.roleTemplateService.CountRolesForTenant(fnCtx, tenantID)
				return countErr
			}

			if h.rlsRunner != nil {
				err = h.rlsRunner.RunInBackgroundRLS(ctx, tenantID.String(), countFn)
			} else {
				err = countFn(ctx)
			}
			if err != nil {
				h.logger.Warn("Could not count provisioned roles",
					domain.Field{Key: "tenant_id", Value: tenantID.String()},
					domain.Field{Key: "error", Value: err.Error()})
			} else {
				h.logger.Info("Role provisioning complete",
					domain.Field{Key: "tenant_id", Value: tenantID.String()},
					domain.Field{Key: "roles_created", Value: roleCount})
			}

			return nil
		},
	)
}

// normalizePlanType converts various plan type names to standardized values
func (h *RoleProvisioningHandler) normalizePlanType(planType string) string {
	switch planType {
	case "pro", "professional", "Professional", "Pro":
		return "professional"
	case "starter", "Starter", "basic", "Basic":
		return "starter"
	case "enterprise", "Enterprise", "premium", "Premium":
		return "enterprise"
	default:
		h.logger.Warn("Unknown plan type, defaulting to starter",
			domain.Field{Key: "provided_plan", Value: planType},
			domain.Field{Key: "normalized_plan", Value: "starter"})
		return "starter"
	}
}

// GetEventType returns the event type this handler subscribes to
func (h *RoleProvisioningHandler) GetEventType() string {
	return "tenant.created"
}

// GetHandlerName returns the name of this handler for logging
func (h *RoleProvisioningHandler) GetHandlerName() string {
	return "RoleProvisioningHandler"
}

// convertToTenantCreatedEvent converts a generic domain event to TenantCreatedEvent
func (h *RoleProvisioningHandler) convertToTenantCreatedEvent(event domain.DomainEvent) (*tenantDomain.TenantCreatedEvent, error) {
	// Try direct type assertion first
	if tenantEvent, ok := event.(*tenantDomain.TenantCreatedEvent); ok {
		return tenantEvent, nil
	}

	// If that fails, extract from payload (happens when event comes from NATS)
	payload := event.GetPayload()

	// Marshal and unmarshal to convert the payload to TenantCreatedEvent
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event payload: %w", err)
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
