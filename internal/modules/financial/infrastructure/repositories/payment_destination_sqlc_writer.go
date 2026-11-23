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

// payment_destination_sqlc_writer.go holds the sqlc/pgx WRITE implementations
// for PaymentDestinationRepository (Phase B — GORM-exit, following the
// disbursement pilot template). PaymentDestination has no BeforeCreate/
// BeforeUpdate GORM hooks and no repo-level event publishing, so each method
// opens its OWN database.RunInTenantTx — Create/Update/SoftDelete are
// standalone mutations at every call site.

// createSQLC inserts a new PaymentDestination over the pilot pool. Mirrors
// PaymentDestinationRepository.Create's plain db.Create(d) — see
// CreatePaymentDestination in queries/payment_destination.sql for the exact
// column parity notes.
func (r *PaymentDestinationRepository) createSQLC(ctx context.Context, d *domain.PaymentDestination) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pilotPool, d.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreatePaymentDestination(ctx, paymentDestinationToCreateParams(d))
		})
	if err != nil {
		return sharedDomain.NewDomainError(
			"payment_destination_create_failed",
			fmt.Sprintf("failed to create payment destination: %s", err.Error()),
		)
	}
	return nil
}

// updateSQLC persists state changes to an existing PaymentDestination over the
// pilot pool. Mirrors PaymentDestinationRepository.Update's column set; see
// UpdatePaymentDestination in queries/payment_destination.sql for why the WHERE
// clause is id+tenant_id only (a faithful reproduction of GORM's
// Model(d).Where(...).Save(d), which never enforced an updated_at lock either —
// see disbursement_sqlc_writer.go for the empirical finding on the pilot).
func (r *PaymentDestinationRepository) updateSQLC(ctx context.Context, d *domain.PaymentDestination) error {
	userRole := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pilotPool, d.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := financialsqlc.NewQuerier(tx).UpdatePaymentDestination(ctx, paymentDestinationToUpdateParams(d))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update payment destination: %w", err)
	}
	if rows == 0 {
		return domain.ErrPaymentDestinationNotFound
	}
	return nil
}

// softDeleteSQLC loads the existing PaymentDestination, applies its in-memory
// SoftDelete() transition, and persists the result over the pilot pool via the
// SAME UpdatePaymentDestination query updateSQLC uses — mirroring the GORM path,
// which persists SoftDelete through the identical
// Model(existing).Where("id = ? AND tenant_id = ?").Save(existing) call Update
// uses (there is no separate GORM write path to reproduce).
func (r *PaymentDestinationRepository) softDeleteSQLC(ctx context.Context, id, tenantID, by sharedDomain.ID) error {
	existing, err := r.getByIDSQLC(ctx, id, tenantID)
	if err != nil {
		return err // already typed (ErrPaymentDestinationNotFound or wrapped)
	}

	existing.SoftDelete(by)

	userRole := database.UserRoleFromContext(ctx)
	var rows int64
	err = database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := financialsqlc.NewQuerier(tx).UpdatePaymentDestination(ctx, paymentDestinationToUpdateParams(existing))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to soft-delete payment destination: %w", err)
	}
	if rows == 0 {
		return domain.ErrPaymentDestinationNotFound
	}
	return nil
}

// paymentDestinationToCreateParams maps a domain.PaymentDestination onto
// CreatePaymentDestination's params, mirroring GORM's column set exactly (all
// 21 columns are always sent; PaymentDestination has no hooks to replicate).
func paymentDestinationToCreateParams(d *domain.PaymentDestination) financialdb.CreatePaymentDestinationParams {
	return financialdb.CreatePaymentDestinationParams{
		ID:        idToPgUUID(d.ID),
		TenantID:  idToPgUUID(d.TenantID),
		CreatedAt: pgTimestamptzFromTime(d.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(d.UpdatedAt),
		CreatedBy: idToPgUUID(d.CreatedBy),
		UpdatedBy: idToPgUUID(d.UpdatedBy),

		PayeeType: string(d.PayeeType),
		PayeeID:   idToPgUUID(d.PayeeID),
		PayeeName: d.PayeeName,

		Kind:    string(d.Kind),
		Details: jsonRawMessageFromBytes(d.Details),

		IsPrimary: d.IsPrimary,
		Label:     d.Label,
		Currency:  d.Currency,

		Active: d.Active,

		Verified:           d.Verified,
		VerifiedAt:         pgTimestamptzFromPtr(d.VerifiedAt),
		VerifiedBy:         optionalPgUUID(d.VerifiedBy),
		VerificationMethod: pgText(d.VerificationMethod),

		DeletedBy: optionalPgUUID(d.DeletedBy),
		DeletedAt: pgTimestamptzFromPtr(d.DeletedAt),
	}
}

// paymentDestinationToUpdateParams maps a domain.PaymentDestination onto
// UpdatePaymentDestination's params — same field set as Create minus the
// immutable id/tenant_id/created_at/created_by (id/tenant_id are used for the
// WHERE, not SET).
func paymentDestinationToUpdateParams(d *domain.PaymentDestination) financialdb.UpdatePaymentDestinationParams {
	return financialdb.UpdatePaymentDestinationParams{
		ID:        idToPgUUID(d.ID),
		TenantID:  idToPgUUID(d.TenantID),
		UpdatedAt: pgTimestamptzFromTime(d.UpdatedAt),
		UpdatedBy: idToPgUUID(d.UpdatedBy),

		PayeeType: string(d.PayeeType),
		PayeeID:   idToPgUUID(d.PayeeID),
		PayeeName: d.PayeeName,

		Kind:    string(d.Kind),
		Details: jsonRawMessageFromBytes(d.Details),

		IsPrimary: d.IsPrimary,
		Label:     d.Label,
		Currency:  d.Currency,

		Active: d.Active,

		Verified:           d.Verified,
		VerifiedAt:         pgTimestamptzFromPtr(d.VerifiedAt),
		VerifiedBy:         optionalPgUUID(d.VerifiedBy),
		VerificationMethod: pgText(d.VerificationMethod),

		DeletedBy: optionalPgUUID(d.DeletedBy),
		DeletedAt: pgTimestamptzFromPtr(d.DeletedAt),
	}
}
