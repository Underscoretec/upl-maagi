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

// HealthTrendService provides trend analysis and historical health data. DB access
// is behind the HealthTrendStore port (pgx repository in infrastructure), so this
// application-layer service imports no DB driver.
type HealthTrendService struct {
	store      HealthTrendStore
	grpcClient *client.GRPCHealthServiceClient
	logger     *slog.Logger
	useGRPC    bool
}

// NewHealthTrendService creates a new health trend service.
func NewHealthTrendService(
	store HealthTrendStore,
	grpcClient *client.GRPCHealthServiceClient,
	logger *slog.Logger,
	useGRPC bool,
) *HealthTrendService {
	return &HealthTrendService{
		store:      store,
		grpcClient: grpcClient,
		logger:     logger,
		useGRPC:    useGRPC,
	}
}

// HealthTrendDataPoint represents a single point in a health trend
type HealthTrendDataPoint struct {
	Timestamp      time.Time `json:"timestamp"`
	OverallScore   int       `json:"overall_score"`
	OverallStatus  string    `json:"overall_status"`
	TrendDirection string    `json:"trend_direction"`
}

// DimensionalTrend represents trend data for a single dimension
type DimensionalTrend struct {
	Dimension      string                 `json:"dimension"`
	DataPoints     []HealthTrendDataPoint `json:"data_points"`
	AverageScore   float64                `json:"average_score"`
	TrendDirection string                 `json:"trend_direction"`
	ScoreChange    float64                `json:"score_change"`
}

// HealthTrendAnalysis represents comprehensive trend analysis
type HealthTrendAnalysis struct {
	TenantID           string                 `json:"tenant_id"`
	Period             string                 `json:"period"`
	DataPoints         []HealthTrendDataPoint `json:"data_points"`
	AverageScore       float64                `json:"average_score"`
	MinScore           int                    `json:"min_score"`
	MaxScore           int                    `json:"max_score"`
	CurrentScore       int                    `json:"current_score"`
	ScoreChange        float64                `json:"score_change"`
	TrendDirection     string                 `json:"trend_direction"`
	TrendStrength      string                 `json:"trend_strength"` // "strong", "moderate", "weak"
	VolatilityScore    float64                `json:"volatility_score"`
	Prediction7d       int                    `json:"prediction_7d"`
	Prediction30d      int                    `json:"prediction_30d"`
	HealthyPercentage  float64                `json:"healthy_percentage"`
	WarningPercentage  float64                `json:"warning_percentage"`
	CriticalPercentage float64                `json:"critical_percentage"`
	DimensionalTrends  []DimensionalTrend     `json:"dimensional_trends,omitempty"`
}

// GetHealthTrendsRequest contains parameters for retrieving health trends
type GetHealthTrendsRequest struct {
	TenantID sharedDomain.ID `json:"tenant_id"`
	Period   string          `json:"period"` // "24h", "7d", "30d", "90d"
}

// GetHealthTrendsResponse contains health trend analysis
type GetHealthTrendsResponse struct {
	Analysis *HealthTrendAnalysis `json:"analysis"`
}

// GetHealthTrends retrieves and analyzes health trends for a tenant
func (s *HealthTrendService) GetHealthTrends(ctx context.Context, req GetHealthTrendsRequest) (*GetHealthTrendsResponse, error) {
	s.logger.Info("Getting health trends",
		"tenant_id", req.TenantID,
		"period", req.Period)

	// Use gRPC if enabled
	if s.useGRPC && s.grpcClient != nil {
		return s.getHealthTrendsViaGRPC(ctx, req)
	}

	// Fallback to direct database query
	return s.getHealthTrendsFromDB(ctx, req)
}

