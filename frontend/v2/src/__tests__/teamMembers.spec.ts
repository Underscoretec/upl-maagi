import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  listAssignableRoles,
  listPendingInvitations,
  listTeamUsers,
  resendInvitation,
  revokeInvitation,
} from '@/features/team/api'
import { buildMembers, countMembers, filterMembers, isStaff } from '@/features/team/members'
import type { ApiInvitation, ApiTeamUser, TeamFilters } from '@/features/team/types'
import { lastCall, mockApi, ok } from './helpers'

const role = (slug: string) => ({ id: `role-${slug}`, name: slug, slug })

const user = (id: string, changes: Partial<ApiTeamUser> = {}): ApiTeamUser => ({
  id,
  email: `${id}@agency.test`,
  first_name: id,
  last_name: '',
  roles: [role('property_agent')],
  status: 'active',
  ...changes,
})

const invitation = (id: string, changes: Partial<ApiInvitation> = {}): ApiInvitation => ({
  id,
  party_type: 'staff',
  email: `${id}@agency.test`,
  role: 'property_agent',
  status: 'pending',
  expires_at: '2026-12-08T10:00:00Z',
  ...changes,
})

const NOW = Date.parse('2026-12-05T00:00:00Z')
const NO_FILTERS: TeamFilters = { search: '', status: null, role: null }

describe('isStaff', () => {
  it('leaves out portal profiles, whatever their letter case', () => {
    for (const ui_profile of ['owner_portal', 'RENTER_PORTAL', 'vendor_portal']) {
      expect(isStaff(user('a', { ui_profile }))).toBe(false)
    }
  })

  it('leaves out people whose roles are all external', () => {
    expect(isStaff(user('a', { roles: [role('property_owner'), role('renter')] }))).toBe(false)
  })

  it('keeps staff who also hold an external role, and users with no role', () => {
    expect(isStaff(user('a', { roles: [role('property_owner'), role('accountant')] }))).toBe(true)
    expect(isStaff(user('a', { roles: null }))).toBe(true)
  })
})

describe('buildMembers', () => {
  it('lists accounts, then pending invitations as invited rows', () => {
    const members = buildMembers(
      [user('awa', { first_name: 'Awa', last_name: 'Koné' })],
      [invitation('new')],
      NOW,
    )

    expect(members.map((m) => [m.name, m.status])).toEqual([
      ['Awa Koné', 'active'],
      ['new@agency.test', 'invited'],
    ])
    expect(members[1]?.invitation).toEqual({
      expiresAt: '2026-12-08T10:00:00Z',
      expired: false,
    })
  })

  it('uses the email as the name of an account without one', () => {
    const [member] = buildMembers([user('x', { first_name: '' })], [], NOW)
    expect(member?.name).toBe('x@agency.test')
  })

  it('ignores invitations that are no longer pending', () => {
    const answered = ['accepted', 'revoked', 'expired'].map((status) =>
      invitation(status, { status }),
    )
    expect(buildMembers([], answered, NOW)).toEqual([])
  })

  it('marks a pending invitation past its date as expired', () => {
    const [member] = buildMembers(
      [],
      [invitation('old', { expires_at: '2026-12-01T00:00:00Z' })],
      NOW,
    )
    expect(member?.invitation?.expired).toBe(true)
  })

  it('keeps every pending invitation, even to an email that has an account', () => {
    const members = buildMembers(
      [user('awa')],
      [
        invitation('i1', { email: 'awa@agency.test' }),
        invitation('i2', { email: 'awa@agency.test' }),
      ],
      NOW,
    )
    expect(members.map((m) => m.key)).toEqual(['user-awa', 'invitation-i1', 'invitation-i2'])
  })
})

