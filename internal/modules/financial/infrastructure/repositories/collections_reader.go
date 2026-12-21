package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	financialServices "maagi/internal/modules/financial/application/services"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// collections_reader.go — F2a of the Finance remap: a READ-ONLY view over
// financial.payments (incoming money) for the Collections workspace. No
// writes, no new DB enum, no clearance gate (that is a later increment — see
// the task note on CollectionsHandler). Backed by the sqlc queries in
// collections.sql (ListCollectionsPayments / CountCollectionsPayments /
// GetCollectionsKPIs), following the same RunInTenantTx + RLS pattern as every
// other financial sqlc reader (payment_sqlc_reader.go, agency_period_summary_reader.go).
//
// CollectionsReader is the collectionsReader port's implementation
// (financial/application/services/collections_service.go) — the port + its
// DTOs (CollectionsFilter/CollectionsRow/CollectionsKPITotals) live in
// services, not here, mirroring the PaymentBatchRepository/
// paymentBatchRepository precedent (payment_batch_service.go /
// payment_batch_repository.go) so the dependency runs repositories ->
// services, never the reverse.
//
// clearance_state is a derived STRING label, never persisted and never a DB
// enum — see the header comment in collections.sql for the exact priority-
// ordered derivation (flagged > in_transit > received > allocated > matched >
// raw-status-passthrough) and why "received"/"flagged" and "matched"/
// "compensated" are deliberately collapsed in this increment.
type CollectionsReader struct {
	pilotPool *pgxpool.Pool
}

// NewCollectionsReader builds a reader over the RLS-fenced pilot pool.
func NewCollectionsReader(pool *pgxpool.Pool) *CollectionsReader {
	return &CollectionsReader{pilotPool: pool}
}

// ListCollections returns a page of incoming-payment rows for tenantID plus
// the total matching count (for pagination), applying filter.
func (r *CollectionsReader) ListCollections(ctx context.Context, tenantID sharedDomain.ID, filter financialServices.CollectionsFilter) ([]financialServices.CollectionsRow, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	tid := idToPgUUID(tenantID)

	dateFromArg := pgTimestamptzFromPtr(filter.DateFrom)
	dateToArg := pgTimestamptzFromPtr(filter.DateTo)
	channelArg := nullablePgText(filter.Channel)
	searchArg := nullablePgText(filter.Search)
	tabArg := nullablePgText(filter.Tab)

	var (
		rows  []financialServices.CollectionsRow
		total int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			var err error
			total, err = q.CountCollectionsPayments(ctx, financialdb.CountCollectionsPaymentsParams{
				TenantID: tid,
				DateFrom: dateFromArg, DateTo: dateToArg,
				Channel: channelArg, Search: searchArg, Tab: tabArg,
			})
			if err != nil {
				return fmt.Errorf("count collections payments: %w", err)
			}

			dbRows, err := q.ListCollectionsPayments(ctx, financialdb.ListCollectionsPaymentsParams{
				TenantID: tid,
				DateFrom: dateFromArg, DateTo: dateToArg,
				Channel: channelArg, Search: searchArg, Tab: tabArg,
				Lim: filter.Limit, Off: filter.Offset,
			})
			if err != nil {
				return fmt.Errorf("list collections payments: %w", err)
			}

			rows = make([]financialServices.CollectionsRow, 0, len(dbRows))
			for _, row := range dbRows {
				rows = append(rows, financialServices.CollectionsRow{
					ID:                pgUUIDToID(row.ID),
					Date:              row.PaymentDate.Time,
					PayerName:         row.PayerName,
					PayerSalutation:   row.PayerSalutation,
					PropertyUnit:      composePropertyUnit(row.PropertyTitle, row.UnitNumber),
					Channel:           row.Channel,
					Reference:         row.Reference,
					Amount:            row.Amount,
					Currency:          row.Currency,
					AllocatedAmount:   row.AllocatedAmount,
					UnallocatedAmount: row.UnallocatedAmount,
					ClearanceState:    row.ClearanceState,
				})
			}
			return nil
		})
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// composePropertyUnit builds the best-effort "Property — Unit" display label.
// Either half can be empty (unresolved property/lease/unit chain); an empty
// property with a non-empty unit is defensively skipped (an orphaned unit
// number is not useful on its own) — in practice this never happens since
// unit resolution is itself gated by the same lease->property join.
func composePropertyUnit(property, unit string) string {
	if property == "" {
		return ""
	}
	if unit == "" {
		return property
	}
	return property + " — " + unit
}

// GetKPIs computes the Collections workspace header KPIs for tenantID.
// periodFrom/periodTo bound ONLY the received_this_month/reconciled buckets
// (both inclusive); in_transit/to_be_matched/ready_to_pay are current-queue
// snapshots, unbounded by the period — see collections.sql for why.
func (r *CollectionsReader) GetKPIs(ctx context.Context, tenantID sharedDomain.ID, periodFrom, periodTo time.Time) (financialServices.CollectionsKPITotals, error) {
	userRole := database.UserRoleFromContext(ctx)

	var totals financialServices.CollectionsKPITotals
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetCollectionsKPIs(ctx, financialdb.GetCollectionsKPIsParams{
				TenantID:   idToPgUUID(tenantID),
				PeriodFrom: pgTimestamptzFromTime(periodFrom),
				PeriodTo:   pgTimestamptzFromTime(periodTo),
			})
			if err != nil {
				return fmt.Errorf("get collections kpis: %w", err)
			}
			totals = financialServices.CollectionsKPITotals{
				ReceivedThisMonthAmount: row.ReceivedAmount,
				ReceivedThisMonthCount:  row.ReceivedCount,
				InTransitAmount:         row.InTransitAmount,
				InTransitCount:          row.InTransitCount,
				ToBeMatchedAmount:       row.ToBeMatchedAmount,
				ToBeMatchedCount:        row.ToBeMatchedCount,
				ReconciledAmount:        row.ReconciledAmount,
				ReconciledCount:         row.ReconciledCount,
				ReadyToPayAmount:        row.ReadyToPayAmount,
				ReadyToPayCount:         row.ReadyToPayCount,
				Currency:                row.Currency,
			}
			return nil
		})
	if err != nil {
		return financialServices.CollectionsKPITotals{}, err
	}
	return totals, nil
}
