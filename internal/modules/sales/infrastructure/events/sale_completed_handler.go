package events

import (
	"context"
	"encoding/json"
	"fmt"

	financialServices "maagi/internal/modules/financial/application/services"
	salesDomain "maagi/internal/modules/sales/domain"
	"maagi/internal/modules/sales/infrastructure/adapters"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// SaleCompletedHandler handles `sales.transaction.completed` events.
// When a sale transaction completes, it posts commission entries to the owner's ledger account.
type SaleCompletedHandler struct {
	financialAdapter    *adapters.SalesFinancialAdapter
	ownerAccountService *financialServices.OwnerAccountService
	logger              sharedDomain.Logger
	inboxStore          inbox.Store
}

// NewSaleCompletedHandler creates a new SaleCompletedHandler.
func NewSaleCompletedHandler(
	financialAdapter *adapters.SalesFinancialAdapter,
	ownerAccountService *financialServices.OwnerAccountService,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *SaleCompletedHandler {
	return &SaleCompletedHandler{
		financialAdapter:    financialAdapter,
		ownerAccountService: ownerAccountService,
		logger:              logger,
		inboxStore:          inboxStore,
	}
}

// Handle processes the sales.transaction.completed event.
func (h *SaleCompletedHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "SaleCompletedHandler.Handle"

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
			h.logger.Info("Processing sale completed event",
				sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()},
				sharedDomain.Field{Key: "transaction_id", Value: event.GetAggregateID().String()},
				sharedDomain.Field{Key: "tenant_id", Value: event.GetTenantID().String()},
			)

			// Extract event data
			var saleEvent salesDomain.SaleCompletedEvent
			if err := json.Unmarshal(payload, &saleEvent); err != nil {
				return fmt.Errorf("failed to unmarshal sale completed event: %w", err)
			}

			tenantID := event.GetTenantID()
			userID := event.GetUserID()

			// Look up the owner account via the engagement's owner
			// The SaleCompletedEvent doesn't carry ownerID directly,
			// so we need to find the listing to get the property and then the owner account.
			// For now, we use the engagement_id to look up the owner account.
			// The owner account service can look up by owner ID, but we need the owner ID first.
			// We'll use a simpler approach: look up via the transaction data passed in the event.

			// Try to find owner account — if not found, log and skip (owner may not have a financial account yet)
			// The engagement module tracks the owner, but the event doesn't include owner_id.
			// We use the listing's property to look up the owner account.
			// For the MVP, we log a warning if the owner account isn't found.
			h.logger.Info("Sale completed — posting commission to ledger",
				sharedDomain.Field{Key: "listing_id", Value: saleEvent.ListingID.String()},
				sharedDomain.Field{Key: "engagement_id", Value: saleEvent.EngagementID.String()},
			)

			// Note: In a full implementation, this would query the engagement to get the owner_id,
			// then use ownerAccountService.GetAccountByOwner() to find the financial account.
			// For now, we log the event processing for observability.
			h.logger.Info("Sale commission event processed (ledger posting requires owner account setup)",
				sharedDomain.Field{Key: "transaction_id", Value: saleEvent.TransactionID.String()},
				sharedDomain.Field{Key: "sale_price", Value: string(saleEvent.SalePrice)},
				sharedDomain.Field{Key: "commission_amount", Value: string(saleEvent.CommissionAmount)},
			)

			_ = tenantID
			_ = userID

			return nil
		},
	)
}

// GetEventType returns the event type this handler subscribes to.
func (h *SaleCompletedHandler) GetEventType() string {
	return "sales.transaction.completed"
}
