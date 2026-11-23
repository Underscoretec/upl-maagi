package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/rental/domain"
	rentalsqlc "maagi/internal/modules/rental/infrastructure/sqlc"
	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// LeasePartyEventRepositoryImpl implements LeasePartyHistoryEventRepository on
// sqlc/pgx over the pilot pool. rental.lease_party_events is FORCE row-level
// security, so reads/writes run inside runInTenantTx (enlist-or-open: it joins a
// caller's tx when present, else opens a fresh tenant-scoped one).
type LeasePartyEventRepositoryImpl struct {
	pool *pgxpool.Pool
}

// NewLeasePartyEventRepository creates a new sqlc-backed lease party event repository.
func NewLeasePartyEventRepository(pool *pgxpool.Pool) domain.LeasePartyHistoryEventRepository {
	return &LeasePartyEventRepositoryImpl{pool: pool}
}

func partyEventToDomain(m rentaldb.RentalLeasePartyEvent) (*domain.LeasePartyHistoryEvent, error) {
	e := &domain.LeasePartyHistoryEvent{
		ID:            pgUUIDToID(m.ID),
		TenantID:      pgUUIDToID(m.TenantID),
		LeaseID:       pgUUIDToID(m.LeaseID),
		LeasePartyID:  pgUUIDToIDPtr(m.LeasePartyID),
		RenterID:      pgUUIDToID(m.RenterID),
		EventType:     domain.PartyEventType(m.EventType),
		PreviousRole:  pgTextToPtr(m.PreviousRole),
		NewRole:       pgTextToPtr(m.NewRole),
		PreviousShare: pgInt4ToPtr(m.PreviousShare),
		NewShare:      pgInt4ToPtr(m.NewShare),
		Reason:        pgTextVal(m.Reason),
		PerformedBy:   pgUUIDToID(m.PerformedBy),
		PerformedAt:   timeFromTz(m.PerformedAt),
	}
	if err := unmarshalJSON(m.Metadata, &e.Metadata); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	return e, nil
}

func (r *LeasePartyEventRepositoryImpl) Create(ctx context.Context, event *domain.LeasePartyHistoryEvent) error {
	metadata, err := marshalJSON(event.Metadata)
	if err != nil {
		return fmt.Errorf("metadata: %w", err)
	}
	return runInTenantTx(ctx, r.pool, event.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		if err := rentalsqlc.NewQuerier(tx).CreateLeasePartyEvent(ctx, rentaldb.CreateLeasePartyEventParams{
			ID:            idToPgUUID(event.ID),
			TenantID:      idToPgUUID(event.TenantID),
			LeaseID:       idToPgUUID(event.LeaseID),
			LeasePartyID:  idPtrToPgUUID(event.LeasePartyID),
			RenterID:      idToPgUUID(event.RenterID),
			EventType:     string(event.EventType),
			PreviousRole:  pgTextPtr(event.PreviousRole),
			NewRole:       pgTextPtr(event.NewRole),
			PreviousShare: pgInt4Ptr(event.PreviousShare),
			NewShare:      pgInt4Ptr(event.NewShare),
			Reason:        pgText(event.Reason),
			PerformedBy:   idToPgUUID(event.PerformedBy),
			PerformedAt:   pgTimestamptz(event.PerformedAt),
			Metadata:      metadata,
		}); err != nil {
			return fmt.Errorf("failed to create lease party event: %w", err)
		}
		return nil
	})
}

func (r *LeasePartyEventRepositoryImpl) FindByLeaseID(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*domain.LeasePartyHistoryEvent, error) {
	var out []*domain.LeasePartyHistoryEvent
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := rentalsqlc.NewQuerier(tx).ListLeasePartyEventsByLease(ctx, rentaldb.ListLeasePartyEventsByLeaseParams{
			LeaseID:  idToPgUUID(leaseID),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return fmt.Errorf("failed to find party events by lease: %w", e)
		}
		for _, row := range rows {
			ev, e := partyEventToDomain(row)
			if e != nil {
				return e
			}
			out = append(out, ev)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *LeasePartyEventRepositoryImpl) FindByRenterID(ctx context.Context, renterID, tenantID sharedDomain.ID) ([]*domain.LeasePartyHistoryEvent, error) {
	var out []*domain.LeasePartyHistoryEvent
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := rentalsqlc.NewQuerier(tx).ListLeasePartyEventsByRenter(ctx, rentaldb.ListLeasePartyEventsByRenterParams{
			RenterID: idToPgUUID(renterID),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return fmt.Errorf("failed to find party events by renter: %w", e)
		}
		for _, row := range rows {
			ev, e := partyEventToDomain(row)
			if e != nil {
				return e
			}
			out = append(out, ev)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
