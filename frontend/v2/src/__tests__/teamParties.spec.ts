import { afterEach, describe, expect, it, vi } from 'vitest'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, mockApi, mountAt, ok, router } from './helpers'

afterEach(() => vi.unstubAllGlobals())

const invitations = [
  {
    id: 'inv-1',
    target: 'Kofi Mensah',
    email: 'kofi@x.co',
    role: 'property_owner',
    status: 'pending',
    sent_at: '2026-01-01T10:00:00Z',
  },
  {
    id: 'inv-2',
    target: 'Ama Owusu',
    email: 'ama@x.co',
    role: 'property_owner',
    status: 'accepted',
    user_id: 'u9',
    user_active: true,
  },
]
const owner = (id: string, email: string) => ({
  id,
  email,
  first_name: id,
  last_name: 'Owner',
  owner_type: 'individual',
  status: 'active',
})
const owners = (items: unknown[]) => ok({ items, total: items.length, page: 1, total_pages: 1 })

async function open(tab: string, handlers: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const primary_role = {
    name: 'Agency Manager',
    slug: 'agency_manager',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: 'users:read' }, { slug: 'users:write' }],
  }
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role })),
    'GET /invitations': ok({ invitations }),
    'GET /owners': owners([owner('o1', 'new@x.co'), owner('o2', 'kofi@x.co')]),
    ...handlers,
  })
  return { ...(await mountAt(`/en/agency/operations/team?tab=${tab}`)), calls }
}

const find = (testid: string) => document.querySelector<HTMLElement>(`[data-testid="${testid}"]`)
const all = (testid: string) => [
  ...document.querySelectorAll<HTMLElement>(`[data-testid="${testid}"]`),
]
const shows = (testid: string) => vi.waitFor(() => expect(find(testid)).not.toBeNull())
const text = () => document.body.textContent ?? ''
const rows = () => vi.waitFor(() => expect(all('party-row')).toHaveLength(2))

describe('owner and renter tabs', () => {
  it('lists the invitations of the party in the address', async () => {
    const { calls } = await open('owners')
    await rows()

    expect(text()).toContain('Kofi Mensah')
    expect(text()).toContain('Property owner')
    expect(calls.find((c) => c.route === 'GET /invitations')!.query).toEqual({
      party_type: 'owner',
    })
    expect(all('party-resend')).toHaveLength(1)
    expect(all('party-more')).toHaveLength(1)
    expect(calls.some((c) => c.route === 'GET /users')).toBe(false)
  })

  it('invites picked owners with their record id, leaving out those already waiting', async () => {
    const { wrapper, calls } = await open('owners', {
      'POST /invitations/bulk': ok({ successful: [{ target: 'new@x.co' }], failed: [] }),
    })
    await rows()
    await wrapper.get('[data-testid="invite-party"]').trigger('click')
    await vi.waitFor(() => expect(all('party-option')).toHaveLength(1))
    find('party-select-all')!.click()
    await vi.waitFor(() => expect((find('party-send') as HTMLButtonElement).disabled).toBe(false))
    find('party-send')!.click()

    await vi.waitFor(() => expect(find('invite-party-dialog')).toBeNull())
    expect(calls.find((c) => c.route === 'POST /invitations/bulk')!.body).toEqual({
      invitations: [
        { party_type: 'owner', party_id: 'o1', email: 'new@x.co', role: 'property_owner' },
      ],
    })
  })

  it('revokes an owner invitation after a yes', async () => {
    const { wrapper, calls } = await open('owners', {
      'DELETE /users/invitations/inv-1': ok(null),
    })
    await rows()
    await wrapper.get('[data-testid="party-revoke"]').trigger('click')
    await shows('confirm-action-confirm')
    find('confirm-action-confirm')!.click()

    await vi.waitFor(() => expect(text()).toContain('Invitation for kofi@x.co revoked'))
    expect(calls.some((c) => c.route === 'DELETE /users/invitations/inv-1')).toBe(true)
  })

  it('resends a renter invitation through the unified route', async () => {
    const { wrapper, calls } = await open('renters', {
      'PATCH /invitations/inv-1': ok(null),
    })
    await rows()
    await wrapper.get('[data-testid="party-resend"]').trigger('click')

    await vi.waitFor(() => expect(text()).toContain('Invitation resent to kofi@x.co'))
    expect(calls.find((c) => c.route === 'PATCH /invitations/inv-1')!.body).toEqual({
      action: 'resend',
      party_type: 'renter',
    })
  })

  it('lists vendor invitations and says they cannot be sent yet', async () => {
    const { calls } = await open('vendors', { 'GET /invitations': ok({ invitations: [] }) })
    await shows('party-empty')

    expect(find('vendors-soon')).not.toBeNull()
    expect(find('invite-party')).toBeNull()
    expect(calls.find((c) => c.route === 'GET /invitations')!.query).toEqual({
      party_type: 'vendor',
    })
    expect(calls.some((c) => c.route === 'GET /users/invitations')).toBe(false)
  })

  it('writes the tab in the address', async () => {
    const { wrapper } = await open('owners')
    await rows()
    await wrapper.get('[data-testid="tab-renters"]').trigger('mousedown')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({ tab: 'renters' }))
  })
})

describe('party accounts', () => {
  const accepted = (userId: string) => ok({ invitations: [{ ...invitations[1], user_id: userId }] })

  async function openMenu(wrapper: Awaited<ReturnType<typeof open>>['wrapper']) {
    await vi.waitFor(() => expect(all('party-more')).toHaveLength(1))
    await wrapper.get('[data-testid="party-more"]').trigger('keydown', { key: 'Enter' })
    await shows('party-toggle-active')
  }

  it('does not let you deactivate your own account', async () => {
    const { wrapper } = await open('owners', { 'GET /invitations': accepted('user-1') })
    await openMenu(wrapper)
    expect(find('party-toggle-active')!.hasAttribute('data-disabled')).toBe(true)
  })

  it('does not lock out the only active agency owner', async () => {
    const { wrapper, calls } = await open('owners', {
      'GET /invitations': accepted('u9'),
      'GET /users': ok({
        items: [
          {
            id: 'u9',
            email: 'ama@x.co',
            first_name: 'Ama',
            last_name: 'Owusu',
            status: 'active',
            roles: [{ id: 'r1', name: 'Agency owner', slug: 'agency_owner' }],
          },
        ],
        has_next: false,
      }),
    })
    await openMenu(wrapper)
    find('party-toggle-active')!.click()
    await shows('confirm-action-confirm')
    find('confirm-action-confirm')!.click()

    await vi.waitFor(() => expect(text()).toContain('only active agency owner'))
    expect(calls.some((c) => c.route === 'PATCH /users/u9')).toBe(false)
  })
})
