import { normalizeProfile, type UIProfile } from '@/features/auth/workspace'
import { api, toPaginated, type ApiPaginatedData } from '@/lib/api'

/** UserDTO in user/application/services: what the manager picker uses. */
export interface ApiUserListItem {
  id: string
  first_name?: string
  last_name?: string
  email?: string
  ui_profile?: string
  status?: string
}

export interface StaffMember {
  id: string
  name: string
}

/** GET /users answers at most this many at once; `total` tells when some are missing. */
export const STAFF_PAGE_SIZE = 100

/**
 * Who may manage a property: the agency's own staff on the agency or property
 * workspace. Owners, renters and vendors also have user accounts in the
 * agency: they are never offered.
 */
const MANAGER_PROFILES: UIProfile[] = ['agency_dashboard', 'property_dashboard']

export const staffKeys = {
  managers: () => ['users', 'managers'] as const,
}

const nameOf = (user: ApiUserListItem) =>
  [user.first_name, user.last_name].filter(Boolean).join(' ').trim() || user.email?.trim() || ''

/**
 * GET /users (the agency's users, scoped by the backend) → the active staff who
 * can manage a property, by name. The list has no search or role filter, so
 * it is filtered here.
 */
export async function listPropertyManagers(signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiUserListItem>>('/users', {
    query: { page: 1, page_size: STAFF_PAGE_SIZE },
    signal,
  })
  const page = toPaginated(data)
  const managers = toPropertyManagers(page.items)
  return { managers, incomplete: page.total > page.items.length }
}

/** The active agency staff among `users`, with a name, sorted by name. */
export function toPropertyManagers(users: readonly ApiUserListItem[]): StaffMember[] {
  return users
    .filter((user) => {
      const profile = normalizeProfile(user.ui_profile)
      return (
        !!profile && MANAGER_PROFILES.includes(profile) && (user.status ?? 'active') === 'active'
      )
    })
    .map((user) => ({ id: user.id, name: nameOf(user) }))
    .filter((user) => user.id && user.name)
    .sort((a, b) => a.name.localeCompare(b.name))
}
