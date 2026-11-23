package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	documentDomain "maagi/internal/modules/documents/domain"
	realtimeHub "maagi/internal/modules/realtime/hub"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// documentRealtimeBroadcaster is the minimal subset of realtime.Hub the handler
// needs. Narrowed to an interface so tests can substitute a spy without spinning
// up a real WebSocket hub. The concrete *realtime/hub.Hub satisfies this.
type documentRealtimeBroadcaster interface {
	BroadcastToTenant(tenantID domain.ID, message *realtimeHub.Message)
}

// DocumentGeneratedHandler handles document.generated events.
//
// In addition to logging, it forwards each event to the realtime WebSocket hub
// (when wired) so the frontend's `subscribe('document.generated', ...)` fires
// without waiting for its 10-second polling fallback. Mirrors the broadcast
// pattern in internal/modules/owner/infrastructure/events/payment_event_handler.go.
type DocumentGeneratedHandler struct {
	logger      domain.Logger
	inboxStore  inbox.Store
	realtimeHub documentRealtimeBroadcaster // optional — nil = no WS forward (legacy behaviour)
}

// NewDocumentGeneratedHandler creates a new DocumentGeneratedHandler.
// The realtime hub is wired separately via WithRealtimeHub so existing callers
// in tests and legacy bootstrap paths don't need to change.
func NewDocumentGeneratedHandler(logger domain.Logger, inboxStore inbox.Store) *DocumentGeneratedHandler {
	return &DocumentGeneratedHandler{
		logger:     logger,
		inboxStore: inboxStore,
	}
}

// WithRealtimeHub wires the WebSocket hub for tenant-scoped broadcasts.
// Call this in bootstrap once the realtime service is available.
func (h *DocumentGeneratedHandler) WithRealtimeHub(hub documentRealtimeBroadcaster) *DocumentGeneratedHandler {
	h.realtimeHub = hub
	return h
}

// Handle processes DocumentGenerated events
func (h *DocumentGeneratedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "DocumentGeneratedHandler.Handle"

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
			docEvent, ok := event.(*documentDomain.DocumentGeneratedEvent)
			if !ok {
				// Fall back to payload-based logging if type assertion fails
				if h.logger != nil {
					h.logger.Info("Processing document.generated event (generic)",
						domain.Field{Key: "event_id", Value: event.GetEventID().String()},
						domain.Field{Key: "document_id", Value: event.GetAggregateID().String()},
						domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
				}
				return nil
			}

			if h.logger != nil {
				h.logger.Info("Processing DocumentGenerated event",
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: "document_id", Value: event.GetAggregateID().String()},
					domain.Field{Key: "document_number", Value: docEvent.DocumentNumber},
					domain.Field{Key: "document_type", Value: docEvent.DocumentType},
					domain.Field{Key: "pdf_path", Value: docEvent.PDFPath},
					domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
			}

			// Forward to WebSocket — non-fatal. The frontend filters by
			// `related_entity` (e.g. "prospect:<UUID>") so we pass through whatever
			// the event payload carries plus the structured fields the receiver expects.
			if h.realtimeHub != nil {
				tenantID := event.GetTenantID()
				data := map[string]interface{}{
					"id":              event.GetAggregateID().String(),
					"document_id":     event.GetAggregateID().String(),
					"document_number": docEvent.DocumentNumber,
					"document_type":   docEvent.DocumentType,
					"pdf_path":        docEvent.PDFPath,
				}
				// Pull the optional fields the generator stamped on the payload map.
				// (related_entity + download_url — see document_generation_service.go:283-284)
				if docEvent.Payload != nil {
					if v, ok := docEvent.Payload["related_entity"]; ok {
						data["related_entity"] = v
						data["entity_ref"] = v // alias the FE also accepts
					}
					if v, ok := docEvent.Payload["download_url"]; ok {
						data["download_url"] = v
					}
				}
				message := &realtimeHub.Message{
					ID:        domain.NewID().String(),
					Type:      realtimeHub.MessageTypeEvent,
					Topic:     documentDomain.EventTypeDocumentGenerated,
					Data:      data,
					TenantID:  tenantID,
					Timestamp: time.Now().UnixNano(),
				}
				h.realtimeHub.BroadcastToTenant(tenantID, message)
			}

			return nil
		},
	)
}

// GetEventType returns the event type this handler processes
func (h *DocumentGeneratedHandler) GetEventType() string {
	return documentDomain.EventTypeDocumentGenerated
}

