package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/application/services"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// DisbursementBatchRepository stores Payment Center batches with a funding plan
// (disbursement_batches.sql) on the RLS-fenced pilot pool. It implements
// services.DisbursementBatchStore.
//
// Rows reuse financial.payment_batch_rows.state: a prepared row is stored as
// 'succeeded', a row that could not be prepared as 'failed'.
type DisbursementBatchRepository struct {
	pilotPool *pgxpool.Pool
}

// NewDisbursementBatchRepository builds the repository.
func NewDisbursementBatchRepository(pilotPool *pgxpool.Pool) *DisbursementBatchRepository {
	return &DisbursementBatchRepository{pilotPool: pilotPool}
}

var _ services.DisbursementBatchStore = (*DisbursementBatchRepository)(nil)

// run joins the caller's transaction when there is one (so the agency funds lock and check sit in
// the advance approval's transaction), otherwise opens its own.
func (r *DisbursementBatchRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q financialdb.Querier) error) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return fn(financialsqlc.NewQuerier(tx))
		})
}

// CountBatchesSince counts the tenant's batches created since the given time (for references).
func (r *DisbursementBatchRepository) CountBatchesSince(ctx context.Context, tenantID sharedDomain.ID, since time.Time) (int, error) {
	var n int32
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		var qerr error
		n, qerr = q.CountDisbursementBatchesSince(ctx, financialdb.CountDisbursementBatchesSinceParams{
			TenantID: idToPgUUID(tenantID), Since: pgTimestamptzFromTime(since),
		})
		return qerr
	})
	if err != nil {
		return 0, fmt.Errorf("count disbursement batches: %w", err)
	}
	return int(n), nil
}

// CreateBatch writes the batch and its rows in one transaction.
func (r *DisbursementBatchRepository) CreateBatch(ctx context.Context, draft services.DisbursementBatchDraft) error {
	return r.run(ctx, draft.TenantID, func(q financialdb.Querier) error {
		if err := q.InsertDisbursementBatch(ctx, financialdb.InsertDisbursementBatchParams{
			ID: idToPgUUID(draft.ID), TenantID: idToPgUUID(draft.TenantID), Reference: draft.Reference,
			Notes: draft.Notes, TotalRows: int32(len(draft.Rows)), CreatedBy: idToPgUUID(draft.CreatedBy),
		}); err != nil {
			return fmt.Errorf("insert disbursement batch: %w", err)
		}
		for _, row := range draft.Rows {
			if err := q.InsertDisbursementBatchRow(ctx, financialdb.InsertDisbursementBatchRowParams{
				ID: idToPgUUID(row.ID), BatchID: idToPgUUID(draft.ID), TenantID: idToPgUUID(draft.TenantID),
				OwnerID: idToPgUUID(row.OwnerID), OwnerName: row.OwnerName,
				Amount:          pgtype.Int8{Int64: row.Amount, Valid: true},
				Currency:        pgtype.Text{String: row.Currency, Valid: true},
				FromFundsAmount: row.FromFunds, AdvanceAmount: row.Advance, Method: row.Method,
			}); err != nil {
				return fmt.Errorf("insert disbursement batch row: %w", err)
			}
		}
		return nil
	})
}

// SettleRow records what a row created, or why it could not be prepared.
func (r *DisbursementBatchRepository) SettleRow(ctx context.Context, tenantID, rowID sharedDomain.ID, state string, disbursementID, advanceID *sharedDomain.ID, errorCode string) error {
	stored := "succeeded"
	if state == services.DisbursementBatchRowFailed {
		stored = "failed"
	}
	return r.run(ctx, tenantID, func(q financialdb.Querier) error {
		return q.SettleDisbursementBatchRow(ctx, financialdb.SettleDisbursementBatchRowParams{
			State: stored, DisbursementID: batchOptionalUUID(disbursementID), AdvanceID: batchOptionalUUID(advanceID),
			ErrorCode: pgtype.Text{String: errorCode, Valid: errorCode != ""},
			TenantID:  idToPgUUID(tenantID), ID: idToPgUUID(rowID),
		})
	})
}

// SettleBatch records how many rows were prepared.
func (r *DisbursementBatchRepository) SettleBatch(ctx context.Context, tenantID, batchID sharedDomain.ID, succeeded, failed int) error {
	return r.run(ctx, tenantID, func(q financialdb.Querier) error {
		return q.SettleDisbursementBatch(ctx, financialdb.SettleDisbursementBatchParams{
			SucceededRows: int32(succeeded), FailedRows: int32(failed),
			TenantID: idToPgUUID(tenantID), ID: idToPgUUID(batchID),
		})
	})
}

