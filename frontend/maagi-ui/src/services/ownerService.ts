/**
 * Owner API service
 * Handles all owner-related API operations
 */

import type { AxiosResponse } from 'axios'
import { apiClient, handleApiResponse } from './apiClient'
import type { 
  Owner, 
  OwnerSelectorItem, 
  CreateOwnerData, 
  UpdateOwnerData, 
  OwnerFilters, 
  OwnerListResponse 
} from '@/types/owner'
import type { ApiResponse } from '@/types/api'

export class OwnerService {
  private readonly baseUrl = '/owners'

  /**
   * Get all owners with optional filtering
   */
  async getOwners(filters?: OwnerFilters): Promise<OwnerListResponse> {
    const response: AxiosResponse<ApiResponse<OwnerListResponse>> = await apiClient.get(this.baseUrl, {
      params: filters
    })
    const data = handleApiResponse(response) as any
    // Normalize: new format uses data.items, legacy uses data.owners
    return {
      owners: data.items || data.owners || [],
      total: data.total ?? 0,
      page: data.page ?? 1,
      page_size: data.page_size ?? 20,
    }
  }

  /**
   * Export the full filtered owner set as a CSV blob.
   *
   * Hits the unified `GET /owners?format=csv` endpoint — the same handler
   * the JSON list uses, but with the `format=csv` branch enabled. Every
   * JSON filter (search / status / verification_status /
   * id_verification_status) applies identically; pagination is handled
   * server-side, the response is the full filtered set.
   *
   * Server-side composition is the authoritative path for two reasons:
   *   1. It includes EVERY owner matching the filter (the in-memory
   *      `exportOwners` in the list view was bounded by whatever the
   *      current page had loaded — broken for any tenant > 20 owners).
   *   2. It carries `legacy_owner_id` (from owners.metadata), so the same
   *      bundle works for the legacy-migration transform script without
   *      a separate trip.
   */
  async exportOwnersCSV(filters?: OwnerFilters): Promise<Blob> {
    const response = await apiClient.get(this.baseUrl, {
      params: { ...filters, format: 'csv' },
      responseType: 'blob',
    })
    return response.data
  }

  /**
   * Get a single owner by ID
   */
  async getOwner(id: string): Promise<Owner> {
    const response: AxiosResponse<ApiResponse<Owner>> = await apiClient.get(`${this.baseUrl}/${id}`)
    return handleApiResponse(response)
  }

  /**
   * Create a new owner
   */
  async createOwner(data: CreateOwnerData): Promise<Owner> {
    const response: AxiosResponse<ApiResponse<Owner>> = await apiClient.post(this.baseUrl, data)
    return handleApiResponse(response)
  }

  /**
   * Update an existing owner
   */
  async updateOwner(id: string, data: UpdateOwnerData): Promise<Owner> {
    const response: AxiosResponse<ApiResponse<Owner>> = await apiClient.put(`${this.baseUrl}/${id}`, data)
    return handleApiResponse(response)
  }

  /**
   * Delete an owner
   */
  async deleteOwner(id: string): Promise<void> {
    const response: AxiosResponse<ApiResponse<void>> = await apiClient.delete(`${this.baseUrl}/${id}`)
    return handleApiResponse(response)
  }

  /**
   * Save the succession details of an estate owner (PUT /owners/:id/succession). The backend opens the
   * pending case when the owner is created; this records who died, when, and how many heirs.
   */
  async saveSuccession(
    ownerId: string,
    body: { deceased_salutation?: string; deceased_name?: string; death_date?: string; heir_count?: number },
  ): Promise<unknown> {
    const response: AxiosResponse<ApiResponse<unknown>> = await apiClient.put(`${this.baseUrl}/${ownerId}/succession`, body)
    return handleApiResponse(response)
  }

