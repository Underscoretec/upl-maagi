package events

// Tests for the WebSocket forwarding added to DocumentGeneratedHandler.
//
// Context: the FE subscribes to 'document.generated' on the shared WebSocket
// (frontend/maagi-ui/src/services/websocket.service.ts). Before this fix, no
// backend code forwarded the event to the realtime hub, so the FE always timed
// out and fell back to polling /api/v1/documents?related_entity=...
//
// These tests prove:
//  1. When a realtime hub is wired, the handler broadcasts exactly once per
//     event with a payload shape the FE expects (related_entity + entity_ref
//     alias, document_id, document_number, download_url passthrough).
//  2. When the hub is NOT wired (legacy behaviour, log-only), the handler
//     succeeds without panicking.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	documentDomain "maagi/internal/modules/documents/domain"
	realtimeHub "maagi/internal/modules/realtime/hub"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox/inboxtest"
)

// spyHub captures BroadcastToTenant calls for assertion.
type spyHub struct {
	calls []spyHubCall
}

type spyHubCall struct {
	tenantID sharedDomain.ID
	message  *realtimeHub.Message
}

func (s *spyHub) BroadcastToTenant(tenantID sharedDomain.ID, message *realtimeHub.Message) {
	s.calls = append(s.calls, spyHubCall{tenantID: tenantID, message: message})
}

// noopHandlerLogger is a no-op logger that satisfies sharedDomain.Logger
// (separate from MockLogger which expects mock.Mock calls for every method).
type noopHandlerLogger struct{}

func (noopHandlerLogger) Debug(string, ...sharedDomain.Field) {}
func (noopHandlerLogger) Info(string, ...sharedDomain.Field)  {}
func (noopHandlerLogger) Warn(string, ...sharedDomain.Field)  {}
func (noopHandlerLogger) Error(string, ...sharedDomain.Field) {}
func (noopHandlerLogger) Fatal(string, ...sharedDomain.Field) {}
func (noopHandlerLogger) With(...sharedDomain.Field) sharedDomain.Logger {
	return noopHandlerLogger{}
}

// makeGeneratedEvent builds a typical document.generated event for a prospect's
// proforma — matching what DocumentGenerationService writes today.
func makeGeneratedEvent(tenantID, userID sharedDomain.ID) *documentDomain.DocumentGeneratedEvent {
	prospectID := sharedDomain.NewID()
	relatedEntity := "prospect:" + prospectID.String()

	event := documentDomain.NewDocumentGeneratedEventFromParams(
		sharedDomain.NewID(),
		tenantID,
		userID,
		"PF-2026-001",
		documentDomain.TypeProposalInvoice,
		"s3://tenant/docs/PF-2026-001.pdf",
	)
	event.Payload["related_entity"] = relatedEntity
	event.Payload["download_url"] = "/api/v1/documents/" + event.GetAggregateID().String() + "/download"
	return &event
}

func TestDocumentGeneratedHandler_BroadcastsToHub_WhenWired(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	event := makeGeneratedEvent(tenantID, userID)

	hub := &spyHub{}
	inboxStore := inboxtest.NewFake()
	handler := NewDocumentGeneratedHandler(noopHandlerLogger{}, inboxStore).WithRealtimeHub(hub)

	err := handler.Handle(context.Background(), event)
	require.NoError(t, err)

	require.Len(t, hub.calls, 1, "handler must broadcast exactly once")
	call := hub.calls[0]
	assert.Equal(t, tenantID, call.tenantID, "broadcast must scope to event's tenant")
	require.NotNil(t, call.message)

	assert.Equal(t, realtimeHub.MessageTypeEvent, call.message.Type)
	assert.Equal(t, documentDomain.EventTypeDocumentGenerated, call.message.Topic,
		"topic must be 'document.generated' — the exact string the FE subscribes to")

	data, ok := call.message.Data.(map[string]interface{})
	require.True(t, ok, "message Data must be the structured map shape FE expects")
	require.NotNil(t, data)
	assert.Equal(t, event.GetAggregateID().String(), data["document_id"],
		"FE filters by document_id")
	assert.Equal(t, event.GetAggregateID().String(), data["id"],
		"FE also accepts plain `id`")
	assert.Equal(t, "PF-2026-001", data["document_number"])
	assert.Equal(t, "proposal_invoice", data["document_type"])
	assert.Equal(t, "s3://tenant/docs/PF-2026-001.pdf", data["pdf_path"])

	relatedEntity, _ := event.Payload["related_entity"].(string)
	assert.Equal(t, relatedEntity, data["related_entity"],
		"FE filters incoming events by related_entity == 'prospect:<UUID>'")
	assert.Equal(t, relatedEntity, data["entity_ref"],
		"alias `entity_ref` mirrors related_entity — FE accepts either")
	assert.Equal(t, event.Payload["download_url"], data["download_url"])
}

func TestDocumentGeneratedHandler_NoHub_DoesNotPanic(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	event := makeGeneratedEvent(tenantID, userID)

	inboxStore := inboxtest.NewFake()
	handler := NewDocumentGeneratedHandler(noopHandlerLogger{}, inboxStore)

	// No realtime hub wired. Must not panic; log-only behaviour preserved.
	require.NoError(t, handler.Handle(context.Background(), event))
}
