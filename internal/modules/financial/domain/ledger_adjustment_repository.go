package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// LedgerAdjustmentFilter provides optional query predicates for listing adjustments.
type LedgerAdjustmentFilter struct {
	Status      *AdjustmentStatus
	Reason      *AdjustmentReason
	CreatedBy   *sharedDomain.ID
	CreatedFrom *time.Time
	CreatedTo   *time.Time
}

// LedgerAdjustmentRepository defines the data access contract for the LedgerAdjustment aggregate.
type LedgerAdjustmentRepository interface {
	// Create persists a new adjustment (always starts in draft).
	Create(ctx context.Context, adj *LedgerAdjustment) error

	// Update saves state changes to an existing adjustment.
	Update(ctx context.Context, adj *LedgerAdjustment) error

	// GetByID retrieves a single adjustment by primary key within the given tenant.
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*LedgerAdjustment, error)

	// List returns a filtered, paginated set of adjustments together with the total count.
	List(ctx context.Context, tenantID sharedDomain.ID, filter LedgerAdjustmentFilter, page, limit int) ([]*LedgerAdjustment, int64, error)

	// GetPendingApprovals returns adjustments in pending_approval status, ordered by creation date ascending.
	GetPendingApprovals(ctx context.Context, tenantID sharedDomain.ID, page, limit int) ([]*LedgerAdjustment, int64, error)
}
