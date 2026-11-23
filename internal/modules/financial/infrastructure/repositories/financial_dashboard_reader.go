package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// FinancialDashboardReader computes the Aperçu Financier KPI aggregates over
// financial.transactions (+ the invoice-native payment_allocations and
// commission_income ledger legs), tenant-scoped via RLS. It lets
// FinancialDashboardService stay driver-free — replacing the service's former
// database.GetDB(ctx, s.db) GORM queries. Reads through database.InTenantTx so it
// enlists in the caller's unit-of-work when present, else opens its own
// tenant-scoped tx (setting the RLS tenant GUC).
//
// The allTime flag is threaded into each query as a bool parameter
// (`$n::bool = true OR <col> BETWEEN ...`) so the SQL stays static and the
// positional params don't shift — semantically identical to the prior GORM
// "append the date Where only when !allTime".
type FinancialDashboardReader struct {
	pilotPool *pgxpool.Pool
}

// NewFinancialDashboardReader builds a reader over the RLS-fenced pool.
func NewFinancialDashboardReader(pool *pgxpool.Pool) *FinancialDashboardReader {
	return &FinancialDashboardReader{pilotPool: pool}
}

// FinancialDashboardKPITotals aggregates the dashboard KPI inputs for the tenant
// over the window (or all-time). Mirrors the prior GORM logic exactly:
//   - rentAmount:     SUM(amount) on rent_collection transactions + SUM(payment_allocations.amount)
//   - rentCommission: SUM(commission_amount) on rent_collection transactions + SUM(commission_income credit ledger legs)
//   - vendorAmount:   SUM(amount) on vendor_payment transactions
//   - totalCount:     COUNT of matching transactions (+1 when only invoice-native allocations exist)
//   - currency:       first rent_collection row's currency (default XOF)
func (r *FinancialDashboardReader) FinancialDashboardKPITotals(
	ctx context.Context,
	tenantID sharedDomain.ID,
	allTime bool,
	from, to time.Time,
) (rentAmount, rentCommission, vendorAmount, feeRevenue, totalCount int64, currency string, err error) {
	currency = "XOF"
	categories := []string{
		string(domain.CategoryRentCollection),
		string(domain.CategoryVendorPayment),
	}

	err = database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			// 1. Conditional aggregation by category over financial.transactions.
			rows, qErr := tx.Query(ctx, `
				SELECT category,
				       COALESCE(SUM((amount->>'amount')::bigint), 0)            AS total_amount,
				       COALESCE(SUM((commission_amount->>'amount')::bigint), 0) AS total_commission,
				       COUNT(*)                                                 AS tx_count
				FROM financial.transactions
				WHERE tenant_id = $1
				  AND category = ANY($2::text[])
				  AND ($3::bool OR transaction_date BETWEEN $4 AND $5)
				GROUP BY category`,
				idToPgUUID(tenantID), categories, allTime, from, to)
			if qErr != nil {
				return qErr
			}
			txRowCount := 0
			for rows.Next() {
				var category string
				var totalAmount, totalCommission, txCount int64
				if scanErr := rows.Scan(&category, &totalAmount, &totalCommission, &txCount); scanErr != nil {
					rows.Close()
					return scanErr
				}
				txRowCount++
				totalCount += txCount
				switch category {
				case string(domain.CategoryRentCollection):
					rentAmount = totalAmount
					rentCommission = totalCommission
				case string(domain.CategoryVendorPayment):
					vendorAmount = totalAmount
				}
			}
			rows.Close()
			if rowsErr := rows.Err(); rowsErr != nil {
				return rowsErr
			}

			// 2. Currency from the first rent_collection row (only when the
			//    transactions query produced rows, matching the prior behaviour).
			if txRowCount > 0 {
				var cur string
				scanErr := tx.QueryRow(ctx, `
					SELECT currency FROM financial.transactions
					WHERE tenant_id = $1 AND category = $2
					LIMIT 1`,
					idToPgUUID(tenantID), string(domain.CategoryRentCollection)).Scan(&cur)
				if scanErr != nil && !errIsNoRows(scanErr) {
					return scanErr
				}
				if cur != "" {
					currency = cur
				}
			}

			// 3. Invoice-native collected rent: payment_allocations applied in window.
			//    Best-effort (the prior GORM path only added on a nil error), so a
			//    missing table / transient error degrades to "no allocations" rather
			//    than failing the whole KPI read.
			var allocTotal int64
			if scanErr := tx.QueryRow(ctx, `
				SELECT COALESCE(SUM((amount->>'amount')::bigint), 0)
				FROM financial.payment_allocations
				WHERE tenant_id = $1
				  AND ($2::bool OR applied_at BETWEEN $3 AND $4)`,
				idToPgUUID(tenantID), allTime, from, to).Scan(&allocTotal); scanErr == nil {
				rentAmount += allocTotal
				if txRowCount == 0 && allocTotal > 0 {
					totalCount++ // collection activity exists despite no rent_collection transactions
				}
			}

			// 4. Invoice-native agency commission: commission_income credit ledger
			//    legs. Best-effort, same rationale as (3).
			var commTotal int64
			if scanErr := tx.QueryRow(ctx, `
				SELECT COALESCE(SUM((amount->>'amount')::bigint), 0)
				FROM financial.ledger_entries
				WHERE tenant_id = $1 AND category = 'commission_income' AND entry_type = 'credit'
				  AND ($2::bool OR occurred_at BETWEEN $3 AND $4)`,
				idToPgUUID(tenantID), allTime, from, to).Scan(&commTotal); scanErr == nil {
				rentCommission += commTotal
			}

			// 5. Agency fee revenue: fee_revenue credit ledger legs recognised on
			//    settlement (B-collect-2). Distinct from commission — the agency's
			//    other revenue stream (surcharges/fees). Best-effort, same rationale.
			var feeTotal int64
			if scanErr := tx.QueryRow(ctx, `
				SELECT COALESCE(SUM((amount->>'amount')::bigint), 0)
				FROM financial.ledger_entries
				WHERE tenant_id = $1 AND category = 'fee_revenue' AND entry_type = 'credit'
				  AND ($2::bool OR occurred_at BETWEEN $3 AND $4)`,
				idToPgUUID(tenantID), allTime, from, to).Scan(&feeTotal); scanErr == nil {
				feeRevenue += feeTotal
			}

			return nil
		})
	if err != nil {
		return 0, 0, 0, 0, 0, "", err
	}
	return rentAmount, rentCommission, vendorAmount, feeRevenue, totalCount, currency, nil
}

// errIsNoRows reports whether err is pgx.ErrNoRows.
func errIsNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
