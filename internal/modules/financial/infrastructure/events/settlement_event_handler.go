package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SettlementEventHandler handles settlement events from the rental module.
// When a lease settlement is finalized, this handler processes the settlement
// on the renter's financial account (posting deductions, credits, and transitioning status).
type SettlementEventHandler struct {
	renterAccountService *financialServices.RenterAccountService
	logger               domain.Logger
	inboxStore           inbox.Store
	pilotPool            *pgxpool.Pool // RLS-subject pool for RunInTenantTx
}

// NewSettlementEventHandler creates a new settlement event handler.
func NewSettlementEventHandler(
	renterAccountService *financialServices.RenterAccountService,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) *SettlementEventHandler {
	return &SettlementEventHandler{
		renterAccountService: renterAccountService,
		logger:               logger,
		inboxStore:           inboxStore,
		pilotPool:            pilotPool,
	}
}

// Handle processes the rental.lease.settlement_calculated event.
func (h *SettlementEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "SettlementEventHandler.Handle"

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
				h.logger.Info("Processing settlement calculated event",
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: "lease_id", Value: event.GetAggregateID().String()},
					domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()},
				)
			}

			// Convert event payload to ProcessSettlementRequest
			req, err := h.convertToSettlementRequest(event)
			if err != nil {
				if h.logger != nil {
					h.logger.Error("Failed to convert settlement event",
						domain.Field{Key: "error", Value: err.Error()},
					)
				}
				return fmt.Errorf("failed to convert settlement event: %w", err)
			}

			// Run DB operations within RLS context so that tenant isolation
			// policies allow the queries (event handlers run outside HTTP
			// middleware, so app.current_tenant_id is not set by default).
			return database.RunInTenantTx(ctx, h.pilotPool, req.TenantID.String(), database.RoleAppUser, func(rlsCtx context.Context, _ pgx.Tx) error {
				// Process the settlement on the renter account
				resp, err := h.renterAccountService.ProcessSettlement(rlsCtx, *req)
				if err != nil {
					if h.logger != nil {
						h.logger.Error("Failed to process settlement",
							domain.Field{Key: "lease_id", Value: req.LeaseID.String()},
							domain.Field{Key: "error", Value: err.Error()},
						)
					}
					return fmt.Errorf("failed to process settlement: %w", err)
				}

				if h.logger != nil {
					h.logger.Info("Settlement processed successfully",
						domain.Field{Key: "account_id", Value: resp.Account.GetID().String()},
						domain.Field{Key: "final_status", Value: string(resp.Account.Status)},
					)
				}

				return nil
			})
		},
	)
}

// GetEventType returns the event type this handler processes.
func (h *SettlementEventHandler) GetEventType() string {
	return "rental.lease.settlement_calculated"
}

// GetHandlerName returns the handler name for consumer identification.
func (h *SettlementEventHandler) GetHandlerName() string {
	return "SettlementEventHandler"
}

// settlementEventPayload is used to deserialize the settlement event payload.
type settlementEventPayload struct {
	LeaseID             domain.ID          `json:"lease_id"`
	RenterID            domain.ID          `json:"renter_id"`
	OwnerID             domain.ID          `json:"owner_id"`
	PropertyID          domain.ID          `json:"property_id"`
	UnitID              *domain.ID         `json:"unit_id,omitempty"`
	TenantID            domain.ID          `json:"tenant_id"`
	TerminationDate     time.Time          `json:"termination_date"`
	SecurityDepositHeld domain.Money       `json:"security_deposit_held"`
	Deductions          []deductionPayload `json:"deductions"`
	DeductionsTotal     domain.Money       `json:"deductions_total"`
	NetBalance          domain.Money       `json:"net_balance"`
	CalculatedBy        domain.ID          `json:"calculated_by"`
	Notes               string             `json:"notes,omitempty"`
}

type deductionPayload struct {
	Type        string       `json:"type"`
	Description string       `json:"description"`
	Amount      domain.Money `json:"amount"`
	Reference   string       `json:"reference,omitempty"`
}

// convertToSettlementRequest converts a generic domain event to ProcessSettlementRequest.
func (h *SettlementEventHandler) convertToSettlementRequest(event domain.DomainEvent) (*financialServices.ProcessSettlementRequest, error) {
	payload := event.GetPayload()

	// Marshal and unmarshal to convert payload to structured data
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event payload: %w", err)
	}

	var data settlementEventPayload
	if err := json.Unmarshal(payloadBytes, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal settlement payload: %w", err)
	}

	// Convert deductions
	deductions := make([]financialServices.SettlementDeductionItem, len(data.Deductions))
	for i, d := range data.Deductions {
		deductions[i] = financialServices.SettlementDeductionItem{
			Type:        d.Type,
			Description: d.Description,
			Amount:      d.Amount,
			Reference:   d.Reference,
		}
	}

	return &financialServices.ProcessSettlementRequest{
		LeaseID:             data.LeaseID,
		RenterID:            data.RenterID,
		OwnerID:             data.OwnerID,
		PropertyID:          data.PropertyID,
		UnitID:              data.UnitID,
		TenantID:            data.TenantID,
		TerminationDate:     data.TerminationDate,
		SecurityDepositHeld: data.SecurityDepositHeld,
		Deductions:          deductions,
		DeductionsTotal:     data.DeductionsTotal,
		NetBalance:          data.NetBalance,
		CalculatedBy:        data.CalculatedBy,
		Notes:               data.Notes,
	}, nil
}

// RegisterSettlementEventHandlers registers all settlement-related event handlers.
func RegisterSettlementEventHandlers(
	eventBus domain.EventBus,
	renterAccountService *financialServices.RenterAccountService,
	logger domain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) error {
	handler := NewSettlementEventHandler(renterAccountService, logger, inboxStore, pilotPool)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe settlement event handler: %w", err)
	}

	if logger != nil {
		logger.Info("Settlement event handler registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()},
		)
	}

	return nil
}
