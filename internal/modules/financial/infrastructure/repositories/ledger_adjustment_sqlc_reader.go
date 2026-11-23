package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ledger_adjustment_sqlc_reader.go holds the sqlc/pgx READ implementations for
// LedgerAdjustmentRepository — kept separate from the GORM implementation in
// ledger_adjustment_repository.go so the GORM path can be deleted as one file when
// the reads flag is retired (Track C — Phase 1). Each read runs through the
// generated querier bound to a database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces the same tenant isolation the GORM path
// gets from TenantContextMiddleware. The queries carry no tenant_id predicate by
// design — RLS scopes them — and the not-found semantics match the GORM path
// exactly. Only the fixed-shape reads are migrated; List() stays on GORM because
// it builds variable WHERE clauses.

// getByIDSQLC mirrors GetByID over the pilot pool.
func (r *LedgerAdjustmentRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.LedgerAdjustment, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.LedgerAdjustment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetLedgerAdjustmentByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = ledgerAdjustmentRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("ledger_adjustment_not_found", "ledger adjustment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get ledger adjustment: %w", err)
	}
	return result, nil
}

// getPendingApprovalsSQLC mirrors GetPendingApprovals over the pilot pool: the
// pending_approval page (oldest first) plus the total count. RLS scopes tenant.
func (r *LedgerAdjustmentRepository) getPendingApprovalsSQLC(
	ctx context.Context,
	tenantID sharedDomain.ID,
	page, limit int,
) ([]*domain.LedgerAdjustment, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := (page - 1) * limit

	userRole := database.UserRoleFromContext(ctx)

	var (
		adjs  []*domain.LedgerAdjustment
		total int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountPendingLedgerAdjustments(ctx)
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListPendingLedgerAdjustments(ctx, financialdb.ListPendingLedgerAdjustmentsParams{
				Limit:  int32(limit),
				Offset: int32(offset),
			})
			if err != nil {
				return err
			}
			adjs = make([]*domain.LedgerAdjustment, 0, len(rows))
			for i := range rows {
				adjs = append(adjs, ledgerAdjustmentRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get pending approvals: %w", err)
	}
	return adjs, total, nil
}

// ledgerAdjustmentRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns. Version is intentionally not
// mapped onto AggregateRoot.Version — the domain carries it gorm:"-" (in-memory
// only), so the GORM read never populates it either.
func ledgerAdjustmentRowToDomain(row financialdb.FinancialLedgerAdjustment) *domain.LedgerAdjustment {
	adj := &domain.LedgerAdjustment{
		TargetAccountID:       pgUUIDToID(row.TargetAccountID),
		TargetAccountType:     row.TargetAccountType,
		CounterpartyAccountID: pgUUIDToIDPtr(row.CounterpartyAccountID),
		Amount:                row.Amount,
		EntryType:             domain.LedgerEntryType(row.EntryType),
		Description:           row.Description,
		Reason:                domain.AdjustmentReason(row.Reason),
		ReferencedEntryID:     pgUUIDToIDPtr(row.ReferencedEntryID),
		SupportingDocumentIDs: decodeSupportingDocumentIDs(row.SupportingDocumentIds),
		Status:                domain.AdjustmentStatus(row.Status),
		ApprovedBy:            pgUUIDToIDPtr(row.ApprovedBy),
		ApprovedAt:            pgTimestamptzPtr(row.ApprovedAt),
		SecondApproverID:      pgUUIDToIDPtr(row.SecondApproverID),
		SecondApprovedAt:      pgTimestamptzPtr(row.SecondApprovedAt),
		RejectedBy:            pgUUIDToIDPtr(row.RejectedBy),
		RejectedAt:            pgTimestamptzPtr(row.RejectedAt),
		RejectionReason:       row.RejectionReason.String, // NULL ⇒ "", matching the GORM read
		PostedAt:              pgTimestamptzPtr(row.PostedAt),
		PostedTransactionID:   pgUUIDToIDPtr(row.PostedTransactionID),
		ReversedAt:            pgTimestamptzPtr(row.ReversedAt),
		ReversedBy:            pgUUIDToIDPtr(row.ReversedBy),
		ReversesAdjustmentID:  pgUUIDToIDPtr(row.ReversesAdjustmentID),
	}
	// CounterpartyAccountType is a nullable string column; NULL ⇒ nil pointer,
	// matching the GORM read (a *string).
	if row.CounterpartyAccountType.Valid {
		cat := row.CounterpartyAccountType.String
		adj.CounterpartyAccountType = &cat
	}
	adj.ID = pgUUIDToID(row.ID)
	adj.TenantID = pgUUIDToID(row.TenantID)
	// CreatedBy is declared on the aggregate itself (shadowing Entity.CreatedBy),
	// so set the outer field — that is the one GORM populates from created_by.
	adj.CreatedBy = pgUUIDToID(row.CreatedBy)
	adj.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		adj.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		adj.UpdatedAt = row.UpdatedAt.Time
	}
	return adj
}

// listSQLC mirrors listGORM over the pilot pool: LedgerAdjustmentFilter's 5
// optional predicates via sqlc.narg("NULL OR =") — see
// ListLedgerAdjustmentsFiltered/CountLedgerAdjustmentsFiltered in
// ledger_adjustment.sql. tenant_id stays an explicit fixed param (mirrors the
// GORM path's `tenant_id = ?`). page/limit are already normalized by List.
func (r *LedgerAdjustmentRepository) listSQLC(
	ctx context.Context,
	tenantID sharedDomain.ID,
	filter domain.LedgerAdjustmentFilter,
	page, limit int,
) ([]*domain.LedgerAdjustment, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	offset := (page - 1) * limit

	var status, reason pgtype.Text
	if filter.Status != nil {
		status = pgText(string(*filter.Status))
	}
	if filter.Reason != nil {
		reason = pgText(string(*filter.Reason))
	}

	countParams := financialdb.CountLedgerAdjustmentsFilteredParams{
		TenantID:    idToPgUUID(tenantID),
		Status:      status,
		Reason:      reason,
		CreatedBy:   optionalPgUUID(filter.CreatedBy),
		CreatedFrom: pgTimestamptzFromPtr(filter.CreatedFrom),
		CreatedTo:   pgTimestamptzFromPtr(filter.CreatedTo),
	}
	listParams := financialdb.ListLedgerAdjustmentsFilteredParams{
		TenantID: countParams.TenantID, Status: countParams.Status, Reason: countParams.Reason,
		CreatedBy: countParams.CreatedBy, CreatedFrom: countParams.CreatedFrom, CreatedTo: countParams.CreatedTo,
		Lim: int32(limit), Off: int32(offset),
	}

	var (
		adjs  []*domain.LedgerAdjustment
		total int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountLedgerAdjustmentsFiltered(ctx, countParams)
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListLedgerAdjustmentsFiltered(ctx, listParams)
			if err != nil {
				return err
			}
			adjs = make([]*domain.LedgerAdjustment, 0, len(rows))
			for i := range rows {
				adjs = append(adjs, ledgerAdjustmentRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list ledger adjustments: %w", err)
	}
	return adjs, total, nil
}

// decodeSupportingDocumentIDs decodes the supporting_document_ids jsonb array
// (stored by GORM's serializer:json as a JSON array of UUID strings) back into
// the domain slice. A NULL/empty column yields an empty slice, matching the GORM
// path (which initialises the field to []ID{}). Malformed JSON is tolerated as an
// empty slice rather than surfaced — the read must not fail on legacy data.
func decodeSupportingDocumentIDs(raw json.RawMessage) []sharedDomain.ID {
	ids := []sharedDomain.ID{}
	if len(raw) == 0 {
		return ids
	}
	_ = json.Unmarshal(raw, &ids)
	if ids == nil {
		ids = []sharedDomain.ID{}
	}
	return ids
}