  /**
   * Create a bank account for an owner.
   *
   * Body is snake_case at the wire to match the backend
   * `CreateBankAccountRequest` DTO (`internal/modules/owner/application/services/owner_dto.go:133`).
   * Required: account_holder_name, bank_name, account_number.
   * Optional: bank_code, iban, swift, account_type, currency, notes.
   * is_primary defaults to false (caller passes true for the primary account).
   */
  async createBankAccount(
    ownerId: string,
    data: {
      accountHolderName: string
      bankName: string
      accountNumber: string
      bankCode?: string
      iban?: string
      swift?: string
      accountType?: string
      currency?: string
      isPrimary?: boolean
      notes?: string
      label?: string
    },
  ): Promise<unknown> {
    const body = {
      account_holder_name: data.accountHolderName,
      bank_name: data.bankName,
      account_number: data.accountNumber,
      bank_code: data.bankCode ?? '',
      iban: data.iban ?? '',
      swift: data.swift ?? '',
      account_type: data.accountType ?? '',
      currency: data.currency ?? '',
      is_primary: data.isPrimary ?? false,
      notes: data.notes ?? '',
      ...(data.label ? { label: data.label } : {}),
    }
    const response: AxiosResponse<ApiResponse<unknown>> = await apiClient.post(
      `${this.baseUrl}/${ownerId}/bank-accounts`,
      body,
    )
    return handleApiResponse(response)
  }

  /**
   * GET /api/v1/owners/:id/bank-accounts — list (masked) bank accounts for
   * an owner. Returns the BE BankAccountResponse rows verbatim (snake_case);
   * callers are responsible for mapping to camelCase for view use.
   */
  async getBankAccounts(ownerId: string): Promise<Array<Record<string, unknown>>> {
    const response: AxiosResponse<ApiResponse<Array<Record<string, unknown>> | { items: Array<Record<string, unknown>> }>> =
      await apiClient.get(`${this.baseUrl}/${ownerId}/bank-accounts`)
    const data = handleApiResponse(response)
    if (Array.isArray(data)) return data
    return (data as { items?: Array<Record<string, unknown>> }).items ?? []
  }

  /**
   * PATCH /api/v1/owners/:id/bank-accounts/:accountId — partial update.
   * Only fields supplied in `patch` are sent; backend accepts snake_case keys.
   */
  async updateBankAccount(
    ownerId: string,
    accountId: string,
    patch: Partial<{
      bankName: string
      bankCode: string
      accountNumber: string
      accountHolderName: string
      accountType: string
      iban: string
      swift: string
      isPrimary: boolean
      isActive: boolean
      currency: string
      notes: string
      label: string
    }>,
  ): Promise<unknown> {
    const body: Record<string, unknown> = {}
    if (patch.bankName !== undefined) body.bank_name = patch.bankName
    if (patch.bankCode !== undefined) body.bank_code = patch.bankCode
    if (patch.accountNumber !== undefined) body.account_number = patch.accountNumber
    if (patch.accountHolderName !== undefined) body.account_holder_name = patch.accountHolderName
    if (patch.accountType !== undefined) body.account_type = patch.accountType
    if (patch.iban !== undefined) body.iban = patch.iban
    if (patch.swift !== undefined) body.swift = patch.swift
    if (patch.isPrimary !== undefined) body.is_primary = patch.isPrimary
    if (patch.isActive !== undefined) body.is_active = patch.isActive
    if (patch.currency !== undefined) body.currency = patch.currency
    if (patch.notes !== undefined) body.notes = patch.notes
    if (patch.label !== undefined) body.label = patch.label
    const response: AxiosResponse<ApiResponse<unknown>> = await apiClient.patch(
      `${this.baseUrl}/${ownerId}/bank-accounts/${accountId}`,
      body,
    )
    return handleApiResponse(response)
  }

  /**
   * DELETE /api/v1/owners/:id/bank-accounts/:accountId — soft-delete.
   */
  async deleteBankAccount(ownerId: string, accountId: string): Promise<void> {
    await apiClient.delete(`${this.baseUrl}/${ownerId}/bank-accounts/${accountId}`)
  }

  /**
   * GET /api/v1/owners/:id/bank-accounts/full — returns unmasked bank account
   * data. The backend enforces elevated-role permission and writes an audit
   * log entry for every call (regardless of grant or deny). Throws on 403.
   */
  async getBankAccountsFull(ownerId: string): Promise<Array<Record<string, unknown>>> {
    const response: AxiosResponse<ApiResponse<Array<Record<string, unknown>> | { items: Array<Record<string, unknown>> }>> =
      await apiClient.get(`${this.baseUrl}/${ownerId}/bank-accounts/full`)
    const data = handleApiResponse(response)
    if (Array.isArray(data)) return data
    return (data as { items?: Array<Record<string, unknown>> }).items ?? []
  }

