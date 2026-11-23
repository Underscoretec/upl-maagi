package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// StatisticsRepositoryImpl is the sqlc/pgx implementation of StatisticsRepository
// over the RLS-fenced pilot pool. All methods are read-only aggregates run inside
// runInTenantTx (which sets the tenant GUC); the occupancy/trend queries join the
// property schema.
type StatisticsRepositoryImpl struct {
	pool *pgxpool.Pool
}

func NewStatisticsRepository(pool *pgxpool.Pool) rentalDomain.StatisticsRepository {
	return &StatisticsRepositoryImpl{pool: pool}
}

// tenantCurrencyFallback mirrors the historical getTenantCurrency: the GORM path
// queried a tenant table that does not exist and silently fell back to XOF, so
// the effective behavior was always "XOF". Preserved here without the dead query.
const tenantCurrencyFallback = "XOF"

func (r *StatisticsRepositoryImpl) GetLeaseStatistics(ctx context.Context, tenantID domain.ID, dateRange *rentalDomain.DateRange) (*rentalDomain.LeaseStatistics, error) {
	stats := &rentalDomain.LeaseStatistics{LeasesByStatus: make(map[string]int64)}

	dateFilter := ""
	args := []interface{}{tenantID.String()}
	if dateRange != nil {
		args = append(args, dateRange.StartDate, dateRange.EndDate)
		dateFilter = " AND created_at BETWEEN $2 AND $3"
	}

	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		// Counts per status (drives total + the by-status map + the explicit fields).
		rows, e := tx.Query(ctx, "SELECT status::text, COUNT(*) FROM rental.leases WHERE tenant_id = $1"+dateFilter+" GROUP BY status", args...)
		if e != nil {
			return e
		}
		func() {
			defer rows.Close()
			for rows.Next() {
				var status string
				var count int64
				if e = rows.Scan(&status, &count); e != nil {
					return
				}
				stats.LeasesByStatus[status] = count
				stats.TotalLeases += count
				switch rentalDomain.LeaseStatus(status) {
				case rentalDomain.LeaseStatusActive:
					stats.ActiveLeases = count
				case rentalDomain.LeaseStatusExpired:
					stats.ExpiredLeases = count
				case rentalDomain.LeaseStatusTerminated:
					stats.TerminatedLeases = count
				}
			}
			e = rows.Err()
		}()
		if e != nil {
			return e
		}

		// Financial aggregate (avg/total monthly rent + modal currency).
		var avgRent, totalRent float64
		var currency *string
		if e = tx.QueryRow(ctx,
			"SELECT COALESCE(AVG(CAST(monthly_rent->>'amount' AS NUMERIC)),0), COALESCE(SUM(CAST(monthly_rent->>'amount' AS NUMERIC)),0), MODE() WITHIN GROUP (ORDER BY monthly_rent->>'currency') FROM rental.leases WHERE tenant_id = $1"+dateFilter,
			args...).Scan(&avgRent, &totalRent, &currency); e != nil {
			return e
		}
		leaseCurrency := tenantCurrencyFallback
		if currency != nil && *currency != "" {
			leaseCurrency = *currency
		}
		stats.AverageLeaseValue = domain.Money{Amount: int64(avgRent), Currency: leaseCurrency}
		stats.TotalRentalValue = domain.Money{Amount: int64(totalRent), Currency: leaseCurrency}

		// Occupancy: rented units / total units across the tenant's properties.
		var totalUnits, rentedUnits int64
		if e = tx.QueryRow(ctx, `
			SELECT
				COUNT(*),
				COUNT(*) FILTER (WHERE units.status = 'rented')
			FROM property.units
			JOIN property.properties ON properties.id = units.property_id
			WHERE properties.tenant_id = $1`, tenantID.String()).Scan(&totalUnits, &rentedUnits); e != nil {
			return e
		}
		if totalUnits > 0 {
			stats.OccupancyRate = float64(rentedUnits) / float64(totalUnits)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *StatisticsRepositoryImpl) GetPaymentStatistics(ctx context.Context, tenantID domain.ID, dateRange *rentalDomain.DateRange) (*rentalDomain.PaymentStatistics, error) {
	stats := &rentalDomain.PaymentStatistics{}
	dateFilter := ""
	args := []interface{}{tenantID.String()}
	if dateRange != nil {
		args = append(args, dateRange.StartDate, dateRange.EndDate)
		dateFilter = " AND due_date BETWEEN $2 AND $3"
	}

	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		// Basic counts.
		if e := tx.QueryRow(ctx,
			"SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'paid'), COUNT(*) FILTER (WHERE status = 'overdue') FROM rental.rent_payments WHERE tenant_id = $1"+dateFilter,
			args...).Scan(&stats.TotalPayments, &stats.PaidPayments, &stats.OverduePayments); e != nil {
			return e
		}

		// Collected (paid) + modal currency.
		var totalCollected float64
		var currency *string
		if e := tx.QueryRow(ctx,
			"SELECT COALESCE(SUM(CAST(amount_paid->>'amount' AS NUMERIC)),0), MODE() WITHIN GROUP (ORDER BY amount_due->>'currency') FROM rental.rent_payments WHERE status = 'paid' AND tenant_id = $1"+dateFilter,
			args...).Scan(&totalCollected, &currency); e != nil {
			return e
		}

		// Outstanding (pending/overdue/partial).
		var totalOutstanding float64
		if e := tx.QueryRow(ctx, `
			SELECT COALESCE(SUM(
				CAST(amount_due->>'amount' AS NUMERIC) +
				CAST(late_fee_amount->>'amount' AS NUMERIC) -
				CAST(amount_paid->>'amount' AS NUMERIC)),0)
			FROM rental.rent_payments
			WHERE status IN ('pending','overdue','partial') AND tenant_id = $1`+dateFilter,
			args...).Scan(&totalOutstanding); e != nil {
			return e
		}

		paymentCurrency := tenantCurrencyFallback
		if currency != nil && *currency != "" {
			paymentCurrency = *currency
		}
		stats.TotalCollected = domain.Money{Amount: int64(totalCollected), Currency: paymentCurrency}
		stats.TotalOutstanding = domain.Money{Amount: int64(totalOutstanding), Currency: paymentCurrency}

		totalDue := totalCollected + totalOutstanding
		if totalDue > 0 {
			stats.CollectionRate = totalCollected / totalDue
		}

		// Average payment time (days between due and paid).
		var avgDays *float64
		if e := tx.QueryRow(ctx,
			"SELECT AVG(EXTRACT(EPOCH FROM (paid_date - due_date)) / 86400) FROM rental.rent_payments WHERE status = 'paid' AND paid_date IS NOT NULL AND tenant_id = $1"+dateFilter,
			args...).Scan(&avgDays); e != nil {
			return e
		}
		if avgDays != nil {
			stats.AveragePaymentTime = *avgDays
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *StatisticsRepositoryImpl) GetTenantStatistics(ctx context.Context, tenantID domain.ID) (*rentalDomain.TenantStatistics, error) {
	stats := &rentalDomain.TenantStatistics{TenantsByStatus: make(map[string]int64)}

	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		if e := tx.QueryRow(ctx,
			"SELECT COUNT(*), COUNT(*) FILTER (WHERE verification_status = 'verified'), COUNT(*) FILTER (WHERE verification_status = 'pending') FROM rental.renters WHERE tenant_id = $1",
			tenantID.String()).Scan(&stats.TotalTenants, &stats.VerifiedTenants, &stats.PendingTenants); e != nil {
			return e
		}

		rows, e := tx.Query(ctx, "SELECT verification_status, COUNT(*) FROM rental.renters WHERE tenant_id = $1 GROUP BY verification_status", tenantID.String())
		if e != nil {
			return e
		}
		func() {
			defer rows.Close()
			for rows.Next() {
				var status string
				var count int64
				if e = rows.Scan(&status, &count); e != nil {
					return
				}
				stats.TenantsByStatus[status] = count
			}
			e = rows.Err()
		}()
		if e != nil {
			return e
		}

		// Average income (per modal currency).
		var avgAmount *float64
		var currency *string
		if e = tx.QueryRow(ctx,
			"SELECT AVG(CAST(monthly_income->>'amount' AS NUMERIC)), monthly_income->>'currency' FROM rental.renters WHERE monthly_income IS NOT NULL AND tenant_id = $1 GROUP BY monthly_income->>'currency' ORDER BY COUNT(*) DESC LIMIT 1",
			tenantID.String()).Scan(&avgAmount, &currency); e != nil {
			if e == pgx.ErrNoRows {
				return nil
			}
			return e
		}
		if avgAmount != nil && *avgAmount > 0 {
			cur := tenantCurrencyFallback
			if currency != nil && *currency != "" {
				cur = *currency
			}
			stats.AverageIncome = &domain.Money{Amount: int64(*avgAmount), Currency: cur}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *StatisticsRepositoryImpl) GetLeasesTrend(ctx context.Context, tenantID domain.ID, dateRange rentalDomain.DateRange, groupBy string) ([]rentalDomain.TrendDataPoint, error) {
	return r.trend(ctx, tenantID, dateRange, groupBy,
		"created_at",
		"AVG(CAST(monthly_rent->>'amount' AS NUMERIC))",
		"rental.leases")
}

func (r *StatisticsRepositoryImpl) GetPaymentsTrend(ctx context.Context, tenantID domain.ID, dateRange rentalDomain.DateRange, groupBy string) ([]rentalDomain.TrendDataPoint, error) {
	return r.trend(ctx, tenantID, dateRange, groupBy,
		"due_date",
		"SUM(CAST(amount_paid->>'amount' AS NUMERIC))",
		"rental.rent_payments")
}

// trend runs a date-grouped aggregate. groupBy is validated against a fixed set,
// so the date_trunc unit is safe to interpolate.
func (r *StatisticsRepositoryImpl) trend(ctx context.Context, tenantID domain.ID, dateRange rentalDomain.DateRange, groupBy, dateColumn, valueExpr, table string) ([]rentalDomain.TrendDataPoint, error) {
	unit := "day"
	switch groupBy {
	case "week", "month", "year", "day":
		unit = groupBy
	}
	sqlText := fmt.Sprintf(
		"SELECT date_trunc('%s', %s) AS d, COUNT(*), COALESCE(%s, 0) FROM %s WHERE tenant_id = $1 AND %s BETWEEN $2 AND $3 GROUP BY d ORDER BY d",
		unit, dateColumn, valueExpr, table, dateColumn)

	var trends []rentalDomain.TrendDataPoint
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, sqlText, tenantID.String(), dateRange.StartDate, dateRange.EndDate)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var d time.Time
			var count int64
			var value float64
			if e = rows.Scan(&d, &count, &value); e != nil {
				return e
			}
			trends = append(trends, rentalDomain.TrendDataPoint{
				Date:  d,
				Value: value,
				Count: count,
				Label: d.Format("2006-01-02"),
			})
		}
		return rows.Err()
	})
	return trends, err
}

