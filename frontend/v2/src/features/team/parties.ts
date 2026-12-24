import { listOwners } from '@/features/owners/api'
import { listRenters } from '@/features/renters/api'
import { api, ApiError } from '@/lib/api'
import { teamKeys, type InviteResult } from './api'

/** Who is invited to a portal. */
export type PartyType = 'owner' | 'renter' | 'vendor'
/** Vendors can be listed, but the server refuses to invite them for now. */
export type InvitableParty = Exclude<PartyType, 'vendor'>

/** A row of GET /invitations. A renter row's `id` is the renter's id. */
export interface ApiPartyInvitation {
  id: string
  /** The party's name, or the email. */
  target: string
  email: string
  role?: string
  status: string
  sent_at?: string
  user_id?: string
  user_active?: boolean
}

/** Someone who can be invited. */
export interface Invitee {
  id: string
  name: string
  email: string
}

export const partyKeys = {
  list: (party: PartyType) => [...teamKeys.all, 'party', party] as const,
  eligible: (party: InvitableParty) => [...teamKeys.all, 'eligible', party] as const,
}

export async function listPartyInvitations(party: PartyType, signal?: AbortSignal) {
  const data = await api.get<{ invitations: ApiPartyInvitation[] | null }>('/invitations', {
    query: { party_type: party },
    signal,
  })
  return data.invitations ?? []
}

const MAX_PAGES = 50
type Named = { first_name?: string | null; last_name?: string | null; company_name?: string | null }
const nameOf = (row: Named, email: string) =>
  row.company_name || [row.first_name, row.last_name].filter(Boolean).join(' ') || email

/** Active owners with an email. The server refuses those who have an account. */
async function eligibleOwners(signal?: AbortSignal): Promise<Invitee[]> {
  const found: Invitee[] = []
  for (let page = 1; page <= MAX_PAGES; page++) {
    const data = await listOwners({ page, status: 'active' }, signal)
    for (const owner of data.items)
      if (owner.email)
        found.push({ id: owner.id, name: nameOf(owner, owner.email), email: owner.email })
    if (page >= data.totalPages) break
  }
  return found
}

/** Active renters with an email, no account and no invitation waiting. */
async function eligibleRenters(signal?: AbortSignal): Promise<Invitee[]> {
  const found: Invitee[] = []
  for (let page = 1; page <= MAX_PAGES; page++) {
    const data = await listRenters({ page, pageSize: 100, status: 'active' }, signal)
    for (const renter of data.items) {
      const linked = renter.user_id || (renter as { has_linked_user?: boolean }).has_linked_user
      if (renter.email && !linked && renter.invitation_status !== 'pending')
        found.push({ id: renter.id, name: nameOf(renter, renter.email), email: renter.email })
    }
    if (page >= data.totalPages) break
  }
  return found
}

/** Who can be invited now: not those whose invitation is already waiting. */
export async function listInvitees(
  party: InvitableParty,
  waiting: ReadonlySet<string>,
  signal?: AbortSignal,
) {
  const rows = await (party === 'owner' ? eligibleOwners(signal) : eligibleRenters(signal))
  return rows.filter((row) => !waiting.has(row.email.toLowerCase()))
}

/**
 * POST /invitations/bulk. Not the /users route: only this one takes `party_id`,
 * which ties the invitation to the owner's or renter's record.
 */
export async function inviteParties(party: InvitableParty, rows: Invitee[]): Promise<InviteResult> {
  const data = await api.post<Partial<InviteResult>>('/invitations/bulk', {
    invitations: rows.map(({ id, email }) =>
      party === 'owner'
        ? { party_type: party, party_id: id, email, role: 'property_owner' }
        : { party_type: party, party_id: id },
    ),
  })
  return { successful: data.successful ?? [], failed: data.failed ?? [], unsent: [] }
}

/** Renter invitations are not team invitations: only this route reaches them. */
export async function actOnRenterInvitation(renterId: string, action: 'resend' | 'revoke') {
  if (!/^[A-Za-z0-9_-]+$/.test(renterId)) throw new ApiError(400, 'invalid_id', 'Invalid id')
  await api.patch(`/invitations/${renterId}`, { action, party_type: 'renter' })
}
