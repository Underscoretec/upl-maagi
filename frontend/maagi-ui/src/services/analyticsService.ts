import { apiClient } from './apiClient'
import type { Property } from '@/types/property'

export interface EngagementKPIStats {
  total: number
  byStatus: Record<string, number>
  byType: Record<string, number>
  byTypeAndStatus: Record<string, Record<string, number>>
  expiringSoon: number
  draftsCount: number
}

export interface AgencyFinancialStats {
  netBalance: { amount: number; currency: string }
  mtdIncome: { amount: number; currency: string }
  mtdExpenses: { amount: number; currency: string }
}

export interface DashboardStats {
  totalProperties: number
  activeRenters: number
  pendingApplications: number
  monthlyRevenue: string
  propertyOccupancyRate?: number
  rentCollectionRate?: number
  maintenanceRequests?: number
  maintenancePending?: number
  maintenanceInProgress?: number
  maintenanceCompleted?: number
  ownerCount?: number
  engagementStats?: EngagementKPIStats
  agencyFinancials?: AgencyFinancialStats
  arrearsCount?: number
  leaseCount?: number
}

export interface KPIDashboardResponse {
  owner_count: number
  property_count: number
  renter_count: number
  maintenance_count: {
    pending: number
    in_progress: number
    completed: number
  }
  revenue: {
    amount: number
    currency: string
  }
  engagement_stats?: {
    total: number
    by_status: Record<string, number>
    by_type: Record<string, number>
    by_type_and_status: Record<string, Record<string, number>>
    expiring_soon: number
    drafts_count: number
  }
  agency_financials?: {
    net_balance: { amount: number; currency: string }
    mtd_income: { amount: number; currency: string }
    mtd_expenses: { amount: number; currency: string }
  }
  arrears_count: number
  lease_count: number
  last_updated: string
}

export interface PropertyMetrics {
  totalProperties: number
  occupiedProperties: number
  vacantProperties: number
  maintenanceProperties: number
  occupancyRate: number
  averageRent: number
  totalRevenue: number
  totalExpenses: number
  netIncome: number
  averagePropertyValue: number
}

export interface RevenueData {
  month: string
  revenue: number
  expenses: number
  netIncome: number
}

export interface OccupancyTrend {
  month: string
  rate: number
  occupied: number
  total: number
}

export interface MaintenanceMetrics {
  totalRequests: number
  pendingRequests: number
  completedRequests: number
  averageResolutionTime: number // in days
  totalCost: number
  averageCostPerRequest: number
  topIssueCategories: {
    category: string
    count: number
    percentage: number
  }[]
}

export interface PropertyPerformance {
  propertyId: string
  propertyName: string
  occupancyRate: number
  monthlyRevenue: number
  monthlyExpenses: number
  roi: number // Return on Investment
  profitMargin: number
  maintenanceScore: number // 0-100
}

export interface FinancialSummary {
  period: string
  totalRevenue: number
  rentalIncome: number
  otherIncome: number
  totalExpenses: number
  maintenanceCosts: number
  utilities: number
  insurance: number
  propertyTax: number
  managementFees: number
  netOperatingIncome: number
  cashFlow: number
}

export class AnalyticsService {
  /**
   * Get real-time KPI dashboard metrics
   */
  static async getKPIDashboard(): Promise<KPIDashboardResponse> {
    const response = await apiClient.get('/reporting/kpi-dashboard')
    return response.data.data
  }

