import type { AxiosInstance } from 'axios'
import { apiClient } from './apiClient'
import { eventBus } from '@/utils/event-bus'
import { toast } from '@/utils/toast'
import { toMinorUnits, fromMinorUnits } from '@/utils/currency'

interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}

export interface Money {
  amount: number
  currency: string
}

export interface LeaseTerms {
  // Payment Terms
  payment_day?: number
  payment_frequency?: string // 'monthly' | 'quarterly' | 'annually' etc.
  grace_period_days?: number
  late_fee_percentage?: number // In basis points (200 = 2%)
  late_fee_amount?: Money
  // Renewal Terms
  renewable?: boolean
  auto_renewal?: boolean
  auto_renewal_mode?: string // 'new_lease' | 'extend_in_place'
  renewal_notice_period?: number // Days notice for renewal
  rent_increase_on_renewal?: number // Basis points
  // Security Deposit
  security_deposit_refundable?: boolean
  security_deposit_interest?: boolean
  // Property Usage
  pets_allowed?: boolean
  smoking_allowed?: boolean
  max_occupants?: number // Required by backend - must be at least 1
  sublet_allowed?: boolean
  business_use_allowed?: boolean
  // Maintenance & Utilities
  tenant_responsibilities?: string[] // e.g. ['lawn_care', 'snow_removal']
  utilities_included?: string[]
  // Termination
  early_termination_allowed?: boolean
  early_termination_fee?: Money
  termination_notice_days?: number
  // Special
  special_conditions?: string[]
  // Move-in/Move-out
  move_in_inspection_required?: boolean
  move_out_inspection_required?: boolean
}

export type LeaseStatusValue = 'draft' | 'pending' | 'active' | 'expired' | 'terminated' | 'cancelled' | 'renewed'

/** Frequency of a recurring rental fee. Mirrors backend rentalDomain.RecurringFrequency. */
export type RecurringFrequency = 'monthly' | 'quarterly' | 'annually'

/** A recurring or one-time charge attached to a lease (e.g. maintenance, utilities). */
export interface RentalFee {
  /** Optional client-generated id; backend regenerates if omitted. */
  id?: string
  name: string
  description?: string
  amount: Money
  /** 'recurring' for monthly/quarterly/annually; 'one_time' for deposits/move-in. */
  fee_type: 'recurring' | 'one_time'
  /** Required when fee_type is 'recurring'. */
  frequency?: RecurringFrequency
  refundable?: boolean
  mandatory?: boolean
  tax_exempt?: boolean
}

/** Bag of fees stored on a lease's rental_conditions; backend computes total_monthly_charges from this. */
export interface RentalFees {
  one_time_fees?: RentalFee[]
  recurring_fees?: RentalFee[]
}

/**
 * rental_conditions payload accepted by backend create/update endpoints.
 * The backend struct has many fields (parking, gym, hours, etc.) — we
 * type-check the ones we actively use (fees) but allow arbitrary extras
 * so passthrough of preserved fields (e.g. when carrying conditions
 * forward on renewal) stays clean.
 */
export interface RentalConditionsInput {
  fees?: RentalFees
  [key: string]: unknown
}

export interface CreateLeaseRequest {
  /** Unit to lease (required by backend; leases are unit-centric) */
  unit_id: string
  /** Property (optional; backend can derive from unit) */
  property_id?: string
  /** Engagement ID (optional; links lease to a rental engagement/mandate) */
  engagement_id?: string
  /** Renter profile ID (optional; when omitted, lease is created as draft without a renter) */
  renter_id?: string
  monthly_rent: Money
  security_deposit: Money
  start_date: string // RFC3339 datetime string (e.g., "2025-12-24T00:00:00Z")
  end_date: string // RFC3339 datetime string (e.g., "2025-12-24T23:59:59Z")
  lease_terms?: LeaseTerms
  /** Optional recurring/one-time fees (maintenance, utilities, etc.). Backend stores under metadata column. */
  rental_conditions?: RentalConditionsInput
  /** When set and not 'draft', backend uses this instead of default draft. Use 'pending' when renter is assigned. */
  status?: LeaseStatusValue
  // Note: tenant_user_id is DEPRECATED - do not use
}

export interface UpdateLeaseRequest {
  status?: 'draft' | 'pending' | 'active' | 'expired' | 'terminated' | 'cancelled' | 'renewed'
  lease_terms?: LeaseTerms
  /** Optional recurring/one-time fees update (replaces existing fees). */
  rental_conditions?: RentalConditionsInput
  contract_url?: string
}

export interface SignLeaseRequest {
  signed_contract_url: string
}

export interface TerminateLeaseRequest {
  reason: string
  termination_date: string
  notice_days?: number
}

export interface RenewLeaseRequest {
  new_end_date: string
  new_monthly_rent?: Money
  updated_terms?: LeaseTerms
}

export interface CancelLeaseRequest {
  reason: string
}

export interface LeaseValidationError {
  field: string
  code: string
  message: string
}

export interface LeaseValidationResponse {
  is_valid: boolean
  can_activate: boolean
  errors?: LeaseValidationError[]
  warnings?: LeaseValidationError[]
}

export type AmendmentStatus = 'draft' | 'pending_approval' | 'approved' | 'rejected' | 'superseded'
export type AmendmentType =
  | 'rent_change'
  | 'term_extension'
  | 'term_modification'
  | 'party_change'
  | 'other'

export interface LeaseAmendment {
  id: string
  lease_id: string
  amendment_number: string
  effective_date: string
  description: string
  amendment_type: AmendmentType
  previous_rent?: Money
  new_rent?: Money
  new_end_date?: string
  status: AmendmentStatus
  created_at: string
  updated_at: string
}

