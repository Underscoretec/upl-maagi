package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/rental/domain"
	rentalsqlc "maagi/internal/modules/rental/infrastructure/sqlc"
	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// RentPaymentEventRepository persists per-transition audit events for rent
// payments on sqlc/pgx over the pilot pool. rental.rent_payment_events is FORCE
// row-level security; reads/writes run inside runInTenantTx (enlist-or-open), so
// Create enlists in the caller's payment tx when present (atomic with the
// rent_payment update).
type RentPaymentEventRepository struct {
	pool *pgxpool.Pool
}

func NewRentPaymentEventRepository(pool *pgxpool.Pool) *RentPaymentEventRepository {
	return &RentPaymentEventRepository{pool: pool}
}

func rentPaymentEventToDomain(m rentaldb.RentalRentPaymentEvent) *domain.RentPaymentEvent {
	return &domain.RentPaymentEvent{
		ID:                 pgUUIDToID(m.ID),
		TenantID:           pgUUIDToID(m.TenantID),
		RentPaymentID:      pgUUIDToID(m.RentPaymentID),
		EventType:          domain.RentPaymentEventType(m.EventType),
		Amount:             int64FromNumeric(m.Amount),
		Currency:           m.Currency,
		PaymentMethod:      m.PaymentMethod,
		TransactionID:      m.TransactionID,
		ChequeBank:         m.ChequeBank,
		ChequeNumber:       m.ChequeNumber,
		ClearanceReference: m.ClearanceReference,
		ReversalReason:     m.ReversalReason,
		Notes:              m.Notes,
		ActorID:            pgUUIDToID(m.ActorID),
		OccurredAt:         timeFromTz(m.OccurredAt),
		ClearedAt:          timePtrFromTz(m.ClearedAt),
		ClearedByEventID:   pgUUIDToIDPtr(m.ClearedByEventID),
	}
}

// Create inserts an event, enlisting in the caller's tx (via ctx) when present so
// it is atomic with the rent_payment update.
func (r *RentPaymentEventRepository) Create(ctx context.Context, event *domain.RentPaymentEvent) error {
	return runInTenantTx(ctx, r.pool, event.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		if err := rentalsqlc.NewQuerier(tx).CreateRentPaymentEvent(ctx, rentaldb.CreateRentPaymentEventParams{
			ID:                 idToPgUUID(event.ID),
			TenantID:           idToPgUUID(event.TenantID),
			RentPaymentID:      idToPgUUID(event.RentPaymentID),
			EventType:          string(event.EventType),
			Amount:             pgNumericFromInt64(event.Amount),
			Currency:           event.Currency,
			PaymentMethod:      event.PaymentMethod,
			TransactionID:      event.TransactionID,
			ChequeBank:         event.ChequeBank,
			ChequeNumber:       event.ChequeNumber,
			ClearanceReference: event.ClearanceReference,
			ReversalReason:     event.ReversalReason,
			Notes:              event.Notes,
			ActorID:            idToPgUUID(event.ActorID),
			OccurredAt:         pgTimestamptzOrNow(event.OccurredAt),
			ClearedAt:          pgTimestamptzPtr(event.ClearedAt),
			ClearedByEventID:   idPtrToPgUUID(event.ClearedByEventID),
		}); err != nil {
			return fmt.Errorf("create rent_payment_event: %w", err)
		}
		return nil
	})
}

func (r *RentPaymentEventRepository) FindByPaymentID(ctx context.Context, paymentID, tenantID sharedDomain.ID) ([]*domain.RentPaymentEvent, error) {
	var out []*domain.RentPaymentEvent
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := rentalsqlc.NewQuerier(tx).ListRentPaymentEventsByPayment(ctx, rentaldb.ListRentPaymentEventsByPaymentParams{
			RentPaymentID: idToPgUUID(paymentID),
			TenantID:      idToPgUUID(tenantID),
		})
		if e != nil {
			return fmt.Errorf("find rent_payment_events: %w", e)
		}
		for i := range rows {
			out = append(out, rentPaymentEventToDomain(rows[i]))
		}
		return nil
	})
	return out, err
}

func (r *RentPaymentEventRepository) FindByID(ctx context.Context, eventID, tenantID sharedDomain.ID) (*domain.RentPaymentEvent, error) {
	var out *domain.RentPaymentEvent
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := rentalsqlc.NewQuerier(tx).GetRentPaymentEventByID(ctx, rentaldb.GetRentPaymentEventByIDParams{
			ID:       idToPgUUID(eventID),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return fmt.Errorf("find rent_payment_event by id: %w", e)
		}
		if len(rows) == 0 {
			return pgx.ErrNoRows
		}
		out = rentPaymentEventToDomain(rows[0])
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *RentPaymentEventRepository) FindUnsettledPendingByPaymentID(ctx context.Context, paymentID, tenantID sharedDomain.ID) ([]*domain.RentPaymentEvent, error) {
	var out []*domain.RentPaymentEvent
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := rentalsqlc.NewQuerier(tx).ListUnsettledPendingByPayment(ctx, rentaldb.ListUnsettledPendingByPaymentParams{
			RentPaymentID: idToPgUUID(paymentID),
			TenantID:      idToPgUUID(tenantID),
		})
		if e != nil {
			return fmt.Errorf("find unsettled pending events: %w", e)
		}
		for i := range rows {
			out = append(out, rentPaymentEventToDomain(rows[i]))
		}
		return nil
	})
	return out, err
}

// MarkCleared links a pending_recorded event to the `cleared` event that consumed
// it. Idempotent: no error when no rows matched (matches the retired GORM path).
func (r *RentPaymentEventRepository) MarkCleared(ctx context.Context, eventID, clearedByEventID, tenantID sharedDomain.ID, clearedAt time.Time) error {
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, e := rentalsqlc.NewQuerier(tx).MarkRentPaymentEventCleared(ctx, rentaldb.MarkRentPaymentEventClearedParams{
			ID:               idToPgUUID(eventID),
			TenantID:         idToPgUUID(tenantID),
			ClearedAt:        pgTimestamptz(clearedAt),
			ClearedByEventID: idToPgUUID(clearedByEventID),
		})
		return e
	})
	if err != nil {
		return fmt.Errorf("mark cleared: %w", err)
	}
	return nil
}