// ListBatches returns batches newest first (or the one asked for) with their row figures.
func (r *DisbursementBatchRepository) ListBatches(ctx context.Context, tenantID sharedDomain.ID, batchID *sharedDomain.ID, limit int) ([]services.DisbursementBatchRaw, error) {
	var out []services.DisbursementBatchRaw
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListDisbursementBatches(ctx, financialdb.ListDisbursementBatchesParams{
			TenantID: idToPgUUID(tenantID), BatchID: batchOptionalUUID(batchID), RowLimit: int32(limit),
		})
		if err != nil {
			return err
		}
		out = make([]services.DisbursementBatchRaw, 0, len(rows))
		for _, row := range rows {
			out = append(out, services.DisbursementBatchRaw{
				ID: fundsUUIDString(row.ID), Reference: row.Reference, Notes: row.Notes,
				CreatedAt: row.CreatedAt.Time.UTC(), CreatedByName: row.CreatedByName, Currency: row.Currency,
				FromFundsTotal: row.FromFundsTotal, AdvanceTotal: row.AdvanceTotal,
				RowsTotal: int(row.RowsTotal), RowsFailed: int(row.RowsFailed),
				RowsAwaitingApproval: int(row.RowsAwaitingApproval), RowsAdvanceRejected: int(row.RowsAdvanceRejected),
				RowsPaid: int(row.RowsPaid), RowsSending: int(row.RowsSending), RowsStopped: int(row.RowsStopped),
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list disbursement batches: %w", err)
	}
	return out, nil
}

// ListRows returns a batch's rows with where each disbursement and advance stands.
func (r *DisbursementBatchRepository) ListRows(ctx context.Context, tenantID, batchID sharedDomain.ID) ([]services.DisbursementBatchRow, error) {
	var out []services.DisbursementBatchRow
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListDisbursementBatchRows(ctx, financialdb.ListDisbursementBatchRowsParams{
			TenantID: idToPgUUID(tenantID), BatchID: idToPgUUID(batchID),
		})
		if err != nil {
			return err
		}
		out = make([]services.DisbursementBatchRow, 0, len(rows))
		for _, row := range rows {
			state := services.DisbursementBatchRowPrepared
			if row.State == "failed" {
				state = services.DisbursementBatchRowFailed
			}
			out = append(out, services.DisbursementBatchRow{
				ID: fundsUUIDString(row.ID), OwnerID: fundsUUIDString(row.OwnerID), OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation,
				Currency: row.Currency, Amount: row.Amount, FromFunds: row.FromFundsAmount, Advance: row.AdvanceAmount,
				Method: row.Method, State: state, ErrorCode: row.ErrorCode,
				DisbursementID: batchUUIDPtr(row.DisbursementID), DisbursementStatus: row.DisbursementStatus,
				AdvanceID: batchUUIDPtr(row.AdvanceID), AdvanceStatus: row.AdvanceStatus,
				DestinationLabel: row.DestinationLabel,
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list disbursement batch rows: %w", err)
	}
	return out, nil
}

// AgencyAdvanceFunds returns the figures behind the agency funds available for advances.
func (r *DisbursementBatchRepository) AgencyAdvanceFunds(ctx context.Context, tenantID sharedDomain.ID) (services.AgencyAdvanceFundsRaw, error) {
	var out services.AgencyAdvanceFundsRaw
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		row, err := q.GetAgencyAdvanceFunds(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		out = services.AgencyAdvanceFundsRaw{
			Commission: row.Commission, Outstanding: row.Outstanding,
			ApprovedUnpaid: row.ApprovedUnpaid, AwaitingApproval: row.AwaitingApproval,
		}
		return nil
	})
	if err != nil {
		return out, fmt.Errorf("agency advance funds: %w", err)
	}
	return out, nil
}

// LockAgencyFunds serialises decisions that commit agency funds (advance approvals) for the tenant
// until the caller's transaction ends. Call it inside that transaction.
func (r *DisbursementBatchRepository) LockAgencyFunds(ctx context.Context, tenantID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "agency_funds:"+tenantID.String()); err != nil {
				return fmt.Errorf("lock agency funds: %w", err)
			}
			return nil
		})
}

// IsBatchAdvance reports whether the advance was requested by a batch row.
func (r *DisbursementBatchRepository) IsBatchAdvance(ctx context.Context, tenantID, advanceID sharedDomain.ID) (bool, error) {
	var n int32
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		var qerr error
		n, qerr = q.CountBatchRowsForAdvance(ctx, financialdb.CountBatchRowsForAdvanceParams{
			TenantID: idToPgUUID(tenantID), AdvanceID: idToPgUUID(advanceID),
		})
		return qerr
	})
	if err != nil {
		return false, fmt.Errorf("batch advance lookup: %w", err)
	}
	return n > 0, nil
}

// HasPendingBatchAdvance reports whether the disbursement belongs to a batch row whose advance is
// not paid yet (it is then sent from the batch).
func (r *DisbursementBatchRepository) HasPendingBatchAdvance(ctx context.Context, tenantID, disbursementID sharedDomain.ID) (bool, error) {
	var n int32
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		var qerr error
		n, qerr = q.CountPendingBatchAdvancesForDisbursement(ctx, financialdb.CountPendingBatchAdvancesForDisbursementParams{
			TenantID: idToPgUUID(tenantID), DisbursementID: idToPgUUID(disbursementID),
		})
		return qerr
	})
	if err != nil {
		return false, fmt.Errorf("batch disbursement lookup: %w", err)
	}
	return n > 0, nil
}

var _ services.DisbursementFundingReader = (*DisbursementBatchRepository)(nil)

// ForDisbursements returns the funding of each listed disbursement, by id.
func (r *DisbursementBatchRepository) ForDisbursements(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string]services.DisbursementFunding, error) {
	out := make(map[string]services.DisbursementFunding, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	pgIDs := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		pgIDs = append(pgIDs, idToPgUUID(id))
	}
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListDisbursementFunding(ctx, financialdb.ListDisbursementFundingParams{TenantID: idToPgUUID(tenantID), Ids: pgIDs})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out[fundsUUIDString(row.ID)] = services.DisbursementFunding{
				Source:  services.DisbursementFundingSource(row.PayeeType),
				Advance: row.AdvanceAmount, AdvanceStatus: row.AdvanceStatus,
				BatchID: batchUUIDPtr(row.BatchID), BatchReference: row.BatchReference,
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("disbursement funding: %w", err)
	}
	return out, nil
}

func batchOptionalUUID(id *sharedDomain.ID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return idToPgUUID(*id)
}

func batchUUIDPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := fundsUUIDString(u)
	return &s
}
