package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_advance_pgx_writer.go — Bundle 5a-4 (additive): pgx write primitives
// for OwnerAdvanceRepository, alongside the existing GORM writers
// (Create/Update) in owner_advance_repository.go — untouched, still the live
// path; nothing is flipped by this file. Mirrors invoice_pgx_writer.go's
// CreateOnTx/UpdateOnTx shape: the caller supplies a tx (from
// database.RunInTenantTx) so the write commits atomically with whatever else
// runs in the same transaction.
//
// version has a DB DEFAULT 1 and is never populated by the GORM path either
// (AggregateRoot.Version is gorm:"-", in-memory only), so it is left out of
// both mappers below and the table default applies.

// CreateOnTx inserts an owner advance on a pgx transaction. Mirrors
// OwnerAdvanceRepository.Create's GORM db.Create(advance).
func (r *OwnerAdvanceRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, advance *domain.OwnerAdvance) error {
	if err := financialsqlc.NewQuerier(tx).CreateOwnerAdvance(ctx, ownerAdvanceToCreateParams(advance)); err != nil {
		return sharedDomain.NewDomainError("advance_create_failed",
			fmt.Sprintf("failed to create owner advance: %s", err.Error()))
	}
	return nil
}

// UpdateOnTx persists changes to an existing owner advance on a pgx
// transaction, scoped by id AND tenant_id. Mirrors
// OwnerAdvanceRepository.Update's GORM
// `.Where("id = ? AND tenant_id = ?", ...).Save(advance)`, preserving the
// same optimistic-concurrency check: rows == 0 → advance_not_found_or_stale
// (parity with owner_advance_repository.go:48).
func (r *OwnerAdvanceRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, advance *domain.OwnerAdvance) error {
	rows, err := financialsqlc.NewQuerier(tx).UpdateOwnerAdvance(ctx, ownerAdvanceToUpdateParams(advance))
	if err != nil {
		return fmt.Errorf("failed to update owner advance: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("advance_not_found_or_stale",
			"owner advance not found or has been modified by another operation")
	}
	return nil
}

// CreateCtx / UpdateCtx are the ctx-only siblings of CreateOnTx / UpdateOnTx:
// they enlist in the pgx transaction carried by ctx (database.InTenantTx → the
// ambient WithinTenantTx unit-of-work), so the application layer holds no
// pgx.Tx.
func (r *OwnerAdvanceRepository) CreateCtx(ctx context.Context, advance *domain.OwnerAdvance) error {
	return database.InTenantTx(ctx, r.pilotPool, advance.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, advance)
		})
}

func (r *OwnerAdvanceRepository) UpdateCtx(ctx context.Context, advance *domain.OwnerAdvance) error {
	return database.InTenantTx(ctx, r.pilotPool, advance.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, advance)
		})
}

// ownerAdvanceToCreateParams maps a domain.OwnerAdvance onto
// CreateOwnerAdvance's params, mirroring GORM's column set exactly (version
// excluded — see the file comment above).
func ownerAdvanceToCreateParams(a *domain.OwnerAdvance) financialdb.CreateOwnerAdvanceParams {
	return financialdb.CreateOwnerAdvanceParams{
		ID:         idToPgUUID(a.ID),
		TenantID:   idToPgUUID(a.TenantID),
		OwnerID:    idToPgUUID(a.OwnerID),
		PropertyID: optionalPgUUID(a.PropertyID),

		PrincipalAmount:   a.PrincipalAmount,
		FeeAmount:         a.FeeAmount,
		OutstandingAmount: a.OutstandingAmount,
		Currency:          a.Currency,

		Status:          string(a.Status),
		RequestedAt:     pgTimestamptzFromTime(a.RequestedAt),
		ApprovedAt:      pgTimestamptzFromPtr(a.ApprovedAt),
		ApprovedBy:      optionalPgUUID(a.ApprovedBy),
		DisbursedAt:     pgTimestamptzFromPtr(a.DisbursedAt),
		FullyRecoupedAt: pgTimestamptzFromPtr(a.FullyRecoupedAt),

		RecoupmentMode:  string(a.RecoupmentMode),
		RecoupmentRate:  pgInt4FromPtr(a.RecoupmentRate),
		RecoupmentFixed: a.RecoupmentFixed,

		DisbursementTransactionID: optionalPgUUID(a.DisbursementTransactionID),

		Reason:            a.Reason,
		Notes:             pgText(a.Notes),
		AttachmentFileIds: marshalJSONSliceMust(a.AttachmentFileIDs),
		Metadata:          a.Metadata,

		CreatedAt: pgTimestamptzFromTime(a.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),
		CreatedBy: idToPgUUID(a.CreatedBy),
		UpdatedBy: idToPgUUID(a.UpdatedBy),

		Kind:          string(advanceKindOrDefault(a.Kind)),
		FundingSource: string(advanceFundingOrDefault(a.FundingSource)),
		RecoveryStart: pgDateFromPtr(a.RecoveryStart),
		AgreementNote: a.AgreementNote,
	}
}

