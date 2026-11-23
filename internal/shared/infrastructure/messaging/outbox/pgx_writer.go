package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/internal/shared/domain"
)

// pgx transactional-outbox writer.
//
// SaveEventOnTx is the pgx counterpart of OutboxStore.SaveEvent: it writes one
// event_outbox row on a caller-supplied pgx.Tx, so a pgx unit-of-work
// (database.RunInTenantTx) can emit its domain event ATOMICALLY with its domain
// writes — the missing piece that let invoice/statement writes move off GORM
// without splitting the transactional-outbox guarantee across two connections.
//
// It deliberately produces a row indistinguishable from a GORM-written one
// (same columns, event_version=1, status='pending', everything else
// DB-defaulted), so the relay/processor — which reads messaging.event_outbox via
// raw SQL and is driver-agnostic — treats both identically. Nothing on the read
// side changes; the 51 existing GORM SaveEvent call sites are untouched.

// outboxEventVersion mirrors OutboxStore.SaveEvent's default event version.
const outboxEventVersion = 1

// insertOutboxOnTxSQL matches OutboxStore.SaveEvent's column set. id, created_at,
// published_attempts, and the DLQ columns are left to their table defaults.
const insertOutboxOnTxSQL = `
INSERT INTO messaging.event_outbox
	(tenant_id, aggregate_type, aggregate_id, event_type, event_version, payload, metadata, status)
VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7::jsonb, 'pending')`

// SaveEventOnTx writes event to messaging.event_outbox on tx. Use it inside a
// database.RunInTenantTx closure so the event commits atomically with the
// transaction's domain rows. The relay picks the row up exactly as it would a
// GORM-written one.
func SaveEventOnTx(ctx context.Context, tx pgx.Tx, event domain.DomainEvent) error {
	payload, metadata, err := marshalOutboxEvent(ctx, event)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, insertOutboxOnTxSQL,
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

// marshalOutboxEvent serializes the payload + metadata exactly as
// OutboxStore.SaveEvent does (payload = the marshalled event; metadata =
// {timestamp, event_id, correlation_id}) so the two writers yield identical
// rows. Factored out so the serialization parity is unit-testable without a DB.
func marshalOutboxEvent(ctx context.Context, event domain.DomainEvent) (payload, metadata string, err error) {
	p, err := json.Marshal(event)
	if err != nil {
		return "", "", fmt.Errorf("failed to marshal event payload: %w", err)
	}
	m, err := json.Marshal(map[string]interface{}{
		"timestamp":      event.GetOccurredAt(),
		"event_id":       event.GetEventID(),
		"correlation_id": ctx.Value("correlation_id"), //nolint:staticcheck // mirrors OutboxStore.SaveEvent's key for row parity
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to marshal metadata: %w", err)
	}
	return string(p), string(m), nil
}
