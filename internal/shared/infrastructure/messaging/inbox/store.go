package inbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/trace"

	"maagi/internal/shared/infrastructure/database"
)

// EventTracer is an interface for distributed tracing of inbox operations
// This avoids circular dependencies with the events package
type EventTracer interface {
	IsEnabled() bool
	StartInboxCheckSpan(ctx context.Context, messageID string, handlerName string) (context.Context, trace.Span)
	StartInboxProcessSpan(ctx context.Context, messageID string, handlerName string, eventType string) (context.Context, trace.Span)
	AddInboxAttributes(span trace.Span, alreadyProcessed bool, tenantID string)
	RecordError(span trace.Span, err error, description string)
	SetSpanStatus(span trace.Span, err error)
	End(span trace.Span)
}

// InboxEvent represents a processed event in the inbox.
//
// Rows are scanned explicitly (scanInboxRows); the struct tags document the
// messaging.event_inbox schema and are no longer used by an ORM now that the
// store is pgx-only. TableName() is kept because integration tests still read
// rows back through a GORM clone handle (db.Model(&InboxEvent{})).
type InboxEvent struct {
	ID          string
	TenantID    string
	MessageID   string
	HandlerName string
	EventType   string
	Payload     json.RawMessage
	ProcessedAt time.Time
	CreatedAt   time.Time
}

// TableName specifies the schema-qualified table name. The pgx store scans
// explicitly and does not need it, but integration tests read rows back via a
// GORM clone (db.Model(&InboxEvent{})) which resolves the table through this
// method. Plain string return (no GORM import), so it stays harmlessly in prod.
func (InboxEvent) TableName() string {
	return "messaging.event_inbox"
}

// InboxStore manages processed events for idempotency over a pgx pool.
//
// messaging.event_inbox carries no RLS and the NATS consumer dispatches on a
// bare background connection whose login role has no privileges on the messaging
// schema, so every operation runs via database.RunInSystemTx (SET LOCAL ROLE the
// execution role, NO tenant GUC) — the pgx equivalent of the former
// RunInSystemContext(app.DB, …) path. Production wires it on PilotPgxPool.
type InboxStore struct {
	pool *pgxpool.Pool
}

// NewInboxStorePgx creates a pgx-backed inbox store. In production the pool is
// PilotPgxPool; RunInSystemTx applies SET LOCAL ROLE so the execution role
// (app_user) has the messaging-schema privileges the login role lacks.
func NewInboxStorePgx(pool *pgxpool.Pool) *InboxStore {
	return &InboxStore{pool: pool}
}

const inboxSelectCols = `id, tenant_id, message_id, handler_name, event_type, payload, processed_at, created_at`

const insertInboxSQL = `INSERT INTO messaging.event_inbox
	(tenant_id, message_id, handler_name, event_type, payload, processed_at, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7)`

func scanOneInbox(r interface{ Scan(dest ...any) error }) (*InboxEvent, error) {
	e := &InboxEvent{}
	if err := r.Scan(
		&e.ID, &e.TenantID, &e.MessageID, &e.HandlerName, &e.EventType,
		&e.Payload, &e.ProcessedAt, &e.CreatedAt,
	); err != nil {
		return nil, err
	}
	return e, nil
}

