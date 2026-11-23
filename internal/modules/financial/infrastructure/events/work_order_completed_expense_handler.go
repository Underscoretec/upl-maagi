package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// WorkOrderCompletedExpenseHandler reacts to maintenance.workorder.completed events
// by creating a matching pending-approval Expense row in the financial module.
//
// Design (proposal §6.1, Phase 4):
//   - The expense is created in draft/pending_approval status — an accountant reviews
//     before the ledger accrual is posted. Auto-approval is deferred to a future phase.
//   - VendorID maps directly from ContractorID because Phase 1 backfilled every
//     contractor row in maintenance.contractors as a vendor in financial.vendors
//     with the same UUID (see migration 20260411000009).
//   - BearerID is intentionally nil: owner-bearer expenses without a bearer_id remain
//     in draft and cannot be approved until an approver sets the owner account. This is
//     the correct "needs human review" behaviour.
type WorkOrderCompletedExpenseHandler struct {
	expenseService financialServices.ExpenseServiceInterface
	logger         sharedDomain.Logger
}

// NewWorkOrderCompletedExpenseHandler creates a new handler.
func NewWorkOrderCompletedExpenseHandler(
	expenseService financialServices.ExpenseServiceInterface,
	logger sharedDomain.Logger,
) *WorkOrderCompletedExpenseHandler {
	return &WorkOrderCompletedExpenseHandler{
		expenseService: expenseService,
		logger:         logger,
	}
}

// GetEventType returns the event type this handler subscribes to.
func (h *WorkOrderCompletedExpenseHandler) GetEventType() string {
	return maintenanceDomain.EventTypeWorkOrderCompleted
}

// GetHandlerName returns the handler name for consumer identification.
func (h *WorkOrderCompletedExpenseHandler) GetHandlerName() string {
	return "WorkOrderCompletedExpenseHandler"
}

// Handle processes a maintenance.workorder.completed event.
//
// The event arrives either as a typed *WorkOrderCompletedEvent (in-process) or
// as a generic DomainEvent with a JSON-marshalled payload (out-of-process via the
// outbox relay). Both cases are handled: we first try a direct type-assertion and
// fall back to payload JSON unmarshalling.
func (h *WorkOrderCompletedExpenseHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Fast path: in-process typed event
	if e, ok := event.(*maintenanceDomain.WorkOrderCompletedEvent); ok {
		return h.handleTyped(ctx, e)
	}
	if e, ok := event.(maintenanceDomain.WorkOrderCompletedEvent); ok {
		return h.handleTyped(ctx, &e)
	}

	// Fallback path: deserialise from generic payload (outbox relay delivers this way)
	payload := event.GetPayload()
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("WorkOrderCompletedExpenseHandler: failed to marshal payload: %w", err)
	}
	var e maintenanceDomain.WorkOrderCompletedEvent
	if err := json.Unmarshal(payloadBytes, &e); err != nil {
		return fmt.Errorf("WorkOrderCompletedExpenseHandler: failed to unmarshal WorkOrderCompletedEvent: %w", err)
	}

	// Populate fields from the base event if the JSON round-trip left them empty
	if e.WorkOrderID.IsEmpty() {
		e.WorkOrderID = event.GetAggregateID()
	}
	if e.CompletedBy.IsEmpty() {
		e.CompletedBy = event.GetUserID()
	}

	return h.handleTyped(ctx, &e)
}