  /**
   * Get dashboard statistics (comprehensive analytics for agency dashboard)
   * Now uses the real-time KPI dashboard endpoint
   */
  static async getDashboardStats(): Promise<DashboardStats> {
    try {
      // Use the new KPI dashboard endpoint for real-time metrics
      const kpiData = await this.getKPIDashboard()

      // Format revenue with currency
      const formatRevenue = (amount: number, currency: string): string => {
        const formatter = new Intl.NumberFormat('en-US', {
          style: 'currency',
          currency: currency || 'XOF',
          minimumFractionDigits: 0,
          maximumFractionDigits: 0
        })
        return formatter.format(amount)
      }

      // Calculate total maintenance requests
      const totalMaintenanceRequests =
        (kpiData.maintenance_count?.pending || 0) +
        (kpiData.maintenance_count?.in_progress || 0) +
        (kpiData.maintenance_count?.completed || 0)

      // Map engagement stats if present
      const engagementStats: EngagementKPIStats | undefined = kpiData.engagement_stats
        ? {
            total: kpiData.engagement_stats.total,
            byStatus: kpiData.engagement_stats.by_status || {},
            byType: kpiData.engagement_stats.by_type || {},
            byTypeAndStatus: kpiData.engagement_stats.by_type_and_status || {},
            expiringSoon: kpiData.engagement_stats.expiring_soon,
            draftsCount: kpiData.engagement_stats.drafts_count
          }
        : undefined

      // Map agency financials if present
      const agencyFinancials: AgencyFinancialStats | undefined = kpiData.agency_financials
        ? {
            netBalance: kpiData.agency_financials.net_balance,
            mtdIncome: kpiData.agency_financials.mtd_income,
            mtdExpenses: kpiData.agency_financials.mtd_expenses
          }
        : undefined

      // Transform KPI response to dashboard stats format
      return {
        totalProperties: kpiData.property_count || 0,
        activeRenters: kpiData.renter_count || 0,
        pendingApplications: kpiData.maintenance_count?.pending || 0,
        monthlyRevenue: formatRevenue(kpiData.revenue?.amount || 0, kpiData.revenue?.currency || 'XOF'),
        propertyOccupancyRate: kpiData.property_count > 0
          ? Math.round((kpiData.renter_count / kpiData.property_count) * 100)
          : 0,
        rentCollectionRate: 0, // TODO: Add collection rate to KPI backend
        maintenanceRequests: totalMaintenanceRequests,
        maintenancePending: kpiData.maintenance_count?.pending || 0,
        maintenanceInProgress: kpiData.maintenance_count?.in_progress || 0,
        maintenanceCompleted: kpiData.maintenance_count?.completed || 0,
        ownerCount: kpiData.owner_count || 0,
        engagementStats,
        agencyFinancials,
        arrearsCount: kpiData.arrears_count || 0,
        leaseCount: kpiData.lease_count || 0
      }
    } catch (error) {
      console.error('Failed to fetch KPI dashboard:', error)

      // Fallback to comprehensive analytics if KPI endpoint fails
      try {
        const now = new Date()
        const startDate = new Date(now.getFullYear(), now.getMonth(), 1).toISOString().split('T')[0]
        const endDate = new Date(now.getFullYear(), now.getMonth() + 1, 0).toISOString().split('T')[0]

        const response = await apiClient.get('/analytics/comprehensive', {
          params: {
            start_date: startDate,
            end_date: endDate
          }
        })

        const data = response.data.data

        return {
          totalProperties: data.property_metrics?.total_properties || 0,
          activeRenters: data.rental_metrics?.active_leases || 0,
          pendingApplications: data.rental_metrics?.pending_leases || 0,
          monthlyRevenue: data.financial_metrics?.total_revenue?.formatted || '$0',
          propertyOccupancyRate: data.property_metrics?.occupancy_rate || 0,
          rentCollectionRate: data.financial_metrics?.collection_rate || 0,
          maintenanceRequests: data.maintenance_metrics?.total_requests || 0
        }
      } catch (fallbackError) {
        console.error('Fallback analytics also failed:', fallbackError)
        // Return default values if both APIs fail
        return {
          totalProperties: 0,
          activeRenters: 0,
          pendingApplications: 0,
          monthlyRevenue: '$0',
          propertyOccupancyRate: 0,
          rentCollectionRate: 0,
          maintenanceRequests: 0
        }
      }
    }
  }

  /**
   * Get property metrics overview
   */
  static async getPropertyMetrics(): Promise<PropertyMetrics> {
    try {
      const now = new Date()
      const startDate = new Date(now.getFullYear(), now.getMonth(), 1).toISOString().split('T')[0]
      const endDate = new Date(now.getFullYear(), now.getMonth() + 1, 0).toISOString().split('T')[0]

      const response = await apiClient.get('/analytics/property', {
        params: {
          start_date: startDate,
          end_date: endDate
        }
      })

      const data = response.data.data

      return {
        totalProperties: data.total_properties || 0,
        occupiedProperties: data.occupied_properties || 0,
        vacantProperties: data.vacant_properties || 0,
        maintenanceProperties: data.under_maintenance || 0,
        occupancyRate: data.occupancy_rate || 0,
        averageRent: data.average_rent?.amount || 0,
        totalRevenue: data.total_revenue?.amount || 0,
        totalExpenses: data.total_maintenance_cost?.amount || 0,
        netIncome: (data.total_revenue?.amount || 0) - (data.total_maintenance_cost?.amount || 0),
        averagePropertyValue: data.average_property_value?.amount || 0
      }
    } catch (error) {
      console.error('Failed to fetch property metrics from API:', error)
      // Fallback to mock data
      return {
        totalProperties: 24,
        occupiedProperties: 18,
        vacantProperties: 4,
        maintenanceProperties: 2,
        occupancyRate: 75,
        averageRent: 2500,
        totalRevenue: 45000,
        totalExpenses: 12000,
        netIncome: 33000,
        averagePropertyValue: 450000
      }
    }
  }

