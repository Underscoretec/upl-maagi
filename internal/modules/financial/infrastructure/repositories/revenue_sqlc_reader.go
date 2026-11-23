package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// revenue_sqlc_reader.go holds the sqlc/pgx READ implementations for
// RevenueRepository — a NEW seam; RevenueRepository had no sqlc reader before
// this file (introduced for the aggregates wave, extended here by the
// deferred-reads phase's paginated list reads). Each read runs through the
// generated querier bound to a database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces the same tenant isolation the GORM
// path gets from TenantContextMiddleware. Every query still carries an
// explicit tenant_id predicate matching the GORM path — RLS is a second,
// redundant layer here, same posture as the other Phase 1/aggregates readers.
//
// The aggregates wave (GetRevenueStats, GetRevenueByCategory, GetRevenueGrowth,
// GetProjectedRevenue) hardcodes "XOF" as the Money currency for every result,
// mirroring the GORM path exactly (a pre-existing simplification, not
// something this migration changes). The list reads below (GetByTenant,
// GetByPeriod, GetBySource, GetByDateRange) return full domain.Revenue rows
// instead, and use the row's own `currency` column via
// sharedDomain.Money{Amount, Currency} — exactly what the GORM path's
// Revenue.AfterFind hook constructs.
//
// CRUD (Create/GetByID/Update/Delete) stays on GORM.

// getRevenueStatsSQLC mirrors getRevenueStatsGORM over the pilot pool: total
// revenue for [from,to] plus the same window shifted back by its own
// duration (revenue growth vs. the previous period), category/source/monthly
// breakdowns. All queries run inside one RunInTenantTx.
func (r *RevenueRepository) getRevenueStatsSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.RevenueStats, error) {
	userRole := database.UserRoleFromContext(ctx)

	stats := &domain.RevenueStats{
		TenantID:       tenantID,
		Period:         fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
		ByCategory:     make(map[string]sharedDomain.Money),
		BySource:       make(map[string]sharedDomain.Money),
		MonthlyRevenue: make([]domain.MonthlyRevenue, 0),
	}

	// Previous period: same duration, ending the day before `from` — matches
	// the GORM body's prevFrom/prevTo computation exactly.
	periodDuration := to.Sub(from)
	prevFrom := from.Add(-periodDuration)
	prevTo := from.Add(-24 * time.Hour)

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			totalRevenue, err := q.SumRevenueByDateRange(ctx, financialdb.SumRevenueByDateRangeParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return fmt.Errorf("failed to get total revenue: %w", err)
			}
			stats.TotalRevenue = sharedDomain.Money{Amount: totalRevenue, Currency: "XOF"}

			prevTotalRevenue, err := q.SumRevenueByDateRange(ctx, financialdb.SumRevenueByDateRangeParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(prevFrom),
				ToDate:   pgTimestamptzFromTime(prevTo),
			})
			if err != nil {
				return fmt.Errorf("failed to get previous period revenue: %w", err)
			}
			if prevTotalRevenue > 0 {
				stats.RevenueGrowth = (float64(totalRevenue) - float64(prevTotalRevenue)) / float64(prevTotalRevenue) * 100
			}

			categoryRows, err := q.RevenueByCategory(ctx, financialdb.RevenueByCategoryParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return fmt.Errorf("failed to get revenue by category: %w", err)
			}
			for _, cs := range categoryRows {
				stats.ByCategory[cs.Category] = sharedDomain.Money{Amount: cs.Amount, Currency: "XOF"}
			}

			sourceRows, err := q.RevenueBySource(ctx, financialdb.RevenueBySourceParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return fmt.Errorf("failed to get revenue by source: %w", err)
			}
			for _, ss := range sourceRows {
				stats.BySource[ss.Source] = sharedDomain.Money{Amount: ss.Amount, Currency: "XOF"}
			}

			monthlyRows, err := q.RevenueMonthly(ctx, financialdb.RevenueMonthlyParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return fmt.Errorf("failed to get monthly revenue: %w", err)
			}
			for _, ms := range monthlyRows {
				stats.MonthlyRevenue = append(stats.MonthlyRevenue, domain.MonthlyRevenue{
					Month:  ms.Month,
					Amount: sharedDomain.Money{Amount: ms.Amount, Currency: "XOF"},
					Count:  ms.Count,
				})
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

// getRevenueByCategorySQLC mirrors getRevenueByCategoryGORM over the pilot
// pool: category/amount/count, ORDER BY amount DESC.
func (r *RevenueRepository) getRevenueByCategorySQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.CategoryRevenue, error) {
	userRole := database.UserRoleFromContext(ctx)

	var results []*domain.CategoryRevenue
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).RevenueByCategory(ctx, financialdb.RevenueByCategoryParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				results = append(results, &domain.CategoryRevenue{
					Category: row.Category,
					Amount:   sharedDomain.Money{Amount: row.Amount, Currency: "XOF"},
					Count:    row.Count,
				})
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue by category: %w", err)
	}
	return results, nil
}

