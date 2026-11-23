import type { AxiosInstance } from 'axios'
interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}
import { apiClient } from './apiClient'

export interface DashboardInsights {
  revenueThisWeek: number
  newListings: number
  conversionRate: number
  revenueChange?: number
  listingsChange?: number
  conversionChange?: number
  timeRange: 'week' | 'month' | 'year'
  chartData?: {
    categories: string[]
    series: number[]
  }
}

interface CachedRentalPayment {
  amount: number
  date: Date
  status: string
}

class InsightsApiService {
  private client: AxiosInstance
  /** Cached rental payments to avoid repeated pagination across stats + time-series calls */
  private rentalPaymentsCache: CachedRentalPayment[] | null = null
  private rentalPaymentsCachePromise: Promise<CachedRentalPayment[]> | null = null

  constructor() {
    this.client = apiClient
  }

  /** Fetch rental payments once and cache for both revenue stats and time-series derivation. */
  private async getCachedRentalPayments(): Promise<CachedRentalPayment[]> {
    if (this.rentalPaymentsCache) return this.rentalPaymentsCache
    if (this.rentalPaymentsCachePromise) return this.rentalPaymentsCachePromise

    this.rentalPaymentsCachePromise = this.fetchRentalPayments()
    this.rentalPaymentsCache = await this.rentalPaymentsCachePromise
    this.rentalPaymentsCachePromise = null

    // Expire cache after 60s so subsequent navigations get fresh data
    setTimeout(() => { this.rentalPaymentsCache = null }, 60_000)
    return this.rentalPaymentsCache
  }

  private async fetchRentalPayments(): Promise<CachedRentalPayment[]> {
    const results: CachedRentalPayment[] = []
    try {
      const pageSize = 100
      const maxPages = 3 // Cap at 300 records — this is a fallback, not the primary data source
      let page = 1
      let totalFetched = 0
      let totalCount = 1
      while (totalFetched < totalCount && page <= maxPages) {
        const res = await this.client.get('/rental/payments', {
          params: { page, page_size: pageSize },
        })
        const raw = res.data?.data
        const payments = Array.isArray(raw) ? raw : (raw?.payments ?? [])
        totalCount = typeof raw?.total === 'number' ? raw.total : payments.length
        totalFetched += payments.length
        for (const p of payments) {
          const status = (p.status || '').toLowerCase()
          if (status !== 'paid' && status !== 'partial' && status !== 'pending') continue
          // For pending payments, use the full amount; for paid/partial, use amount_paid
          const rawAmount = status === 'pending' ? (p.amount ?? p.total_amount ?? p.amount_due) : p.amount_paid
          const amount = typeof rawAmount === 'number' ? rawAmount : rawAmount?.amount ?? 0
          if (amount <= 0) continue
          const dateStr = p.updated_at || p.paid_at || p.created_at
          if (!dateStr) continue
          results.push({ amount: Number(amount), date: new Date(dateStr), status })
        }
        if (payments.length < pageSize) break
        page += 1
      }
    } catch (e) {
      console.warn('Rental payments fetch failed:', e)
    }
    return results
  }

