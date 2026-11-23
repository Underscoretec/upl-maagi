import { createApiClient, handleApiResponse, buildQueryParams, uploadFiles, type MAAGIApiError } from './apiClient'
import { getDefaultCurrency } from '@/utils/currency'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'
import type {
  Revenue,
  RevenueSource,
  RevenueCategory,
  CreateRevenueRequest,
  FinancialFilters,
  FinancialReport
} from '@/types/financial'

export interface RevenueListResponse {
  revenues: Revenue[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

export interface RevenueStatistics {
  totalRevenue: number
  monthlyRevenue: number
  yearlyRevenue: number
  averageMonthlyRevenue: number
  revenueGrowth: number
  bySource: Record<RevenueSource, { amount: number; count: number; percentage: number }>
  byCategory: Record<RevenueCategory, { amount: number; count: number; percentage: number }>
  monthlyTrends: Array<{
    month: string
    amount: number
    count: number
    growthRate: number
  }>
  topProperties: Array<{
    propertyId: string
    propertyName: string
    totalRevenue: number
    monthlyAverage: number
  }>
  recurringRevenue: number
  oneTimeRevenue: number
}

export interface RevenueProjection {
  currentMonthProjection: number
  nextMonthProjection: number
  quarterProjection: number
  yearProjection: number
  projectionMethod: 'linear' | 'seasonal' | 'historical'
  confidence: number
  factors: string[]
}

class RevenueApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Get revenues with filtering and pagination
   */
  async getRevenues(filters?: FinancialFilters): Promise<RevenueListResponse> {
    try {
      const queryParams = buildQueryParams(filters || {})
      const response = await this.client.get<ApiResponse<PaginatedResponse<Revenue>>>(
        `/revenues?${queryParams}`
      )
      const data = handleApiResponse(response)
      
      return {
        revenues: data.data,
        total: data.meta?.total || 0,
        page: data.meta?.page || 1,
        limit: data.meta?.limit || 10,
        hasMore: data.meta?.hasNext || false
      }
    } catch (error: any) {
      console.warn('Revenues API call failed, returning mock data for demo:', error.message)
      return this.getMockRevenues(filters)
    }
  }

  /**
   * Get a single revenue record by ID
   */
  async getRevenue(id: string): Promise<Revenue> {
    try {
      const response = await this.client.get<ApiResponse<Revenue>>(`/revenues/${id}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Revenue API call failed, returning mock data for demo:', error.message)
      return this.getMockRevenue(id)
    }
  }

  /**
   * Create a new revenue record
   */
  async createRevenue(revenueData: CreateRevenueRequest): Promise<Revenue> {
    try {
      const response = await this.client.post<ApiResponse<Revenue>>('/revenues', revenueData)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Create revenue API call failed, returning mock data for demo:', error.message)
      return this.getMockCreatedRevenue(revenueData)
    }
  }

  /**
   * Update an existing revenue record
   */
  async updateRevenue(id: string, updates: Partial<CreateRevenueRequest>): Promise<Revenue> {
    try {
      const response = await this.client.patch<ApiResponse<Revenue>>(`/revenues/${id}`, updates)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update revenue API call failed, returning mock data for demo:', error.message)
      return this.getMockRevenue(id)
    }
  }

  /**
   * Delete a revenue record
   */
  async deleteRevenue(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/revenues/${id}`)
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete revenue record')
    }
  }

  /**
   * Get revenue statistics
   */
  async getRevenueStatistics(dateFrom?: string, dateTo?: string): Promise<RevenueStatistics> {
    try {
      const queryParams = buildQueryParams({ dateFrom, dateTo })
      const response = await this.client.get<ApiResponse<RevenueStatistics>>(
        `/revenues/statistics?${queryParams}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get revenue statistics API call failed, returning mock data for demo:', error.message)
      return this.getMockRevenueStatistics()
    }
  }

  /**
   * Get revenue projections
   */
  async getRevenueProjections(): Promise<RevenueProjection> {
    try {
      const response = await this.client.get<ApiResponse<RevenueProjection>>('/revenues/projections')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get revenue projections API call failed, returning mock data for demo:', error.message)
      return this.getMockRevenueProjections()
    }
  }

  /**
   * Get recurring revenues
   */
  async getRecurringRevenues(): Promise<Revenue[]> {
    try {
      const response = await this.client.get<ApiResponse<Revenue[]>>('/revenues/recurring')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get recurring revenues API call failed, returning mock data for demo:', error.message)
      return this.getMockRecurringRevenues()
    }
  }

  /**
   * Generate financial report
   */
  async generateFinancialReport(
    period: 'week' | 'month' | 'quarter' | 'year',
    startDate?: string,
    endDate?: string,
    propertyIds?: string[]
  ): Promise<FinancialReport> {
    try {
      const queryParams = buildQueryParams({ period, startDate, endDate, propertyIds })
      const response = await this.client.get<ApiResponse<FinancialReport>>(
        `/revenues/reports/financial?${queryParams}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Generate financial report API call failed, returning mock data for demo:', error.message)
      return this.getMockFinancialReport(period)
    }
  }

  /**
   * Generate property performance report
   */
  async generatePropertyPerformanceReport(propertyId: string, period: 'month' | 'quarter' | 'year'): Promise<any> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/revenues/reports/property-performance/${propertyId}?period=${period}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Generate property performance report API call failed, returning mock data for demo:', error.message)
      return this.getMockPropertyPerformanceReport(propertyId)
    }
  }

