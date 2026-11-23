/**
 * Invitation Acceptance Composable
 * Manages invitation validation and acceptance flow (password, magic link, and passkey)
 */

import { ref } from 'vue'
import { teamInvitationService } from '@/services/teamInvitation.service'
import { magicLinkService } from '@/services/magicLink.service'
import { passkeyService } from '@/services/passkey.service'
import type { InvitationDetails, AcceptInvitationResponse, InvitationContext } from '@/types/teamInvitation'

export interface UserDetailsForm {
  firstName: string
  lastName: string
}

export const useInvitationAcceptance = () => {
  const isValidating = ref(true)
  const isAccepting = ref(false)
  const isRequestingMagicLink = ref(false)
  const isRegisteringPasskey = ref(false)
  const error = ref<string | null>(null)
  const acceptError = ref<string | null>(null)
  const magicLinkError = ref<string | null>(null)
  const passkeyError = ref<string | null>(null)
  const magicLinkSent = ref(false)
  const passkeySupported = ref(false)
  const platformAuthenticatorAvailable = ref(false)
  const invitation = ref<InvitationDetails | null>(null)
  const userDetails = ref<UserDetailsForm>({
    firstName: '',
    lastName: ''
  })

  /**
   * Validate the invitation token and fetch details
   */
  const validateToken = async (token: string): Promise<boolean> => {
    isValidating.value = true
    error.value = null
    invitation.value = null

    try {
      const invitationData = await teamInvitationService.getInvitationByToken(token)

      // Check if invitation is valid
      if (invitationData.status !== 'pending') {
        error.value = 'This invitation has already been used or is no longer valid'
        return false
      }

      invitation.value = invitationData

      // Pre-fill user details if available
      if (invitationData.firstName) {
        userDetails.value.firstName = invitationData.firstName
      }
      if (invitationData.lastName) {
        userDetails.value.lastName = invitationData.lastName
      }

      return true
    } catch (err: any) {
      error.value = err.message || 'Invalid or expired invitation token'
      invitation.value = null
      return false
    } finally {
      isValidating.value = false
    }
  }

  /**
   * Accept invitation with password
   */
  const acceptWithPassword = async (
    token: string,
    firstName: string,
    lastName: string,
    password: string
  ): Promise<AcceptInvitationResponse | null> => {
    isAccepting.value = true
    acceptError.value = null

    try {
      const response = await teamInvitationService.acceptInvitation({
        token,
        firstName,
        lastName,
        password
      })

      return response
    } catch (err: any) {
      acceptError.value = err.message || 'Failed to accept invitation'
      return null
    } finally {
      isAccepting.value = false
    }
  }

  /**
   * Link an existing account to the invited organization.
   * Sends the invitation token without a password — the backend detects the
   * existing user and creates a new tenant membership using their identity.
   */
  const linkAccount = async (token: string): Promise<AcceptInvitationResponse | null> => {
    isAccepting.value = true
    acceptError.value = null

    try {
      const response = await teamInvitationService.acceptInvitation({ token })
      return response
    } catch (err: any) {
      acceptError.value = err.message || 'Failed to link account'
      return null
    } finally {
      isAccepting.value = false
    }
  }

  /**
   * Update user details
   */
  const updateUserDetails = (details: Partial<UserDetailsForm>) => {
    userDetails.value = { ...userDetails.value, ...details }
  }

  /**
   * Set error message
   */
  const setError = (message: string | null) => {
    error.value = message
  }

  /**
   * Clear error message
   */
  const clearError = () => {
    error.value = null
  }

  /**
   * Clear accept error message
   */
  const clearAcceptError = () => {
    acceptError.value = null
  }

  /**
   * Clear magic link error message
   */
  const clearMagicLinkError = () => {
    magicLinkError.value = null
  }

  /**
   * Request a magic link for invitation acceptance
   * Stores invitation context and sends magic link to user's email
   */
  const requestMagicLink = async (
    invitationToken: string,
    email: string,
    firstName: string,
    lastName: string
  ): Promise<boolean> => {
    isRequestingMagicLink.value = true
    magicLinkError.value = null
    magicLinkSent.value = false

    try {
      // Store invitation context for after magic link verification
      const context: InvitationContext = {
        token: invitationToken,
        firstName,
        lastName,
        email
      }
      teamInvitationService.storeInvitationContext(context)

      // Request magic link to be sent to the email
      await magicLinkService.requestMagicLink(email)

      magicLinkSent.value = true
      return true
    } catch (err: any) {
      magicLinkError.value = err.message || 'Failed to send magic link'
      // Clear context on failure
      teamInvitationService.clearInvitationContext()
      return false
    } finally {
      isRequestingMagicLink.value = false
    }
  }

  /**
   * Accept invitation with magic link token (passwordless)
   */
  const acceptWithMagicLink = async (
    invitationToken: string,
    magicLinkToken: string,
    firstName: string,
    lastName: string
  ): Promise<AcceptInvitationResponse | null> => {
    isAccepting.value = true
    acceptError.value = null

    try {
      const response = await teamInvitationService.acceptWithMagicLink(
        invitationToken,
        magicLinkToken,
        firstName,
        lastName
      )

      return response
    } catch (err: any) {
      acceptError.value = err.message || 'Failed to accept invitation with magic link'
      return null
    } finally {
      isAccepting.value = false
    }
  }

  /**
   * Get stored invitation context (for magic link verification page)
   */
  const getStoredInvitationContext = (): InvitationContext | null => {
    return teamInvitationService.getInvitationContext()
  }

  /**
   * Check if there is a pending invitation context
   */
  const hasStoredInvitationContext = (): boolean => {
    return teamInvitationService.hasInvitationContext()
  }

  /**
   * Clear stored invitation context
   */
  const clearStoredInvitationContext = () => {
    teamInvitationService.clearInvitationContext()
  }

  /**
   * Check if passkey is supported in this browser
   */
  const checkPasskeySupport = async (): Promise<void> => {
    passkeySupported.value = passkeyService.isSupported()
    if (passkeySupported.value) {
      platformAuthenticatorAvailable.value = await passkeyService.isPlatformAuthenticatorAvailable()
    }
  }

  /**
   * Clear passkey error message
   */
  const clearPasskeyError = () => {
    passkeyError.value = null
  }

  /**
   * Accept invitation with passkey (passwordless WebAuthn)
   * This performs the full registration flow: begin, create credential, finish
   */
  const acceptWithPasskey = async (
    invitationToken: string,
    firstName: string,
    lastName: string,
    email: string,
    credentialName?: string
  ): Promise<AcceptInvitationResponse | null> => {
    isRegisteringPasskey.value = true
    passkeyError.value = null

    try {
      // Step 1: Begin passkey registration with invitation token
      const { options, sessionId } = await passkeyService.beginRegistration({
        email,
        invitationToken,
        firstName,
        lastName
      })

      // Step 2: Create credential using browser WebAuthn API
      const credential = await passkeyService.createCredential(options)

      // Step 3: The backend returns user and tenant info after finish
      // We need to call finishRegistration through the backend which also
      // creates the user and accepts the invitation
      const result = await passkeyService.finishRegistration(
        sessionId,
        credential,
        credentialName || `${firstName}'s Device`,
        '', // userId - will be created by backend
        ''  // tenantId - will be determined by backend
      )

      // After successful passkey registration, we need to log in to get tokens
      // The backend flow should return authentication tokens
      const loginResult = await passkeyService.loginWithPasskey({ email })

      // Transform to AcceptInvitationResponse format
      const response: AcceptInvitationResponse = {
        user: loginResult.user,
        accessToken: loginResult.accessToken,
        refreshToken: loginResult.refreshToken,
        expiresIn: loginResult.expiresIn
      }

      return response
    } catch (err: any) {
      passkeyError.value = err.message || 'Failed to register with passkey'
      return null
    } finally {
      isRegisteringPasskey.value = false
    }
  }

  /**
   * Reset all state
   */
  const reset = () => {
    isValidating.value = true
    isAccepting.value = false
    isRequestingMagicLink.value = false
    isRegisteringPasskey.value = false
    error.value = null
    acceptError.value = null
    magicLinkError.value = null
    passkeyError.value = null
    magicLinkSent.value = false
    invitation.value = null
    userDetails.value = { firstName: '', lastName: '' }
  }

  return {
    // State (writable refs for compatibility with existing views)
    isValidating,
    isAccepting,
    isRequestingMagicLink,
    isRegisteringPasskey,
    error,
    acceptError,
    magicLinkError,
    passkeyError,
    magicLinkSent,
    passkeySupported,
    platformAuthenticatorAvailable,
    invitation,
    userDetails,

    // Methods
    validateToken,
    acceptWithPassword,
    acceptWithMagicLink,
    acceptWithPasskey,
    linkAccount,
    requestMagicLink,
    checkPasskeySupport,
    getStoredInvitationContext,
    hasStoredInvitationContext,
    clearStoredInvitationContext,
    updateUserDetails,
    setError,
    clearError,
    clearAcceptError,
    clearMagicLinkError,
    clearPasskeyError,
    reset
  }
}
