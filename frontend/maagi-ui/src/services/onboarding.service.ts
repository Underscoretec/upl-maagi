/**
 * Onboarding Service
 * Handles agency onboarding flow and setup wizard
 */

import type { AxiosInstance } from 'axios'
import { createApiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type {
  SetupPreferences,
  AgencyBasics,
  OnboardingState,
  SubscriptionPlan,
  WizardSignupInitiatedResponse,
  WizardStatusResponse
} from '@/types/onboarding'

class OnboardingService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Save setup preferences (team size, migration data, etc.)
   */
  async saveSetupPreferences(preferences: SetupPreferences): Promise<{ recommendedPath: string }> {
    try {
      const response = await this.client.put<ApiResponse<{ recommendedPath: string }>>(
        '/tenants/current/setup-preferences',
        preferences
      )

      return handleApiResponse(response)
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to save setup preferences'
      throw new Error(message)
    }
  }

  /**
   * Update agency basic information
   */
  async updateAgencyBasics(basics: AgencyBasics): Promise<{ agencyName: string }> {
    try {
      const response = await this.client.put<ApiResponse<{ agencyName: string }>>(
        '/tenants/current/basics',
        basics
      )

      return handleApiResponse(response)
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to update agency basics'
      throw new Error(message)
    }
  }

  /**
   * Select subscription plan
   */
  async selectSubscriptionPlan(plan: SubscriptionPlan): Promise<{ plan: string }> {
    try {
      const response = await this.client.put<ApiResponse<{ plan: string }>>(
        '/tenants/current/subscription',
        { plan }
      )

      return handleApiResponse(response)
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to update subscription plan'
      throw new Error(message)
    }
  }

  /**
   * Get current onboarding state
   */
  async getOnboardingState(): Promise<OnboardingState> {
    try {
      const response = await this.client.get<ApiResponse<OnboardingState>>(
        '/tenants/current/onboarding-state'
      )

      return handleApiResponse(response)
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to retrieve onboarding state'
      throw new Error(message)
    }
  }

  /**
   * Complete onboarding with all wizard data (Async flow with SSE/Polling)
   * This initiates async tenant and user provisioning.
   * Returns correlation_id for tracking completion via SSE or polling.
   */
  async completeOnboarding(payload: {
    magicLinkToken: string
    email: string
    agencyBasics: AgencyBasics
    subscriptionPlan: SubscriptionPlan
    setupPreferences: SetupPreferences
  }): Promise<WizardSignupInitiatedResponse> {
    try {
      // Convert to snake_case for backend
      const backendPayload = {
        magic_link_token: payload.magicLinkToken,
        email: payload.email,
        agency_basics: {
          agency_name: payload.agencyBasics.agencyName,
          first_name: payload.agencyBasics.firstName,
          last_name: payload.agencyBasics.lastName
        },
        subscription_plan: payload.subscriptionPlan,
        setup_preferences: {
          team_size: payload.setupPreferences.teamSize,
          has_migration_data: payload.setupPreferences.hasMigrationData
        }
      }

      // Use skipAuth since this is during signup before authentication
      const response = await this.client.post<ApiResponse<{
        correlation_id: string
        tenant_id: string
        status_url: string
        stream_url: string
        message: string
      }>>(
        '/auth/magic-link/complete-signup',
        backendPayload,
        { skipAuth: true, skipAuthRedirect: true } as any
      )

      const data = handleApiResponse(response)

      // Convert snake_case response to camelCase
      return {
        correlationId: data.correlation_id,
        tenantId: data.tenant_id,
        statusUrl: data.status_url,
        streamUrl: data.stream_url,
        message: data.message
      }
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to initiate onboarding'
      throw new Error(message)
    }
  }

  /**
   * Stream wizard completion status via Server-Sent Events (SSE)
   * Dispatches 'wizard-progress' custom events with real-time updates
   * Automatically falls back to polling if SSE fails or is unsupported
   */
  async streamCompletion(
    correlationId: string,
    onProgress?: (status: WizardStatusResponse) => void,
    onComplete?: (status: WizardStatusResponse) => void,
    onError?: (error: Error) => void
  ): Promise<WizardStatusResponse> {
    return new Promise((resolve, reject) => {
      // Try SSE first, fallback to polling if it fails
      const streamUrl = `/api/v1/auth/wizard-status/${correlationId}/stream`

      let eventSource: EventSource | null = null
      let hasResolved = false
      let sseTimeout: NodeJS.Timeout | null = null

      const cleanup = () => {
        if (eventSource) {
          eventSource.close()
          eventSource = null
        }
        if (sseTimeout) {
          clearTimeout(sseTimeout)
          sseTimeout = null
        }
      }

      const fallbackToPolling = async (reason: string) => {
        console.warn(`SSE failed (${reason}), falling back to polling...`)
        cleanup()

        try {
          const result = await this.pollCompletion(correlationId, onProgress)
          if (!hasResolved) {
            hasResolved = true
            if (onComplete) onComplete(result)
            resolve(result)
          }
        } catch (error: any) {
          if (!hasResolved) {
            hasResolved = true
            if (onError) onError(error)
            reject(error)
          }
        }
      }

      // Check if EventSource is supported
      if (typeof EventSource === 'undefined') {
        fallbackToPolling('EventSource not supported')
        return
      }

      try {
        // Set a timeout for SSE connection (10 seconds)
        sseTimeout = setTimeout(() => {
          fallbackToPolling('SSE connection timeout')
        }, 10000)

        eventSource = new EventSource(streamUrl)

        eventSource.addEventListener('connected', () => {
          console.log('SSE connection established')
          if (sseTimeout) {
            clearTimeout(sseTimeout)
            sseTimeout = null
          }
        })

        eventSource.addEventListener('status', (event: MessageEvent) => {
          try {
            const rawData = JSON.parse(event.data)

            // Convert snake_case to camelCase (backend sends snake_case JSON)
            const status: WizardStatusResponse = {
              status: rawData.status,
              tenantId: rawData.tenant_id || rawData.tenantId,
              message: rawData.message,
              progress: rawData.progress,
              user: rawData.user,
              accessToken: rawData.access_token || rawData.accessToken,
              refreshToken: rawData.refresh_token || rawData.refreshToken,
              expiresIn: rawData.expires_in || rawData.expiresIn,
              tokenType: rawData.token_type || rawData.tokenType
            }

            // Dispatch custom event for UI updates
            this.dispatchProgressEvent(status)

            // Call progress callback
            if (onProgress) onProgress(status)

            // If completed or failed, resolve the promise
            if (status.status === 'completed') {
              cleanup()
              if (!hasResolved) {
                hasResolved = true

                // Store authentication tokens
                if (status.accessToken) {
                  localStorage.setItem('maagi_access_token', status.accessToken)
                  localStorage.setItem('token', status.accessToken)
                }
                if (status.refreshToken) {
                  localStorage.setItem('maagi_refresh_token', status.refreshToken)
                  localStorage.setItem('refreshToken', status.refreshToken)
                }
                if (status.user) {
                  localStorage.setItem('maagi_user_data', JSON.stringify(status.user))
                }

                if (onComplete) onComplete(status)
                resolve(status)
              }
            } else if (status.status === 'failed') {
              cleanup()
              if (!hasResolved) {
                hasResolved = true
                const error = new Error(status.message || 'Wizard signup failed')
                if (onError) onError(error)
                reject(error)
              }
            }
          } catch (err) {
            console.error('Failed to parse SSE status event:', err)
          }
        })

        eventSource.addEventListener('timeout', () => {
          fallbackToPolling('SSE stream timeout')
        })

        eventSource.addEventListener('error', (event: Event) => {
          console.error('SSE error:', event)
          fallbackToPolling('SSE error event')
        })

        eventSource.onerror = () => {
          fallbackToPolling('SSE connection error')
        }

      } catch (error: any) {
        fallbackToPolling(`SSE setup error: ${error.message}`)
      }
    })
  }

  /**
   * Poll wizard status endpoint as fallback mechanism
   * Polls every 1 second until completion or timeout (90 seconds)
   */
  async pollCompletion(
    correlationId: string,
    onProgress?: (status: WizardStatusResponse) => void
  ): Promise<WizardStatusResponse> {
    const maxAttempts = 90 // 90 seconds with 1-second intervals (increased for role provisioning)
    let attempts = 0

    return new Promise((resolve, reject) => {
      const poll = async () => {
        attempts++

        try {
          const status = await this.getWizardStatus(correlationId)

          // Dispatch custom event for UI updates
          this.dispatchProgressEvent(status)

          // Call progress callback
          if (onProgress) onProgress(status)

          if (status.status === 'completed') {
            // Store authentication tokens
            if (status.accessToken) {
              localStorage.setItem('maagi_access_token', status.accessToken)
              localStorage.setItem('token', status.accessToken)
            }
            if (status.refreshToken) {
              localStorage.setItem('maagi_refresh_token', status.refreshToken)
              localStorage.setItem('refreshToken', status.refreshToken)
            }
            if (status.user) {
              localStorage.setItem('maagi_user_data', JSON.stringify(status.user))
            }

            resolve(status)
            return
          }

          if (status.status === 'failed') {
            reject(new Error(status.message || 'Wizard signup failed'))
            return
          }

          // Still provisioning - continue polling
          if (attempts >= maxAttempts) {
            reject(new Error('Wizard signup timeout - provisioning took too long'))
            return
          }

          // Schedule next poll in 1 second
          setTimeout(poll, 1000)

        } catch (error: any) {
          if (attempts >= maxAttempts) {
            reject(error)
          } else {
            // Retry on error
            setTimeout(poll, 1000)
          }
        }
      }

      // Start polling
      poll()
    })
  }

  /**
   * Get current wizard status by correlation ID
   */
  async getWizardStatus(correlationId: string): Promise<WizardStatusResponse> {
    try {
      const response = await this.client.get<ApiResponse<WizardStatusResponse>>(
        `/auth/wizard-status/${correlationId}`,
        { skipAuth: true, skipAuthRedirect: true } as any
      )

      const data = handleApiResponse(response)

      // Convert snake_case to camelCase if needed
      return {
        status: data.status,
        tenantId: data.tenant_id || data.tenantId,
        message: data.message,
        progress: data.progress,
        user: data.user,
        accessToken: data.access_token || data.accessToken,
        refreshToken: data.refresh_token || data.refreshToken,
        expiresIn: data.expires_in || data.expiresIn,
        tokenType: data.token_type || data.tokenType
      }
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to get wizard status'
      throw new Error(message)
    }
  }

  /**
   * Dispatch custom 'wizard-progress' event for UI components to listen
   */
  private dispatchProgressEvent(status: WizardStatusResponse): void {
    const event = new CustomEvent('wizard-progress', {
      detail: {
        status: status.status,
        progress: status.progress,
        message: status.message,
        data: status
      }
    })
    window.dispatchEvent(event)
  }
}

export const onboardingService = new OnboardingService()
