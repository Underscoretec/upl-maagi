package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// commission_pgx_writer.go — Bundle 5a-4 (additive): pgx write primitives for
// CommissionRepository, alongside the existing GORM writers in
// commission_repository.go (Create/Update/Delete/BulkMarkAsPaid — all
// untouched, still the live path; nothing is flipped by this file). Mirrors
// invoice_pgx_writer.go's CreateOnTx/UpdateOnTx shape: the caller supplies a
// tx (from database.RunInTenantTx) so the write commits atomically with
// whatever else runs in the same transaction.
//
// Money-hook replication: domain.Commission.BeforeCreate/BeforeUpdate
// (transaction.go) populate the raw base_amount/base_currency/
// commission_amount/commission_currency columns from the BaseAmount/
// CommissionAmount Money fields before insert/update. GORM hooks do not run
// on the pgx path, so commissionToCreateParams/commissionToUpdateParams
// replicate that logic explicitly — the same pattern
// invoiceItemToCreateParams uses for InvoiceItem.BeforeCreate.
//
// status_history, payment_reference, and version are never populated by the
// GORM path either (domain.Commission carries none of them — see
// commission_sqlc_reader.go's SCHEMA/DOMAIN RECONCILIATION note), so the
// mappers below leave them out of the params and the table defaults apply
// (NULL, NULL, 0), matching GORM's Create/Save exactly.

// CreateOnTx inserts a commission on a pgx transaction.
func (r *CommissionRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, c *domain.Commission) error {
	params, err := commissionToCreateParams(c)
	if err != nil {
		return err
	}
	if err := financialsqlc.NewQuerier(tx).CreateCommission(ctx, params); err != nil {
		return fmt.Errorf("create commission (pgx): %w", err)
	}
	return nil
}

// UpdateOnTx persists changes to an existing commission on a pgx transaction.
// Mirrors CommissionRepository.Update's GORM Save(commission) (every mutable
// column rewritten, same Money-hook as Create). Unlike the GORM path (which
// never checks RowsAffected), this follows the *OnTx convention established by
// ledger_adjustment/owner_advance: rows == 0 surfaces as a domain not-found
// error rather than silently succeeding.
func (r *CommissionRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, c *domain.Commission) error {
	params, err := commissionToUpdateParams(c)
	if err != nil {
		return err
	}
	rows, err := financialsqlc.NewQuerier(tx).UpdateCommission(ctx, params)
	if err != nil {
		return fmt.Errorf("update commission (pgx): %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("commission_not_found_or_stale", "commission not found or has been modified by another operation")
	}
	return nil
}

// CreateCtx is the ctx-only sibling of CreateOnTx: it enlists in the pgx
// transaction carried by ctx (database.InTenantTx → the ambient WithinTenantTx
// unit-of-work), so the application layer need not hold a pgx.Tx.
func (r *CommissionRepository) CreateCtx(ctx context.Context, c *domain.Commission) error {
	return database.InTenantTx(ctx, r.pilotPool, c.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, c)
		})
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx (enlists in the ctx tx).
func (r *CommissionRepository) UpdateCtx(ctx context.Context, c *domain.Commission) error {
	return database.InTenantTx(ctx, r.pilotPool, c.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, c)
		})
}

