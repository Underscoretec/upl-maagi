import { apiClient } from './apiClient'
import type { AxiosInstance } from 'axios'
import type {
  Owner,
  CreateOwnerInput,
  UpdateOwnerInput,
  OwnerFilters,
  CreateBankAccountInput,
  UpdateBankAccountInput,
  BankAccount,
  BulkOwnerImportRow,
  BulkOwnerImportResult,
  BulkStatusUpdateResponse,
  FinancialStatement,
  OwnerBalance,
  FinancialSummary,
  PaymentSchedule,
  UpdatePaymentScheduleInput,
  RentalIncome,
  StatementExpense,
  StatementAdjustment,
  ProcessPaymentWavePayload,
  PaymentWaveResponse,
  PaymentWaveSchedule,
  CreateTransferOrderPayload,
  TransferOrderResponse,
  OwnerHomeDashboard,
  OwnerPortalPropertiesResponse,
  OwnerPortalStatementsResponse,
  OwnerPortalDocumentsResponse,
} from '@/types/owner'
import type { OwnerPropertyCombinedRow, OwnerRenterCombinedRow } from '@/utils/csvParser'
import { eventBus } from '@/utils/event-bus'
import { toast } from '@/utils/toast'
import teamInvitationApi from '@/services/teamInvitationApi'

interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}

/** Map category/label to backend OwnerExpenseType */
function mapCategoryToExpenseType(category: string): string {
  const c = (category || '').toLowerCase()
  if (c.includes('maintenance')) return 'maintenance'
  if (c.includes('repair')) return 'repair'
  if (c.includes('insurance')) return 'insurance'
  if (c.includes('utility') || c.includes('utilities')) return 'utility'
  if (c.includes('tax')) return 'tax'
  if (c.includes('fee') || c.includes('commission')) return 'fee'
  return 'other'
}

class OwnerApiService {
  private client: AxiosInstance

  constructor() {
    this.client = apiClient
  }

  // ========== Owner portal /me endpoints (for owner dashboard – correct endpoints for signed-in owner) ==========

  /** GET /owners/me/home – aggregated dashboard: profile, financial summary, alerts */
  async getMyHome(): Promise<OwnerHomeDashboard> {
    const response = await this.client.get<ApiResponse<OwnerHomeDashboard>>('/owners/me/home')
    return response.data.data
  }

  /** GET /owners/me/properties – properties for the authenticated owner */
  async getMyProperties(params?: {
    page?: number
    limit?: number
    status?: string
  }): Promise<OwnerPortalPropertiesResponse> {
    const response = await this.client.get<ApiResponse<OwnerPortalPropertiesResponse>>(
      '/owners/me/properties',
      {
        params: params ?? { page: 1, limit: 500 },
      },
    )
    return response.data.data
  }

  /** GET /owners/me/financial/summary – financial summary for the authenticated owner */
  async getMyFinancialSummary(params?: {
    start_date?: string
    end_date?: string
    period?: string
  }): Promise<unknown> {
    const response = await this.client.get<ApiResponse<unknown>>('/owners/me/financial/summary', {
      params: params ?? {},
    })
    return response.data.data
  }

  /** GET /owners/me/financial/statements – financial statements (documents) for the authenticated owner */
  async getMyStatements(params?: {
    page?: number
    limit?: number
    year?: number
    month?: number
    status?: string
  }): Promise<OwnerPortalStatementsResponse> {
    const response = await this.client.get<ApiResponse<OwnerPortalStatementsResponse>>(
      '/owners/me/financial/statements',
      {
        params: params ?? { page: 1, limit: 20 },
      },
    )
    return response.data.data
  }

  /** GET /owners/me/documents – legal documents for the authenticated owner */
  async getMyDocuments(params?: {
    page?: number
    limit?: number
  }): Promise<OwnerPortalDocumentsResponse> {
    const response = await this.client.get<ApiResponse<OwnerPortalDocumentsResponse>>(
      '/owners/me/documents',
      {
        params: params ?? { page: 1, limit: 20 },
      },
    )
    return response.data.data
  }

