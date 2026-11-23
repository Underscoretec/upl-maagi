/**
 * Health Monitoring API Service
 * Handles tenant health scoring, analytics, and platform-wide health monitoring
 */

import { apiClient } from './apiClient'
import type { ApiResponse } from '@/types/api'

// ========================================
// Type Definitions
// ========================================

export interface HealthScore {
  overall_score: number
  performance_score: number
  resource_score: number
  activity_score: number
  security_score: number
  business_score: number
  calculated_at: string
  trend_direction?: 'improving' | 'stable' | 'declining'
  trend_strength?: 'strong' | 'moderate' | 'weak'
}

export interface TenantHealthScoreResponse {
  tenant_id: string
  tenant_name: string
  score: HealthScore
  status: 'healthy' | 'warning' | 'critical'
  last_updated: string
}

export interface PlatformHealthAggregate {
  total_tenants: number
  average_health_score: number
  healthy_tenants: number
  warning_tenants: number
  critical_tenants: number
  inactive_tenants: number
  top_performers: TenantHealthSummary[]
  at_risk_tenants: TenantHealthSummary[]
  calculated_at: string
}

export interface TenantHealthSummary {
  tenant_id: string
  tenant_name: string
  overall_score: number
  status: string
}

export interface HealthTrendDataPoint {
  timestamp: string
  overall_score: number
  performance_score: number
  resource_score: number
  activity_score: number
  security_score: number
  business_score: number
}

export interface HealthTrendAnalysis {
  trend_direction: 'improving' | 'stable' | 'declining'
  trend_strength: 'strong' | 'moderate' | 'weak'
  change_rate: number
  prediction_7d: number
  prediction_30d: number
}

export interface HealthTrendsResponse {
  tenant_id: string
  period: string
  data_points: HealthTrendDataPoint[]
  analysis: HealthTrendAnalysis
}

export interface DimensionalTrendData {
  dimension: string
  current_score: number
  trend: HealthTrendAnalysis
  data_points: number[]
}

export interface DimensionalTrendsResponse {
  tenant_id: string
  tenant_name: string
  period: string
  dimensions: DimensionalTrendData[]
}

export interface PlatformTrendSummary {
  period: string
  average_score: number
  trend_direction: string
  top_performers: TenantHealthSummary[]
  at_risk_tenants: TenantHealthSummary[]
  dimensional_averages: {
    performance: number
    resources: number
    activity: number
    security: number
    business: number
  }
}

export interface GrowthMetrics {
  tenant_growth: {
    new_tenants: number
    active_tenants: number
    growth_rate: number
  }
  user_growth: {
    new_users: number
    active_users: number
    growth_rate: number
  }
  property_growth: {
    new_properties: number
    total_properties: number
    growth_rate: number
  }
  activation_rates: {
    tenant_activation_rate: number
    user_activation_rate: number
    property_activation_rate: number
  }
}

export interface TenantDistribution {
  by_health_status: {
    healthy: number
    warning: number
    critical: number
    inactive: number
  }
  by_size: {
    small: number
    medium: number
    large: number
    enterprise: number
  }
  by_activity_level: {
    high: number
    medium: number
    low: number
    inactive: number
  }
}

export interface UsageStatistics {
  storage: {
    total_bytes: number
    average_per_tenant: number
    growth_rate: number
  }
  active_users: {
    daily_average: number
    monthly_average: number
    growth_rate: number
  }
  properties: {
    total_count: number
    average_per_tenant: number
    growth_rate: number
  }
  leases: {
    active_count: number
    average_per_tenant: number
    growth_rate: number
  }
  payments: {
    transaction_count: number
    average_per_tenant: number
    growth_rate: number
  }
}

export interface PlatformAnalyticsOverview {
  period: string
  growth_metrics?: GrowthMetrics
  tenant_distribution?: TenantDistribution
  usage_statistics?: UsageStatistics
  platform_trends?: PlatformTrendSummary
  partial_errors?: string[]
}

export interface CompareTenantHealthRequest {
  tenant_ids: string[]
  period?: string
}

export interface TenantComparisonData {
  tenant_id: string
  tenant_name: string
  current_score: number
  average_score: number
  trend_direction: string
  performance_rank: number
}