describe('countMembers', () => {
  it('counts accounts in the total, and invitations as pending', () => {
    const members = buildMembers(
      [
        user('a'),
        user('b', { status: 'pending' }),
        user('c', { status: 'inactive' }),
        user('d', { status: 'suspended' }),
      ],
      [invitation('e')],
      NOW,
    )
    expect(countMembers(members)).toEqual({ total: 4, active: 1, pending: 2, inactive: 2 })
  })
})

describe('filterMembers', () => {
  const members = buildMembers(
    [
      user('awa', { first_name: 'Awa', last_name: 'Koné' }),
      user('ben', { status: 'inactive', roles: [role('accountant')] }),
    ],
    [invitation('cleo', { role: 'accountant' })],
    NOW,
  )
  const ids = (changes: Partial<TeamFilters>) =>
    filterMembers(members, { ...NO_FILTERS, ...changes }).map((m) => m.id)

  it('searches names and emails, ignoring case and accents', () => {
    expect(ids({ search: ' KONE ' })).toEqual(['awa'])
    expect(ids({ search: 'cleo@' })).toEqual(['cleo'])
    expect(ids({ search: 'nobody' })).toEqual([])
  })

  it('filters by status and role, together', () => {
    expect(ids({ status: 'invited' })).toEqual(['cleo'])
    expect(ids({ role: 'accountant' })).toEqual(['ben', 'cleo'])
    expect(ids({ role: 'accountant', status: 'inactive' })).toEqual(['ben'])
  })
})

describe('team API', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('reads every page of users', async () => {
    const calls = mockApi({
      'GET /users': (_body, _init, query) =>
        ok({ items: [user(`u${query.page}`)], has_next: query.page !== '3' }),
    })

    const users = await listTeamUsers()

    expect(users.map((u) => u.id)).toEqual(['u1', 'u2', 'u3'])
    expect(calls.map((c) => c.query)).toEqual([
      { page: '1', page_size: '100' },
      { page: '2', page_size: '100' },
      { page: '3', page_size: '100' },
    ])
  })

  it('reads every pending invitation, a hundred at a time', async () => {
    const batch = (from: number, size: number) =>
      Array.from({ length: size }, (_, n) => invitation(`i${from + n}`))
    const calls = mockApi({
      'GET /users/invitations': (_body, _init, query) =>
        ok({ invitations: query.offset === '0' ? batch(0, 100) : batch(100, 3) }),
    })

    expect(await listPendingInvitations()).toHaveLength(103)
    expect(calls.map((c) => c.query)).toEqual([
      { status: 'pending', limit: '100', offset: '0' },
      { status: 'pending', limit: '100', offset: '100' },
    ])
  })

  it('accepts an empty answer', async () => {
    const calls = mockApi({ 'GET /users/invitations': ok({ invitations: null, count: 0 }) })

    expect(await listPendingInvitations()).toEqual([])
    expect(lastCall(calls)?.route).toBe('GET /users/invitations')
  })

  it('resends and revokes, and never sends an unsafe id', async () => {
    const calls = mockApi({
      'POST /users/invitations/inv-1/resend': ok(null),
      'DELETE /users/invitations/inv-1': ok(null),
    })

    await resendInvitation('inv-1')
    await revokeInvitation('inv-1')
    await expect(resendInvitation('../users')).rejects.toMatchObject({ code: 'invalid_id' })

    expect(calls.map((c) => c.route)).toEqual([
      'POST /users/invitations/inv-1/resend',
      'DELETE /users/invitations/inv-1',
    ])
  })

  it('offers every agency role the server returns, in its order', async () => {
    mockApi({
      'GET /roles': ok({
        roles: [
          { ...role('leasing_agent'), category: 'agency' },
          { ...role('platform_admin'), category: 'system' },
          { ...role('agency_admin'), category: 'Agency' },
          { ...role('property_owner'), category: 'external' },
        ],
      }),
    })

    const roles = await listAssignableRoles()

    expect(roles.map((r) => r.slug)).toEqual(['leasing_agent', 'agency_admin'])
  })
})
