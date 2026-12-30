import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const PATH = '/en/agency/operations/moves'

const move = (over: Record<string, unknown> = {}) => ({
  id: 'm-1',
  direction: 'move_out',
  status: 'scheduled',
  scheduled_at: '2026-12-15T00:00:00Z',
  renter_name: '<b>Maya Patel</b>',
  renter_salutation: 'mrs',
  property_title: 'Cedar Court',
  ...over,
})
const page = (items: unknown[] | null, total = items?.length ?? 0) =>
  ok({ items, total, page: 1, page_size: 20 })
const FIGURES = {
  scheduled_move_ins: 4,
  scheduled_move_outs: 1,
  in_progress: 0,
  completed_recent: 2,
  overdue: 3,
}

function signedIn(
  handlers: Parameters<typeof mockApi>[0] = {},
  permissions = ['move:view', 'move:manage'],
) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  const role = {
    name: 'Property Manager',
    slug: 'property_manager',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /move-events': page([move()]),
    'GET /move-events/summary': ok(FIGURES),
    ...handlers,
  })
}

type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']
const find = (wrapper: Wrapper, id: string) => wrapper.find(`[data-testid="${id}"]`)
const shown = async (wrapper: Wrapper, id: string) => {
  // The first visit loads the page's code, which can take longer than the default second.
  await vi.waitFor(() => expect(find(wrapper, id).exists()).toBe(true), { timeout: 5000 })
  await flushPromises()
}