export interface CreateLeaseAmendmentRequest {
  amendment_type: AmendmentType
  effective_date: string
  description: string
  new_rent?: Money
  new_end_date?: string
  term_changes?: Record<string, unknown>
}

export interface UpdateLeaseAmendmentRequest {
  description?: string
  effective_date?: string
  new_rent?: Money
  new_end_date?: string
  term_changes?: Record<string, unknown>
}

export type TransferType = 'full_transfer' | 'sublease' | 'assignment'
export type DepositAction = 'transfer' | 'refund_and_collect' | 'retain'
export type TransferStatus = 'draft' | 'pending_approval' | 'approved' | 'rejected' | 'completed' | 'cancelled'

export interface LeaseTransfer {
  id: string
  lease_id: string
  from_renter_id?: string
  to_renter_id?: string
  transfer_number?: number | string
  transfer_type: TransferType
  status: TransferStatus
  effective_date: string
  description: string
  deposit_action?: DepositAction
  new_monthly_rent?: Money
  transfer_fee?: Money
  created_at: string
  updated_at: string
}

export interface CreateLeaseTransferRequest {
  to_renter_id: string
  transfer_type: TransferType
  effective_date: string
  description: string
  deposit_action?: DepositAction
  new_monthly_rent?: Money
  transfer_fee?: Money
}

export interface UpdateLeaseTransferRequest {
  description?: string
  effective_date?: string
  deposit_action?: DepositAction
  new_monthly_rent?: Money
  transfer_fee?: Money
  signed_contract_url?: string
}

/** Line item from GET /rental/leases/:id/invoice-preview (backend source of truth for invoice items) */
export interface LeaseInvoicePreviewItem {
  description: string
  quantity: number
  unit_price: { amount: number; currency: string }
  category?: string
  product_code?: string
}

/** Response from GET /api/v1/rental/leases/:id/invoice-preview?month=YYYY-MM */
/**
 * Aggregated payment performance for a lease over a date range.
 * Backend: GET /api/v1/rental/leases/:id/payment-summary?from=YYYY-MM-DD&to=YYYY-MM-DD
 *
 * Powers the agency-side balance card on the lease detail Payments tab.
 * All money values are in minor units of `currency`.
 */
export interface LeasePaymentSummaryBreakdownCharge {
  name: string
  amount: number
}

export interface LeasePaymentSummaryBreakdown {
  base_rent: number
  recurring_charges: number
  total_monthly: number
  charges?: LeasePaymentSummaryBreakdownCharge[]
}

export interface LeasePaymentSummary {
  period: { from: string; to: string }
  total_due: number
  total_paid: number
  total_arrears: number
  total_penalties: number
  total_outstanding: number
  collection_rate: number
  payments_expected: number
  payments_received: number
  payments_overdue: number
  currency: string
  breakdown?: LeasePaymentSummaryBreakdown
}

export interface LeaseInvoicePreview {
  lease_id: string
  property_id?: string
  unit_id?: string
  renter_id?: string
  /** Added by backend PR #445 — display fields for invoice templates */
  property_name?: string
  unit_number?: string
  renter_name?: string
  renter_email?: string
  renter_phone?: string
  month: string
  title: string
  due_date: string
  currency: string
  items: LeaseInvoicePreviewItem[]
  subtotal_amount: { amount: number; currency: string }
  total_amount: { amount: number; currency: string }
  /** Added by backend PR #445 — outstanding from prior periods (overdue/unpaid). */
  arrears_amount?: { amount: number; currency: string }
  /** Added by backend PR #445 — accumulated late-fee penalties. */
  penalties_amount?: { amount: number; currency: string }
}

// Lease Parties (multi-party leases)
export type PartyRole =
  | 'primary_renter'
  | 'co_renter'
  | 'occupant'
  | 'guarantor'
  | 'cosigner'
  | 'authorized_agent'

export interface LeasePartyRenter {
  id: string
  first_name?: string
  last_name?: string
  email?: string
  phone?: string
}

export interface LeaseParty {
  id: string
  tenant_id?: string
  lease_id: string
  renter_id: string
  renter?: LeasePartyRenter
  renter_name?: string
  renter_code?: string
  role: PartyRole
  responsible_share?: number
  is_active: boolean
  joined_at: string
  left_at?: string
  leave_reason?: string
  has_signed: boolean
  signed_at?: string
  signature_url?: string
  notes?: string
  created_by?: string
  created_at: string
  updated_at: string
}

export interface AddLeasePartyRequest {
  renter_id: string
  role: PartyRole
  responsible_share?: number
  notes?: string
}

export interface UpdateLeasePartyRequest {
  role?: PartyRole
  responsible_share?: number
  notes?: string
  has_signed?: boolean
  signature_url?: string
}

export interface Lease {
  id: string
  lease_number?: string // e.g. "LEASE-2024-001", "LSE-20260123-72000"
  tenant_id?: string // User ID (may be present for backward compatibility)
  tenant_user_id?: string // Deprecated, but may still be in responses
  property_id: string
  unit_id?: string
  renter_id: string // Renter profile ID (from renters table)
  landlord_id: string
  monthly_rent: Money
  security_deposit: Money
  /** Computed: monthly_rent + sum of monthly recurring fees from rental_conditions.fees.recurring_fees. Returned by backend. */
  total_monthly_charges?: Money
  start_date: string // Date string in YYYY-MM-DD format
  end_date: string // Date string in YYYY-MM-DD format
  status: 'draft' | 'pending' | 'active' | 'expired' | 'terminated' | 'cancelled' | 'renewed'
  /** Set on the new lease when created via renewal; links to the previous lease. */
  renewed_from_lease_id?: string
  /** Set on the old lease when it has been renewed; links to the new lease. May not be returned by API if not persisted. */
  renewed_to_lease_id?: string
  contract_url?: string
  signed_contract_url?: string
  signed_date?: string
  move_in_date?: string
  move_out_date?: string
  lease_terms?: LeaseTerms
  rental_conditions?: Record<string, unknown>
  /** Display fields from list API (property name, code, unit) */
  property_name?: string
  property_code?: string
  unit_number?: string
  renter_name?: string
  renter_email?: string
  renter_phone?: string
  property?: {
    id: string
    title: string
    address?: {
      street?: string
      city?: string
      country?: string
    }
  }
  tenant?: {
    id: string
    first_name?: string
    last_name?: string
    email?: string
    phone?: string
  }
  created_at: string
  updated_at: string
}

