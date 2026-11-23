package inbox

import (
	"context"
	"encoding/json"
	"time"
)

// Store is the inbox port that event handlers depend on for idempotency. The
// production *InboxStore (pgx-backed) satisfies it; unit tests inject
// inboxtest.Fake. Depending on this interface (rather than the concrete
// *InboxStore) is what lets handler unit tests run without a database.
type Store interface {
	IsProcessed(ctx context.Context, messageID, handlerName string) (bool, error)
	MarkAsProcessed(ctx context.Context, tenantID, messageID, handlerName, eventType string, payload json.RawMessage) error
	ProcessIdempotent(ctx context.Context, tenantID, messageID, handlerName, eventType string, payload json.RawMessage, handler func(ctx context.Context) error) error
	GetProcessedEvents(ctx context.Context, handlerName string, limit int) ([]*InboxEvent, error)
	GetProcessedEventsByTenant(ctx context.Context, tenantID string, limit int) ([]*InboxEvent, error)
	CleanupProcessedEvents(ctx context.Context, olderThan time.Duration) (int64, error)
	CountProcessed(ctx context.Context) (int64, error)
	CountProcessedByHandler(ctx context.Context, handlerName string) (int64, error)
	CountProcessedByEventType(ctx context.Context, eventType string) (int64, error)
	CountProcessedSince(ctx context.Context, since time.Time) (int64, error)
	GetHandlerStatistics(ctx context.Context) (map[string]int64, error)
	GetEventTypeStatistics(ctx context.Context) (map[string]int64, error)
	GetStorageSize(ctx context.Context) (int64, error)
}

// Compile-time assertion that the production store satisfies the port.
var _ Store = (*InboxStore)(nil)
