package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// payment_destination_sqlc_reader.go holds the sqlc/pgx READ implementations for
// PaymentDestinationRepository — kept in its own file alongside
// payment_destination_repository.go (dispatch) and
// payment_destination_sqlc_writer.go (writes), now that GORM has been removed
// entirely (Phase B). Each read runs through the generated querier bound to a
// database.RunInTenantTx (SET LOCAL ROLE + tenant GUC), so RLS enforces the
// same tenant isolation the former GORM path gets from the middleware; the
// not-found sentinels match the former GORM path exactly.

// getByIDSQLC mirrors FindByID over the pilot pool.
func (r *PaymentDestinationRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PaymentDestination, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.PaymentDestination
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetPaymentDestinationByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = paymentDestinationRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPaymentDestinationNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find payment destination: %w", err)
	}
	return result, nil
}

// findActiveByPayeeSQLC mirrors FindActiveByPayee over the pilot pool.
func (r *PaymentDestinationRepository) findActiveByPayeeSQLC(ctx context.Context, payeeType domain.PayeeType, payeeID, tenantID sharedDomain.ID) ([]*domain.PaymentDestination, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result []*domain.PaymentDestination
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListActivePaymentDestinationsByPayee(ctx,
				financialdb.ListActivePaymentDestinationsByPayeeParams{
					PayeeType: string(payeeType),
					PayeeID:   idToPgUUID(payeeID),
				})
			if err != nil {
				return err
			}
			result = make([]*domain.PaymentDestination, 0, len(rows))
			for i := range rows {
				result = append(result, paymentDestinationRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find active payment destinations for payee: %w", err)
	}
	return result, nil
}

// findPrimaryForPayeeSQLC mirrors FindPrimaryForPayee over the pilot pool.
func (r *PaymentDestinationRepository) findPrimaryForPayeeSQLC(ctx context.Context, payeeType domain.PayeeType, payeeID, tenantID sharedDomain.ID) (*domain.PaymentDestination, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.PaymentDestination
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetPrimaryPaymentDestinationForPayee(ctx,
				financialdb.GetPrimaryPaymentDestinationForPayeeParams{
					PayeeType: string(payeeType),
					PayeeID:   idToPgUUID(payeeID),
				})
			if err != nil {
				return err
			}
			result = paymentDestinationRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPaymentDestinationNoPrimary
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find primary payment destination: %w", err)
	}
	return result, nil
}

// paymentDestinationRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns.
func paymentDestinationRowToDomain(row financialdb.FinancialPaymentDestination) *domain.PaymentDestination {
	d := &domain.PaymentDestination{
		PayeeType:          domain.PayeeType(row.PayeeType),
		PayeeID:            pgUUIDToID(row.PayeeID),
		PayeeName:          row.PayeeName,
		Kind:               domain.DestinationKind(row.Kind),
		Details:            []byte(row.Details),
		IsPrimary:          row.IsPrimary,
		Label:              row.Label,
		Currency:           row.Currency,
		Active:             row.Active,
		Verified:           row.Verified,
		VerifiedAt:         pgTimestamptzPtr(row.VerifiedAt),
		VerifiedBy:         pgUUIDToIDPtr(row.VerifiedBy),
		VerificationMethod: row.VerificationMethod.String, // NULL ⇒ "", matching GORM
		DeletedBy:          pgUUIDToIDPtr(row.DeletedBy),
		DeletedAt:          pgTimestamptzPtr(row.DeletedAt),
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

// pgUUIDToIDPtr converts a nullable pgtype.UUID to *sharedDomain.ID (SQL NULL ⇒
// nil), the pointer twin of pgUUIDToID.
func pgUUIDToIDPtr(u pgtype.UUID) *sharedDomain.ID {
	if !u.Valid {
		return nil
	}
	id := sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
	return &id
}