// getHealthTrendsViaGRPC fetches health trends using gRPC
func (s *HealthTrendService) getHealthTrendsViaGRPC(ctx context.Context, req GetHealthTrendsRequest) (*GetHealthTrendsResponse, error) {
	period := s.parsePeriod(req.Period)

	trends, err := s.grpcClient.GetHealthTrends(ctx, "tenant", "overall_health_score", period, &req.TenantID)
	if err != nil {
		s.logger.Warn("Failed to get trends via gRPC, falling back to database", "error", err)
		return s.getHealthTrendsFromDB(ctx, req)
	}

	// Convert gRPC trends to our format
	dataPoints := make([]HealthTrendDataPoint, len(trends))
	var totalScore int
	minScore := 100
	maxScore := 0

	for i, trend := range trends {
		score := int(trend.Value)
		dataPoints[i] = HealthTrendDataPoint{
			Timestamp:      trend.Timestamp.AsTime(),
			OverallScore:   score,
			OverallStatus:  s.statusFromProto(trend.Status),
			TrendDirection: trend.TrendDirection,
		}
		totalScore += score
		if score < minScore {
			minScore = score
		}
		if score > maxScore {
			maxScore = score
		}
	}

	avgScore := float64(totalScore) / float64(len(dataPoints))
	currentScore := dataPoints[len(dataPoints)-1].OverallScore
	firstScore := dataPoints[0].OverallScore
	scoreChange := float64(currentScore - firstScore)

	analysis := &HealthTrendAnalysis{
		TenantID:       req.TenantID.String(),
		Period:         req.Period,
		DataPoints:     dataPoints,
		AverageScore:   avgScore,
		MinScore:       minScore,
		MaxScore:       maxScore,
		CurrentScore:   currentScore,
		ScoreChange:    scoreChange,
		TrendDirection: s.determineTrendDirection(scoreChange),
		VolatilityScore: s.calculateVolatility(dataPoints),
		Prediction7d:   s.predictScore(dataPoints, 7),
	}

	return &GetHealthTrendsResponse{
		Analysis: analysis,
	}, nil
}

// getHealthTrendsFromDB fetches health trends directly from database
func (s *HealthTrendService) getHealthTrendsFromDB(ctx context.Context, req GetHealthTrendsRequest) (*GetHealthTrendsResponse, error) {
	window := s.parseInterval(req.Period)

	dataPoints, err := s.store.TrendDataPoints(ctx, req.TenantID.String(), window)
	if err != nil {
		s.logger.Error("Failed to query health trends", "error", err)
		return nil, fmt.Errorf("failed to query health trends: %w", err)
	}

	var totalScore int
	minScore := 100
	maxScore := 0
	statusCounts := make(map[string]int)
	for _, dp := range dataPoints {
		totalScore += dp.OverallScore
		statusCounts[dp.OverallStatus]++
		if dp.OverallScore < minScore {
			minScore = dp.OverallScore
		}
		if dp.OverallScore > maxScore {
			maxScore = dp.OverallScore
		}
	}

	if len(dataPoints) == 0 {
		return &GetHealthTrendsResponse{
			Analysis: &HealthTrendAnalysis{
				TenantID:     req.TenantID.String(),
				Period:       req.Period,
				DataPoints:   []HealthTrendDataPoint{},
				AverageScore: 0,
			},
		}, nil
	}

	avgScore := float64(totalScore) / float64(len(dataPoints))
	currentScore := dataPoints[len(dataPoints)-1].OverallScore
	firstScore := dataPoints[0].OverallScore
	scoreChange := float64(currentScore - firstScore)

	totalDataPoints := len(dataPoints)
	healthyPct := float64(statusCounts["healthy"]) / float64(totalDataPoints) * 100
	warningPct := float64(statusCounts["warning"]) / float64(totalDataPoints) * 100
	criticalPct := float64(statusCounts["critical"]) / float64(totalDataPoints) * 100

	volatility := s.calculateVolatility(dataPoints)

	analysis := &HealthTrendAnalysis{
		TenantID:           req.TenantID.String(),
		Period:             req.Period,
		DataPoints:         dataPoints,
		AverageScore:       avgScore,
		MinScore:           minScore,
		MaxScore:           maxScore,
		CurrentScore:       currentScore,
		ScoreChange:        scoreChange,
		TrendDirection:     s.determineTrendDirection(scoreChange),
		TrendStrength:      s.determineTrendStrength(scoreChange, volatility),
		VolatilityScore:    volatility,
		Prediction7d:       s.predictScore(dataPoints, 7),
		Prediction30d:      s.predictScore(dataPoints, 30),
		HealthyPercentage:  healthyPct,
		WarningPercentage:  warningPct,
		CriticalPercentage: criticalPct,
	}

	return &GetHealthTrendsResponse{
		Analysis: analysis,
	}, nil
}

// CompareTenantHealthHTTPRequest contains parameters for HTTP request (string IDs)
type CompareTenantHealthHTTPRequest struct {
	TenantIDs []string `json:"tenant_ids" binding:"required,min=2"`
	Period    string   `json:"period" binding:"required,oneof=24h 7d 30d 90d"`
}

