package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/maintenance/domain"
	maintenancesqlc "maagi/internal/modules/maintenance/infrastructure/sqlc"
	maintenancedb "maagi/internal/modules/maintenance/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// maintenanceStatisticsRepository is the sqlc/pgx implementation of
// domain.MaintenanceStatisticsRepository — read-only aggregations over the three
// maintenance entity tables (all FORCE-RLS, so every query runs inside
// database.InTenantTx bound to maintenancesqlc.NewQuerier(tx)). There is no
// maintenance_statistics table.
//
// Costs live in the estimated_cost/actual_cost jsonb; contractor availability
// lives in the availability_schedule jsonb; insurance in insurance_info; rating
// in the `rating` column; average_response_time is not persisted (reported as 0).
type maintenanceStatisticsRepository struct {
	pool *pgxpool.Pool
}

// NewMaintenanceStatisticsRepository creates a sqlc-backed statistics repository.
func NewMaintenanceStatisticsRepository(pool *pgxpool.Pool) domain.MaintenanceStatisticsRepository {
	return &maintenanceStatisticsRepository{pool: pool}
}

// dateRangeBounds maps an optional DateRange to nullable start/end params
// (nil ⇒ unfiltered).
func dateRangeBounds(dr *domain.DateRange) (pgtype.Timestamptz, pgtype.Timestamptz) {
	if dr == nil {
		return pgtype.Timestamptz{}, pgtype.Timestamptz{}
	}
	return pgTimestamptz(dr.StartDate), pgTimestamptz(dr.EndDate)
}

// trendUnit maps a groupBy label to a date_trunc unit ('day' default).
func trendUnit(groupBy string) string {
	switch groupBy {
	case "week":
		return "week"
	case "month":
		return "month"
	default:
		return "day"
	}
}

func xof(amount float64) sharedDomain.Money {
	return sharedDomain.Money{Amount: int64(amount), Currency: "XOF"}
}

