package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"maagi/internal/grpc/client"
	healthpb "maagi/internal/grpc/generated/proto/health/v1"
	sharedDomain "maagi/internal/shared/domain"
)

// TenantHealthService provides application services for tenant health monitoring.
//
// Persistence is behind the TenantHealthStore port (implemented by a pgx/sqlc
// repository in infrastructure), so this application-layer service stays free of
// DB-driver imports. The repository routes per-tenant work through app_user+RLS
// and cross-tenant platform work through the RLS-bypassing migration_role pool.
type TenantHealthService struct {
	store      TenantHealthStore
	grpcClient *client.GRPCHealthServiceClient
	logger     *slog.Logger
	useGRPC    bool
}

// NewTenantHealthService creates a new tenant health service.
func NewTenantHealthService(
	store TenantHealthStore,
	grpcClient *client.GRPCHealthServiceClient,
	logger *slog.Logger,
	useGRPC bool,
) *TenantHealthService {
	return &TenantHealthService{
		store:      store,
		grpcClient: grpcClient,
		logger:     logger,
		useGRPC:    useGRPC,
	}
}

// TenantHealthScore represents a tenant's multi-dimensional health score
type TenantHealthScore struct {
	ID                 string                 `json:"id"`
	TenantID           string                 `json:"tenant_id"`
	OverallScore       int                    `json:"overall_score"`
	OverallStatus      string                 `json:"overall_status"`
	PerformanceScore   int                    `json:"performance_score"`
	ResourceScore      int                    `json:"resource_score"`
	ActivityScore      int                    `json:"activity_score"`
	SecurityScore      int                    `json:"security_score"`
	BusinessScore      int                    `json:"business_score"`
	PerformanceDetails map[string]interface{} `json:"performance_details"`
	ResourceDetails    map[string]interface{} `json:"resource_details"`
	ActivityDetails    map[string]interface{} `json:"activity_details"`
	SecurityDetails    map[string]interface{} `json:"security_details"`
	BusinessDetails    map[string]interface{} `json:"business_details"`
	TrendDirection     string                 `json:"trend_direction"`
	ScoreChange24h     float64                `json:"score_change_24h"`
	ScoreChange7d      float64                `json:"score_change_7d"`
	CalculatedAt       time.Time              `json:"calculated_at"`
}

// PlatformHealthAggregate represents platform-wide health statistics
type PlatformHealthAggregate struct {
	ID                  string                   `json:"id"`
	TotalTenants        int                      `json:"total_tenants"`
	HealthyTenants      int                      `json:"healthy_tenants"`
	WarningTenants      int                      `json:"warning_tenants"`
	CriticalTenants     int                      `json:"critical_tenants"`
	UnknownTenants      int                      `json:"unknown_tenants"`
	AverageHealthScore  float64                  `json:"average_health_score"`
	MedianHealthScore   float64                  `json:"median_health_score"`
	AvgPerformanceScore float64                  `json:"avg_performance_score"`
	AvgResourceScore    float64                  `json:"avg_resource_score"`
	AvgActivityScore    float64                  `json:"avg_activity_score"`
	AvgSecurityScore    float64                  `json:"avg_security_score"`
	AvgBusinessScore    float64                  `json:"avg_business_score"`
	TrendDirection      string                   `json:"trend_direction"`
	ScoreChange24h      float64                  `json:"score_change_24h"`
	ScoreChange7d       float64                  `json:"score_change_7d"`
	TopPerformers       []map[string]interface{} `json:"top_performers"`
	BottomPerformers    []map[string]interface{} `json:"bottom_performers"`
	SnapshotTime        time.Time                `json:"snapshot_time"`
}

// GetTenantHealthScoreRequest contains parameters for retrieving tenant health
type GetTenantHealthScoreRequest struct {
	TenantID sharedDomain.ID `json:"tenant_id"`
}

// GetTenantHealthScoreResponse contains tenant health score information
type GetTenantHealthScoreResponse struct {
	Score *TenantHealthScore `json:"score"`
}

// GetTenantHealthScore retrieves the current health score for a tenant
func (s *TenantHealthService) GetTenantHealthScore(ctx context.Context, req GetTenantHealthScoreRequest) (*GetTenantHealthScoreResponse, error) {
	s.logger.Info("Getting tenant health score",
		"tenant_id", req.TenantID)

	score, found, err := s.store.GetLatestTenantScore(ctx, req.TenantID.String())
	if err != nil {
		s.logger.Error("Failed to get tenant health score", "error", err)
		return nil, fmt.Errorf("failed to get tenant health score: %w", err)
	}

	if !found {
		// Calculate initial score if none exists.
		return s.CalculateTenantHealthScore(ctx, req.TenantID)
	}

	return &GetTenantHealthScoreResponse{
		Score: score,
	}, nil
}

