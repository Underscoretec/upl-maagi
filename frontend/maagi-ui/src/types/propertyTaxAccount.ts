/**
 * Property Tax Account Types
 *
 * Represents property tax registration accounts for owners
 * (e.g., NCC numbers in Ivory Coast)
 */

import type { TaxpayerType, FeePolicyKind } from '@/features/property-tax/utils/fiscal'

export type PropertyTaxAccountStatus = 'active' | 'suspended' | 'closed'

/**
 * Management Type - who manages the tax account
 */
export type ManagementType = 'agency' | 'self' | 'other'

/**
 * Property Tax Account Response (Masked)
 * Default response from GET /api/v1/tax/accounts/:id
 */
export interface PropertyTaxAccountResponse {
  id: string
  tenant_id: string
  owner_id: string
  owner_code?: string
  /** Company name, or first and last names. */
  owner_name?: string
  /** Title code of an individual owner; empty for a company. */
  owner_salutation?: string
  owner_type?: string
  has_account_number: boolean
  account_number_last4?: string
  jurisdiction_code: string
  jurisdiction_name: string
  status: PropertyTaxAccountStatus
  current_management_type: ManagementType
  registration_date?: string
  taxpayer_type?: TaxpayerType | null
  tax_regime?: string | null
  taxpayer_subcategory?: string | null
  origin?: 'manual' | 'import'
  declaration_fee_policy?: FeePolicyKind | null // null = agency default
  declaration_fee_discount_percent?: number | null
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

/**
 * Property Tax Account Full Response (Unmasked)
 * Response from GET /api/v1/tax/accounts/:id/full
 * This endpoint is audited - use with caution
 */
export interface PropertyTaxAccountFullResponse {
  id: string
  tenant_id: string
  owner_id: string
  owner_code?: string
  account_number: string // Full unmasked value
  jurisdiction_code: string
  jurisdiction_name: string
  status: PropertyTaxAccountStatus
  current_management_type: ManagementType
  registration_date?: string
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

/**
 * Create Property Tax Account Request
 */
export interface CreatePropertyTaxAccountRequest {
  owner_id: string
  /** ISO country code; the server uses the agency's country when it is left out. */
  jurisdiction_code?: string
  account_number?: string // Optional on create
  registration_date?: string
  current_management_type?: ManagementType
}

/**
 * Update Property Tax Account Request
 */
export interface UpdatePropertyTaxAccountRequest {
  jurisdiction_code?: string
  registration_date?: string
  current_management_type?: ManagementType
  taxpayer_type?: TaxpayerType
  tax_regime?: string
  /** Empty clears it. */
  taxpayer_subcategory?: string
  /** `inherit` clears the owner's own policy so the agency default applies. */
  declaration_fee_policy?: FeePolicyKind | 'inherit'
  declaration_fee_discount_percent?: number
}

/**
 * Set Account Number Request
 */
export interface SetAccountNumberRequest {
  account_number: string
}

/**
 * Lookup or Create Request
 */
export interface LookupOrCreateRequest {
  owner_code: string
  jurisdiction_code: string
  account_number?: string
  current_management_type?: ManagementType
}

/**
 * Property Tax Account Filters for list endpoint
 */
export interface PropertyTaxAccountFilters {
  status?: PropertyTaxAccountStatus
  jurisdiction_code?: string
  owner_id?: string
  owner_code?: string
  page?: number
  limit?: number
}

/**
 * Property Tax Account List Response
 * Note: Backend returns items/page/page_size/has_next, frontend transforms to accounts/page/hasMore
 */
export interface PropertyTaxAccountListResponse {
  accounts: PropertyTaxAccountResponse[]
  total: number
  limit: number
  // Backend fields (snake_case, standard paginated response)
  items?: PropertyTaxAccountResponse[] | null
  page_size?: number
  has_next?: boolean
  offset?: number
  has_more?: boolean
  // Frontend computed fields
  page?: number
  hasMore?: boolean
}