/**
 * Build a human-readable label for a lease (e.g. for dropdowns).
 * Uses property name/code, unit number, dates; never shows raw ID to the user.
 */
export function getLeaseDisplayLabel(lease: Lease): string {
  const parts: string[] = []
  const name =
    (lease.property_name && lease.property_name.trim()) ||
    (lease.property?.title && lease.property.title.trim()) ||
    (lease.property_code && lease.property_code.trim())
  if (name) parts.push(name)
  if (lease.unit_number && String(lease.unit_number).trim()) {
    parts.push(`Unit ${String(lease.unit_number).trim()}`)
  }
  const start = lease.start_date ? String(lease.start_date).slice(0, 10) : ''
  const end = lease.end_date ? String(lease.end_date).slice(0, 10) : ''
  if (start || end) parts.push([start, end].filter(Boolean).join(' – '))
  if (lease.status && lease.status !== 'active') parts.push(`(${lease.status})`)
  if (parts.length === 0) return lease.lease_number || `Lease ${lease.id.slice(-8)}`
  return parts.join(' · ')
}

class LeaseApiService {
  private client: AxiosInstance

  constructor() {
    this.client = apiClient
  }

  private transformAmendment(raw: any): LeaseAmendment {
    return {
      id: raw.id,
      lease_id: raw.lease_id,
      amendment_number: raw.amendment_number || raw.amendmentNumber || '',
      effective_date: raw.effective_date || raw.effectiveDate || '',
      description: raw.description || '',
      amendment_type: raw.amendment_type || raw.amendmentType || 'other',
      previous_rent: raw.previous_rent
        ? {
            amount: fromMinorUnits(raw.previous_rent.amount, raw.previous_rent.currency || 'XOF'),
            currency: raw.previous_rent.currency || 'XOF',
          }
        : undefined,
      new_rent: raw.new_rent
        ? {
            amount: fromMinorUnits(raw.new_rent.amount, raw.new_rent.currency || 'XOF'),
            currency: raw.new_rent.currency || 'XOF',
          }
        : undefined,
      new_end_date: raw.new_end_date || raw.newEndDate || undefined,
      status: raw.status || 'draft',
      created_at: raw.created_at || raw.createdAt || '',
      updated_at: raw.updated_at || raw.updatedAt || '',
    }
  }

  private transformTransfer(raw: any): LeaseTransfer {
    return {
      id: raw.id,
      lease_id: raw.lease_id,
      from_renter_id: raw.from_renter_id,
      to_renter_id: raw.to_renter_id,
      transfer_number: raw.transfer_number,
      transfer_type: raw.transfer_type || 'full_transfer',
      status: raw.status || 'draft',
      effective_date: raw.effective_date || '',
      description: raw.description || '',
      deposit_action: raw.deposit_action,
      new_monthly_rent: raw.new_monthly_rent
        ? {
            amount: fromMinorUnits(raw.new_monthly_rent.amount, raw.new_monthly_rent.currency || 'XOF'),
            currency: raw.new_monthly_rent.currency || 'XOF',
          }
        : undefined,
      transfer_fee: raw.transfer_fee
        ? {
            amount: fromMinorUnits(raw.transfer_fee.amount, raw.transfer_fee.currency || 'XOF'),
            currency: raw.transfer_fee.currency || 'XOF',
          }
        : undefined,
      created_at: raw.created_at || '',
      updated_at: raw.updated_at || '',
    }
  }

  /**
   * Helper to extract lease from response data
   * Handles both { lease: Lease } and Lease directly
   */
  private extractLease(responseData: unknown): Lease {
    if (!responseData || typeof responseData !== 'object') {
      throw new Error('Invalid response data')
    }
    // Check if it's nested under 'lease' key
    if ('lease' in responseData && responseData.lease) {
      return responseData.lease as Lease
    }
    // Otherwise, assume responseData is the lease directly
    return responseData as Lease
  }

