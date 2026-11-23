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

// revenue_sqlc_writer.go holds the sqlc/pgx WRITE implementations for
// RevenueRepository (Phase B — GORM-exit). Revenue.BeforeCreate/BeforeUpdate
// (transaction.go) are GORM hooks that copy the domain-facing Amount (Money)
// field onto the AmountValue/Currency columns before every write — there is no
// pgx equivalent of a GORM hook, so revenueToCreateParams/revenueToUpdateParams
// replicate that copy explicitly from revenue.Amount, mirroring how
// invoice_pgx_writer.go replicates InvoiceItem.BeforeCreate. Category
// (gorm:"-", in-memory only) is deliberately NOT re-emitted — the table's
// `category` column is owned by RevenueType alone (see the domain struct's
// comment on why GORM would otherwise emit `category` twice in the INSERT
// column list).
//
// Revenue has no repo-level event publishing and no caller-supplied-tx call
// sites (see revenue_service.go: Create/Update/Delete are all standalone
// mutations), so each method here opens its OWN database.RunInTenantTx —
// same posture as disbursement_sqlc_writer.go.

// createSQLC inserts a new Revenue over the pilot pool.
func (r *RevenueRepository) createSQLC(ctx context.Context, revenue *domain.Revenue) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.RunInTenantTx(ctx, r.pilotPool, revenue.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreateRevenue(ctx, revenueToCreateParams(revenue))
		})
	if err != nil {
		return fmt.Errorf("failed to create revenue: %w", err)
	}
	return nil
}

// updateSQLC persists changes to an existing Revenue over the pilot pool.
// Mirrors RevenueRepository.Update (db.Save(revenue)) — id/tenant_id/
// created_at/created_by are immutable and excluded from SET, same convention
// as UpdateDisbursement.
func (r *RevenueRepository) updateSQLC(ctx context.Context, revenue *domain.Revenue) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.RunInTenantTx(ctx, r.pilotPool, revenue.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := financialsqlc.NewQuerier(tx).UpdateRevenue(ctx, revenueToUpdateParams(revenue))
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update revenue: %w", err)
	}
	return nil
}

// deleteSQLC removes a Revenue by ID over the pilot pool. The domain interface
// carries no tenantID parameter (db.Delete(&domain.Revenue{}, "id = ?", id) on
// the GORM path relied on RLS-only isolation from TenantContextMiddleware), so
// tenant scope for the RunInTenantTx wrapper comes from
// database.TenantFromContext(ctx) — same source as getByIDSQLC. The query
// itself still carries an explicit tenant_id predicate as a defensive
// belt-and-braces measure, matching every other Phase B leaf writer.
func (r *RevenueRepository) deleteSQLC(ctx context.Context, id sharedDomain.ID) error {
	tenantIDStr := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)
	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		return fmt.Errorf("failed to delete revenue: invalid tenant context: %w", err)
	}
	err = database.RunInTenantTx(ctx, r.pilotPool, tenantIDStr, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).DeleteRevenue(ctx, financialdb.DeleteRevenueParams{
				ID:       idToPgUUID(id),
				TenantID: idToPgUUID(tenantID),
			})
		})
	if err != nil {
		return fmt.Errorf("failed to delete revenue: %w", err)
	}
	return nil
}

// revenueToCreateParams maps a domain.Revenue onto CreateRevenue's params,
// replicating Revenue.BeforeCreate's Amount→amount/currency copy explicitly
// (see the file doc above). version/recognition_date/is_recurring/
// recurring_frequency/next_expected_date/is_projected/confidence_score/
// description have no matching domain field and are left out of the column
// list entirely — same as a plain db.Create(revenue), which only ever writes
// the columns backing its own struct fields.
func revenueToCreateParams(revenue *domain.Revenue) financialdb.CreateRevenueParams {
	return financialdb.CreateRevenueParams{
		ID:        idToPgUUID(revenue.ID),
		TenantID:  idToPgUUID(revenue.TenantID),
		CreatedAt: pgTimestamptzFromTime(revenue.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(revenue.UpdatedAt),
		CreatedBy: idToPgUUID(revenue.CreatedBy),
		UpdatedBy: idToPgUUID(revenue.UpdatedBy),

		RevenueNumber: revenue.RevenueNumber,
		Category:      revenue.RevenueType,
		Source:        revenue.Source,

		Amount:   revenue.Amount.Amount,
		Currency: revenueCurrency(revenue),

		Period:      pgText(revenue.Period),
		StartDate:   pgTimestamptzFromTime(revenue.StartDate),
		EndDate:     pgTimestamptzFromTime(revenue.EndDate),
		RevenueDate: pgTimestamptzFromTime(revenue.RecordedAt),

		PropertyID:    optionalPgUUID(revenue.PropertyID),
		TransactionID: optionalPgUUID(revenue.TransactionID),
		AgentID:       optionalPgUUID(revenue.AgentID),

		Subcategory: pgText(revenue.Subcategory),
		Notes:       pgText(revenue.Notes),
		Metadata:    jsonRawMessageFromBytes(revenue.Metadata),
	}
}

// revenueToUpdateParams mirrors revenueToCreateParams minus the immutable
// id/tenant_id/created_at/created_by columns (used for the WHERE, not SET).
func revenueToUpdateParams(revenue *domain.Revenue) financialdb.UpdateRevenueParams {
	return financialdb.UpdateRevenueParams{
		ID:        idToPgUUID(revenue.ID),
		TenantID:  idToPgUUID(revenue.TenantID),
		UpdatedAt: pgTimestamptzFromTime(revenue.UpdatedAt),
		UpdatedBy: idToPgUUID(revenue.UpdatedBy),

		Category: revenue.RevenueType,
		Source:   revenue.Source,

		Amount:   revenue.Amount.Amount,
		Currency: revenueCurrency(revenue),

		Period:      pgText(revenue.Period),
		StartDate:   pgTimestamptzFromTime(revenue.StartDate),
		EndDate:     pgTimestamptzFromTime(revenue.EndDate),
		RevenueDate: pgTimestamptzFromTime(revenue.RecordedAt),

		PropertyID:    optionalPgUUID(revenue.PropertyID),
		TransactionID: optionalPgUUID(revenue.TransactionID),
		AgentID:       optionalPgUUID(revenue.AgentID),

		Subcategory: pgText(revenue.Subcategory),
		Notes:       pgText(revenue.Notes),
		Metadata:    jsonRawMessageFromBytes(revenue.Metadata),
	}
}

// revenueCurrency replicates Revenue.BeforeCreate/BeforeUpdate's currency
// copy: Currency is only overwritten from Amount.Currency when the latter is
// non-empty, otherwise the struct's own Currency field value is kept as-is.
func revenueCurrency(revenue *domain.Revenue) string {
	if revenue.Amount.Currency != "" {
		return revenue.Amount.Currency
	}
	return revenue.Currency
}

