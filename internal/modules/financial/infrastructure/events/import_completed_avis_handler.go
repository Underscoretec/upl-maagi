package events

import (
	"context"
	"encoding/json"
	"fmt"

	financialServices "maagi/internal/modules/financial/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// avisEligibleImportEntityTypes are the import entity types whose rows create
// or touch financial.invoices — the ones that can leave an invoice-mode lease
// with invoices but no persisted avis PDF for its current period (the legacy
// combo import and the standalone invoice/renter-payment-with-invoice
// importers). Other import types (prospects, owners, properties, leases
// without invoices, …) never create invoice rows, so the handler is a
// cheap no-op for them.
var avisEligibleImportEntityTypes = map[importDomain.EntityType]bool{
	importDomain.EntityTypeLegacyCombo:           true,
	importDomain.EntityTypeInvoices:              true,
	importDomain.EntityTypeRenterPaymentsInvoice: true,
}

// ImportCompletedAvisHandler consumes import.job.completed and, for import
// types that create lease invoices, eagerly renders the persisted avis
// d'échéance PDF for the LATEST period invoice of every invoice-mode lease in
// the tenant — closing the Documents Hub gap a legacy import otherwise leaves
// (invoice rows exist, but unlike go-forward/sweeper invoices no PDF was ever
// rendered for them).
//
// Flag-gated and idempotent via AvisEagerGenerationService
// (IsInvoiceGenerationEnabled, default OFF — a no-op everywhere until
// invoice-first is turned on) and strictly best-effort: any failure is logged
// and swallowed. The import job has already completed successfully by the
// time this handler runs; avis generation must never retry-loop or surface as
// an import failure.
type ImportCompletedAvisHandler struct {
	batch      *financialServices.AvisEagerGenerationService
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewImportCompletedAvisHandler constructs the handler. batch may be nil
// (e.g. when the invoice repository could not be wired to its concrete type),
// in which case Handle is a no-op.
func NewImportCompletedAvisHandler(
	batch *financialServices.AvisEagerGenerationService,
	logger domain.Logger,
	inboxStore inbox.Store,
) *ImportCompletedAvisHandler {
	return &ImportCompletedAvisHandler{batch: batch, logger: logger, inboxStore: inboxStore}
}

// GetEventType satisfies domain.EventHandler.
func (h *ImportCompletedAvisHandler) GetEventType() string { return "import.job.completed" }

// GetHandlerName is used in registration logs and as the inbox handler name.
func (h *ImportCompletedAvisHandler) GetHandlerName() string {
	return "financial.ImportCompletedAvisHandler"
}

// Handle runs the eager avis-generation batch for the completed job's tenant
// when the job's entity type is one that creates lease invoices.
func (h *ImportCompletedAvisHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := h.GetHandlerName()

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal import.job.completed payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.GetTenantID().String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			var completed importDomain.ImportJobCompletedEvent
			if err := json.Unmarshal(payload, &completed); err != nil {
				return fmt.Errorf("failed to unmarshal import.job.completed event: %w", err)
			}

			if completed.Status != importDomain.ImportStatusCompleted {
				return nil
			}
			if !avisEligibleImportEntityTypes[completed.EntityType] {
				return nil
			}
			if h.batch == nil {
				return nil
			}

			generated, err := h.batch.EnsureLatestAvisForTenant(ctx, completed.TenantID)
			if err != nil {
				// Best-effort: log and swallow. The import already completed
				// successfully — avis generation must not retry-loop or be
				// mistaken for an import failure.
				if h.logger != nil {
					h.logger.Warn("Eager avis generation failed after import completion; import stays successful",
						domain.Field{Key: "job_id", Value: completed.JobID.String()},
						domain.Field{Key: "tenant_id", Value: completed.TenantID.String()},
						domain.Field{Key: "entity_type", Value: string(completed.EntityType)},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return nil
			}

			if h.logger != nil {
				h.logger.Info("Eager avis generation completed after import",
					domain.Field{Key: "job_id", Value: completed.JobID.String()},
					domain.Field{Key: "tenant_id", Value: completed.TenantID.String()},
					domain.Field{Key: "entity_type", Value: string(completed.EntityType)},
					domain.Field{Key: "generated", Value: generated})
			}
			return nil
		},
	)
}

// RegisterImportCompletedAvisHandler subscribes the eager avis-generation
// handler to import.job.completed.
func RegisterImportCompletedAvisHandler(
	eventBus domain.EventBus,
	batch *financialServices.AvisEagerGenerationService,
	logger domain.Logger,
	inboxStore inbox.Store,
) error {
	handler := NewImportCompletedAvisHandler(batch, logger, inboxStore)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe import completed avis handler: %w", err)
	}

	if logger != nil {
		logger.Info("Registered financial import.job.completed eager-avis handler",
			domain.Field{Key: "event_type", Value: handler.GetEventType()})
	}

	return nil
}
