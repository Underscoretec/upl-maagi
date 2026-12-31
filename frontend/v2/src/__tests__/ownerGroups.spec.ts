import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import type { ApiOwner, OwnerGroup } from '../features/owners/types'
import { applyBrand } from '../lib/brand'
import { authResponse, fail, lastCall, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

let mounted: VueWrapper | undefined
afterEach(() => {
  mounted?.unmount()
  mounted = undefined
  applyBrand(null)
  vi.restoreAllMocks()
})

// Invented people and organisations (docs/DEVELOPMENT_GUIDE.md §16).
function owner(n: number, extra: Partial<ApiOwner> = {}): ApiOwner {
  return {
    id: `owner-${n}`,
    created_at: '2026-01-10T09:00:00Z',
    first_name: 'Awa',
    last_name: `Koné ${n}`,
    email: `awa${n}@example.com`,
    phone: '+2250700000000',
    owner_type: 'individual',
    owner_code: `P-TEST${n}`,
    status: 'active',
    verification_status: 'verified',
    id_verification_status: 'verified',
    properties_count: 1,
    ...extra,
  }
}
const page = (items: ApiOwner[]) =>
  ok({ items, total: items.length, page: 1, page_size: 20, total_pages: 1 })

const COCODY: OwnerGroup = {
  id: 'g-1',
  name: 'Cocody owners',
  description: 'Owners with flats in Cocody',
  group_type: 'manual',
  status: 'active',
  member_count: 1,
}
const SYSTEM: OwnerGroup = {
  id: 'g-2',
  name: 'All owners',
  group_type: 'rule_based',
  status: 'active',
  is_system: true,
  member_count: 12,
}
const COCODY_DETAIL: OwnerGroup = {
  ...COCODY,
  members: [
    {
      id: 'm-1',
      owner_id: 'owner-1',
      owner_name: 'Awa Koné 1',
      owner_salutation: 'mrs',
      owner_email: 'awa1@example.com',
      owner_type: 'individual',
    },
  ],
}

type Handlers = Parameters<typeof mockApi>[0]
function signedIn(extra: Handlers = {}, permissions = ['*:*']) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /owners': page([owner(1), owner(2)]),
    'GET /owners/stats': ok({ total: { count: 2 }, by_status: {}, by_owner_type: {} }),
    'GET /owners/groups': ok({ groups: [COCODY, SYSTEM], total: 2 }),
    'GET /owners/groups/g-1': ok(COCODY_DETAIL),
    ...extra,
  })
}

const element = (id: string) => document.body.querySelector<HTMLElement>(`[data-testid="${id}"]`)
const bodyText = () => document.body.textContent ?? ''
async function open(path = '/en/agency/owners?tab=groups') {
  const { wrapper } = await mountAt(path)
  mounted = wrapper
  await vi.waitFor(() => expect(element('groups-table')).not.toBeNull())
  return wrapper
}
async function typeIn(container: HTMLElement, name: string, value: string) {
  const input = container.querySelector<HTMLInputElement | HTMLTextAreaElement>(`[name="${name}"]`)!
  input.value = value
  input.dispatchEvent(new Event('input', { bubbles: true }))
  await flushPromises()
}
const routes = (calls: ReturnType<typeof mockApi>, route: string) => calls.filter((c) => c.route === route)

