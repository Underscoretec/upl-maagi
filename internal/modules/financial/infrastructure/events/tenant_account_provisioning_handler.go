package events

// TenantAgencyAccountProvisioningHandler handles `tenant.created` events and
// ensures that both agency account kinds (commission_revenue and cash) exist for
// the newly created tenant.
//
// P5 task 5.4 — tenant onboarding.
//
// The handler is idempotent: if the tenant already has both rows (e.g. the
// migration backfilled them, or the handler fires twice), EnsureAccountsProvisioned
// is a no-op for the existing rows.
//
// Why a separate handler rather than inline provisioning in tenant_service.go?
//   - The financial module must not import the tenant module (avoid circular deps).
//   - EDA is already the established cross-module boundary (see user provisioning
//     handler, engagement handlers, etc.).
//   - The handler can be tested independently.

import (
	"context"
	"encoding/json"
	"fmt"

	financialServices "maagi/internal/modules/financial/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// tenantCreatedEventPayload mirrors the subset of tenant.domain.TenantCreatedEvent
// fields we need to provision agency accounts.  We avoid importing the tenant
// domain package here to keep the dependency graph clean.
type tenantCreatedEventPayload struct {
	TenantName string `json:"tenant_name"`
}

// TenantAgencyAccountProvisioningHandler provisions both agency account kinds
// (commission_revenue + cash) when a new tenant is created.
type TenantAgencyAccountProvisioningHandler struct {
	agencyAccountService *financialServices.AgencyAccountService
	logger               domain.Logger
	inboxStore           inbox.Store
	pilotPool            *pgxpool.Pool
}

// NewTenantAgencyAccountProvisioningHandler creates a new handler.
func NewTenantAgencyAccountProvisioningHandler(
	agencyAccountService *financialServices.AgencyAccountService,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) *TenantAgencyAccountProvisioningHandler {
	return &TenantAgencyAccountProvisioningHandler{
		agencyAccountService: agencyAccountService,
		logger:               logger,
		inboxStore:           inboxStore,
		pilotPool:            pilotPool,
	}
}

// GetEventType returns the event type this handler subscribes to.
func (h *TenantAgencyAccountProvisioningHandler) GetEventType() string {
	return "tenant.created"
}

// GetHandlerName returns the unique inbox-idempotency key for this handler.
func (h *TenantAgencyAccountProvisioningHandler) GetHandlerName() string {
	return "TenantAgencyAccountProvisioningHandler"
}

// Handle provisions both agency account kinds for the newly created tenant.
func (h *TenantAgencyAccountProvisioningHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := h.GetHandlerName()
	tenantID := event.GetTenantID()

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal tenant.created event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		tenantID.String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			h.logger.Info("TenantAgencyAccountProvisioningHandler: provisioning agency accounts",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
			)

			// Run within RLS context — event handlers execute outside HTTP middleware.
			return database.RunInTenantTx(ctx, h.pilotPool, tenantID.String(), database.RoleAppUser, func(rlsCtx context.Context, _ pgx.Tx) error {
				// The system user (zero ID) is acceptable as the creator for bootstrap rows.
				systemUserID := tenantID // use tenantID as a stable stand-in; only for audit trail

				if err := h.agencyAccountService.EnsureAccountsProvisioned(rlsCtx, tenantID, systemUserID, "XOF"); err != nil {
					return fmt.Errorf("failed to provision agency accounts for tenant %s: %w", tenantID, err)
				}

				h.logger.Info("TenantAgencyAccountProvisioningHandler: agency accounts provisioned",
					domain.Field{Key: "tenant_id", Value: tenantID.String()},
				)
				return nil
			})
		},
	)
}

// RegisterTenantAgencyAccountProvisioningHandler registers this handler with the
// event bus so that new tenants automatically receive both agency account kinds.
func RegisterTenantAgencyAccountProvisioningHandler(
	eventBus domain.EventBus,
	agencyAccountService *financialServices.AgencyAccountService,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) error {
	handler := NewTenantAgencyAccountProvisioningHandler(agencyAccountService, logger, inboxStore, pilotPool)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe tenant agency account provisioning handler: %w", err)
	}

	if logger != nil {
		logger.Info("TenantAgencyAccountProvisioningHandler registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()},
		)
	}

	return nil
}