  /** GET /owners/me/analytics – revenue & occupancy trends (6-month series) */
  async getMyAnalytics(): Promise<{
    revenue_trend: Array<{ month: string; value: number }>
    occupancy_trend: Array<{ month: string; value: number }>
    total_properties: number
    total_units: number
    occupied_units: number
    available_units: number
    occupancy_rate: number
    monthly_revenue: number
    collection_rate: number
    currency?: string
  }> {
    const response = await this.client.get<ApiResponse<{
      revenue_trend: Array<{ month: string; value: number }>
      occupancy_trend: Array<{ month: string; value: number }>
      total_properties: number
      total_units: number
      occupied_units: number
      available_units: number
      occupancy_rate: number
      monthly_revenue: number
      collection_rate: number
      currency?: string
    }>>('/owners/me/analytics')
    return response.data.data
  }

  /** GET /owners/me/maintenance – maintenance requests scoped to owner */
  async getMyMaintenance(params?: {
    property_id?: string
    limit?: number
  }): Promise<Array<Record<string, unknown>>> {
    const response = await this.client.get<{ data: Array<Record<string, unknown>> } | ApiResponse<Array<Record<string, unknown>>>>(
      '/owners/me/maintenance',
      { params: params ?? {} },
    )
    const payload = response.data as { data?: Array<Record<string, unknown>> }
    return payload?.data ?? []
  }

  /** GET /owners/me/payments – tenant payment statuses for owner properties */
  async getMyPayments(params?: {
    page?: number
    limit?: number
    property_id?: string
    status?: string
    start_date?: string
    end_date?: string
  }): Promise<{ payments: Array<Record<string, unknown>>; total: number }> {
    const response = await this.client.get<ApiResponse<{ payments: Array<Record<string, unknown>>; total: number }>>(
      '/owners/me/payments',
      { params: params ?? { page: 1, limit: 20 } },
    )
    return response.data.data ?? { payments: [], total: 0 }
  }

  /** GET /owners/me/payments/overdue – overdue payments on owner properties */
  async getMyOverduePayments(): Promise<Array<Record<string, unknown>>> {
    const response = await this.client.get<ApiResponse<Array<Record<string, unknown>>>>(
      '/owners/me/payments/overdue',
    )
    return response.data.data ?? []
  }

  /** GET /owners/me/engagements – active management agreements */
  async getMyEngagements(): Promise<Array<Record<string, unknown>>> {
    const response = await this.client.get<ApiResponse<Array<Record<string, unknown>>>>(
      '/owners/me/engagements',
    )
    return response.data.data ?? []
  }

  /** GET /owners/me/agreements – management agreements list */
  async getMyAgreements(): Promise<Array<Record<string, unknown>>> {
    const response = await this.client.get<ApiResponse<Array<Record<string, unknown>>>>(
      '/owners/me/agreements',
    )
    return response.data.data ?? []
  }

  /** GET /owners/me/activities/recent – recent activity timeline */
  async getMyRecentActivities(limit = 10): Promise<Array<Record<string, unknown>>> {
    const response = await this.client.get<ApiResponse<Array<Record<string, unknown>>>>(
      '/owners/me/activities/recent',
      { params: { limit } },
    )
    return response.data.data ?? []
  }

  /** GET /owners/me/activities/urgent – urgent items needing attention */
  async getMyUrgentActivities(): Promise<Array<Record<string, unknown>>> {
    const response = await this.client.get<ApiResponse<Array<Record<string, unknown>>>>(
      '/owners/me/activities/urgent',
    )
    return response.data.data ?? []
  }

  /** GET /owners/me/messages/unread-count – unread agency messages */
  async getMyUnreadMessageCount(): Promise<number> {
    const response = await this.client.get<ApiResponse<{ count: number } | number>>(
      '/owners/me/messages/unread-count',
    )
    const data = response.data.data
    if (typeof data === 'number') return data
    return (data as { count?: number })?.count ?? 0
  }

  /** GET /owners/me/messages – list message threads */
  async getMyMessages(params?: { page?: number; limit?: number }): Promise<Array<Record<string, unknown>>> {
    const response = await this.client.get<ApiResponse<Array<Record<string, unknown>> | { messages: Array<Record<string, unknown>> }>>(
      '/owners/me/messages',
      { params: params ?? { page: 1, limit: 20 } },
    )
    const data = response.data.data
    if (Array.isArray(data)) return data
    return (data as { messages?: Array<Record<string, unknown>> })?.messages ?? []
  }

