package repositories

import (
	"context"
	"errors"
	"fmt"
	"maagi/internal/modules/financial/application/services"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// disbursement_sqlc_reader.go holds the sqlc/pgx READ implementations for
// DisbursementRepository — kept in its own file alongside disbursement_repository.go
// (dispatch) and disbursement_sqlc_writer.go (writes), now that GORM has been
// removed entirely (Phase B). The read runs through the generated querier bound
// to a database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS
// enforces tenant isolation the same way TenantContextMiddleware's GORM tx used
// to. The query carries no tenant_id predicate by design — RLS scopes it — and
// the not-found semantics match the former GORM path exactly
// (ErrDisbursementNotFound).

// findByIDSQLC mirrors FindByID over the pilot pool.
func (r *DisbursementRepository) findByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Disbursement
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetDisbursementByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = disbursementRowToDomain(row)
			return fillPayeeSalutations(ctx, financialsqlc.NewQuerier(tx), tenantID, result)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrDisbursementNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find disbursement: %w", err)
	}
	return result, nil
}

// disbursementRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the former GORM read returned. Version is
// intentionally not mapped — the domain carries it as an in-memory-only field
// (excluded from persistence), so no read ever populates it. Nullable text
// columns (cancellation_reason, failure_reason, source_type) decode NULL ⇒ "",
// matching the former GORM read. PayeeSnapshot/DestinationSnapshot/Metadata
// convert via a plain []byte cast so this file pulls
// in no GORM package at all — Go's assignability rules let an unnamed []byte
// value assign directly into the domain's JSONRaw-typed fields.
func disbursementRowToDomain(row financialdb.FinancialDisbursement) *domain.Disbursement {
	d := &domain.Disbursement{
		PayeeType:           domain.PayeeType(row.PayeeType),
		PayeeID:             pgUUIDToID(row.PayeeID),
		PayeeSnapshot:       []byte(row.PayeeSnapshot),
		Amount:              row.Amount,
		Method:              domain.DisbursementMethod(row.Method),
		DestinationID:       pgUUIDToIDPtr(row.DestinationID),
		DestinationSnapshot: []byte(row.DestinationSnapshot),
		Status:              domain.DisbursementStatus(row.Status),

		SignatureRequestedAt: pgTimestamptzPtr(row.SignatureRequestedAt),
		SignatureRequestedBy: pgUUIDToIDPtr(row.SignatureRequestedBy),

		DepositedAt:       pgTimestamptzPtr(row.DepositedAt),
		DepositedBy:       pgUUIDToIDPtr(row.DepositedBy),
		DepositDocumentID: pgUUIDToIDPtr(row.DepositDocumentID),
		DepositReference:  row.DepositReference,

		ConfirmedAt:            pgTimestamptzPtr(row.ConfirmedAt),
		ConfirmedBy:            pgUUIDToIDPtr(row.ConfirmedBy),
		ConfirmationDocumentID: pgUUIDToIDPtr(row.ConfirmationDocumentID),
		ConfirmationReference:  row.ConfirmationReference,

		ValidatedAt: pgTimestamptzPtr(row.ValidatedAt),
		ValidatedBy: pgUUIDToIDPtr(row.ValidatedBy),

		CancelledAt:        pgTimestamptzPtr(row.CancelledAt),
		CancelledBy:        pgUUIDToIDPtr(row.CancelledBy),
		CancellationReason: row.CancellationReason.String, // NULL ⇒ "", matching GORM

		FailedAt:      pgTimestamptzPtr(row.FailedAt),
		FailedBy:      pgUUIDToIDPtr(row.FailedBy),
		FailureReason: row.FailureReason.String, // NULL ⇒ "", matching GORM

		SourceType:          row.SourceType.String, // NULL ⇒ "", matching GORM
		SourceID:            pgUUIDToIDPtr(row.SourceID),
		LedgerTransactionID: pgUUIDToIDPtr(row.LedgerTransactionID),

		Notes:     row.Notes,
		Reference: row.Reference,
		Metadata:  []byte(row.Metadata),
	}
	d.ID = pgUUIDToID(row.ID)
	d.TenantID = pgUUIDToID(row.TenantID)
	d.CreatedBy = pgUUIDToID(row.CreatedBy)
	d.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		d.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		d.UpdatedAt = row.UpdatedAt.Time
	}
	return d
}

