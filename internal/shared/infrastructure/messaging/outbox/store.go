package outbox

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/trace"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// EventTracer is an interface for distributed tracing of outbox operations
// This avoids circular dependencies with the events package
type EventTracer interface {
	IsEnabled() bool
	StartOutboxSaveSpan(ctx context.Context, event domain.DomainEvent) (context.Context, trace.Span)
	AddOutboxAttributes(span trace.Span, eventID string, published bool, attempts int)
	RecordError(span trace.Span, err error, description string)
	SetSpanStatus(span trace.Span, err error)
	End(span trace.Span)
}

// OutboxEvent represents an event stored in the transactional outbox.
//
// Rows are scanned explicitly (see scanOutboxRows in store_pgx.go); the struct
// tags document the messaging.event_outbox schema and are no longer used by an
// ORM now that the store is pgx-only.
type OutboxEvent struct {
	ID                string
	TenantID          string
	AggregateType     string
	AggregateID       string
	EventType         string
	EventVersion      int
	Payload           json.RawMessage
	Metadata          json.RawMessage
	CreatedAt         time.Time
	PublishedAt       *time.Time
	PublishedAttempts int
	LastError         *string

	// DLQ fields — added by migration 20260518000001_add_outbox_status_for_dlq.sql
	Status         string
	DeadLetteredAt *time.Time
	DiscardReason  *string
	DiscardedBy    *uuid.UUID
	DiscardedAt    *time.Time
}

// TableName returns the schema-qualified outbox table name. The pgx store scans
// explicitly and does not need this, but integration tests still read the row
// back through a GORM clone handle (db.Model(&OutboxEvent{})), which resolves the
// table via this method — without it GORM would pluralize to "outbox_events".
// It is a plain string return (no GORM import), so it stays harmlessly in prod.
func (OutboxEvent) TableName() string {
	return "messaging.event_outbox"
}

// DeadLetterFilters specifies filter criteria for ListDeadLetter queries.
type DeadLetterFilters struct {
	EventType *string
	TenantID  *string
	FromTime  *time.Time
	ToTime    *time.Time
	Limit     int
	Offset    int
}

// OutboxStore manages event persistence in the transactional outbox over the
// RLS-bypassing superuser pgx pool (SuperPgxPool). The publisher/DLQ/cleanup
// surface runs on pool via the *Pgx impls in store_pgx.go; SaveEventCtx enlists
// in the ambient pgx tx (database.PgxTxFromContext) when present, falling back to
// a standalone pool write otherwise.
type OutboxStore struct {
	pool *pgxpool.Pool
}

// NewOutboxStorePgx creates a pgx-backed outbox store over the RLS-bypassing
// superuser pool (SuperPgxPool) — the production constructor.
func NewOutboxStorePgx(pool *pgxpool.Pool) *OutboxStore {
	return &OutboxStore{
		pool: pool,
	}
}

// SaveEventCtx saves an event to the outbox, participating in the ambient pgx
// transaction ctx carries (set by TxManager.WithinTenantTx / RunInTenantTx) so
// callers that only have a context emit events atomically with the rest of their
// unit of work. This is the driver-agnostic outbox entry point ctx-only
// application services use. When ctx carries no pgx tx it falls back to a
// standalone write on the pool. Callers that already hold an explicit pgx tx
// handle should use SaveEventOnTx directly.
func (s *OutboxStore) SaveEventCtx(ctx context.Context, event domain.DomainEvent) error {
	if pgxTx := database.PgxTxFromContext(ctx); pgxTx != nil {
		return SaveEventOnTx(ctx, pgxTx, event)
	}
	return s.saveEventStandalonePgx(ctx, event)
}

// GetUnpublishedEvents retrieves events that haven't been published yet
// Ordered by creation time to maintain event ordering
// Excludes events that have exceeded max retries (default: 3)
func (s *OutboxStore) GetUnpublishedEvents(ctx context.Context, limit int) ([]*OutboxEvent, error) {
	return s.GetUnpublishedEventsWithMaxRetries(ctx, limit, 3)
}

// GetUnpublishedEventsWithMaxRetries retrieves unpublished events with configurable max retries.
// Events that have exceeded maxRetries are excluded; FOR UPDATE SKIP LOCKED avoids
// contention when multiple processors run concurrently.
func (s *OutboxStore) GetUnpublishedEventsWithMaxRetries(ctx context.Context, limit int, maxRetries int) ([]*OutboxEvent, error) {
	return s.getUnpublishedEventsWithMaxRetriesPgx(ctx, limit, maxRetries)
}

// MarkAsPublished marks an event as successfully published
func (s *OutboxStore) MarkAsPublished(ctx context.Context, eventID string) error {
	return s.markAsPublishedPgx(ctx, eventID)
}

// MarkManyAsPublished marks multiple events as published in a single statement
func (s *OutboxStore) MarkManyAsPublished(ctx context.Context, eventIDs []string) error {
	return s.markManyAsPublishedPgx(ctx, eventIDs)
}

