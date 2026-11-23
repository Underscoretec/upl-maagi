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

// PaymentCenterKPIReader computes the Payment Center KPI aggregates over
// financial.transactions (rent_collection + vendor_payment), tenant-scoped via
// RLS. It lets PaymentCenterService stay driver-free — replacing the service's
// former database.GetDB(ctx, s.db) GORM queries. Reads through database.InTenantTx
// (enlists in the caller's unit-of-work when present, else opens its own
// tenant-scoped tx, setting the RLS tenant GUC).
type PaymentCenterKPIReader struct {
	pilotPool *pgxpool.Pool
}

// NewPaymentCenterKPIReader builds a reader over the RLS-fenced pool.
func NewPaymentCenterKPIReader(pool *pgxpool.Pool) *PaymentCenterKPIReader {
	return &PaymentCenterKPIReader{pilotPool: pool}
}

// PaymentCenterKPITotals returns, for the tenant over [from, to] (or all-time):
//   - rentAmount / rentCommission / rentCount: from rent_collection rows
//   - vendorAmount: from vendor_payment rows
//   - totalCount: total matching transactions
//   - currency: first rent_collection row's currency (default XOF)
//
// Single GROUP BY pass. allTime threaded as a bool param so the SQL stays static.
func (r *PaymentCenterKPIReader) PaymentCenterKPITotals(
	ctx context.Context,
	tenantID sharedDomain.ID,
	allTime bool,
	from, to time.Time,
) (rentAmount, rentCommission, rentCount, vendorAmount, totalCount int64, currency string, err error) {
	currency = "XOF"
	categories := []string{
		string(domain.CategoryRentCollection),
		string(domain.CategoryVendorPayment),
	}

	err = database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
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
					rentCount = txCount
				case string(domain.CategoryVendorPayment):
					vendorAmount = totalAmount
				}
			}
			rows.Close()
			if rowsErr := rows.Err(); rowsErr != nil {
				return rowsErr
			}

			if txRowCount > 0 {
				var cur string
				scanErr := tx.QueryRow(ctx, `
					SELECT currency FROM financial.transactions
					WHERE tenant_id = $1 AND category = $2
					LIMIT 1`,
					idToPgUUID(tenantID), string(domain.CategoryRentCollection)).Scan(&cur)
				if scanErr != nil && !errors.Is(scanErr, pgx.ErrNoRows) {
					return scanErr
				}
				if cur != "" {
					currency = cur
				}
			}
			return nil
		})
	if err != nil {
		return 0, 0, 0, 0, 0, "", err
	}
	return rentAmount, rentCommission, rentCount, vendorAmount, totalCount, currency, nil
}