// CalculateTenantHealthScore calculates and stores a new health score for a tenant
func (s *TenantHealthService) CalculateTenantHealthScore(ctx context.Context, tenantID sharedDomain.ID) (*GetTenantHealthScoreResponse, error) {
	s.logger.Info("Calculating tenant health score",
		"tenant_id", tenantID)

	startTime := time.Now()

	// If gRPC is enabled, fetch health data from gRPC service
	var performanceScore, resourceScore, activityScore, securityScore, businessScore int

	if s.useGRPC && s.grpcClient != nil {
		// Fetch health metrics via gRPC
		healthData, err := s.grpcClient.GetDashboardData(ctx, []string{"tenant"}, "detailed", 24*time.Hour, &tenantID)
		if err != nil {
			s.logger.Warn("Failed to fetch health data via gRPC, using fallback calculation", "error", err)
			// Fall back to direct calculation
			performanceScore, resourceScore, activityScore, securityScore, businessScore = s.calculateScoresDirect(ctx, tenantID)
		} else {
			// Use gRPC data to calculate scores
			performanceScore, resourceScore, activityScore, securityScore, businessScore = s.calculateScoresFromGRPC(healthData)
		}
	} else {
		// Direct calculation from database
		performanceScore, resourceScore, activityScore, securityScore, businessScore = s.calculateScoresDirect(ctx, tenantID)
	}

	// Calculate weighted overall score (Performance 40%, Resources 25%, Activity 20%, Security 10%, Business 5%)
	overallScore := int(float64(performanceScore)*0.40 +
		float64(resourceScore)*0.25 +
		float64(activityScore)*0.20 +
		float64(securityScore)*0.10 +
		float64(businessScore)*0.05)

	// Determine overall status
	var overallStatus string
	switch {
	case overallScore >= 80:
		overallStatus = "healthy"
	case overallScore >= 60:
		overallStatus = "warning"
	case overallScore >= 40:
		overallStatus = "critical"
	default:
		overallStatus = "unknown"
	}

	// Get previous score for trend calculation
	scoreChange24h, scoreChange7d, trendDirection := s.calculateTrends(ctx, tenantID, overallScore)

	calculationDuration := time.Since(startTime).Milliseconds()

	// Store the calculated score (store routes per-tenant via app_user + RLS).
	scoreID, err := s.store.UpsertTenantScore(ctx, UpsertTenantScoreInput{
		TenantID:              tenantID.String(),
		OverallScore:          overallScore,
		OverallStatus:         overallStatus,
		PerformanceScore:      performanceScore,
		ResourceScore:         resourceScore,
		ActivityScore:         activityScore,
		SecurityScore:         securityScore,
		BusinessScore:         businessScore,
		TrendDirection:        trendDirection,
		ScoreChange24h:        scoreChange24h,
		ScoreChange7d:         scoreChange7d,
		CalculatedAt:          time.Now().UTC(),
		CalculationDurationMs: int(calculationDuration),
		DataPointsUsed:        0,
	})
	if err != nil {
		s.logger.Error("Failed to store tenant health score", "error", err)
		return nil, fmt.Errorf("failed to store tenant health score: %w", err)
	}

	s.logger.Info("Tenant health score calculated and stored",
		"tenant_id", tenantID,
		"overall_score", overallScore,
		"overall_status", overallStatus,
		"calculation_duration_ms", calculationDuration)

	return &GetTenantHealthScoreResponse{
		Score: &TenantHealthScore{
			ID:               scoreID,
			TenantID:         tenantID.String(),
			OverallScore:     overallScore,
			OverallStatus:    overallStatus,
			PerformanceScore: performanceScore,
			ResourceScore:    resourceScore,
			ActivityScore:    activityScore,
			SecurityScore:    securityScore,
			BusinessScore:    businessScore,
			TrendDirection:   trendDirection,
			ScoreChange24h:   scoreChange24h,
			ScoreChange7d:    scoreChange7d,
			CalculatedAt:     time.Now().UTC(),
		},
	}, nil
}

// DimensionDetails contains detailed metrics for a health dimension
type DimensionDetails struct {
	Performance map[string]interface{}
	Resource    map[string]interface{}
	Activity    map[string]interface{}
	Security    map[string]interface{}
	Business    map[string]interface{}
}

