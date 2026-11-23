package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// PlatformAnalyticsService provides platform-wide analytics and insights. DB access
// is behind the PlatformAnalyticsStore port (pgx repository in infrastructure), so
// this application-layer service imports no DB driver.
type PlatformAnalyticsService struct {
	store       PlatformAnalyticsStore
	redisClient *redis.Client
	logger      *slog.Logger
	cacheTTL    time.Duration
}

// NewPlatformAnalyticsService creates a new platform analytics service.
func NewPlatformAnalyticsService(
	store PlatformAnalyticsStore,
	redisClient *redis.Client,
	logger *slog.Logger,
) *PlatformAnalyticsService {
	return &PlatformAnalyticsService{
		store:       store,
		redisClient: redisClient,
		logger:      logger,
		cacheTTL:    15 * time.Minute, // Cache analytics for 15 minutes
	}
}

// GrowthMetrics represents platform growth statistics
type GrowthMetrics struct {
	Period              string  `json:"period"`
	TotalTenants        int     `json:"total_tenants"`
	NewTenants          int     `json:"new_tenants"`
	ChurnedTenants      int     `json:"churned_tenants"`
	GrowthRate          float64 `json:"growth_rate"`
	NetGrowth           int     `json:"net_growth"`
	ActiveTenants       int     `json:"active_tenants"`
	InactiveTenants     int     `json:"inactive_tenants"`
	ActivationRate      float64 `json:"activation_rate"`
	TotalUsers          int     `json:"total_users"`
	NewUsers            int     `json:"new_users"`
	ActiveUsers         int     `json:"active_users"`
	UserGrowthRate      float64 `json:"user_growth_rate"`
	AvgUsersPerTenant   float64 `json:"avg_users_per_tenant"`
	TotalProperties     int     `json:"total_properties"`
	NewProperties       int     `json:"new_properties"`
	PropertyGrowthRate  float64 `json:"property_growth_rate"`
	AvgPropertiesPerTenant float64 `json:"avg_properties_per_tenant"`
}

// GetGrowthMetricsRequest contains parameters for growth metrics
type GetGrowthMetricsRequest struct {
	Period string `json:"period"` // "24h", "7d", "30d", "90d"
}

// GetGrowthMetricsResponse contains growth metrics data
type GetGrowthMetricsResponse struct {
	Metrics *GrowthMetrics `json:"metrics"`
}

// GetGrowthMetrics retrieves platform growth statistics
func (s *PlatformAnalyticsService) GetGrowthMetrics(ctx context.Context, req GetGrowthMetricsRequest) (*GetGrowthMetricsResponse, error) {
	s.logger.Info("Getting growth metrics", "period", req.Period)

	// Check cache first
	cacheKey := fmt.Sprintf("analytics:growth:%s", req.Period)
	if s.redisClient != nil {
		cached, err := s.redisClient.Get(ctx, cacheKey).Result()
		if err == nil && cached != "" {
			var metrics GrowthMetrics
			if json.Unmarshal([]byte(cached), &metrics) == nil {
				s.logger.Debug("Returning cached growth metrics")
				return &GetGrowthMetricsResponse{Metrics: &metrics}, nil
			}
		}
	}

	interval := s.parseInterval(req.Period)
	periodStart := time.Now().Add(-interval)

	// Query tenant growth (cross-tenant via the store).
	tg, err := s.store.TenantGrowth(ctx, periodStart)
	if err != nil {
		s.logger.Error("Failed to query tenant growth", "error", err)
		return nil, fmt.Errorf("failed to query tenant growth: %w", err)
	}
	currentTotal, newTenants, churnedTenants, activeTenants, previousTotal :=
		tg.CurrentTotal, tg.NewCount, tg.ChurnedCount, tg.ActiveCount, tg.PreviousTotal

	// Calculate growth rate
	growthRate := 0.0
	if previousTotal > 0 {
		growthRate = (float64(newTenants-churnedTenants) / float64(previousTotal)) * 100
	}

	activationRate := 0.0
	if currentTotal > 0 {
		activationRate = (float64(activeTenants) / float64(currentTotal)) * 100
	}

	// Query user growth (cross-tenant via the store).
	ug, err := s.store.UserGrowth(ctx, periodStart)
	if err != nil {
		s.logger.Error("Failed to query user growth", "error", err)
		return nil, fmt.Errorf("failed to query user growth: %w", err)
	}
	totalUsers, newUsers, activeUsers, previousUsers :=
		ug.CurrentTotal, ug.NewCount, ug.ActiveCount, ug.PreviousTotal

	userGrowthRate := 0.0
	if previousUsers > 0 {
		userGrowthRate = (float64(newUsers) / float64(previousUsers)) * 100
	}

	avgUsersPerTenant := 0.0
	if currentTotal > 0 {
		avgUsersPerTenant = float64(totalUsers) / float64(currentTotal)
	}

	// Query property growth (cross-tenant via the store).
	pg, err := s.store.PropertyGrowth(ctx, periodStart)
	if err != nil {
		s.logger.Error("Failed to query property growth", "error", err)
		return nil, fmt.Errorf("failed to query property growth: %w", err)
	}
	totalProperties, newProperties, previousProperties := pg.CurrentTotal, pg.NewCount, pg.PreviousTotal

	propertyGrowthRate := 0.0
	if previousProperties > 0 {
		propertyGrowthRate = (float64(newProperties) / float64(previousProperties)) * 100
	}

	avgPropertiesPerTenant := 0.0
	if currentTotal > 0 {
		avgPropertiesPerTenant = float64(totalProperties) / float64(currentTotal)
	}

	metrics := &GrowthMetrics{
		Period:                 req.Period,
		TotalTenants:           currentTotal,
		NewTenants:             newTenants,
		ChurnedTenants:         churnedTenants,
		GrowthRate:             growthRate,
		NetGrowth:              newTenants - churnedTenants,
		ActiveTenants:          activeTenants,
		InactiveTenants:        currentTotal - activeTenants,
		ActivationRate:         activationRate,
		TotalUsers:             totalUsers,
		NewUsers:               newUsers,
		ActiveUsers:            activeUsers,
		UserGrowthRate:         userGrowthRate,
		AvgUsersPerTenant:      avgUsersPerTenant,
		TotalProperties:        totalProperties,
		NewProperties:          newProperties,
		PropertyGrowthRate:     propertyGrowthRate,
		AvgPropertiesPerTenant: avgPropertiesPerTenant,
	}

	// Cache the results
	if s.redisClient != nil {
		if data, err := json.Marshal(metrics); err == nil {
			s.redisClient.Set(ctx, cacheKey, data, s.cacheTTL)
		}
	}

	return &GetGrowthMetricsResponse{Metrics: metrics}, nil
}

