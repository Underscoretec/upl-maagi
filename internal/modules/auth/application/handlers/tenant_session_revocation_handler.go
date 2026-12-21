package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// Tenant lifecycle events that end every session of the tenant.
const (
	TenantSuspendedEventType = "tenant.suspended"
	TenantDeletedEventType   = "tenant.deleted"
)

// TenantSessionRevoker removes all sessions (refresh tokens) of a tenant.
type TenantSessionRevoker interface {
	DeleteByTenantID(ctx context.Context, tenantID sharedDomain.ID) (int64, error)
}

// TenantSessionRevocationHandler signs everyone out of a tenant when it is suspended or
// deactivated: their refresh tokens are deleted, so no new access token can be issued.
// Access tokens already issued are refused by the tenant-status check on every request.
type TenantSessionRevocationHandler struct {
	eventType  string
	sessions   TenantSessionRevoker
	logger     sharedDomain.Logger
	inboxStore inbox.Store
}

// NewTenantSessionRevocationHandler builds the handler for one tenant lifecycle event type.
func NewTenantSessionRevocationHandler(
	eventType string,
	sessions TenantSessionRevoker,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *TenantSessionRevocationHandler {
	return &TenantSessionRevocationHandler{
		eventType:  eventType,
		sessions:   sessions,
		logger:     logger,
		inboxStore: inboxStore,
	}
}

// GetEventType implements the EventHandler interface.
func (h *TenantSessionRevocationHandler) GetEventType() string {
	return h.eventType
}

// Handle implements the EventHandler interface.
func (h *TenantSessionRevocationHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	if h.inboxStore == nil {
		return h.revoke(ctx, event)
	}
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}
	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.GetTenantID().String(),
		event.GetEventID().String(),
		"TenantSessionRevocationHandler.Handle",
		event.GetEventType(),
		payload,
		func(ctx context.Context) error { return h.revoke(ctx, event) },
	)
}

func (h *TenantSessionRevocationHandler) revoke(ctx context.Context, event sharedDomain.DomainEvent) error {
	tenantID := event.GetTenantID()
	if tenantID.IsEmpty() {
		return fmt.Errorf("%s event %s carries no tenant id", event.GetEventType(), event.GetEventID())
	}
	removed, err := h.sessions.DeleteByTenantID(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to end sessions of tenant %s: %w", tenantID, err)
	}
	h.logger.Info("Ended all sessions of tenant",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "event_type", Value: event.GetEventType()},
		sharedDomain.Field{Key: "sessions_removed", Value: removed})
	return nil
}