// DocumentSentHandler handles document.sent events
type DocumentSentHandler struct {
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewDocumentSentHandler creates a new DocumentSentHandler
func NewDocumentSentHandler(logger domain.Logger, inboxStore inbox.Store) *DocumentSentHandler {
	return &DocumentSentHandler{
		logger:     logger,
		inboxStore: inboxStore,
	}
}

// Handle processes DocumentSent events
func (h *DocumentSentHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "DocumentSentHandler.Handle"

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
			docEvent, ok := event.(*documentDomain.DocumentSentEvent)
			if !ok {
				if h.logger != nil {
					h.logger.Info("Processing document.sent event (generic)",
						domain.Field{Key: "event_id", Value: event.GetEventID().String()},
						domain.Field{Key: "document_id", Value: event.GetAggregateID().String()},
						domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
				}
				return nil
			}

			if h.logger != nil {
				h.logger.Info("Processing DocumentSent event",
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: "document_id", Value: event.GetAggregateID().String()},
					domain.Field{Key: "document_number", Value: docEvent.DocumentNumber},
					domain.Field{Key: "recipient", Value: docEvent.Recipient},
					domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
			}

			return nil
		},
	)
}

// GetEventType returns the event type this handler processes
func (h *DocumentSentHandler) GetEventType() string {
	return documentDomain.EventTypeDocumentSent
}

// DocumentArchivedHandler handles document.archived events
type DocumentArchivedHandler struct {
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewDocumentArchivedHandler creates a new DocumentArchivedHandler
func NewDocumentArchivedHandler(logger domain.Logger, inboxStore inbox.Store) *DocumentArchivedHandler {
	return &DocumentArchivedHandler{
		logger:     logger,
		inboxStore: inboxStore,
	}
}

// Handle processes DocumentArchived events
func (h *DocumentArchivedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "DocumentArchivedHandler.Handle"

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
			docEvent, ok := event.(*documentDomain.DocumentArchivedEvent)
			if !ok {
				if h.logger != nil {
					h.logger.Info("Processing document.archived event (generic)",
						domain.Field{Key: "event_id", Value: event.GetEventID().String()},
						domain.Field{Key: "document_id", Value: event.GetAggregateID().String()},
						domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
				}
				return nil
			}

			if h.logger != nil {
				h.logger.Info("Processing DocumentArchived event",
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: "document_id", Value: event.GetAggregateID().String()},
					domain.Field{Key: "document_number", Value: docEvent.DocumentNumber},
					domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
			}

			return nil
		},
	)
}

// GetEventType returns the event type this handler processes
func (h *DocumentArchivedHandler) GetEventType() string {
	return documentDomain.EventTypeDocumentArchived
}

// InvoiceCreatedDocumentHandler handles invoice.created events from the financial module
type InvoiceCreatedDocumentHandler struct {
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewInvoiceCreatedDocumentHandler creates a new InvoiceCreatedDocumentHandler
func NewInvoiceCreatedDocumentHandler(logger domain.Logger, inboxStore inbox.Store) *InvoiceCreatedDocumentHandler {
	return &InvoiceCreatedDocumentHandler{
		logger:     logger,
		inboxStore: inboxStore,
	}
}

// Handle processes invoice.created events
func (h *InvoiceCreatedDocumentHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "InvoiceCreatedDocumentHandler.Handle"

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
				h.logger.Info("Processing invoice.created event for document generation",
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: "invoice_id", Value: event.GetAggregateID().String()},
					domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
			}

			// Future: auto-generate invoice PDF via entity-driven generation
			// 1. Look up invoice data via assembler
			// 2. Find default invoice template
			// 3. Generate PDF
			// 4. Link to invoice record

			return nil
		},
	)
}

// GetEventType returns the event type this handler processes
func (h *InvoiceCreatedDocumentHandler) GetEventType() string {
	return "invoice.created"
}

// RegisterDocumentEventHandlers registers all document event handlers with the event bus.
// Pass a non-nil hub to enable WebSocket forwarding of document.generated events
// (so the FE's `subscribe('document.generated', ...)` fires without waiting for its
// polling fallback). Pass nil to preserve the previous log-only behaviour — useful for
// tests and bootstrap paths where the realtime hub is not available.
func RegisterDocumentEventHandlers(eventBus domain.EventBus, logger domain.Logger, inboxStore inbox.Store, hub documentRealtimeBroadcaster) error {
	docGeneratedHandler := NewDocumentGeneratedHandler(logger, inboxStore)
	if hub != nil {
		docGeneratedHandler = docGeneratedHandler.WithRealtimeHub(hub)
	}
	handlers := []domain.EventHandler{
		docGeneratedHandler,
		NewDocumentSentHandler(logger, inboxStore),
		NewDocumentArchivedHandler(logger, inboxStore),
		NewInvoiceCreatedDocumentHandler(logger, inboxStore),
	}

	for _, handler := range handlers {
		if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
			return fmt.Errorf("failed to subscribe handler %s: %w", handler.GetEventType(), err)
		}
	}

	if logger != nil {
		logger.Info("Document event handlers registered",
			domain.Field{Key: "handlers_count", Value: len(handlers)})
	}

	return nil
}