  /**
   * Create a new lease (assign property to renter)
   */
  async createLease(data: CreateLeaseRequest): Promise<Lease> {
    try {
      // Convert date string to RFC3339 datetime format
      // Backend expects datetime strings (e.g., "2025-12-24T00:00:00Z"), not just dates
      const formatDateToRFC3339 = (dateStr: string, isEndDate: boolean = false): string => {
        // If it's already in RFC3339 format, return as is
        if (
          dateStr.includes('T') &&
          (dateStr.includes('Z') || dateStr.includes('+') || dateStr.match(/-\d{2}:\d{2}$/))
        ) {
          return dateStr
        }

        // Parse the date string
        let date: Date
        if (/^\d{4}-\d{2}-\d{2}$/.test(dateStr)) {
          // It's a date-only string (YYYY-MM-DD), parse it
          date = new Date(dateStr + 'T00:00:00Z')
        } else {
          // Try to parse as-is
          date = new Date(dateStr)
        }

        if (isNaN(date.getTime())) {
          throw new Error(`Invalid date format: ${dateStr}`)
        }

        // For end dates, set to end of day (23:59:59)
        if (isEndDate) {
          date.setHours(23, 59, 59, 999)
        } else {
          // For start dates, set to start of day (00:00:00)
          date.setHours(0, 0, 0, 0)
        }

        // Return in RFC3339 format (ISO 8601 with Z timezone)
        return date.toISOString()
      }

      // Backend requires unit_id; property_id optional (derived from unit); renter_id optional (draft when omitted)
      const cleanData: Record<string, unknown> = {
        unit_id: data.unit_id,
        ...(data.property_id && { property_id: data.property_id }),
        monthly_rent: data.monthly_rent,
        security_deposit: data.security_deposit,
        start_date: formatDateToRFC3339(data.start_date, false),
        end_date: formatDateToRFC3339(data.end_date, true),
        ...(data.lease_terms && { lease_terms: data.lease_terms }),
        ...(data.rental_conditions && { rental_conditions: data.rental_conditions }),
      }
      if (data.renter_id && data.renter_id.trim()) {
        cleanData.renter_id = data.renter_id
        if (data.status && data.status !== 'draft') cleanData.status = data.status
      } else {
        cleanData.status = 'draft'
      }

      const response = await this.client.post<ApiResponse<{ lease: Lease }>>(
        '/rental/leases',
        cleanData as unknown as CreateLeaseRequest,
      )

      // Response structure: { success: true, message: "...", data: { lease: Lease } }
      const responseData = response.data.data
      if (!responseData) {
        throw new Error('No data in response')
      }

      // Extract lease from nested structure
      const lease = this.extractLease(responseData)
      if (!lease || !lease.id) {
        throw new Error('Invalid lease data received from server: missing id')
      }

      eventBus.emit('lease:created', { leaseId: lease.id, lease })
      eventBus.emit('data:refresh:leases', {})

      toast.success(
        {
          key: 'toasts.lease.created',
          fallback: 'Lease created successfully',
        },
        { timeout: 3000 },
      )

      return lease
    } catch (error: any) {
      console.error('❌ Failed to create lease:', error)
      console.error('❌ Error response:', error?.response)
      console.error('❌ Error response data:', error?.response?.data)
      console.error('❌ Error response status:', error?.response?.status)
      console.error('❌ Error message:', error?.message)

      // Extract detailed error message
      const errorMessage =
        error?.response?.data?.message ||
        error?.response?.data?.error ||
        error?.response?.data?.detail ||
        error?.message ||
        'Failed to create lease. Please check backend logs for details.'

      toast.error(
        {
          key: 'toasts.lease.createFailed',
          fallback: errorMessage,
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Get all leases for the current user (tenant context)
   */
  async getLeases(): Promise<Lease[]> {
    try {
      const response = await this.client.get<
        ApiResponse<{ leases: Lease[]; total: number; page: number; page_size: number }>
      >('/rental/leases', {
        params: {
          page_size: 100,
        },
      })
      // The response structure is: { success: true, message: "...", data: { leases: [...], total: ..., page: ..., page_size: ... } }
      const leases = (response.data.data as any)?.items || response.data.data?.leases || []
      return Array.isArray(leases) ? leases : []
    } catch (error: any) {
      console.error('Failed to fetch leases:', error)
      return []
    }
  }

  /**
   * Get leases for a specific renter (where lease.renter_id = renterId)
   */
  async getLeasesByRenter(renterId: string): Promise<Lease[]> {
    try {
      const response = await this.client.get<ApiResponse<{ leases: Lease[] }>>('/rental/leases', {
        params: {
          renter_id: renterId,
          page_size: 100,
        },
      })
      return (response.data.data as any)?.items || response.data.data?.leases || []
    } catch (error: any) {
      console.error('Failed to fetch leases:', error)
      return []
    }
  }

  /**
   * Get leases for a renter (primary + as party).
   * Backend now returns all leases where the renter appears (as primary or party) via renter_id query.
   */
  async getLeasesForRenterIncludingAsParty(renterId: string): Promise<Lease[]> {
    return this.getLeasesByRenter(renterId)
  }

  /**
   * Get a single lease by ID
   */
  async getLeaseById(id: string): Promise<Lease> {
    try {
      // Validate ID format
      if (!id || id.length < 36) {
        throw new Error('Invalid lease ID format')
      }

      const response = await this.client.get<ApiResponse<{ lease: Lease } | Lease>>(
        `/rental/leases/${id}`,
      )

      // Handle different response structures
      const responseData = response.data.data

      if (!responseData) {
        throw new Error('Lease data not found in response')
      }

      // Extract lease from nested structure and normalize status for UI (draft/pending/active etc.)
      const lease = this.extractLease(responseData)
      const rawStatus = lease?.status != null ? String(lease.status).trim().toLowerCase() : ''
      const status = (rawStatus || 'draft') as Lease['status']
      return { ...lease, status }
    } catch (error: any) {
      console.error('Failed to fetch lease:', error)

      // Re-throw with a more user-friendly message if it's a format error
      if (error.message && error.message.includes('Invalid lease ID')) {
        throw new Error('Invalid lease ID format')
      }

      // Re-throw with backend error message if available
      if (error.response?.data?.message) {
        throw new Error(error.response.data.message)
      }

      throw error
    }
  }

  /**
   * Update a lease
   */
  async updateLease(id: string, data: UpdateLeaseRequest): Promise<Lease> {
    try {
      const response = await this.client.put<ApiResponse<{ lease: Lease }>>(
        `/rental/leases/${id}`,
        data,
      )
      const responseData = response.data.data
      if (!responseData) {
        throw new Error('No data in response')
      }
      const lease = this.extractLease(responseData)
      if (!lease || !lease.id) {
        throw new Error('Invalid lease data received from server')
      }

      eventBus.emit('lease:updated', { leaseId: id, lease })
      eventBus.emit('data:refresh:leases', {})

      toast.success(
        {
          key: 'toasts.lease.updated',
          fallback: 'Lease updated successfully',
        },
        { timeout: 3000 },
      )

      return lease
    } catch (error: any) {
      console.error('Failed to update lease:', error)
      toast.error(
        {
          key: 'toasts.lease.updateFailed',
          fallback: error?.response?.data?.message || 'Failed to update lease',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Delete a lease
   */
  async deleteLease(id: string): Promise<void> {
    try {
      await this.client.delete(`/rental/leases/${id}`)

      eventBus.emit('lease:deleted', { leaseId: id })
      eventBus.emit('data:refresh:leases', {})

      toast.success(
        {
          key: 'toasts.lease.deleted',
          fallback: 'Lease deleted successfully',
        },
        { timeout: 3000 },
      )
    } catch (error: any) {
      console.error('Failed to delete lease:', error)
      toast.error(
        {
          key: 'toasts.lease.deleteFailed',
          fallback: error?.response?.data?.message || 'Failed to delete lease',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Aggregated payment performance for a lease over a date range.
   * GET /api/v1/rental/leases/:id/payment-summary?from=YYYY-MM-DD&to=YYYY-MM-DD
   *
   * Used by the agency lease-detail balance card. Range defaults to the
   * lease's full duration when omitted.
   */
  async getLeasePaymentSummary(
    leaseId: string,
    from?: string,
    to?: string,
  ): Promise<LeasePaymentSummary | null> {
    if (!leaseId) return null
    try {
      const params: Record<string, string> = {}
      if (from) params.from = from
      if (to) params.to = to
      const response = await this.client.get<ApiResponse<LeasePaymentSummary>>(
        `/rental/leases/${leaseId}/payment-summary`,
        Object.keys(params).length > 0 ? { params } : undefined,
      )
      return response.data?.data ?? null
    } catch (err: unknown) {
      const status = (err as { response?: { status?: number } })?.response?.status
      if (status === 404 || status === 400) return null
      throw err
    }
  }

  /**
   * Get invoice preview data for a lease and month (line items, subtotal, total).
   * GET /api/v1/rental/leases/:id/invoice-preview?month=YYYY-MM
   * Use this as the source of truth for invoice generation; other charges will appear here when tracked.
   */
  async getLeaseInvoicePreview(leaseId: string, month: string): Promise<LeaseInvoicePreview | null> {
    if (!leaseId || !month || month.length < 7) return null
    const normalizedMonth = month.slice(0, 7) // YYYY-MM
    try {
      const response = await this.client.get<ApiResponse<LeaseInvoicePreview>>(
        `/rental/leases/${leaseId}/invoice-preview`,
        { params: { month: normalizedMonth } },
      )
      const data = response.data?.data
      return data ?? null
    } catch (err: unknown) {
      const status = (err as { response?: { status?: number } })?.response?.status
      if (status === 404 || status === 400) return null
      throw err
    }
  }

  /**
   * Get parties for a lease
   */
  async getLeaseParties(leaseId: string): Promise<{ parties: LeaseParty[]; total: number }> {
    const response = await this.client.get<ApiResponse<{ parties: LeaseParty[]; total: number }>>(
      `/rental/leases/${leaseId}/parties`,
    )
    const data = response.data.data
    if (!data) {
      return { parties: [], total: 0 }
    }
    return {
      parties: Array.isArray(data.parties) ? data.parties : [],
      total: data.total ?? 0,
    }
  }

  /**
   * Add a party to a lease
   */
  async addLeaseParty(leaseId: string, req: AddLeasePartyRequest): Promise<LeaseParty> {
    const response = await this.client.post<ApiResponse<{ party: LeaseParty } | LeaseParty>>(
      `/rental/leases/${leaseId}/parties`,
      req,
    )
    const data = response.data.data
    if (!data) {
      throw new Error('No party in response')
    }
    const party = typeof data === 'object' && data !== null && 'party' in data ? (data as { party: LeaseParty }).party : (data as LeaseParty)
    if (!party?.id) {
      throw new Error('No party in response')
    }
    return party
  }

  /**
   * Update a lease party
   */
  async updateLeaseParty(
    leaseId: string,
    partyId: string,
    req: UpdateLeasePartyRequest,
  ): Promise<LeaseParty> {
    const response = await this.client.patch<ApiResponse<{ party: LeaseParty }>>(
      `/rental/leases/${leaseId}/parties/${partyId}`,
      req,
    )
    const data = response.data.data
    if (!data?.party) {
      throw new Error('No party in response')
    }
    return data.party
  }

  /**
   * Remove a party from a lease (soft delete)
   */
  async removeLeaseParty(leaseId: string, partyId: string, reason?: string): Promise<void> {
    const params = reason ? { reason } : undefined
    await this.client.delete(`/rental/leases/${leaseId}/parties/${partyId}`, { params })
  }

  /**
   * Sign a lease
   */
  async signLease(id: string, data: SignLeaseRequest): Promise<Lease> {
    try {
      const response = await this.client.post<ApiResponse<{ lease: Lease }>>(
        `/rental/leases/${id}/sign`,
        data,
      )
      const responseData = response.data.data
      if (!responseData) {
        throw new Error('No data in response')
      }
      const lease = this.extractLease(responseData)
      if (!lease || !lease.id) {
        throw new Error('Invalid lease data received from server')
      }

      eventBus.emit('lease:signed', { leaseId: id, lease })
      eventBus.emit('data:refresh:leases', {})

      toast.success(
        {
          key: 'toasts.lease.signed',
          fallback: 'Lease signed successfully',
        },
        { timeout: 3000 },
      )

      return lease
    } catch (error: any) {
      console.error('Failed to sign lease:', error)
      toast.error(
        {
          key: 'toasts.lease.signFailed',
          fallback: error?.response?.data?.message || 'Failed to sign lease',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Activate a lease.
   * @param options.skipErrorToast - When true, do not show error toast (caller shows modal/UX instead).
   */
  async activateLease(id: string, options?: { skipErrorToast?: boolean }): Promise<Lease> {
    try {
      const response = await this.client.post<ApiResponse<{ lease: Lease }>>(
        `/rental/leases/${id}/activate`,
      )
      const responseData = response.data.data
      if (!responseData) {
        throw new Error('No data in response')
      }
      const lease = this.extractLease(responseData)
      if (!lease || !lease.id) {
        throw new Error('Invalid lease data received from server')
      }

      eventBus.emit('lease:activated', { leaseId: id, lease })
      eventBus.emit('data:refresh:leases', {})

      toast.success(
        {
          key: 'toasts.lease.activated',
          fallback: 'Lease activated successfully',
        },
        { timeout: 3000 },
      )

      return lease
    } catch (error: any) {
      console.error('Failed to activate lease:', error)
      if (!options?.skipErrorToast) {
        const data = error?.response?.data
        const message = data?.message || 'Failed to activate lease'
        const details = data?.details != null ? String(data.details) : ''
        const fallback = details ? `${message}: ${details}` : message
        toast.error(
          {
            key: 'toasts.lease.activateFailed',
            fallback,
          },
          { timeout: 6000 },
        )
      }
      throw error
    }
  }

  /**
   * Terminate a lease
   */
  async terminateLease(id: string, data: TerminateLeaseRequest): Promise<Lease> {
    try {
      const response = await this.client.post<ApiResponse<{ lease: Lease }>>(
        `/rental/leases/${id}/terminate`,
        data,
      )
      const responseData = response.data.data
      if (!responseData) {
        throw new Error('No data in response')
      }
      const lease = this.extractLease(responseData)
      if (!lease || !lease.id) {
        throw new Error('Invalid lease data received from server')
      }

      eventBus.emit('lease:terminated', { leaseId: id, lease })
      eventBus.emit('data:refresh:leases', {})

      toast.success(
        {
          key: 'toasts.lease.terminated',
          fallback: 'Lease terminated successfully',
        },
        { timeout: 3000 },
      )

      return lease
    } catch (error: any) {
      console.error('Failed to terminate lease:', error)
      toast.error(
        {
          key: 'toasts.lease.terminateFailed',
          fallback: error?.response?.data?.message || 'Failed to terminate lease',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Renew a lease
   */
  async renewLease(id: string, data: RenewLeaseRequest): Promise<Lease> {
    try {
      const response = await this.client.post<ApiResponse<{ lease: Lease }>>(
        `/rental/leases/${id}/renew`,
        data,
      )
      const responseData = response.data.data
      if (!responseData) {
        throw new Error('No data in response')
      }
      const lease = this.extractLease(responseData)
      if (!lease || !lease.id) {
        throw new Error('Invalid lease data received from server')
      }

      eventBus.emit('lease:renewed', { leaseId: id, lease })
      eventBus.emit('data:refresh:leases', {})

      toast.success(
        {
          key: 'toasts.lease.renewed',
          fallback: 'Lease renewed successfully',
        },
        { timeout: 3000 },
      )

      return lease
    } catch (error: any) {
      console.error('Failed to renew lease:', error)
      toast.error(
        {
          key: 'toasts.lease.renewFailed',
          fallback: error?.response?.data?.message || 'Failed to renew lease',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Cancel a draft or pending lease (POST /rental/leases/:id/cancel)
   */
  async cancelLease(id: string, data: CancelLeaseRequest): Promise<Lease> {
    try {
      const response = await this.client.post<ApiResponse<{ lease: Lease }>>(
        `/rental/leases/${id}/cancel`,
        data,
      )
      const responseData = response.data.data
      if (!responseData) {
        throw new Error('No data in response')
      }
      const lease = this.extractLease(responseData)
      if (!lease || !lease.id) {
        throw new Error('Invalid lease data received from server')
      }
      eventBus.emit('lease:cancelled', { leaseId: id, lease })
      eventBus.emit('data:refresh:leases', {})
      toast.success(
        { key: 'toasts.lease.cancelled', fallback: 'Lease cancelled successfully' },
        { timeout: 3000 },
      )
      return lease
    } catch (error: any) {
      console.error('Failed to cancel lease:', error)
      toast.error(
        {
          key: 'toasts.lease.cancelFailed',
          fallback: error?.response?.data?.message || 'Failed to cancel lease',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Validate a lease (POST /rental/leases/:id/validate). Returns errors and warnings.
   */
  async validateLease(id: string): Promise<LeaseValidationResponse> {
    const response = await this.client.post<ApiResponse<LeaseValidationResponse>>(
      `/rental/leases/${id}/validate`,
    )
    const data = response.data?.data ?? response.data
    if (!data) {
      throw new Error('No validation response')
    }
    return data as LeaseValidationResponse
  }

  /**
   * Get active leases
   */
  async getActiveLeases(): Promise<Lease[]> {
    try {
      const response =
        await this.client.get<ApiResponse<{ leases: Lease[] }>>('/rental/leases/active')
      return (response.data.data as any)?.items || response.data.data?.leases || []
    } catch (error: any) {
      console.error('Failed to fetch active leases:', error)
      return []
    }
  }

  /**
   * Get expiring leases
   */
  async getExpiringLeases(days: number = 30): Promise<Lease[]> {
    try {
      const response = await this.client.get<ApiResponse<{ leases: Lease[] }>>(
        '/rental/leases/expiring',
        {
          params: { days },
        },
      )
      return (response.data.data as any)?.items || response.data.data?.leases || []
    } catch (error: any) {
      console.error('Failed to fetch expiring leases:', error)
      return []
    }
  }

  /**
   * List leases with pagination and filters
   */
  async listLeases(filters?: {
    page?: number
    page_size?: number
    status?: string
    property_id?: string
    tenant_user_id?: string
    renter_id?: string
    renter_code?: string
    /** Search by lease number, property name/code, or renter name/email */
    search?: string
    sort_by?: string
    sort_order?: 'asc' | 'desc'
  }): Promise<{ leases: Lease[]; total: number; page: number; page_size: number }> {
    try {
      const response = await this.client.get<
        ApiResponse<{ leases: any[]; total: number; page: number; page_size: number }>
      >('/rental/leases', {
        params: filters,
      })

      // Handle the API response structure
      const apiResponse = response.data

      if (!apiResponse.success || !apiResponse.data) {
        console.warn('Unexpected API response structure:', apiResponse)
        return { leases: [], total: 0, page: 1, page_size: 10 }
      }

      const backendLeases = (apiResponse.data as any).items || apiResponse.data.leases || []
      const total = apiResponse.data.total || 0
      const page = apiResponse.data.page || 1
      const pageSize = apiResponse.data.page_size || 10

      // Transform backend lease structure to frontend Lease interface
      // Backend returns snake_case, frontend expects snake_case (already compatible)
      const transformedLeases: Lease[] = backendLeases.map((backendLease: any) => ({
        id: backendLease.id,
        lease_number: backendLease.lease_number,
        tenant_id: backendLease.tenant_id,
        tenant_user_id: backendLease.tenant_user_id,
        property_id: backendLease.property_id,
        unit_id: backendLease.unit_id,
        renter_id: backendLease.renter_id,
        landlord_id: backendLease.landlord_id,
        monthly_rent: backendLease.monthly_rent || { amount: 0, currency: 'XOF' },
        security_deposit: backendLease.security_deposit || { amount: 0, currency: 'XOF' },
        start_date: backendLease.start_date,
        end_date: backendLease.end_date,
        status: backendLease.status || 'draft',
        contract_url: backendLease.contract_url,
        signed_contract_url: backendLease.signed_contract_url,
        signed_date: backendLease.signed_date,
        move_in_date: backendLease.move_in_date,
        move_out_date: backendLease.move_out_date,
        lease_terms: backendLease.lease_terms,
        rental_conditions: backendLease.rental_conditions,
        property_name: backendLease.property_name,
        property_code: backendLease.property_code,
        unit_number: backendLease.unit_number,
        renter_name: backendLease.renter_name,
        renter_email: backendLease.renter_email,
        renter_phone: backendLease.renter_phone,
        property: backendLease.property,
        tenant: backendLease.tenant,
        renewed_from_lease_id: backendLease.renewed_from_lease_id,
        renewed_to_lease_id: backendLease.renewed_to_lease_id,
        created_at: backendLease.created_at,
        updated_at: backendLease.updated_at,
      }))

      return {
        leases: transformedLeases,
        total,
        page,
        page_size: pageSize,
      }
    } catch (error: unknown) {
      console.error('Failed to list leases:', error)
      return { leases: [], total: 0, page: 1, page_size: 10 }
    }
  }

  /**
   * Bulk update lease status
   */
  async bulkUpdateStatus(
    leaseIds: string[],
    status: string,
  ): Promise<{
    results: Array<{ lease_id: string; success: boolean; error?: string }>
    success_count: number
    failure_count: number
  }> {
    try {
      const response = await this.client.post<
        ApiResponse<{
          results: Array<{ lease_id: string; success: boolean; error?: string }>
          success_count: number
          failure_count: number
        }>
      >('/rental/leases/bulk/status', {
        lease_ids: leaseIds,
        status: status,
      })

      const responseData = response.data.data
      if (!responseData) {
        throw new Error('No data in response')
      }

      eventBus.emit('lease:bulkUpdated', { leaseIds, status })
      eventBus.emit('data:refresh:leases', {})

      toast.success(
        {
          key: 'toasts.lease.bulkUpdateSuccess',
          fallback: `Successfully updated ${responseData.success_count} lease(s)`,
        },
        { timeout: 3000 },
      )

      if (responseData.failure_count > 0) {
        toast.warning(
          {
            key: 'toasts.lease.bulkUpdatePartial',
            fallback: `${responseData.failure_count} lease(s) failed to update`,
          },
          { timeout: 5000 },
        )
      }

      return responseData
    } catch (error: any) {
      console.error('Failed to bulk update leases:', error)
      toast.error(
        {
          key: 'toasts.lease.bulkUpdateFailed',
          fallback: error?.response?.data?.message || 'Failed to bulk update leases',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  async listAmendments(leaseId: string): Promise<LeaseAmendment[]> {
    const response = await this.client.get(`/rental/leases/${leaseId}/amendments`)
    const items = response.data?.data?.amendments || response.data?.data || []
    return (items as any[]).map((raw) => this.transformAmendment(raw))
  }

  async createAmendment(
    leaseId: string,
    request: CreateLeaseAmendmentRequest,
  ): Promise<LeaseAmendment> {
    const payload: Record<string, unknown> = {
      amendment_type: request.amendment_type,
      effective_date: request.effective_date,
      description: request.description,
    }
    if (request.new_rent) {
      payload.new_rent = {
        amount: toMinorUnits(request.new_rent.amount, request.new_rent.currency),
        currency: request.new_rent.currency,
      }
    }
    if (request.new_end_date) payload.new_end_date = request.new_end_date
    if (request.term_changes) payload.term_changes = request.term_changes

    const response = await this.client.post(`/rental/leases/${leaseId}/amendments`, payload)
    const raw = response.data?.data?.amendment || response.data?.data
    return this.transformAmendment(raw)
  }

  async getAmendment(leaseId: string, amendmentId: string): Promise<LeaseAmendment> {
    const response = await this.client.get(`/rental/leases/${leaseId}/amendments/${amendmentId}`)
    const raw = response.data?.data?.amendment || response.data?.data
    return this.transformAmendment(raw)
  }

  async updateAmendment(
    leaseId: string,
    amendmentId: string,
    request: UpdateLeaseAmendmentRequest,
  ): Promise<LeaseAmendment> {
    const payload: Record<string, unknown> = {}
    if (request.description !== undefined) payload.description = request.description
    if (request.effective_date !== undefined) payload.effective_date = request.effective_date
    if (request.new_rent) {
      payload.new_rent = {
        amount: toMinorUnits(request.new_rent.amount, request.new_rent.currency),
        currency: request.new_rent.currency,
      }
    }
    if (request.new_end_date !== undefined) payload.new_end_date = request.new_end_date
    if (request.term_changes !== undefined) payload.term_changes = request.term_changes

    const response = await this.client.patch(
      `/rental/leases/${leaseId}/amendments/${amendmentId}`,
      payload,
    )
    const raw = response.data?.data?.amendment || response.data?.data
    return this.transformAmendment(raw)
  }

  async deleteAmendment(leaseId: string, amendmentId: string): Promise<void> {
    await this.client.delete(`/rental/leases/${leaseId}/amendments/${amendmentId}`)
  }

  async listTransfers(leaseId: string): Promise<LeaseTransfer[]> {
    const response = await this.client.get(`/rental/leases/${leaseId}/transfers`)
    const items = response.data?.data?.transfers || response.data?.data || []
    return (items as any[]).map((raw) => this.transformTransfer(raw))
  }

  async createTransfer(
    leaseId: string,
    request: CreateLeaseTransferRequest,
  ): Promise<LeaseTransfer> {
    const payload: Record<string, unknown> = {
      to_renter_id: request.to_renter_id,
      transfer_type: request.transfer_type,
      effective_date: request.effective_date,
      description: request.description,
    }
    if (request.deposit_action) payload.deposit_action = request.deposit_action
    if (request.new_monthly_rent) {
      payload.new_monthly_rent = {
        amount: toMinorUnits(request.new_monthly_rent.amount, request.new_monthly_rent.currency),
        currency: request.new_monthly_rent.currency,
      }
    }
    if (request.transfer_fee) {
      payload.transfer_fee = {
        amount: toMinorUnits(request.transfer_fee.amount, request.transfer_fee.currency),
        currency: request.transfer_fee.currency,
      }
    }

    const response = await this.client.post(`/rental/leases/${leaseId}/transfers`, payload)
    const raw = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(raw)
  }

  async getTransfer(leaseId: string, transferId: string): Promise<LeaseTransfer> {
    const response = await this.client.get(`/rental/leases/${leaseId}/transfers/${transferId}`)
    const raw = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(raw)
  }

  async updateTransfer(
    leaseId: string,
    transferId: string,
    request: UpdateLeaseTransferRequest,
  ): Promise<LeaseTransfer> {
    const payload: Record<string, unknown> = {}
    if (request.description !== undefined) payload.description = request.description
    if (request.effective_date !== undefined) payload.effective_date = request.effective_date
    if (request.deposit_action !== undefined) payload.deposit_action = request.deposit_action
    if (request.new_monthly_rent) {
      payload.new_monthly_rent = {
        amount: toMinorUnits(request.new_monthly_rent.amount, request.new_monthly_rent.currency),
        currency: request.new_monthly_rent.currency,
      }
    }
    if (request.transfer_fee) {
      payload.transfer_fee = {
        amount: toMinorUnits(request.transfer_fee.amount, request.transfer_fee.currency),
        currency: request.transfer_fee.currency,
      }
    }
    if (request.signed_contract_url !== undefined) {
      payload.signed_contract_url = request.signed_contract_url
    }

    const response = await this.client.patch(
      `/rental/leases/${leaseId}/transfers/${transferId}`,
      payload,
    )
    const raw = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(raw)
  }

  async approveTransfer(leaseId: string, transferId: string): Promise<LeaseTransfer> {
    const response = await this.client.post(`/rental/leases/${leaseId}/transfers/${transferId}/approve`)
    const raw = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(raw)
  }

  async rejectTransfer(
    leaseId: string,
    transferId: string,
    reason: string,
  ): Promise<LeaseTransfer> {
    const response = await this.client.post(
      `/rental/leases/${leaseId}/transfers/${transferId}/reject`,
      { reason },
    )
    const raw = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(raw)
  }

  async cancelTransfer(leaseId: string, transferId: string): Promise<LeaseTransfer> {
    const response = await this.client.post(`/rental/leases/${leaseId}/transfers/${transferId}/cancel`)
    const raw = response.data?.data?.transfer || response.data?.data
    return this.transformTransfer(raw)
  }
}

export const leaseApi = new LeaseApiService()
