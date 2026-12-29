package events

// EngagementTerminatedOwnerAccountHandler handles `engagement.closed` events for
// the purpose of finalising the OwnerAccount status when a property-management
// mandate ends.
//
// This handler runs alongside the existing EngagementClosedFinancialHandler (which
// posts an audit ledger entry). Having two subscribers on the same event type is
// intentional EDA design: each handler has a single, well-defined responsibility.
//
// Business rules implemented here (P4 of the post-import ledger-fixes programme):
//
//   - balance == 0  → closed          (mandate ended cleanly; no money movement needed)
//   - balance  > 0  → pending_payout  (agency still owes owner; finance team to settle)
//   - balance  < 0  → overpaid        (owner was paid more than earned; human review required)
//
// Idempotency: the handler uses the inbox store so duplicate events are no-ops.
// Invalid transitions (e.g. already-closed account) are silently skipped with a
// warning log — never return an error that would cause the event bus to retry.

import (
	"context"
	"encoding/json"
	"fmt"

	engagementDomain "maagi/internal/modules/engagement/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EngagementTerminatedOwnerAccountHandler finalises the OwnerAccount status when
// a rental or tax engagement is closed/terminated.
type EngagementTerminatedOwnerAccountHandler struct {
	ownerAccountService *financialServices.OwnerAccountService
	engagements         OwnerEngagementLister
	logger              domain.Logger
	inboxStore          inbox.Store
	pilotPool           *pgxpool.Pool
}

// OwnerEngagementLister lists an owner's engagements. The owner account spans all
// the owner's properties, so it is finalised only when the owner has no active
// engagement left.
type OwnerEngagementLister interface {
	FindByOwnerID(ctx context.Context, ownerID, tenantID domain.ID) ([]*engagementDomain.Engagement, error)
}

// NewEngagementTerminatedOwnerAccountHandler creates a new handler.
func NewEngagementTerminatedOwnerAccountHandler(
	ownerAccountService *financialServices.OwnerAccountService,
	engagements OwnerEngagementLister,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) *EngagementTerminatedOwnerAccountHandler {
	return &EngagementTerminatedOwnerAccountHandler{
		ownerAccountService: ownerAccountService,
		engagements:         engagements,
		logger:              logger,
		inboxStore:          inboxStore,
		pilotPool:           pilotPool,
	}
}

// GetEventType returns the event type this handler subscribes to.
// The domain uses "engagement.closed" for what the business calls a termination.
func (h *EngagementTerminatedOwnerAccountHandler) GetEventType() string {
	return "engagement.closed"
}

// GetHandlerName returns the unique handler name used for inbox idempotency
// tracking. Must not collide with EngagementClosedFinancialHandler.
func (h *EngagementTerminatedOwnerAccountHandler) GetHandlerName() string {
	return "EngagementTerminatedOwnerAccountHandler"
}

// Handle processes the engagement.closed event and finalises OwnerAccount status.
func (h *EngagementTerminatedOwnerAccountHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := h.GetHandlerName()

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
			var closedEvent engagementDomain.EngagementClosedEvent
			if err := json.Unmarshal(payload, &closedEvent); err != nil {
				return fmt.Errorf("failed to unmarshal engagement closed event: %w", err)
			}

			// Only handle rental and tax engagements — these have financial accounts.
			if closedEvent.EngagementType != "rental" && closedEvent.EngagementType != "tax" {
				h.logger.Info("EngagementTerminatedOwnerAccountHandler: skipping non-financial engagement",
					domain.Field{Key: "engagement_type", Value: closedEvent.EngagementType},
					domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
				)
				return nil
			}

			if closedEvent.OwnerID.IsEmpty() {
				h.logger.Warn("EngagementTerminatedOwnerAccountHandler: missing owner_id, skipping",
					domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
				)
				return nil
			}

			h.logger.Info("EngagementTerminatedOwnerAccountHandler: finalising owner account status",
				domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
				domain.Field{Key: "engagement_type", Value: closedEvent.EngagementType},
				domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
			)

			tenantID := closedEvent.TenantID

			// Run within RLS context (event handlers execute outside HTTP middleware).
			return database.RunInTenantTx(ctx, h.pilotPool, tenantID.String(), database.RoleAppUser, func(rlsCtx context.Context, _ pgx.Tx) error {
				return h.finaliseOwnerAccount(rlsCtx, closedEvent, tenantID)
			})
		},
	)
}