// CompareTenantHealthRequest contains parameters for comparing tenant health (internal use)
type CompareTenantHealthRequest struct {
	TenantIDs []sharedDomain.ID `json:"tenant_ids"`
	Period    string            `json:"period"`
}

// TenantHealthComparison represents comparison data for a tenant
type TenantHealthComparison struct {
	TenantID       string  `json:"tenant_id"`
	CurrentScore   int     `json:"current_score"`
	AverageScore   float64 `json:"average_score"`
	TrendDirection string  `json:"trend_direction"`
	ScoreChange    float64 `json:"score_change"`
	Rank           int     `json:"rank"`
}

// CompareTenantHealthResponse contains comparison data
type CompareTenantHealthResponse struct {
	Comparisons      []TenantHealthComparison `json:"comparisons"`
	PlatformAverage  float64                  `json:"platform_average"`
	BestPerformer    string                   `json:"best_performer"`
	WorstPerformer   string                   `json:"worst_performer"`
	MostImproved     string                   `json:"most_improved"`
	MostDeteriorated string                   `json:"most_deteriorated"`
}

// CompareTenantHealth compares health across multiple tenants
func (s *HealthTrendService) CompareTenantHealth(ctx context.Context, req CompareTenantHealthRequest) (*CompareTenantHealthResponse, error) {
	s.logger.Info("Comparing tenant health",
		"tenant_count", len(req.TenantIDs),
		"period", req.Period)

	window := s.parseInterval(req.Period)

	tenantIDStrs := make([]string, len(req.TenantIDs))
	for i, id := range req.TenantIDs {
		tenantIDStrs[i] = id.String()
	}

	comparisons, err := s.store.CompareTenants(ctx, tenantIDStrs, window)
	if err != nil {
		s.logger.Error("Failed to compare tenant health", "error", err)
		return nil, fmt.Errorf("failed to compare tenant health: %w", err)
	}

	var totalScore float64
	var bestScore int
	var worstScore int = 101
	var bestPerformer, worstPerformer, mostImproved, mostDeteriorated string
	var maxImprovement, maxDeterioration float64

	for _, comp := range comparisons {
		totalScore += comp.AverageScore
		if comp.CurrentScore > bestScore {
			bestScore = comp.CurrentScore
			bestPerformer = comp.TenantID
		}
		if comp.CurrentScore < worstScore {
			worstScore = comp.CurrentScore
			worstPerformer = comp.TenantID
		}
		if comp.ScoreChange > maxImprovement {
			maxImprovement = comp.ScoreChange
			mostImproved = comp.TenantID
		}
		if comp.ScoreChange < maxDeterioration {
			maxDeterioration = comp.ScoreChange
			mostDeteriorated = comp.TenantID
		}
	}

	platformAvg := totalScore / float64(len(comparisons))

	return &CompareTenantHealthResponse{
		Comparisons:      comparisons,
		PlatformAverage:  platformAvg,
		BestPerformer:    bestPerformer,
		WorstPerformer:   worstPerformer,
		MostImproved:     mostImproved,
		MostDeteriorated: mostDeteriorated,
	}, nil
}

// Helper functions

func (s *HealthTrendService) parseInterval(period string) string {
	switch period {
	case "24h":
		return "24 hours"
	case "7d":
		return "7 days"
	case "30d":
		return "30 days"
	case "90d":
		return "90 days"
	default:
		return "7 days"
	}
}

func (s *HealthTrendService) parsePeriod(period string) time.Duration {
	switch period {
	case "24h":
		return 24 * time.Hour
	case "7d":
		return 7 * 24 * time.Hour
	case "30d":
		return 30 * 24 * time.Hour
	case "90d":
		return 90 * 24 * time.Hour
	default:
		return 7 * 24 * time.Hour
	}
}

func (s *HealthTrendService) statusFromProto(status healthpb.HealthStatus) string {
	switch status {
	case healthpb.HealthStatus_HEALTH_STATUS_HEALTHY:
		return "healthy"
	case healthpb.HealthStatus_HEALTH_STATUS_WARNING:
		return "warning"
	case healthpb.HealthStatus_HEALTH_STATUS_CRITICAL:
		return "critical"
	case healthpb.HealthStatus_HEALTH_STATUS_DEGRADED:
		return "degraded"
	default:
		return "unknown"
	}
}

