import type { AxiosInstance } from 'axios'
import type {
  Renter,
  RenterListResponse,
  CreateRenterInput,
  UpdateRenterInput,
  RenterFilters,
  BulkRenterImportRow,
  BulkRenterImportResult,
} from '@/types/renter'
import type { RentalInvoice } from '@/types/invoice'
import { apiClient } from './apiClient'
import teamInvitationApi from './teamInvitationApi'

/**
 * Normalize a single renter from backend response to the flat Renter interface.
 * Backend returns nested objects (employment_info, monthly_income, emergency_contact, rental_preferences)
 * while the frontend Renter type expects flat fields.
 */
function normalizeRenter(raw: Record<string, unknown>): Renter {
  const r = raw as Renter & Record<string, unknown>

  // Map employment_info (nested) → flat fields
  const empInfo = r.employment_info as Record<string, unknown> | undefined
  if (empInfo && typeof empInfo === 'object') {
    if (!r.employment_status && empInfo.employment_type) {
      const empType = String(empInfo.employment_type)
      // Map backend employment_type to frontend employment_status
      if (empType === 'full_time' || empType === 'part_time' || empType === 'contract') {
        r.employment_status = 'employed'
      } else if (empType === 'self_employed') {
        r.employment_status = 'self_employed'
      }
    }
    if (!r.employer_name && empInfo.employer_name) {
      r.employer_name = String(empInfo.employer_name)
    }
    if (!r.employer_phone && empInfo.employer_contact) {
      r.employer_phone = String(empInfo.employer_contact)
    }
  }

  // Map monthly_income (nested {amount, currency}) → flat number + currency
  const income = r.monthly_income as Record<string, unknown> | number | undefined
  if (income && typeof income === 'object' && 'amount' in income) {
    r.monthly_income = Number(income.amount) || 0
    if (!r.income_currency && income.currency) {
      r.income_currency = String(income.currency)
    }
  }

  // Map rental_preferences (backend names) → preferences (frontend names)
  const rentalPrefs = r.rental_preferences as Record<string, unknown> | undefined
  if (rentalPrefs && typeof rentalPrefs === 'object' && !r.preferences) {
    r.preferences = {
      max_budget: Number(rentalPrefs.max_rent) || 0,
      budget_currency: String(rentalPrefs.currency || 'XOF'),
      preferred_locations: (rentalPrefs.preferred_areas as string[]) || [],
      has_pets: Boolean(rentalPrefs.pet_friendly),
    }
  }

  // Map references → emergency_contact (first reference with relationship containing "emergency")
  const refs = r.references as Array<Record<string, unknown>> | undefined
  const ec = r.emergency_contact as Record<string, unknown> | undefined
  const ecIsEmpty = !ec || (!ec.name && !ec.phone)
  if (ecIsEmpty && refs && refs.length > 0) {
    const emergencyRef = refs.find(
      (ref) => String(ref.relationship || '').toLowerCase().includes('emergency'),
    ) || refs[0]
    if (emergencyRef?.name) {
      r.emergency_contact = {
        name: String(emergencyRef.name),
        relationship: String(emergencyRef.relationship || ''),
        phone: String(emergencyRef.phone || ''),
        email: emergencyRef.email ? String(emergencyRef.email) : undefined,
      }
    }
  }

  return r as Renter
}

/** Normalize backend list response (pending-verification, verified, search) to RenterListResponse */
function normalizeRenterListResponse(raw: unknown): RenterListResponse {
  const responseData = raw as Record<string, unknown>
  const nested =
    responseData?.data && typeof responseData.data === 'object'
      ? (responseData.data as Record<string, unknown>)
      : responseData
  const rawRenters = (nested?.renters ?? []) as Record<string, unknown>[]
  const renters = rawRenters.map(normalizeRenter)
  return {
    success: true,
    message: 'Renters retrieved successfully',
    data: {
      renters,
      total: (nested?.total as number) ?? renters.length,
      page: (nested?.page as number) ?? 1,
      page_size: (nested?.page_size as number) ?? renters.length,
    },
  }
}

/** Masked identity response (GET /rental/renters/:id/identity) */
export interface RenterIdentityMasked {
  id_type?: string
  id_number_masked?: string
  id_expiry_date?: string
  id_issuing_country?: string
  id_verification_status?: string
  is_expired?: boolean
  is_expiring_soon?: boolean
}

/** Full identity response (GET /rental/renters/:id/identity/full) – requires elevated permission */
export interface RenterIdentityFull {
  id_type?: string
  passport_number?: string
  national_id?: string
  id_number?: string
  id_expiry_date?: string
  id_issue_date?: string
  id_issuing_country?: string
  id_verification_status?: string
  id_verified_by?: string
  id_verified_at?: string
  is_expired?: boolean
  data_encryption_status?: string
}

/** Request body for rejecting identity */
export interface RenterIdentityRejectRequest {
  reason: string
}

/** Request body for updating identity (PUT /rental/renters/:id/identity). All fields optional. */
export interface UpdateRenterIdentityRequest {
  passport_number?: string
  national_id?: string
  id_type?: string
  id_expiry_date?: string
  id_issue_date?: string
  id_issuing_country?: string
}

/** Response from GET /rental/renters/:id/verify-for-lease */
export interface RenterVerifyForLeaseResult {
  renter?: Renter
  income_qualified: boolean
  income_to_rent_ratio: number
  required_documents: string[]
  missing_documents: string[]
  years_rental_history: number
}

/** Search criteria for POST /rental/renters/search (backend RenterSearchCriteria) */
export interface RenterSearchCriteria {
  search_text?: string
  verification_status?: string
  email?: string
  phone?: string
  first_name?: string
  last_name?: string
  min_income?: number
  max_income?: number
  currency?: string
  offset?: number
  limit?: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

import { eventBus } from '@/utils/event-bus'
import { toast } from '@/utils/toast'

interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}

class RenterApiService {
  private client: AxiosInstance

  constructor() {
    this.client = apiClient
  }

