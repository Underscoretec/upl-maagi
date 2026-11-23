/**
 * Property Tax Account Types
 *
 * Represents property tax registration accounts for owners
 * (e.g., NCC numbers in Ivory Coast)
 */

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
  has_account_number: boolean
  account_number_last4?: string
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
  jurisdiction_code: string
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
 * Note: Backend returns offset/has_more, frontend transforms to page/hasMore
 */
export interface PropertyTaxAccountListResponse {
  accounts: PropertyTaxAccountResponse[]
  total: number
  limit: number
  // Backend fields (snake_case)
  offset?: number
  has_more?: boolean
  // Frontend computed fields
  page?: number
  hasMore?: boolean
}

/**
 * Jurisdiction option for dropdowns
 */
export interface TaxJurisdiction {
  code: string
  name: string
  country: string
  description?: string
}

/**
 * Common jurisdictions (can be extended)
 */
export const TAX_JURISDICTIONS: TaxJurisdiction[] = [
  { code: 'CI-AB', name: 'Abidjan', country: 'CI', description: 'Côte d\'Ivoire - Abidjan' },
  { code: 'CI-YM', name: 'Yamoussoukro', country: 'CI', description: 'Côte d\'Ivoire - Yamoussoukro' },
  { code: 'CI-BS', name: 'Bassam', country: 'CI', description: 'Côte d\'Ivoire - Grand-Bassam' },
  { code: 'CI-SM', name: 'San-Pédro', country: 'CI', description: 'Côte d\'Ivoire - San-Pédro' },
  { code: 'CI-MN', name: 'Man', country: 'CI', description: 'Côte d\'Ivoire - Man' },
  { code: 'CI-DL', name: 'Daloa', country: 'CI', description: 'Côte d\'Ivoire - Daloa' },
  { code: 'CI-KO', name: 'Korhogo', country: 'CI', description: 'Côte d\'Ivoire - Korhogo' },
]
