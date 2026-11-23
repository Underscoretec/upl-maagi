package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// OwnerAdvanceFilter carries optional filters for listing owner advances.
type OwnerAdvanceFilter struct {
	Status        *OwnerAdvanceStatus `json:"status,omitempty"`
	OwnerID       *sharedDomain.ID    `json:"owner_id,omitempty"`
	PropertyID    *sharedDomain.ID    `json:"property_id,omitempty"`
	RequestedFrom *time.Time          `json:"requested_from,omitempty"`
	RequestedTo   *time.Time          `json:"requested_to,omitempty"`
}

// AdvanceAgingReport groups outstanding balances into the standard aging buckets.
type AdvanceAgingReport struct {
	Bucket0to30    sharedDomain.Money `json:"bucket_0_30"`
	Bucket31to60   sharedDomain.Money `json:"bucket_31_60"`
	Bucket61to90   sharedDomain.Money `json:"bucket_61_90"`
	Bucket90Plus   sharedDomain.Money `json:"bucket_90_plus"`
	TotalOutstanding sharedDomain.Money `json:"total_outstanding"`
}

// OwnerAdvanceRepository defines the data-access contract for OwnerAdvance aggregates.
type OwnerAdvanceRepository interface {
	// Create persists a new advance record.
	Create(ctx context.Context, advance *OwnerAdvance) error

	// Update saves changes to an existing advance (optimistic: must match tenant).
	Update(ctx context.Context, advance *OwnerAdvance) error

	// GetByID retrieves a single advance by primary key within the given tenant.
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*OwnerAdvance, error)

	// List returns a filtered, paginated list of advances plus the total count.
	List(ctx context.Context, tenantID sharedDomain.ID, filter OwnerAdvanceFilter, page, limit int) ([]*OwnerAdvance, int64, error)

	// GetOpenByOwner returns all advances in a recoupable state (disbursed, partially_recouped)
	// for the given owner, ordered FIFO (oldest RequestedAt first) for recoupment drain.
	GetOpenByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) ([]*OwnerAdvance, error)

	// GetAgingReport computes the aging bucket summary as of asOf.
	GetAgingReport(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*AdvanceAgingReport, error)

	// GetTopOwnersByOutstanding returns the top `limit` owners ranked by outstanding advance balance.
	// Phase 11 — Reporting.
	GetTopOwnersByOutstanding(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]OwnerAdvanceExposureEntry, error)
}

// OwnerAdvanceExposureEntry summarises outstanding exposure for a single owner.
type OwnerAdvanceExposureEntry struct {
	OwnerID     sharedDomain.ID    `json:"owner_id"`
	TotalAmount sharedDomain.Money `json:"total_amount"`
	Count       int64              `json:"count"`
}

// AdvanceRecoupmentEntryRepository defines the data-access contract for recoupment entries.
type AdvanceRecoupmentEntryRepository interface {
	// Create persists a new recoupment entry.
	Create(ctx context.Context, entry *AdvanceRecoupmentEntry) error

	// ListByAdvance returns all recoupment entries for a given advance, ordered by recouped_at.
	ListByAdvance(ctx context.Context, advanceID, tenantID sharedDomain.ID) ([]*AdvanceRecoupmentEntry, error)
}