  /**
   * Get all renters with optional filters
   * Uses the preferred /rental/renters endpoint
   */
  async getRenters(filters?: RenterFilters): Promise<RenterListResponse> {
    try {
      const response = await this.client.get<unknown>('/rental/renters', {
        params: filters,
      })

      // Handle different response formats
      // Backend returns: { success: true, message: "...", data: { renters: [...], total, page, page_size } }
      const responseData = response.data as unknown as Record<string, unknown>

      // Check if response has nested data property (ApiResponse format)
      if (
        responseData.data &&
        typeof responseData.data === 'object' &&
        responseData.data !== null
      ) {
        const nestedData = responseData.data as Record<string, unknown>

        // Backend returns renters in the data object (new: items, legacy: renters)
        if (Array.isArray(nestedData.items) || Array.isArray(nestedData.renters)) {
          const renters = (nestedData.items || nestedData.renters) as Renter[]
          return {
            success: true,
            message: 'Renters retrieved successfully',
            data: {
              renters: renters,
              total: (nestedData.total as number) || 0,
              page: (nestedData.page as number) || 1,
              page_size: (nestedData.page_size as number) || 10,
            },
          }
        }

        // Fallback: check if it has renters array directly
        const fallbackData = nestedData as RenterListResponse['data']
        if (fallbackData.renters) {
          return {
            success: true,
            message: 'Renters retrieved successfully',
            data: fallbackData,
          }
        }
      }

      // Backend may return RentersListResponse directly with renters (no data wrapper)
      if (Array.isArray(responseData.items) || Array.isArray(responseData.renters)) {
        const renters = (responseData.items || responseData.renters) as Renter[]
        return {
          success: true,
          message: 'Renters retrieved successfully',
          data: {
            renters: renters,
            total: (responseData.total as number) || 0,
            page: (responseData.page as number) || 1,
            page_size: (responseData.page_size as number) || 10,
          },
        }
      }

      // Fallback: assume it's already in the correct format
      const fallbackData = responseData as RenterListResponse['data']
      return {
        success: true,
        message: 'Renters retrieved successfully',
        data: fallbackData,
      }
    } catch (error: unknown) {
      console.error('Failed to fetch renters:', error)

      // Provide more detailed error information
      const err = error as {
        response?: { status?: number; data?: { message?: string } }
        message?: string
      }
      const errorMessage = err.response?.data?.message || err.message || 'Failed to fetch renters'

      // If it's a 500 error, provide helpful context
      if (err.response?.status === 500) {
        throw new Error(
          `Server error while fetching renters. ${errorMessage}. Please check backend logs or contact support.`,
        )
      }

      // If it's a 401, rethrow as-is (will be handled by apiClient)
      if (err.response?.status === 401) {
        throw error
      }

      // For other errors, throw with context
      throw new Error(errorMessage)
    }
  }

  /**
   * Get renters from users endpoint (fallback when renter-profiles fails)
   */
  async getRentersFromUsers(filters?: RenterFilters): Promise<RenterListResponse> {
    try {
      // Get users with renter role
      const response = await this.client.get<unknown>('/users', {
        params: {
          role: 'renter',
          page: filters?.page || 1,
          page_size: filters?.page_size || 100,
          ...(filters?.search && { search: filters.search }),
        },
      })

      const responseData = response.data as unknown as Record<string, unknown>

      // Handle different response formats
      interface UserData {
        id?: string
        first_name?: string
        firstName?: string
        last_name?: string
        lastName?: string
        email?: string
        phone?: string
        date_of_birth?: string
        dateOfBirth?: string
        status?: string
        created_at?: string
        createdAt?: string
        updated_at?: string
        updatedAt?: string
        created_by?: string
        createdBy?: string
        updated_by?: string
        updatedBy?: string
        tenant_id?: string
        tenantId?: string
        metadata?: Record<string, unknown>
        renter_type?: string
        verification_status?: string
        roles?: string[]
        primary_role?: string
      }

      let users: UserData[] = []

      // Handle nested structure: { data: { data: [...], pagination: {...} } }
      if (responseData.data && typeof responseData.data === 'object') {
        const nestedData = responseData.data as Record<string, unknown>

        // Check for nested data.data array (actual response structure)
        if (nestedData.data && Array.isArray(nestedData.data)) {
          users = nestedData.data as UserData[]
        } else if (Array.isArray(nestedData.users)) {
          users = nestedData.users as UserData[]
        } else if (Array.isArray(nestedData)) {
          users = nestedData as UserData[]
        }
      } else if (Array.isArray(responseData.users)) {
        users = responseData.users as UserData[]
      } else if (Array.isArray(responseData)) {
        users = responseData as UserData[]
      }

      // Filter users with "Renter" role
      users = users.filter((user) => {
        const roles = user.roles || []
        return roles.some((role) => role.toLowerCase().includes('renter'))
      })

      // Map users to renter format
      const renters: Renter[] = users.map((user: UserData) => ({
        id: user.id || '',
        user_id: user.id || '',
        first_name: user.first_name || user.firstName || '',
        last_name: user.last_name || user.lastName || '',
        email: user.email || '',
        phone: user.phone || '',
        date_of_birth: user.date_of_birth || user.dateOfBirth || undefined,
        status:
          (user.status as 'active' | 'inactive' | 'pending' | 'suspended' | 'blacklisted') ||
          'active',
        renter_type: (user.renter_type as 'individual' | 'corporate') || 'individual',
        verification_status:
          (user.verification_status as 'pending' | 'verified' | 'rejected' | 'expired') ||
          'pending',
        version: 1,
        created_at: user.created_at || user.createdAt || new Date().toISOString(),
        updated_at: user.updated_at || user.updatedAt || new Date().toISOString(),
        created_by: user.created_by || user.createdBy || '',
        updated_by: user.updated_by || user.updatedBy || '',
        tenant_id: user.tenant_id || user.tenantId || '',
        address: undefined,
        emergency_contact: undefined,
        current_lease: undefined,
        metadata: user.metadata || {},
      }))

      // Extract pagination info from nested structure
      // Use filtered count as total since we filter by role on frontend
      const total = renters.length
      let page = filters?.page || 1
      let page_size = filters?.page_size || 100

      if (responseData.data && typeof responseData.data === 'object') {
        const nestedData = responseData.data as Record<string, unknown>
        if (nestedData.pagination && typeof nestedData.pagination === 'object') {
          const pagination = nestedData.pagination as Record<string, unknown>
          page = (pagination.page as number) || page
          page_size = (pagination.limit as number) || page_size
        }
      }

      return {
        success: true,
        message: 'Renters retrieved from users endpoint',
        data: {
          renters,
          total,
          page,
          page_size,
        },
      }
    } catch (error: unknown) {
      console.error('Failed to fetch renters from users endpoint:', error)
      const err = error as {
        response?: { status?: number; data?: { message?: string } }
        message?: string
      }
      throw new Error(
        err.response?.data?.message || err.message || 'Failed to fetch renters from users endpoint',
      )
    }
  }