describe('owner groups', () => {
  it('lists the groups with their type and members, and searches them here', async () => {
    const calls = signedIn()
    const wrapper = await open()
    expect(lastCall(routes(calls, 'GET /owners/groups'))?.query).toMatchObject({ limit: '100', status: 'active' })
    expect(element('group-row-g-1')!.textContent).toContain('Cocody owners')
    expect(element('group-row-g-1')!.textContent).toContain('Manual')
    expect(element('group-row-g-1')!.textContent).toContain('1 member')
    expect(element('group-row-g-2')!.textContent).toContain('System')
    expect(element('group-row-g-2')!.textContent).toContain('12 members')

    const search = wrapper.get('[data-testid="groups-search"] input')
    await search.setValue('cocody')
    await vi.waitFor(() => expect(element('group-row-g-2')).toBeNull())
    expect(element('group-row-g-1')).not.toBeNull()
  })

  it('creates a group and opens it', async () => {
    const created: OwnerGroup = { id: 'g-9', name: 'Plateau offices', group_type: 'manual', status: 'active', members: [] }
    const calls = signedIn({
      'POST /owners/groups': ok(created),
      'GET /owners/groups/g-9': ok(created),
    })
    await open()
    element('groups-create')!.click()
    await vi.waitFor(() => expect(element('group-dialog')).not.toBeNull())

    element('group-save')!.click()
    await vi.waitFor(() => expect(element('group-dialog')!.textContent).toContain('Enter a name for the group.'))
    expect(routes(calls, 'POST /owners/groups')).toHaveLength(0)

    await typeIn(element('group-dialog')!, 'name', 'Plateau offices')
    await typeIn(element('group-dialog')!, 'description', 'Office owners in Plateau')
    element('group-save')!.click()

    await vi.waitFor(() => expect(routes(calls, 'POST /owners/groups')).toHaveLength(1))
    expect(lastCall(routes(calls, 'POST /owners/groups'))?.body).toEqual({
      name: 'Plateau offices',
      description: 'Office owners in Plateau',
      group_type: 'manual',
    })
    await vi.waitFor(() => expect(element('group-sheet')).not.toBeNull())
    expect(bodyText()).toContain('Group Plateau offices created.')
  })

  it('shows a group with its members, adds owners and removes one', async () => {
    const calls = signedIn({
      'POST /owners/groups/g-1/members': ok({ added_count: 1 }),
      'DELETE /owners/groups/g-1/members/owner-1': ok(null),
    })
    await open()
    element('group-open-g-1')!.click()
    await vi.waitFor(() => expect(element('group-members')).not.toBeNull())
    expect(element('group-sheet')!.textContent).toContain('Owners with flats in Cocody')
    expect(element('group-members')!.textContent).toContain('Mrs Awa Koné 1')

    // The picker offers only owners not in the group yet.
    element('group-owner-picker')!.click()
    await vi.waitFor(() => expect(element('picker-option')).not.toBeNull())
    const options = [...document.querySelectorAll('[data-testid="picker-option"]')].map((o) => o.textContent)
    expect(options.join(' ')).not.toContain('Awa Koné 1')
    element('picker-option')!.click()
    await flushPromises()
    expect(element('group-staged')!.textContent).toContain('Awa Koné 2')
    element('group-add-staged')!.click()
    await vi.waitFor(() =>
      expect(lastCall(routes(calls, 'POST /owners/groups/g-1/members'))?.body).toEqual({ owner_ids: ['owner-2'] }),
    )
    await vi.waitFor(() => expect(bodyText()).toContain('1 owner added.'))

    element('group-member-remove')!.click()
    await vi.waitFor(() => expect(routes(calls, 'DELETE /owners/groups/g-1/members/owner-1')).toHaveLength(1))
    await vi.waitFor(() => expect(bodyText()).toContain('Mrs Awa Koné 1 removed from the group.'))
  })

  it('archives a group after asking', async () => {
    const calls = signedIn({ 'DELETE /owners/groups/g-1': ok(null) })
    await open()
    element('group-open-g-1')!.click()
    await vi.waitFor(() => expect(element('group-archive')).not.toBeNull())
    element('group-archive')!.click()
    await vi.waitFor(() => expect(bodyText()).toContain('Archive this group?'))
    element('confirm-action-confirm')!.click()
    await vi.waitFor(() => expect(routes(calls, 'DELETE /owners/groups/g-1')).toHaveLength(1))
    await vi.waitFor(() => expect(element('group-sheet')).toBeNull())
    expect(bodyText()).toContain('Group Cocody owners archived.')
  })

  it('adds the ticked owners to a group, skipping one already in it', async () => {
    const calls = signedIn({ 'POST /owners/groups/g-1/members': ok({ added_count: 1 }) })
    const { wrapper } = await mountAt('/en/agency/owners')
    mounted = wrapper
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="owner-row"]')).toHaveLength(2))
    await wrapper.get('[aria-label="Select all owners on this page"]').trigger('click')
    element('bulk-options')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    element('owners-add-to-group')!.click()
    await vi.waitFor(() => expect(element('add-to-group-dialog')).not.toBeNull())

    // System groups are kept by the system: not offered.
    Element.prototype.scrollIntoView = () => {}
    element('field-group_id')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    const choices = [...document.querySelectorAll<HTMLElement>('[role="option"]')]
    expect(choices.map((o) => o.textContent?.trim())).toEqual(['Cocody owners'])
    choices[0]!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    element('add-to-group-save')!.click()

    await vi.waitFor(() => expect(element('add-to-group-dialog')).toBeNull())
    expect(lastCall(routes(calls, 'POST /owners/groups/g-1/members'))?.body).toEqual({ owner_ids: ['owner-2'] })
    expect(bodyText()).toContain('1 owner added to Cocody owners.')
    expect(bodyText()).toContain('1 owner was already in Cocody owners.')
  })

  it("counts what the server added when the group's members could not be read", async () => {
    const calls = signedIn({
      'GET /owners/groups/g-1': fail(500, 'internal_error'),
      'POST /owners/groups/g-1/members': ok({ added_count: 1 }),
    })
    const { wrapper } = await mountAt('/en/agency/owners')
    mounted = wrapper
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="owner-row"]')).toHaveLength(2))
    await wrapper.get('[aria-label="Select all owners on this page"]').trigger('click')
    element('bulk-options')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    element('owners-add-to-group')!.click()
    await vi.waitFor(() => expect(element('add-to-group-dialog')).not.toBeNull())
    Element.prototype.scrollIntoView = () => {}
    element('field-group_id')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    document.querySelector<HTMLElement>('[role="option"]')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    element('add-to-group-save')!.click()

    await vi.waitFor(() => expect(element('add-to-group-dialog')).toBeNull())
    expect(lastCall(routes(calls, 'POST /owners/groups/g-1/members'))?.body).toEqual({
      owner_ids: ['owner-1', 'owner-2'],
    })
    expect(bodyText()).toContain('1 owner added to Cocody owners.')
    expect(bodyText()).toContain('1 owner was already in Cocody owners.')
  })

  it('only lets users who may edit owners change groups', async () => {
    signedIn({}, ['owners:read'])
    await open()
    expect(element('groups-create')).toBeNull()
    element('group-open-g-1')!.click()
    await vi.waitFor(() => expect(element('group-members')).not.toBeNull())
    expect(element('group-add-members')).toBeNull()
    expect(element('group-member-remove')).toBeNull()
    expect(element('group-archive')).toBeNull()
  })

  it('speaks French', async () => {
    signedIn()
    await open('/fr/agency/owners?tab=groups')
    expect(element('groups-create')!.textContent).toContain('Créer un groupe')
    expect(element('group-row-g-1')!.textContent).toContain('Manuel')
    expect(element('group-row-g-2')!.textContent).toContain('12 membres')
  })
})
