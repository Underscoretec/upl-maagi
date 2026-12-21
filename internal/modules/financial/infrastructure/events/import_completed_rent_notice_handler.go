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

// rentNoticeEligibleImportEntityTypes are the import entity types whose rows create
// or touch financial.invoices — the ones that can leave an invoice-mode lease
// with invoices but no persisted rent notice PDF for its current period (the legacy
// combo import and the standalone invoice/renter-payment-with-invoice
// importers). Other import types (prospects, owners, properties, leases
// without invoices, …) never create invoice rows, so the handler is a
// cheap no-op for them.
var rentNoticeEligibleImportEntityTypes = map[importDomain.EntityType]bool{
	importDomain.EntityTypeLegacyCombo:           true,
	importDomain.EntityTypeInvoices:              true,
	importDomain.EntityTypeRenterPaymentsInvoice: true,
}

// ImportCompletedRentNoticeHandler consumes import.job.completed and, for import
// types that create lease invoices, queues the render of the persisted rent
// notice PDF for the LATEST period invoice of every invoice-mode lease in
// the tenant — closing the Documents Hub gap a legacy import otherwise leaves
// (invoice rows exist, but unlike go-forward/sweeper invoices no PDF was ever
// rendered for them).
//
// Flag-gated and idempotent via RentNoticeBatchService
// (IsInvoiceGenerationEnabled). The handler only queues one render job per
// lease, so it returns quickly; a failure to queue is returned and the event is
// delivered again. Renders that keep failing appear in the agency's list of
// documents that could not be rendered. The import's own status is unaffected.
type ImportCompletedRentNoticeHandler struct {
	batch      *financialServices.RentNoticeBatchService
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewImportCompletedRentNoticeHandler constructs the handler. batch may be nil
// (e.g. when the invoice repository could not be wired to its concrete type),
// in which case Handle is a no-op.
func NewImportCompletedRentNoticeHandler(
	batch *financialServices.RentNoticeBatchService,
	logger domain.Logger,
	inboxStore inbox.Store,
) *ImportCompletedRentNoticeHandler {
	return &ImportCompletedRentNoticeHandler{batch: batch, logger: logger, inboxStore: inboxStore}
}

// GetEventType satisfies domain.EventHandler.
func (h *ImportCompletedRentNoticeHandler) GetEventType() string { return "import.job.completed" }

// GetHandlerName is used in registration logs and as the inbox handler name.
func (h *ImportCompletedRentNoticeHandler) GetHandlerName() string {
	return "financial.ImportCompletedRentNoticeHandler"
}

// Handle runs the rent notice batch for the completed job's tenant
// when the job's entity type is one that creates lease invoices.
func (h *ImportCompletedRentNoticeHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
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
			if !rentNoticeEligibleImportEntityTypes[completed.EntityType] {
				return nil
			}
			if h.batch == nil {
				return nil
			}

			queued, err := h.batch.QueueLatestRentNotices(ctx, completed.TenantID)
			if err != nil {
				// Queuing only lists invoices and inserts jobs, so a failure is
				// transient (database, or job client not started yet): return it
				// so the event is delivered again. The import's own status is
				// unaffected; this consumer is separate.
				if h.logger != nil {
					h.logger.Warn("Could not queue the rent notice renders after import completion; the event will be retried",
						domain.Field{Key: "job_id", Value: completed.JobID.String()},
						domain.Field{Key: "tenant_id", Value: completed.TenantID.String()},
						domain.Field{Key: "entity_type", Value: string(completed.EntityType)},
						domain.Field{Key: "error", Value: err.Error()})
				}
				return err
			}

			if h.logger != nil {
				h.logger.Info("Rent notice renders queued after import",
					domain.Field{Key: "job_id", Value: completed.JobID.String()},
					domain.Field{Key: "tenant_id", Value: completed.TenantID.String()},
					domain.Field{Key: "entity_type", Value: string(completed.EntityType)},
					domain.Field{Key: "queued", Value: queued})
			}
			return nil
		},
	)
}

// RegisterImportCompletedRentNoticeHandler subscribes the rent notice batch
// handler to import.job.completed.
func RegisterImportCompletedRentNoticeHandler(
	eventBus domain.EventBus,
	batch *financialServices.RentNoticeBatchService,
	logger domain.Logger,
	inboxStore inbox.Store,
) error {
	handler := NewImportCompletedRentNoticeHandler(batch, logger, inboxStore)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe import completed rent notice handler: %w", err)
	}

	if logger != nil {
		logger.Info("Registered financial import.job.completed rent notice handler",
			domain.Field{Key: "event_type", Value: handler.GetEventType()})
	}

	return nil
}