// listSQLC mirrors listGORM over the pilot pool: DisbursementFilters' 8
// optional predicates (WaveID stays reserved/ignored, matching listGORM) via
// sqlc.narg("NULL OR =") — see ListDisbursementsFiltered/
// CountDisbursementsFiltered in disbursement.sql. tenant_id stays an explicit
// fixed param (mirrors the GORM path's `tenant_id = ?`). filters.Page/
// PageSize are already normalized by List.
func (r *DisbursementRepository) listSQLC(
	ctx context.Context,
	filters domain.DisbursementFilters,
	tenantID sharedDomain.ID,
) ([]*domain.Disbursement, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	offset := (filters.Page - 1) * filters.PageSize

	countParams := disbursementCountParams(filters, tenantID)
	listParams := financialdb.ListDisbursementsFilteredParams{
		TenantID: countParams.TenantID, PayeeType: countParams.PayeeType, PayeeID: countParams.PayeeID,
		Status: countParams.Status, Statuses: countParams.Statuses, Method: countParams.Method,
		LeftFrom: countParams.LeftFrom, LeftTo: countParams.LeftTo,
		DateFrom: countParams.DateFrom, DateTo: countParams.DateTo,
		AmountMin: countParams.AmountMin, AmountMax: countParams.AmountMax, Q: countParams.Q,
		Lim: int32(filters.PageSize), Off: int32(offset),
	}

	var (
		items []*domain.Disbursement
		total int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountDisbursementsFiltered(ctx, countParams)
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListDisbursementsFiltered(ctx, listParams)
			if err != nil {
				return err
			}
			items = make([]*domain.Disbursement, 0, len(rows))
			for i := range rows {
				items = append(items, disbursementRowToDomain(rows[i]))
			}
			return fillPayeeSalutations(ctx, q, tenantID, items...)
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list disbursements: %w", err)
	}
	return items, total, nil
}

// disbursementCountParams maps the filters onto the shared WHERE clause of the list, count and
// summary queries.
func disbursementCountParams(filters domain.DisbursementFilters, tenantID sharedDomain.ID) financialdb.CountDisbursementsFilteredParams {
	var payeeType, status, method pgtype.Text
	if filters.PayeeType != nil {
		payeeType = pgText(string(*filters.PayeeType))
	}
	if filters.Status != nil {
		status = pgText(string(*filters.Status))
	}
	if filters.Method != nil {
		method = pgText(string(*filters.Method))
	}
	var statuses []string // nil = any status
	for _, st := range filters.Statuses {
		statuses = append(statuses, string(st))
	}

	return financialdb.CountDisbursementsFilteredParams{
		TenantID:  idToPgUUID(tenantID),
		PayeeType: payeeType,
		PayeeID:   optionalPgUUID(filters.PayeeID),
		Status:    status,
		Statuses:  statuses,
		LeftFrom:  pgTimestamptzFromPtr(filters.LeftFrom),
		LeftTo:    pgTimestamptzFromPtr(filters.LeftTo),
		Method:    method,
		DateFrom:  pgTimestamptzFromPtr(filters.DateFrom),
		DateTo:    pgTimestamptzFromPtr(filters.DateTo),
		AmountMin: optionalPgInt8(filters.AmountMin),
		AmountMax: optionalPgInt8(filters.AmountMax),
		Q:         optionalPgText(filters.Q),
	}
}

// Summarize returns count and total per status and payee type for the filters (pagination ignored).
func (r *DisbursementRepository) Summarize(ctx context.Context, filters domain.DisbursementFilters, tenantID sharedDomain.ID) ([]services.DisbursementSummaryRow, error) {
	params := financialdb.SummarizeDisbursementsFilteredParams(disbursementCountParams(filters, tenantID))
	out := []services.DisbursementSummaryRow{}
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).SummarizeDisbursementsFiltered(ctx, params)
			if err != nil {
				return err
			}
			for _, row := range rows {
				out = append(out, services.DisbursementSummaryRow{
					Status: row.Status, PayeeType: row.PayeeType, Count: row.N, Total: row.Total, Currency: row.Currency,
				})
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("summarize disbursements: %w", err)
	}
	return out, nil
}

// SumPendingOwnerDisbursements returns the total of this owner's
// disbursements that have NOT yet posted a ledger leg (status draft /
// pending_signature — see the SumPendingOwnerDisbursements SQL query comment
// in queries/disbursement.sql). Not part of domain.DisbursementRepository;
// exposed as a plain exported method on the concrete type and consumed via
// the narrow pendingOwnerDisbursementsReader port in
// application/services/disbursement_service.go — the same pattern
// *repositories.LedgerRepository.SumOwnerClearedFunds already uses.
func (r *DisbursementRepository) SumPendingOwnerDisbursements(
	ctx context.Context,
	ownerID, tenantID sharedDomain.ID,
) (sharedDomain.Money, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result sharedDomain.Money
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).SumPendingOwnerDisbursements(ctx, financialdb.SumPendingOwnerDisbursementsParams{
				TenantID: idToPgUUID(tenantID),
				PayeeID:  idToPgUUID(ownerID),
			})
			if err != nil {
				return err
			}
			result = sharedDomain.NewMoneyFromMinorUnits(row.Total, row.Currency)
			return nil
		})
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("sum pending owner disbursements: %w", err)
	}
	return result, nil
}