  /**
   * Get a single renter by ID
   * Falls back to users endpoint if renter profile not found (404)
   */
  async getRenterById(id: string): Promise<Renter> {
    try {
      const response = await this.client.get<ApiResponse<Renter>>(`/rental/renters/${id}`)
      // Handle nested response structure: { data: { renter: {...} } } or { data: {...} }
      const responseData = response.data.data as unknown as Record<string, unknown>
      let raw: Record<string, unknown>
      if (responseData?.renter) {
        raw = responseData.renter as Record<string, unknown>
      } else if (responseData?.tenant_profile) {
        raw = responseData.tenant_profile as Record<string, unknown>
      } else {
        raw = (responseData || response.data) as Record<string, unknown>
      }
      const result = normalizeRenter(raw)
      // Ensure id is preserved (fallback to the requested id)
      if (!result.id) result.id = id
      return result
    } catch (error: unknown) {
      // If 404, try to fetch from users endpoint as fallback
      // This handles cases where renters are selected from users endpoint
      const axiosError = error as {
        response?: { status?: number; data?: { message?: string } }
        message?: string
      }

      if (axiosError?.response?.status === 404) {
        console.warn('Renter profile not found, trying users endpoint as fallback...')
        try {
          interface UserData {
            id?: string
            first_name?: string
            firstName?: string
            last_name?: string
            lastName?: string
            email?: string
            phone?: string
            date_of_birth?: string
            dateOfBirth?: string
            status?: string
            renter_type?: string
            verification_status?: string
            created_at?: string
            createdAt?: string
            updated_at?: string
            updatedAt?: string
            created_by?: string
            createdBy?: string
            updated_by?: string
            updatedBy?: string
            tenant_id?: string
            tenantId?: string
            metadata?: Record<string, unknown>
          }

          const userResponse = await this.client.get<ApiResponse<UserData>>(`/users/${id}`)
          const userData = userResponse.data.data || userResponse.data

          // Map user to renter format (same as getRentersFromUsers)
          const renter: Renter = {
            id: userData.id || '',
            user_id: userData.id || '',
            first_name: userData.first_name || userData.firstName || '',
            last_name: userData.last_name || userData.lastName || '',
            email: userData.email || '',
            phone: userData.phone || '',
            date_of_birth: userData.date_of_birth || userData.dateOfBirth || undefined,
            status:
              (userData.status as
                | 'active'
                | 'inactive'
                | 'pending'
                | 'suspended'
                | 'blacklisted') || 'active',
            renter_type: (userData.renter_type as 'individual' | 'corporate') || 'individual',
            verification_status:
              (userData.verification_status as 'pending' | 'verified' | 'rejected' | 'expired') ||
              'pending',
            version: 1,
            created_at: userData.created_at || userData.createdAt || new Date().toISOString(),
            updated_at: userData.updated_at || userData.updatedAt || new Date().toISOString(),
            created_by: userData.created_by || userData.createdBy || '',
            updated_by: userData.updated_by || userData.updatedBy || '',
            tenant_id: userData.tenant_id || userData.tenantId || '',
            address: undefined,
            emergency_contact: undefined,
            current_lease: undefined,
            metadata: userData.metadata || {},
          }
          return renter
        } catch (userError: unknown) {
          // If users endpoint also fails, throw the original 404 error
          console.error('Failed to fetch renter from users endpoint:', userError)
          throw error
        }
      }
      console.error('Failed to fetch renter:', error instanceof Error ? error.message : error)
      throw error
    }
  }

