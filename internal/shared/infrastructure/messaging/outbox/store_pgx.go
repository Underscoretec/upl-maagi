package outbox

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"maagi/internal/shared/domain"
)

// pgx backend for OutboxStore.
//
// These are the pgx counterparts of the GORM publisher/DLQ/cleanup methods. They
// run on s.pool (the RLS-bypassing superuser pgx pool, SuperPgxPool) and are
// selected when the store was built via NewOutboxStorePgx — retiring the GORM
// SuperDB handle from the production background publisher. The ~90 test callers
// that build the store with a *gorm.DB keep the GORM path untouched (s.pool nil).
//
// Row shape parity: the SELECT column list matches the GORM OutboxEvent struct
// exactly (discarded_by is read as ::text and parsed, avoiding pgtype friction).

const outboxSelectCols = `id, tenant_id, aggregate_type, aggregate_id, event_type, event_version,
	payload, metadata, created_at, published_at, published_attempts, last_error,
	status, dead_lettered_at, discard_reason, discarded_by::text, discarded_at`

// scanOutboxRows scans a result set (column order = outboxSelectCols) into events.
func scanOutboxRows(rows pgx.Rows) ([]*OutboxEvent, error) {
	defer rows.Close()
	var out []*OutboxEvent
	for rows.Next() {
		e, err := scanOneOutbox(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// rowScanner is satisfied by both pgx.Rows and pgx.Row.
type rowScanner interface{ Scan(dest ...any) error }

func scanOneOutbox(r rowScanner) (*OutboxEvent, error) {
	e := &OutboxEvent{}
	var discardedBy *string
	if err := r.Scan(
		&e.ID, &e.TenantID, &e.AggregateType, &e.AggregateID, &e.EventType, &e.EventVersion,
		&e.Payload, &e.Metadata, &e.CreatedAt, &e.PublishedAt, &e.PublishedAttempts, &e.LastError,
		&e.Status, &e.DeadLetteredAt, &e.DiscardReason, &discardedBy, &e.DiscardedAt,
	); err != nil {
		return nil, err
	}
	if discardedBy != nil && *discardedBy != "" {
		if u, err := uuid.Parse(*discardedBy); err == nil {
			e.DiscardedBy = &u
		}
	}
	return e, nil
}

// saveEventStandalonePgx is SaveEvent's pgx fallback when no ambient tx is carried
// (reuses marshalOutboxEvent for row parity with the GORM/SaveEventOnTx writers).
func (s *OutboxStore) saveEventStandalonePgx(ctx context.Context, event domain.DomainEvent) error {
	payload, metadata, err := marshalOutboxEvent(ctx, event)
	if err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, insertOutboxOnTxSQL,
		event.GetTenantID().String(),
		event.GetAggregateType(),
		event.GetAggregateID().String(),
		event.GetEventType(),
		outboxEventVersion,
		payload,
		metadata,
	); err != nil {
		return fmt.Errorf("failed to save event to outbox (pgx): %w", err)
	}
	return nil
}

func (s *OutboxStore) getUnpublishedEventsWithMaxRetriesPgx(ctx context.Context, limit, maxRetries int) ([]*OutboxEvent, error) {
	q := `SELECT ` + outboxSelectCols + `
		FROM messaging.event_outbox
		WHERE published_at IS NULL AND published_attempts < $1 AND status = 'pending'
		ORDER BY created_at ASC
		LIMIT $2
		FOR UPDATE SKIP LOCKED`
	rows, err := s.pool.Query(ctx, q, maxRetries, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get unpublished events: %w", err)
	}
	return scanOutboxRows(rows)
}

func (s *OutboxStore) markAsPublishedPgx(ctx context.Context, eventID string) error {
	ct, err := s.pool.Exec(ctx,
		`UPDATE messaging.event_outbox SET published_at = NOW(), status = 'published' WHERE id = $1::uuid`, eventID)
	if err != nil {
		return fmt.Errorf("failed to mark event as published: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("event %s not found", eventID)
	}
	return nil
}

func (s *OutboxStore) markManyAsPublishedPgx(ctx context.Context, eventIDs []string) error {
	if len(eventIDs) == 0 {
		return nil
	}
	if _, err := s.pool.Exec(ctx,
		`UPDATE messaging.event_outbox SET published_at = NOW(), status = 'published' WHERE id::text = ANY($1)`,
		eventIDs); err != nil {
		return fmt.Errorf("failed to mark events as published: %w", err)
	}
	return nil
}

func (s *OutboxStore) processEventsWithLockPgx(
	ctx context.Context, limit, maxRetries int,
	processFunc func(ctx context.Context, event *OutboxEvent) error,
) (processed int, failed int, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("begin outbox process tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	q := `SELECT ` + outboxSelectCols + `
		FROM messaging.event_outbox
		WHERE published_at IS NULL AND published_attempts < $1 AND status = 'pending'
		ORDER BY created_at ASC
		LIMIT $2
		FOR UPDATE SKIP LOCKED`
	rows, qerr := tx.Query(ctx, q, maxRetries, limit)
	if qerr != nil {
		return 0, 0, fmt.Errorf("failed to get unpublished events: %w", qerr)
	}
	events, serr := scanOutboxRows(rows) // closes rows before we run further tx statements
	if serr != nil {
		return 0, 0, serr
	}
	if len(events) == 0 {
		return 0, 0, tx.Commit(ctx)
	}

	for _, event := range events {
		if processErr := processFunc(ctx, event); processErr != nil {
			failed++
			if _, e := tx.Exec(ctx,
				`UPDATE messaging.event_outbox SET published_attempts = published_attempts + 1, last_error = $2 WHERE id = $1::uuid`,
				event.ID, processErr.Error()); e != nil {
				return processed, failed, fmt.Errorf("record publish error: %w", e)
			}
		} else {
			processed++
			if _, e := tx.Exec(ctx,
				`UPDATE messaging.event_outbox SET published_at = NOW(), status = 'published' WHERE id = $1::uuid`,
				event.ID); e != nil {
				return processed, failed, fmt.Errorf("mark published: %w", e)
			}
		}
	}
	if cerr := tx.Commit(ctx); cerr != nil {
		return processed, failed, cerr
	}
	return processed, failed, nil
}

func (s *OutboxStore) recordPublishingErrorPgx(ctx context.Context, eventID string, publishErr error) error {
	ct, err := s.pool.Exec(ctx,
		`UPDATE messaging.event_outbox SET published_attempts = published_attempts + 1, last_error = $2 WHERE id = $1::uuid`,
		eventID, publishErr.Error())
	if err != nil {
		return fmt.Errorf("failed to record publishing error: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("event %s not found", eventID)
	}
	return nil
}

func (s *OutboxStore) getFailedEventsPgx(ctx context.Context, minAttempts, limit int) ([]*OutboxEvent, error) {
	q := `SELECT ` + outboxSelectCols + `
		FROM messaging.event_outbox
		WHERE published_at IS NULL AND published_attempts >= $1
		ORDER BY created_at ASC
		LIMIT $2`
	rows, err := s.pool.Query(ctx, q, minAttempts, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get failed events: %w", err)
	}
	return scanOutboxRows(rows)
}

func (s *OutboxStore) promoteToDeadLetterPgx(ctx context.Context, maxRetries int) (int64, error) {
	ct, err := s.pool.Exec(ctx,
		`UPDATE messaging.event_outbox SET status = 'dead_letter', dead_lettered_at = NOW()
		 WHERE published_at IS NULL AND published_attempts >= $1 AND status = 'pending'`, maxRetries)
	if err != nil {
		return 0, fmt.Errorf("failed to promote events to dead_letter: %w", err)
	}
	return ct.RowsAffected(), nil
}

// deadLetterWhere builds the shared WHERE for List/Count (status='dead_letter' + filters).
func deadLetterWhere(filters DeadLetterFilters) (string, []any) {
	where := []string{"status = 'dead_letter'"}
	args := []any{}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if filters.EventType != nil {
		add("event_type = $%d", *filters.EventType)
	}
	if filters.TenantID != nil {
		add("tenant_id = $%d::uuid", *filters.TenantID)
	}
	if filters.FromTime != nil {
		add("dead_lettered_at >= $%d", *filters.FromTime)
	}
	if filters.ToTime != nil {
		add("dead_lettered_at <= $%d", *filters.ToTime)
	}
	return strings.Join(where, " AND "), args
}

func (s *OutboxStore) listDeadLetterPgx(ctx context.Context, filters DeadLetterFilters) ([]*OutboxEvent, error) {
	limit := filters.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	whereSQL, args := deadLetterWhere(filters)
	args = append(args, limit, filters.Offset)
	q := fmt.Sprintf(`SELECT %s FROM messaging.event_outbox WHERE %s
		ORDER BY dead_lettered_at DESC LIMIT $%d OFFSET $%d`,
		outboxSelectCols, whereSQL, len(args)-1, len(args))
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list dead-letter events: %w", err)
	}
	return scanOutboxRows(rows)
}

func (s *OutboxStore) countDeadLetterPgx(ctx context.Context, filters DeadLetterFilters) (int64, error) {
	whereSQL, args := deadLetterWhere(filters)
	var n int64
	if err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM messaging.event_outbox WHERE `+whereSQL, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("failed to count dead-letter events: %w", err)
	}
	return n, nil
}

func (s *OutboxStore) getDeadLetterEventPgx(ctx context.Context, eventID string) (*OutboxEvent, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+outboxSelectCols+` FROM messaging.event_outbox WHERE id = $1::uuid`, eventID)
	e, err := scanOneOutbox(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewDomainError("not_found", fmt.Sprintf("outbox event %s not found", eventID))
		}
		return nil, fmt.Errorf("failed to get outbox event: %w", err)
	}
	return e, nil
}

func (s *OutboxStore) requeueFromDeadLetterPgx(ctx context.Context, eventIDs []string, requeuedBy uuid.UUID) error {
	if len(eventIDs) == 0 {
		return nil
	}
	_, err := s.pool.Exec(ctx,
		`UPDATE messaging.event_outbox
		 SET status = 'pending', published_attempts = 0, dead_lettered_at = NULL,
		     last_error = COALESCE(last_error, '') || '[requeued at ' || NOW()::text || ' by user_id=' || $2 || ']'
		 WHERE id::text = ANY($1) AND status = 'dead_letter'`,
		eventIDs, requeuedBy.String())
	if err != nil {
		return fmt.Errorf("failed to requeue dead-letter events: %w", err)
	}
	return nil
}

func (s *OutboxStore) discardFromDeadLetterPgx(ctx context.Context, eventIDs []string, reason string, discardedBy uuid.UUID) error {
	if len(eventIDs) == 0 {
		return nil
	}
	if reason == "" {
		return domain.NewValidationError("reason", "reason is required for discard")
	}
	_, err := s.pool.Exec(ctx,
		`UPDATE messaging.event_outbox
		 SET status = 'discarded', discard_reason = $2, discarded_by = $3::uuid, discarded_at = NOW()
		 WHERE id::text = ANY($1) AND status = 'dead_letter'`,
		eventIDs, reason, discardedBy.String())
	if err != nil {
		return fmt.Errorf("failed to discard dead-letter events: %w", err)
	}
	return nil
}

func (s *OutboxStore) countByStatusPgx(ctx context.Context, status string) (int64, error) {
	var n int64
	if err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM messaging.event_outbox WHERE status = $1`, status).Scan(&n); err != nil {
		return 0, fmt.Errorf("failed to count events by status %q: %w", status, err)
	}
	return n, nil
}

func (s *OutboxStore) cleanupDeadLetterEventsPgx(ctx context.Context, retention time.Duration) (int64, error) {
	cutoff := time.Now().Add(-retention)
	ct, err := s.pool.Exec(ctx,
		`DELETE FROM messaging.event_outbox
		 WHERE status IN ('dead_letter', 'discarded') AND dead_lettered_at < $1`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup dead-letter events: %w", err)
	}
	return ct.RowsAffected(), nil
}

func (s *OutboxStore) cleanupPublishedEventsPgx(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)
	ct, err := s.pool.Exec(ctx,
		`DELETE FROM messaging.event_outbox WHERE published_at IS NOT NULL AND published_at < $1`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup published events: %w", err)
	}
	return ct.RowsAffected(), nil
}

func (s *OutboxStore) deleteFailedEventsByIDsPgx(ctx context.Context, eventIDs []string) (int64, error) {
	if len(eventIDs) == 0 {
		return 0, nil
	}
	ct, err := s.pool.Exec(ctx,
		`DELETE FROM messaging.event_outbox WHERE id::text = ANY($1)`, eventIDs)
	if err != nil {
		return 0, fmt.Errorf("failed to delete events: %w", err)
	}
	return ct.RowsAffected(), nil
}

func (s *OutboxStore) countUnpublishedPgx(ctx context.Context) (int64, error) {
	var n int64
	if err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM messaging.event_outbox WHERE published_at IS NULL`).Scan(&n); err != nil {
		return 0, fmt.Errorf("failed to count unpublished events: %w", err)
	}
	return n, nil
}