describe('move-ins and move-outs list', () => {
  it('shows each handover as text, with the figures', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'move-row')
    const row = find(wrapper, 'move-row').text()
    for (const part of ['Move-out', '<b>Maya Patel</b>', 'Cedar Court', 'Scheduled']) {
      expect(row).toContain(part)
    }
    expect(row).toContain('Dec 15, 2026')
    expect(find(wrapper, 'move-count-moveIns').text()).toBe('4')
    expect(find(wrapper, 'move-count-overdue').text()).toBe('3')
    expect(find(wrapper, 'move-show-overdue').exists()).toBe(false)
    expect(calls.find((c) => c.route === 'GET /move-events')!.query).toEqual({
      page: '1',
      page_size: '20',
    })
  })

  it('filters by direction and status in the address, ignoring unknown values', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?direction=sideways&status=lost&page=-2`)
    await shown(wrapper, 'move-row')
    const last = () => {
      const sent = calls.filter((c) => c.route === 'GET /move-events')
      return sent[sent.length - 1]!.query
    }
    expect(last()).toEqual({ page: '1', page_size: '20' })

    await wrapper.get('[data-testid="moves-direction-move_in"]').trigger('click')
    await vi.waitFor(() => expect(last().direction).toBe('move_in'))
    expect(router.currentRoute.value.query.direction).toBe('move_in')

    await wrapper.get('[data-testid="move-show-completed"]').trigger('click')
    await vi.waitFor(() => expect(last().status).toBe('completed'))
    expect(last().direction).toBeUndefined()
  })

  it('keeps the list when the figures fail, and says so rather than showing zeros', async () => {
    signedIn({ 'GET /move-events/summary': fail(500, 'internal') })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'moves-summary-error')
    await shown(wrapper, 'move-row')
    expect(find(wrapper, 'move-count-moveIns').text()).toBe('—')
  })

  it('tells an empty list from an empty filter', async () => {
    signedIn({ 'GET /move-events': page([]) })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'moves-empty')
    expect(find(wrapper, 'moves-empty').text()).toContain('No handovers yet')
    await router.replace({ query: { status: 'cancelled' } })
    await vi.waitFor(() =>
      expect(find(wrapper, 'moves-empty').text()).toContain('No handovers match these filters'),
    )
  })

  it('offers a retry after a failure, but not when access is refused', async () => {
    signedIn({ 'GET /move-events': fail(500, 'internal') })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'moves-error')
    expect(find(wrapper, 'moves-retry').exists()).toBe(true)
    wrapper.unmount()

    signedIn({ 'GET /move-events': fail(403, 'forbidden') })
    const second = (await mountAt(PATH)).wrapper
    await shown(second, 'moves-error')
    expect(find(second, 'moves-retry').exists()).toBe(false)
  })

  it('does not call an unreadable answer an empty list, and fills in what is missing', async () => {
    signedIn({ 'GET /move-events': page([{}]) })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'moves-error')
    wrapper.unmount()

    signedIn({
      'GET /move-events': page([
        move({ renter_name: '', property_title: '', scheduled_at: '0001-01-01T00:00:00Z' }),
      ]),
    })
    const second = (await mountAt(PATH)).wrapper
    await shown(second, 'move-row')
    expect(find(second, 'move-row').text()).toContain('Unknown renter')
    expect(find(second, 'move-row').text()).toContain('—')
  })

  it('shows only the buttons the user may use', async () => {
    signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'move-row')
    const view = () => find(wrapper, 'moves-view').text()
    expect(view()).toContain('Schedule a handover')
    expect(view()).not.toContain('Configure checklist')
  })

  it('stays closed without move:view', async () => {
    const calls = signedIn({}, [])
    const { wrapper } = await mountAt(PATH)
    await flushPromises()
    expect(find(wrapper, 'moves-view').exists()).toBe(false)
    expect(calls.some((c) => c.route === 'GET /move-events')).toBe(false)
  })
})

describe('scheduling a handover', () => {
  const lease = {
    id: 'l-1',
    lease_number: 'LSE-1',
    renter_id: 'r-1',
    renter_name: 'Awa Koné',
    property_name: 'Cedar Court',
    unit_number: '2B',
  }
  const element = (id: string) => document.body.querySelector<HTMLElement>(`[data-testid="${id}"]`)
  const present = (id: string) =>
    vi.waitFor(() => expect(element(id)).not.toBeNull(), { timeout: 5000 })
  const sent = (calls: ReturnType<typeof mockApi>) =>
    calls.filter((c) => c.route === 'POST /move-events')

  async function open(
    handlers: Parameters<typeof mockApi>[0] = {},
    permissions = ['move:view', 'move:manage', 'leases:read'],
  ) {
    const calls = signedIn(
      {
        'GET /leases': ok({ items: [lease], total: 1, page: 1, page_size: 20, total_pages: 1 }),
        'POST /move-events': ok({ id: 'm-2' }),
        ...handlers,
      },
      permissions,
    )
    const { wrapper } = await mountAt(PATH)
    mounted = wrapper
    await shown(wrapper, 'move-row')
    await wrapper.get('[data-testid="moves-schedule"]').trigger('click')
    await present('schedule-dialog')
    return { calls, wrapper }
  }
  const submit = async () => {
    element('schedule-submit')!.click()
    await flushPromises()
  }
  async function chooseLease() {
    element('move-lease')!.click()
    await present('picker-option')
    element('picker-option')!.click()
    await flushPromises()
  }

  let mounted: Wrapper | undefined
  afterEach(() => {
    mounted?.unmount()
    mounted = undefined
  })

  it('needs a lease', async () => {
    const { calls } = await open()
    await submit()
    await vi.waitFor(() => expect(document.body.textContent).toContain('Choose a lease.'))
    expect(sent(calls)).toHaveLength(0)
  })

  it('sends the lease and direction, no date when none is chosen, and closes', async () => {
    const { calls } = await open()
    await chooseLease()
    expect(element('move-lease')!.textContent).toContain('Awa Koné — Cedar Court · 2B')
    await submit()
    await vi.waitFor(() => expect(element('schedule-dialog')).toBeNull())
    expect(sent(calls).map((c) => c.body)).toEqual([{ lease_id: 'l-1', direction: 'move_in' }])
    // The list and figures are asked again.
    await vi.waitFor(() =>
      expect(calls.filter((c) => c.route === 'GET /move-events/summary').length).toBe(2),
    )
  })

  it('stays open with the reason when the server refuses', async () => {
    await open({ 'POST /move-events': fail(400, 'validation') })
    await chooseLease()
    await submit()
    await present('schedule-error')
    expect(element('schedule-error')!.textContent).toContain('did not accept')
    expect(element('schedule-dialog')).not.toBeNull()
  })

  it('says why when leases cannot be read, and sends nothing', async () => {
    const { calls } = await open({}, ['move:view', 'move:manage'])
    expect(element('move-lease-forbidden')).not.toBeNull()
    await submit()
    expect(sent(calls)).toHaveLength(0)
    expect(calls.some((c) => c.route === 'GET /leases')).toBe(false)
  })
})