  async getInsights(timeRange: 'week' | 'month' | 'year' = 'week'): Promise<DashboardInsights> {
    try {
      // Calculate date ranges
      const now = new Date()
      const currentStart = new Date()
      const currentEnd = new Date(now)
      const previousStart = new Date()
      const previousEnd = new Date()

      if (timeRange === 'week') {
        currentStart.setDate(now.getDate() - 7)
        previousStart.setDate(now.getDate() - 14)
        previousEnd.setDate(now.getDate() - 7)
      } else if (timeRange === 'month') {
        currentStart.setMonth(now.getMonth() - 1)
        previousStart.setMonth(now.getMonth() - 2)
        previousEnd.setMonth(now.getMonth() - 1)
      } else {
        currentStart.setFullYear(now.getFullYear() - 1)
        previousStart.setFullYear(now.getFullYear() - 2)
        previousEnd.setFullYear(now.getFullYear() - 1)
      }

      // Fetch current period data
      const [currentRevenue, currentListings, currentConversion] = await Promise.all([
        this.getRevenueForPeriod(currentStart, currentEnd),
        this.getNewListingsForPeriod(currentStart, currentEnd),
        this.getConversionRate(),
      ])

      // Fetch previous period data for comparison
      const [previousRevenue, previousListings, previousConversion] = await Promise.all([
        this.getRevenueForPeriod(previousStart, previousEnd),
        this.getNewListingsForPeriod(previousStart, previousEnd),
        this.getConversionRate(previousStart, previousEnd),
      ])

      // Calculate changes
      const revenueChange = this.calculateChange(currentRevenue, previousRevenue)
      const listingsChange = this.calculateChange(currentListings, previousListings)
      const conversionChange = this.calculateChange(currentConversion, previousConversion)

      // Fetch chart data (monthly/weekly breakdown)
      const chartData = await this.getChartData(timeRange)

      return {
        revenueThisWeek: Math.round(currentRevenue),
        newListings: currentListings,
        conversionRate: Math.round(currentConversion),
        revenueChange,
        listingsChange,
        conversionChange,
        timeRange,
        chartData,
      }
    } catch (error: any) {
      console.error('Failed to fetch insights:', error)
      return {
        revenueThisWeek: 0,
        newListings: 0,
        conversionRate: 0,
        timeRange,
      }
    }
  }

  /**
   * Derive revenue from rental payments (sum of amount_paid for paid/partial in date range).
   * Keeps dashboard in sync when stats/KPI return 0 but payments have collected amounts.
   * Backend list does not filter by status, so we paginate and filter client-side.
   * Data assurance: This is a best-effort fallback. For a single source of truth and no flakiness,
   * the backend should derive revenue stats and KPI revenue from the same rental-payment data
   * (e.g. aggregate amount_paid for status paid/partial) so stats and payments are always in sync.
   */
  async getRevenueFromRentalPayments(from: Date, to: Date): Promise<number> {
    const payments = await this.getCachedRentalPayments()
    const fromTime = from.getTime()
    const toTime = to.getTime()
    let sum = 0
    for (const p of payments) {
      const t = p.date.getTime()
      if (t >= fromTime && t <= toTime) sum += p.amount
    }
    return sum
  }

  private async getRevenueForPeriod(startDate: Date, endDate: Date): Promise<number> {
    try {
      const response = await this.client.get('/revenue/stats', {
        params: {
          from_date: startDate.toISOString().split('T')[0],
          to_date: endDate.toISOString().split('T')[0],
        },
      })
      const revenue = response.data?.data?.total_revenue ?? 0
      if (revenue > 0) return revenue
      return await this.getRevenueFromRentalPayments(startDate, endDate)
    } catch (error) {
      console.warn('Revenue stats not available, using rental payments:', error)
    }

    return await this.getRevenueFromRentalPayments(startDate, endDate)
  }

  private async getNewListingsForPeriod(startDate: Date, endDate: Date): Promise<number> {
    try {
      const response = await this.client.get('/properties', {
        params: { limit: 1000, offset: 0 },
      })

      const properties = response.data?.data?.properties || response.data?.data || []
      return properties.filter((prop: any) => {
        const createdDate = new Date(prop.created_at)
        return createdDate >= startDate && createdDate <= endDate
      }).length
    } catch (error) {
      console.error('Failed to fetch properties:', error)
      return 0
    }
  }

  private async getConversionRate(startDate?: Date, endDate?: Date): Promise<number> {
    try {
      const response = await this.client.get('/properties', {
        params: { limit: 1000, offset: 0 },
      })

      const properties = response.data?.data?.properties || response.data?.data || []

      // Filter by date range if provided
      let filteredProperties = properties
      if (startDate && endDate) {
        filteredProperties = properties.filter((prop: any) => {
          const createdDate = new Date(prop.created_at)
          return createdDate >= startDate && createdDate <= endDate
        })
      }

      const totalProperties = filteredProperties.length
      if (totalProperties === 0) return 0

      const rentedProperties = filteredProperties.filter(
        (prop: any) => prop.property_status === 'rented' || prop.property_status === 'occupied',
      ).length

      return (rentedProperties / totalProperties) * 100
    } catch (error) {
      console.error('Failed to calculate conversion rate:', error)
      return 0
    }
  }