// finaliseOwnerAccount determines the correct terminal status for the OwnerAccount
// based on the current balance and applies the transition.
func (h *EngagementTerminatedOwnerAccountHandler) finaliseOwnerAccount(
	ctx context.Context,
	closedEvent engagementDomain.EngagementClosedEvent,
	tenantID domain.ID,
) error {
	// Look up the owner's financial account.
	resp, err := h.ownerAccountService.GetAccountByOwner(ctx, closedEvent.OwnerID, tenantID)
	if err != nil {
		h.logger.Warn("EngagementTerminatedOwnerAccountHandler: owner account not found, skipping",
			domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		// Non-fatal: owner may not have a financial account (e.g. import-only path).
		return nil
	}
	if resp == nil || resp.Account == nil {
		h.logger.Info("EngagementTerminatedOwnerAccountHandler: no owner account exists, skipping",
			domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
		)
		return nil
	}

	account := resp.Account

	// Idempotency: already closed — nothing more to do.
	if account.Status == financialDomain.OwnerAccountStatusClosed {
		h.logger.Info("EngagementTerminatedOwnerAccountHandler: account already closed, skipping",
			domain.Field{Key: "account_id", Value: account.GetID().String()},
		)
		return nil
	}

	// The account spans all the owner's properties: another active engagement keeps it open.
	if active, err := h.ownerHasActiveEngagement(ctx, closedEvent.OwnerID, tenantID, closedEvent.EngagementID); err != nil {
		return fmt.Errorf("failed to list the owner's engagements: %w", err)
	} else if active {
		h.logger.Info("EngagementTerminatedOwnerAccountHandler: the owner has another active engagement, account left as is",
			domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
			domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
		)
		return nil
	}

	// Determine target status based on balance:
	//   balance == 0 → closed         (clean termination)
	//   balance  > 0 → pending_payout (agency owes owner outstanding balance)
	//   balance  < 0 → overpaid       (owner owes agency; needs manual review)
	var targetStatus financialDomain.OwnerAccountStatus
	var statusReason string

	switch {
	case account.Balance.Amount == 0:
		targetStatus = financialDomain.OwnerAccountStatusClosed
		statusReason = "Engagement terminated; zero balance"
	case account.Balance.Amount > 0:
		targetStatus = financialDomain.OwnerAccountStatusPendingPayout
		statusReason = "Engagement terminated; outstanding balance"
	default: // balance < 0
		targetStatus = financialDomain.OwnerAccountStatusOverpaid
		statusReason = "Engagement terminated; overpaid — review required"
	}

	h.logger.Info("EngagementTerminatedOwnerAccountHandler: attempting status transition",
		domain.Field{Key: "account_id", Value: account.GetID().String()},
		domain.Field{Key: "current_status", Value: string(account.Status)},
		domain.Field{Key: "target_status", Value: string(targetStatus)},
		domain.Field{Key: "balance_amount", Value: account.Balance.Amount},
	)

	// Attempt the status transition. If the current state does not allow the
	// transition (e.g. account is suspended or in payout_processing), log a warning
	// and return nil — do not propagate the error so the event bus does not retry.
	err = h.ownerAccountService.UpdateAccountStatus(
		ctx,
		account.GetID(),
		tenantID,
		closedEvent.ClosedBy,
		targetStatus,
		statusReason,
	)
	if err != nil {
		h.logger.Warn("EngagementTerminatedOwnerAccountHandler: status transition rejected or failed",
			domain.Field{Key: "account_id", Value: account.GetID().String()},
			domain.Field{Key: "current_status", Value: string(account.Status)},
			domain.Field{Key: "target_status", Value: string(targetStatus)},
			domain.Field{Key: "error", Value: err.Error()},
		)
		// Non-fatal per plan §4.2: invalid transitions are skipped, not retried.
		return nil
	}

	h.logger.Info("EngagementTerminatedOwnerAccountHandler: owner account status finalised",
		domain.Field{Key: "account_id", Value: account.GetID().String()},
		domain.Field{Key: "new_status", Value: string(targetStatus)},
	)

	return nil
}

// ownerHasActiveEngagement reports whether the owner has an active engagement other
// than the one that closed. Without a lister it answers true: the account is left as is.
func (h *EngagementTerminatedOwnerAccountHandler) ownerHasActiveEngagement(ctx context.Context, ownerID, tenantID, closedID domain.ID) (bool, error) {
	if h.engagements == nil {
		return true, nil
	}
	engagements, err := h.engagements.FindByOwnerID(ctx, ownerID, tenantID)
	if err != nil {
		return false, err
	}
	for _, e := range engagements {
		if e.ID != closedID && e.Status == engagementDomain.EngagementStatusActive {
			return true, nil
		}
	}
	return false, nil
}

// RegisterEngagementTerminatedOwnerAccountHandler registers this handler with the
// event bus alongside existing financial event handlers.
func RegisterEngagementTerminatedOwnerAccountHandler(
	eventBus domain.EventBus,
	ownerAccountService *financialServices.OwnerAccountService,
	engagements OwnerEngagementLister,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) error {
	handler := NewEngagementTerminatedOwnerAccountHandler(ownerAccountService, engagements, logger, inboxStore, pilotPool)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe engagement terminated owner account handler: %w", err)
	}

	if logger != nil {
		logger.Info("EngagementTerminatedOwnerAccountHandler registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()},
		)
	}

	return nil
}
