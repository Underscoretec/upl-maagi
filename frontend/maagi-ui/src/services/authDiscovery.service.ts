/**
 * Auth Discovery Service
 * Handles authentication method discovery for unified login UX
 */

import type { AxiosInstance } from 'axios'
import { createApiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

// Types for discovery API
export type IdentifierType = 'email' | 'phone'

export interface AvailableAuthMethod {
  type: string
  enabled: boolean
  label?: string
}

// Backend response format (different from frontend interface)
interface BackendAuthMethod {
  method: string
  enabled: boolean
  display_name?: string
  hint?: string
}

interface BackendTenantOption {
  tenant_id: string
  tenant_name: string
  user_role: string
}

export interface DiscoverResponse {
  identifier_type: IdentifierType
  display_name?: string
  available_methods: BackendAuthMethod[]
  recommended_method?: string
  user_hint?: string
  tenant_id?: string
  tenants?: BackendTenantOption[]
}

export interface DiscoverRequest {
  identifier: string
}

// Frontend-friendly response format
export interface AuthMethodDiscoveryResult {
  identifierType: IdentifierType
  availableMethods: {
    type: string
    enabled: boolean
    label?: string
  }[]
  suggestedMethod?: string
  tenantId?: string
  tenants?: { tenantId: string; tenantName: string; userRole: string; userRoleSlug: string }[]
  // Convenience flags
  hasPassword: boolean
  hasPasskey: boolean
  hasMagicLink: boolean
  hasOTP: boolean
}

class AuthDiscoveryService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 10000
    })
  }

  /**
   * Detect identifier type (email or phone)
   */
  detectIdentifierType(identifier: string): IdentifierType {
    // Phone number patterns: starts with + or contains only digits and common phone chars
    const phonePattern = /^[\+]?[(]?[0-9]{1,4}[)]?[-\s\./0-9]*$/

    // Simple email check
    const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

    if (emailPattern.test(identifier)) {
      return 'email'
    } else if (phonePattern.test(identifier.replace(/\s/g, ''))) {
      return 'phone'
    }

    // Default to email for unknown formats
    return 'email'
  }

  /**
   * Validate identifier format
   */
  validateIdentifier(identifier: string): { valid: boolean; error?: string } {
    if (!identifier || identifier.trim() === '') {
      return { valid: false, error: 'Please enter your email or phone number' }
    }

    const type = this.detectIdentifierType(identifier)

    if (type === 'email') {
      const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
      if (!emailPattern.test(identifier)) {
        return { valid: false, error: 'Please enter a valid email address' }
      }
    } else if (type === 'phone') {
      // Basic phone validation - at least 10 digits
      const digits = identifier.replace(/\D/g, '')
      if (digits.length < 10) {
        return { valid: false, error: 'Please enter a valid phone number' }
      }
    }

    return { valid: true }
  }

  /**
   * Discover available authentication methods for an identifier
   */
  async discover(identifier: string): Promise<AuthMethodDiscoveryResult> {
    try {
      const response = await this.client.post<ApiResponse<DiscoverResponse>>(
        '/auth/discover',
        { identifier },
        {
          skipAuth: true,
          skipAuthRedirect: true
        } as any
      )

      const data = handleApiResponse(response)

      // Transform backend methods to frontend format
      // Backend uses 'method' field, frontend uses 'type' field
      const backendMethods = data.available_methods || []
      const methods = backendMethods.map((m: BackendAuthMethod) => ({
        type: m.method,
        enabled: m.enabled,
        label: m.display_name
      }))

      // Map backend tenant options to frontend format
      const tenants = data.tenants?.map(t => ({
        tenantId: t.tenant_id,
        tenantName: t.tenant_name,
        userRole: t.user_role,
        userRoleSlug: t.user_role_slug || ''
      }))

      return {
        identifierType: data.identifier_type,
        availableMethods: methods,
        suggestedMethod: data.recommended_method,
        tenantId: data.tenant_id,
        tenants,
        // Convenience flags (backend uses 'sms_otp', frontend checks both)
        hasPassword: methods.some(m => m.type === 'password' && m.enabled),
        hasPasskey: methods.some(m => m.type === 'passkey' && m.enabled),
        hasMagicLink: methods.some(m => m.type === 'magic_link' && m.enabled),
        hasOTP: methods.some(m => (m.type === 'otp' || m.type === 'sms_otp') && m.enabled)
      }
    } catch (error: any) {
      // On error, return default methods (don't reveal account existence)
      console.warn('Discovery failed, returning default methods:', error.message)

      const type = this.detectIdentifierType(identifier)

      return {
        identifierType: type,
        availableMethods: [
          { type: 'password', enabled: type === 'email' },
          { type: 'passkey', enabled: true },
          { type: 'magic_link', enabled: type === 'email' },
          { type: 'sms_otp', enabled: type === 'phone' }
        ],
        hasPassword: type === 'email',
        hasPasskey: true,
        hasMagicLink: type === 'email',
        hasOTP: type === 'phone'
      }
    }
  }

  /**
   * Format phone number to E.164 format
   */
  formatPhoneNumber(phone: string, defaultCountryCode: string = ''): string {
    // Remove all non-digit characters except leading +
    let cleaned = phone.replace(/[^\d+]/g, '')

    // If no country code, add the given one. There is no implicit default: a
    // guessed country would send the code to someone else's number (the
    // sign-in screen converts local numbers with the chosen country first).
    if (!cleaned.startsWith('+') && defaultCountryCode) {
      cleaned = defaultCountryCode + cleaned
    }

    return cleaned
  }
}

export const authDiscoveryService = new AuthDiscoveryService()