func (r *maintenanceStatisticsRepository) GetRequestStatistics(ctx context.Context, tenantID sharedDomain.ID, dateRange *domain.DateRange) (*domain.MaintenanceRequestStatistics, error) {
	stats := &domain.MaintenanceRequestStatistics{
		RequestsByStatus:   make(map[domain.MaintenanceRequestStatus]int64),
		RequestsByCategory: make(map[domain.MaintenanceCategory]int64),
		RequestsByPriority: make(map[domain.MaintenancePriority]int64),
	}
	start, end := dateRangeBounds(dateRange)
	pgTenant := idToPgUUID(tenantID)

	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := maintenancesqlc.NewQuerier(tx)

		total, e := q.StatCountRequests(ctx, maintenancedb.StatCountRequestsParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		stats.TotalRequests = total

		byStatus, e := q.StatRequestsByStatus(ctx, maintenancedb.StatRequestsByStatusParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		for _, row := range byStatus {
			s := domain.MaintenanceRequestStatus(pgTextVal(row.Status))
			stats.RequestsByStatus[s] = row.Count
			switch s {
			case domain.MaintenanceRequestStatusSubmitted, domain.MaintenanceRequestStatusReviewing, domain.MaintenanceRequestStatusAssessing:
				stats.PendingRequests += row.Count
			case domain.MaintenanceRequestStatusCompleted:
				stats.CompletedRequests += row.Count
			}
		}

		emergency, e := q.StatCountEmergencyRequests(ctx, maintenancedb.StatCountEmergencyRequestsParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		stats.EmergencyRequests = emergency

		byCategory, e := q.StatRequestsByCategory(ctx, maintenancedb.StatRequestsByCategoryParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		for _, row := range byCategory {
			stats.RequestsByCategory[domain.MaintenanceCategory(row.Category)] = row.Count
		}

		byPriority, e := q.StatRequestsByPriority(ctx, maintenancedb.StatRequestsByPriorityParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		for _, row := range byPriority {
			stats.RequestsByPriority[domain.MaintenancePriority(row.Priority)] = row.Count
		}

		overdue, e := q.StatCountOverdueRequests(ctx, maintenancedb.StatCountOverdueRequestsParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		stats.OverdueRequests = overdue

		if stats.AverageResolutionTime, e = q.StatRequestAvgResolution(ctx, maintenancedb.StatRequestAvgResolutionParams{TenantID: pgTenant, Start: start, End: end}); e != nil {
			return e
		}
		if stats.AverageResponseTime, e = q.StatRequestAvgResponse(ctx, maintenancedb.StatRequestAvgResponseParams{TenantID: pgTenant, Start: start, End: end}); e != nil {
			return e
		}
		if stats.AverageSatisfactionRating, e = q.StatRequestAvgSatisfaction(ctx, maintenancedb.StatRequestAvgSatisfactionParams{TenantID: pgTenant, Start: start, End: end}); e != nil {
			return e
		}
		costs, e := q.StatRequestCosts(ctx, maintenancedb.StatRequestCostsParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		stats.TotalCost = xof(costs.Total)
		stats.AverageCost = xof(costs.Avg)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *maintenanceStatisticsRepository) GetWorkOrderStatistics(ctx context.Context, tenantID sharedDomain.ID, dateRange *domain.DateRange) (*domain.WorkOrderStatistics, error) {
	stats := &domain.WorkOrderStatistics{
		WorkOrdersByStatus:   make(map[domain.WorkOrderStatus]int64),
		WorkOrdersByType:     make(map[domain.WorkOrderType]int64),
		WorkOrdersByCategory: make(map[domain.MaintenanceCategory]int64),
	}
	start, end := dateRangeBounds(dateRange)
	pgTenant := idToPgUUID(tenantID)

	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := maintenancesqlc.NewQuerier(tx)

		total, e := q.StatCountWorkOrders(ctx, maintenancedb.StatCountWorkOrdersParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		stats.TotalWorkOrders = total

		byStatus, e := q.StatWorkOrdersByStatus(ctx, maintenancedb.StatWorkOrdersByStatusParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		for _, row := range byStatus {
			s := domain.WorkOrderStatus(pgTextVal(row.Status))
			stats.WorkOrdersByStatus[s] = row.Count
			switch s {
			case domain.WorkOrderStatusPending:
				stats.PendingWorkOrders = row.Count
			case domain.WorkOrderStatusInProgress:
				stats.InProgressWorkOrders = row.Count
			case domain.WorkOrderStatusCompleted:
				stats.CompletedWorkOrders = row.Count
			case domain.WorkOrderStatusOnHold:
				stats.OnHoldWorkOrders = row.Count
			}
		}

		overdue, e := q.StatCountOverdueWorkOrders(ctx, maintenancedb.StatCountOverdueWorkOrdersParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		stats.OverdueWorkOrders = overdue

		byType, e := q.StatWorkOrdersByType(ctx, maintenancedb.StatWorkOrdersByTypeParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		for _, row := range byType {
			stats.WorkOrdersByType[domain.WorkOrderType(row.Type)] = row.Count
		}

		byCategory, e := q.StatWorkOrdersByCategory(ctx, maintenancedb.StatWorkOrdersByCategoryParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		for _, row := range byCategory {
			stats.WorkOrdersByCategory[domain.MaintenanceCategory(row.Category)] = row.Count
		}

		if stats.AverageCompletionTime, e = q.StatWorkOrderAvgCompletion(ctx, maintenancedb.StatWorkOrderAvgCompletionParams{TenantID: pgTenant, Start: start, End: end}); e != nil {
			return e
		}
		onTime, e := q.StatWorkOrderOnTime(ctx, maintenancedb.StatWorkOrderOnTimeParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		if onTime.Total > 0 {
			stats.OnTimeCompletionRate = float64(onTime.OnTime) / float64(onTime.Total) * 100
		}
		if stats.AverageQualityRating, e = q.StatWorkOrderAvgQuality(ctx, maintenancedb.StatWorkOrderAvgQualityParams{TenantID: pgTenant, Start: start, End: end}); e != nil {
			return e
		}
		costs, e := q.StatWorkOrderCosts(ctx, maintenancedb.StatWorkOrderCostsParams{TenantID: pgTenant, Start: start, End: end})
		if e != nil {
			return e
		}
		stats.TotalCost = xof(costs.TotalActual)
		stats.AverageCost = xof(costs.AvgActual)
		if costs.TotalEstimated > 0 {
			stats.BudgetVariance = ((costs.TotalActual - costs.TotalEstimated) / costs.TotalEstimated) * 100
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *maintenanceStatisticsRepository) GetContractorStatistics(ctx context.Context, tenantID sharedDomain.ID) (*domain.ContractorStatistics, error) {
	stats := &domain.ContractorStatistics{
		ContractorsByStatus:    make(map[domain.ContractorStatus]int64),
		ContractorsBySpecialty: make(map[domain.MaintenanceCategory]int64),
	}
	pgTenant := idToPgUUID(tenantID)

	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := maintenancesqlc.NewQuerier(tx)
		var e error

		if stats.TotalContractors, e = q.StatCountContractors(ctx, pgTenant); e != nil {
			return e
		}
		if stats.ActiveContractors, e = q.StatCountActiveContractors(ctx, pgTenant); e != nil {
			return e
		}
		if stats.AvailableContractors, e = q.StatCountAvailableContractors(ctx, pgTenant); e != nil {
			return e
		}
		byStatus, e := q.StatContractorsByStatus(ctx, pgTenant)
		if e != nil {
			return e
		}
		for _, row := range byStatus {
			stats.ContractorsByStatus[domain.ContractorStatus(pgTextVal(row.Status))] = row.Count
		}
		if stats.AverageRating, e = q.StatContractorAvgRating(ctx, pgTenant); e != nil {
			return e
		}
		stats.AverageResponseTime = 0 // not persisted on the contractor aggregate
		if stats.PreferredVendorCount, e = q.StatCountPreferredVendors(ctx, pgTenant); e != nil {
			return e
		}
		if stats.ContractorsWithInsurance, e = q.StatCountContractorsWithInsurance(ctx, pgTenant); e != nil {
			return e
		}
		if stats.ExpiringInsuranceCount, e = q.StatCountExpiringInsurance(ctx, maintenancedb.StatCountExpiringInsuranceParams{
			TenantID: pgTenant, Cutoff: pgTimestamptz(time.Now().AddDate(0, 0, 30)),
		}); e != nil {
			return e
		}
		stats.ExpiringCertifications = 0
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *maintenanceStatisticsRepository) trendPoints(rows []trendRow, valueIsCount bool) []domain.TrendDataPoint {
	var points []domain.TrendDataPoint
	for _, row := range rows {
		p := domain.TrendDataPoint{Date: row.d.Time, Count: row.c, Label: row.d.Time.Format("2006-01-02")}
		if valueIsCount {
			p.Value = float64(row.c)
		} else {
			p.Value = row.v
		}
		points = append(points, p)
	}
	return points
}

// trendRow is the shared shape of the four trend queries (d, v, c).
type trendRow struct {
	d pgtype.Timestamptz
	v float64
	c int64
}

func (r *maintenanceStatisticsRepository) GetRequestsTrend(ctx context.Context, tenantID sharedDomain.ID, dateRange domain.DateRange, groupBy string) ([]domain.TrendDataPoint, error) {
	var out []trendRow
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := maintenancesqlc.NewQuerier(tx).StatRequestsTrend(ctx, maintenancedb.StatRequestsTrendParams{
			Unit: trendUnit(groupBy), TenantID: idToPgUUID(tenantID), Start: pgTimestamptz(dateRange.StartDate), End: pgTimestamptz(dateRange.EndDate),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			out = append(out, trendRow{d: row.D, v: row.V, c: row.C})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.trendPoints(out, true), nil
}

func (r *maintenanceStatisticsRepository) GetCompletionTrend(ctx context.Context, tenantID sharedDomain.ID, dateRange domain.DateRange, groupBy string) ([]domain.TrendDataPoint, error) {
	var out []trendRow
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := maintenancesqlc.NewQuerier(tx).StatCompletionTrend(ctx, maintenancedb.StatCompletionTrendParams{
			Unit: trendUnit(groupBy), TenantID: idToPgUUID(tenantID), Start: pgTimestamptz(dateRange.StartDate), End: pgTimestamptz(dateRange.EndDate),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			out = append(out, trendRow{d: row.D, v: row.V, c: row.C})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.trendPoints(out, true), nil
}

func (r *maintenanceStatisticsRepository) GetCostTrend(ctx context.Context, tenantID sharedDomain.ID, dateRange domain.DateRange, groupBy string) ([]domain.TrendDataPoint, error) {
	var out []trendRow
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := maintenancesqlc.NewQuerier(tx).StatCostTrend(ctx, maintenancedb.StatCostTrendParams{
			Unit: trendUnit(groupBy), TenantID: idToPgUUID(tenantID), Start: pgTimestamptz(dateRange.StartDate), End: pgTimestamptz(dateRange.EndDate),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			out = append(out, trendRow{d: row.D, v: row.V, c: row.C})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.trendPoints(out, false), nil
}

func (r *maintenanceStatisticsRepository) GetSatisfactionTrend(ctx context.Context, tenantID sharedDomain.ID, dateRange domain.DateRange, groupBy string) ([]domain.TrendDataPoint, error) {
	var out []trendRow
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := maintenancesqlc.NewQuerier(tx).StatSatisfactionTrend(ctx, maintenancedb.StatSatisfactionTrendParams{
			Unit: trendUnit(groupBy), TenantID: idToPgUUID(tenantID), Start: pgTimestamptz(dateRange.StartDate), End: pgTimestamptz(dateRange.EndDate),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			out = append(out, trendRow{d: row.D, v: row.V, c: row.C})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.trendPoints(out, false), nil
}

func (r *maintenanceStatisticsRepository) GetCategoryPerformance(ctx context.Context, tenantID sharedDomain.ID, dateRange *domain.DateRange) ([]domain.CategoryPerformance, error) {
	start, end := dateRangeBounds(dateRange)
	var out []domain.CategoryPerformance
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := maintenancesqlc.NewQuerier(tx).StatCategoryPerformance(ctx, maintenancedb.StatCategoryPerformanceParams{
			TenantID: idToPgUUID(tenantID), Start: start, End: end,
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			rate := 0.0
			if row.Total > 0 {
				rate = float64(row.Completed) / float64(row.Total) * 100
			}
			out = append(out, domain.CategoryPerformance{
				Category:                  domain.MaintenanceCategory(row.Category),
				TotalRequests:             row.Total,
				CompletedRequests:         row.Completed,
				AverageResolutionTime:     row.AvgResolution,
				AverageCost:               xof(row.AvgCost),
				AverageSatisfactionRating: row.AvgSatisfaction,
				CompletionRate:            rate,
			})
		}
		return nil
	})
	return out, err
}

func (r *maintenanceStatisticsRepository) GetContractorPerformance(ctx context.Context, tenantID sharedDomain.ID, dateRange *domain.DateRange) ([]domain.ContractorPerformance, error) {
	start, end := dateRangeBounds(dateRange)
	var out []domain.ContractorPerformance
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := maintenancesqlc.NewQuerier(tx).StatContractorPerformance(ctx, maintenancedb.StatContractorPerformanceParams{
			TenantID: idToPgUUID(tenantID), Start: start, End: end,
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			out = append(out, domain.ContractorPerformance{
				ContractorID:          pgUUIDToID(row.ContractorID),
				ContractorName:        row.CompanyName,
				TotalWorkOrders:       row.Total,
				CompletedWorkOrders:   row.Completed,
				AverageCompletionTime: row.AvgCompletion,
				OnTimeCompletionRate:  row.OnTime,
				AverageQualityRating:  row.AvgQuality,
				TotalCost:             xof(row.TotalCost),
				AverageCost:           xof(row.AvgCost),
				ResponseTime:          0, // contractor average_response_time is not persisted
			})
		}
		return nil
	})
	return out, err
}

func (r *maintenanceStatisticsRepository) GetMaintenanceForecast(ctx context.Context, tenantID sharedDomain.ID, forecastDays int) (*domain.MaintenanceForecast, error) {
	forecast := &domain.MaintenanceForecast{
		HighRiskCategories:    make([]domain.MaintenanceCategory, 0),
		RecommendedPreventive: make([]domain.PreventiveRecommendation, 0),
		SeasonalTrends:        make([]domain.SeasonalTrend, 0),
	}
	pastDays := forecastDays * 2
	if pastDays <= 0 {
		pastDays = 1
	}
	pastDate := time.Now().AddDate(0, 0, -pastDays)
	pgTenant := idToPgUUID(tenantID)

	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := maintenancesqlc.NewQuerier(tx)

		historicalCount, e := q.StatCountHistoricalRequests(ctx, maintenancedb.StatCountHistoricalRequestsParams{TenantID: pgTenant, Since: pgTimestamptz(pastDate)})
		if e != nil {
			return e
		}
		dailyAvg := float64(historicalCount) / float64(pastDays)
		forecast.PredictedRequests = int64(dailyAvg * float64(forecastDays))
		forecast.PredictedEmergencies = int64(float64(forecast.PredictedRequests) * 0.1)

		avgCost, e := q.StatAvgHistoricalCost(ctx, maintenancedb.StatAvgHistoricalCostParams{TenantID: pgTenant, Since: pgTimestamptz(pastDate)})
		if e != nil {
			return e
		}
		forecast.PredictedCost = xof(avgCost * float64(forecast.PredictedRequests))

		rows, e := q.StatHighRiskCategories(ctx, maintenancedb.StatHighRiskCategoriesParams{
			TenantID: pgTenant, Since: pgTimestamptz(pastDate), Threshold: int64(dailyAvg * float64(pastDays) / 10),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			forecast.HighRiskCategories = append(forecast.HighRiskCategories, domain.MaintenanceCategory(row.Category))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return forecast, nil
}