  /**
   * GET /owners/me/reports/annual-statement – month-by-month annual breakdown.
   * Backend uses camelCase JSON: collections.months[12], expenseTotals.months[12],
   * balanceToRemit.months[12], plus KPIs (recoveryRate, occupancyRate, etc.).
   */
  async getMyAnnualStatement(year?: number): Promise<{
    year: number
    currency: string
    collections: { months: number[]; total: number }
    expenseTotals: { months: number[]; total: number }
    balanceToRemit: { months: number[]; total: number }
    kpis: {
      recoveryRate: number
      netYield: number
      bestMonth: number
      delinquentTenants: number
      totalTenants: number
      occupancyRate: number
    }
    [k: string]: unknown
  }> {
    const response = await this.client.get<ApiResponse<{
      year: number
      currency: string
      collections: { months: number[]; total: number }
      expenseTotals: { months: number[]; total: number }
      balanceToRemit: { months: number[]; total: number }
      kpis: {
        recoveryRate: number
        netYield: number
        bestMonth: number
        delinquentTenants: number
        totalTenants: number
        occupancyRate: number
      }
      [k: string]: unknown
    }>>(
      '/owners/me/reports/annual-statement',
      { params: year ? { year } : {} },
    )
    return response.data.data
  }

  async getOwners(filters?: OwnerFilters): Promise<{ owners: Owner[]; total: number }> {
    try {
      const page = filters?.page ?? 1
      const pageSize = filters?.page_size ?? 10
      const params = {
        page,
        page_size: pageSize,
        ...(filters?.search && { search: filters.search }),
        ...(filters?.owner_type && { owner_type: filters.owner_type }),
        ...(filters?.status && { status: filters.status }),
      }

      const response = await this.client.get<ApiResponse<any>>(
        '/owners',
        { params },
      )
      const data = response.data.data
      return {
        owners: data.items ?? data.owners ?? [],
        total: data.total ?? 0,
      }
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to fetch owners:', axiosError.response?.data || error)
      throw error
    }
  }

  async getOwnerById(id: string): Promise<Owner> {
    try {
      const response = await this.client.get<ApiResponse<Owner>>(`/owners/${id}`)
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to fetch owner:', axiosError.response?.data || error)
      throw error
    }
  }

  /**
   * Get owner with full unmasked data. Requires elevated permission (e.g. finance_manager, agency_admin).
   * GET /owners/:id/full
   */
  async getOwnerFull(id: string): Promise<Owner> {
    const response = await this.client.get<ApiResponse<Owner>>(`/owners/${id}/full`)
    return response.data.data
  }

