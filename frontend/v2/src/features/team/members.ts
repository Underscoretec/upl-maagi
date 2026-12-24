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

export function filterMembers(members: TeamMember[], filters: TeamFilters): TeamMember[] {
  const search = fold(filters.search.trim())
  return members.filter(
    (member) =>
      (!search || fold(`${member.name} ${member.email}`).includes(search)) &&
      (!filters.status || member.status === filters.status) &&
      (!filters.role || member.roles.some((role) => role.slug === filters.role)),
  )
}
