/**
 * Team Invitations Composable
 * Provides reactive state management for team invitation operations
 */

import { ref, readonly } from 'vue'
import { teamInvitationService } from '@/services/teamInvitation.service'
import type {
  UnifiedInvitationData,
  UnifiedInvitationSummary,
  UnifiedBulkResult
} from '@/services/teamInvitation.service'
import type {
  TeamInvitation,
  CreateInvitationData,
  InvitationFilters,
  AcceptInvitationPayload,
  AcceptInvitationResponse
} from '@/types/teamInvitation'

export const useTeamInvitations = () => {
  const invitations = ref<TeamInvitation[]>([])
  const currentInvitation = ref<TeamInvitation | null>(null)
  const isLoading = ref(false)
  const isCreating = ref(false)
  const isAccepting = ref(false)
  const error = ref<string | null>(null)
  const successMessage = ref<string | null>(null)

  /**
   * Create bulk invitations for team members
   */
  const createBulkInvitations = async (
    data: CreateInvitationData[]
  ): Promise<UnifiedBulkResult | null> => {
    isCreating.value = true
    error.value = null
    successMessage.value = null

    try {
      // This composable drives the agency-staff invite flow; every row is staff.
      const payload: UnifiedInvitationData[] = data.map(d => ({
        party_type: 'staff',
        email: d.email,
        role: d.role,
        locale: d.locale
      }))

      const result = await teamInvitationService.createUnifiedBulk(payload)

      successMessage.value = `${result.successful.length} invitation(s) sent successfully`

      // Refresh the invitations list
      await loadInvitations()

      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to create invitations. Please try again.'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  /**
   * Create a single invitation
   */
  const createInvitation = async (
    data: CreateInvitationData
  ): Promise<UnifiedInvitationSummary | null> => {
    isCreating.value = true
    error.value = null
    successMessage.value = null

    try {
      const summary = await teamInvitationService.createUnifiedInvitation({
        party_type: 'staff',
        email: data.email,
        role: data.role,
        locale: data.locale
      })

      successMessage.value = `Invitation sent to ${data.email}`

      // Refresh the invitations list (the unified summary is not a full
      // TeamInvitation, so reload rather than splice it into local state)
      await loadInvitations()

      return summary
    } catch (err: any) {
      error.value = err.message || 'Failed to create invitation. Please try again.'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  /**
   * Load invitations with optional filters
   */
  const loadInvitations = async (filters?: InvitationFilters): Promise<void> => {
    isLoading.value = true
    error.value = null

    try {
      const data = await teamInvitationService.listInvitations(filters)
      invitations.value = data
    } catch (err: any) {
      error.value = err.message || 'Failed to load invitations. Please try again.'
      invitations.value = []
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Get a specific invitation by ID
   */
  const getInvitation = async (id: string): Promise<void> => {
    isLoading.value = true
    error.value = null

    try {
      const invitation = await teamInvitationService.getInvitation(id)
      currentInvitation.value = invitation
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch invitation. Please try again.'
      currentInvitation.value = null
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Accept an invitation
   */
  const acceptInvitation = async (
    payload: AcceptInvitationPayload
  ): Promise<AcceptInvitationResponse> => {
    isAccepting.value = true
    error.value = null
    successMessage.value = null

    try {
      const response = await teamInvitationService.acceptInvitation(payload)

      successMessage.value = 'Invitation accepted successfully! Redirecting...'

      return response
    } catch (err: any) {
      error.value = err.message || 'Invalid or expired invitation. Please contact your administrator.'
      throw err
    } finally {
      isAccepting.value = false
    }
  }

  /**
   * Revoke an invitation
   */
  const revokeInvitation = async (id: string): Promise<void> => {
    isLoading.value = true
    error.value = null
    successMessage.value = null

    try {
      await teamInvitationService.revokeInvitation(id)

      successMessage.value = 'Invitation revoked successfully'

      // Update local state
      const index = invitations.value.findIndex((inv) => inv.id === id)
      if (index !== -1) {
        invitations.value[index].status = 'revoked'
        invitations.value[index].revokedAt = new Date().toISOString()
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to revoke invitation. Please try again.'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Resend an invitation
   */
  const resendInvitation = async (id: string): Promise<void> => {
    isLoading.value = true
    error.value = null
    successMessage.value = null

    try {
      const invitation = await teamInvitationService.resendInvitation(id)

      successMessage.value = `Invitation resent to ${invitation.email}`

      // Update local state
      const index = invitations.value.findIndex((inv) => inv.id === id)
      if (index !== -1) {
        invitations.value[index] = invitation
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to resend invitation. Please try again.'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Delete an invitation
   */
  const deleteInvitation = async (id: string): Promise<void> => {
    isLoading.value = true
    error.value = null
    successMessage.value = null

    try {
      await teamInvitationService.deleteInvitation(id)

      successMessage.value = 'Invitation deleted successfully'

      // Remove from local state
      invitations.value = invitations.value.filter((inv) => inv.id !== id)
    } catch (err: any) {
      error.value = err.message || 'Failed to delete invitation. Please try again.'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Clear error and success messages
   */
  const clearMessages = () => {
    error.value = null
    successMessage.value = null
  }

  /**
   * Reset all state
   */
  const reset = () => {
    invitations.value = []
    currentInvitation.value = null
    isLoading.value = false
    isCreating.value = false
    isAccepting.value = false
    error.value = null
    successMessage.value = null
  }

  return {
    // State (readonly)
    invitations: readonly(invitations),
    currentInvitation: readonly(currentInvitation),
    isLoading: readonly(isLoading),
    isCreating: readonly(isCreating),
    isAccepting: readonly(isAccepting),
    error: readonly(error),
    successMessage: readonly(successMessage),

    // Methods
    createBulkInvitations,
    createInvitation,
    loadInvitations,
    getInvitation,
    acceptInvitation,
    revokeInvitation,
    resendInvitation,
    deleteInvitation,
    clearMessages,
    reset
  }
}