  /**
   * Create a new renter (event-driven async)
   * Note: Backend requires multi-step creation process
   */
  async createRenter(data: CreateRenterInput): Promise<Renter> {
    try {
      // Step 1: Create basic profile with only required fields
      // Generate a new UUID for the renter profile
      const newRenterUserId = crypto.randomUUID()

      // Validate required fields
      if (!data.first_name || !data.last_name || !data.email || !data.phone) {
        throw new Error(
          'Missing required fields: first_name, last_name, email, and phone are required',
        )
      }

      const basicProfileData: Record<string, unknown> = {
        user_id: newRenterUserId, // Database column is 'user_id', not 'tenant_user_id'
        first_name: data.first_name.trim(),
        last_name: data.last_name.trim(),
        email: data.email.trim().toLowerCase(),
        phone: data.phone.trim(),
      }

      // Only include date_of_birth if it's provided and valid
      if (data.date_of_birth) {
        const dob = new Date(data.date_of_birth)
        if (!isNaN(dob.getTime())) {
          basicProfileData.date_of_birth = dob.toISOString()
        }
      }

      const response = await this.client.post<ApiResponse<{ renter?: Renter; tenant_profile?: Renter }>>(
        '/rental/renters',
        basicProfileData,
      )

      const renter = (response.data.data?.renter || response.data.data?.tenant_profile || response.data.data || response.data) as Renter

      // Employment is added separately via "Add employment details" flow (PUT .../employment) on edit page

      // Step 2: Add financial info if provided
      if (data.monthly_income && data.monthly_income > 0) {
        try {
          await this.client.put(`/rental/renters/${renter.id}/financial`, {
            monthly_income: {
              amount: data.monthly_income,
              currency: data.income_currency || 'XOF',
            },
            credit_score: null,
            bank_info: {
              bank_name: '',
              account_number: '',
              account_type: '',
              routing_number: '',
              swift_code: '',
            },
          })
        } catch (error) {
          console.warn('⚠️ Failed to add financial info:', error)
        }
      }

      // Step 3: Add rental preferences if provided
      if (data.preferences && data.preferences.max_budget) {
        try {
          await this.client.put(`/rental/renters/${renter.id}/preferences`, {
            max_rent: data.preferences.max_budget,
            currency: data.preferences.budget_currency || 'XOF',
            preferred_areas: data.preferences.preferred_locations || [],
            min_bedrooms: 0,
            min_bathrooms: 0,
            pet_friendly: data.preferences.has_pets || false,
            furnished_required: false,
            parking_required: false,
            preferred_move_in: data.preferences.move_in_date
              ? new Date(data.preferences.move_in_date).toISOString()
              : undefined,
          })
        } catch (error) {
          console.warn('⚠️ Failed to add rental preferences:', error)
        }
      }

      // Step 4: Add reference (emergency contact) if provided
      if (data.emergency_contact && data.emergency_contact.name) {
        try {
          await this.client.post(`/rental/renters/${renter.id}/references`, {
            name: data.emergency_contact.name,
            relationship: data.emergency_contact.relationship || 'Emergency Contact',
            phone: data.emergency_contact.phone,
            email: data.emergency_contact.email || '',
            years_known: 1,
          })
        } catch (error) {
          console.warn('⚠️ Failed to add reference:', error)
        }
      }

      // Emit event for renter creation
      if (renter?.id) {
        eventBus.emit('renter:created', {
          renterId: renter.id,
          renter,
        })
        // Emit data refresh event
        eventBus.emit('data:refresh:renters', {})

        // Show success toast
        toast.success(
          {
            key: 'toasts.renter.created',
            fallback: 'Renter created successfully',
          },
          {
            timeout: 4000,
          },
        )
      }

      return renter
    } catch (error: unknown) {
      console.error('❌ Failed to create renter:', error instanceof Error ? error.message : error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to create renter'),
        context: 'renterApi.createRenter',
      })

      // Show error toast
      toast.error(
        {
          key: 'toasts.renter.createFailed',
          fallback: 'Failed to create renter',
        },
        {
          timeout: 5000,
        },
      )

      throw error
    }
  }

  /**
   * Update an existing renter (event-driven async)
   */
  async updateRenter(id: string, data: UpdateRenterInput): Promise<Renter> {
    try {
      // Convert date strings to ISO 8601 format (RFC3339) for backend
      const formattedData = {
        ...data,
        date_of_birth: data.date_of_birth ? new Date(data.date_of_birth).toISOString() : undefined,
        id_expiry: data.id_expiry ? new Date(data.id_expiry).toISOString() : undefined,
        preferences: data.preferences
          ? {
              ...data.preferences,
              move_in_date: data.preferences.move_in_date
                ? new Date(data.preferences.move_in_date).toISOString()
                : undefined,
            }
          : undefined,
      }

      const response = await this.client.put<ApiResponse<Renter>>(
        `/rental/renters/${id}`,
        formattedData,
      )
      const rawRenter = response.data.data || response.data
      const renterData = (rawRenter as unknown as Record<string, unknown>)?.renter ?? rawRenter
      const renter = normalizeRenter(renterData as Record<string, unknown>)

      // Emit event for renter update
      eventBus.emit('renter:updated', {
        renterId: id,
        renter,
      })

      // Emit data refresh event
      eventBus.emit('data:refresh:renters', {})

      // Show success toast
      toast.success(
        {
          key: 'toasts.renter.updated',
          fallback: 'Renter updated successfully',
        },
        {
          timeout: 4000,
        },
      )

      return renter
    } catch (error: unknown) {
      console.error('❌ Failed to update renter:', error instanceof Error ? error.message : error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to update renter'),
        context: 'renterApi.updateRenter',
      })

      // Show error toast
      toast.error(
        {
          key: 'toasts.renter.updateFailed',
          fallback: 'Failed to update renter',
        },
        {
          timeout: 5000,
        },
      )

      throw error
    }
  }

  /**
   * Send renter portal invitation via the rental API (POST /rental/renters/:id/invite).
   * Ties the invitation to the renter profile; when accepted, the user is linked to this renter.
   * Returns the backend result; throws if the invitation service is not configured (503) or on error.
   */
  async sendRenterPortalInvitation(renterId: string): Promise<{ message?: string; invitation_sent?: boolean }> {
    const response = await this.client.post<ApiResponse<{ message?: string; invitation_sent?: boolean }>>(
      `/rental/renters/${renterId}/invite`
    )
    const data = response.data?.data ?? response.data
    return (data as { message?: string; invitation_sent?: boolean }) ?? {}
  }

  /**
   * Resend renter portal invitation. Uses the same send endpoint (POST /rental/renters/:id/invite).
   * If the renter already has a pending invitation, the backend may return 400.
   */
  async resendRenterPortalInvitation(renterId: string): Promise<{ message?: string; invitation_sent?: boolean }> {
    return this.sendRenterPortalInvitation(renterId)
  }

  /**
   * Cancel a pending renter portal invitation (DELETE /rental/renters/:id/invite).
   */
  async cancelRenterPortalInvitation(renterId: string): Promise<void> {
    await this.client.delete(`/rental/renters/${renterId}/invite`)
  }

  /**
   * Send portal invitation to a renter. Uses team invitation API (invite by email with role "renter")
   * so the flow works when the rental invite endpoint is not yet available (404).
   * Requires renter email.
   */
  async sendRenterInvitation(renterId: string, email: string): Promise<void> {
    const normalizedEmail = email.trim()
    const result = await teamInvitationApi.createBulkInvitations([
      { email: normalizedEmail, role: 'tenant' },
    ])
    if (result.summary.successful > 0) return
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
        (inv) => inv.email.toLowerCase() === normalizedEmail.toLowerCase() && inv.status === 'pending'
      )
      if (pending) {
        await teamInvitationApi.resendInvitation(pending.id)
        return
      }
    }
    throw new Error(firstError || 'Failed to create invitation')
  }

  /**
   * Resend portal invitation. Uses team invitation API (list by email, resend pending)
   * so the flow works when the rental invite endpoint is not yet available (404).
   */
  async resendRenterInvitation(renterId: string, email: string): Promise<void> {
    const normalizedEmail = email.trim()
    const { invitations } = await teamInvitationApi.listInvitations({
      email: normalizedEmail,
      status: 'pending',
    })
    const pending = invitations.find(
      (inv) => inv.email.toLowerCase() === normalizedEmail.toLowerCase() && inv.status === 'pending'
    )
    if (pending) {
      await teamInvitationApi.resendInvitation(pending.id)
      return
    }
    throw new Error('No pending invitation found to resend. Send an invitation first.')
  }

  /**
   * Cancel a pending renter portal invitation. Uses rental API only (no team-invitation cancel fallback for renter profile).
   */
  async cancelRenterInvitation(renterId: string): Promise<void> {
    await this.cancelRenterPortalInvitation(renterId)
  }

  /**
   * Delete a renter (event-driven async)
   */
  async deleteRenter(id: string): Promise<void> {
    try {
      await this.client.delete(`/rental/renters/${id}`)

      // Emit event for renter deletion
      eventBus.emit('renter:deleted', {
        renterId: id,
      })

      // Emit data refresh event
      eventBus.emit('data:refresh:renters', {})

      // Show success toast
      toast.success(
        {
          key: 'toasts.renter.deleted',
          fallback: 'Renter deleted successfully',
        },
        {
          timeout: 4000,
        },
      )
    } catch (error: unknown) {
      console.error('❌ Failed to delete renter:', error instanceof Error ? error.message : error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to delete renter'),
        context: 'renterApi.deleteRenter',
      })

      // Show error toast
      toast.error(
        {
          key: 'toasts.renter.deleteFailed',
          fallback: 'Failed to delete renter',
        },
        {
          timeout: 5000,
        },
      )

      throw error
    }
  }

  /**
   * Upload renter document (event-driven async) – sends FormData; use addRenterDocument if backend expects JSON.
   */
  async uploadRenterDocument(
    renterId: string,
    file: File,
    documentType: string,
  ): Promise<ApiResponse<unknown>> {
    try {
      const formData = new FormData()
      formData.append('file', file)
      formData.append('document_type', documentType)

      const response = await this.client.post(`/rental/renters/${renterId}/documents`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      })

      return response.data
    } catch (error: unknown) {
      console.error('❌ Failed to upload document:', error instanceof Error ? error.message : error)
      throw error
    }
  }

  /**
   * Add renter document by URL (POST /rental/renters/:id/documents). Backend expects JSON: { document_type, document_url }.
   */
  async addRenterDocument(
    renterId: string,
    payload: { document_type: string; document_url: string },
  ): Promise<ApiResponse<Renter>> {
    const response = await this.client.post<ApiResponse<Renter>>(
      `/rental/renters/${renterId}/documents`,
      payload,
    )
    const data = response.data?.data ?? response.data
    if (data && typeof data === 'object' && 'renter' in data) {
      return { ...response.data, data: (data as { renter: Renter }).renter } as ApiResponse<Renter>
    }
    return { ...response.data, data: data as Renter } as ApiResponse<Renter>
  }

  /**
   * Add rental history entry (POST /rental/renters/:id/rental-history).
   */
  async addRentalHistory(
    renterId: string,
    payload: {
      property_address: string
      landlord_name: string
      landlord_contact: string
      start_date: string
      end_date: string
      monthly_rent: number
      currency: string
      reason_for_leaving: string
      can_contact?: boolean
    },
  ): Promise<ApiResponse<Renter>> {
    const toRFC3339 = (dateStr: string) => {
      if (!dateStr) return dateStr
      if (dateStr.includes('T')) return dateStr
      return `${dateStr}T00:00:00Z`
    }
    const response = await this.client.post<ApiResponse<Renter>>(
      `/rental/renters/${renterId}/rental-history`,
      {
        property_address: payload.property_address,
        landlord_name: payload.landlord_name,
        landlord_contact: payload.landlord_contact,
        start_date: toRFC3339(payload.start_date),
        end_date: toRFC3339(payload.end_date),
        monthly_rent: payload.monthly_rent,
        currency: payload.currency || 'XOF',
        reason_for_leaving: payload.reason_for_leaving,
        can_contact: payload.can_contact ?? false,
      },
    )
    const data = response.data?.data ?? response.data
    if (data && typeof data === 'object' && 'renter' in data) {
      return { ...response.data, data: (data as { renter: Renter }).renter } as ApiResponse<Renter>
    }
    if (data && typeof data === 'object' && 'renter_profile' in data) {
      return {
        ...response.data,
        data: (data as { renter_profile: Renter }).renter_profile,
      } as ApiResponse<Renter>
    }
    return { ...response.data, data: data as Renter } as ApiResponse<Renter>
  }

  /**
   * Update renter status.
   * @deprecated Backend has no PATCH /rental/renters/:id/status endpoint. Do not use; kept for compatibility.
   */
  async updateRenterStatus(
    id: string,
    status: 'active' | 'inactive' | 'pending' | 'suspended' | 'blacklisted',
  ): Promise<Renter> {
    try {
      const response = await this.client.patch<ApiResponse<Renter>>(
        `/rental/renters/${id}/status`,
        {
          status,
        },
      )

      return response.data.data || response.data
    } catch (error: unknown) {
      console.error('❌ Failed to update status:', error instanceof Error ? error.message : error)
      throw error
    }
  }

  /**
   * Verify renter
   * Uses the preferred /rental/renters endpoint (not the deprecated /rental/renter-profiles)
   * Request body is required per OpenAPI spec, so always send at least an empty notes field
   */
  async verifyRenter(id: string, notes?: string): Promise<Renter> {
    try {
      // OpenAPI spec requires request body, so always send notes (even if empty string)
      const response = await this.client.post<ApiResponse<Renter>>(`/rental/renters/${id}/verify`, {
        notes: notes || '',
      })

      // Handle response format: { success, message, data: { renter: {...} } }
      const responseData = response.data.data || response.data
      if (responseData && typeof responseData === 'object' && 'renter' in responseData) {
        return (responseData as { renter: Renter }).renter
      }
      // Fallback: assume it's the renter object directly
      return responseData as Renter
    } catch (error: unknown) {
      console.error('❌ Failed to verify renter:', error instanceof Error ? error.message : error)
      throw error
    }
  }

  /**
   * Reject renter profile (POST /rental/renters/:id/reject). Body: { reason: string }.
   */
  async rejectRenterProfile(id: string, reason: string): Promise<Renter> {
    const response = await this.client.post<ApiResponse<Renter>>(`/rental/renters/${id}/reject`, {
      reason: reason.trim(),
    })
    const data = response.data?.data ?? response.data
    if (data && typeof data === 'object' && 'renter' in data) {
      return (data as { renter: Renter }).renter
    }
    return data as Renter
  }

  /**
   * Export renters as CSV (GET /rental/renters/export). Returns Blob for download.
   */
  async exportRentersCSV(): Promise<Blob> {
    const response = await this.client.get('/rental/renters/export', {
      responseType: 'blob',
    })
    return response.data as Blob
  }

  /**
   * Get renter profile by user ID (GET /rental/renters/by-user/:user_id).
   *
   * Note: this is an agency-side endpoint and may 403 for renters viewing
   * their own portal. For renter-portal flows prefer {@link getMyRenterProfile}
   * which hits the dedicated /me endpoint.
   */
  async getRenterByUserId(userId: string): Promise<Renter> {
    const response = await this.client.get<ApiResponse<Renter>>(
      `/rental/renters/by-user/${encodeURIComponent(userId)}`,
    )
    const data = response.data?.data ?? response.data
    if (data && typeof data === 'object' && 'tenant_profile' in data) {
      return (data as { tenant_profile: Renter }).tenant_profile
    }
    if (data && typeof data === 'object' && 'renter' in data) {
      return (data as { renter: Renter }).renter
    }
    return data as Renter
  }

  /**
   * Get the calling renter's own profile (GET /rental/renters/me).
   * Works for any authenticated renter without needing agency-side
   * permissions; backend resolves the renter from the JWT.
   */
  async getMyRenterProfile(): Promise<Renter> {
    const response = await this.client.get<ApiResponse<Renter>>('/rental/renters/me')
    const data = response.data?.data ?? response.data
    if (data && typeof data === 'object' && 'tenant_profile' in data) {
      return (data as { tenant_profile: Renter }).tenant_profile
    }
    if (data && typeof data === 'object' && 'renter' in data) {
      return (data as { renter: Renter }).renter
    }
    return data as Renter
  }

  /**
   * Renter portal: leases (GET /rental/renters/me/leases).
   * Caller-scoped — backend filters by JWT-derived renter, no leak to other
   * renters in the same tenant. Replaces leaseApi.listLeases for renter views.
   *
   * Backend response shape (per renter portal handler):
   *   { lease_id, lease_number, status, property_id, property_name, address,
   *     monthly_rent (number), currency, payment_day, start_date, end_date,
   *     auto_renew, days_until_expiry, created_at }
   *
   * The UI everywhere else consumes the agency Lease shape: { id,
   * monthly_rent: { amount, currency }, ... }. Normalize here so callers
   * don't have to special-case the portal payload.
   */
  async getMyLeases(params?: {
    status?: string
    page?: number
    limit?: number
  }): Promise<{ leases: Array<Record<string, unknown>>; total: number; page: number; page_size: number }> {
    const response = await this.client.get<ApiResponse<{
      items?: Array<Record<string, unknown>>
      total?: number
      page?: number
      page_size?: number
    }>>('/rental/renters/me/leases', { params: params ?? { status: 'active', page: 1, limit: 20 } })
    const data = response.data?.data
    const rawItems = data?.items ?? []
    const leases = rawItems.map((raw) => {
      const r = raw as Record<string, unknown>
      const id = (r.id as string) ?? (r.lease_id as string) ?? ''
      const monthlyRentRaw = r.monthly_rent
      const currency = (r.currency as string) || 'XOF'
      // Wrap a flat numeric monthly_rent into { amount, currency }; pass
      // through if backend already returned an object.
      const monthlyRent =
        typeof monthlyRentRaw === 'number'
          ? { amount: monthlyRentRaw, currency }
          : monthlyRentRaw
      // Renter portal returns payment_day / auto_renew at the top level, but
      // the agency Lease shape (and the dashboard UI) expects them nested
      // under lease_terms. Merge into an existing lease_terms if the backend
      // ever starts returning one alongside.
      const existingTerms = (r.lease_terms as Record<string, unknown> | undefined) ?? {}
      const leaseTerms = {
        ...existingTerms,
        ...(typeof r.payment_day === 'number' ? { payment_day: r.payment_day } : {}),
        ...(typeof r.auto_renew === 'boolean' ? { auto_renewal: r.auto_renew } : {}),
      }
      return {
        ...r,
        id,
        lease_id: id,
        monthly_rent: monthlyRent,
        currency,
        lease_terms: leaseTerms,
      }
    })
    return {
      leases,
      total: data?.total ?? 0,
      page: data?.page ?? 1,
      page_size: data?.page_size ?? 20,
    }
  }

  /**
   * Renter portal: payment history (GET /rental/renters/me/payments).
   * Caller-scoped. Use this instead of rentalPaymentApi.getPaymentsByLease in
   * renter views — that endpoint is agency-side and accepts an arbitrary
   * lease_id, which leaks data when called by a renter.
   *
   * Backend response shape (per renter portal handler):
   *   { payment_id, lease_id, property_name, period_start, period_end,
   *     due_date, amount (number), currency, paid_amount (number), balance,
   *     status }
   *
   * The UI everywhere consumes the agency RentPayment shape: { id,
   * amount_due: { amount, currency }, amount_paid: { amount, currency },
   * paid_date, created_at, ... }. Normalize here so callers don't have to
   * special-case the portal payload — and so a missing `id` doesn't blow
   * up template render via `payment.id.slice(...)`.
   */
  async getMyPayments(params?: {
    year?: number
    lease_id?: string
    status?: string
    page?: number
    limit?: number
  }): Promise<{ payments: Array<Record<string, unknown>>; total: number; page: number; page_size: number }> {
    const response = await this.client.get<ApiResponse<{
      items?: Array<Record<string, unknown>>
      total?: number
      page?: number
      page_size?: number
    }>>('/rental/renters/me/payments', { params: params ?? { page: 1, limit: 20 } })
    const data = response.data?.data
    const rawItems = data?.items ?? []

    // Drop Go zero-time sentinels that would otherwise become 1 Jan 0001
    // dates in the UI.
    const sanitizeDate = (v: unknown): string | undefined => {
      if (typeof v !== 'string' || !v) return undefined
      if (v.startsWith('0001-01-01')) return undefined
      return v
    }

    const payments = rawItems.map((raw) => {
      const r = raw as Record<string, unknown>
      const id = (r.id as string) ?? (r.payment_id as string) ?? ''
      const currency = (r.currency as string) || 'XOF'
      const amountDueRaw = r.amount
      const amountPaidRaw = r.paid_amount
      const amount_due =
        typeof amountDueRaw === 'number'
          ? { amount: amountDueRaw, currency }
          : amountDueRaw
      const amount_paid =
        typeof amountPaidRaw === 'number'
          ? { amount: amountPaidRaw, currency }
          : amountPaidRaw
      return {
        ...r,
        id,
        payment_id: id,
        currency,
        amount_due,
        amount_paid,
        period_start: sanitizeDate(r.period_start),
        period_end: sanitizeDate(r.period_end),
        due_date: sanitizeDate(r.due_date) ?? r.due_date,
      }
    })

    return {
      payments,
      total: data?.total ?? 0,
      page: data?.page ?? 1,
      page_size: data?.page_size ?? 20,
    }
  }

  /**
   * Renter portal: documents — invoices, receipts, lease agreements
   * (GET /rental/renters/me/documents). Caller-scoped. Replaces the agency-side
   * /api/v1/documents call that was leaking other renters' invoices to the
   * client (filed in the privacy issue).
   *
   * Returned items have shape: { document_id, document_type, title, amount,
   * currency, status, document_date, lease_id, lease_number, download_url }.
   */
  async getMyDocuments(params?: {
    type?: 'invoice' | 'receipt' | 'lease_agreement' | string
    lease_id?: string
    page?: number
    limit?: number
  }): Promise<{ documents: Array<Record<string, unknown>>; total: number; page: number; page_size: number }> {
    const response = await this.client.get<ApiResponse<{
      items?: Array<Record<string, unknown>>
      total?: number
      page?: number
      page_size?: number
    }>>('/rental/renters/me/documents', { params: params ?? { page: 1, limit: 20 } })
    const data = response.data?.data
    return {
      documents: data?.items ?? [],
      total: data?.total ?? 0,
      page: data?.page ?? 1,
      page_size: data?.page_size ?? 20,
    }
  }

  /**
   * Renter portal: maintenance requests (GET /rental/renters/me/maintenance).
   */
  async getMyMaintenance(params?: {
    status?: string
    property_id?: string
    page?: number
    limit?: number
  }): Promise<{ requests: Array<Record<string, unknown>>; total: number; page: number; page_size: number }> {
    const response = await this.client.get<ApiResponse<{
      items?: Array<Record<string, unknown>>
      total?: number
      page?: number
      page_size?: number
    }>>('/rental/renters/me/maintenance', { params: params ?? { page: 1, limit: 20 } })
    const data = response.data?.data
    return {
      requests: data?.items ?? [],
      total: data?.total ?? 0,
      page: data?.page ?? 1,
      page_size: data?.page_size ?? 20,
    }
  }

  /**
   * Renter portal: aggregated home dashboard (GET /rental/renters/me/home).
   */
  async getMyRenterHome(): Promise<Record<string, unknown>> {
    const response = await this.client.get<ApiResponse<Record<string, unknown>>>(
      '/rental/renters/me/home',
    )
    return response.data?.data ?? {}
  }

  /**
   * List renters pending verification (GET /rental/renters/pending-verification).
   */
  async getPendingVerificationRenters(): Promise<RenterListResponse> {
    const response = await this.client.get<unknown>('/rental/renters/pending-verification')
    return normalizeRenterListResponse(response.data)
  }

  /**
   * List verified renters (GET /rental/renters/verified).
   */
  async getVerifiedRenters(): Promise<RenterListResponse> {
    const response = await this.client.get<unknown>('/rental/renters/verified')
    return normalizeRenterListResponse(response.data)
  }

  /**
   * Search renters (POST /rental/renters/search). Backend expects RenterSearchCriteria; tenant_id is set server-side.
   */
  async searchRenters(criteria: RenterSearchCriteria): Promise<RenterListResponse> {
    const payload = {
      search_text: criteria.search_text,
      verification_status: criteria.verification_status,
      email: criteria.email,
      phone: criteria.phone,
      first_name: criteria.first_name,
      last_name: criteria.last_name,
      min_income: criteria.min_income,
      max_income: criteria.max_income,
      currency: criteria.currency || 'XOF',
      offset: criteria.offset ?? 0,
      limit: criteria.limit ?? 20,
      sort_by: criteria.sort_by || 'created_at',
      sort_order: criteria.sort_order || 'desc',
    }
    const response = await this.client.post<unknown>('/rental/renters/search', payload)
    return normalizeRenterListResponse(response.data)
  }

  /**
   * Check if renter is qualified for a lease (GET /rental/renters/:id/verify-for-lease).
   * Requires monthly_rent query param (amount in minor currency units); optional currency (default XOF).
   */
  async verifyRenterForLease(
    renterId: string,
    monthlyRent: number,
    currency = 'XOF',
  ): Promise<RenterVerifyForLeaseResult> {
    const response = await this.client.get<ApiResponse<RenterVerifyForLeaseResult>>(
      `/rental/renters/${renterId}/verify-for-lease`,
      { params: { monthly_rent: monthlyRent, currency } },
    )
    const data = response.data?.data ?? response.data
    return data as RenterVerifyForLeaseResult
  }

  /**
   * Get invoices for a renter (GET /rental/renters/:id/invoices).
   */
  async getRenterInvoices(
    renterId: string,
    params?: { page?: number; page_size?: number; status?: string; type?: string },
  ): Promise<{ invoices: RentalInvoice[]; total: number }> {
    const response = await this.client.get<unknown>(`/rental/renters/${renterId}/invoices`, {
      params: params ?? { page: 1, page_size: 20 },
    })
    const raw = response.data as Record<string, unknown>
    const nested = (raw?.data ?? raw) as Record<string, unknown>
    const invoices = (nested?.invoices ?? []) as RentalInvoice[]
    const total = (nested?.total_count as number) ?? (nested?.total as number) ?? invoices.length
    return { invoices, total }
  }

  /**
   * Set employment info (PUT /rental/renters/:id/employment). Used by create and edit flows.
   */
  async setEmploymentInfo(
    renterId: string,
    payload: {
      employer_name: string
      job_title: string
      employment_type: string
      start_date: string
      employer_contact?: string
      employer_address?: string
      years_employed?: number
      is_current_job?: boolean
    },
  ): Promise<void> {
    await this.client.put(`/rental/renters/${renterId}/employment`, payload)
  }

  /**
   * Set financial info (PUT /rental/renters/:id/financial). Used by create and edit flows.
   */
  async setFinancialInfo(
    renterId: string,
    payload: {
      monthly_income?: { amount: number; currency: string }
      credit_score?: number | null
      bank_info: {
        bank_name: string
        account_type: string
        account_exists?: boolean
      }
    },
  ): Promise<void> {
    await this.client.put(`/rental/renters/${renterId}/financial`, payload)
  }

  /**
   * Set rental preferences (PUT /rental/renters/:id/preferences). Used by create and edit flows.
   */
  async setRentalPreferences(
    renterId: string,
    payload: {
      max_rent: number
      currency: string
      preferred_areas?: string[]
      min_bedrooms?: number
      min_bathrooms?: number
      pet_friendly?: boolean
      furnished_required?: boolean
      parking_required?: boolean
      preferred_move_in?: string
    },
  ): Promise<void> {
    await this.client.put(`/rental/renters/${renterId}/preferences`, payload)
  }

  /**
   * Add a reference (POST /rental/renters/:id/references). Used by create and edit flows. Note: backend only supports add; repeated saves may add duplicates.
   */
  async addReference(
    renterId: string,
    payload: {
      name: string
      relationship: string
      phone: string
      email?: string
      years_known?: number
    },
  ): Promise<void> {
    await this.client.post(`/rental/renters/${renterId}/references`, {
      ...payload,
      years_known: payload.years_known ?? 1,
    })
  }

  /**
   * Get masked renter identity (GET /rental/renters/:id/identity)
   */
  async getRenterIdentity(renterId: string): Promise<RenterIdentityMasked | null> {
    try {
      const response = await this.client.get<ApiResponse<RenterIdentityMasked>>(
        `/rental/renters/${renterId}/identity`,
      )
      const data = response.data?.data ?? response.data
      return (data as RenterIdentityMasked) ?? null
    } catch (error: unknown) {
      const err = error as { response?: { status?: number; data?: { message?: string } } }
      if (err?.response?.status === 404) return null
      console.error('Failed to fetch renter identity:', error)
      throw error
    }
  }

  /**
   * Get full renter identity (GET /rental/renters/:id/identity/full).
   * Requires elevated permission (renter_identity:read_full); backend may return 403.
   */
  async getRenterIdentityFull(renterId: string): Promise<RenterIdentityFull> {
    const response = await this.client.get<ApiResponse<RenterIdentityFull>>(
      `/rental/renters/${renterId}/identity/full`,
    )
    const data = response.data?.data ?? response.data
    return data as RenterIdentityFull
  }

  /**
   * Verify renter identity (POST /rental/renters/:id/identity/verify)
   */
  async verifyRenterIdentity(renterId: string): Promise<RenterIdentityMasked> {
    const response = await this.client.post<ApiResponse<RenterIdentityMasked>>(
      `/rental/renters/${renterId}/identity/verify`,
      {},
    )
    const data = response.data?.data ?? response.data
    return data as RenterIdentityMasked
  }

  /**
   * Reject renter identity (POST /rental/renters/:id/identity/reject). Reason is required.
   */
  async rejectRenterIdentity(
    renterId: string,
    payload: RenterIdentityRejectRequest,
  ): Promise<RenterIdentityMasked> {
    const response = await this.client.post<ApiResponse<RenterIdentityMasked>>(
      `/rental/renters/${renterId}/identity/reject`,
      payload,
    )
    const data = response.data?.data ?? response.data
    return data as RenterIdentityMasked
  }

  /**
   * Update renter identity (PUT /rental/renters/:id/identity).
   * Sensitive fields (passport_number, national_id) are encrypted by the backend.
   */
  async updateRenterIdentity(
    renterId: string,
    payload: UpdateRenterIdentityRequest,
  ): Promise<RenterIdentityMasked> {
    const response = await this.client.put<ApiResponse<RenterIdentityMasked>>(
      `/rental/renters/${renterId}/identity`,
      payload,
    )
    const data = response.data?.data ?? response.data
    return data as RenterIdentityMasked
  }

  /**
   * Get renters count
   */
  async getRentersCount(): Promise<number> {
    try {
      const response = await this.getRenters({ page: 1, page_size: 1 })
      return response.data.total || 0
    } catch (error: unknown) {
      console.error(
        'Failed to fetch renters count:',
        error instanceof Error ? error.message : error,
      )
      return 0
    }
  }

  /**
   * Get active renters count
   */
  async getActiveRentersCount(): Promise<number> {
    try {
      const response = await this.getRenters({ status: 'active', page: 1, page_size: 1 })
      return response.data.total || 0
    } catch (error: unknown) {
      console.error(
        'Failed to fetch active renters count:',
        error instanceof Error ? error.message : error,
      )
      return 0
    }
  }

  /**
   * Bulk import renters from CSV.
   * @deprecated Backend has no POST /rental/renters/bulk-import. Use importApi job-based flow (createImportJob) for renter imports instead.
   */
  async bulkImportRenters(renters: BulkRenterImportRow[]): Promise<BulkRenterImportResult> {
    try {
      // Transform bulk import rows to CreateRenterInput format
      const rentersToCreate = renters.map((row) => {
        // Generate a user_id for the renter (will be used in createRenter function)
        const user_id = crypto.randomUUID()

        const renterData: CreateRenterInput & {
          user_id?: string
          status?: string
          employment?: {
            status: string
            employer_name?: string
            employer_phone?: string
            monthly_income?: number
            currency?: string
          }
          financial?: { monthly_income: number; currency: string }
          metadata?: Record<string, unknown>
        } = {
          user_id,
          renter_type: row.renter_type,
          status: row.status === 'prospect' ? 'pending' : row.status,
          first_name: row.first_name,
          last_name: row.last_name,
          email: row.email,
          phone: row.phone,
          date_of_birth: row.date_of_birth ? new Date(row.date_of_birth).toISOString() : undefined,
          nationality: row.nationality,
          company_name: row.company_name,
          tax_id: row.tax_id,
        }

        // Add address if provided
        if (row.address_street || row.address_city) {
          renterData.address = {
            street: row.address_street || '',
            city: row.address_city || '',
            district: row.address_district || '',
            region: row.address_region || '',
            country: row.address_country || '',
            postal_code: row.address_postal_code || '',
          }
        }

        // Add employment info if provided
        if (row.employment_status) {
          renterData.employment = {
            status: row.employment_status,
            employer_name: row.employer_name,
            employer_phone: row.employer_phone,
            monthly_income: row.monthly_income,
            currency: row.currency || 'XOF',
          }
        }

        // Add financial info if provided
        if (row.monthly_income) {
          renterData.financial = {
            monthly_income: row.monthly_income,
            currency: row.currency || 'XOF',
          }
        }

        // Add emergency contact if provided
        if (row.emergency_contact_name) {
          renterData.emergency_contact = {
            name: row.emergency_contact_name,
            relationship: row.emergency_contact_relationship || '',
            phone: row.emergency_contact_phone || '',
            email: row.emergency_contact_email,
          }
        }

        // Add preferences if provided
        if (row.move_in_date || row.max_budget) {
          renterData.preferences = {
            move_in_date: row.move_in_date ? new Date(row.move_in_date).toISOString() : undefined,
            lease_duration: row.lease_duration_months,
            max_budget: row.max_budget,
            preferred_locations: row.preferred_locations?.split('|'),
            number_of_occupants: row.number_of_occupants,
            has_pets: row.has_pets === 'yes',
            pet_details: row.pet_details,
          }
        }

        // Add metadata including property linkage and notes
        renterData.metadata = {
          notes: row.notes,
          import_date: new Date().toISOString(),
          is_prospect: row.status === 'prospect',
        }

        if (row.property_id) {
          renterData.metadata.linked_property_id = row.property_id
        }
        if (row.property_address) {
          renterData.metadata.property_address = row.property_address
        }

        return renterData
      })

      const response = await this.client.post<ApiResponse<BulkRenterImportResult>>(
        '/rental/renters/bulk-import',
        { renters: rentersToCreate },
      )
      return response.data.data
    } catch (error: unknown) {
      console.error(
        'Failed to bulk import renters:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }
}

export const renterApi = new RenterApiService()
