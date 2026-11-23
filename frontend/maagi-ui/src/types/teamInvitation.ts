/**
 * Team Invitation Types for Agency Onboarding Flow
 * Phase 2 - Team Invitations & Collaboration
 */

export interface TeamInvitation {
  id: string
  tenantId: string
  email: string
  role: string
  invitedBy: string
  token: string
  status: 'pending' | 'accepted' | 'revoked' | 'expired'
  expiresAt: string
  acceptedAt?: string
  revokedAt?: string
  createdAt: string
}

export interface CreateInvitationData {
  email: string
  role: string
  locale?: string
}

export interface BulkInvitationRequest {
  invitations: CreateInvitationData[]
}

export interface BulkInvitationResponse {
  invitations: TeamInvitation[]
  successCount: number
  failureCount: number
  errors?: Array<{
    email: string
    error: string
  }>
}

export interface InvitationFilters {
  status?: string
  role?: string
  search?: string
}

export interface AcceptInvitationPayload {
  token: string
  firstName?: string
  lastName?: string
  password?: string
  magicLinkToken?: string
}

export interface InvitationContext {
  token: string
  firstName: string
  lastName: string
  email: string
}

export interface AcceptInvitationResponse {
  user: any
  accessToken: string
  refreshToken?: string
  expiresIn?: number
}

export interface InvitationDetails {
  id: string
  email: string
  role: string
  roleName: string
  organizationName: string
  inviterName: string
  expiresAt: string
  status: 'pending' | 'accepted' | 'expired' | 'revoked'
  // Pre-populated name fields from linked entity (e.g., owner)
  firstName?: string
  lastName?: string
  // Entity type for context (e.g., "individual", "company", "joint_tenancy")
  entityType?: string
  // Phase 3c: existing user detection
  existingUser?: boolean
  requiresAuth?: boolean
}

export type InvitationStatus = TeamInvitation['status']

// NOTE: the former hardcoded INVITATION_ROLES list was removed — the invite/assign
// role pickers now source agency roles dynamically from GET /roles?category=agency
// (permission-filtered server-side; the invite API accepts any existing tenant
// role), so newly provisioned roles appear automatically with no code change.
// A role is a plain slug string; display labels come from team.invitations.roles.*
// with a fallback to the backend role name.
