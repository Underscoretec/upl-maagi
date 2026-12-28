import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router } from './helpers'

const role = (slug: string, name = slug) => ({ id: `role-${slug}`, name, slug })
const user = (n: number, changes: Record<string, unknown> = {}) => ({
  id: `u${n}`,
  email: `member${n}@agency.test`,
  first_name: `Member${n}`,
  last_name: 'Test',
  roles: [role('property_agent')],
  status: 'active',
  ...changes,
})
const users = (items: unknown[]) => ok({ items, has_next: false })
const invitations = (items: unknown[]) => ok({ invitations: items, count: items.length })
const invited = {
  id: 'inv-1',
  party_type: 'staff',
  email: 'new@agency.test',
  role: 'accountant',
  status: 'pending',
  sent_at: '2026-01-01T00:00:00Z',
  expires_at: '2026-01-08T00:00:00Z',
}

afterEach(() => vi.unstubAllGlobals())

async function open(
  handlers: Parameters<typeof mockApi>[0] = {},
  { url = '', locale = 'en', permissions = ['users:read', 'users:write'] } = {},
) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const primary_role = {
    name: 'Agency Manager',
    slug: 'agency_manager',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role })),
    'GET /users': users([user(1)]),
    'GET /users/invitations': invitations([invited]),
    'GET /roles': ok({
      roles: ['agency_admin', 'office_manager', 'accountant'].map((slug) => ({
        ...role(slug),
        category: 'agency',
      })),
    }),
    ...handlers,
  })
  return { ...(await mountAt(`/${locale}/agency/operations/team${url}`)), calls }
}

type Wrapper = Awaited<ReturnType<typeof open>>['wrapper']
const rows = (wrapper: Wrapper) => wrapper.findAll('[data-testid="team-row"]')
const stats = (wrapper: Wrapper) =>
  wrapper.findAll('[data-testid="stat-card"]').map((card) => card.text().replace(/\D+/g, ''))
const loaded = (wrapper: Wrapper, count: number) =>
  vi.waitFor(() => expect(rows(wrapper)).toHaveLength(count))
const text = () => document.body.textContent ?? ''

