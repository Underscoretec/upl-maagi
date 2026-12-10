package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	taxServices "maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// TaxEngagementClosedHandler handles `engagement.closed` events for the tax
// module. When a tax engagement is closed:
//   - All active property tax accounts for the owner are closed.
//   - A handover report (owner tax statement PDF) is generated for the
//     outgoing engagement so the owner has a complete record.
type TaxEngagementClosedHandler struct {
	propertyTaxAccountService *taxServices.PropertyTaxAccountService
	statementService          *taxServices.TaxStatementService
	logger                    domain.Logger
	inboxStore                inbox.Store
}

// NewTaxEngagementClosedHandler creates a new handler.
func NewTaxEngagementClosedHandler(
	propertyTaxAccountService *taxServices.PropertyTaxAccountService,
	statementService *taxServices.TaxStatementService,
	logger domain.Logger,
	inboxStore inbox.Store,
) *TaxEngagementClosedHandler {
	return &TaxEngagementClosedHandler{
		propertyTaxAccountService: propertyTaxAccountService,
		statementService:          statementService,
		logger:                    logger,
		inboxStore:                inboxStore,
	}
}

// Handle processes the engagement.closed event for tax account management.
func (h *TaxEngagementClosedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "TaxEngagementClosedHandler.Handle"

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

			// Only handle tax engagements.
			if closedEvent.EngagementType != "tax" {
				h.logger.Info("Skipping non-tax engagement closure for tax module",
					domain.Field{Key: "engagement_type", Value: closedEvent.EngagementType},
					domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
				)
				return nil
			}

			h.logger.Info("Processing tax engagement closure",
				domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
				domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
				domain.Field{Key: "property_id", Value: closedEvent.PropertyID.String()},
			)

			tenantID := closedEvent.TenantID
			userID := closedEvent.ClosedBy

			// Event handlers run outside HTTP middleware, so set the tenant + role in ctx for the
			// downstream services' RLS-scoped (InTenantTx) reads/writes. No wrapping tx — each
			// service call opens its own short tx (handover-report PDF generation must not run
			// inside a long-held DB transaction).
			rlsCtx := database.ContextWithUserRole(
				database.ContextWithTenant(ctx, tenantID.String()), database.RoleAppUser)

			// Step 1: Generate handover report (tax statement PDF)
			h.generateHandoverReport(rlsCtx, closedEvent, tenantID, userID)

			// Step 2: Close all active property tax accounts for this owner
			h.closeOwnerTaxAccounts(rlsCtx, closedEvent, tenantID, userID)

			h.logger.Info("Tax engagement closure processing complete",
				domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
			)

			return nil
		},
	)
}

// GetEventType returns the event type this handler subscribes to.
func (h *TaxEngagementClosedHandler) GetEventType() string {
	return "engagement.closed"
}

// GetHandlerName returns the handler name for consumer identification.
func (h *TaxEngagementClosedHandler) GetHandlerName() string {
	return "TaxEngagementClosedHandler"
}

// generateHandoverReport generates a tax statement PDF for the owner as a
// handover document. This ensures the owner has a complete record of their
// tax filings and payments managed by the agency.
func (h *TaxEngagementClosedHandler) generateHandoverReport(
	ctx context.Context,
	closedEvent engagementDomain.EngagementClosedEvent,
	tenantID, userID domain.ID,
) {
	if h.statementService == nil {
		h.logger.Info("Tax statement service not available, skipping handover report generation",
			domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
		)
		return
	}

	if closedEvent.OwnerID.IsEmpty() {
		h.logger.Warn("Engagement closed event missing owner_id, skipping handover report",
			domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
		)
		return
	}

	// Generate a statement for the current year as the handover document
	year := time.Now().Year()

	resp, err := h.statementService.GenerateOwnerStatement(ctx, taxServices.GenerateOwnerStatementRequest{
		TenantID:    tenantID,
		OwnerID:     closedEvent.OwnerID,
		Year:        year,
		Language:    "fr", // Default to French for Côte d'Ivoire context
		GeneratedBy: userID,
		Background:  true,
	})
	if err != nil {
		h.logger.Warn("Failed to generate tax handover report",
			domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
			domain.Field{Key: "year", Value: year},
			domain.Field{Key: "error", Value: err.Error()},
		)
		// Non-fatal: account closure proceeds even if PDF generation fails
		return
	}

	h.logger.Info("Tax handover report generated successfully",
		domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
		domain.Field{Key: "document_id", Value: resp.DocumentID.String()},
		domain.Field{Key: "year", Value: year},
	)
}

// closeOwnerTaxAccounts closes all active/suspended property tax accounts for
// the owner. Accounts that are already closed are skipped.
func (h *TaxEngagementClosedHandler) closeOwnerTaxAccounts(
	ctx context.Context,
	closedEvent engagementDomain.EngagementClosedEvent,
	tenantID, userID domain.ID,
) {
	if closedEvent.OwnerID.IsEmpty() {
		h.logger.Warn("Engagement closed event missing owner_id, skipping tax account closure",
			domain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
		)
		return
	}

	// List all property tax accounts for this owner
	accounts, err := h.propertyTaxAccountService.ListByOwner(ctx, closedEvent.OwnerID, tenantID)
	if err != nil {
		h.logger.Warn("Failed to list owner tax accounts for closure",
			domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return
	}

	if len(accounts) == 0 {
		h.logger.Info("No property tax accounts found for owner, nothing to close",
			domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
		)
		return
	}

	closed := 0
	skipped := 0
	failed := 0

	for _, acct := range accounts {
		// Skip already-closed accounts
		if acct.Status == taxDomain.PropertyTaxAccountStatusClosed {
			skipped++
			continue
		}

		_, err := h.propertyTaxAccountService.CloseAccount(ctx, acct.ID, tenantID, userID)
		if err != nil {
			h.logger.Warn("Failed to close property tax account",
				domain.Field{Key: "account_id", Value: acct.ID.String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
			failed++
			continue
		}

		closed++
	}

	h.logger.Info("Owner tax accounts closure complete",
		domain.Field{Key: "owner_id", Value: closedEvent.OwnerID.String()},
		domain.Field{Key: "total", Value: len(accounts)},
		domain.Field{Key: "closed", Value: closed},
		domain.Field{Key: "skipped", Value: skipped},
		domain.Field{Key: "failed", Value: failed},
	)
}
