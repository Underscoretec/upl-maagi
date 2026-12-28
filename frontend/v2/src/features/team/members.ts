import type { ApiInvitation, ApiTeamUser, TeamFilters, TeamMember } from './types'

/** Owners, renters and vendors have their own screens. The old screen's rule. */
const EXTERNAL_PROFILES = ['owner_portal', 'renter_portal', 'vendor_portal']
const EXTERNAL_ROLES = ['property_owner', 'tenant', 'renter', 'vendor', 'service_provider']

export function isStaff(user: ApiTeamUser): boolean {
  if (EXTERNAL_PROFILES.includes((user.ui_profile ?? '').toLowerCase())) return false
  const roles = user.roles ?? []
  return !(roles.length > 0 && roles.every((role) => EXTERNAL_ROLES.includes(role.slug)))
}

function fromUser(user: ApiTeamUser): TeamMember {
  const name = [user.first_name, user.last_name].filter(Boolean).join(' ').trim()
  return {
    key: `user-${user.id}`,
    id: user.id,
    name: name || user.email,
    email: user.email,
    roles: (user.roles ?? []).map(({ slug, name }) => ({ slug, name })),
    status: user.status,
    lastLoginAt: user.last_login_at,
    account: {
      firstName: user.first_name ?? '',
      lastName: user.last_name ?? '',
      phone: user.phone ?? '',
      roles: user.roles ?? [],
    },
  }
}

function fromInvitation(invitation: ApiInvitation, now: number): TeamMember {
  const expiresAt = invitation.expires_at
  return {
    key: `invitation-${invitation.id}`,
    id: invitation.id,
    name: invitation.email,
    email: invitation.email,
    roles: invitation.role ? [{ slug: invitation.role }] : [],
    status: 'invited',
    // The server leaves an expired invitation "pending": the date tells.
    invitation: {
      expiresAt,
      expired: !!expiresAt && Date.parse(expiresAt) < now,
    },
  }
}

/**
 * Staff accounts, then one row for every pending invitation, as the old screen
 * listed them: an email with both has both rows.
 */
export function buildMembers(
  users: ApiTeamUser[],
  invitations: ApiInvitation[],
  now = Date.now(),
): TeamMember[] {
  return [
    ...users.filter(isStaff).map(fromUser),
    ...invitations
      .filter((invitation) => invitation.status === 'pending')
      .map((invitation) => fromInvitation(invitation, now)),
  ]
}

/** The figures above the list. As before, "total" counts accounts, not invitations. */
export function countMembers(members: TeamMember[]) {
  const accounts = members.filter((member) => !member.invitation)
  const invited = members.length - accounts.length
  const having = (...statuses: string[]) =>
    accounts.filter((member) => statuses.includes(member.status)).length
  return {
    total: accounts.length,
    active: having('active'),
    pending: having('pending') + invited,
    inactive: having('inactive', 'suspended'),
  }
}

/** Lower case without accents, so "kone" finds "Koné". */
const fold = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()

/** What a status filter shows: the same rows its figure above the list counts. */
function hasStatus(member: TeamMember, status: string) {
  if (status === 'pending') return member.status === 'pending' || !!member.invitation
  if (status === 'inactive') return ['inactive', 'suspended'].includes(member.status)
  return member.status === status
}

export function filterMembers(members: TeamMember[], filters: TeamFilters): TeamMember[] {
  const search = fold(filters.search.trim())
  return members.filter(
    (member) =>
      (!search || fold(`${member.name} ${member.email}`).includes(search)) &&
      (!filters.status || hasStatus(member, filters.status)) &&
      (!filters.role || member.roles.some((role) => role.slug === filters.role)),
  )
}

export const MEMBER_SORTS = ['member', 'status', 'opened'] as const
export interface MemberSort {
  by: (typeof MEMBER_SORTS)[number]
  dir: 'asc' | 'desc'
}

/** "Opened": accounts first, then invitations by the day they run out. */
const SORT_TEXT: Record<MemberSort['by'], (member: TeamMember) => string> = {
  member: (member) => member.name,
  status: (member) => member.status,
  opened: (member) => (member.invitation ? `1${member.invitation.expiresAt ?? ''}` : '0'),
}

export function sortMembers(members: TeamMember[], sort: MemberSort | null): TeamMember[] {
  if (!sort) return members
  const text = SORT_TEXT[sort.by]
  const sign = sort.dir === 'asc' ? 1 : -1
  return [...members].sort((a, b) => sign * text(a).localeCompare(text(b)))
}

export const BULK_ACTIONS = ['activate', 'deactivate', 'resend', 'revoke'] as const
export type BulkAction = (typeof BULK_ACTIONS)[number]

/**
 * The ticked rows an action applies to. Locked members are left alone, and so
 * are the owners when the ticked ones are all the active owners there are.
 */
export function bulkTargets(
  action: BulkAction,
  selected: TeamMember[],
  members: TeamMember[],
  locks: ReadonlyMap<string, unknown>,
): TeamMember[] {
  if (action === 'resend' || action === 'revoke') return selected.filter((m) => m.invitation)
  const accounts = selected.filter((m) => m.account && !locks.has(m.key))
  if (action === 'activate') return accounts.filter((m) => m.status !== 'active')
  const active = accounts.filter((m) => m.status === 'active')
  const isOwner = (m: TeamMember) =>
    !!m.account && m.status === 'active' && m.roles.some((r) => r.slug === 'agency_owner')
  const ownerStays = members.some((m) => isOwner(m) && !active.includes(m))
  return ownerStays ? active : active.filter((m) => !isOwner(m))
}
