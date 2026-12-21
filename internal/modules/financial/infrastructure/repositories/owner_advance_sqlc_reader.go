package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_advance_sqlc_reader.go holds the sqlc/pgx READ implementations for
// OwnerAdvanceRepository — kept separate from the GORM implementation in
// owner_advance_repository.go so the GORM path can be deleted as one file
// when the reads flag is retired (Batch 0 — Phase 1). Each read runs through
// the generated querier bound to a database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces the same tenant isolation the GORM
// path gets from TenantContextMiddleware. The queries carry no tenant_id
// predicate by design — RLS scopes them, even though the GORM path adds a
// redundant tenant_id filter on top — and the not-found semantics match the
// GORM path exactly.
//
// GetByID is a fixed-shape point read. GetAgingReport and
// GetTopOwnersByOutstanding (the aggregates wave — static SUM/COUNT/GROUP BY,
// fixed predicates) are also migrated. List and GetOpenByOwner (list,
// variable filters/ordering) stay on GORM.

// getByIDSQLC mirrors getByIDGORM over the pilot pool.
func (r *OwnerAdvanceRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAdvance, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.OwnerAdvance
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetOwnerAdvanceByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = ownerAdvanceRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("advance_not_found", "owner advance not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get owner advance: %w", err)
	}
	return result, nil
}

// --- Final deferred-reads phase: List, GetOpenByOwner ----------------------

// optionalPgTimestamptz maps a nil *time.Time filter pointer to an invalid
// (SQL NULL) pgtype.Timestamptz and a set one to its bound value — the
// narg-idiom write-direction twin of optionalPgUUID for timestamptz columns.
func optionalPgTimestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