func (s *HealthTrendService) determineTrendDirection(scoreChange float64) string {
	if scoreChange > 5 {
		return "improving"
	} else if scoreChange < -5 {
		return "declining"
	}
	return "stable"
}

func (s *HealthTrendService) calculateVolatility(dataPoints []HealthTrendDataPoint) float64 {
	if len(dataPoints) < 2 {
		return 0
	}

	// Calculate standard deviation
	var sum, sumSquares float64
	for _, dp := range dataPoints {
		score := float64(dp.OverallScore)
		sum += score
		sumSquares += score * score
	}

	n := float64(len(dataPoints))
	mean := sum / n
	variance := (sumSquares / n) - (mean * mean)

	// Return normalized volatility score (0-100)
	volatility := variance
	if volatility > 100 {
		return 100
	}
	return volatility
}

func (s *HealthTrendService) predictScore(dataPoints []HealthTrendDataPoint, daysAhead int) int {
	if len(dataPoints) < 3 {
		if len(dataPoints) > 0 {
			return dataPoints[len(dataPoints)-1].OverallScore
		}
		return 75 // Default prediction
	}

	// Simple linear regression for prediction
	n := len(dataPoints)
	recent := dataPoints[n-7:] // Use last 7 data points
	if len(recent) < 3 {
		recent = dataPoints
	}

	var sumX, sumY, sumXY, sumXX float64
	for i, dp := range recent {
		x := float64(i)
		y := float64(dp.OverallScore)
		sumX += x
		sumY += y
		sumXY += x * y
		sumXX += x * x
	}

	nRecent := float64(len(recent))
	slope := (nRecent*sumXY - sumX*sumY) / (nRecent*sumXX - sumX*sumX)
	intercept := (sumY - slope*sumX) / nRecent

	// Predict for days ahead
	prediction := int(slope*float64(len(recent)+daysAhead) + intercept)

	// Clamp prediction to valid range
	if prediction > 100 {
		return 100
	}
	if prediction < 0 {
		return 0
	}

	return prediction
}

// determineTrendStrength analyzes how strong the trend is based on volatility and consistency
func (s *HealthTrendService) determineTrendStrength(scoreChange float64, volatility float64) string {
	absChange := scoreChange
	if absChange < 0 {
		absChange = -absChange
	}

	// Strong trend: significant change with low volatility
	if absChange > 15 && volatility < 10 {
		return "strong"
	}

	// Moderate trend: moderate change or higher volatility
	if absChange > 8 || (absChange > 5 && volatility < 20) {
		return "moderate"
	}

	// Weak trend: small change or high volatility
	return "weak"
}

// GetDimensionalTrendsRequest contains parameters for dimensional trend analysis
type GetDimensionalTrendsRequest struct {
	TenantID sharedDomain.ID `json:"tenant_id"`
	Period   string          `json:"period"` // "24h", "7d", "30d", "90d"
}

// GetDimensionalTrendsResponse contains dimensional trend data
type GetDimensionalTrendsResponse struct {
	TenantID          string             `json:"tenant_id"`
	Period            string             `json:"period"`
	DimensionalTrends []DimensionalTrend `json:"dimensional_trends"`
}