func (s *OutboxStore) countFailedPgx(ctx context.Context, minAttempts int) (int64, error) {
	var n int64
	if err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM messaging.event_outbox WHERE published_at IS NULL AND published_attempts >= $1`,
		minAttempts).Scan(&n); err != nil {
		return 0, fmt.Errorf("failed to count failed events: %w", err)
	}
	return n, nil
}

// ReplayDedupWindow is the event stream's duplicate window: JetStream drops a
// message whose id it has seen within it, so a replay must wait it out.
const ReplayDedupWindow = 2 * time.Minute

// ErrReplayTooSoon is returned when an event was published within
// ReplayDedupWindow (the stream would drop the replay as a duplicate).
var ErrReplayTooSoon = errors.New("event was published less than 2 minutes ago")

// FindEvents lists outbox events (any status) for an aggregate and/or event
// type, newest first: what an operator needs to find an event to replay.
func (s *OutboxStore) FindEvents(ctx context.Context, aggregateID, eventType string, limit int) ([]*OutboxEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx,
		`SELECT `+outboxSelectCols+` FROM messaging.event_outbox
		 WHERE ($1 = '' OR aggregate_id::text = $1) AND ($2 = '' OR event_type = $2)
		 ORDER BY created_at DESC LIMIT $3`,
		aggregateID, eventType, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to find outbox events: %w", err)
	}
	return scanOutboxRows(rows)
}

// ReplayPublished publishes an already-published event again, for a consumer
// handler that failed on it: the event goes back to pending and the outbox
// processor republishes it (handlers that already succeeded skip it through
// their inbox). The operator and reason are appended to last_error as an audit
// note. Returns ErrReplayTooSoon within ReplayDedupWindow of the last publish,
// and a not_found domain error when no published event has that id.
func (s *OutboxStore) ReplayPublished(ctx context.Context, eventID string, replayedBy uuid.UUID, reason string) error {
	var publishedAt *time.Time
	err := s.pool.QueryRow(ctx,
		`SELECT published_at FROM messaging.event_outbox WHERE id = $1::uuid AND status = 'published'`,
		eventID).Scan(&publishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.NewDomainError("not_found", fmt.Sprintf("no published outbox event %s", eventID))
	}
	if err != nil {
		return fmt.Errorf("failed to read outbox event: %w", err)
	}
	if publishedAt != nil && time.Since(*publishedAt) < ReplayDedupWindow {
		return ErrReplayTooSoon
	}
	_, err = s.pool.Exec(ctx,
		`UPDATE messaging.event_outbox
		 SET status = 'pending', published_at = NULL, published_attempts = 0,
		     last_error = COALESCE(last_error, '') || '[replayed at ' || NOW()::text || ' by user_id=' || $2 || ': ' || $3 || ']'
		 WHERE id = $1::uuid AND status = 'published'`,
		eventID, replayedBy.String(), reason)
	if err != nil {
		return fmt.Errorf("failed to replay outbox event: %w", err)
	}
	// Wake the outbox listener now (the NOTIFY trigger only fires on insert);
	// without it the replay waits for the fallback poll. Best-effort.
	// Same payload shape as the insert trigger (the listener parses it).
	_, _ = s.pool.Exec(ctx, `SELECT pg_notify('outbox_events', json_build_object(
		'event_id', id, 'event_type', event_type, 'aggregate_type', aggregate_type,
		'tenant_id', tenant_id, 'created_at', created_at)::text)
		FROM messaging.event_outbox WHERE id = $1::uuid`, eventID)
	return nil
}
