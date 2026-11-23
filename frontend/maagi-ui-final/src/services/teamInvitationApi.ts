import { apiClient } from './apiClient'
import i18next from 'i18next'

export interface TeamInvitation {
  id: string
  email: string
  role: string
  status: 'pending' | 'accepted' | 'revoked' | 'expired'
  invited_by: string
  expires_at: string
  created_at: string
  accepted_at?: string
  revoked_at?: string
  revoked_by?: string
}

export interface ValidateInvitationResponse {
  id: string
  email: string
  role: string
  role_name: string
  organization_name: string
  inviter_name: string
  expires_at: string
  status: string
  first_name?: string
  last_name?: string
  entity_type?: string
}

export interface AcceptInvitationPayload {
  token: string
  first_name: string
  last_name: string
  password: string
}

export interface AcceptInvitationResponse {
  user: any
  access_token: string
  refresh_token: string
}

export interface CreateInvitationRequest {
  email: string
  role: string
  locale?: string
  metadata?: Record<string, unknown>
}

export interface BulkInvitationResponse {
  successful: TeamInvitation[]
  failed: Array<{ email: string; role: string; error: string }>
  email_send_failures?: Array<{ email: string; invitation_id: string; error: string }>
  summary: {
    total: number
    successful: number
    failed: number
    email_send_failures: number
  }
}

export interface ListInvitationsResponse {
  invitations: TeamInvitation[]
  count: number
}

const teamInvitationApi = {
  async createBulkInvitations(
    invitations: CreateInvitationRequest[],
  ): Promise<BulkInvitationResponse> {
    try {
      // Auto-inject current locale for invitation emails when not explicitly set
      const currentLocale = (i18next.language || 'en').split('-')[0]
      const withLocale = invitations.map((inv) => ({
        ...inv,
        locale: inv.locale || currentLocale,
      }))
      const response = await apiClient.post('/users/invitations/bulk', {
        invitations: withLocale,
      })
      return response.data.data || response.data
    } catch (error: any) {
      console.error('Failed to create bulk invitations:', error)
      // Handle 404 specifically for missing endpoint
      if (error.response?.status === 404) {
        throw new Error('Team invitation endpoints are not yet available. Please contact support.')
      }
      throw new Error(
        error.response?.data?.message || error.message || 'Failed to create invitations',
      )
    }
  },

  async listInvitations(params?: {
    status?: string
    email?: string
    role?: string
    limit?: number
    offset?: number
  }): Promise<ListInvitationsResponse> {
    try {
      const response = await apiClient.get('/users/invitations', { params })
      // Handle different response formats
      if (response.data.data) {
        return {
          invitations: response.data.data.invitations || response.data.data || [],
          count: response.data.data.count || response.data.data.length || 0,
        }
      }
      return {
        invitations: response.data.invitations || [],
        count: response.data.count || 0,
      }
    } catch (error: any) {
      console.error('Failed to list invitations:', error)
      // Handle 404 specifically for missing endpoint
      if (error.response?.status === 404) {
        // Return empty list if endpoint doesn't exist yet
        return { invitations: [], count: 0 }
      }
      throw new Error(
        error.response?.data?.message || error.message || 'Failed to list invitations',
      )
    }
  },

  async validateInvitation(token: string): Promise<ValidateInvitationResponse> {
    try {
      // Public route: GET /api/v1/invitations/validate?token=... (not /users/invitations/validate)
      const response = await apiClient.get('/invitations/validate', {
        params: { token },
      })

      return (response.data.data || response.data) as ValidateInvitationResponse
    } catch (error: any) {
      console.error('Failed to validate invitation:', error)
      if (error.response?.status === 404) {
        throw new Error('Invitation validation endpoint is not yet available. Please contact support.')
      }
      throw new Error(
        error.response?.data?.message || error.message || 'Failed to validate invitation',
      )
    }
  },

  async resendInvitation(invitationId: string): Promise<void> {
    try {
      await apiClient.post(`/users/invitations/${invitationId}/resend`)
    } catch (error: any) {
      console.error('Failed to resend invitation:', error)
      if (error.response?.status === 404) {
        throw new Error('Resend invitation endpoint is not yet available. Please contact support.')
      }
      throw new Error(
        error.response?.data?.message || error.message || 'Failed to resend invitation',
      )
    }
  },

  async revokeInvitation(invitationId: string): Promise<void> {
    try {
      await apiClient.delete(`/users/invitations/${invitationId}`)
    } catch (error: any) {
      console.error('Failed to revoke invitation:', error)
      if (error.response?.status === 404) {
        throw new Error('Revoke invitation endpoint is not yet available. Please contact support.')
      }
      throw new Error(
        error.response?.data?.message || error.message || 'Failed to revoke invitation',
      )
    }
  },

  async acceptInvitation(payload: AcceptInvitationPayload): Promise<AcceptInvitationResponse> {
    try {
      const response = await apiClient.post('/invitations/accept', payload)
      return (response.data.data || response.data) as AcceptInvitationResponse
    } catch (error: any) {
      console.error('Failed to accept invitation:', error)
      if (error.response?.status === 404) {
        throw new Error('Accept invitation endpoint is not yet available. Please contact support.')
      }
      throw new Error(
        error.response?.data?.message || error.message || 'Failed to accept invitation',
      )
    }
  },
}

export default teamInvitationApi