// GetDimensionalTrends retrieves trends broken down by health dimensions
func (s *HealthTrendService) GetDimensionalTrends(ctx context.Context, req GetDimensionalTrendsRequest) (*GetDimensionalTrendsResponse, error) {
	s.logger.Info("Getting dimensional trends",
		"tenant_id", req.TenantID,
		"period", req.Period)

	window := s.parseInterval(req.Period)

	dataPoints, err := s.store.DimensionalTrendPoints(ctx, req.TenantID.String(), window)
	if err != nil {
		s.logger.Error("Failed to query dimensional trends", "error", err)
		return nil, fmt.Errorf("failed to query dimensional trends: %w", err)
	}

	if len(dataPoints) == 0 {
		return &GetDimensionalTrendsResponse{
			TenantID:          req.TenantID.String(),
			Period:            req.Period,
			DimensionalTrends: []DimensionalTrend{},
		}, nil
	}

	// Create trends for each dimension
	dimensions := []struct {
		name     string
		getValue func(DimensionalTrendPoint) int
	}{
		{"performance", func(dp DimensionalTrendPoint) int { return dp.Performance }},
		{"resource", func(dp DimensionalTrendPoint) int { return dp.Resource }},
		{"activity", func(dp DimensionalTrendPoint) int { return dp.Activity }},
		{"security", func(dp DimensionalTrendPoint) int { return dp.Security }},
		{"business", func(dp DimensionalTrendPoint) int { return dp.Business }},
	}

	var dimensionalTrends []DimensionalTrend
	for _, dim := range dimensions {
		var sum int
		var trendPoints []HealthTrendDataPoint

		for _, dp := range dataPoints {
			score := dim.getValue(dp)
			sum += score
			trendPoints = append(trendPoints, HealthTrendDataPoint{
				Timestamp:    dp.Timestamp,
				OverallScore: score,
			})
		}

		avgScore := float64(sum) / float64(len(dataPoints))
		firstScore := dim.getValue(dataPoints[0])
		lastScore := dim.getValue(dataPoints[len(dataPoints)-1])
		scoreChange := float64(lastScore - firstScore)

		dimensionalTrends = append(dimensionalTrends, DimensionalTrend{
			Dimension:      dim.name,
			DataPoints:     trendPoints,
			AverageScore:   avgScore,
			TrendDirection: s.determineTrendDirection(scoreChange),
			ScoreChange:    scoreChange,
		})
	}

	return &GetDimensionalTrendsResponse{
		TenantID:          req.TenantID.String(),
		Period:            req.Period,
		DimensionalTrends: dimensionalTrends,
	}, nil
}

// PlatformTrendSummary represents platform-wide trend statistics
type PlatformTrendSummary struct {
	Period                 string  `json:"period"`
	TotalTenants           int     `json:"total_tenants"`
	AveragePlatformScore   float64 `json:"average_platform_score"`
	PlatformScoreChange    float64 `json:"platform_score_change"`
	PlatformTrendDirection string  `json:"platform_trend_direction"`
	ImprovingTenants       int     `json:"improving_tenants"`
	StableTenants          int     `json:"stable_tenants"`
	DecliningTenants       int     `json:"declining_tenants"`
	HealthyTenants         int     `json:"healthy_tenants"`
	WarningTenants         int     `json:"warning_tenants"`
	CriticalTenants        int     `json:"critical_tenants"`
	TopPerformers          []struct {
		TenantID     string  `json:"tenant_id"`
		CurrentScore int     `json:"current_score"`
		ScoreChange  float64 `json:"score_change"`
	} `json:"top_performers"`
	AtRiskTenants []struct {
		TenantID     string  `json:"tenant_id"`
		CurrentScore int     `json:"current_score"`
		ScoreChange  float64 `json:"score_change"`
	} `json:"at_risk_tenants"`
}

// GetPlatformTrendSummaryRequest contains parameters for platform trends
type GetPlatformTrendSummaryRequest struct {
	Period string `json:"period"` // "24h", "7d", "30d", "90d"
}

// GetPlatformTrendSummaryResponse contains platform trend summary
type GetPlatformTrendSummaryResponse struct {
	Summary *PlatformTrendSummary `json:"summary"`
}

// GetPlatformTrendSummary retrieves platform-wide health trend summary
func (s *HealthTrendService) GetPlatformTrendSummary(ctx context.Context, req GetPlatformTrendSummaryRequest) (*GetPlatformTrendSummaryResponse, error) {
	s.logger.Info("Getting platform trend summary", "period", req.Period)

	window := s.parseInterval(req.Period)

	stats, err := s.store.PlatformTrendStats(ctx, window)
	if err != nil {
		s.logger.Error("Failed to get platform trend summary", "error", err)
		return nil, fmt.Errorf("failed to get platform trend summary: %w", err)
	}

	summary := &PlatformTrendSummary{
		Period:                 req.Period,
		TotalTenants:           stats.TotalTenants,
		AveragePlatformScore:   stats.AvgScore,
		PlatformScoreChange:    stats.AvgChange,
		PlatformTrendDirection: s.determineTrendDirection(stats.AvgChange),
		ImprovingTenants:       stats.Improving,
		StableTenants:          stats.Stable,
		DecliningTenants:       stats.Declining,
		HealthyTenants:         stats.Healthy,
		WarningTenants:         stats.Warning,
		CriticalTenants:        stats.Critical,
	}

	return &GetPlatformTrendSummaryResponse{
		Summary: summary,
	}, nil
}