describe('team list', () => {
  it('lists members and invitations with the figures', async () => {
    const { wrapper } = await open({
      'GET /users': users([
        user(1),
        user(2, { status: 'inactive' }),
        user(3, { ui_profile: 'owner_portal', roles: [role('property_owner')] }),
      ]),
    })
    await loaded(wrapper, 3)

    expect(stats(wrapper)).toEqual(['2', '1', '1', '1'])
    expect(text()).toContain('Member1 Test')
    expect(text()).not.toContain('member3@agency.test')
    const last = rows(wrapper)[2]!.text()
    expect(last).toContain('new@agency.test')
    expect(last).toContain('Accountant')
    expect(last).toContain('Invited')
    expect(last).toContain('Expired')
  })

  it('shows the rows a figure counts when its details are asked for', async () => {
    const { wrapper } = await open()
    await loaded(wrapper, 2)

    await wrapper.get('[data-testid="view-pending"]').trigger('click')
    await loaded(wrapper, 1)
    expect(rows(wrapper)[0]!.text()).toContain('new@agency.test')

    await wrapper.get('[data-testid="view-total"]').trigger('click')
    await loaded(wrapper, 2)
  })

  it('sorts by name both ways', async () => {
    const { wrapper } = await open({
      'GET /users': users([user(2), user(1)]),
      'GET /users/invitations': invitations([]),
    })
    await loaded(wrapper, 2)
    const names = () => rows(wrapper).map((row) => row.text().match(/Member\d/)![0])

    await wrapper.get('[data-testid="team-sort-member"]').trigger('click')
    await vi.waitFor(() => expect(names()).toEqual(['Member1', 'Member2']))
    await wrapper.get('[data-testid="team-sort-member"]').trigger('click')
    await vi.waitFor(() => expect(names()).toEqual(['Member2', 'Member1']))
  })

  it('revokes the ticked invitations only after a yes', async () => {
    const { wrapper, calls } = await open({ 'DELETE /users/invitations/inv-1': ok(null) })
    await loaded(wrapper, 2)
    const sent = () => calls.filter((call) => call.route === 'DELETE /users/invitations/inv-1')

    await wrapper.get('[data-testid="select-all"]').trigger('click')
    await wrapper.get('[data-testid="bulk-revoke"]').trigger('click')
    await flushPromises()
    expect(sent()).toHaveLength(0)
    document.querySelector<HTMLElement>('[data-testid="confirm-action-confirm"]')!.click()

    await vi.waitFor(() => expect(text()).toContain('1 invitation revoked'))
    expect(sent()).toHaveLength(1)
  })

  it('offers every role in the filter, including those nobody holds', async () => {
    const { wrapper } = await open()
    await loaded(wrapper, 2)

    await wrapper.get('[data-testid="role-filter"]').trigger('keydown', { key: 'Enter' })
    await vi.waitFor(() =>
      expect(document.querySelectorAll('[role="menuitemradio"]')).toHaveLength(4),
    )
    expect(text()).toContain('Office manager')
  })

  it('is closed without users:read, and asks the server nothing', async () => {
    const { calls } = await open({}, { permissions: ['renters:read'] })

    expect(router.currentRoute.value.name).not.toBe('agency.team')
    expect(calls.some((call) => call.route === 'GET /users')).toBe(false)
    expect(document.querySelector('a[href="/en/agency/operations/team"]')).toBeNull()
  })

  it('shows no actions to someone who may only look', async () => {
    const { wrapper } = await open({}, { permissions: ['users:read'] })
    await loaded(wrapper, 2)

    expect(wrapper.find('[data-testid="resend-invitation"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="revoke-invitation"]').exists()).toBe(false)
    expect(text()).not.toContain('Invite member')
  })

  it('applies the search, status and role written in the URL, and clears them', async () => {
    const { wrapper } = await open(
      { 'GET /users': users([user(1), user(2, { roles: [role('accountant')] })]) },
      { url: '?search=member2&status=active&role=accountant' },
    )
    await loaded(wrapper, 1)
    expect(rows(wrapper)[0]!.text()).toContain('Member2')

    await wrapper.get('[data-testid="clear-filters"]').trigger('click')
    await loaded(wrapper, 3)
    expect(router.currentRoute.value.query).toEqual({})
  })

  it('ignores a status the URL makes up, and tells "no match" from "no staff"', async () => {
    const first = await open({}, { url: '?status=bogus' })
    await loaded(first.wrapper, 2)
    await first.wrapper.get('[data-testid="list-search-input"]').setValue('nobody')
    await vi.waitFor(() => expect(text()).toContain('No matching members'))
  })

  it('says there is no staff when there is none', async () => {
    await open({ 'GET /users': users([]), 'GET /users/invitations': invitations([]) })
    await vi.waitFor(() => expect(text()).toContain('No staff members found'))
  })

  it('pages twenty rows at a time, and shows the last page for one too far', async () => {
    const many = Array.from({ length: 25 }, (_, n) => user(n + 1))
    const { wrapper } = await open(
      { 'GET /users': users(many), 'GET /users/invitations': invitations([]) },
      { url: '?page=9' },
    )
    await loaded(wrapper, 5)
    expect(wrapper.get('[data-testid="pagination-summary"]').text()).toContain('21')
  })

  it('shows as many rows as the chosen page size, ignoring sizes not on offer', async () => {
    const many = Array.from({ length: 25 }, (_, n) => user(n + 1))
    const handlers = {
      'GET /users': users(many),
      'GET /users/invitations': invitations([]),
    }
    const { wrapper } = await open(handlers, { url: '?size=10' })
    await loaded(wrapper, 10)
    expect(wrapper.find('[data-testid="pagination-page-size"]').text()).toContain('10')

    await router.replace({ query: { size: '7' } })
    await loaded(wrapper, 20)
    await router.replace({ query: { size: '50' } })
    await loaded(wrapper, 25)
  })

  it('offers a retry after a server error', async () => {
    let attempts = 0
    const first = await open({
      'GET /users': () => (++attempts === 1 ? fail(500, 'server_error') : users([user(1)])),
    })
    await vi.waitFor(() =>
      expect(first.wrapper.find('[data-testid="team-retry"]').exists()).toBe(true),
    )
    expect(rows(first.wrapper)).toHaveLength(0)
    expect(stats(first.wrapper)).toEqual(['', '', '', ''])
    await first.wrapper.get('[data-testid="team-retry"]').trigger('click')
    await loaded(first.wrapper, 2)
  })

  it('offers no retry when access is refused', async () => {
    const { wrapper } = await open({ 'GET /users': fail(403, 'forbidden') })
    await vi.waitFor(() => expect(text()).toContain('You do not have permission'))
    expect(wrapper.find('[data-testid="team-retry"]').exists()).toBe(false)
  })

  it('keeps the accounts when invitations fail, and gives no pending figure', async () => {
    const { wrapper } = await open({ 'GET /users/invitations': fail(500, 'server_error') })
    await loaded(wrapper, 1)

    expect(wrapper.find('[data-testid="invitations-error"]').exists()).toBe(true)
    expect(stats(wrapper)).toEqual(['1', '1', '', '0'])
  })

  it('is in French on the French address', async () => {
    const { wrapper } = await open({}, { locale: 'fr' })
    await loaded(wrapper, 2)

    expect(text()).toContain('Équipe et invitations')
    expect(text()).toContain('Invitation expirée')
    expect(text()).toContain('Comptable')
  })

  const press = (testid: string) =>
    document.querySelector<HTMLElement>(`[data-testid="${testid}"]`)!.click()
  const writes = (calls: Awaited<ReturnType<typeof open>>['calls']) =>
    calls.filter((call) => call.route.includes('/users/invitations/'))
  const reads = (calls: Awaited<ReturnType<typeof open>>['calls']) =>
    calls.filter((call) => call.route === 'GET /users/invitations').length

  it('sends an invitation again, says so and reloads the list', async () => {
    const { wrapper, calls } = await open({ 'POST /users/invitations/inv-1/resend': ok(null) })
    await loaded(wrapper, 2)
    const before = reads(calls)

    await wrapper.get('[data-testid="resend-invitation"]').trigger('click')

    await vi.waitFor(() => expect(text()).toContain('Invitation resent to new@agency.test'))
    expect(writes(calls).map((call) => call.route)).toEqual([
      'POST /users/invitations/inv-1/resend',
    ])
    await vi.waitFor(() => expect(reads(calls)).toBeGreaterThan(before))
  })

  it('revokes only after a confirmation that names the email', async () => {
    let revoked = false
    const { wrapper, calls } = await open({
      'GET /users/invitations': () => invitations(revoked ? [] : [invited]),
      'DELETE /users/invitations/inv-1': () => {
        revoked = true
        return ok(null)
      },
    })
    await loaded(wrapper, 2)

    await wrapper.get('[data-testid="revoke-invitation"]').trigger('click')
    await vi.waitFor(() => expect(text()).toContain('Revoke the invitation for new@agency.test?'))
    expect(writes(calls)).toHaveLength(0)
    press('confirm-action-confirm')

    await loaded(wrapper, 1)
    expect(writes(calls)[0]!.route).toBe('DELETE /users/invitations/inv-1')
    expect(text()).toContain('Invitation for new@agency.test revoked')
  })

  it('revokes nothing when the confirmation is cancelled', async () => {
    const { wrapper, calls } = await open()
    await loaded(wrapper, 2)

    await wrapper.get('[data-testid="revoke-invitation"]').trigger('click')
    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="confirm-action"]')).not.toBeNull(),
    )
    const cancel = [...document.querySelectorAll<HTMLElement>('[role="dialog"] button')].find(
      (button) => button.textContent?.trim() === 'Cancel',
    )
    cancel!.click()

    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="confirm-action"]')).toBeNull(),
    )
    expect(writes(calls)).toHaveLength(0)
  })

  it('explains a refusal in our words and reloads, as the invitation may have changed', async () => {
    const { wrapper, calls } = await open({
      'POST /users/invitations/inv-1/resend': fail(422, 'bad_request'),
    })
    await loaded(wrapper, 2)
    const before = reads(calls)

    await wrapper.get('[data-testid="resend-invitation"]').trigger('click')

    await vi.waitFor(() => expect(text()).toContain('This invitation may have changed'))
    expect(text()).not.toContain('bad_request')
    await vi.waitFor(() => expect(reads(calls)).toBeGreaterThan(before))
  })

  it('sends one request however often the button is pressed', async () => {
    const { wrapper, calls } = await open({ 'POST /users/invitations/inv-1/resend': ok(null) })
    await loaded(wrapper, 2)
    const button = wrapper.get('[data-testid="resend-invitation"]')

    void button.trigger('click')
    void button.trigger('click')

    await vi.waitFor(() => expect(text()).toContain('Invitation resent'))
    expect(writes(calls)).toHaveLength(1)
  })
})