// getRevenueGrowthSQLC mirrors getRevenueGrowthGORM over the pilot pool.
// `period` selects one of three fixed compiled queries (day/week/month,
// defaulting to day) — the same fixed 3-way enumeration the GORM body's
// `groupBy` switch encoded as a string, now encoded as three separate SQL
// statements instead of one dynamically-built GROUP BY expression.
func (r *RevenueRepository) getRevenueGrowthSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time, period string) ([]*domain.RevenueGrowth, error) {
	userRole := database.UserRoleFromContext(ctx)

	type periodAmount struct {
		Period string
		Amount int64
	}
	var periodData []periodAmount

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			switch period {
			case "week":
				rows, err := q.RevenueGrowthByWeek(ctx, financialdb.RevenueGrowthByWeekParams{
					TenantID: idToPgUUID(tenantID),
					FromDate: pgTimestamptzFromTime(from),
					ToDate:   pgTimestamptzFromTime(to),
				})
				if err != nil {
					return err
				}
				for _, row := range rows {
					periodData = append(periodData, periodAmount{Period: row.Period, Amount: row.Amount})
				}
			case "month":
				rows, err := q.RevenueGrowthByMonth(ctx, financialdb.RevenueGrowthByMonthParams{
					TenantID: idToPgUUID(tenantID),
					FromDate: pgTimestamptzFromTime(from),
					ToDate:   pgTimestamptzFromTime(to),
				})
				if err != nil {
					return err
				}
				for _, row := range rows {
					periodData = append(periodData, periodAmount{Period: row.Period, Amount: row.Amount})
				}
			default: // "day" and any unrecognized value, matching the GORM switch's default branch
				rows, err := q.RevenueGrowthByDay(ctx, financialdb.RevenueGrowthByDayParams{
					TenantID: idToPgUUID(tenantID),
					FromDate: pgTimestamptzFromTime(from),
					ToDate:   pgTimestamptzFromTime(to),
				})
				if err != nil {
					return err
				}
				for _, row := range rows {
					periodData = append(periodData, periodAmount{Period: row.Period, Amount: row.Amount})
				}
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue growth data: %w", err)
	}

	results := make([]*domain.RevenueGrowth, 0, len(periodData))
	for i, data := range periodData {
		growth := &domain.RevenueGrowth{
			Period: data.Period,
			Amount: sharedDomain.Money{Amount: data.Amount, Currency: "XOF"},
		}
		if i > 0 {
			prevAmount := periodData[i-1].Amount
			if prevAmount > 0 {
				growth.GrowthRate = (float64(data.Amount) - float64(prevAmount)) / float64(prevAmount) * 100
				growth.PrevAmount = sharedDomain.Money{Amount: prevAmount, Currency: "XOF"}
			}
		}
		results = append(results, growth)
	}
	return results, nil
}