// ownerAdvanceToUpdateParams maps a domain.OwnerAdvance onto
// UpdateOwnerAdvance's params — the same column set as
// ownerAdvanceToCreateParams, minus the immutable
// id/tenant_id/created_at/created_by (id/tenant_id are used for the WHERE).
func ownerAdvanceToUpdateParams(a *domain.OwnerAdvance) financialdb.UpdateOwnerAdvanceParams {
	return financialdb.UpdateOwnerAdvanceParams{
		ID:         idToPgUUID(a.ID),
		TenantID:   idToPgUUID(a.TenantID),
		OwnerID:    idToPgUUID(a.OwnerID),
		PropertyID: optionalPgUUID(a.PropertyID),

		PrincipalAmount:   a.PrincipalAmount,
		FeeAmount:         a.FeeAmount,
		OutstandingAmount: a.OutstandingAmount,
		Currency:          a.Currency,

		Status:          string(a.Status),
		RequestedAt:     pgTimestamptzFromTime(a.RequestedAt),
		ApprovedAt:      pgTimestamptzFromPtr(a.ApprovedAt),
		ApprovedBy:      optionalPgUUID(a.ApprovedBy),
		DisbursedAt:     pgTimestamptzFromPtr(a.DisbursedAt),
		FullyRecoupedAt: pgTimestamptzFromPtr(a.FullyRecoupedAt),

		RecoupmentMode:  string(a.RecoupmentMode),
		RecoupmentRate:  pgInt4FromPtr(a.RecoupmentRate),
		RecoupmentFixed: a.RecoupmentFixed,

		DisbursementTransactionID: optionalPgUUID(a.DisbursementTransactionID),

		Reason:            a.Reason,
		Notes:             pgText(a.Notes),
		AttachmentFileIds: marshalJSONSliceMust(a.AttachmentFileIDs),
		Metadata:          a.Metadata,

		UpdatedAt: pgTimestamptzFromTime(a.UpdatedAt),
		UpdatedBy: idToPgUUID(a.UpdatedBy),

		Kind:          string(advanceKindOrDefault(a.Kind)),
		FundingSource: string(advanceFundingOrDefault(a.FundingSource)),
		RecoveryStart: pgDateFromPtr(a.RecoveryStart),
		AgreementNote: a.AgreementNote,
	}
}

// advanceKindOrDefault / advanceFundingOrDefault keep the NOT NULL columns
// valid for an advance built without NewOwnerAdvance (older tests).
func advanceKindOrDefault(k domain.AdvanceKind) domain.AdvanceKind {
	if k == "" {
		return domain.AdvanceKindAdvance
	}
	return k
}

func advanceFundingOrDefault(f domain.AdvanceFundingSource) domain.AdvanceFundingSource {
	if f == "" {
		return domain.FundingAgencyFunds
	}
	return f
}
