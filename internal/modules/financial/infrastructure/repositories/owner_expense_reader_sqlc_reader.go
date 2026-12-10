package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	"maagi/internal/modules/owner/application/services/aggregator"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_expense_reader_sqlc_reader.go holds the sqlc/pgx READ implementation
// for OwnerExpenseReader — kept separate from the GORM implementation in
// owner_expense_reader.go so the GORM path can be deleted as one file when the
// reads flag is retired (final deferred-reads phase). Unlike the other four
// repositories in this phase, OwnerExpenseReader had no pre-existing
// pilotPool/sqlc-reader plumbing at all — both are added here for the first
// time.
//
// ListByOwnerInPeriod runs through the generated querier bound to a
// database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id). Both
// financial.expenses AND property.properties carry the same tenant_isolation
// policy keyed off app.current_tenant() (see migration
// 20260312000004_migrate_rls_policies_to_helpers.sql), so RLS on the
// RunInTenantTx connection scopes BOTH tables to the caller's tenant — the
// query carries no explicit tenant_id predicate on either table, even though
// the GORM path adds a redundant e.tenant_id = ? / p.tenant_id = ? filter on
// top of the ambient RLS-scoped connection.

// listByOwnerInPeriodSQLC mirrors listByOwnerInPeriodGORM over the pilot pool.
func (r *OwnerExpenseReader) listByOwnerInPeriodSQLC(
	ctx context.Context,
	tenantID, ownerID sharedDomain.ID,
	period aggregator.Period,
) ([]aggregator.FinancialExpenseRow, error) {
	userRole := database.UserRoleFromContext(ctx)

	var sqlcRows []financialdb.ListOwnerExpensesInPeriodRow
	var feeRows []ownerExpenseProjection
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			result, err := financialsqlc.NewQuerier(tx).ListOwnerExpensesInPeriod(ctx, financialdb.ListOwnerExpensesInPeriodParams{
				PeriodStart: pgtype.Timestamptz{Time: period.Start, Valid: true},
				PeriodEnd:   pgtype.Timestamptz{Time: period.End, Valid: true},
				OwnerID:     idToPgUUID(ownerID),
			})
			if err != nil {
				return err
			}
			sqlcRows = result
			feeRows, err = listOwnerAgencyFeesInPeriod(ctx, tx, ownerID, period)
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("OwnerExpenseReader.ListByOwnerInPeriod: %w", err)
	}

	rows := make([]ownerExpenseProjection, 0, len(sqlcRows))
	for _, row := range sqlcRows {
		rows = append(rows, ownerExpenseProjection{
			ID:           pgUUIDToID(row.ID).String(),
			PropertyID:   pgUUIDToStringPtr(row.PropertyID),
			VendorName:   row.VendorName,
			Category:     row.Category,
			Description:  row.Description,
			IncurredDate: row.IncurredDate,
			TotalAmount:  row.TotalAmount,
			Status:       row.Status,

			Purpose:       row.Purpose,
			FundedBy:      row.FundedBy,
			Channel:       row.Channel,
			ChannelDetail: row.ChannelDetail,
			RecipientName: row.RecipientName,
		})
	}
	rows = append(rows, feeRows...)
	return ownerExpenseProjectionsToRows(rows), nil
}

// listOwnerAgencyFeesInPeriod returns the agency fees charged to the owner in the
// period (financial.transactions, category agency_fee — e.g. the yearly tax
// management fee) as statement expense lines, so the statement lists them and
// deducts them from the balance to remit like any owner expense.
func listOwnerAgencyFeesInPeriod(ctx context.Context, tx pgx.Tx, ownerID sharedDomain.ID, period aggregator.Period) ([]ownerExpenseProjection, error) {
	rows, err := tx.Query(ctx, `
		SELECT id::text, property_id::text, COALESCE(description, ''),
		       to_char(transaction_date, 'DD/MM/YYYY'),
		       COALESCE((amount->>'amount')::bigint, 0)
		FROM financial.transactions
		WHERE category = 'agency_fee'
		  AND client_id = $1
		  AND status <> 'void'
		  AND transaction_date >= $2::date
		  AND transaction_date <= $3::date
		ORDER BY transaction_date, id`,
		ownerID.String(), period.Start.Format("2006-01-02"), period.End.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("agency fees: %w", err)
	}
	defer rows.Close()
	var out []ownerExpenseProjection
	for rows.Next() {
		var p ownerExpenseProjection
		if err := rows.Scan(&p.ID, &p.PropertyID, &p.Description, &p.IncurredDate, &p.TotalAmount); err != nil {
			return nil, fmt.Errorf("agency fees: %w", err)
		}
		p.Category = "agency_fee"
		p.Purpose = "agency_fee"
		p.Status = "paid"
		out = append(out, p)
	}
	return out, rows.Err()
}