  /**
   * Transform owner data for use in Owner Selector
   * This adds computed properties needed by the selector component
   */
  transformForOwnerSelector(owners: Owner[]): OwnerSelectorItem[] {
    return owners.map(owner => ({
      ...owner,
      name: this.computeOwnerName(owner),
      propertyCount: Math.floor(Math.random() * 10) + 1, // TODO: Replace with real data
      monthlyRevenue: Math.floor(Math.random() * 50000) + 10000, // TODO: Replace with real data
      alertCount: Math.floor(Math.random() * 5), // TODO: Replace with real data
      issueCount: Math.floor(Math.random() * 3), // TODO: Replace with real data
      rentedCount: Math.floor(Math.random() * 8) + 1, // TODO: Replace with real data
      vacantCount: Math.floor(Math.random() * 2), // TODO: Replace with real data
      lastActivity: this.generateRandomDate(), // TODO: Replace with real data
      isFavorite: Math.random() > 0.7, // TODO: Replace with real data
      isRecent: Math.random() > 0.6, // TODO: Replace with real data
      needsAttention: Math.random() > 0.8, // TODO: Replace with real data
      isHighActivity: Math.random() > 0.7, // TODO: Replace with real data
      isNew: new Date(owner.created_at).getTime() > Date.now() - (7 * 24 * 60 * 60 * 1000) // New if created in last 7 days
    }))
  }

  /**
   * Get owners formatted for Owner Selector
   */
  async getOwnersForSelector(filters?: OwnerFilters): Promise<OwnerSelectorItem[]> {
    const ownerData = await this.getOwners(filters)
    return this.transformForOwnerSelector(ownerData.owners)
  }

  /**
   * Compute display name for an owner.
   *
   * Priority order:
   * 1. company_name — populated for company / trust / partnership / joint_tenancy owners
   * 2. first_name + last_name — individual owners
   * 3. Empty-string fallback (caller provides localised label)
   *
   * Note: the legacy check `owner_type === 'corporate'` was incorrect because the
   * API stores type as 'company', 'trust', 'partnership', or 'joint_tenancy'.
   * We now treat any non-empty company_name as the authoritative display name
   * regardless of owner_type, so the function is resilient to future type additions.
   */
  computeOwnerName(owner: Owner): string {
    if (owner.company_name?.trim()) {
      return owner.company_name.trim()
    }
    const fullName = [owner.first_name, owner.last_name].filter(Boolean).join(' ').trim()
    return fullName
  }

  /**
   * Generate a random date within the last 30 days (for mock data)
   * TODO: Remove when real data is available
   */
  private generateRandomDate(): Date {
    const now = new Date()
    const thirtyDaysAgo = new Date(now.getTime() - (30 * 24 * 60 * 60 * 1000))
    const randomTime = thirtyDaysAgo.getTime() + Math.random() * (now.getTime() - thirtyDaysAgo.getTime())
    return new Date(randomTime)
  }

  /**
   * Check if the current user has an owner profile
   * Returns the owner ID if it exists, null otherwise
   */
  async getMyOwnerProfile(userId: string): Promise<string | null> {
    try {
      // In MAAGI, owner IDs use the same UUID as user IDs
      // So we just need to verify if an owner record exists for this user ID
      await this.getOwner(userId)
      return userId
    } catch (error: any) {
      // If owner not found, return null
      if (error.response?.status === 404) {
        return null
      }
      // Re-throw other errors
      throw error
    }
  }

  /**
   * Get properties for a specific owner
   */
  async getOwnerProperties(ownerId: string): Promise<any[]> {
    // RESTful endpoint: /owners/:id/properties (new API structure)
    // Standard MAAGI response: { success: true, message: "...", data: { properties: [...], total, page, page_size } }
    const response: AxiosResponse<ApiResponse<any>> = await apiClient.get(
      `${this.baseUrl}/${ownerId}/properties`
    )
    const data = handleApiResponse(response)
    // Extract properties from the nested data structure
    return data.properties || []
  }
}

// Export singleton instance
export const ownerService = new OwnerService()