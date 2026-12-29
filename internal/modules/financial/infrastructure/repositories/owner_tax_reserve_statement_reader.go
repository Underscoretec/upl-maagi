package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_tax_reserve_statement_reader.go — the owner's tax reserve over a period, read from the legs of the tax_reserve
// owner bucket, for the owner statement's Property tax section (property tax redesign P0.4d). The bootstrap puts it
// together with the tax module's payment lines behind the owner module's PropertyTaxReader port.
//
// Set-aside and release are two legs of one transaction: the owner's available-funds leg (owner_bucket NULL, which
// the statement shows as an expense line, "Set aside for property tax") and the reserve leg (owner_bucket tax_reserve).
// The summary reads only the reserve legs, so it needs no pairing and reconciles with those expense lines:
// the period's set-aside is the sum of the set-aside expense lines less the release lines. A payment to the tax
// authority posts a single reserve leg (no available-funds leg), which is why it is not an expense line.

// OwnerTaxReserveSummary is the reserve over a period: opening + SetAside - Paid - Released = Closing.
type OwnerTaxReserveSummary struct {
	Opening   int64
	SetAside  int64
	Paid      int64
	Released  int64
	Closing   int64
	Movements int64
	Currency  string
}

// OwnerTaxReservePayment is one payment out of the reserve: the leg, the allocation that sourced it and the amount.
type OwnerTaxReservePayment struct {
	LegID        sharedDomain.ID
	AllocationID sharedDomain.ID
	OccurredAt   time.Time
	Amount       int64
	Currency     string
}

// OwnerTaxReserveStatementReader reads the reserve summary and the reserve payments of an owner.
type OwnerTaxReserveStatementReader struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerTaxReserveStatementReader builds the reader over the RLS-fenced pgx pool.
func NewOwnerTaxReserveStatementReader(pilotPool *pgxpool.Pool) *OwnerTaxReserveStatementReader {
	return &OwnerTaxReserveStatementReader{pilotPool: pilotPool}
}

func (r *OwnerTaxReserveStatementReader) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q financialdb.Querier) error) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error { return fn(financialsqlc.NewQuerier(tx)) })
}

// Summary returns the owner's tax reserve over [start, end]: what it held before start, what was set aside, paid to
// the authority and released inside, and what it holds at end.
func (r *OwnerTaxReserveStatementReader) Summary(ctx context.Context, tenantID, ownerID sharedDomain.ID, start, end time.Time) (OwnerTaxReserveSummary, error) {
	var out OwnerTaxReserveSummary
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		row, err := q.GetOwnerTaxReserveSummary(ctx, financialdb.GetOwnerTaxReserveSummaryParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID),
			PeriodStart: pgTimestamptzFromTime(start), PeriodEnd: pgTimestamptzFromTime(end),
		})
		if err != nil {
			return err
		}
		out = OwnerTaxReserveSummary{
			Opening: row.Opening, SetAside: row.SetAside, Paid: row.Paid, Released: row.Released, Closing: row.Closing,
			Movements: row.MovementCount, Currency: row.Currency,
		}
		return nil
	})
	return out, err
}

// Payments returns the payments out of the owner's reserve inside [start, end], oldest first.
func (r *OwnerTaxReserveStatementReader) Payments(ctx context.Context, tenantID, ownerID sharedDomain.ID, start, end time.Time) ([]OwnerTaxReservePayment, error) {
	var out []OwnerTaxReservePayment
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListOwnerTaxReservePayments(ctx, financialdb.ListOwnerTaxReservePaymentsParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID),
			PeriodStart: pgTimestamptzFromTime(start), PeriodEnd: pgTimestamptzFromTime(end),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, OwnerTaxReservePayment{
				LegID: pgUUIDToID(row.ID), AllocationID: pgUUIDToID(row.SourceID), OccurredAt: row.OccurredAt.Time,
				Amount: row.Amount, Currency: row.Currency,
			})
		}
		return nil
	})
	return out, err
}
