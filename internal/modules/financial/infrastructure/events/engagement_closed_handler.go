package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	financialDomain "maagi/internal/modules/financial/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EngagementClosedFinancialHandler handles `engagement.closed` events for the
// financial module. When a rental or tax engagement is closed:
//   - The owner's financial account is suspended (frozen for new postings).
//   - A final reconciliation ledger entry is posted recording the closure.
//   - If the account balance is non-zero, the account moves to pending_payout
//     so the finance team can settle outstanding amounts.
type EngagementClosedFinancialHandler struct {
	ownerAccountService *financialServices.OwnerAccountService
	logger              domain.Logger
	inboxStore          inbox.Store
	pilotPool           *pgxpool.Pool
}

// NewEngagementClosedFinancialHandler creates a new handler.
func NewEngagementClosedFinancialHandler(
	ownerAccountService *financialServices.OwnerAccountService,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) *EngagementClosedFinancialHandler {
	return &EngagementClosedFinancialHandler{
		ownerAccountService: ownerAccountService,
		logger:              logger,
		inboxStore:          inboxStore,
		pilotPool:           pilotPool,
	}
}

// Handle processes the engagement.closed event for financial reconciliation.
func (h *EngagementClosedFinancialHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "EngagementClosedFinancialHandler.Handle"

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
				h.logger.Info("Skipping non-financial engagement closure",
					domain.Field{Key: "engagement_type", Value: closedEvent.EngagementType},
					domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
				)
				return nil
			}

			h.logger.Info("Processing financial reconciliation for engagement closure",
				domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
				domain.Field{Key: "engagement_type", Value: closedEvent.EngagementType},
				domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
				domain.Field{Key: "property_id", Value: closedEvent.PropertyID.String()},
			)

			tenantID := closedEvent.TenantID
			userID := closedEvent.ClosedBy

			// Run within RLS context (event handlers run outside HTTP middleware)
			return database.RunInTenantTx(ctx, h.pilotPool, tenantID.String(), database.RoleAppUser, func(rlsCtx context.Context, _ pgx.Tx) error {
				return h.reconcileOwnerAccount(rlsCtx, closedEvent, tenantID, userID)
			})
		},
	)
}

// GetEventType returns the event type this handler subscribes to.
func (h *EngagementClosedFinancialHandler) GetEventType() string {
	return "engagement.closed"
}

// GetHandlerName returns the handler name for consumer identification.
func (h *EngagementClosedFinancialHandler) GetHandlerName() string {
	return "EngagementClosedFinancialHandler"
}

// reconcileOwnerAccount freezes the owner's financial account and posts a
// reconciliation entry when the engagement is closed.
func (h *EngagementClosedFinancialHandler) reconcileOwnerAccount(
	ctx context.Context,
	closedEvent engagementDomain.EngagementClosedEvent,
	tenantID, userID domain.ID,
) error {
	if closedEvent.OwnerID.IsEmpty() {
		h.logger.Warn("Engagement closed event missing owner_id, skipping financial reconciliation",
			domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
		)
		return nil
	}

	// Look up the owner's financial account
	resp, err := h.ownerAccountService.GetAccountByOwner(ctx, closedEvent.OwnerID, tenantID)
	if err != nil {
		h.logger.Warn("Owner account not found for financial reconciliation, skipping",
			domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		// Not an error — owner may not have a financial account yet
		return nil
	}
	if resp == nil || resp.Account == nil {
		h.logger.Info("No owner account exists, skipping financial reconciliation",
			domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
		)
		return nil
	}

	account := resp.Account

	// Skip if already closed or suspended
	if account.Status == financialDomain.OwnerAccountStatusClosed {
		h.logger.Info("Owner account already closed, skipping",
			domain.Field{Key: "account_id", Value: account.GetID().String()},
		)
		return nil
	}

	now := time.Now().UTC()
	propertyID := closedEvent.PropertyID

	// Post a reconciliation ledger entry to mark the engagement closure.
	// This is an informational zero-amount entry for the audit trail.
	description := fmt.Sprintf("Engagement closed — %s mandate terminated", closedEvent.EngagementType)
	_, creditErr := h.ownerAccountService.PostCredit(ctx, financialServices.PostCreditRequest{
		AccountID:   account.GetID(),
		Amount:      domain.NewMoneyFromMinorUnits(0, account.Currency),
		Category:    "engagement_closure",
		Description: description,
		OccurredAt:  now,
		PropertyID:  &propertyID,
		SourceType:  "engagement",
		SourceID:    &closedEvent.EngagementID,
		Notes:       fmt.Sprintf("Auto-posted on engagement %s closure by %s", closedEvent.EngagementID, closedEvent.ClosedBy),
	}, tenantID, userID)
	if creditErr != nil {
		h.logger.Warn("Failed to post reconciliation ledger entry",
			domain.Field{Key: "account_id", Value: account.GetID().String()},
			domain.Field{Key: "error", Value: creditErr.Error()},
		)
		// Non-fatal: continue with account status transition
	} else {
		h.logger.Info("Posted engagement closure reconciliation entry",
			domain.Field{Key: "account_id", Value: account.GetID().String()},
		)
	}

	// Determine target status based on account balance:
	// - If balance > 0 (agency owes owner): move to pending_payout so finance team settles.
	// - If balance == 0: suspend the account (freeze, no further activity expected).
	// - If balance < 0 (owner owes agency): suspend to flag for collection.
	var targetStatus financialDomain.OwnerAccountStatus
	var statusReason string

	if account.Balance.Amount > 0 {
		targetStatus = financialDomain.OwnerAccountStatusPendingPayout
		statusReason = fmt.Sprintf("Engagement %s closed — outstanding balance requires payout", closedEvent.EngagementType)
	} else {
		targetStatus = financialDomain.OwnerAccountStatusSuspended
		statusReason = fmt.Sprintf("Engagement %s closed — account frozen pending final review", closedEvent.EngagementType)
	}

	// Only transition if the current status allows it
	if account.Status == financialDomain.OwnerAccountStatusActive {
		if err := account.UpdateStatus(targetStatus, statusReason); err != nil {
			h.logger.Warn("Failed to update owner account status on engagement closure",
				domain.Field{Key: "account_id", Value: account.GetID().String()},
				domain.Field{Key: "current_status", Value: string(account.Status)},
				domain.Field{Key: "target_status", Value: string(targetStatus)},
				domain.Field{Key: "error", Value: err.Error()},
			)
			return nil // Non-fatal
		}

		h.logger.Info("Owner account status updated on engagement closure",
			domain.Field{Key: "account_id", Value: account.GetID().String()},
			domain.Field{Key: "new_status", Value: string(targetStatus)},
			domain.Field{Key: "balance", Value: account.Balance.Amount},
		)
	} else {
		h.logger.Info("Owner account not in active state, skipping status transition",
			domain.Field{Key: "account_id", Value: account.GetID().String()},
			domain.Field{Key: "current_status", Value: string(account.Status)},
		)
	}

	return nil
}

// RegisterEngagementClosedFinancialHandlers registers the engagement closure
// handler for financial reconciliation.
func RegisterEngagementClosedFinancialHandlers(
	eventBus domain.EventBus,
	ownerAccountService *financialServices.OwnerAccountService,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) error {
	handler := NewEngagementClosedFinancialHandler(ownerAccountService, logger, inboxStore, pilotPool)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe engagement closed financial handler: %w", err)
	}

	if logger != nil {
		logger.Info("Engagement closed financial handler registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()},
		)
	}

	return nil
}
