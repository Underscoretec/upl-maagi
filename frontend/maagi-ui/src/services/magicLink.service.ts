/**
 * Magic Link Authentication Service
 * Handles passwordless authentication via magic links
 */

import type { AxiosInstance } from 'axios'
import { createApiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type {
  MagicLinkRequestPayload,
  MagicLinkVerifyPayload,
  MagicLinkRequestResponse,
  MagicLinkVerifyResponse
} from '@/types/onboarding'

class MagicLinkService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Request a magic link to be sent to the provided email
   */
  async requestMagicLink(
    email: string,
    tenantId?: string
  ): Promise<MagicLinkRequestResponse> {
    try {
      // Only include tenant_id if provided (for existing tenants)
      // Backend expects snake_case JSON field: tenant_id
      const payload: Record<string, string> = { email }
      if (tenantId) {
        payload.tenant_id = tenantId
      }

      const response = await this.client.post<ApiResponse<MagicLinkRequestResponse>>(
        '/auth/magic-link/request',
        payload
      )

      return handleApiResponse(response)
    } catch (error: any) {
      // If the user belongs to multiple tenants, auto-pick the last used
      // tenant (or the first one) and retry. The user can switch tenants
      // later from the dashboard.
      // The error may be a MAAGIApiError (transformed) or a raw Axios error.
      const status = error.status || error.response?.status
      if (status === 409 && !tenantId) {
        const tenants = error.details?.details?.tenants  // MAAGIApiError: details = whole response body
          || error.details?.tenants                       // MAAGIApiError: details = details object
          || error.response?.data?.details?.tenants       // raw Axios error
          || []
        if (tenants.length > 0) {
          const lastTenantId = localStorage.getItem('maagi_last_tenant_id')
          const picked = tenants.find((t: any) => t.tenant_id === lastTenantId) || tenants[0]
          if (import.meta.env.DEV) {
            console.log('🔀 Multiple tenants found, auto-selecting:', picked.tenant_name || picked.tenant_id,
              lastTenantId ? '(last used)' : '(first available)')
          }
          return this.requestMagicLink(email, picked.tenant_id)
        }
      }
      const message = error.response?.data?.message || error.message || 'Failed to send magic link'
      throw new Error(message)
    }
  }

  /**
   * Verify a magic link token and authenticate the user
   */
  async verifyMagicLink(token: string): Promise<MagicLinkVerifyResponse> {
    try {
      const payload: MagicLinkVerifyPayload = { token }

      // Skip auth redirect for magic link verification to handle signup flow properly
      const response = await this.client.post<ApiResponse<any>>(
        '/auth/magic-link/verify',
        payload,
        { skipAuth: true, skipAuthRedirect: true } as any
      )

      const rawData = handleApiResponse(response)

      // Transform backend snake_case response to frontend camelCase format
      const data: MagicLinkVerifyResponse = {
        accessToken: rawData.access_token || rawData.accessToken,
        refreshToken: rawData.refresh_token || rawData.refreshToken,
        user: rawData.user,
        expiresIn: rawData.expires_in || rawData.expiresIn,
        tenantName: rawData.user?.tenant_name || ''
      }

      console.log('🔍 Magic link service - transformed response:', {
        hasAccessToken: !!data.accessToken,
        hasRefreshToken: !!data.refreshToken,
        hasUser: !!data.user,
        rawDataKeys: Object.keys(rawData),
        transformedDataKeys: Object.keys(data)
      })

      // Store authentication tokens
      if (data.accessToken) {
        localStorage.setItem('maagi_access_token', data.accessToken)
        localStorage.setItem('token', data.accessToken) // Legacy compatibility
      }

      if (data.refreshToken) {
        localStorage.setItem('maagi_refresh_token', data.refreshToken)
        localStorage.setItem('refreshToken', data.refreshToken) // Legacy compatibility
      }

      if (data.user) {
        localStorage.setItem('maagi_user_data', JSON.stringify(data.user))
      }

      return data
    } catch (error: any) {
      // Extract error information following MAAGI API response pattern
      // Backend response structure: { error, code, message, details }
      const responseData = error.response?.data || {}

      // Extract error code (important for signup_incomplete detection)
      const errorCode = responseData.code || error.code || 'unknown'
      const errorMessage = responseData.message || error.message || 'Invalid or expired magic link'
      const details = responseData.details || ''

      // Create enhanced error with preserved code
      const enhancedError: any = new Error(errorMessage)
      enhancedError.code = errorCode
      enhancedError.details = details
      enhancedError.originalData = responseData

      console.log('Magic link verification error:', {
        code: errorCode,
        message: errorMessage,
        details,
        responseData
      })

      throw enhancedError
    }
  }
}

export const magicLinkService = new MagicLinkService()
