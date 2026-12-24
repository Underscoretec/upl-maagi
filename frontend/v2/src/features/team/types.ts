/** API types, as sent (UserDTO and InvitationListItem in the user module). */
export interface ApiTeamRole {
  id: string
  name: string
  slug: string
}

/** A role from GET /roles. */
export interface ApiRole extends ApiTeamRole {
  category?: string
}

export interface ApiTeamUser {
  id: string
  email: string
  first_name: string
  last_name: string
  phone?: string
  roles: ApiTeamRole[] | null
  ui_profile?: string
  status: string
  last_login_at?: string
}

export interface ApiInvitation {
  id: string
  party_type: string
  email: string
  role: string
  status: string
  expires_at?: string
}

/** The status filter's values, as the old screen listed them. */
export const MEMBER_STATUSES = ['active', 'pending', 'invited', 'inactive', 'suspended'] as const
export type MemberStatus = (typeof MEMBER_STATUSES)[number]

/** One row of the staff list: a user account, or an invitation not yet accepted. */
export interface TeamMember {
  /** Unique across both kinds. */
  key: string
  /** User id, or invitation id when `invitation` is set. */
  id: string
  name: string
  email: string
  roles: { slug: string; name?: string }[]
  status: string
  lastLoginAt?: string
  /** Set for accounts, not for invitations: what the edit form starts from. */
  account?: { firstName: string; lastName: string; phone: string; roles: ApiTeamRole[] }
  invitation?: { expiresAt?: string; expired: boolean }
}

/** Rows per page on offer. The old screen showed 20. */
export const TEAM_PAGE_SIZES = [10, 20, 50, 100] as const
export const TEAM_PAGE_SIZE = 20

/** PATCH /users/:id: only what changed. */
export interface MemberChanges {
  first_name?: string
  last_name?: string
  phone?: string
  status?: string
  /** Replaces all of the member's roles. */
  role_ids?: string[]
}

export interface TeamFilters {
  search: string
  status: MemberStatus | null
  role: string | null
}