// listSQLC mirrors listGORM over the pilot pool: DYNAMIC filters (status,
// owner_id, property_id, requested_at range), all optional, built with the
// sqlc.narg("NULL OR") idiom (renter_statement.sql precedent) — ONE static
// query rather than squirrel, since every predicate is a simple equality/range
// comparison with no variable-arity IN-list involved. Tenant-scoped via
// RunInTenantTx; the query carries no tenant_id predicate — RLS scopes it.
func (r *OwnerAdvanceRepository) listSQLC(
	ctx context.Context,
	tenantID sharedDomain.ID,
	filter domain.OwnerAdvanceFilter,
	page, limit int,
) ([]*domain.OwnerAdvance, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	offset := (page - 1) * limit

	status := optionalPgTextFromStringer(filter.Status)
	ownerID := optionalPgUUID(filter.OwnerID)
	propertyID := optionalPgUUID(filter.PropertyID)
	requestedFrom := optionalPgTimestamptz(filter.RequestedFrom)
	requestedTo := optionalPgTimestamptz(filter.RequestedTo)

	var (
		advances []*domain.OwnerAdvance
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountOwnerAdvancesFiltered(ctx, financialdb.CountOwnerAdvancesFilteredParams{
				Status: status, OwnerID: ownerID, PropertyID: propertyID,
				RequestedFrom: requestedFrom, RequestedTo: requestedTo,
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListOwnerAdvancesFiltered(ctx, financialdb.ListOwnerAdvancesFilteredParams{
				Status: status, OwnerID: ownerID, PropertyID: propertyID,
				RequestedFrom: requestedFrom, RequestedTo: requestedTo,
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			advances = make([]*domain.OwnerAdvance, 0, len(rows))
			for i := range rows {
				advances = append(advances, ownerAdvanceRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list owner advances: %w", err)
	}
	return advances, total, nil
}

// getOpenByOwnerSQLC mirrors getOpenByOwnerGORM over the pilot pool: fixed
// predicates (owner_id, status IN (disbursed, partially_recouped)), no
// optional filters, ordered oldest-first for FIFO recoupment draining.
func (r *OwnerAdvanceRepository) getOpenByOwnerSQLC(ctx context.Context, ownerID, tenantID sharedDomain.ID) ([]*domain.OwnerAdvance, error) {
	userRole := database.UserRoleFromContext(ctx)

	var advances []*domain.OwnerAdvance
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListOpenOwnerAdvancesByOwner(ctx, idToPgUUID(ownerID))
			if err != nil {
				return err
			}
			advances = make([]*domain.OwnerAdvance, 0, len(rows))
			for i := range rows {
				advances = append(advances, ownerAdvanceRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get open owner advances: %w", err)
	}
	return advances, nil
}

// getAgingReportSQLC mirrors getAgingReportGORM over the pilot pool: it fetches
// every open advance's outstanding amount and disbursed_at, then buckets them
// by age in Go exactly as the GORM path does (no SQL-side aggregation).
func (r *OwnerAdvanceRepository) getAgingReportSQLC(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*domain.AdvanceAgingReport, error) {
	userRole := database.UserRoleFromContext(ctx)

	var rows []financialdb.ListOwnerAdvancesForAgingReportRow
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			result, err := financialsqlc.NewQuerier(tx).ListOwnerAdvancesForAgingReport(ctx)
			if err != nil {
				return err
			}
			rows = result
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to query advances for aging report: %w", err)
	}

	currency := "XOF"
	report := &domain.AdvanceAgingReport{
		Bucket0to30:      sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Bucket31to60:     sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Bucket61to90:     sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Bucket90Plus:     sharedDomain.NewMoneyFromMinorUnits(0, currency),
		TotalOutstanding: sharedDomain.NewMoneyFromMinorUnits(0, currency),
	}

	for _, rw := range rows {
		outstanding := rw.OutstandingAmount
		if outstanding.Currency != "" {
			currency = outstanding.Currency
		}

		var days int
		if disbursedAt := pgTimestamptzPtr(rw.DisbursedAt); disbursedAt != nil {
			days = int(asOf.Sub(*disbursedAt).Hours() / 24)
		}

		var addErr error
		switch {
		case days <= 30:
			report.Bucket0to30, addErr = report.Bucket0to30.Add(outstanding)
		case days <= 60:
			report.Bucket31to60, addErr = report.Bucket31to60.Add(outstanding)
		case days <= 90:
			report.Bucket61to90, addErr = report.Bucket61to90.Add(outstanding)
		default:
			report.Bucket90Plus, addErr = report.Bucket90Plus.Add(outstanding)
		}
		if addErr == nil {
			report.TotalOutstanding, _ = report.TotalOutstanding.Add(outstanding)
		}
	}
	return report, nil
}

// getTopOwnersByOutstandingSQLC mirrors getTopOwnersByOutstandingGORM over the
// pilot pool: the top `limit` owners ranked by total outstanding advance
// balance.
func (r *OwnerAdvanceRepository) getTopOwnersByOutstandingSQLC(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]domain.OwnerAdvanceExposureEntry, error) {
	userRole := database.UserRoleFromContext(ctx)

	var rows []financialdb.GetTopOwnerAdvancesByOutstandingRow
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			result, err := financialsqlc.NewQuerier(tx).GetTopOwnerAdvancesByOutstanding(ctx, int32(limit))
			if err != nil {
				return err
			}
			rows = result
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("GetTopOwnersByOutstanding: %w", err)
	}

	entries := make([]domain.OwnerAdvanceExposureEntry, len(rows))
	for i, rw := range rows {
		cur := rw.Currency
		if cur == "" {
			cur = "XOF"
		}
		entries[i] = domain.OwnerAdvanceExposureEntry{
			OwnerID:     pgUUIDToID(rw.OwnerID),
			TotalAmount: sharedDomain.NewMoneyFromMinorUnits(rw.Total, cur),
			Count:       rw.Cnt,
		}
	}
	return entries, nil
}

// ownerAdvanceRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns. Version is intentionally
// not mapped — the domain carries it via AggregateRoot with gorm:"-"
// (in-memory only), so the GORM read never populates it either.
func ownerAdvanceRowToDomain(row financialdb.FinancialOwnerAdvance) *domain.OwnerAdvance {
	a := &domain.OwnerAdvance{
		OwnerID:                   pgUUIDToID(row.OwnerID),
		PropertyID:                pgUUIDToIDPtr(row.PropertyID),
		PrincipalAmount:           row.PrincipalAmount,
		FeeAmount:                 row.FeeAmount,
		OutstandingAmount:         row.OutstandingAmount,
		Currency:                  row.Currency,
		Status:                    domain.OwnerAdvanceStatus(row.Status),
		ApprovedBy:                pgUUIDToIDPtr(row.ApprovedBy),
		RecoupmentMode:            domain.RecoupmentMode(row.RecoupmentMode),
		RecoupmentRate:            pgInt4ToIntPtr(row.RecoupmentRate),
		RecoupmentFixed:           row.RecoupmentFixed,
		DisbursementTransactionID: pgUUIDToIDPtr(row.DisbursementTransactionID),
		Reason:                    row.Reason,
		Notes:                     row.Notes.String, // NULL ⇒ "", matching the GORM read
		AttachmentFileIDs:         idSliceFromBytes(row.AttachmentFileIds),
		Metadata:                  row.Metadata,
		Kind:                      domain.AdvanceKind(row.Kind),
		FundingSource:             domain.AdvanceFundingSource(row.FundingSource),
		RecoveryStart:             pgDateToTimePtr(row.RecoveryStart),
		AgreementNote:             row.AgreementNote,
	}
	a.ID = pgUUIDToID(row.ID)
	a.TenantID = pgUUIDToID(row.TenantID)
	a.CreatedBy = pgUUIDToID(row.CreatedBy)
	a.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.RequestedAt.Valid {
		a.RequestedAt = row.RequestedAt.Time
	}
	a.ApprovedAt = pgTimestamptzPtr(row.ApprovedAt)
	a.DisbursedAt = pgTimestamptzPtr(row.DisbursedAt)
	a.FullyRecoupedAt = pgTimestamptzPtr(row.FullyRecoupedAt)
	if row.CreatedAt.Valid {
		a.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		a.UpdatedAt = row.UpdatedAt.Time
	}
	return a
}