// TenantDistribution represents distribution of tenants by various categories
type TenantDistribution struct {
	ByHealthStatus map[string]int `json:"by_health_status"`
	ByPlan         map[string]int `json:"by_plan"`
	ByRegion       map[string]int `json:"by_region"`
	BySize         struct {
		Small  int `json:"small"`  // < 10 users
		Medium int `json:"medium"` // 10-50 users
		Large  int `json:"large"`  // > 50 users
	} `json:"by_size"`
	ByActivity struct {
		VeryActive   int `json:"very_active"`   // Active in last 24h
		Active       int `json:"active"`        // Active in last 7d
		Inactive     int `json:"inactive"`      // No activity in 30d
		Dormant      int `json:"dormant"`       // No activity in 90d
	} `json:"by_activity"`
}

// GetTenantDistributionRequest contains parameters for distribution analysis
type GetTenantDistributionRequest struct {
	// No parameters needed - returns current distribution
}

// GetTenantDistributionResponse contains distribution data
type GetTenantDistributionResponse struct {
	Distribution *TenantDistribution `json:"distribution"`
}

// GetTenantDistribution retrieves tenant distribution across categories
func (s *PlatformAnalyticsService) GetTenantDistribution(ctx context.Context, req GetTenantDistributionRequest) (*GetTenantDistributionResponse, error) {
	s.logger.Info("Getting tenant distribution")

	// Check cache
	cacheKey := "analytics:distribution:current"
	if s.redisClient != nil {
		cached, err := s.redisClient.Get(ctx, cacheKey).Result()
		if err == nil && cached != "" {
			var distribution TenantDistribution
			if json.Unmarshal([]byte(cached), &distribution) == nil {
				s.logger.Debug("Returning cached distribution")
				return &GetTenantDistributionResponse{Distribution: &distribution}, nil
			}
		}
	}

	distribution := &TenantDistribution{
		ByHealthStatus: make(map[string]int),
		ByPlan:         make(map[string]int),
		ByRegion:       make(map[string]int),
	}

	// Health status distribution (cross-tenant via the store).
	if m, err := s.store.HealthStatusDistribution(ctx); err != nil {
		s.logger.Error("Failed to query health distribution", "error", err)
	} else {
		distribution.ByHealthStatus = m
	}

	// Size distribution.
	if m, err := s.store.SizeDistribution(ctx); err != nil {
		s.logger.Error("Failed to query size distribution", "error", err)
	} else {
		distribution.BySize.Small = m["small"]
		distribution.BySize.Medium = m["medium"]
		distribution.BySize.Large = m["large"]
	}

	// Activity distribution.
	if m, err := s.store.ActivityDistribution(ctx); err != nil {
		s.logger.Error("Failed to query activity distribution", "error", err)
	} else {
		distribution.ByActivity.VeryActive = m["very_active"]
		distribution.ByActivity.Active = m["active"]
		distribution.ByActivity.Inactive = m["inactive"]
		distribution.ByActivity.Dormant = m["dormant"]
	}

	// Cache the results
	if s.redisClient != nil {
		if data, err := json.Marshal(distribution); err == nil {
			s.redisClient.Set(ctx, cacheKey, data, s.cacheTTL)
		}
	}

	return &GetTenantDistributionResponse{Distribution: distribution}, nil
}

