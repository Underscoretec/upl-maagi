/**
 * Team Invitation Service
 * Handles team member invitation operations for agency onboarding
 */

import type { AxiosInstance } from 'axios'
import { createApiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type {
  TeamInvitation,
  CreateInvitationData,
  BulkInvitationRequest,
  BulkInvitationResponse,
  InvitationFilters,
  AcceptInvitationPayload,
  AcceptInvitationResponse,
  InvitationDetails,
  InvitationContext
} from '@/types/teamInvitation'

// Storage keys for invitation context
const INVITATION_CONTEXT_KEY = 'maagi_invitation_context'

// Unified invitation surface (POST /api/v1/invitations[/bulk]) — party-type-aware,
// supersedes the staff-only /users/invitations* create/bulk. See
// docs/proposals/architecture/unified-invitation-service.md.
export type InvitationPartyType = 'staff' | 'owner' | 'renter' | 'vendor'

export interface UnifiedInvitationData {
  party_type?: InvitationPartyType // defaults to 'staff'
  email?: string // staff/owner
  role?: string // staff/owner
  party_id?: string // owner_id / renter_id / vendor_id (owner/renter/vendor)
  locale?: string
  metadata?: Record<string, unknown>
}

export interface UnifiedInvitationSummary {
  party_type: string
  target: string
  status: string
}

export interface UnifiedInvitationError {
  party_type: string
  target: string
  error: string
}

export interface UnifiedBulkResult {
  successful: UnifiedInvitationSummary[]
  failed: UnifiedInvitationError[]
}

// One row of the unified invitation list (GET /api/v1/invitations). Spans the
// team-invitation store (staff/owner/vendor) and renter-entity invitations.
export interface UnifiedInvitationListItem {
  id: string
  party_type: string
  target: string
  email: string
  role: string
  status: string
  sent_at?: string
  expires_at?: string
  invited_by?: string
  // Populated for accepted rows (the invitee has a linked user account), so the
  // UI can offer account actions (reset password / deactivate) on members.
  user_id?: string
  user_active?: boolean
}

class TeamInvitationService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Create bulk invitations for team members
   */
  async createBulkInvitations(
    invitations: CreateInvitationData[]
  ): Promise<BulkInvitationResponse> {
    try {
      const payload: BulkInvitationRequest = { invitations }

      const response = await this.client.post<ApiResponse<BulkInvitationResponse>>(
        '/users/invitations/bulk',
        payload
      )

      return handleApiResponse(response)
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to create invitations'
      throw new Error(message)
    }
  }

  /**
   * Create a single invitation
   */
  async createInvitation(data: CreateInvitationData): Promise<TeamInvitation> {
    try {
      const response = await this.client.post<ApiResponse<TeamInvitation>>(
        '/users/invitations',
        data
      )

      return handleApiResponse(response)
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to create invitation'
      throw new Error(message)
    }
  }

  /**
   * Create an invitation via the unified, party-type-aware surface
   * (POST /api/v1/invitations). Routes by party_type: staff/owner/vendor go
   * through the team engine (user created on accept), renter links an existing
   * user. Staff/owner pass email+role; owner/renter/vendor pass party_id.
   */
  async createUnifiedInvitation(data: UnifiedInvitationData): Promise<UnifiedInvitationSummary> {
    try {
      const response = await this.client.post<ApiResponse<UnifiedInvitationSummary>>(
        '/invitations',
        data
      )
      return handleApiResponse(response)
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to create invitation'
      throw new Error(message)
    }
  }

  /**
   * Create invitations in bulk via the unified surface
   * (POST /api/v1/invitations/bulk). Partial success — returns per-row
   * successful/failed, mixed party types allowed. Supersedes
   * createBulkInvitations (/users/invitations/bulk, deprecated 2026-12-31).
   */
  async createUnifiedBulk(invitations: UnifiedInvitationData[]): Promise<UnifiedBulkResult> {
    try {
      const response = await this.client.post<ApiResponse<UnifiedBulkResult>>(
        '/invitations/bulk',
        { invitations }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to create invitations'
      throw new Error(message)
    }
  }

  /**
   * List current invitations via the unified surface
   * (GET /api/v1/invitations), optionally filtered by party_type and status.
   * Aggregates team-store invitations (staff/owner/vendor) and renter-entity
   * invitations into one normalized shape.
   */
  async listUnifiedInvitations(
    partyType?: InvitationPartyType,
    status?: string
  ): Promise<UnifiedInvitationListItem[]> {
    try {
      const params: Record<string, string> = {}
      if (partyType) params.party_type = partyType
      if (status) params.status = status
      const response = await this.client.get<
        ApiResponse<{ invitations: UnifiedInvitationListItem[]; count: number }>
      >('/invitations', { params })
      const data = handleApiResponse(response)
      return data.invitations || []
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to fetch invitations'
      throw new Error(message)
    }
  }

  /**
   * Revoke or resend an invitation via the unified PATCH-with-action surface
   * (PATCH /api/v1/invitations/:id). Routes by party_type to the team engine
   * (staff/owner/vendor — id is the invitation id) or the renter flow (renter —
   * id is the renter_id).
   */
  async invitationAction(
    id: string,
    action: 'revoke' | 'resend',
    partyType: InvitationPartyType
  ): Promise<void> {
    try {
      await this.client.patch<ApiResponse<void>>(`/invitations/${id}`, {
        action,
        party_type: partyType
      })
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || `Failed to ${action} invitation`
      throw new Error(message)
    }
  }

  /**
   * List all invitations with optional filters
   */
  async listInvitations(filters?: InvitationFilters): Promise<TeamInvitation[]> {
    try {
      const response = await this.client.get<ApiResponse<{ invitations: TeamInvitation[]; count: number }>>(
        '/users/invitations',
        {
          params: filters
        }
      )

      const data = handleApiResponse(response)
      // Backend returns { invitations: [...], count: N }
      return Array.isArray(data) ? data : (data.invitations || [])
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to fetch invitations'
      throw new Error(message)
    }
  }

  /**
   * Get a specific invitation by ID
   */
  async getInvitation(id: string): Promise<TeamInvitation> {
    try {
      const response = await this.client.get<ApiResponse<TeamInvitation>>(
        `/users/invitations/${id}`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to fetch invitation'
      throw new Error(message)
    }
  }

  /**
   * Validate and get invitation details by token
   * NOTE: Uses /invitations/validate (not /users/invitations/validate) to avoid
   * route conflicts with authenticated /users/invitations/:id routes
   */
  async getInvitationByToken(token: string): Promise<InvitationDetails> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        '/invitations/validate',
        {
          params: { token }
        }
      )

      const data = handleApiResponse(response)

      // Transform snake_case from backend to camelCase for frontend
      return {
        id: data.id,
        email: data.email,
        role: data.role,
        roleName: data.role_name || data.roleName || '',
        organizationName: data.organization_name || data.organizationName || '',
        inviterName: data.inviter_name || data.inviterName || '',
        expiresAt: data.expires_at || data.expiresAt || '',
        status: data.status,
        firstName: data.first_name || data.firstName,
        lastName: data.last_name || data.lastName,
        existingUser: data.existing_user ?? data.existingUser ?? false,
        requiresAuth: data.requires_auth ?? data.requiresAuth ?? false
      }
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Invalid or expired invitation'
      throw new Error(message)
    }
  }

  /**
   * Accept an invitation using the token
   * NOTE: Uses /invitations/accept (not /team/invitations/accept) to avoid
   * route conflicts with authenticated /users/invitations routes
   */
  async acceptInvitation(payload: AcceptInvitationPayload): Promise<AcceptInvitationResponse> {
    try {
      // Transform payload to snake_case for backend API
      const apiPayload = {
        token: payload.token,
        first_name: payload.firstName,
        last_name: payload.lastName,
        password: payload.password,
        magic_link_token: payload.magicLinkToken
      }

      const response = await this.client.post<ApiResponse<AcceptInvitationResponse>>(
        '/invitations/accept',
        apiPayload
      )

      const data = handleApiResponse(response)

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
      const message =
        error.response?.data?.message || error.message || 'Invalid or expired invitation'
      throw new Error(message)
    }
  }

  /**
   * Revoke an invitation
   */
  async revokeInvitation(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(
        `/users/invitations/${id}`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to revoke invitation'
      throw new Error(message)
    }
  }

  /**
   * Resend an invitation
   */
  async resendInvitation(id: string): Promise<TeamInvitation> {
    try {
      const response = await this.client.post<ApiResponse<TeamInvitation>>(
        `/users/invitations/${id}/resend`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to resend invitation'
      throw new Error(message)
    }
  }

  /**
   * Delete an invitation
   */
  async deleteInvitation(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(
        `/users/invitations/${id}`
      )

      return handleApiResponse(response)
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to delete invitation'
      throw new Error(message)
    }
  }

  /**
   * Accept an invitation using magic link token (passwordless)
   */
  async acceptWithMagicLink(
    invitationToken: string,
    magicLinkToken: string,
    firstName: string,
    lastName: string
  ): Promise<AcceptInvitationResponse> {
    try {
      // Transform payload to snake_case for backend API
      const apiPayload = {
        token: invitationToken,
        magic_link_token: magicLinkToken,
        first_name: firstName,
        last_name: lastName
      }

      const response = await this.client.post<ApiResponse<AcceptInvitationResponse>>(
        '/invitations/accept',
        apiPayload
      )

      const data = handleApiResponse(response)

      // Store authentication tokens
      if (data.accessToken) {
        localStorage.setItem('maagi_access_token', data.accessToken)
        localStorage.setItem('token', data.accessToken)
      }

      if (data.refreshToken) {
        localStorage.setItem('maagi_refresh_token', data.refreshToken)
        localStorage.setItem('refreshToken', data.refreshToken)
      }

      if (data.user) {
        localStorage.setItem('maagi_user_data', JSON.stringify(data.user))
      }

      // Clear invitation context after successful acceptance
      this.clearInvitationContext()

      return data
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to accept invitation with magic link'
      throw new Error(message)
    }
  }

  /**
   * Store invitation context in session storage before requesting magic link
   */
  storeInvitationContext(context: InvitationContext): void {
    sessionStorage.setItem(INVITATION_CONTEXT_KEY, JSON.stringify(context))
  }

  /**
   * Retrieve invitation context from session storage
   */
  getInvitationContext(): InvitationContext | null {
    const stored = sessionStorage.getItem(INVITATION_CONTEXT_KEY)
    if (!stored) return null

    try {
      return JSON.parse(stored) as InvitationContext
    } catch {
      return null
    }
  }

  /**
   * Clear invitation context from session storage
   */
  clearInvitationContext(): void {
    sessionStorage.removeItem(INVITATION_CONTEXT_KEY)
  }

  /**
   * Check if there is a pending invitation context
   */
  hasInvitationContext(): boolean {
    return sessionStorage.getItem(INVITATION_CONTEXT_KEY) !== null
  }
}

export const teamInvitationService = new TeamInvitationService()