// calculateScoresDirect calculates health scores directly from database
func (s *TenantHealthService) calculateScoresDirect(ctx context.Context, tenantID sharedDomain.ID) (performance, resource, activity, security, business int) {
	// Calculate Performance Score (0-100)
	// Based on: API success rate, response times, uptime, error rates
	performance = s.calculatePerformanceScore(ctx, tenantID)

	// Calculate Resource Score (0-100)
	// Based on: Storage usage, API quota usage, bandwidth consumption
	resource = s.calculateResourceScore(ctx, tenantID)

	// Calculate Activity Score (0-100)
	// Based on: Active users, login frequency, feature adoption, data entry
	activity = s.calculateActivityScore(ctx, tenantID)

	// Calculate Security Score (0-100)
	// Based on: Failed logins, security incidents, password compliance
	security = s.calculateSecurityScore(ctx, tenantID)

	// Calculate Business Score (0-100)
	// Based on: Properties managed, transaction volume, revenue trends
	business = s.calculateBusinessScore(ctx, tenantID)

	return
}

// calculatePerformanceScore assesses tenant's technical performance (0-100)
func (s *TenantHealthService) calculatePerformanceScore(ctx context.Context, tenantID sharedDomain.ID) int {
	// Recent API call metrics (last 24h) from health.api_call_logs via the store.
	totalCalls, successfulCalls, avgResponseTime, err := s.store.PerformanceMetrics(ctx, tenantID.String())
	if err != nil {
		// No data available, return moderate score
		return 75
	}
	return scorePerformance(totalCalls, successfulCalls, avgResponseTime)
}

// calculateResourceScore assesses tenant's resource utilization (0-100)
func (s *TenantHealthService) calculateResourceScore(_ context.Context, _ sharedDomain.ID) int {
	// Neutral score: the resource dimension measures quota utilisation, but the
	// schema has no per-tenant quota/limit columns (storage_limit, api_calls_limit),
	// and no storage_used on tenant.organizations — the original query referenced
	// columns that never existed, so this always fell through to the moderate
	// default. Until quota limits exist (then source used_bytes from
	// storage.tenant_storage_usage against a limit), return a neutral 75 rather than
	// a misleading computed value. Tracked for the quota/limits follow-up.
	return 75
}

// calculateActivityScore assesses tenant engagement and usage patterns (0-100)
func (s *TenantHealthService) calculateActivityScore(ctx context.Context, tenantID sharedDomain.ID) int {
	// User activity metrics from identity.users via the store.
	totalUsers, activeUsers24h, activeUsers7d, err := s.store.ActivityCounts(ctx, tenantID.String())
	if err != nil {
		// No users or data, return low score
		return 40
	}
	return scoreActivity(totalUsers, activeUsers24h, activeUsers7d)
}

// calculateSecurityScore assesses tenant's security posture (0-100)
func (s *TenantHealthService) calculateSecurityScore(ctx context.Context, tenantID sharedDomain.ID) int {
	// Security event counts from health.security_events via the store.
	failedLogins24h, suspiciousEvents7d, permissionViolations7d, err := s.store.SecurityEventCounts(ctx, tenantID.String())
	if err != nil {
		// No security events data, return high score (assume secure)
		return 90
	}
	return scoreSecurity(failedLogins24h, suspiciousEvents7d, permissionViolations7d)
}

// calculateBusinessScore assesses tenant's business health and growth (0-100)
func (s *TenantHealthService) calculateBusinessScore(ctx context.Context, tenantID sharedDomain.ID) int {
	// Business metrics (properties, leases, payments) via the store.
	propertiesManaged, activeLeases, payments30d, err := s.store.BusinessCounts(ctx, tenantID.String())
	if err != nil {
		// No data available, return moderate score
		return 70
	}
	return scoreBusiness(propertiesManaged, activeLeases, payments30d)
}

// calculateScoresFromGRPC calculates health scores from gRPC dashboard data
func (s *TenantHealthService) calculateScoresFromGRPC(data *healthpb.DashboardData) (performance, resource, activity, security, business int) {
	// Calculate performance score from dashboard metrics
	if data.SystemOverview != nil {
		performance = int(data.SystemOverview.OverallHealthScore)
	} else {
		performance = 80
	}

	// Calculate other scores from dashboard data
	resource = 75
	activity = 85
	security = 90
	business = 70

	return
}

