/**
 * Magic Link Composable
 * Provides reactive state management for magic link authentication
 */

import { ref, readonly } from 'vue'
import { magicLinkService } from '@/services/magicLink.service'
import type { MagicLinkVerifyResponse } from '@/types/onboarding'

export const useMagicLink = () => {
  const isRequesting = ref(false)
  const isVerifying = ref(false)
  const error = ref<string | null>(null)
  const successMessage = ref<string | null>(null)

  /**
   * Request a magic link to be sent to the provided email
   */
  const requestMagicLink = async (email: string, tenantId?: string): Promise<void> => {
    isRequesting.value = true
    error.value = null
    successMessage.value = null

    try {
      await magicLinkService.requestMagicLink(email, tenantId)

      successMessage.value = `Magic link sent to ${email}. Please check your inbox.`
    } catch (err: any) {
      error.value = err.message || 'Failed to send magic link. Please try again.'
      throw err
    } finally {
      isRequesting.value = false
    }
  }

  /**
   * Verify a magic link token and authenticate the user
   */
  const verifyMagicLink = async (token: string): Promise<MagicLinkVerifyResponse> => {
    isVerifying.value = true
    error.value = null
    successMessage.value = null

    try {
      const response = await magicLinkService.verifyMagicLink(token)

      successMessage.value = 'Authentication successful! Redirecting...'

      return response
    } catch (err: any) {
      error.value = err.message || 'Invalid or expired magic link. Please request a new one.'
      throw err
    } finally {
      isVerifying.value = false
    }
  }

  /**
   * Clear error and success messages
   */
  const clearMessages = () => {
    error.value = null
    successMessage.value = null
  }

  return {
    // State (readonly)
    isRequesting: readonly(isRequesting),
    isVerifying: readonly(isVerifying),
    error: readonly(error),
    successMessage: readonly(successMessage),

    // Methods
    requestMagicLink,
    verifyMagicLink,
    clearMessages
  }
}