  /**
   * Generate tenant revenue report
   */
  async generateTenantRevenueReport(tenantId: string, dateFrom?: string, dateTo?: string): Promise<any> {
    try {
      const queryParams = buildQueryParams({ dateFrom, dateTo })
      const response = await this.client.get<ApiResponse<any>>(
        `/revenues/reports/tenant/${tenantId}?${queryParams}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Generate tenant revenue report API call failed, returning mock data for demo:', error.message)
      return this.getMockTenantRevenueReport(tenantId)
    }
  }

  /**
   * Get cash flow analysis
   */
  async getCashFlowAnalysis(period: 'month' | 'quarter' | 'year', months: number = 12): Promise<any> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/revenues/reports/cash-flow?period=${period}&months=${months}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get cash flow analysis API call failed, returning mock data for demo:', error.message)
      return this.getMockCashFlowAnalysis()
    }
  }

  /**
   * Upload revenue attachments
   */
  async uploadRevenueAttachments(
    revenueId: string,
    files: File[],
    onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void
  ): Promise<string[]> {
    try {
      const response = await uploadFiles(
        this.client,
        `/revenues/${revenueId}/attachments`,
        files,
        {
          allowedTypes: ['application/pdf', 'image/jpeg', 'image/png', 'text/csv', 
                        'application/vnd.ms-excel', 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'],
          maxSize: 10 * 1024 * 1024, // 10MB
          onProgress
        }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Upload attachments API call failed, returning mock data for demo:', error.message)
      return this.getMockAttachments(revenueId)
    }
  }

  /**
   * Export revenues
   */
  async exportRevenues(format: 'csv' | 'excel' | 'pdf', filters?: FinancialFilters): Promise<void> {
    try {
      const queryParams = buildQueryParams({ format, ...filters })
      const response = await this.client.get(`/revenues/export?${queryParams}`, {
        responseType: 'blob'
      })
      
      const blob = response.data
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `revenues-${Date.now()}.${format}`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    } catch (error: any) {
      console.warn('Export revenues API call failed, creating mock export for demo:', error.message)
      this.createMockExport(format, filters)
    }
  }

  // Mock data methods for demo purposes
  private getMockRevenues(filters?: FinancialFilters): RevenueListResponse {
    const mockRevenues = this.getAllMockRevenues()
    
    let filtered = mockRevenues
    if (filters?.propertyId) {
      filtered = filtered.filter(r => r.propertyId === filters.propertyId)
    }
    if (filters?.tenantId) {
      filtered = filtered.filter(r => r.tenantId === filters.tenantId)
    }
    if (filters?.category) {
      const categories = Array.isArray(filters.category) ? filters.category : [filters.category]
      filtered = filtered.filter(r => categories.includes(r.category))
    }
    if (filters?.dateFrom) {
      filtered = filtered.filter(r => r.date >= filters.dateFrom!)
    }
    if (filters?.dateTo) {
      filtered = filtered.filter(r => r.date <= filters.dateTo!)
    }
    if (filters?.isRecurring !== undefined) {
      filtered = filtered.filter(r => r.isRecurring === filters.isRecurring)
    }
    
    const page = filters?.page || 1
    const limit = filters?.limit || 10
    const start = (page - 1) * limit
    const paginated = filtered.slice(start, start + limit)
    
    return {
      revenues: paginated,
      total: filtered.length,
      page,
      limit,
      hasMore: start + limit < filtered.length
    }
  }

  private getMockRevenue(id: string): Revenue {
    const revenues = this.getAllMockRevenues()
    return revenues.find(r => r.id === id) || revenues[0]
  }

  private getMockCreatedRevenue(data: CreateRevenueRequest): Revenue {
    return {
      id: `rev-${Date.now()}`,
      propertyId: data.propertyId,
      propertyName: 'Mock Property',
      source: data.source,
      category: data.category,
      amount: data.amount,
      currency: data.currency,
      date: data.date,
      description: data.description,
      invoiceId: data.invoiceId,
      leaseId: data.leaseId,
      tenantId: data.tenantId,
      tenantName: 'Mock Tenant',
      paymentMethod: data.paymentMethod,
      transactionId: data.transactionId,
      taxable: data.taxable || false,
      taxAmount: data.taxAmount || 0,
      isRecurring: data.isRecurring || false,
      recurringSchedule: data.recurringSchedule ? {
        ...data.recurringSchedule,
        currentOccurrence: 1,
        nextDueDate: data.date
      } : undefined,
      tags: data.tags || [],
      notes: data.notes,
      attachments: [],
      createdBy: 'current-user',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  }

  private getMockRevenueStatistics(): RevenueStatistics {
    return {
      totalRevenue: 485000,
      monthlyRevenue: 38500,
      yearlyRevenue: 462000,
      averageMonthlyRevenue: 38500,
      revenueGrowth: 8.5,
      bySource: {
        'rent': { amount: 320000, count: 85, percentage: 65.98 },
        'deposit': { amount: 45000, count: 20, percentage: 9.28 },
        'late_fee': { amount: 8500, count: 15, percentage: 1.75 },
        'parking': { amount: 18000, count: 25, percentage: 3.71 },
        'utilities': { amount: 32000, count: 40, percentage: 6.60 },
        'amenities': { amount: 12000, count: 8, percentage: 2.47 },
        'application_fee': { amount: 15000, count: 30, percentage: 3.09 },
        'pet_fee': { amount: 8000, count: 12, percentage: 1.65 },
        'maintenance_reimbursement': { amount: 18000, count: 18, percentage: 3.71 },
        'other': { amount: 8500, count: 10, percentage: 1.75 }
      },
      byCategory: {
        'rental_income': { amount: 338000, count: 110, percentage: 69.69 },
        'fees': { amount: 51500, count: 85, percentage: 10.62 },
        'deposits': { amount: 45000, count: 20, percentage: 9.28 },
        'reimbursements': { amount: 18000, count: 18, percentage: 3.71 },
        'other_income': { amount: 32500, count: 25, percentage: 6.70 }
      },
      monthlyTrends: [
        { month: '2024-01', amount: 35000, count: 45, growthRate: 5.2 },
        { month: '2024-02', amount: 37000, count: 48, growthRate: 5.7 },
        { month: '2024-03', amount: 38500, count: 50, growthRate: 4.1 },
        { month: '2024-04', amount: 39200, count: 52, growthRate: 1.8 },
        { month: '2024-05', amount: 40100, count: 53, growthRate: 2.3 }
      ],
      topProperties: [
        { propertyId: 'prop-1', propertyName: 'Downtown Apartments', totalRevenue: 85000, monthlyAverage: 7083 },
        { propertyId: 'prop-2', propertyName: 'Suburban Complex', totalRevenue: 72000, monthlyAverage: 6000 },
        { propertyId: 'prop-3', propertyName: 'City Center Tower', totalRevenue: 95000, monthlyAverage: 7917 }
      ],
      recurringRevenue: 360000,
      oneTimeRevenue: 125000
    }
  }

  private getMockRevenueProjections(): RevenueProjection {
    return {
      currentMonthProjection: 42000,
      nextMonthProjection: 43500,
      quarterProjection: 125000,
      yearProjection: 520000,
      projectionMethod: 'seasonal',
      confidence: 87.5,
      factors: [
        'Historical seasonal trends',
        'Lease renewal rates',
        'Occupancy projections',
        'Market rent increases'
      ]
    }
  }

  private getMockRecurringRevenues(): Revenue[] {
    const revenues = this.getAllMockRevenues()
    return revenues.filter(r => r.isRecurring)
  }

  private getMockFinancialReport(period: string): FinancialReport {
    const now = new Date()
    const startOfPeriod = new Date(now.getFullYear(), now.getMonth() - (period === 'year' ? 12 : period === 'quarter' ? 3 : 1), 1)
    
    return {
      period: period as any,
      startDate: startOfPeriod.toISOString(),
      endDate: now.toISOString(),
      totalRevenue: 485000,
      totalExpenses: 185000,
      netIncome: 300000,
      profitMargin: 61.86,
      revenueBySource: {
        'rent': 320000,
        'deposit': 45000,
        'late_fee': 8500,
        'parking': 18000,
        'utilities': 32000,
        'amenities': 12000,
        'application_fee': 15000,
        'pet_fee': 8000,
        'maintenance_reimbursement': 18000,
        'other': 8500
      },
      expensesByCategory: {
        'maintenance': 65000,
        'repairs': 35000,
        'utilities': 28000,
        'insurance': 15000,
        'property_tax': 22000,
        'management_fees': 12000,
        'marketing': 5000,
        'legal': 3000,
        'accounting': 8000,
        'supplies': 4000,
        'landscaping': 6000,
        'cleaning': 7000,
        'security': 3000,
        'improvements': 15000,
        'financing': 18000,
        'other': 8000
      },
      monthlyTrends: [
        { month: 'Jan 2024', revenue: 35000, expenses: 15000, netIncome: 20000 },
        { month: 'Feb 2024', revenue: 37000, expenses: 16000, netIncome: 21000 },
        { month: 'Mar 2024', revenue: 38500, expenses: 15500, netIncome: 23000 },
        { month: 'Apr 2024', revenue: 39200, expenses: 17000, netIncome: 22200 },
        { month: 'May 2024', revenue: 40100, expenses: 16800, netIncome: 23300 }
      ],
      topExpenseCategories: [
        { category: 'maintenance', amount: 65000, percentage: 35.1 },
        { category: 'repairs', amount: 35000, percentage: 18.9 },
        { category: 'utilities', amount: 28000, percentage: 15.1 }
      ],
      cashFlow: [
        { date: '2024-01-01', inflow: 35000, outflow: 15000, balance: 20000 },
        { date: '2024-02-01', inflow: 37000, outflow: 16000, balance: 41000 },
        { date: '2024-03-01', inflow: 38500, outflow: 15500, balance: 64000 },
        { date: '2024-04-01', inflow: 39200, outflow: 17000, balance: 86200 },
        { date: '2024-05-01', inflow: 40100, outflow: 16800, balance: 109500 }
      ]
    }
  }

  private getMockPropertyPerformanceReport(propertyId: string): any {
    return {
      propertyId,
      propertyName: 'Mock Property',
      totalRevenue: 85000,
      totalExpenses: 32000,
      netIncome: 53000,
      occupancyRate: 92.5,
      averageRent: 2800,
      rentGrowth: 4.2,
      maintenanceCosts: 12000,
      vacancyLoss: 6400,
      performance: 'above_average'
    }
  }

  private getMockTenantRevenueReport(tenantId: string): any {
    return {
      tenantId,
      tenantName: 'Mock Tenant',
      totalRevenue: 32500,
      averageMonthlyRent: 2500,
      onTimePaymentRate: 95.8,
      latePayments: 2,
      totalLateFees: 150,
      paymentMethods: {
        'bank_transfer': 85,
        'online_payment': 12,
        'check': 3
      }
    }
  }

  private getMockCashFlowAnalysis(): any {
    return {
      currentCashPosition: 125000,
      projectedCashFlow: [
        { month: 'Jun 2024', inflow: 41000, outflow: 17500, netFlow: 23500, runningBalance: 133500 },
        { month: 'Jul 2024', inflow: 42000, outflow: 18000, netFlow: 24000, runningBalance: 157500 },
        { month: 'Aug 2024', inflow: 42500, outflow: 17800, netFlow: 24700, runningBalance: 182200 }
      ],
      cashFlowHealthScore: 88,
      recommendations: [
        'Maintain current collection efficiency',
        'Consider investing surplus cash',
        'Review maintenance budget allocation'
      ]
    }
  }

  private getMockAttachments(revenueId: string): string[] {
    return [
      '/mock-documents/revenue-receipt.pdf',
      '/mock-documents/payment-confirmation.png'
    ]
  }

  private createMockExport(format: string, filters?: FinancialFilters): void {
    const revenues = this.getMockRevenues(filters).revenues
    const data = JSON.stringify(revenues, null, 2)
    const blob = new Blob([data], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `revenues-export-${Date.now()}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  private getAllMockRevenues(): Revenue[] {
    const now = new Date()
    const lastMonth = new Date(now.getFullYear(), now.getMonth() - 1, 15)
    const twoMonthsAgo = new Date(now.getFullYear(), now.getMonth() - 2, 15)
    
    return [
      {
        id: 'rev-1',
        propertyId: 'prop-1',
        propertyName: 'Modern Downtown Apartment',
        source: 'rent',
        category: 'rental_income',
        amount: 2500,
        currency: getDefaultCurrency(),
        date: lastMonth.toISOString(),
        description: 'Monthly rent payment',
        invoiceId: 'inv-1',
        leaseId: 'lease-1',
        tenantId: 'tenant-1',
        tenantName: 'John Smith',
        paymentMethod: 'bank_transfer',
        transactionId: 'TXN-REV-001',
        taxable: true,
        taxAmount: 125,
        isRecurring: true,
        recurringSchedule: {
          frequency: 'monthly',
          interval: 1,
          startDate: twoMonthsAgo.toISOString(),
          nextDueDate: now.toISOString(),
          currentOccurrence: 3
        },
        tags: ['rent', 'regular'],
        notes: 'On-time payment',
        attachments: [],
        createdBy: 'system',
        createdAt: lastMonth.toISOString(),
        updatedAt: lastMonth.toISOString()
      },
      {
        id: 'rev-2',
        propertyId: 'prop-2',
        propertyName: 'Suburban Family House',
        source: 'deposit',
        category: 'deposits',
        amount: 5000,
        currency: getDefaultCurrency(),
        date: twoMonthsAgo.toISOString(),
        description: 'Security deposit for new lease',
        leaseId: 'lease-2',
        tenantId: 'tenant-2',
        tenantName: 'Jane Doe',
        paymentMethod: 'check',
        transactionId: 'TXN-REV-002',
        taxable: false,
        taxAmount: 0,
        isRecurring: false,
        tags: ['deposit', 'new-tenant'],
        notes: 'Initial deposit payment',
        attachments: [],
        createdBy: 'user-1',
        createdAt: twoMonthsAgo.toISOString(),
        updatedAt: twoMonthsAgo.toISOString()
      },
      {
        id: 'rev-3',
        propertyId: 'prop-1',
        propertyName: 'Modern Downtown Apartment',
        source: 'late_fee',
        category: 'fees',
        amount: 50,
        currency: getDefaultCurrency(),
        date: new Date(lastMonth.getTime() + 10 * 24 * 60 * 60 * 1000).toISOString(),
        description: 'Late fee for overdue rent payment',
        invoiceId: 'inv-3',
        tenantId: 'tenant-3',
        tenantName: 'Bob Johnson',
        paymentMethod: 'online_payment',
        transactionId: 'TXN-REV-003',
        taxable: true,
        taxAmount: 2.5,
        isRecurring: false,
        tags: ['late-fee', 'penalty'],
        notes: 'Payment was 5 days late',
        attachments: [],
        createdBy: 'system',
        createdAt: new Date(lastMonth.getTime() + 10 * 24 * 60 * 60 * 1000).toISOString(),
        updatedAt: new Date(lastMonth.getTime() + 10 * 24 * 60 * 60 * 1000).toISOString()
      }
    ]
  }
}

export const revenueApi = new RevenueApiService()

// Legacy compatibility - keep static interface for backward compatibility
export const RevenueService = {
  getRevenues: (filters?: FinancialFilters) => revenueApi.getRevenues(filters),
  getRevenue: (id: string) => revenueApi.getRevenue(id),
  createRevenue: (data: CreateRevenueRequest) => revenueApi.createRevenue(data),
  updateRevenue: (id: string, updates: Partial<CreateRevenueRequest>) => revenueApi.updateRevenue(id, updates),
  deleteRevenue: (id: string) => revenueApi.deleteRevenue(id),
  getRevenueStatistics: (dateFrom?: string, dateTo?: string) => revenueApi.getRevenueStatistics(dateFrom, dateTo),
  getRevenueProjections: () => revenueApi.getRevenueProjections(),
  getRecurringRevenues: () => revenueApi.getRecurringRevenues(),
  generateFinancialReport: (period: any, startDate?: string, endDate?: string, propertyIds?: string[]) => 
    revenueApi.generateFinancialReport(period, startDate, endDate, propertyIds),
  generatePropertyPerformanceReport: (propertyId: string, period: any) => 
    revenueApi.generatePropertyPerformanceReport(propertyId, period),
  generateTenantRevenueReport: (tenantId: string, dateFrom?: string, dateTo?: string) => 
    revenueApi.generateTenantRevenueReport(tenantId, dateFrom, dateTo),
  getCashFlowAnalysis: (period: any, months?: number) => revenueApi.getCashFlowAnalysis(period, months),
  uploadRevenueAttachments: (revenueId: string, files: File[], onProgress?: any) => 
    revenueApi.uploadRevenueAttachments(revenueId, files, onProgress),
  exportRevenues: (format: 'csv' | 'excel' | 'pdf', filters?: FinancialFilters) => 
    revenueApi.exportRevenues(format, filters)
}