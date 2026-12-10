import { createApiClient, handleApiResponse } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'

// Tenant Types
export interface Tenant {
  id: string
  name: string
  slug: string
  domain?: string
  agency_type: 'independent_agency' | 'franchise' | 'network' | 'brokerage'
  admin_user_id?: string
  status: 'active' | 'suspended' | 'inactive' | 'onboarding' | 'trial'
  /** ISO 3166-1 alpha-2 country code — the agency's country-pack identity
   *  (distinct from company_info.address.country, which is the postal name). */
  country?: string
  subscription: Subscription
  onboarding_state: OnboardingState
  settings: TenantSettings
  company_info: CompanyInfo
  billing_info: BillingInfo
  payment_methods: PaymentMethod[]
  localization: Localization
  branding?: Branding
  integrations: Integration[]
  created_at: string
  updated_at: string
}

export interface Subscription {
  plan_id: string
  plan_name: string
  status: string
  start_date: string
  end_date?: string
  auto_renew: boolean
  max_users: number
  max_properties: number
}

export interface OnboardingState {
  stage: 'company_info' | 'admin_user' | 'payment' | 'configuration' | 'completed'
  completed_steps: string[]
  pending_steps: string[]
  started_at: string
  completed_at?: string
  error_message?: string
}

export interface TenantSettings {
  allow_self_registration: boolean
  default_user_role: string
  supported_languages: string[]
  timezone: string
  currency: string
  max_users: number
  features: Record<string, boolean>
}

export interface CompanyInfo {
  legal_name: string
  business_license?: string
  tax_id?: string
  registration_num?: string
  address: {
    street: string
    city: string
    state?: string
    postal_code?: string
    country: string
  }
  phone?: {
    country_code: string
    number: string
  }
  email?: {
    address: string
  }
  website?: string
  description?: string
  business_hours?: BusinessHours
  /** Legal details, keyed by the country's business_registration form fields. */
  legal?: Record<string, unknown>
}

export interface BusinessHours {
  monday?: DayHours
  tuesday?: DayHours
  wednesday?: DayHours
  thursday?: DayHours
  friday?: DayHours
  saturday?: DayHours
  sunday?: DayHours
}

export interface DayHours {
  open: string
  close: string
  is_closed?: boolean
}

export interface BillingInfo {
  billing_email?: string
  billing_address?: {
    street: string
    city: string
    state?: string
    postal_code?: string
    country: string
  }
  tax_exempt?: boolean
}

export interface PaymentMethod {
  id: string
  type: 'card' | 'bank_transfer' | 'mobile_money'
  provider: string
  is_default: boolean
  details: Record<string, any>
  verified_at?: string
}

export interface Localization {
  primary_language: string
  secondary_languages?: string[]
  timezone: string
  currency: string
  number_format: {
    decimal_separator: string
    thousands_separator: string
    currency_position: 'prefix' | 'suffix'
  }
  address_format: {
    street_first: boolean
    postal_code_format: string
    required_fields: string[]
  }
}

export interface Branding {
  logo_url?: string
  primary_color?: string
  secondary_color?: string
  accent_color?: string
  brand_fonts?: string[]
  letterhead_template?: string
  email_signature?: string
}

export interface Integration {
  id: string
  type: 'payment_gateway' | 'property_portal' | 'accounting'
  provider: string
  config: Record<string, any>
  enabled: boolean
  created_at: string
  updated_at: string
}

class TenantApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Get the current authenticated user's tenant
   */
  async getCurrentTenant(): Promise<Tenant> {
    try {
      const response = await this.client.get<ApiResponse<Tenant>>('/tenants/current')
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Get current tenant API call failed:', error.message)
      throw error
    }
  }

  /**
   * Replace the agency's legal details (agency admins). 422 legal_details_invalid
   * carries the rejected fields in details.fields ({ field, code }).
   */
  async updateLegalDetails(values: Record<string, unknown>): Promise<Tenant> {
    const response = await this.client.put<ApiResponse<Tenant>>('/tenants/current/legal-details', { values })
    return handleApiResponse(response)
  }

  /**
   * Update the current tenant
   */
  async updateCurrentTenant(updates: Partial<Tenant>): Promise<Tenant> {
    try {
      // For updates, we'd typically use a PATCH endpoint
      // Since we only have the general endpoint, we'll construct the proper payload
      const response = await this.client.put<ApiResponse<Tenant>>('/tenants/current', updates)
      return handleApiResponse(response)
    } catch (error: any) {
      console.error('Update current tenant API call failed:', error.message)
      throw error
    }
  }
}

export const tenantApi = new TenantApiService()