func scanInboxRows(rows pgx.Rows) ([]*InboxEvent, error) {
	defer rows.Close()
	var out []*InboxEvent
	for rows.Next() {
		e, err := scanOneInbox(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// IsProcessed checks if an event has already been processed by a specific handler.
// This is the core idempotency check.
func (s *InboxStore) IsProcessed(ctx context.Context, messageID string, handlerName string) (bool, error) {
	var exists bool
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM messaging.event_inbox WHERE message_id = $1 AND handler_name = $2)`,
			messageID, handlerName,
		).Scan(&exists)
	})
	if err != nil {
		return false, fmt.Errorf("failed to check if event is processed: %w", err)
	}
	return exists, nil
}

// MarkAsProcessed records that an event has been processed by a handler,
// preventing duplicate processing of the same event.
func (s *InboxStore) MarkAsProcessed(ctx context.Context, tenantID, messageID, handlerName, eventType string, payload json.RawMessage) error {
	now := time.Now().UTC()
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		_, e := tx.Exec(ctx, insertInboxSQL, tenantID, messageID, handlerName, eventType, payload, now, now)
		return e
	})
	if err != nil {
		if database.IsUniqueViolation(err, "") {
			return fmt.Errorf("event already processed: messageID=%s, handler=%s", messageID, handlerName)
		}
		return fmt.Errorf("failed to mark event as processed: %w", err)
	}
	return nil
}

// ProcessIdempotent executes a handler only if the event hasn't been processed yet.
// INSERT-FIRST pattern: claim the event by inserting; if the insert wins we own it
// and run the handler; a duplicate-key means another processor owns it (skip). If
// the handler fails we delete our claim so the message can be retried. The claim
// and the compensating delete each run in their own system tx; the handler runs on
// the original ctx so it can open its own tenant RLS context.
func (s *InboxStore) ProcessIdempotent(
	ctx context.Context,
	tenantID, messageID, handlerName, eventType string,
	payload json.RawMessage,
	handler func(ctx context.Context) error,
) error {
	now := time.Now().UTC()

	// Try to insert first to claim ownership.
	claimErr := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		_, e := tx.Exec(ctx, insertInboxSQL, tenantID, messageID, handlerName, eventType, payload, now, now)
		return e
	})
	if claimErr != nil {
		if database.IsUniqueViolation(claimErr, "") {
			// Event already claimed by another processor — skip silently.
			return nil
		}
		return fmt.Errorf("failed to claim event: %w", claimErr)
	}

	// We own the claim; run the handler on the original ctx.
	if err := handler(ctx); err != nil {
		// Handler failed — delete our claim so the message can be retried.
		_ = database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
			_, e := tx.Exec(ctx,
				`DELETE FROM messaging.event_inbox WHERE message_id = $1 AND handler_name = $2`,
				messageID, handlerName)
			return e
		})
		return fmt.Errorf("handler execution failed: %w", err)
	}

	return nil
}

// GetProcessedEvents retrieves processed events for a specific handler.
func (s *InboxStore) GetProcessedEvents(ctx context.Context, handlerName string, limit int) ([]*InboxEvent, error) {
	var events []*InboxEvent
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx,
			`SELECT `+inboxSelectCols+` FROM messaging.event_inbox
			 WHERE handler_name = $1 ORDER BY processed_at DESC LIMIT $2`,
			handlerName, limit)
		if e != nil {
			return e
		}
		events, e = scanInboxRows(rows)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get processed events: %w", err)
	}
	return events, nil
}

// GetProcessedEventsByTenant retrieves processed events for a tenant.
func (s *InboxStore) GetProcessedEventsByTenant(ctx context.Context, tenantID string, limit int) ([]*InboxEvent, error) {
	var events []*InboxEvent
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx,
			`SELECT `+inboxSelectCols+` FROM messaging.event_inbox
			 WHERE tenant_id = $1 ORDER BY processed_at DESC LIMIT $2`,
			tenantID, limit)
		if e != nil {
			return e
		}
		events, e = scanInboxRows(rows)
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get processed events by tenant: %w", err)
	}
	return events, nil
}

// CleanupProcessedEvents removes processed events older than the specified duration.
func (s *InboxStore) CleanupProcessedEvents(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)
	var affected int64
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		ct, e := tx.Exec(ctx, `DELETE FROM messaging.event_inbox WHERE processed_at < $1`, cutoff)
		if e != nil {
			return e
		}
		affected = ct.RowsAffected()
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup processed events: %w", err)
	}
	return affected, nil
}

func (s *InboxStore) countWhere(ctx context.Context, where string, args ...any) (int64, error) {
	var count int64
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := `SELECT COUNT(*) FROM messaging.event_inbox`
		if where != "" {
			q += ` WHERE ` + where
		}
		return tx.QueryRow(ctx, q, args...).Scan(&count)
	})
	return count, err
}

// CountProcessed returns the total number of processed events.
func (s *InboxStore) CountProcessed(ctx context.Context) (int64, error) {
	count, err := s.countWhere(ctx, "")
	if err != nil {
		return 0, fmt.Errorf("failed to count processed events: %w", err)
	}
	return count, nil
}

// CountProcessedByHandler returns the number of events processed by a specific handler.
func (s *InboxStore) CountProcessedByHandler(ctx context.Context, handlerName string) (int64, error) {
	count, err := s.countWhere(ctx, "handler_name = $1", handlerName)
	if err != nil {
		return 0, fmt.Errorf("failed to count processed events by handler: %w", err)
	}
	return count, nil
}

// CountProcessedByEventType returns the number of events processed by event type.
func (s *InboxStore) CountProcessedByEventType(ctx context.Context, eventType string) (int64, error) {
	count, err := s.countWhere(ctx, "event_type = $1", eventType)
	if err != nil {
		return 0, fmt.Errorf("failed to count processed events by type: %w", err)
	}
	return count, nil
}

// CountProcessedSince returns the number of events processed since a given time.
func (s *InboxStore) CountProcessedSince(ctx context.Context, since time.Time) (int64, error) {
	count, err := s.countWhere(ctx, "processed_at >= $1", since)
	if err != nil {
		return 0, fmt.Errorf("failed to count processed events since time: %w", err)
	}
	return count, nil
}

func (s *InboxStore) groupCount(ctx context.Context, col string) (map[string]int64, error) {
	result := make(map[string]int64)
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx,
			`SELECT `+col+`, COUNT(*) FROM messaging.event_inbox GROUP BY `+col+` ORDER BY COUNT(*) DESC`)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var key string
			var n int64
			if e := rows.Scan(&key, &n); e != nil {
				return e
			}
			result[key] = n
		}
		return rows.Err()
	})
	return result, err
}

// GetHandlerStatistics returns statistics grouped by handler name.
func (s *InboxStore) GetHandlerStatistics(ctx context.Context) (map[string]int64, error) {
	result, err := s.groupCount(ctx, "handler_name")
	if err != nil {
		return nil, fmt.Errorf("failed to get handler statistics: %w", err)
	}
	return result, nil
}

// GetEventTypeStatistics returns statistics grouped by event type.
func (s *InboxStore) GetEventTypeStatistics(ctx context.Context) (map[string]int64, error) {
	result, err := s.groupCount(ctx, "event_type")
	if err != nil {
		return nil, fmt.Errorf("failed to get event type statistics: %w", err)
	}
	return result, nil
}

// GetStorageSize returns the approximate storage size of the inbox table in bytes.
func (s *InboxStore) GetStorageSize(ctx context.Context) (int64, error) {
	var sizeBytes int64
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT pg_total_relation_size('messaging.event_inbox')`).Scan(&sizeBytes)
	})
	if err != nil {
		return 0, fmt.Errorf("failed to get storage size: %w", err)
	}
	return sizeBytes, nil
}