// handleTyped does the actual work once we have a strongly-typed event.
func (h *WorkOrderCompletedExpenseHandler) handleTyped(ctx context.Context, e *maintenanceDomain.WorkOrderCompletedEvent) error {
	tenantID := e.GetTenantID()
	actorID := e.CompletedBy

	// Guard: no cost → no expense.
	if e.ActualCost == nil || e.ActualCost.Amount <= 0 {
		h.logger.Info("WorkOrderCompletedExpenseHandler: skipping — no positive actual_cost",
			sharedDomain.Field{Key: "work_order_id", Value: e.WorkOrderID.String()},
		)
		return nil
	}

	// Map maintenance category → expense category (§6.1).
	expCategory := mapMaintenanceToExpenseCategory(e.Category)

	// Build the description.
	description := "Maintenance — " + e.Title
	if e.Title == "" {
		description = fmt.Sprintf("Maintenance work order %s", e.WorkOrderID.String())
	}

	// Resolve incurred date.
	incurredDate := e.CompletedAt
	if incurredDate.IsZero() {
		incurredDate = time.Now().UTC()
	}

	// Resolve PropertyID pointer (the event carries a value type, not a pointer).
	var propertyID *sharedDomain.ID
	if !e.PropertyID.IsEmpty() {
		pid := e.PropertyID
		propertyID = &pid
	}

	// workOrderID as source pointer.
	woid := e.WorkOrderID

	req := financialServices.CreateExpenseRequest{
		Category:     expCategory,
		Description:  description,
		Amount:       *e.ActualCost,
		BearerType:   financialDomain.ExpenseBearerOwner,
		// BearerID intentionally nil: the approver must set the owner account ID.
		PropertyID:   propertyID,
		VendorID:     e.ContractorID, // same UUID as vendor — Phase 1 backfill
		SourceType:   financialDomain.ExpenseSourceWorkOrder,
		SourceID:     &woid,
		IncurredDate: incurredDate,
		Metadata: sharedDomain.JSONMap{
			"work_order_id": e.WorkOrderID.String(),
			"auto_created":  true,
			"source":        "work_order_completed_event",
		},
	}

	expense, err := h.expenseService.Create(ctx, req, tenantID, actorID)
	if err != nil {
		h.logger.Error("WorkOrderCompletedExpenseHandler: failed to create expense",
			sharedDomain.Field{Key: "work_order_id", Value: e.WorkOrderID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return err
	}

	h.logger.Info("WorkOrderCompletedExpenseHandler: expense created",
		sharedDomain.Field{Key: "work_order_id", Value: e.WorkOrderID.String()},
		sharedDomain.Field{Key: "expense_id", Value: expense.GetID().String()},
		sharedDomain.Field{Key: "amount", Value: e.ActualCost.Amount},
		sharedDomain.Field{Key: "category", Value: string(expCategory)},
	)
	return nil
}

// mapMaintenanceToExpenseCategory converts MaintenanceCategory → ExpenseCategory.
// Mapping logic follows proposal §6.1 table.
func mapMaintenanceToExpenseCategory(cat maintenanceDomain.MaintenanceCategory) financialDomain.ExpenseCategory {
	switch cat {
	// Repair-type categories
	case maintenanceDomain.MaintenanceCategoryEmergency:
		return financialDomain.CategoryRepair

	// Standard maintenance trade categories
	case maintenanceDomain.MaintenanceCategoryPlumbing,
		maintenanceDomain.MaintenanceCategoryElectrical,
		maintenanceDomain.MaintenanceCategoryHVAC,
		maintenanceDomain.MaintenanceCategoryAppliance,
		maintenanceDomain.MaintenanceCategoryCarpentry,
		maintenanceDomain.MaintenanceCategoryPainting,
		maintenanceDomain.MaintenanceCategoryFlooring,
		maintenanceDomain.MaintenanceCategoryRoofing,
		maintenanceDomain.MaintenanceCategoryGeneral:
		return financialDomain.CategoryMaintenance

	// Cleaning & landscaping
	case maintenanceDomain.MaintenanceCategoryLandscaping,
		maintenanceDomain.MaintenanceCategoryCleaning:
		return financialDomain.CategoryCleaning

	// Security
	case maintenanceDomain.MaintenanceCategorySecurity:
		return financialDomain.CategorySecurity

	default:
		return financialDomain.CategoryOther
	}
}

// RegisterWorkOrderCompletedExpenseHandler subscribes the handler to the event bus.
// Called from FinancialModule.RegisterEventHandlers().
func RegisterWorkOrderCompletedExpenseHandler(
	eventBus sharedDomain.EventBus,
	expenseService financialServices.ExpenseServiceInterface,
	logger sharedDomain.Logger,
) error {
	handler := NewWorkOrderCompletedExpenseHandler(expenseService, logger)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe WorkOrderCompletedExpenseHandler: %w", err)
	}

	if logger != nil {
		logger.Info("WorkOrderCompletedExpenseHandler registered",
			sharedDomain.Field{Key: "event_type", Value: handler.GetEventType()},
		)
	}

	return nil
}
