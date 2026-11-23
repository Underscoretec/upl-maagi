package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TaxInstallmentDueExpenseHandler reacts to tax.installment.due events by
// auto-creating a property_tax Expense in the financial module.
//
// Design (proposal §6.3, Phase 6):
//   - The expense is created in draft/pending_approval status — an accountant
//     reviews before the ledger accrual is posted.
//   - BearerID comes from OwnerID when present. If absent, the expense is left
//     with nil BearerID and remains in draft until an approver sets the owner.
//   - Idempotency: before creating, we query expenses by (SourceType=tax,
//     SourceID=installment_id). If a match is found the handler returns nil
//     without creating a duplicate.
type TaxInstallmentDueExpenseHandler struct {
	expenseService financialServices.ExpenseServiceInterface
	logger         sharedDomain.Logger
}

// NewTaxInstallmentDueExpenseHandler creates a new handler.
func NewTaxInstallmentDueExpenseHandler(
	expenseService financialServices.ExpenseServiceInterface,
	logger sharedDomain.Logger,
) *TaxInstallmentDueExpenseHandler {
	return &TaxInstallmentDueExpenseHandler{
		expenseService: expenseService,
		logger:         logger,
	}
}

// GetEventType returns the event type this handler subscribes to.
func (h *TaxInstallmentDueExpenseHandler) GetEventType() string {
	return taxDomain.EventTypeTaxInstallmentDue
}

// GetHandlerName returns a unique handler name for consumer identification.
func (h *TaxInstallmentDueExpenseHandler) GetHandlerName() string {
	return "TaxInstallmentDueExpenseHandler"
}

// Handle processes a tax.installment.due event.
//
// The event may arrive typed (in-process) or as a generic DomainEvent with a
// JSON-marshalled payload (out-of-process via the outbox relay). Both paths
// are handled via typed assertion → JSON fallback.
func (h *TaxInstallmentDueExpenseHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Fast path: in-process typed event
	if e, ok := event.(*taxDomain.TaxInstallmentDueEvent); ok {
		return h.handleTyped(ctx, e)
	}
	if e, ok := event.(taxDomain.TaxInstallmentDueEvent); ok {
		return h.handleTyped(ctx, &e)
	}

	// Fallback path: deserialise from generic payload (outbox relay)
	payload := event.GetPayload()
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("TaxInstallmentDueExpenseHandler: failed to marshal payload: %w", err)
	}
	var e taxDomain.TaxInstallmentDueEvent
	if err := json.Unmarshal(payloadBytes, &e); err != nil {
		return fmt.Errorf("TaxInstallmentDueExpenseHandler: failed to unmarshal TaxInstallmentDueEvent: %w", err)
	}

	// Populate base fields from generic event if the JSON round-trip left them empty.
	if e.InstallmentID.IsEmpty() {
		e.InstallmentID = event.GetAggregateID()
	}

	return h.handleTyped(ctx, &e)
}