  /**
   * Get revenue trends over time
   */
  static async getRevenueTrends(period: 'monthly' | 'quarterly' | 'yearly' = 'monthly'): Promise<RevenueData[]> {
    // Mock data for the last 12 months
    const months = [
      'Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun',
      'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'
    ]
    
    return months.map(month => ({
      month,
      revenue: 40000 + Math.random() * 10000,
      expenses: 10000 + Math.random() * 5000,
      netIncome: 30000 + Math.random() * 5000
    }))
  }

  /**
   * Get occupancy trends
   */
  static async getOccupancyTrends(): Promise<OccupancyTrend[]> {
    const months = [
      'Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun',
      'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'
    ]
    
    return months.map(month => {
      const total = 24
      const occupied = 16 + Math.floor(Math.random() * 6)
      return {
        month,
        rate: (occupied / total) * 100,
        occupied,
        total
      }
    })
  }

  /**
   * Get maintenance metrics
   */
  static async getMaintenanceMetrics(): Promise<MaintenanceMetrics> {
    return {
      totalRequests: 156,
      pendingRequests: 8,
      completedRequests: 148,
      averageResolutionTime: 3.5,
      totalCost: 28500,
      averageCostPerRequest: 182.69,
      topIssueCategories: [
        { category: 'Plumbing', count: 45, percentage: 28.8 },
        { category: 'Electrical', count: 38, percentage: 24.4 },
        { category: 'HVAC', count: 32, percentage: 20.5 },
        { category: 'Appliances', count: 24, percentage: 15.4 },
        { category: 'Other', count: 17, percentage: 10.9 }
      ]
    }
  }

  /**
   * Get individual property performance
   */
  static async getPropertyPerformance(): Promise<PropertyPerformance[]> {
    const properties = [
      'Sunset Apartments A',
      'Riverside Complex B',
      'Downtown Lofts',
      'Garden Estates',
      'Park View Residences'
    ]

    return properties.map((name, index) => ({
      propertyId: `prop-${index + 1}`,
      propertyName: name,
      occupancyRate: 70 + Math.random() * 30,
      monthlyRevenue: 8000 + Math.random() * 4000,
      monthlyExpenses: 2000 + Math.random() * 1000,
      roi: 8 + Math.random() * 4,
      profitMargin: 65 + Math.random() * 20,
      maintenanceScore: 70 + Math.random() * 25
    }))
  }

  /**
   * Get financial summary
   */
  static async getFinancialSummary(period: string = 'current'): Promise<FinancialSummary> {
    return {
      period,
      totalRevenue: 52000,
      rentalIncome: 48000,
      otherIncome: 4000,
      totalExpenses: 18500,
      maintenanceCosts: 5500,
      utilities: 3200,
      insurance: 2800,
      propertyTax: 4200,
      managementFees: 2800,
      netOperatingIncome: 33500,
      cashFlow: 28500
    }
  }

  /**
   * Export analytics data
   */
  static async exportAnalytics(format: 'csv' | 'pdf' | 'excel', data: any): Promise<void> {
    // In a real app, this would generate and download the file
    console.log(`Exporting analytics in ${format} format`, data)
    
    // Mock implementation
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `analytics-${Date.now()}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  /**
   * Calculate ROI for a property
   */
  static calculateROI(propertyValue: number, annualIncome: number, annualExpenses: number): number {
    const netIncome = annualIncome - annualExpenses
    return (netIncome / propertyValue) * 100
  }

  /**
   * Calculate cap rate
   */
  static calculateCapRate(netOperatingIncome: number, propertyValue: number): number {
    return (netOperatingIncome / propertyValue) * 100
  }

  /**
   * Get property value trends
   */
  static async getPropertyValueTrends(): Promise<{
    month: string
    averageValue: number
    medianValue: number
  }[]> {
    const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun']
    const baseValue = 450000
    
    return months.map((month, index) => ({
      month,
      averageValue: baseValue + (index * 2000) + Math.random() * 5000,
      medianValue: baseValue + (index * 1800) + Math.random() * 4000
    }))
  }
}