export interface CompareTenantHealthResponse {
  period: string
  tenants: TenantComparisonData[]
  platform_average: number
}

// ========================================
// API Methods
// ========================================

class HealthApiService {
  /**
   * Get tenant health score
   */
  async getTenantHealthScore(tenantId: string): Promise<TenantHealthScoreResponse> {
    const response = await apiClient.get<ApiResponse<TenantHealthScoreResponse>>(
      `/health/tenants/${tenantId}/score`
    )
    return response.data.data
  }

  /**
   * Calculate tenant health score
   */
  async calculateTenantHealthScore(tenantId: string): Promise<TenantHealthScoreResponse> {
    const response = await apiClient.post<ApiResponse<TenantHealthScoreResponse>>(
      `/health/tenants/${tenantId}/calculate`
    )
    return response.data.data
  }

  /**
   * Get platform health overview
   */
  async getPlatformHealthOverview(): Promise<PlatformHealthAggregate> {
    const response = await apiClient.get<ApiResponse<PlatformHealthAggregate>>(
      `/health/platform/overview`
    )
    return response.data.data
  }

  /**
   * Calculate platform health aggregate
   */
  async calculatePlatformHealthAggregate(): Promise<PlatformHealthAggregate> {
    const response = await apiClient.post<ApiResponse<PlatformHealthAggregate>>(
      `/health/platform/calculate`
    )
    return response.data.data
  }

  /**
   * Get health trends for a tenant
   */
  async getHealthTrends(tenantId: string, period: string = '7d'): Promise<HealthTrendsResponse> {
    const response = await apiClient.get<ApiResponse<HealthTrendsResponse>>(
      `/health/tenants/${tenantId}/trends`,
      { params: { period } }
    )
    return response.data.data
  }

  /**
   * Compare tenant health across multiple tenants
   */
  async compareTenantHealth(request: CompareTenantHealthRequest): Promise<CompareTenantHealthResponse> {
    const response = await apiClient.post<ApiResponse<CompareTenantHealthResponse>>(
      `/health/tenants/compare`,
      request
    )
    return response.data.data
  }

  /**
   * Get platform trend summary
   */
  async getPlatformTrendSummary(period: string = '30d'): Promise<PlatformTrendSummary> {
    const response = await apiClient.get<ApiResponse<PlatformTrendSummary>>(
      `/health/platform/trend-summary`,
      { params: { period } }
    )
    return response.data.data
  }

  /**
   * Get dimensional trends for a tenant
   */
  async getDimensionalTrends(tenantId: string, period: string = '30d'): Promise<DimensionalTrendsResponse> {
    const response = await apiClient.get<ApiResponse<DimensionalTrendsResponse>>(
      `/health/platform/dimensional-trends/${tenantId}`,
      { params: { period } }
    )
    return response.data.data
  }

  /**
   * Get growth metrics
   */
  async getGrowthMetrics(period: string = '30d'): Promise<GrowthMetrics> {
    const response = await apiClient.get<ApiResponse<GrowthMetrics>>(
      `/health/platform/growth-metrics`,
      { params: { period } }
    )
    return response.data.data
  }

  /**
   * Get tenant distribution
   */
  async getTenantDistribution(): Promise<TenantDistribution> {
    const response = await apiClient.get<ApiResponse<TenantDistribution>>(
      `/health/platform/tenant-distribution`
    )
    return response.data.data
  }

  /**
   * Get usage statistics
   */
  async getUsageStatistics(period: string = '30d'): Promise<UsageStatistics> {
    const response = await apiClient.get<ApiResponse<UsageStatistics>>(
      `/health/platform/usage-statistics`,
      { params: { period } }
    )
    return response.data.data
  }

  /**
   * Get comprehensive platform analytics overview
   */
  async getPlatformAnalyticsOverview(period: string = '30d'): Promise<PlatformAnalyticsOverview> {
    const response = await apiClient.get<ApiResponse<PlatformAnalyticsOverview>>(
      `/health/platform/analytics-overview`,
      { params: { period } }
    )
    return response.data.data
  }
}

// Export singleton instance
export const healthApi = new HealthApiService()
export default healthApi