// getProjectedRevenueSQLC mirrors getProjectedRevenueGORM over the pilot
// pool: one query for the trailing-6-month average, then the same
// growth-factor/confidence-decay projection loop in Go (no DB round-trip per
// projected month — same as the GORM path).
func (r *RevenueRepository) getProjectedRevenueSQLC(ctx context.Context, tenantID sharedDomain.ID, months int) ([]*domain.RevenueProjection, error) {
	userRole := database.UserRoleFromContext(ctx)

	sixMonthsAgo := time.Now().AddDate(0, -6, 0)
	now := time.Now()

	var avgMonthlyRevenue int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			avg, err := financialsqlc.NewQuerier(tx).AvgMonthlyRevenue(ctx, financialdb.AvgMonthlyRevenueParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(sixMonthsAgo),
				ToDate:   pgTimestamptzFromTime(now),
			})
			if err != nil {
				return err
			}
			avgMonthlyRevenue = avg
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to calculate average monthly revenue: %w", err)
	}

	projections := make([]*domain.RevenueProjection, 0, months)
	for i := 1; i <= months; i++ {
		projectedDate := time.Now().AddDate(0, i, 0)

		growthFactor := 1.0 + (0.02 * float64(i))
		projectedAmount := int64(float64(avgMonthlyRevenue) * growthFactor)

		confidence := 90.0 - (float64(i-1) * 10.0)
		if confidence < 30.0 {
			confidence = 30.0
		}

		projections = append(projections, &domain.RevenueProjection{
			Month:           projectedDate.Format("2006-01"),
			ProjectedAmount: sharedDomain.Money{Amount: projectedAmount, Currency: "XOF"},
			Confidence:      confidence,
			Factors:         []string{"historical_average", "growth_trend", "seasonal_adjustment"},
		})
	}
	return projections, nil
}

// --- Deferred-reads phase (final): paginated/date-range list reads --------

