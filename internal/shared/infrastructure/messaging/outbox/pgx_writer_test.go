package outbox

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// TestMarshalOutboxEvent pins the serialization parity between the pgx writer and
// OutboxStore.SaveEvent: payload is the marshalled event, and metadata carries
// {timestamp, event_id, correlation_id}. A DB round-trip is covered by the
// integration test in internal/shared/integration_tests/sqlc_pilot.
func TestMarshalOutboxEvent(t *testing.T) {
	ev := domain.NewBaseDomainEvent("invoice.created", domain.NewID(), "invoice", domain.NewID(), domain.NewID())

	payload, metadata, err := marshalOutboxEvent(context.Background(), ev)
	require.NoError(t, err)

	// payload == json.Marshal(event), exactly as SaveEvent produces it.
	want, err := json.Marshal(ev)
	require.NoError(t, err)
	require.JSONEq(t, string(want), payload)

	// metadata carries the same three keys SaveEvent writes.
	var m map[string]any
	require.NoError(t, json.Unmarshal([]byte(metadata), &m))
	require.Contains(t, m, "timestamp")
	require.Contains(t, m, "event_id")
	require.Contains(t, m, "correlation_id")
	require.NotEmpty(t, m["event_id"], "event_id must be populated")
}