  private calculateChange(current: number, previous: number): number {
    if (previous === 0) {
      return current > 0 ? 100 : 0
    }
    return Math.round(((current - previous) / previous) * 100)
  }

  private async getChartData(
    timeRange: 'week' | 'month' | 'year',
  ): Promise<{ categories: string[]; series: number[] }> {
    // This simulates time-series data fetching. In a real backend, this should be a dedicated endpoint
    // like /analytics/timeseries?metric=revenue&interval=month

    // For now, we will try to construct it from multiple calls or return simulated distribution based on the total
    // To confirm accuracy as requested, we really need a backend endpoint for this.
    // If unavailable, we'll implement a best-effort distribution or return 0s if no data.

    const categories: string[] = []
    const series: number[] = []

    const now = new Date()
    const points = timeRange === 'year' ? 12 : timeRange === 'month' ? 30 : 7

    // Generate labels
    for (let i = points - 1; i >= 0; i--) {
      const d = new Date()
      if (timeRange === 'year') {
        d.setMonth(now.getMonth() - i)
        categories.push(`${String(d.getMonth() + 1).padStart(2, '0')}/${d.getFullYear()}`)
      } else if (timeRange === 'month') {
        d.setDate(now.getDate() - i)
        // Show day only every 5 days for clarity on x-axis
        categories.push(d.getDate().toString())
      } else {
        d.setDate(now.getDate() - i)
        categories.push(d.toLocaleString('default', { weekday: 'short' }))
      }
    }

    // Since we don't have a granular historical endpoint yet, we'll return 0s for now
    // to reflect "Accuracy" over "Mocking".
    // A future update should implement `await this.getRevenueForPeriod(start, end)` in a loop
    // or call a new backend endpoint.

    return { categories, series: new Array(points).fill(0) }
  }

  /** Revenue stats for a period (backend: GET /revenue/stats, params from_date, to_date). When total_revenue is 0, falls back to sum of rental payments (paid/partial). */
  async getRevenueStats(from?: Date, to?: Date): Promise<RevenueStats | null> {
    const toDate = to ?? new Date()
    const fromDate = from ?? new Date(toDate.getTime() - 30 * 24 * 60 * 60 * 1000)
    try {
      const response = await this.client.get<ApiResponse<RevenueStats>>('/revenue/stats', {
        params: {
          from_date: fromDate.toISOString().split('T')[0],
          to_date: toDate.toISOString().split('T')[0],
        },
      })
      const stats = response.data?.data ?? null
      if (stats && (stats.total_revenue ?? 0) === 0) {
        const derived = await this.getRevenueFromRentalPayments(fromDate, toDate)
        if (derived > 0) {
          return { ...stats, total_revenue: derived }
        }
      }
      return stats
    } catch (e) {
      console.warn('Revenue stats not available, trying payments fallback:', e)
      const derived = await this.getRevenueFromRentalPayments(fromDate, toDate)
      if (derived > 0) {
        return {
          total_revenue: derived,
          revenue_growth: undefined,
          period: `${fromDate.toISOString().split('T')[0]} to ${toDate.toISOString().split('T')[0]}`,
          currency: 'XOF',
        }
      }
      return null
    }
  }

  /** KPI dashboard: properties, renters, maintenance, revenue, unit stats (backend: GET /reporting/kpi-dashboard) */
  async getKpiDashboard(): Promise<KpiDashboard | null> {
    try {
      const response = await this.client.get<ApiResponse<KpiDashboard>>('/reporting/kpi-dashboard')
      return response.data?.data ?? null
    } catch (e) {
      console.warn('KPI dashboard not available:', e)
      return null
    }
  }