// calculateTrends calculates score trends compared to previous measurements
func (s *TenantHealthService) calculateTrends(ctx context.Context, tenantID sharedDomain.ID, currentScore int) (change24h, change7d float64, direction string) {
	// Previous scores (24h / 7d ago) via the store. A missing prior score leaves
	// the change at 0, as before.
	if score24h, found, err := s.store.ScoreAgo(ctx, tenantID.String(), "24h"); err == nil && found {
		change24h = float64(currentScore - score24h)
	}
	if score7d, found, err := s.store.ScoreAgo(ctx, tenantID.String(), "7d"); err == nil && found {
		change7d = float64(currentScore - score7d)
	}

	// Determine trend direction
	if change7d > 5 {
		direction = "improving"
	} else if change7d < -5 {
		direction = "declining"
	} else {
		direction = "stable"
	}

	return
}

// GetPlatformHealthAggregateRequest contains parameters for platform health
type GetPlatformHealthAggregateRequest struct {
	// No filters for now - returns latest aggregate
}

// GetPlatformHealthAggregateResponse contains platform health aggregate
type GetPlatformHealthAggregateResponse struct {
	Aggregate *PlatformHealthAggregate `json:"aggregate"`
}

// GetPlatformHealthAggregate retrieves the latest platform-wide health aggregate
func (s *TenantHealthService) GetPlatformHealthAggregate(ctx context.Context, req GetPlatformHealthAggregateRequest) (*GetPlatformHealthAggregateResponse, error) {
	s.logger.Info("Getting platform health aggregate")

	// Cross-tenant read via the store (migration_role pool, bypasses RLS).
	agg, found, err := s.store.GetLatestPlatformAggregate(ctx)
	if err != nil {
		s.logger.Error("Failed to get platform health aggregate", "error", err)
		return nil, fmt.Errorf("failed to get platform health aggregate: %w", err)
	}
	if !found {
		// Calculate initial aggregate if none exists.
		return s.CalculatePlatformHealthAggregate(ctx)
	}

	return &GetPlatformHealthAggregateResponse{
		Aggregate: agg,
	}, nil
}

// CalculatePlatformHealthAggregate calculates and stores a new platform health aggregate
func (s *TenantHealthService) CalculatePlatformHealthAggregate(ctx context.Context) (*GetPlatformHealthAggregateResponse, error) {
	s.logger.Info("Calculating platform health aggregate")

	startTime := time.Now()

	// Checking the count first avoids NULL issues with PERCENTILE_CONT over an empty
	// set; the store routes these cross-tenant reads through the RLS-bypassing pool.
	count, err := s.store.CountTenantScores(ctx)
	if err != nil {
		s.logger.Error("Failed to count health scores", "error", err)
		return nil, fmt.Errorf("failed to count health scores: %w", err)
	}

	aggregate := PlatformHealthAggregate{TrendDirection: "stable", SnapshotTime: time.Now().UTC()}
	var stats PlatformAggregateStats
	if count > 0 {
		stats, err = s.store.AggregateLatestScores(ctx)
		if err != nil {
			s.logger.Error("Failed to calculate platform aggregate", "error", err)
			return nil, fmt.Errorf("failed to calculate platform aggregate: %w", err)
		}
		aggregate.TotalTenants = stats.TotalTenants
		aggregate.HealthyTenants = stats.HealthyTenants
		aggregate.WarningTenants = stats.WarningTenants
		aggregate.CriticalTenants = stats.CriticalTenants
		aggregate.UnknownTenants = stats.UnknownTenants
		aggregate.AverageHealthScore = stats.AvgHealthScore
		aggregate.MedianHealthScore = stats.MedianHealthScore
		aggregate.AvgPerformanceScore = stats.AvgPerformanceScore
		aggregate.AvgResourceScore = stats.AvgResourceScore
		aggregate.AvgActivityScore = stats.AvgActivityScore
		aggregate.AvgSecurityScore = stats.AvgSecurityScore
		aggregate.AvgBusinessScore = stats.AvgBusinessScore
	}

	id, err := s.store.InsertPlatformAggregate(ctx, PlatformAggregateInput{
		Stats:                 stats,
		TrendDirection:        aggregate.TrendDirection,
		SnapshotTime:          aggregate.SnapshotTime,
		CalculationDurationMs: int(time.Since(startTime).Milliseconds()),
		HasData:               count > 0,
	})
	if err != nil {
		s.logger.Error("Failed to store platform aggregate", "error", err)
		return nil, fmt.Errorf("failed to store platform aggregate: %w", err)
	}
	aggregate.ID = id

	s.logger.Info("Platform health aggregate calculated and stored",
		"total_tenants", aggregate.TotalTenants,
		"average_health_score", aggregate.AverageHealthScore)

	return &GetPlatformHealthAggregateResponse{
		Aggregate: &aggregate,
	}, nil
}
