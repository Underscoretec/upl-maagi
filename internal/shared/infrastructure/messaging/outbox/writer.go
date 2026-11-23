package outbox

import (
	"context"

	"maagi/internal/shared/domain"
)

// Writer is the narrow write-side port that application services depend on to
// persist domain events into the transactional outbox. Services only ever need
// SaveEventCtx — the ctx-aware write that enlists in the ambient pgx tx (via
// database.PgxTxFromContext) — so that is the whole contract.
//
// Depending on this interface (rather than the concrete *OutboxStore) lets the
// production wiring pass the real store while unit tests pass an in-memory fake
// (see outboxtest.Fake), which is what finally removes the sqlite test
// dependency from the service unit tests.
type Writer interface {
	SaveEventCtx(ctx context.Context, event domain.DomainEvent) error
}

// Compile-time assertion that the production store satisfies the port.
var _ Writer = (*OutboxStore)(nil)