// getByTenantSQLC mirrors getByTenantGORM over the pilot pool: all of the
// tenant's revenue records, revenue_date DESC, paginated.
func (r *RevenueRepository) getByTenantSQLC(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		revenues []*domain.Revenue
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRevenuesByTenant(ctx, idToPgUUID(tenantID))
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRevenuesByTenant(ctx, financialdb.ListRevenuesByTenantParams{
				TenantID: idToPgUUID(tenantID), Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			revenues = make([]*domain.Revenue, 0, len(rows))
			for _, row := range rows {
				revenues = append(revenues, revenueRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get revenue records: %w", err)
	}
	return revenues, total, nil
}

// getByPeriodSQLC mirrors getByPeriodGORM over the pilot pool: tenant_id +
// period exact match, revenue_date DESC, paginated.
func (r *RevenueRepository) getByPeriodSQLC(ctx context.Context, tenantID sharedDomain.ID, period string, limit, offset int) ([]*domain.Revenue, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		revenues []*domain.Revenue
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRevenuesByPeriod(ctx, financialdb.CountRevenuesByPeriodParams{
				TenantID: idToPgUUID(tenantID), Period: pgText(period),
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRevenuesByPeriod(ctx, financialdb.ListRevenuesByPeriodParams{
				TenantID: idToPgUUID(tenantID), Period: pgText(period), Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			revenues = make([]*domain.Revenue, 0, len(rows))
			for _, row := range rows {
				revenues = append(revenues, revenueRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get revenue records by period: %w", err)
	}
	return revenues, total, nil
}

// getBySourceSQLC mirrors getBySourceGORM over the pilot pool: source +
// tenant_id exact match, revenue_date DESC, paginated.
func (r *RevenueRepository) getBySourceSQLC(ctx context.Context, source string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		revenues []*domain.Revenue
		total    int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRevenuesBySource(ctx, financialdb.CountRevenuesBySourceParams{
				Source: source, TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("count: %w", err)
			}
			rows, err := q.ListRevenuesBySource(ctx, financialdb.ListRevenuesBySourceParams{
				Source: source, TenantID: idToPgUUID(tenantID), Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}
			revenues = make([]*domain.Revenue, 0, len(rows))
			for _, row := range rows {
				revenues = append(revenues, revenueRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get revenue records by source: %w", err)
	}
	return revenues, total, nil
}

// getByDateRangeSQLC mirrors getByDateRangeGORM over the pilot pool: tenant_id
// + revenue_date BETWEEN [startDate, endDate] inclusive, revenue_date DESC.
// Not paginated — matches the GORM path (GetByDateRange returns the whole
// slice, no total).
func (r *RevenueRepository) getByDateRangeSQLC(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) ([]*domain.Revenue, error) {
	userRole := database.UserRoleFromContext(ctx)

	var revenues []*domain.Revenue
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListRevenuesByDateRange(ctx, financialdb.ListRevenuesByDateRangeParams{
				TenantID:  idToPgUUID(tenantID),
				StartDate: pgTimestamptzFromTime(startDate),
				EndDate:   pgTimestamptzFromTime(endDate),
			})
			if err != nil {
				return err
			}
			revenues = make([]*domain.Revenue, 0, len(rows))
			for _, row := range rows {
				revenues = append(revenues, revenueRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue records by date range: %w", err)
	}
	return revenues, nil
}

// revenueRowToDomain maps a generated sqlc full-row onto the domain entity,
// producing the same shape the GORM path's Revenue.AfterFind hook produces:
// Amount (Money) is rehydrated from the row's own amount/currency columns —
// NOT hardcoded to "XOF" like the aggregates wave above, because these list
// reads return the entity itself, not a currency-less aggregate. Several
// physical columns (recognition_date, is_recurring, recurring_frequency,
// next_expected_date, is_projected, confidence_score) have no corresponding
// domain.Revenue field and are intentionally left unmapped — the domain
// struct never carried them (GORM's Find only ever populated the columns
// backing its own struct fields). Category (the in-memory, non-persisted
// field) is likewise left zero, matching the GORM read.
//
// getByIDSQLC mirrors RevenueRepository.GetByID (Phase B — GORM-exit). No
// tenantID parameter on the domain interface — tenant scope comes from
// database.TenantFromContext(ctx), same pattern as
// recurring_schedule_sqlc_reader.go's getByIDSQLC.
func (r *RevenueRepository) getByIDSQLC(ctx context.Context, id sharedDomain.ID) (*domain.Revenue, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Revenue
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetRevenueByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = revenueRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("revenue_not_found", "Revenue record not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue: %w", err)
	}
	return result, nil
}

func revenueRowToDomain(row financialdb.FinancialRevenue) *domain.Revenue {
	rev := &domain.Revenue{
		RevenueNumber: row.RevenueNumber,
		RevenueType:   row.Category,
		Source:        row.Source,
		Amount:        sharedDomain.Money{Amount: row.Amount, Currency: row.Currency},
		AmountValue:   row.Amount,
		Currency:      row.Currency,
		PropertyID:    pgUUIDToIDPtr(row.PropertyID),
		TransactionID: pgUUIDToIDPtr(row.TransactionID),
		AgentID:       pgUUIDToIDPtr(row.AgentID),
		Notes:         row.Notes.String,
		Metadata:      sharedDomain.JSONRaw(row.Metadata),
	}
	if row.Period.Valid {
		rev.Period = row.Period.String
	}
	if row.Subcategory.Valid {
		rev.Subcategory = row.Subcategory.String
	}
	if row.StartDate.Valid {
		rev.StartDate = row.StartDate.Time
	}
	if row.EndDate.Valid {
		rev.EndDate = row.EndDate.Time
	}
	if row.RevenueDate.Valid {
		rev.RecordedAt = row.RevenueDate.Time
	}
	rev.ID = pgUUIDToID(row.ID)
	rev.TenantID = pgUUIDToID(row.TenantID)
	rev.CreatedBy = pgUUIDToID(row.CreatedBy)
	rev.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		rev.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		rev.UpdatedAt = row.UpdatedAt.Time
	}
	return rev
}
