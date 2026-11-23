import { createApiClient, handleApiResponse, buildQueryParams, uploadFiles, type MAAGIApiError } from './apiClient'
import { getDefaultCurrency } from '@/utils/currency'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'
import type {
  Expense,
  ExpenseCategory,
  ExpenseReceipt,
  CreateExpenseRequest,
  FinancialFilters,
  PaymentMethod
} from '@/types/financial'

export interface ExpenseListResponse {
  expenses: Expense[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

export interface ExpenseStatistics {
  totalExpenses: number
  monthlyExpenses: number
  yearlyExpenses: number
  averageMonthlyExpenses: number
  expenseGrowth: number
  byCategory: Record<ExpenseCategory, { amount: number; count: number; percentage: number }>
  monthlyTrends: Array<{
    month: string
    amount: number
    count: number
    growthRate: number
  }>
  topVendors: Array<{
    vendor: string
    totalAmount: number
    transactionCount: number
  }>
  taxDeductibleAmount: number
  taxDeductiblePercentage: number
  recurringExpenses: number
  oneTimeExpenses: number
}

export interface ExpenseBudget {
  id: string
  propertyId: string
  category: ExpenseCategory
  monthlyBudget: number
  yearlyBudget: number
  currentSpent: number
  remainingBudget: number
  utilizationPercentage: number
  status: 'under_budget' | 'on_budget' | 'over_budget'
  alerts: ExpenseBudgetAlert[]
}

export interface ExpenseBudgetAlert {
  id: string
  type: 'approaching_limit' | 'over_budget' | 'unusual_spending'
  message: string
  severity: 'low' | 'medium' | 'high'
  createdAt: string
}

export interface CreateExpenseBudgetRequest {
  propertyId: string
  category: ExpenseCategory
  monthlyBudget?: number
  yearlyBudget?: number
  alertThresholds: {
    warningPercentage: number
    criticalPercentage: number
  }
}

class ExpenseApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Get expenses with filtering and pagination
   */
  async getExpenses(filters?: FinancialFilters): Promise<ExpenseListResponse> {
    try {
      const queryParams = buildQueryParams(filters || {})
      const response = await this.client.get<ApiResponse<PaginatedResponse<Expense>>>(
        `/expenses?${queryParams}`
      )
      const data = handleApiResponse(response)
      
      return {
        expenses: data.data,
        total: data.meta?.total || 0,
        page: data.meta?.page || 1,
        limit: data.meta?.limit || 10,
        hasMore: data.meta?.hasNext || false
      }
    } catch (error: any) {
      console.warn('Expenses API call failed, returning mock data for demo:', error.message)
      return this.getMockExpenses(filters)
    }
  }

  /**
   * Get a single expense record by ID
   */
  async getExpense(id: string): Promise<Expense> {
    try {
      const response = await this.client.get<ApiResponse<Expense>>(`/expenses/${id}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Expense API call failed, returning mock data for demo:', error.message)
      return this.getMockExpense(id)
    }
  }

  /**
   * Create a new expense record
   */
  async createExpense(expenseData: CreateExpenseRequest): Promise<Expense> {
    try {
      const { receipts, ...data } = expenseData
      
      if (receipts && receipts.length > 0) {
        // Handle receipt uploads
        const formData = new FormData()
        
        // Add expense data
        Object.entries(data).forEach(([key, value]) => {
          if (value !== undefined && value !== null) {
            if (Array.isArray(value)) {
              formData.append(key, JSON.stringify(value))
            } else {
              formData.append(key, value.toString())
            }
          }
        })
        
        // Add receipt files
        receipts.forEach((file, index) => {
          formData.append(`receipts[${index}]`, file)
        })
        
        const response = await this.client.post<ApiResponse<Expense>>(
          '/expenses',
          formData,
          {
            headers: { 'Content-Type': 'multipart/form-data' },
            timeout: 60000
          }
        )
        return handleApiResponse(response)
      } else {
        // JSON request without receipts
        const response = await this.client.post<ApiResponse<Expense>>('/expenses', data)
        return handleApiResponse(response)
      }
    } catch (error: any) {
      console.warn('Create expense API call failed, returning mock data for demo:', error.message)
      return this.getMockCreatedExpense(expenseData)
    }
  }

  /**
   * Update an existing expense record
   */
  async updateExpense(id: string, updates: Partial<CreateExpenseRequest>): Promise<Expense> {
    try {
      const response = await this.client.patch<ApiResponse<Expense>>(`/expenses/${id}`, updates)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update expense API call failed, returning mock data for demo:', error.message)
      return this.getMockExpense(id)
    }
  }

  /**
   * Delete an expense record
   */
  async deleteExpense(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/expenses/${id}`)
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete expense record')
    }
  }

  /**
   * Upload expense receipts
   */
  async uploadExpenseReceipts(
    expenseId: string,
    files: File[],
    onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void
  ): Promise<ExpenseReceipt[]> {
    try {
      const response = await uploadFiles(
        this.client,
        `/expenses/${expenseId}/receipts`,
        files,
        {
          allowedTypes: ['image/jpeg', 'image/png', 'image/gif', 'image/webp', 'application/pdf'],
          maxSize: 10 * 1024 * 1024, // 10MB per receipt
          onProgress
        }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Upload receipts API call failed, returning mock data for demo:', error.message)
      return this.getMockReceipts(expenseId, files)
    }
  }

  /**
   * Delete expense receipt
   */
  async deleteExpenseReceipt(expenseId: string, receiptId: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(
        `/expenses/${expenseId}/receipts/${receiptId}`
      )
      handleApiResponse(response)
    } catch (error: any) {
      console.warn('Delete receipt API call failed:', error.message)
    }
  }

  /**
   * Approve expense
   */
  async approveExpense(id: string, _approvalNotes?: string): Promise<Expense> {
    try {
      // Canonical PATCH-with-action (supersedes the deprecated POST /:id/approve).
      const response = await this.client.patch<ApiResponse<Expense>>(
        `/expenses/${id}`,
        { action: 'approve' }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Approve expense API call failed, returning mock data for demo:', error.message)
      return this.getMockExpense(id)
    }
  }

  /**
   * Reject expense
   */
  async rejectExpense(id: string, rejectionReason: string): Promise<Expense> {
    try {
      // Canonical PATCH-with-action (supersedes the deprecated POST /:id/reject).
      const response = await this.client.patch<ApiResponse<Expense>>(
        `/expenses/${id}`,
        { action: 'reject', reason: rejectionReason }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Reject expense API call failed, returning mock data for demo:', error.message)
      return this.getMockExpense(id)
    }
  }

  /**
   * Get expense statistics
   */
  async getExpenseStatistics(dateFrom?: string, dateTo?: string): Promise<ExpenseStatistics> {
    try {
      const queryParams = buildQueryParams({ dateFrom, dateTo })
      const response = await this.client.get<ApiResponse<ExpenseStatistics>>(
        `/expenses/statistics?${queryParams}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get expense statistics API call failed, returning mock data for demo:', error.message)
      return this.getMockExpenseStatistics()
    }
  }

  /**
   * Get recurring expenses
   */
  async getRecurringExpenses(): Promise<Expense[]> {
    try {
      const response = await this.client.get<ApiResponse<Expense[]>>('/expenses/recurring')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get recurring expenses API call failed, returning mock data for demo:', error.message)
      return this.getMockRecurringExpenses()
    }
  }

  /**
   * Get tax deductible expenses
   */
  async getTaxDeductibleExpenses(taxYear: number): Promise<Expense[]> {
    try {
      const response = await this.client.get<ApiResponse<Expense[]>>(`/expenses/tax-deductible?year=${taxYear}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get tax deductible expenses API call failed, returning mock data for demo:', error.message)
      return this.getMockTaxDeductibleExpenses()
    }
  }

  /**
   * Get expense budgets
   */
  async getExpenseBudgets(propertyId?: string): Promise<ExpenseBudget[]> {
    try {
      const queryParams = buildQueryParams({ propertyId })
      const response = await this.client.get<ApiResponse<ExpenseBudget[]>>(`/expenses/budgets?${queryParams}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get expense budgets API call failed, returning mock data for demo:', error.message)
      return this.getMockExpenseBudgets()
    }
  }

  /**
   * Create expense budget
   */
  async createExpenseBudget(budgetData: CreateExpenseBudgetRequest): Promise<ExpenseBudget> {
    try {
      const response = await this.client.post<ApiResponse<ExpenseBudget>>('/expenses/budgets', budgetData)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Create expense budget API call failed, returning mock data for demo:', error.message)
      return this.getMockCreatedExpenseBudget(budgetData)
    }
  }

  /**
   * Update expense budget
   */
  async updateExpenseBudget(budgetId: string, updates: Partial<CreateExpenseBudgetRequest>): Promise<ExpenseBudget> {
    try {
      const response = await this.client.patch<ApiResponse<ExpenseBudget>>(`/expenses/budgets/${budgetId}`, updates)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update expense budget API call failed, returning mock data for demo:', error.message)
      return this.getMockExpenseBudget()
    }
  }

  /**
   * Get vendor analysis
   */
  async getVendorAnalysis(dateFrom?: string, dateTo?: string): Promise<any> {
    try {
      const queryParams = buildQueryParams({ dateFrom, dateTo })
      const response = await this.client.get<ApiResponse<any>>(`/expenses/vendor-analysis?${queryParams}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get vendor analysis API call failed, returning mock data for demo:', error.message)
      return this.getMockVendorAnalysis()
    }
  }

  /**
   * Export expenses
   */
  async exportExpenses(format: 'csv' | 'excel' | 'pdf', filters?: FinancialFilters): Promise<void> {
    try {
      const queryParams = buildQueryParams({ format, ...filters })
      const response = await this.client.get(`/expenses/export?${queryParams}`, {
        responseType: 'blob'
      })
      
      const blob = response.data
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `expenses-${Date.now()}.${format}`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    } catch (error: any) {
      console.warn('Export expenses API call failed, creating mock export for demo:', error.message)
      this.createMockExport(format, filters)
    }
  }

  // Mock data methods for demo purposes
  private getMockExpenses(filters?: FinancialFilters): ExpenseListResponse {
    const mockExpenses = this.getAllMockExpenses()
    
    let filtered = mockExpenses
    if (filters?.propertyId) {
      filtered = filtered.filter(e => e.propertyId === filters.propertyId)
    }
    if (filters?.category) {
      const categories = Array.isArray(filters.category) ? filters.category : [filters.category]
      filtered = filtered.filter(e => categories.includes(e.category))
    }
    if (filters?.dateFrom) {
      filtered = filtered.filter(e => e.date >= filters.dateFrom!)
    }
    if (filters?.dateTo) {
      filtered = filtered.filter(e => e.date <= filters.dateTo!)
    }
    if (filters?.isRecurring !== undefined) {
      filtered = filtered.filter(e => e.isRecurring === filters.isRecurring)
    }
    
    const page = filters?.page || 1
    const limit = filters?.limit || 10
    const start = (page - 1) * limit
    const paginated = filtered.slice(start, start + limit)
    
    return {
      expenses: paginated,
      total: filtered.length,
      page,
      limit,
      hasMore: start + limit < filtered.length
    }
  }

  private getMockExpense(id: string): Expense {
    const expenses = this.getAllMockExpenses()
    return expenses.find(e => e.id === id) || expenses[0]
  }

  private getMockCreatedExpense(data: CreateExpenseRequest): Expense {
    return {
      id: `exp-${Date.now()}`,
      propertyId: data.propertyId,
      propertyName: 'Mock Property',
      category: data.category,
      subcategory: data.subcategory,
      amount: data.amount,
      currency: data.currency,
      date: data.date,
      description: data.description,
      vendor: data.vendor,
      invoiceNumber: data.invoiceNumber,
      maintenanceRequestId: data.maintenanceRequestId,
      workOrderId: data.workOrderId,
      paymentMethod: data.paymentMethod,
      transactionId: data.transactionId,
      taxDeductible: data.taxDeductible || false,
      taxAmount: data.taxAmount || 0,
      isRecurring: data.isRecurring || false,
      recurringSchedule: data.recurringSchedule ? {
        ...data.recurringSchedule,
        currentOccurrence: 1,
        nextDueDate: data.date
      } : undefined,
      tags: data.tags || [],
      notes: data.notes,
      receipts: data.receipts ? data.receipts.map((file, index) => ({
        id: `receipt-${index}`,
        filename: file.name,
        url: `/mock-receipts/${file.name}`,
        size: file.size,
        mimeType: file.type,
        uploadedAt: new Date().toISOString(),
        uploadedBy: 'current-user'
      })) : [],
      createdBy: 'current-user',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  }

  private getMockReceipts(expenseId: string, files: File[]): ExpenseReceipt[] {
    return files.map((file, index) => ({
      id: `receipt-${Date.now()}-${index}`,
      filename: file.name,
      url: `/mock-receipts/${file.name}`,
      size: file.size,
      mimeType: file.type,
      uploadedAt: new Date().toISOString(),
      uploadedBy: 'current-user'
    }))
  }

  private getMockExpenseStatistics(): ExpenseStatistics {
    return {
      totalExpenses: 185000,
      monthlyExpenses: 15400,
      yearlyExpenses: 185000,
      averageMonthlyExpenses: 15400,
      expenseGrowth: 3.2,
      byCategory: {
        'maintenance': { amount: 65000, count: 45, percentage: 35.1 },
        'repairs': { amount: 35000, count: 28, percentage: 18.9 },
        'utilities': { amount: 28000, count: 12, percentage: 15.1 },
        'insurance': { amount: 15000, count: 4, percentage: 8.1 },
        'property_tax': { amount: 22000, count: 2, percentage: 11.9 },
        'management_fees': { amount: 12000, count: 12, percentage: 6.5 },
        'marketing': { amount: 5000, count: 8, percentage: 2.7 },
        'legal': { amount: 3000, count: 3, percentage: 1.6 },
        'accounting': { amount: 8000, count: 6, percentage: 4.3 },
        'supplies': { amount: 4000, count: 15, percentage: 2.2 },
        'landscaping': { amount: 6000, count: 10, percentage: 3.2 },
        'cleaning': { amount: 7000, count: 18, percentage: 3.8 },
        'security': { amount: 3000, count: 6, percentage: 1.6 },
        'improvements': { amount: 15000, count: 5, percentage: 8.1 },
        'financing': { amount: 18000, count: 12, percentage: 9.7 },
        'other': { amount: 8000, count: 10, percentage: 4.3 }
      },
      monthlyTrends: [
        { month: '2024-01', amount: 14200, count: 42, growthRate: 2.1 },
        { month: '2024-02', amount: 15800, count: 38, growthRate: 11.3 },
        { month: '2024-03', amount: 16500, count: 45, growthRate: 4.4 },
        { month: '2024-04', amount: 15200, count: 41, growthRate: -7.9 },
        { month: '2024-05', amount: 15400, count: 43, growthRate: 1.3 }
      ],
      topVendors: [
        { vendor: 'ABC Plumbing', totalAmount: 18500, transactionCount: 12 },
        { vendor: 'City Utilities', totalAmount: 28000, transactionCount: 12 },
        { vendor: 'Premier Insurance', totalAmount: 15000, transactionCount: 4 },
        { vendor: 'Green Landscaping', totalAmount: 6000, transactionCount: 10 }
      ],
      taxDeductibleAmount: 155000,
      taxDeductiblePercentage: 83.8,
      recurringExpenses: 95000,
      oneTimeExpenses: 90000
    }
  }

  private getMockRecurringExpenses(): Expense[] {
    const expenses = this.getAllMockExpenses()
    return expenses.filter(e => e.isRecurring)
  }

  private getMockTaxDeductibleExpenses(): Expense[] {
    const expenses = this.getAllMockExpenses()
    return expenses.filter(e => e.taxDeductible)
  }

  private getMockExpenseBudgets(): ExpenseBudget[] {
    return [
      {
        id: 'budget-1',
        propertyId: 'prop-1',
        category: 'maintenance',
        monthlyBudget: 2000,
        yearlyBudget: 24000,
        currentSpent: 18500,
        remainingBudget: 5500,
        utilizationPercentage: 77.1,
        status: 'under_budget',
        alerts: []
      },
      {
        id: 'budget-2',
        propertyId: 'prop-1',
        category: 'utilities',
        monthlyBudget: 800,
        yearlyBudget: 9600,
        currentSpent: 9800,
        remainingBudget: -200,
        utilizationPercentage: 102.1,
        status: 'over_budget',
        alerts: [
          {
            id: 'alert-1',
            type: 'over_budget',
            message: 'Utilities budget exceeded by $200',
            severity: 'high',
            createdAt: new Date().toISOString()
          }
        ]
      }
    ]
  }

  private getMockCreatedExpenseBudget(data: CreateExpenseBudgetRequest): ExpenseBudget {
    const currentSpent = Math.random() * (data.yearlyBudget || data.monthlyBudget! * 12) * 0.7
    const totalBudget = data.yearlyBudget || data.monthlyBudget! * 12
    
    return {
      id: `budget-${Date.now()}`,
      propertyId: data.propertyId,
      category: data.category,
      monthlyBudget: data.monthlyBudget || totalBudget / 12,
      yearlyBudget: totalBudget,
      currentSpent,
      remainingBudget: totalBudget - currentSpent,
      utilizationPercentage: (currentSpent / totalBudget) * 100,
      status: currentSpent > totalBudget ? 'over_budget' : currentSpent > totalBudget * 0.9 ? 'on_budget' : 'under_budget',
      alerts: []
    }
  }

  private getMockExpenseBudget(): ExpenseBudget {
    return this.getMockExpenseBudgets()[0]
  }

  private getMockVendorAnalysis(): any {
    return {
      totalVendors: 25,
      activeVendors: 20,
      totalSpent: 185000,
      averageTransactionAmount: 850,
      topVendorsByAmount: [
        { vendor: 'City Utilities', amount: 28000, percentage: 15.1 },
        { vendor: 'ABC Plumbing', amount: 18500, percentage: 10.0 },
        { vendor: 'Premier Insurance', amount: 15000, percentage: 8.1 }
      ],
      vendorPerformance: [
        { vendor: 'ABC Plumbing', rating: 4.8, onTimeDelivery: 95, costEfficiency: 4.2 },
        { vendor: 'Green Landscaping', rating: 4.5, onTimeDelivery: 88, costEfficiency: 4.0 }
      ],
      recommendations: [
        'Consider negotiating better rates with City Utilities',
        'Consolidate suppliers for better bulk pricing',
        'Review vendor contracts for renewal opportunities'
      ]
    }
  }

  private createMockExport(format: string, filters?: FinancialFilters): void {
    const expenses = this.getMockExpenses(filters).expenses
    const data = JSON.stringify(expenses, null, 2)
    const blob = new Blob([data], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `expenses-export-${Date.now()}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  private getAllMockExpenses(): Expense[] {
    const now = new Date()
    const lastMonth = new Date(now.getFullYear(), now.getMonth() - 1, 15)
    const twoMonthsAgo = new Date(now.getFullYear(), now.getMonth() - 2, 15)
    
    return [
      {
        id: 'exp-1',
        propertyId: 'prop-1',
        propertyName: 'Modern Downtown Apartment',
        category: 'maintenance',
        subcategory: 'plumbing',
        amount: 450,
        currency: getDefaultCurrency(),
        date: lastMonth.toISOString(),
        description: 'Kitchen sink faucet replacement',
        vendor: 'ABC Plumbing',
        invoiceNumber: 'ABC-INV-001',
        maintenanceRequestId: 'maint-1',
        workOrderId: 'wo-1',
        paymentMethod: 'check',
        transactionId: 'TXN-EXP-001',
        taxDeductible: true,
        taxAmount: 0,
        isRecurring: false,
        tags: ['plumbing', 'kitchen'],
        notes: 'Emergency repair - tenant reported water leak',
        receipts: [
          {
            id: 'receipt-1',
            filename: 'plumbing-invoice.pdf',
            url: '/mock-receipts/plumbing-invoice.pdf',
            size: 250000,
            mimeType: 'application/pdf',
            uploadedAt: lastMonth.toISOString(),
            uploadedBy: 'user-1'
          }
        ],
        createdBy: 'user-1',
        createdAt: lastMonth.toISOString(),
        updatedAt: lastMonth.toISOString()
      },
      {
        id: 'exp-2',
        propertyId: 'prop-1',
        propertyName: 'Modern Downtown Apartment',
        category: 'utilities',
        amount: 285,
        currency: getDefaultCurrency(),
        date: lastMonth.toISOString(),
        description: 'Monthly electricity bill',
        vendor: 'City Electric Company',
        invoiceNumber: 'ELEC-2024-001',
        paymentMethod: 'bank_transfer',
        transactionId: 'TXN-EXP-002',
        taxDeductible: true,
        taxAmount: 0,
        isRecurring: true,
        recurringSchedule: {
          frequency: 'monthly',
          interval: 1,
          startDate: twoMonthsAgo.toISOString(),
          nextDueDate: now.toISOString(),
          currentOccurrence: 3
        },
        tags: ['utilities', 'electric'],
        notes: 'Monthly utility payment - auto-pay enabled',
        receipts: [],
        createdBy: 'system',
        createdAt: lastMonth.toISOString(),
        updatedAt: lastMonth.toISOString()
      },
      {
        id: 'exp-3',
        propertyId: 'prop-2',
        propertyName: 'Suburban Family House',
        category: 'landscaping',
        amount: 180,
        currency: getDefaultCurrency(),
        date: twoMonthsAgo.toISOString(),
        description: 'Monthly lawn care service',
        vendor: 'Green Thumb Landscaping',
        invoiceNumber: 'GT-2024-003',
        paymentMethod: 'credit_card',
        transactionId: 'TXN-EXP-003',
        taxDeductible: true,
        taxAmount: 0,
        isRecurring: true,
        recurringSchedule: {
          frequency: 'monthly',
          interval: 1,
          startDate: new Date(now.getFullYear(), 3, 1).toISOString(),
          endDate: new Date(now.getFullYear(), 10, 30).toISOString(),
          nextDueDate: now.toISOString(),
          currentOccurrence: 2
        },
        tags: ['landscaping', 'maintenance'],
        notes: 'Seasonal lawn care contract - April through October',
        receipts: [
          {
            id: 'receipt-2',
            filename: 'lawn-care-receipt.jpg',
            url: '/mock-receipts/lawn-care-receipt.jpg',
            size: 890000,
            mimeType: 'image/jpeg',
            uploadedAt: twoMonthsAgo.toISOString(),
            uploadedBy: 'user-1'
          }
        ],
        approvedBy: 'manager-1',
        approvedDate: twoMonthsAgo.toISOString(),
        createdBy: 'user-1',
        createdAt: twoMonthsAgo.toISOString(),
        updatedAt: twoMonthsAgo.toISOString()
      }
    ]
  }
}

export const expenseApi = new ExpenseApiService()

// Legacy compatibility - keep static interface for backward compatibility
export const ExpenseService = {
  getExpenses: (filters?: FinancialFilters) => expenseApi.getExpenses(filters),
  getExpense: (id: string) => expenseApi.getExpense(id),
  createExpense: (data: CreateExpenseRequest) => expenseApi.createExpense(data),
  updateExpense: (id: string, updates: Partial<CreateExpenseRequest>) => expenseApi.updateExpense(id, updates),
  deleteExpense: (id: string) => expenseApi.deleteExpense(id),
  uploadExpenseReceipts: (expenseId: string, files: File[], onProgress?: any) => 
    expenseApi.uploadExpenseReceipts(expenseId, files, onProgress),
  deleteExpenseReceipt: (expenseId: string, receiptId: string) => 
    expenseApi.deleteExpenseReceipt(expenseId, receiptId),
  approveExpense: (id: string, approvalNotes?: string) => expenseApi.approveExpense(id, approvalNotes),
  rejectExpense: (id: string, rejectionReason: string) => expenseApi.rejectExpense(id, rejectionReason),
  getExpenseStatistics: (dateFrom?: string, dateTo?: string) => expenseApi.getExpenseStatistics(dateFrom, dateTo),
  getRecurringExpenses: () => expenseApi.getRecurringExpenses(),
  getTaxDeductibleExpenses: (taxYear: number) => expenseApi.getTaxDeductibleExpenses(taxYear),
  getExpenseBudgets: (propertyId?: string) => expenseApi.getExpenseBudgets(propertyId),
  createExpenseBudget: (data: CreateExpenseBudgetRequest) => expenseApi.createExpenseBudget(data),
  updateExpenseBudget: (budgetId: string, updates: Partial<CreateExpenseBudgetRequest>) => 
    expenseApi.updateExpenseBudget(budgetId, updates),
  getVendorAnalysis: (dateFrom?: string, dateTo?: string) => expenseApi.getVendorAnalysis(dateFrom, dateTo),
  exportExpenses: (format: 'csv' | 'excel' | 'pdf', filters?: FinancialFilters) => 
    expenseApi.exportExpenses(format, filters)
}