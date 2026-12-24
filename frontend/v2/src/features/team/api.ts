import { api, ApiError, isApiError } from '@/lib/api'
import type { ApiInvitation, ApiRole, ApiTeamUser, MemberChanges } from './types'

export const teamKeys = {
  all: ['team'] as const,
  users: () => [...teamKeys.all, 'users'] as const,
  invitations: () => [...teamKeys.all, 'invitations'] as const,
  roles: () => [...teamKeys.all, 'roles'] as const,
}

/** The server's largest page. */
const PAGE_SIZE = 100
/** Stops a server that never says "last page". */
const MAX_PAGES = 50

/**
 * Every user of the agency. GET /users only pages: it has no search or filters,
 * so the list is read whole and filtered here.
 */
export async function listTeamUsers(signal?: AbortSignal): Promise<ApiTeamUser[]> {
  const users: ApiTeamUser[] = []
  for (let page = 1; page <= MAX_PAGES; page++) {
    const data = await api.get<{ items: ApiTeamUser[] | null; has_next?: boolean }>('/users', {
      query: { page, page_size: PAGE_SIZE },
      signal,
    })
    users.push(...(data.items ?? []))
    if (!data.has_next) break
  }
  return users
}

/**
 * Every pending team invitation, owners' and vendors' included, as the old
 * screen listed them. The server answers 10 unless asked for more.
 */
export async function listPendingInvitations(signal?: AbortSignal): Promise<ApiInvitation[]> {
  const invitations: ApiInvitation[] = []
  for (let page = 0; page < MAX_PAGES; page++) {
    const data = await api.get<{ invitations: ApiInvitation[] | null }>('/users/invitations', {
      query: { status: 'pending', limit: PAGE_SIZE, offset: page * PAGE_SIZE },
      signal,
    })
    const batch = data.invitations ?? []
    invitations.push(...batch)
    if (batch.length < PAGE_SIZE) break
  }
  return invitations
}

/**
 * The roles that can be given to staff: every agency role the server returns, in
 * its order. The server leaves out those above the signed-in user's level.
 */
export async function listAssignableRoles(signal?: AbortSignal): Promise<ApiRole[]> {
  const data = await api.get<{ roles: ApiRole[] | null }>('/roles', { signal })
  return (data.roles ?? []).filter((role) => role.category?.toLowerCase() === 'agency')
}

const SAFE_ID = /^[A-Za-z0-9_-]+$/

function invitationPath(id: string, suffix = ''): string {
  if (!SAFE_ID.test(id)) throw new ApiError(400, 'invalid_id', 'Invalid id')
  return `/users/invitations/${id}${suffix}`
}

/*
 * The /users/invitations routes, as asked. The server marks both deprecated
 * (removal 31 December 2026); the successor of both is PATCH /invitations/:id.
 */
export async function resendInvitation(id: string) {
  await api.post(invitationPath(id, '/resend'))
}

export async function revokeInvitation(id: string) {
  await api.delete(invitationPath(id))
}

export interface InviteResult {
  successful: { target: string }[]
  failed: { target: string; error: string }[]
  /** Invited, but the email could not be sent: "resend" sends it. */
  unsent: string[]
}

interface ApiBulkInvitations {
  successful?: { email: string }[] | null
  failed?: { email: string; error: string }[] | null
  email_send_failures?: { email: string }[] | null
}

const toInviteResult = (data: ApiBulkInvitations): InviteResult => ({
  successful: (data.successful ?? []).map((row) => ({ target: row.email })),
  failed: (data.failed ?? []).map((row) => ({ target: row.email, error: row.error })),
  unsent: (data.email_send_failures ?? []).map((row) => row.email),
})

/**
 * POST /users/invitations/bulk, as asked: every address succeeds or fails on its
 * own. When all fail the server answers 400, with the reasons in the body.
 * The server marks this route deprecated (removal 31 December 2026); its
 * successor is POST /invitations/bulk.
 */
export async function inviteStaff(
  people: { email: string; role: string; locale: string }[],
): Promise<InviteResult> {
  try {
    const data = await api.post<ApiBulkInvitations>('/users/invitations/bulk', {
      invitations: people.map(({ email, role, locale }) => ({ email, role, locale })),
    })
    return toInviteResult(data)
  } catch (error) {
    if (isApiError(error) && error.status === 400) {
      const data = error.details as ApiBulkInvitations | undefined
      if (data?.failed?.length) return toInviteResult(data)
    }
    throw error
  }
}

/** PATCH /users/:id. Answers the member as saved. */
export function updateMember(id: string, changes: MemberChanges) {
  if (!SAFE_ID.test(id)) throw new ApiError(400, 'invalid_id', 'Invalid id')
  return api.patch<ApiTeamUser>(`/users/${id}`, changes)
}