  async createOwner(data: CreateOwnerInput): Promise<Owner> {
    try {
      const response = await this.client.post<ApiResponse<Owner>>('/owners', data)
      const owner = response.data.data

      // Emit event for owner creation
      if (owner?.id) {
        eventBus.emit('owner:created', {
          ownerId: owner.id,
          owner,
        })
        // Emit data refresh event
        eventBus.emit('data:refresh:owners', {})

        // Show success toast
        toast.success(
          {
            key: 'toasts.owner.created',
            fallback: 'Owner created successfully',
          },
          {
            timeout: 4000,
          },
        )
      }

      return owner
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to create owner:', axiosError.response?.data || error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to create owner'),
        context: 'ownerApi.createOwner',
      })

      // Show error toast
      toast.error(
        {
          key: 'toasts.owner.createFailed',
          fallback: 'Failed to create owner',
        },
        {
          timeout: 5000,
        },
      )

      throw error
    }
  }

  async updateOwner(id: string, data: UpdateOwnerInput): Promise<Owner> {
    try {
      const response = await this.client.put<ApiResponse<Owner>>(`/owners/${id}`, data)
      const owner = response.data.data

      // Emit event for owner update
      eventBus.emit('owner:updated', {
        ownerId: id,
        owner,
      })

      // Check if verification status changed
      if (data.verification_status === 'verified' || owner.verification_status === 'verified') {
        eventBus.emit('owner:verified', {
          ownerId: id,
        })
      }

      // Emit data refresh event
      eventBus.emit('data:refresh:owners', {})

      // Show success toast
      toast.success(
        {
          key: 'toasts.owner.updated',
          fallback: 'Owner updated successfully',
        },
        {
          timeout: 4000,
        },
      )

      return owner
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to update owner:', axiosError.response?.data || error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to update owner'),
        context: 'ownerApi.updateOwner',
      })

      // Show error toast
      toast.error(
        {
          key: 'toasts.owner.updateFailed',
          fallback: 'Failed to update owner',
        },
        {
          timeout: 5000,
        },
      )

      throw error
    }
  }

  /**
   * POST /owners/:id/verify — agency marks an owner's profile as verified.
   * Replaces the old pattern of trying to set `verification_status` via
   * updateOwner (which the backend's UpdateOwner handler ignores).
   */
  async verifyOwner(id: string): Promise<Owner> {
    const response = await this.client.post<ApiResponse<Owner>>(`/owners/${id}/verify`)
    return response.data.data
  }

  /**
   * POST /owners/:id/reject — agency rejects an owner's profile verification.
   */
  async rejectOwner(id: string, reason?: string): Promise<Owner> {
    const body = reason ? { reason } : {}
    const response = await this.client.post<ApiResponse<Owner>>(`/owners/${id}/reject`, body)
    return response.data.data
  }

  async deactivateOwner(id: string): Promise<Owner> {
    try {
      const response = await this.client.put<ApiResponse<Owner>>(`/owners/${id}`, {
        status: 'inactive',
      })
      const owner = response.data.data
      eventBus.emit('owner:deactivated', { ownerId: id })
      eventBus.emit('data:refresh:owners', {})
      toast.success(
        { key: 'toasts.owner.deactivated', fallback: 'Owner deactivated successfully' },
        { timeout: 4000 },
      )
      return owner
    } catch (error: unknown) {
      console.error('Failed to deactivate owner:', error)
      toast.error(
        { key: 'toasts.owner.deactivateFailed', fallback: 'Failed to deactivate owner' },
        { timeout: 5000 },
      )
      throw error
    }
  }

  async activateOwner(id: string): Promise<Owner> {
    try {
      const response = await this.client.put<ApiResponse<Owner>>(`/owners/${id}`, {
        status: 'active',
      })
      const owner = response.data.data
      eventBus.emit('owner:activated', { ownerId: id })
      eventBus.emit('data:refresh:owners', {})
      toast.success(
        { key: 'toasts.owner.activated', fallback: 'Owner activated successfully' },
        { timeout: 4000 },
      )
      return owner
    } catch (error: unknown) {
      console.error('Failed to activate owner:', error)
      toast.error(
        { key: 'toasts.owner.activateFailed', fallback: 'Failed to activate owner' },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Delete owner (soft delete). Backend rejects if owner has any active properties.
   * On success: emits and shows toast. On error: throws with message (e.g. "cannot delete owner with N active properties").
   */
  async deleteOwner(id: string, reason?: string): Promise<void> {
    try {
      const params = reason ? { reason } : {}
      await this.client.delete(`/owners/${id}`, { params })
      eventBus.emit('owner:deleted', { ownerId: id })
      eventBus.emit('data:refresh:owners', {})
      toast.success(
        { key: 'toasts.owner.deleted', fallback: 'Owner deleted successfully' },
        { timeout: 4000 },
      )
    } catch (error: unknown) {
      const axiosError = error as {
        response?: { data?: { message?: string; details?: string }; status?: number }
      }
      const data = axiosError.response?.data
      const message =
        (typeof data?.details === 'string' ? data.details : null) ||
        data?.message ||
        (typeof data === 'string' ? data : null) ||
        'Failed to delete owner'
      throw new Error(message)
    }
  }

  /**
   * Send portal invitation to owner via team invitation API.
   * Creates a bulk invitation with role 'property_owner'.
   * If a pending invitation already exists, automatically resends it.
   */
  async sendOwnerInvitation(ownerId: string, email: string): Promise<void> {
    const normalizedEmail = email.trim()
    const result = await teamInvitationApi.createBulkInvitations([
      { email: normalizedEmail, role: 'property_owner', metadata: { owner_id: ownerId } },
    ])
    if (result.summary.successful > 0) {
      eventBus.emit('owner:invitation-sent', { ownerId })
      return
    }
    const firstError = result.failed?.[0]?.error ?? ''
    const isAlreadyPending =
      firstError.includes('pending invitation already exists') ||
      firstError.includes('invitation_already_exists')
    if (result.summary.failed > 0 && isAlreadyPending) {
      const { invitations } = await teamInvitationApi.listInvitations({
        email: normalizedEmail,
        status: 'pending',
      })
      const pending = invitations.find(
        (inv) =>
          inv.email.toLowerCase() === normalizedEmail.toLowerCase() && inv.status === 'pending',
      )
      if (pending) {
        await teamInvitationApi.resendInvitation(pending.id)
        eventBus.emit('owner:invitation-sent', { ownerId })
        return
      }
    }
    throw new Error(firstError || 'Failed to create invitation')
  }

  /**
   * Resend portal invitation to owner. Finds pending invitation by email and resends it.
   */
  async resendOwnerInvitation(ownerId: string, email: string): Promise<void> {
    const normalizedEmail = email.trim()
    const { invitations } = await teamInvitationApi.listInvitations({
      email: normalizedEmail,
      status: 'pending',
    })
    const pending = invitations.find(
      (inv) =>
        inv.email.toLowerCase() === normalizedEmail.toLowerCase() && inv.status === 'pending',
    )
    if (pending) {
      await teamInvitationApi.resendInvitation(pending.id)
      eventBus.emit('owner:invitation-sent', { ownerId })
      return
    }
    throw new Error('No pending invitation found to resend. Send an invitation first.')
  }

  /**
   * Bulk update owner status (active/inactive). PATCH /owners/bulk-status.
   */
  async bulkUpdateOwnerStatus(
    ownerIds: string[],
    status: 'active' | 'inactive',
    reason?: string,
  ): Promise<BulkStatusUpdateResponse> {
    const response = await this.client.patch<ApiResponse<BulkStatusUpdateResponse>>(
      '/owners/bulk-status',
      {
        owner_ids: ownerIds,
        status,
        ...(reason && { reason }),
      },
    )
    const data = response.data.data
    eventBus.emit('data:refresh:owners', {})
    return data
  }

  async getOwnersCount(): Promise<number> {
    try {
      const response = await this.getOwners({ page: 1, page_size: 1 })
      return response.total || 0
    } catch (error: unknown) {
      const err = error as { response?: { status?: number } }
      if (err?.response?.status === 403) throw error
      console.error('Failed to fetch owners count:', err?.response || error)
      return 0
    }
  }

  // Bank Account Management
  async createBankAccount(ownerId: string, data: CreateBankAccountInput): Promise<BankAccount> {
    try {
      const response = await this.client.post<ApiResponse<BankAccount>>(
        `/owners/${ownerId}/bank-accounts`,
        data,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to create bank account:', axiosError.response?.data || error)
      throw error
    }
  }

  async getBankAccounts(ownerId: string): Promise<BankAccount[]> {
    try {
      const response = await this.client.get<ApiResponse<BankAccount[]>>(
        `/owners/${ownerId}/bank-accounts`,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to fetch bank accounts:', axiosError.response?.data || error)
      throw error
    }
  }

  /**
   * Get bank accounts with full unmasked data. Requires elevated permission.
   * GET /owners/:id/bank-accounts/full
   */
  async getBankAccountsFull(ownerId: string): Promise<BankAccount[]> {
    const response = await this.client.get<ApiResponse<BankAccount[]>>(
      `/owners/${ownerId}/bank-accounts/full`,
    )
    return response.data.data
  }

  async updateBankAccount(
    ownerId: string,
    accountId: string,
    data: UpdateBankAccountInput,
  ): Promise<BankAccount> {
    try {
      const response = await this.client.patch<ApiResponse<BankAccount>>(
        `/owners/${ownerId}/bank-accounts/${accountId}`,
        data,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to update bank account:', axiosError.response?.data || error)
      throw error
    }
  }

  async deleteBankAccount(ownerId: string, accountId: string): Promise<void> {
    try {
      await this.client.delete(`/owners/${ownerId}/bank-accounts/${accountId}`)
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to delete bank account:', axiosError.response?.data || error)
      throw error
    }
  }

  /**
   * Get owner-scoped analytics: revenue (sourced from active leases), occupancy
   * trend, monthly revenue, and the property breakdown (for_rent/sale counts,
   * total_value, available_units). Replaces the deprecated /properties/stats
   * endpoint which returned monthly_revenue=0 (Issue #254).
   *
   * GET /api/v1/owners/:id/analytics
   */
  async getOwnerAnalytics(ownerId: string): Promise<Record<string, unknown>> {
    const response = await this.client.get<ApiResponse<Record<string, unknown>>>(
      `/owners/${ownerId}/analytics`,
    )
    return response.data.data
  }

  /**
   * Upload a document for a specific owner (agency-side onboarding/verification flow).
   * Backend stores under the owner and runs the same document pipeline as /me uploads.
   *
   * POST /api/v1/owners/:id/documents
   */
  async uploadOwnerDocument(
    ownerId: string,
    file: File,
    metadata?: { document_type?: string; description?: string; category?: string },
  ): Promise<Record<string, unknown>> {
    const formData = new FormData()
    formData.append('file', file)
    if (metadata?.document_type) formData.append('document_type', metadata.document_type)
    if (metadata?.description) formData.append('description', metadata.description)
    if (metadata?.category) formData.append('category', metadata.category)

    const response = await this.client.post<ApiResponse<Record<string, unknown>>>(
      `/owners/${ownerId}/documents`,
      formData,
      { headers: { 'Content-Type': 'multipart/form-data' } },
    )
    return response.data.data
  }

  /**
   * List documents for a specific owner (agency-side view; mirrors /me/documents
   * but scoped to a target owner).
   *
   * GET /api/v1/owners/:id/documents
   */
  async listOwnerDocuments(
    ownerId: string,
    params?: { page?: number; limit?: number },
  ): Promise<Record<string, unknown>> {
    const response = await this.client.get<ApiResponse<Record<string, unknown>>>(
      `/owners/${ownerId}/documents`,
      { params: params ?? { page: 1, limit: 20 } },
    )
    return response.data.data
  }

  // Bulk Import
  async bulkImportOwners(owners: BulkOwnerImportRow[]): Promise<BulkOwnerImportResult> {
    try {
      // Transform bulk import rows to CreateOwnerInput format
      const ownersToCreate = owners.map((row) => {
        const ownerData: CreateOwnerInput = {
          owner_type: row.owner_type,
          first_name: row.first_name,
          last_name: row.last_name,
          company_name: row.company_name,
          manager_name: row.manager_name,
          email: row.email,
          phone: row.phone,
          status: row.status,
          verification_status: row.verification_status || 'pending',
          metadata: {
            notes: row.notes,
            import_date: new Date().toISOString(),
          },
        }

        // Add address if provided
        if (row.address_street || row.address_city) {
          ownerData.address = {
            street: row.address_street || '',
            city: row.address_city || '',
            region: row.address_region || '',
            postal_code: row.address_postal_code || '',
            country: row.address_country || '',
          }
        }

        // Add tax info if provided
        if (row.tax_id || row.tax_type) {
          ownerData.tax_info = {
            tax_id: row.tax_id || '',
            tax_type: row.tax_type || '',
            tax_rate: row.tax_rate,
          }
        }

        // Add document metadata (since we can't upload files in bulk, we track what they have)
        if (!ownerData.metadata) ownerData.metadata = {}
        ownerData.metadata.documents_status = {
          has_identity_card: row.has_identity_card === 'yes',
          has_title_deed: row.has_title_deed === 'yes',
          has_bank_statement: row.has_bank_statement === 'yes',
          has_tax_assessment: row.has_tax_assessment === 'yes',
          has_electricity_bill: row.has_electricity_bill === 'yes',
          has_water_bill: row.has_water_bill === 'yes',
          has_insurance_policy: row.has_insurance_policy === 'yes',
        }

        return ownerData
      })

      const response = await this.client.post<ApiResponse<BulkOwnerImportResult>>(
        '/owners/bulk-import',
        { owners: ownersToCreate },
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to bulk import owners:', axiosError.response?.data || error)
      throw error
    }
  }

  /**
   * Bulk import owners and their properties in a single payload.
   * This expects the backend to handle linkage using identifiers present in the rows.
   */
  async bulkImportOwnersAndProperties(
    rows: OwnerPropertyCombinedRow[],
  ): Promise<ApiResponse<unknown>> {
    try {
      const response = await this.client.post<ApiResponse<unknown>>(
        '/owners/bulk-import-with-properties',
        { rows },
      )
      return response.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error(
        'Failed to bulk import owners & properties:',
        axiosError.response?.data || error,
      )
      throw error
    }
  }

  /**
   * Bulk import owners and renters together.
   */
  async bulkImportOwnersAndRenters(rows: OwnerRenterCombinedRow[]): Promise<ApiResponse<unknown>> {
    try {
      const response = await this.client.post<ApiResponse<unknown>>(
        '/owners/bulk-import-with-renters',
        { rows },
      )
      return response.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to bulk import owners & renters:', axiosError.response?.data || error)
      throw error
    }
  }

  // Financial Statement Operations
  async generateStatement(
    ownerId: string,
    data: {
      period_start: string
      period_end: string
      statement_type?: 'monthly' | 'quarterly' | 'annual'
      /** ISO-4217 code. The backend uses this to scope which expenses /
       *  rental_incomes get attached to the statement record — without it,
       *  totals still compute but `expenses[]` and `rental_incomes[]` come
       *  back empty, which makes the PDF's DÉPENSES table render zero rows
       *  even when the owner has matching expenses for the period. Matches
       *  the PoC's request shape. */
      currency?: string
    },
  ): Promise<FinancialStatement> {
    try {
      // Default to XOF if the caller didn't pass one — tenant-default
      // currency on this product. Avoids backend silently dropping line items.
      const body = { currency: 'XOF', ...data }
      const response = await this.client.post<ApiResponse<FinancialStatement>>(
        `/owners/${ownerId}/statements`,
        body,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to generate statement:', axiosError.response?.data || error)
      throw error
    }
  }

  async listStatements(
    ownerId: string,
    filters?: {
      page?: number
      page_size?: number
      limit?: number
      status?: string
      statement_type?: string
      payment_status?: string
      period_start?: string
      period_end?: string
    },
  ): Promise<{ statements: FinancialStatement[]; total: number }> {
    try {
      const params: Record<string, number | string | undefined> = {
        page: filters?.page ?? 1,
        limit: filters?.limit ?? filters?.page_size ?? 20,
        ...(filters?.statement_type && { statement_type: filters.statement_type }),
        ...(filters?.payment_status && { payment_status: filters.payment_status }),
        ...(filters?.status && { payment_status: filters.status }),
        ...(filters?.period_start && { period_start: filters.period_start }),
        ...(filters?.period_end && { period_end: filters.period_end }),
      }
      const response = await this.client.get<
        ApiResponse<{ statements: FinancialStatement[]; total: number }>
      >(`/owners/${ownerId}/statements`, {
        params,
      })
      const data = response.data.data as { statements?: FinancialStatement[]; total?: number }
      return { statements: data.statements ?? [], total: data.total ?? 0 }
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to list statements:', axiosError.response?.data || error)
      throw error
    }
  }

  async getStatement(ownerId: string, statementId: string): Promise<FinancialStatement> {
    try {
      const response = await this.client.get<ApiResponse<FinancialStatement>>(
        `/owners/${ownerId}/statements/${statementId}`,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to get statement:', axiosError.response?.data || error)
      throw error
    }
  }

  async sendStatement(ownerId: string, statementId: string): Promise<void> {
    try {
      await this.client.post(`/owners/${ownerId}/statements/${statementId}/send`)
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to send statement:', axiosError.response?.data || error)
      throw error
    }
  }

  // Financial Summary
  async getOwnerBalance(ownerId: string): Promise<OwnerBalance> {
    try {
      const response = await this.client.get<ApiResponse<OwnerBalance>>(
        `/owners/${ownerId}/balance`,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to get owner balance:', axiosError.response?.data || error)
      throw error
    }
  }

  async getFinancialSummary(ownerId: string): Promise<FinancialSummary> {
    try {
      const response = await this.client.get<ApiResponse<FinancialSummary>>(
        `/owners/${ownerId}/financial-summary`,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to get financial summary:', axiosError.response?.data || error)
      throw error
    }
  }

  // Payment Schedule
  async getPaymentSchedule(ownerId: string): Promise<PaymentSchedule> {
    try {
      const response = await this.client.get<ApiResponse<PaymentSchedule>>(
        `/owners/${ownerId}/payment-schedule`,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to get payment schedule:', axiosError.response?.data || error)
      throw error
    }
  }

  async updatePaymentSchedule(
    ownerId: string,
    data: UpdatePaymentScheduleInput,
  ): Promise<PaymentSchedule> {
    try {
      const response = await this.client.put<ApiResponse<PaymentSchedule>>(
        `/owners/${ownerId}/payment-schedule`,
        data,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to update payment schedule:', axiosError.response?.data || error)
      throw error
    }
  }

  // Pending Statements
  async getPendingStatements(): Promise<FinancialStatement[]> {
    try {
      const response = await this.client.get<ApiResponse<FinancialStatement[]>>(
        '/owners/pending-statements',
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to get pending statements:', axiosError.response?.data || error)
      throw error
    }
  }

  // Record Rental Income
  async recordRentalIncome(
    ownerId: string,
    statementId: string,
    data: {
      property_id: string
      amount: number
      description: string
      payment_date?: string
      reference?: string
    },
  ): Promise<RentalIncome> {
    try {
      const response = await this.client.post<ApiResponse<RentalIncome>>(
        `/owners/${ownerId}/statements/${statementId}/rental-income`,
        data,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to record rental income:', axiosError.response?.data || error)
      throw error
    }
  }

  // Record Expense (stored under owner statement; optional property_id links expense to property)
  async recordExpense(
    ownerId: string,
    statementId: string,
    data: {
      category: string
      amount: number | { amount: number; currency: string }
      description: string
      expense_date?: string
      invoice_number?: string
      invoice_reference?: string
      vendor?: string
      vendor_name?: string
      requires_approval?: boolean
      notes?: string
      /** Link expense to property (for property-context recording) */
      property_id?: string
      /** Backend expense_type: maintenance | repair | insurance | utility | tax | fee | commission | other */
      expense_type?: string
    },
  ): Promise<StatementExpense> {
    try {
      const amount =
        typeof data.amount === 'object' ? data.amount : { amount: data.amount, currency: 'XOF' }
      const body = {
        category: data.category,
        description: data.description,
        amount,
        expense_type: data.expense_type ?? mapCategoryToExpenseType(data.category),
        invoice_reference: data.invoice_reference ?? data.invoice_number ?? '',
        invoice_date: data.expense_date ? new Date(data.expense_date).toISOString() : undefined,
        vendor_name: data.vendor_name ?? data.vendor ?? '',
        requires_approval: data.requires_approval ?? false,
        notes: data.notes ?? '',
        ...(data.property_id && { property_id: data.property_id }),
      }
      const response = await this.client.post<ApiResponse<StatementExpense>>(
        `/owners/${ownerId}/statements/${statementId}/expenses`,
        body,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to record expense:', axiosError.response?.data || error)
      throw error
    }
  }

  // Record Adjustment
  async recordAdjustment(
    ownerId: string,
    statementId: string,
    data: {
      adjustment_type: 'credit' | 'debit'
      amount: number
      description: string
      adjustment_date?: string
      reference?: string
    },
  ): Promise<StatementAdjustment> {
    try {
      const response = await this.client.post<ApiResponse<StatementAdjustment>>(
        `/owners/${ownerId}/statements/${statementId}/adjustments`,
        data,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to record adjustment:', axiosError.response?.data || error)
      throw error
    }
  }

  // Approve Expense
  async approveExpense(expenseId: string, notes?: string): Promise<StatementExpense> {
    try {
      const response = await this.client.put<ApiResponse<StatementExpense>>(
        `/owners/expenses/${expenseId}/approve`,
        {
          notes,
        },
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to approve expense:', axiosError.response?.data || error)
      throw error
    }
  }

  // Approve Adjustment
  async approveAdjustment(adjustmentId: string, notes?: string): Promise<StatementAdjustment> {
    try {
      const response = await this.client.put<ApiResponse<StatementAdjustment>>(
        `/owners/adjustments/${adjustmentId}/approve`,
        { notes },
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: unknown } }
      console.error('Failed to approve adjustment:', axiosError.response?.data || error)
      throw error
    }
  }

  // Payment waves (tenant-wide payout processing)

  /**
   * Get payment wave schedule for a month. GET /owners/payment-waves/schedule?month=&year=
   */
  async getPaymentWaveSchedule(month: number, year: number): Promise<PaymentWaveSchedule> {
    const response = await this.client.get<ApiResponse<PaymentWaveSchedule>>(
      '/owners/payment-waves/schedule',
      { params: { month, year } },
    )
    return response.data.data
  }

  /**
   * Process a payment wave. POST /owners/payment-waves/process.
   * Tenant ID and processed_by are set by backend from context.
   */
  async processPaymentWave(payload: ProcessPaymentWavePayload): Promise<PaymentWaveResponse> {
    const response = await this.client.post<ApiResponse<PaymentWaveResponse>>(
      '/owners/payment-waves/process',
      payload,
    )
    return response.data.data
  }

  /**
   * Create transfer orders for a batch of statements. POST /owners/transfer-orders.
   * Tenant ID and created_by are set by backend from context.
   */
  async createTransferOrders(payload: CreateTransferOrderPayload): Promise<TransferOrderResponse> {
    const response = await this.client.post<ApiResponse<TransferOrderResponse>>(
      '/owners/transfer-orders',
      payload,
    )
    return response.data.data
  }
}

export const ownerApi = new OwnerApiService()