// ProcessEventsWithLock fetches unpublished events with row locking, processes them via callback,
// and marks them as published — all within a single transaction to prevent race conditions.
// The callback receives each event and should return an error if publishing failed.
func (s *OutboxStore) ProcessEventsWithLock(
	ctx context.Context,
	limit int,
	maxRetries int,
	processFunc func(ctx context.Context, event *OutboxEvent) error,
) (processed int, errors int, err error) {
	return s.processEventsWithLockPgx(ctx, limit, maxRetries, processFunc)
}

// RecordPublishingError records a failed publishing attempt
func (s *OutboxStore) RecordPublishingError(ctx context.Context, eventID string, publishErr error) error {
	return s.recordPublishingErrorPgx(ctx, eventID, publishErr)
}

// GetFailedEvents retrieves events that have failed publishing multiple times
func (s *OutboxStore) GetFailedEvents(ctx context.Context, minAttempts int, limit int) ([]*OutboxEvent, error) {
	return s.getFailedEventsPgx(ctx, minAttempts, limit)
}

// PromoteToDeadLetter moves retry-exhausted pending events to dead_letter status
// (status='dead_letter', dead_lettered_at=NOW()). Returns the count promoted.
func (s *OutboxStore) PromoteToDeadLetter(ctx context.Context, maxRetries int) (int64, error) {
	return s.promoteToDeadLetterPgx(ctx, maxRetries)
}

// ListDeadLetter retrieves dead-letter events matching the given filters.
func (s *OutboxStore) ListDeadLetter(ctx context.Context, filters DeadLetterFilters) ([]*OutboxEvent, error) {
	return s.listDeadLetterPgx(ctx, filters)
}

// CountDeadLetter returns the total number of dead-letter events matching the filters
// (ignoring Limit/Offset). Used to compute pagination metadata.
func (s *OutboxStore) CountDeadLetter(ctx context.Context, filters DeadLetterFilters) (int64, error) {
	return s.countDeadLetterPgx(ctx, filters)
}

// GetDeadLetterEvent retrieves a single dead-letter event by ID. Returns
// domain.NewDomainError("not_found", ...) if it does not exist / is not dead-lettered.
func (s *OutboxStore) GetDeadLetterEvent(ctx context.Context, eventID string) (*OutboxEvent, error) {
	return s.getDeadLetterEventPgx(ctx, eventID)
}

// RequeueFromDeadLetter resets dead-letter events back to pending so the processor
// picks them up again, appending a requeue audit note to last_error. Only rows in
// status='dead_letter' are affected.
func (s *OutboxStore) RequeueFromDeadLetter(ctx context.Context, eventIDs []string, requeuedBy uuid.UUID) error {
	return s.requeueFromDeadLetterPgx(ctx, eventIDs, requeuedBy)
}

// DiscardFromDeadLetter marks dead-letter events as discarded with an operator reason.
// reason must be non-empty; the row is retained until CleanupDeadLetterEvents purges it.
func (s *OutboxStore) DiscardFromDeadLetter(ctx context.Context, eventIDs []string, reason string, discardedBy uuid.UUID) error {
	return s.discardFromDeadLetterPgx(ctx, eventIDs, reason, discardedBy)
}

// CountByStatus returns the count of outbox events with the given status string.
// Used by the Prometheus gauge poller.
func (s *OutboxStore) CountByStatus(ctx context.Context, status string) (int64, error) {
	return s.countByStatusPgx(ctx, status)
}

// CleanupDeadLetterEvents deletes dead-letter events (including discarded) whose
// dead_lettered_at is older than the given retention duration.
func (s *OutboxStore) CleanupDeadLetterEvents(ctx context.Context, retention time.Duration) (int64, error) {
	return s.cleanupDeadLetterEventsPgx(ctx, retention)
}

// CleanupPublishedEvents removes published events older than the specified duration
// to prevent unbounded table growth.
func (s *OutboxStore) CleanupPublishedEvents(ctx context.Context, olderThan time.Duration) (int64, error) {
	return s.cleanupPublishedEventsPgx(ctx, olderThan)
}

// CleanupFailedEvents is kept as a no-op for one release as a migration safety net.
// Retry-exhausted events are now promoted to dead_letter via PromoteToDeadLetter
// instead of being deleted.
//
// Deprecated: replaced by PromoteToDeadLetter + CleanupDeadLetterEvents.
func (s *OutboxStore) CleanupFailedEvents(ctx context.Context, maxRetries int, olderThan time.Duration) (int64, error) {
	return 0, nil
}

// DeleteFailedEventsByIDs deletes specific failed events by their IDs
// Useful for manual cleanup or administrative operations
func (s *OutboxStore) DeleteFailedEventsByIDs(ctx context.Context, eventIDs []string) (int64, error) {
	return s.deleteFailedEventsByIDsPgx(ctx, eventIDs)
}

// CountUnpublished returns the number of unpublished events
func (s *OutboxStore) CountUnpublished(ctx context.Context) (int64, error) {
	return s.countUnpublishedPgx(ctx)
}

// CountFailed returns the number of failed publishing attempts
func (s *OutboxStore) CountFailed(ctx context.Context, minAttempts int) (int64, error) {
	return s.countFailedPgx(ctx, minAttempts)
}
