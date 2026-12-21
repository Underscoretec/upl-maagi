import { createApiClient, handleApiResponse, buildQueryParams, uploadFiles, type MAAGIApiError } from './apiClient'
import { getDefaultCurrency } from '@/utils/currency'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  Invoice,
  InvoiceStatus,
  InvoiceType,
  InvoicePayment,
  CreateInvoiceRequest,
  UpdateInvoiceRequest,
  InvoiceFilters,
  InvoiceStatistics,
  PaymentRequest,
  BulkInvoiceAction,
  PaymentMethod,
  PaymentStatus
} from '@/types/financial'

export interface InvoiceListResponse {
  invoices: Invoice[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

// ---------------------------------------------------------------------------
// Real backend invoice contract (GET /invoices, GET /invoices/:id, etc.)
//
// This is intentionally a SEPARATE shape from the `Invoice` type above (which
// is a much richer, mock-data-oriented model that does not match what the
// API actually returns). The backend's InvoiceResponse DTO is snake_case and
// carries money amounts as int64 MINOR units — see src/utils/currency.ts for
// the exponent-aware conversion helpers (never hardcode ÷100).
// ---------------------------------------------------------------------------

export interface InvoiceLineItemDTO {
  id: string
  description: string
  quantity: number
  unit_price: number
  total_price: number
  tax_rate: number
  tax_amount: number
}

export interface InvoiceDTO {
  id: string
  invoice_number: string
  client_id: string
  client_name: string
  /** The client's title code; none for a company. */
  client_salutation?: string
  client_email?: string
  title: string
  description?: string
  status: string
  currency: string
  subtotal_amount: number
  tax_amount: number
  total_amount: number
  /** Authoritative stored settlement figures (minor units) — SUM of allocations incl. credit. Detail GET only. */
  paid_amount?: number
  outstanding_amount?: number
  tax_rate: number
  /** Whether to render the Tax row/column (#499). False in no-tax jurisdictions (e.g. CI). Detail GET only. */
  show_tax_line?: boolean
  items: InvoiceLineItemDTO[]
  issue_date: string
  due_date: string
  sent_date?: string
  paid_date?: string
  notes?: string
  terms?: string
  property_id?: string
  contract_id?: string
  project_id?: string
  tags?: string[]
  metadata?: Record<string, any>
  created_at: string
  updated_at: string
  tenant_id: string
  created_by: string
  /** Payment allocations settling this invoice. Populated only by GET /invoices/:id (detail), not the list. */
  allocations?: InvoiceAllocationDTO[]
}

/** One payment applied to an invoice (from financial.payment_allocations). Amount is minor units. */
export interface InvoiceAllocationDTO {
  id: string
  payment_id: string
  amount: number
  currency: string
  applied_at: string
  method?: string
  receipt_ref?: string
}

/** Query params actually supported by GET /invoices — do not add more. */
export interface InvoiceQueryFilters {
  status?: string
  clientId?: string
  /** Free-text search: matches client name or invoice number (case-insensitive). */
  q?: string
  /** YYYY-MM-DD */
  fromDate?: string
  /** YYYY-MM-DD */
  toDate?: string
  page?: number
  pageSize?: number
}

export interface InvoicePage {
  items: InvoiceDTO[]
  total: number
  page: number
  pageSize: number
  totalPages: number
  hasNext: boolean
  hasPrevious: boolean
}

export interface PaymentListResponse {
  payments: InvoicePayment[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

// ---------------------------------------------------------------------------
// Rent notice (avis d'échéance) contract — GET /rent-notices,
// PATCH /rent-notices/:id, GET /rent-notices/:id/document. (Served under
// /renter-statements before; the DTO keeps its historical name. Not the renter's
// account statement, which is /renters/:id/account-statement.)
//
// A renter statement is the cumulative avis d'échéance for a lease: unlike an
// invoice (one billing period), it rolls up current_charge + arrears_total
// into total_due for the whole lease-to-date. Money fields are int64 MINOR
// units — always format via src/utils/currency.ts (fromMinorUnits + formatMoney),
// never hardcode ÷100.
// ---------------------------------------------------------------------------

export interface RenterStatementDTO {
  id: string
  statement_number: string
  lease_id: string
  client_id: string
  client_name?: string
  client_salutation?: string
  lease_number?: string
  property_name?: string
  /** Calendar date (YYYY-MM-DD) — format with formatCalendarDate/formatMonthYear (UTC). */
  period_start: string
  /** Calendar date (YYYY-MM-DD) — format with formatCalendarDate/formatMonthYear (UTC). */
  period_end: string
  current_charge: number
  arrears_total: number
  total_due: number
  currency: string
  invoice_id: string | null
  document_id: string | null
  has_pdf: boolean
  /** "rendering" while a new PDF of the notice is being prepared (the earlier one still opens) */
  pdf_status?: 'rendering'
  /** True when the renter has a real, deliverable email — gates the Send action. */
  can_send?: boolean
  /** The resolved recipient address (present only when can_send is true). */
  recipient_email?: string
}

/** Query params supported by GET /rent-notices — do not add more. */
export interface RenterStatementQueryFilters {
  renterId?: string
  leaseId?: string
  /** The notice issued for this invoice's period (zero or one row). */
  invoiceId?: string
  /** true = one row per lease (the current avis); false = full history. */
  latestPerLease?: boolean
  page?: number
  pageSize?: number
}

export interface RenterStatementPage {
  items: RenterStatementDTO[]
  total: number
  page: number
  pageSize: number
  totalPages: number
  hasNext: boolean
  hasPrevious: boolean
}

class FinancialApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  // Invoice Management
  /**
   * Get invoices with filtering and pagination.
   *
   * Hits the real backend contract: GET /invoices returns a PaginatedData
   * envelope ({ items, total, page, page_size, total_pages, has_next,
   * has_previous }) inside the standard { success, message, data } wrapper.
   * Only status/client_id/from_date/to_date/page/page_size are supported by
   * the backend — anything else is silently ignored rather than sent.
   *
   * Errors are NOT swallowed here — callers must handle rejected promises
   * and show a real error state (no mock-data fallback).
   */
  async getInvoices(filters?: InvoiceQueryFilters): Promise<InvoicePage> {
    const params: Record<string, any> = {}
    if (filters?.status) params.status = filters.status
    if (filters?.clientId) params.client_id = filters.clientId
    if (filters?.q) params.q = filters.q
    if (filters?.fromDate) params.from_date = filters.fromDate
    if (filters?.toDate) params.to_date = filters.toDate
    if (filters?.page) params.page = filters.page
    if (filters?.pageSize) params.page_size = filters.pageSize

    const queryParams = buildQueryParams(params)
    const response = await this.client.get<ApiResponse<{
      items: InvoiceDTO[]
      total: number
      page: number
      page_size: number
      total_pages: number
      has_next: boolean
      has_previous: boolean
    }>>(`/invoices?${queryParams}`)
    const data = handleApiResponse(response)

    return {
      items: data.items || [],
      total: data.total || 0,
      page: data.page || 1,
      pageSize: data.page_size || 20,
      totalPages: data.total_pages || 0,
      hasNext: data.has_next || false,
      hasPrevious: data.has_previous || false
    }
  }

  /**
   * Renter portal: list the authenticated renter's own invoices ("Mes
   * factures"). Self-scoped — hits GET /renters/me/invoices, which is
   * allowlisted for renters and needs no financial:* permission (the agency
   * GET /invoices is blocked for renters by the data-access middleware). Returns
   * the same InvoicePage shape as getInvoices, mapped from the backend's
   * InvoiceListResponse ({ invoices, total_count, ... }).
   */
  async getMyInvoices(page = 1, pageSize = 20, status?: string): Promise<InvoicePage> {
    const queryParams = buildQueryParams({ page, page_size: pageSize, ...(status ? { status } : {}) })
    const response = await this.client.get<ApiResponse<{
      invoices: InvoiceDTO[]
      total_count: number
      page: number
      page_size: number
      total_pages: number
    }>>(`/renters/me/invoices?${queryParams}`)
    const data = handleApiResponse(response)

    return {
      items: data.invoices || [],
      total: data.total_count || 0,
      page: data.page || 1,
      pageSize: data.page_size || 20,
      totalPages: data.total_pages || 0,
      hasNext: (data.page || 1) < (data.total_pages || 0),
      hasPrevious: (data.page || 1) > 1
    }
  }

  /**
   * Get a single invoice by ID. No mock fallback — errors propagate to the caller.
   */
  async getInvoice(id: string): Promise<InvoiceDTO> {
    const response = await this.client.get<ApiResponse<InvoiceDTO>>(`/invoices/${id}`)
    return handleApiResponse(response)
  }

  /**
   * Render the invoice preview. NOTE: despite the name, the backend returns
   * `text/html` (a rendered preview), not a PDF — see
   * InvoiceHandler.PreviewInvoice. Display the resulting blob in an iframe
   * (its type will be text/html), don't treat it as a downloadable PDF.
   */
  async previewInvoice(id: string): Promise<Blob> {
    const response = await this.client.get(`/invoices/${id}/preview`, {
      responseType: 'blob'
    })
    return response.data
  }

  /**
   * Send the invoice by email. Requires financial:update permission on the backend.
   */
  async sendInvoiceEmail(id: string, recipientEmail: string, message?: string): Promise<InvoiceDTO> {
    // Canonical PATCH-with-action (supersedes the deprecated POST /:id/send).
    const response = await this.client.patch<ApiResponse<InvoiceDTO>>(`/invoices/${id}`, {
      action: 'send',
      recipient_email: recipientEmail,
      message
    })
    return handleApiResponse(response)
  }

  /**
   * Mark an invoice as fully paid. Requires financial:update permission on the backend.
   */
  async markInvoicePaid(id: string, paymentMethod: string, paymentReference?: string): Promise<InvoiceDTO> {
    // Canonical PATCH-with-action (supersedes the deprecated POST /:id/mark-paid).
    const response = await this.client.patch<ApiResponse<InvoiceDTO>>(`/invoices/${id}`, {
      action: 'mark-paid',
      payment_method: paymentMethod,
      payment_reference: paymentReference || undefined
    })
    return handleApiResponse(response)
  }

  /**
   * Cancel an invoice. Requires financial:update permission on the backend.
   */
  async cancelInvoice(id: string): Promise<InvoiceDTO> {
    // Canonical PATCH-with-action (supersedes the deprecated POST /:id/cancel).
    const response = await this.client.patch<ApiResponse<InvoiceDTO>>(`/invoices/${id}`, {
      action: 'cancel'
    })
    return handleApiResponse(response)
  }

  // Renter Statements (Avis d'échéance)
  /**
   * Get renter statements with filtering and pagination.
   *
   * Hits GET /rent-notices which returns the same PaginatedData envelope
   * shape as GET /invoices ({ items, total, page, page_size, total_pages,
   * has_next, has_previous } inside the standard wrapper) — see getInvoices()
   * above for the mirrored implementation.
   */
  async getRenterStatements(filters?: RenterStatementQueryFilters): Promise<RenterStatementPage> {
    const params: Record<string, any> = {}
    if (filters?.renterId) params.renter_id = filters.renterId
    if (filters?.leaseId) params.lease_id = filters.leaseId
    if (filters?.invoiceId) params.invoice_id = filters.invoiceId
    if (filters?.latestPerLease !== undefined) params.latest_per_lease = filters.latestPerLease
    if (filters?.page) params.page = filters.page
    if (filters?.pageSize) params.page_size = filters.pageSize

    const queryParams = buildQueryParams(params)
    const response = await this.client.get<ApiResponse<{
      items: RenterStatementDTO[]
      total: number
      page: number
      page_size: number
      total_pages: number
      has_next: boolean
      has_previous: boolean
    }>>(`/rent-notices?${queryParams}`)
    const data = handleApiResponse(response)

    return {
      items: data.items || [],
      total: data.total || 0,
      page: data.page || 1,
      pageSize: data.page_size || 20,
      totalPages: data.total_pages || 0,
      hasNext: data.has_next || false,
      hasPrevious: data.has_previous || false
    }
  }

  /**
   * Generate (and persist) the renter statement's avis d'échéance PDF.
   * Idempotent — safe to call again once has_pdf is already true. Requires
   * financial:update permission on the backend.
   */
  async generateRenterStatement(id: string): Promise<RenterStatementDTO> {
    const response = await this.client.patch<ApiResponse<RenterStatementDTO>>(`/rent-notices/${id}`, {
      action: 'generate'
    })
    return handleApiResponse(response)
  }

  /**
   * Render the rent notice's PDF again (after a template or document settings
   * change). The notice keeps its number. Requires financial:update.
   */
  async regenerateRenterStatement(id: string): Promise<RenterStatementDTO> {
    const response = await this.client.patch<ApiResponse<RenterStatementDTO>>(`/rent-notices/${id}`, {
      action: 'regenerate'
    })
    return handleApiResponse(response)
  }

  /** The rent notice issued for an invoice's period, or null when it has none. */
  async getRentNoticeForInvoice(invoiceId: string): Promise<RenterStatementDTO | null> {
    const page = await this.getRenterStatements({ invoiceId })
    return page.items[0] ?? null
  }

  /**
   * Get a presigned download URL for a renter statement's generated PDF.
   * The backend returns HTTP 404 if the document hasn't been generated yet —
   * callers should only reach this once `has_pdf` is true (generate first
   * otherwise).
   */
  async getRenterStatementDocumentUrl(id: string): Promise<string> {
    const response = await this.client.get<ApiResponse<{ download_url: string }>>(`/rent-notices/${id}/document`)
    return handleApiResponse(response).download_url
  }

  /**
   * Agency: fetch the avis PDF bytes (same-origin) for inline preview in an
   * iframe. Streamed through the API so it works regardless of whether the
   * presigned storage URL is browser-reachable — the same approach as the shared
   * file-preview modal. The PDF is ensured server-side, so this works even for a
   * statement whose PDF hadn't been rendered yet.
   */
  async getRenterStatementDocumentBlob(id: string): Promise<Blob> {
    const response = await this.client.get(`/rent-notices/${id}/document/content`, {
      responseType: 'blob'
    })
    return response.data
  }

  /**
   * Email the renter that their avis d'échéance is available, directing them to
   * the portal to view/download it (the email carries no attachment). The PDF is
   * ensured server-side first. Requires financial:update permission. The backend
   * returns 422 (RENTER_NO_EMAIL) when the renter has no deliverable email —
   * callers should gate the action on `can_send` to avoid that path.
   */
  async sendRenterStatement(id: string, recipientEmail?: string): Promise<RenterStatementDTO> {
    const response = await this.client.patch<ApiResponse<RenterStatementDTO>>(`/rent-notices/${id}`, {
      action: 'send',
      ...(recipientEmail ? { recipient_email: recipientEmail } : {})
    })
    return handleApiResponse(response)
  }

  /**
   * Renter portal: list the authenticated renter's own avis d'échéance (all
   * periods, newest first). Self-scoped — hits GET /renters/me/rent-notices, which
   * is allowlisted for renters and needs no financial:* permission.
   */
  async getMyRenterStatements(page = 1, pageSize = 20): Promise<RenterStatementPage> {
    const queryParams = buildQueryParams({ page, page_size: pageSize })
    const response = await this.client.get<ApiResponse<{
      items: RenterStatementDTO[]
      total: number
      page: number
      page_size: number
      total_pages: number
      has_next: boolean
      has_previous: boolean
    }>>(`/renters/me/rent-notices?${queryParams}`)
    const data = handleApiResponse(response)

    return {
      items: data.items || [],
      total: data.total || 0,
      page: data.page || 1,
      pageSize: data.page_size || 20,
      totalPages: data.total_pages || 0,
      hasNext: data.has_next || false,
      hasPrevious: data.has_previous || false
    }
  }

  /**
   * Renter portal: presigned download URL for one of the authenticated renter's
   * own avis d'échéance. Hits GET /renters/me/rent-notices/:id/document, which
   * generates the PDF on demand if it hasn't been rendered yet, so this never
   * 404s for a statement the renter owns.
   */
  async getMyRenterStatementDocumentUrl(id: string): Promise<string> {
    const response = await this.client.get<ApiResponse<{ download_url: string }>>(`/renters/me/rent-notices/${id}/document`)
    return handleApiResponse(response).download_url
  }

  /**
   * Renter portal: fetch the caller's own avis PDF bytes (same-origin) for inline
   * preview. Hits GET /renters/me/rent-notices/:id/document/content, which generates
   * the PDF on demand if needed.
   */
  async getMyRenterStatementDocumentBlob(id: string): Promise<Blob> {
    const response = await this.client.get(`/renters/me/rent-notices/${id}/document/content`, {
      responseType: 'blob'
    })
    return response.data
  }

  /**
   * Create a new invoice
   */
  async createInvoice(invoiceData: CreateInvoiceRequest): Promise<Invoice> {
    try {
      const response = await this.client.post<ApiResponse<Invoice>>('/invoices', invoiceData)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Create invoice API call failed, returning mock data for demo:', error.message)
      return this.getMockCreatedInvoice(invoiceData)
    }
  }

  /**
   * Update an existing invoice
   */
  async updateInvoice(id: string, updates: UpdateInvoiceRequest): Promise<Invoice> {
    try {
      const response = await this.client.patch<ApiResponse<Invoice>>(`/invoices/${id}`, updates)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update invoice API call failed, returning mock data for demo:', error.message)
      return this.getMockInvoice(id)
    }
  }

  /**
   * Delete an invoice
   */
  async deleteInvoice(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/invoices/${id}`)
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete invoice')
    }
  }

  /**
   * Send invoice reminder
   */
  async sendInvoiceReminder(id: string, reminderType: 'gentle' | 'firm' | 'final'): Promise<void> {
    try {
      const response = await this.client.post<ApiResponse<void>>(
        `/invoices/${id}/remind`,
        { reminderType }
      )
      handleApiResponse(response)
    } catch (error: any) {
      console.warn('Send reminder API call failed:', error.message)
    }
  }

  /**
   * Process invoice payment
   */
  async processPayment(paymentData: PaymentRequest): Promise<InvoicePayment> {
    try {
      const response = await this.client.post<ApiResponse<InvoicePayment>>('/invoices/payments', paymentData)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Process payment API call failed, returning mock data for demo:', error.message)
      return this.getMockPayment(paymentData.invoiceId)
    }
  }

  /**
   * Get invoice payments
   */
  async getInvoicePayments(invoiceId: string): Promise<InvoicePayment[]> {
    try {
      const response = await this.client.get<ApiResponse<InvoicePayment[]>>(`/invoices/${invoiceId}/payments`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get payments API call failed, returning mock data for demo:', error.message)
      return this.getMockPayments(invoiceId)
    }
  }

  /**
   * Bulk invoice actions
   */
  async bulkInvoiceAction(bulkAction: BulkInvoiceAction): Promise<{ success: number; failed: number }> {
    try {
      const response = await this.client.post<ApiResponse<{ success: number; failed: number }>>(
        '/invoices/bulk-action',
        bulkAction
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Bulk action API call failed, returning mock success for demo:', error.message)
      return { success: bulkAction.invoiceIds.length, failed: 0 }
    }
  }

  /**
   * Generate invoice PDF
   */
  async generateInvoicePDF(id: string): Promise<Blob> {
    try {
      const response = await this.client.get(`/invoices/${id}/pdf`, {
        responseType: 'blob'
      })
      return response.data
    } catch (error: any) {
      console.warn('Generate PDF API call failed:', error.message)
      return new Blob(['Mock Invoice PDF'], { type: 'application/pdf' })
    }
  }

  /**
   * Upload invoice attachments
   */
  async uploadInvoiceAttachments(
    invoiceId: string,
    files: File[],
    onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void
  ): Promise<any[]> {
    try {
      const response = await uploadFiles(
        this.client,
        `/invoices/${invoiceId}/attachments`,
        files,
        {
          allowedTypes: ['application/pdf', 'image/jpeg', 'image/png', 'application/msword',
                        'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
                        'text/csv', 'application/vnd.ms-excel'],
          maxSize: 10 * 1024 * 1024, // 10MB
          onProgress
        }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Upload attachments API call failed, returning mock data for demo:', error.message)
      return this.getMockAttachments(invoiceId)
    }
  }

  /**
   * Get invoice statistics
   */
  async getInvoiceStatistics(dateFrom?: string, dateTo?: string): Promise<InvoiceStatistics> {
    try {
      const queryParams = buildQueryParams({ dateFrom, dateTo })
      const response = await this.client.get<ApiResponse<InvoiceStatistics>>(
        `/invoices/statistics?${queryParams}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get statistics API call failed, returning mock data for demo:', error.message)
      return this.getMockInvoiceStatistics()
    }
  }

  /**
   * Get overdue invoices
   */
  async getOverdueInvoices(): Promise<Invoice[]> {
    try {
      const response = await this.client.get<ApiResponse<Invoice[]>>('/invoices/overdue')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get overdue invoices API call failed, returning mock data for demo:', error.message)
      return this.getMockOverdueInvoices()
    }
  }

  /**
   * Get upcoming invoices
   */
  async getUpcomingInvoices(daysAhead: number = 30): Promise<Invoice[]> {
    try {
      const response = await this.client.get<ApiResponse<Invoice[]>>(`/invoices/upcoming?days=${daysAhead}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get upcoming invoices API call failed, returning mock data for demo:', error.message)
      return this.getMockUpcomingInvoices(daysAhead)
    }
  }

  /**
   * Get recurring invoices
   */
  async getRecurringInvoices(): Promise<Invoice[]> {
    try {
      const response = await this.client.get<ApiResponse<Invoice[]>>('/invoices/recurring')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get recurring invoices API call failed, returning mock data for demo:', error.message)
      return this.getMockRecurringInvoices()
    }
  }

  /**
   * Export invoices
   */
  async exportInvoices(format: 'csv' | 'excel' | 'pdf', filters?: InvoiceFilters): Promise<void> {
    try {
      const queryParams = buildQueryParams({ format, ...filters })
      const response = await this.client.get(`/invoices/export?${queryParams}`, {
        responseType: 'blob'
      })
      
      const blob = response.data
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `invoices-${Date.now()}.${format}`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    } catch (error: any) {
      console.warn('Export invoices API call failed, creating mock export for demo:', error.message)
      this.createMockExport(format, filters)
    }
  }

  // Mock data methods for demo purposes
  private getMockInvoices(filters?: InvoiceFilters): InvoiceListResponse {
    const mockInvoices = this.getAllMockInvoices()
    
    let filtered = mockInvoices
    if (filters?.status) {
      const statuses = Array.isArray(filters.status) ? filters.status : [filters.status]
      filtered = filtered.filter(i => statuses.includes(i.status))
    }
    if (filters?.type) {
      const types = Array.isArray(filters.type) ? filters.type : [filters.type]
      filtered = filtered.filter(i => types.includes(i.type))
    }
    if (filters?.propertyId) {
      filtered = filtered.filter(i => i.propertyId === filters.propertyId)
    }
    if (filters?.tenantId) {
      filtered = filtered.filter(i => i.tenantId === filters.tenantId)
    }
    if (filters?.isOverdue) {
      const now = new Date()
      filtered = filtered.filter(i => new Date(i.dueDate) < now && i.status !== 'paid')
    }
    
    const page = filters?.page || 1
    const limit = filters?.limit || 10
    const start = (page - 1) * limit
    const paginated = filtered.slice(start, start + limit)
    
    return {
      invoices: paginated,
      total: filtered.length,
      page,
      limit,
      hasMore: start + limit < filtered.length
    }
  }

  private getMockInvoice(id: string): Invoice {
    const invoices = this.getAllMockInvoices()
    return invoices.find(i => i.id === id) || invoices[0]
  }

  private getMockCreatedInvoice(data: CreateInvoiceRequest): Invoice {
    return {
      id: `inv-${Date.now()}`,
      invoiceNumber: `INV-${Date.now().toString().slice(-6)}`,
      propertyId: data.propertyId,
      propertyName: 'Mock Property',
      propertyAddress: '123 Main St',
      tenantId: data.tenantId,
      tenantName: 'John Tenant',
      tenantEmail: 'john@example.com',
      leaseId: data.leaseId,
      type: data.type,
      status: 'draft',
      issueDate: data.issueDate,
      dueDate: data.dueDate,
      amount: data.amount,
      taxAmount: data.taxAmount || 0,
      totalAmount: data.amount + (data.taxAmount || 0),
      currency: data.currency,
      description: data.description,
      lineItems: data.lineItems.map((item, index) => ({
        id: `item-${index}`,
        ...item
      })),
      payments: [],
      discounts: data.discounts?.map((discount, index) => ({
        id: `discount-${index}`,
        ...discount
      })) || [],
      lateFees: [],
      notes: data.notes,
      attachments: [],
      recurringSchedule: data.recurringSchedule ? {
        ...data.recurringSchedule,
        currentOccurrence: 1,
        nextDueDate: data.dueDate
      } : undefined,
      remindersSent: 0,
      createdBy: 'current-user',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  }

  private getMockPayment(invoiceId: string): InvoicePayment {
    return {
      id: `pay-${Date.now()}`,
      invoiceId,
      amount: 2500,
      paymentDate: new Date().toISOString(),
      paymentMethod: 'bank_transfer',
      transactionId: `TXN-${Date.now()}`,
      status: 'completed',
      createdBy: 'current-user'
    }
  }

  private getMockPayments(invoiceId: string): InvoicePayment[] {
    return [
      {
        id: 'pay-1',
        invoiceId,
        amount: 2500,
        paymentDate: '2024-01-15T10:30:00Z',
        paymentMethod: 'bank_transfer',
        transactionId: 'TXN-12345',
        status: 'completed',
        createdBy: 'tenant-1'
      }
    ]
  }

  private getMockAttachments(invoiceId: string): any[] {
    return [
      {
        id: 'att-1',
        filename: 'lease-agreement.pdf',
        url: '/mock-documents/lease.pdf',
        size: 1024000,
        mimeType: 'application/pdf',
        uploadedAt: new Date().toISOString(),
        uploadedBy: 'current-user'
      }
    ]
  }

  private getMockInvoiceStatistics(): InvoiceStatistics {
    return {
      total: 120,
      totalAmount: 285000,
      paidAmount: 240000,
      outstandingAmount: 45000,
      overdueAmount: 15000,
      byStatus: {
        'draft': { count: 5, amount: 12500 },
        'pending': { count: 8, amount: 18000 },
        'sent': { count: 12, amount: 28000 },
        'viewed': { count: 6, amount: 14500 },
        'partial_paid': { count: 3, amount: 7500 },
        'paid': { count: 80, amount: 195000 },
        'overdue': { count: 5, amount: 8500 },
        'cancelled': { count: 1, amount: 1000 },
        'refunded': { count: 0, amount: 0 }
      },
      byType: {
        'rent': { count: 85, amount: 212500 },
        'utilities': { count: 15, amount: 22500 },
        'maintenance': { count: 8, amount: 12000 },
        'late_fee': { count: 5, amount: 2500 },
        'security_deposit': { count: 4, amount: 8000 },
        'pet_fee': { count: 2, amount: 500 },
        'parking': { count: 1, amount: 1500 },
        'amenities': { count: 0, amount: 0 },
        'other': { count: 0, amount: 0 }
      },
      averagePaymentTime: 12.5,
      collectionRate: 94.2,
      monthlyRevenue: 28500,
      projectedRevenue: 342000
    }
  }

  private getMockOverdueInvoices(): Invoice[] {
    const invoices = this.getAllMockInvoices()
    return invoices.filter(i => i.status === 'overdue').slice(0, 5)
  }

  private getMockUpcomingInvoices(daysAhead: number): Invoice[] {
    const invoices = this.getAllMockInvoices()
    const futureDate = new Date()
    futureDate.setDate(futureDate.getDate() + daysAhead)
    
    return invoices.filter(i => {
      const dueDate = new Date(i.dueDate)
      return dueDate <= futureDate && i.status !== 'paid'
    }).slice(0, 10)
  }

  private getMockRecurringInvoices(): Invoice[] {
    const invoices = this.getAllMockInvoices()
    return invoices.filter(i => i.recurringSchedule).slice(0, 8)
  }

  private createMockExport(format: string, filters?: InvoiceFilters): void {
    const invoices = this.getMockInvoices(filters).invoices
    const data = JSON.stringify(invoices, null, 2)
    const blob = new Blob([data], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `invoices-export-${Date.now()}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  private getAllMockInvoices(): Invoice[] {
    const now = new Date()
    const lastMonth = new Date(now.getFullYear(), now.getMonth() - 1, now.getDate())
    const nextMonth = new Date(now.getFullYear(), now.getMonth() + 1, now.getDate())
    
    return [
      {
        id: 'inv-1',
        invoiceNumber: 'INV-001234',
        propertyId: 'prop-1',
        propertyName: 'Modern Downtown Apartment',
        propertyAddress: '123 Main Street, Unit 5A',
        tenantId: 'tenant-1',
        tenantName: 'John Smith',
        tenantEmail: 'john.smith@example.com',
        leaseId: 'lease-1',
        type: 'rent',
        status: 'paid',
        issueDate: lastMonth.toISOString(),
        dueDate: new Date(lastMonth.getTime() + 5 * 24 * 60 * 60 * 1000).toISOString(),
        paidDate: new Date(lastMonth.getTime() + 3 * 24 * 60 * 60 * 1000).toISOString(),
        amount: 2500,
        taxAmount: 125,
        totalAmount: 2625,
        currency: getDefaultCurrency(),
        description: 'Monthly rent for January 2024',
        lineItems: [
          {
            id: 'item-1',
            description: 'Monthly Rent',
            quantity: 1,
            unitPrice: 2500,
            totalPrice: 2500,
            category: 'rent',
            propertyId: 'prop-1',
            leaseId: 'lease-1'
          },
          {
            id: 'item-2',
            description: 'Parking Fee',
            quantity: 1,
            unitPrice: 100,
            totalPrice: 100,
            category: 'parking',
            propertyId: 'prop-1'
          }
        ],
        payments: [
          {
            id: 'pay-1',
            invoiceId: 'inv-1',
            amount: 2625,
            paymentDate: new Date(lastMonth.getTime() + 3 * 24 * 60 * 60 * 1000).toISOString(),
            paymentMethod: 'bank_transfer',
            transactionId: 'TXN-ABC123',
            status: 'completed',
            createdBy: 'tenant-1'
          }
        ],
        discounts: [],
        lateFees: [],
        attachments: [],
        recurringSchedule: {
          frequency: 'monthly',
          interval: 1,
          startDate: lastMonth.toISOString(),
          nextDueDate: nextMonth.toISOString(),
          currentOccurrence: 2
        },
        remindersSent: 1,
        lastReminderDate: new Date(lastMonth.getTime() + 2 * 24 * 60 * 60 * 1000).toISOString(),
        createdBy: 'user-1',
        createdAt: lastMonth.toISOString(),
        updatedAt: new Date(lastMonth.getTime() + 3 * 24 * 60 * 60 * 1000).toISOString()
      },
      {
        id: 'inv-2',
        invoiceNumber: 'INV-001235',
        propertyId: 'prop-2',
        propertyName: 'Suburban Family House',
        propertyAddress: '456 Oak Avenue',
        tenantId: 'tenant-2',
        tenantName: 'Jane Doe',
        tenantEmail: 'jane.doe@example.com',
        leaseId: 'lease-2',
        type: 'rent',
        status: 'overdue',
        issueDate: lastMonth.toISOString(),
        dueDate: new Date(lastMonth.getTime() + 5 * 24 * 60 * 60 * 1000).toISOString(),
        amount: 3200,
        taxAmount: 160,
        totalAmount: 3360,
        currency: getDefaultCurrency(),
        description: 'Monthly rent for January 2024',
        lineItems: [
          {
            id: 'item-3',
            description: 'Monthly Rent',
            quantity: 1,
            unitPrice: 3200,
            totalPrice: 3200,
            category: 'rent',
            propertyId: 'prop-2',
            leaseId: 'lease-2'
          }
        ],
        payments: [],
        discounts: [],
        lateFees: [
          {
            id: 'late-1',
            amount: 160,
            daysOverdue: 15,
            appliedDate: new Date().toISOString(),
            description: '5% late fee for overdue rent'
          }
        ],
        attachments: [],
        remindersSent: 3,
        lastReminderDate: new Date(now.getTime() - 2 * 24 * 60 * 60 * 1000).toISOString(),
        createdBy: 'user-1',
        createdAt: lastMonth.toISOString(),
        updatedAt: new Date(now.getTime() - 2 * 24 * 60 * 60 * 1000).toISOString()
      }
    ]
  }
}

export const financialApi = new FinancialApiService()

// Legacy compatibility - keep static interface for backward compatibility
export const FinancialService = {
  getInvoices: (filters?: InvoiceQueryFilters) => financialApi.getInvoices(filters),
  getInvoice: (id: string) => financialApi.getInvoice(id),
  createInvoice: (data: CreateInvoiceRequest) => financialApi.createInvoice(data),
  updateInvoice: (id: string, updates: UpdateInvoiceRequest) => financialApi.updateInvoice(id, updates),
  deleteInvoice: (id: string) => financialApi.deleteInvoice(id),
  sendInvoice: (id: string, emailTemplate?: string) => financialApi.sendInvoice(id, emailTemplate),
  sendInvoiceReminder: (id: string, reminderType: any) => financialApi.sendInvoiceReminder(id, reminderType),
  markInvoiceAsPaid: (id: string, paymentDetails: PaymentRequest) => 
    financialApi.markInvoiceAsPaid(id, paymentDetails),
  processPayment: (paymentData: PaymentRequest) => financialApi.processPayment(paymentData),
  getInvoicePayments: (invoiceId: string) => financialApi.getInvoicePayments(invoiceId),
  bulkInvoiceAction: (bulkAction: BulkInvoiceAction) => financialApi.bulkInvoiceAction(bulkAction),
  generateInvoicePDF: (id: string) => financialApi.generateInvoicePDF(id),
  uploadInvoiceAttachments: (invoiceId: string, files: File[], onProgress?: any) =>
    financialApi.uploadInvoiceAttachments(invoiceId, files, onProgress),
  getInvoiceStatistics: (dateFrom?: string, dateTo?: string) => 
    financialApi.getInvoiceStatistics(dateFrom, dateTo),
  getOverdueInvoices: () => financialApi.getOverdueInvoices(),
  getUpcomingInvoices: (daysAhead?: number) => financialApi.getUpcomingInvoices(daysAhead),
  getRecurringInvoices: () => financialApi.getRecurringInvoices(),
  exportInvoices: (format: 'csv' | 'excel' | 'pdf', filters?: InvoiceFilters) =>
    financialApi.exportInvoices(format, filters)
}