// DeleteOnTx hard-deletes a commission on a pgx transaction. Mirrors
// CommissionRepository.Delete: GORM's Delete(&domain.Commission{}, "id = ?",
// id) carries no tenant_id predicate — RLS on RunInTenantTx scopes it.
func (r *CommissionRepository) DeleteOnTx(ctx context.Context, tx pgx.Tx, id sharedDomain.ID) error {
	rows, err := financialsqlc.NewQuerier(tx).DeleteCommission(ctx, idToPgUUID(id))
	if err != nil {
		return fmt.Errorf("delete commission (pgx): %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("commission_not_found", "commission not found")
	}
	return nil
}

// BulkMarkAsPaidOnTx transitions approved commissions in commissionIDs to
// paid on a pgx transaction, stamping payment_id/paid_date/updated_at.
// Mirrors CommissionRepository.BulkMarkAsPaid exactly (no tenant_id
// predicate — RLS-scoped only). No-op on an empty id set, matching the GORM
// guard.
func (r *CommissionRepository) BulkMarkAsPaidOnTx(ctx context.Context, tx pgx.Tx, commissionIDs []sharedDomain.ID, paymentID sharedDomain.ID) error {
	if len(commissionIDs) == 0 {
		return nil
	}
	ids := make([]pgtype.UUID, len(commissionIDs))
	for i, id := range commissionIDs {
		ids[i] = idToPgUUID(id)
	}
	now := time.Now().UTC()
	if err := financialsqlc.NewQuerier(tx).BulkMarkCommissionsPaid(ctx, financialdb.BulkMarkCommissionsPaidParams{
		PaymentID: idToPgUUID(paymentID),
		PaidDate:  pgTimestamptzFromTime(now),
		UpdatedAt: pgTimestamptzFromTime(now),
		Ids:       ids,
	}); err != nil {
		return fmt.Errorf("bulk mark commissions as paid (pgx): %w", err)
	}
	return nil
}

// commissionToCreateParams maps a domain.Commission onto CreateCommission's
// params, replicating Commission.BeforeCreate's Money-hook explicitly (GORM
// hooks do not run on this path).
func commissionToCreateParams(c *domain.Commission) (financialdb.CreateCommissionParams, error) {
	commissionRate, err := pgNumericFromFloat(c.CommissionRate)
	if err != nil {
		return financialdb.CreateCommissionParams{}, fmt.Errorf("commission commission_rate: %w", err)
	}
	return financialdb.CreateCommissionParams{
		ID:        idToPgUUID(c.ID),
		CreatedAt: pgTimestamptzFromTime(c.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(c.UpdatedAt),
		CreatedBy: idToPgUUID(c.CreatedBy),
		UpdatedBy: idToPgUUID(c.UpdatedBy),
		TenantID:  idToPgUUID(c.TenantID),

		CommissionNumber: c.CommissionNumber,
		AgentID:          idToPgUUID(c.AgentID),
		AgentName:        c.AgentName,
		TransactionID:    idToPgUUID(c.TransactionID),

		// Money-hook (Commission.BeforeCreate): derive the raw bigint+currency
		// columns from the Money fields.
		BaseAmount:         c.BaseAmount.Amount,
		BaseCurrency:       c.BaseAmount.Currency,
		CommissionRate:     commissionRate,
		CommissionAmount:   c.CommissionAmount.Amount,
		CommissionCurrency: c.CommissionAmount.Currency,

		Status:       string(c.Status),
		CalculatedAt: pgTimestamptzFromTime(c.CalculatedAt),
		DueDate:      pgTimestamptzFromTime(c.DueDate),
		PaidDate:     pgTimestamptzFromPtr(c.PaidAt),

		PaymentID: optionalPgUUID(c.PaymentID),
		Notes:     pgText(c.Notes),
		Metadata:  jsonRawMessageFromBytes(c.Metadata),
	}, nil
}

// commissionToUpdateParams maps a domain.Commission onto UpdateCommission's
// params — the same column set as commissionToCreateParams, minus the
// immutable id/tenant_id/created_at/created_by (id/tenant_id are used for the
// WHERE). Replicates the same Money-hook as Create.
func commissionToUpdateParams(c *domain.Commission) (financialdb.UpdateCommissionParams, error) {
	commissionRate, err := pgNumericFromFloat(c.CommissionRate)
	if err != nil {
		return financialdb.UpdateCommissionParams{}, fmt.Errorf("commission commission_rate: %w", err)
	}
	return financialdb.UpdateCommissionParams{
		ID:        idToPgUUID(c.ID),
		TenantID:  idToPgUUID(c.TenantID),
		UpdatedAt: pgTimestamptzFromTime(c.UpdatedAt),
		UpdatedBy: idToPgUUID(c.UpdatedBy),

		CommissionNumber: c.CommissionNumber,
		AgentID:          idToPgUUID(c.AgentID),
		AgentName:        c.AgentName,
		TransactionID:    idToPgUUID(c.TransactionID),

		BaseAmount:         c.BaseAmount.Amount,
		BaseCurrency:       c.BaseAmount.Currency,
		CommissionRate:     commissionRate,
		CommissionAmount:   c.CommissionAmount.Amount,
		CommissionCurrency: c.CommissionAmount.Currency,

		Status:       string(c.Status),
		CalculatedAt: pgTimestamptzFromTime(c.CalculatedAt),
		DueDate:      pgTimestamptzFromTime(c.DueDate),
		PaidDate:     pgTimestamptzFromPtr(c.PaidAt),

		PaymentID: optionalPgUUID(c.PaymentID),
		Notes:     pgText(c.Notes),
		Metadata:  jsonRawMessageFromBytes(c.Metadata),
	}, nil
}