// handleTyped does the actual work once we have a strongly-typed event.
func (h *TaxInstallmentDueExpenseHandler) handleTyped(ctx context.Context, e *taxDomain.TaxInstallmentDueEvent) error {
	tenantID := e.GetTenantID()
	actorID := e.GetUserID()

	// Guard: zero or negative amount — nothing to record.
	if e.Amount.Amount <= 0 {
		h.logger.Info("TaxInstallmentDueExpenseHandler: skipping — zero or negative amount",
			sharedDomain.Field{Key: "installment_id", Value: e.InstallmentID.String()},
			sharedDomain.Field{Key: "amount", Value: e.Amount.Amount},
		)
		return nil
	}

	// Idempotency: check if an expense already exists for this installment.
	srcType := financialDomain.ExpenseSourceTax
	srcID := e.InstallmentID
	existing, _, err := h.expenseService.List(ctx, tenantID, financialDomain.ExpenseFilter{
		SourceType: &srcType,
		SourceID:   &srcID,
	}, 1, 1)
	if err != nil {
		// Non-fatal: if the check fails, proceed with creation to avoid losing the event.
		// Duplicate protection falls back to the DB unique index on (source_type, source_id)
		// if one exists, or the expense will be a safe duplicate that an approver will
		// recognise and void.
		h.logger.Warn("TaxInstallmentDueExpenseHandler: idempotency check failed, proceeding with create",
			sharedDomain.Field{Key: "installment_id", Value: e.InstallmentID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	} else if len(existing) > 0 {
		h.logger.Info("TaxInstallmentDueExpenseHandler: expense already exists for installment, skipping",
			sharedDomain.Field{Key: "installment_id", Value: e.InstallmentID.String()},
			sharedDomain.Field{Key: "existing_expense_id", Value: existing[0].GetID().String()},
		)
		return nil
	}

	// Build description.
	description := e.Description
	if description == "" {
		description = fmt.Sprintf("Tax year %d, installment %d", e.TaxYear, e.InstallmentNumber)
		if e.TaxAuthority != "" {
			description += " — " + e.TaxAuthority
		}
	} else {
		description = "Property tax — " + description
	}

	// Resolve incurred date.
	incurredDate := e.DueDate
	if incurredDate.IsZero() {
		incurredDate = time.Now().UTC()
	}

	// Build CreateExpenseRequest.
	iid := e.InstallmentID
	req := financialServices.CreateExpenseRequest{
		Category:    financialDomain.CategoryPropertyTax,
		Description: description,
		Amount:      e.Amount,
		BearerType:  financialDomain.ExpenseBearerOwner,
		// BearerID: populated from OwnerID when present; otherwise nil so the expense
		// stays in draft until an approver fills it in.
		BearerID:     e.OwnerID,
		PropertyID:   e.PropertyID,
		SourceType:   financialDomain.ExpenseSourceTax,
		SourceID:     &iid,
		IncurredDate: incurredDate,
		Metadata: sharedDomain.JSONMap{
			"installment_id":     e.InstallmentID.String(),
			"tax_account_id":     e.TaxAccountID.String(),
			"tax_year":           e.TaxYear,
			"installment_number": e.InstallmentNumber,
			"tax_authority":      e.TaxAuthority,
			"auto_created":       true,
			"source":             "tax_installment_due_event",
		},
	}

	expense, err := h.expenseService.Create(ctx, req, tenantID, actorID)
	if err != nil {
		h.logger.Error("TaxInstallmentDueExpenseHandler: failed to create expense",
			sharedDomain.Field{Key: "installment_id", Value: e.InstallmentID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return err
	}

	h.logger.Info("TaxInstallmentDueExpenseHandler: expense created",
		sharedDomain.Field{Key: "installment_id", Value: e.InstallmentID.String()},
		sharedDomain.Field{Key: "expense_id", Value: expense.GetID().String()},
		sharedDomain.Field{Key: "amount", Value: e.Amount.Amount},
		sharedDomain.Field{Key: "tax_year", Value: e.TaxYear},
		sharedDomain.Field{Key: "installment_number", Value: e.InstallmentNumber},
	)
	return nil
}

// RegisterTaxInstallmentDueExpenseHandler subscribes the handler to the event bus.
// Called from FinancialModule.RegisterEventHandlers().
func RegisterTaxInstallmentDueExpenseHandler(
	eventBus sharedDomain.EventBus,
	expenseService financialServices.ExpenseServiceInterface,
	logger sharedDomain.Logger,
) error {
	handler := NewTaxInstallmentDueExpenseHandler(expenseService, logger)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe TaxInstallmentDueExpenseHandler: %w", err)
	}

	if logger != nil {
		logger.Info("TaxInstallmentDueExpenseHandler registered",
			sharedDomain.Field{Key: "event_type", Value: handler.GetEventType()},
		)
	}

	return nil
}
