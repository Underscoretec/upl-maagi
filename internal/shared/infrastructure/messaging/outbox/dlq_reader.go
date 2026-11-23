package outbox

import (
	"context"

	"github.com/google/uuid"
)

// DeadLetterReader is the narrow surface the DLQ HTTP handler depends on.
// It exists so handlers can be unit-tested with a lightweight in-memory mock
// instead of duplicating real-handler logic in a test-only "stub handler".
//
// *OutboxStore satisfies this interface — see the compile-time assertion below.
type DeadLetterReader interface {
	ListDeadLetter(ctx context.Context, filters DeadLetterFilters) ([]*OutboxEvent, error)
	CountDeadLetter(ctx context.Context, filters DeadLetterFilters) (int64, error)
	GetDeadLetterEvent(ctx context.Context, eventID string) (*OutboxEvent, error)
	RequeueFromDeadLetter(ctx context.Context, eventIDs []string, requeuedBy uuid.UUID) error
	DiscardFromDeadLetter(ctx context.Context, eventIDs []string, reason string, discardedBy uuid.UUID) error
	CountUnpublished(ctx context.Context) (int64, error)
	CountByStatus(ctx context.Context, status string) (int64, error)
}

// Compile-time check that the concrete OutboxStore implements the interface.
// If the interface or the store drifts apart this line stops compilation.
var _ DeadLetterReader = (*OutboxStore)(nil)