  /**
   * Build revenue time-series from rental payments (paid/partial) grouped by period.
   * Used as fallback when GET /revenue/time-series returns empty or all zeros.
   */
  async getRevenueTimeSeriesFromPayments(
    from: Date,
    to: Date,
    interval: 'day' | 'week' | 'month' | 'quarter',
  ): Promise<RevenueTimeSeriesPoint[]> {
    const payments = await this.getCachedRentalPayments()
    const fromTime = from.getTime()
    const toTime = to.getTime()
    const buckets = new Map<string, number>()

    const getPeriodKey = (date: Date): string => {
      const y = date.getFullYear()
      const m = date.getMonth()
      const d = date.getDate()
      if (interval === 'month') return `${y}-${String(m + 1).padStart(2, '0')}`
      if (interval === 'quarter') return `${y}-Q${Math.floor(m / 3) + 1}`
      if (interval === 'day') return `${y}-${String(m + 1).padStart(2, '0')}-${String(d).padStart(2, '0')}`
      const weekStart = new Date(date)
      const day = date.getDay()
      const diff = date.getDate() - day + (day === 0 ? -6 : 1)
      weekStart.setDate(diff)
      return weekStart.toISOString().slice(0, 10)
    }

    for (const p of payments) {
      const t = p.date.getTime()
      if (t < fromTime || t > toTime) continue
      const key = getPeriodKey(p.date)
      buckets.set(key, (buckets.get(key) ?? 0) + p.amount)
    }

    return Array.from(buckets.entries())
      .map(([period, amount]) => ({ period, amount }))
      .sort((a, b) => a.period.localeCompare(b.period))
  }

  /** Revenue time-series for charts (backend: GET /revenue/time-series). Falls back to rental payments when API returns empty or all zeros. */
  async getRevenueTimeSeries(
    from?: Date,
    to?: Date,
    interval: 'day' | 'week' | 'month' | 'quarter' = 'month',
  ): Promise<RevenueTimeSeriesPoint[]> {
    const toDate = to ?? new Date()
    const fromDate = from ?? new Date(toDate.getTime() - 90 * 24 * 60 * 60 * 1000)
    try {
      const response = await this.client.get<ApiResponse<RevenueTimeSeriesPoint[]>>('/revenue/time-series', {
        params: {
          from_date: fromDate.toISOString().split('T')[0],
          to_date: toDate.toISOString().split('T')[0],
          interval,
        },
      })
      const series = response.data?.data ?? []
      const hasData = series.length > 0 && series.some((d) => d.amount > 0)
      if (hasData) return series
      return await this.getRevenueTimeSeriesFromPayments(fromDate, toDate, interval)
    } catch (e) {
      console.warn('Revenue time-series not available, using payments fallback:', e)
      return await this.getRevenueTimeSeriesFromPayments(fromDate, toDate, interval)
    }
  }
}

export interface RevenueStats {
  tenant_id?: string
  period?: string
  total_revenue?: number
  revenue_growth?: number
  by_category?: Record<string, number>
  by_source?: Record<string, number>
  monthly_revenue?: { month: string; amount: number; count?: number }[]
  currency?: string
}

export interface KpiDashboard {
  owner_count?: number
  active_owner_count?: number
  inactive_owner_count?: number
  property_count?: number
  /** Properties that have at least one active/pending lease (from GET /reporting/kpi-dashboard) */
  properties_with_leases?: number
  properties_vacant?: number
  /** Optional: counts by property status (available, rented, sold, under_construction, maintenance). When present, dashboard uses these for the status breakdown. */
  property_status_breakdown?: Record<string, number>
  renter_count?: number
  /** Leases with status active or pending (use this for "Active leases" card; listLeases total includes draft/terminated) */
  lease_count?: number
  arrears_count?: number
  maintenance_count?: Record<string, number>
  revenue?: { amount: number; currency: string }
  agency_financials?: {
    mtd_income?: { amount: number; currency: string }
    mtd_expenses?: { amount: number; currency: string }
    net_balance?: { amount: number; currency: string }
  }
  unit_stats?: {
    total_units?: number
    occupied_units?: number
    vacant_units?: number
    maintenance_units?: number
    occupancy_rate?: number
    /** Optional: counts by unit status (rented, available, owner_occupied, maintenance, renovation, reserved, inactive). When present, dashboard uses these for the unit status breakdown. */
    unit_status_breakdown?: Record<string, number>
  }
  engagement_stats?: {
    total?: number
    by_type?: Record<string, number>
    by_status?: Record<string, number>
    by_type_and_status?: Record<string, Record<string, number>>
    expiring_soon?: number
    drafts_count?: number
  }
  last_updated?: string
}

export interface RevenueTimeSeriesPoint {
  period: string
  amount: number
  growth_rate?: number
  prev_amount?: number
}

export const insightsApi = new InsightsApiService()