// UsageStatistics represents platform usage metrics
type UsageStatistics struct {
	Period                string  `json:"period"`
	TotalAPICallsCount    int64   `json:"total_api_calls"`
	AvgAPICallsPerTenant  float64 `json:"avg_api_calls_per_tenant"`
	TotalStorageUsed      int64   `json:"total_storage_used_bytes"`
	AvgStoragePerTenant   float64 `json:"avg_storage_per_tenant_bytes"`
	TotalActiveUsers      int     `json:"total_active_users"`
	AvgActiveUsersPerTenant float64 `json:"avg_active_users_per_tenant"`
	TotalProperties       int     `json:"total_properties"`
	TotalLeases           int     `json:"total_leases"`
	TotalMaintenanceRequests int  `json:"total_maintenance_requests"`
	TotalPayments         int     `json:"total_payments"`
}

// GetUsageStatisticsRequest contains parameters for usage stats
type GetUsageStatisticsRequest struct {
	Period string `json:"period"` // "24h", "7d", "30d", "90d"
}

// GetUsageStatisticsResponse contains usage statistics
type GetUsageStatisticsResponse struct {
	Statistics *UsageStatistics `json:"statistics"`
}

// GetUsageStatistics retrieves platform usage statistics
func (s *PlatformAnalyticsService) GetUsageStatistics(ctx context.Context, req GetUsageStatisticsRequest) (*GetUsageStatisticsResponse, error) {
	s.logger.Info("Getting usage statistics", "period", req.Period)

	// Check cache
	cacheKey := fmt.Sprintf("analytics:usage:%s", req.Period)
	if s.redisClient != nil {
		cached, err := s.redisClient.Get(ctx, cacheKey).Result()
		if err == nil && cached != "" {
			var stats UsageStatistics
			if json.Unmarshal([]byte(cached), &stats) == nil {
				s.logger.Debug("Returning cached usage statistics")
				return &GetUsageStatisticsResponse{Statistics: &stats}, nil
			}
		}
	}

	interval := s.parseInterval(req.Period)
	periodStart := time.Now().Add(-interval)

	// Query usage statistics (cross-tenant via the store).
	uc, err := s.store.UsageStats(ctx, periodStart)
	if err != nil {
		s.logger.Error("Failed to query usage statistics", "error", err)
		return nil, fmt.Errorf("failed to query usage statistics: %w", err)
	}
	tenantCount, totalStorage, avgStorage, activeUsers, properties, leases, maintenance, payments :=
		uc.TenantCount, uc.TotalStorage, uc.AvgStorage, uc.ActiveUsers, uc.Properties, uc.Leases, uc.Maintenance, uc.Payments

	avgActiveUsers := 0.0
	if tenantCount > 0 {
		avgActiveUsers = float64(activeUsers) / float64(tenantCount)
	}

	stats := &UsageStatistics{
		Period:                      req.Period,
		TotalAPICallsCount:          0, // Would need API call tracking
		AvgAPICallsPerTenant:        0,
		TotalStorageUsed:            totalStorage,
		AvgStoragePerTenant:         float64(avgStorage),
		TotalActiveUsers:            int(activeUsers),
		AvgActiveUsersPerTenant:     avgActiveUsers,
		TotalProperties:             int(properties),
		TotalLeases:                 int(leases),
		TotalMaintenanceRequests:    int(maintenance),
		TotalPayments:               int(payments),
	}

	// Cache the results
	if s.redisClient != nil {
		if data, err := json.Marshal(stats); err == nil {
			s.redisClient.Set(ctx, cacheKey, data, s.cacheTTL)
		}
	}

	return &GetUsageStatisticsResponse{Statistics: stats}, nil
}

// Helper functions

func (s *PlatformAnalyticsService) parseInterval(period string) time.Duration {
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
