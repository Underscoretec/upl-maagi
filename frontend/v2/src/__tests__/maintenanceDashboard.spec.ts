import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { focusManager } from '@tanstack/vue-query'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.useRealTimers()
  focusManager.setFocused(undefined)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const PATH = '/en/agency/operations/maintenance'

const STATS = { pending_requests: 3, in_progress_requests: 2, completed_this_month: 1 }
const dashboard = (categories: unknown = [], quick_stats: unknown = STATS) =>
  ok({ category_breakdown: categories, quick_stats })
const kpis = (over: Record<string, unknown> = {}) =>
  ok({ pending_requests: 7, emergency_requests: 0, overdue_items: 0, completion_rate: 25, ...over })

const request = (id: string, over: Record<string, unknown> = {}) => ({
  id,
  title: `Request ${id}`,
  category: 'plumbing',
  status: 'submitted',
  requested_at: new Date(Date.now() - 5 * 60_000).toISOString(),
  ...over,
})
const recent = (items: unknown[], total = items.length) =>
  ok({ items, total, page_size: 20, total_pages: 1 })
const withRecent = (
  rows: (query: Record<string, string>) => ReturnType<typeof ok>,
): Parameters<typeof mockApi>[0] => ({
  'GET /maintenance/requests': (_body, _init, query) => rows(query),
})

function signedIn(handlers: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
    'GET /maintenance/dashboard': dashboard(),
    'GET /maintenance/analytics/kpis': kpis(),
    'GET /maintenance/requests': recent([]),
    ...handlers,
  })
}

type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']
const shown = async (wrapper: Wrapper, id: string) => {
  // The first visit loads the page's code, which can take longer than the default second.
  await vi.waitFor(() => expect(wrapper.find(`[data-testid="${id}"]`).exists()).toBe(true), {
    timeout: 5000,
  })
  await flushPromises()
}
const value = (wrapper: Wrapper, id: string) =>
  wrapper.get(`[data-testid="maintenance-${id}"]`).text()
const loaded = (wrapper: Wrapper) => shown(wrapper, 'maintenance-pending')

describe('maintenance dashboard', () => {
  it('shows the four KPIs', async () => {
    signedIn({
      'GET /maintenance/analytics/kpis': kpis({ emergency_requests: 1, overdue_items: 2 }),
    })
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    expect(router.currentRoute.value.name).toBe('agency.maintenance')
    expect(value(wrapper, 'pending')).toBe('7')
    expect(value(wrapper, 'emergency')).toBe('1')
    expect(value(wrapper, 'overdue')).toBe('2')
    expect(value(wrapper, 'completionRate')).toBe('25%')
    for (const label of [
      'Pending Requests',
      'Emergency Requests',
      'Overdue Items',
      'Completion Rate',
    ]) {
      expect(wrapper.text()).toContain(label)
    }
  })

  it.each([
    ['no figures', ok({})],
    ['a figure that is not a count', kpis({ pending_requests: null })],
    ['a rate over 100', kpis({ completion_rate: 250 })],
  ])('treats a response with %s as an error, not zeros', async (_, reply) => {
    signedIn({ 'GET /maintenance/analytics/kpis': reply })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'maintenance-error')
    expect(wrapper.text()).toContain('could not be loaded')
    expect(wrapper.find('[data-testid="maintenance-stats"]').exists()).toBe(false)
  })

  it('retries after a failure', async () => {
    let failing = true
    signedIn({
      'GET /maintenance/analytics/kpis': () => (failing ? fail(500, 'internal') : kpis()),
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'maintenance-error')
    failing = false
    await wrapper.get('[data-testid="maintenance-retry"]').trigger('click')
    await loaded(wrapper)
    expect(value(wrapper, 'pending')).toBe('7')
    expect(wrapper.find('[data-testid="maintenance-error"]').exists()).toBe(false)
  })

  it('offers no retry when access is refused', async () => {
    signedIn({ 'GET /maintenance/analytics/kpis': fail(403, 'forbidden') })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'maintenance-error')
    expect(wrapper.text()).toContain('do not have access')
    expect(wrapper.find('[data-testid="maintenance-retry"]').exists()).toBe(false)
  })

  it('keeps the last figures when a refresh fails', async () => {
    let failing = false
    signedIn({
      'GET /maintenance/analytics/kpis': () => (failing ? fail(500, 'internal') : kpis()),
    })
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    failing = true
    await wrapper.get('[data-testid="maintenance-refresh"]').trigger('click')
    await shown(wrapper, 'maintenance-error')
    expect(value(wrapper, 'pending')).toBe('7')
    expect(wrapper.text()).toContain('from the last successful load')
  })

  it('reads in French', async () => {
    signedIn()
    const { wrapper } = await mountAt('/fr/agency/operations/maintenance')
    await loaded(wrapper)
    expect(wrapper.text()).toContain('Demandes en attente')
  })
})

const find = (wrapper: Wrapper, id: string) => wrapper.find(`[data-testid="${id}"]`)

describe('maintenance shortcuts and categories', () => {
  it('counts on the shortcuts, with no banners repeating the cards', async () => {
    signedIn({
      'GET /maintenance/analytics/kpis': kpis({
        pending_requests: 4,
        emergency_requests: 1,
        overdue_items: 2,
      }),
    })
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    expect(find(wrapper, 'maintenance-action-emergencies').text()).toContain('1')
    expect(find(wrapper, 'maintenance-action-overdue').text()).toContain('2')
    expect(find(wrapper, 'maintenance-action-approvals').text()).toContain('4')
    expect(wrapper.text()).not.toContain('requiring immediate attention')
    expect(wrapper.text()).toContain('No data available')
  })

  it('shows its own error when the categories fail, and keeps the figures', async () => {
    let failing = true
    signedIn({
      'GET /maintenance/dashboard': () => (failing ? fail(500, 'internal') : dashboard()),
    })
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    await shown(wrapper, 'maintenance-categories-error')
    expect(value(wrapper, 'pending')).toBe('7')
    expect(wrapper.text()).not.toContain('No data available')
    failing = false
    await wrapper.get('[data-testid="maintenance-categories-retry"]').trigger('click')
    await vi.waitFor(() =>
      expect(find(wrapper, 'maintenance-categories-error').exists()).toBe(false),
    )
  })

  it('lists categories, largest first, filling in and clamping percentages', async () => {
    signedIn({
      'GET /maintenance/dashboard': dashboard([
        { category: 'pest_control', count: 1 },
        { category: 'plumbing', count: 3, percentage: 250 },
        { count: 9 },
      ]),
    })
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    const rows = wrapper.findAll('[data-testid="maintenance-category"]').map((r) => r.text())
    expect(rows).toHaveLength(2)
    expect(rows[0]).toMatch(/Plumbing.*3.*100%/)
    expect(rows[1]).toMatch(/Pest control.*1.*25%/)
  })

  it('does not call unreadable categories "no data"', async () => {
    signedIn({ 'GET /maintenance/dashboard': dashboard([{ name: 'x' }]) })
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    expect(find(wrapper, 'maintenance-categories').text()).toContain('could not be read')
    expect(wrapper.text()).not.toContain('No data available')
  })
})

const rows = (wrapper: Wrapper) =>
  wrapper.findAll('[data-testid="maintenance-activity-row"]').map((row) => row.text())
const recentCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'GET /maintenance/requests' && c.query.page_size !== '1')

describe('maintenance recent requests', () => {
  it('shows the newest requests as text, each opening its page', async () => {
    const calls = signedIn(
      withRecent(() =>
        recent([
          request('r-1', {
            title: '<b>Leak</b>',
            property_name: 'Maple Heights',
            contact_info: { name: 'Awa Koné' },
          }),
        ]),
      ),
    )
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'maintenance-activity-row')
    for (const part of [
      'Awa Koné',
      '<b>Leak</b>',
      'Maple Heights',
      'Plumbing',
      'Submitted',
      '5m ago',
    ]) {
      expect(rows(wrapper)[0]).toContain(part)
    }
    expect(wrapper.get('[data-testid="maintenance-activity-row"] a').attributes('href')).toContain(
      '/operations/maintenance/requests/r-1',
    )
    expect(recentCalls(calls)[0]!.query).toMatchObject({ page_size: '5', sortOrder: 'desc' })
  })

  it('filters by category from its tabs', async () => {
    const calls = signedIn({
      'GET /maintenance/dashboard': dashboard([{ category: 'electrical', count: 1 }]),
      ...withRecent((query) => recent(query.category ? [] : [request('r-1')])),
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'maintenance-activity-tab-electrical')
    await wrapper.get('[data-testid="maintenance-activity-tab-electrical"]').trigger('click')
    await vi.waitFor(() =>
      expect(find(wrapper, 'maintenance-activity').text()).toContain(
        'No requests in this category',
      ),
    )
    expect(router.currentRoute.value.query.activity).toBe('electrical')
    const sent = recentCalls(calls)
    expect(sent[sent.length - 1]!.query.category).toBe('electrical')
  })

  it('loads five more at a time', async () => {
    const calls = signedIn(
      withRecent((query) =>
        recent(
          Array.from({ length: Math.min(7, Number(query.page_size)) }, (_, n) => request(`r-${n}`)),
          7,
        ),
      ),
    )
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'maintenance-activity-row')
    expect(rows(wrapper)).toHaveLength(5)
    await wrapper.get('[data-testid="maintenance-activity-more"]').trigger('click')
    await vi.waitFor(() => expect(rows(wrapper)).toHaveLength(7))
    expect(recentCalls(calls)[recentCalls(calls).length - 1]!.query.page_size).toBe('10')
    expect(find(wrapper, 'maintenance-activity-more').exists()).toBe(false)
  })

  it('shows its own error with a retry, and leaves the rest of the page', async () => {
    let failing = true
    signedIn(withRecent(() => (failing ? fail(500, 'internal') : recent([request('r-1')]))))
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    await shown(wrapper, 'maintenance-activity-error')
    expect(value(wrapper, 'pending')).toBe('7')
    expect(find(wrapper, 'maintenance-activity').text()).not.toContain('No recent activity')
    failing = false
    await wrapper.get('[data-testid="maintenance-activity-retry"]').trigger('click')
    await shown(wrapper, 'maintenance-activity-row')
    expect(find(wrapper, 'maintenance-activity-error').exists()).toBe(false)
  })
})

const ENDPOINTS = ['/maintenance/dashboard', '/maintenance/analytics/kpis', '/maintenance/requests']
/** How often each of the three was asked for. */
// Of /maintenance/requests, only the recent list: the counts are one row each.
const asked = (calls: ReturnType<typeof mockApi>) =>
  ENDPOINTS.map(
    (path) => calls.filter((c) => c.route === `GET ${path}` && c.query.page_size !== '1').length,
  )
const minute = async () => {
  await vi.advanceTimersByTimeAsync(60_000)
  await flushPromises()
}

describe('maintenance refresh', () => {
  beforeEach(() => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    focusManager.setFocused(true)
  })

  it('refreshes all three every minute, but not while the tab is hidden', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    expect(asked(calls)).toEqual([1, 1, 1])
    await minute()
    expect(asked(calls)).toEqual([2, 2, 2])

    focusManager.setFocused(false)
    await minute()
    expect(asked(calls)).toEqual([2, 2, 2])

    // Coming back asks at once.
    focusManager.setFocused(true)
    await flushPromises()
    expect(asked(calls)).toEqual([3, 3, 3])
  })

  it('refreshes all three from the button, which waits its turn', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    const button = wrapper.get('[data-testid="maintenance-refresh"]')
    await button.trigger('click')
    expect(button.attributes('disabled')).toBeDefined()
    await flushPromises()
    await vi.waitFor(() => expect(button.attributes('disabled')).toBeUndefined())
    expect(asked(calls)).toEqual([2, 2, 2])
  })

  it('keeps a failure on screen while it tries again, then clears it', async () => {
    let failing = true
    signedIn(withRecent(() => (failing ? fail(500, 'internal') : recent([]))))
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'maintenance-activity-error')

    await wrapper.get('[data-testid="maintenance-refresh"]').trigger('click')
    // While the request is out, the message stays and no placeholder comes back.
    expect(find(wrapper, 'maintenance-activity-error').exists()).toBe(true)
    expect(find(wrapper, 'maintenance-activity').find('[aria-busy="true"]').exists()).toBe(false)
    await flushPromises()
    expect(find(wrapper, 'maintenance-activity-error').exists()).toBe(true)

    failing = false
    await minute()
    expect(find(wrapper, 'maintenance-activity-error').exists()).toBe(false)
    expect(find(wrapper, 'maintenance-activity').text()).toContain('No recent activity')
  })

  it('does not keep asking for what was refused', async () => {
    const calls = signedIn({ 'GET /maintenance/analytics/kpis': fail(403, 'forbidden') })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'maintenance-error')
    await minute()
    focusManager.setFocused(false)
    focusManager.setFocused(true)
    await flushPromises()
    expect(asked(calls)[1]).toBe(1)
    expect(asked(calls)[2]).toBeGreaterThan(1)
  })
})

describe('maintenance live updates', () => {
  it('asks once after a burst of events, and says Live only while connected', async () => {
    const calls = signedIn()
    let server: ReadableStreamDefaultController<Uint8Array> | null = null
    const rest = globalThis.fetch
    vi.stubGlobal('fetch', ((input, init) => {
      if (!String(input).includes('/realtime/sse/maintenance')) return rest(input, init)
      const body = new ReadableStream<Uint8Array>({ start: (c) => void (server = c) })
      return Promise.resolve(new Response(body, { status: 200 }))
    }) as typeof fetch)
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    await shown(wrapper, 'maintenance-live')
    expect(asked(calls)).toEqual([1, 1, 1])

    const send = (name: string) =>
      server!.enqueue(new TextEncoder().encode(`event: ${name}\ndata: {}\n\n`))
    send('heartbeat')
    send('maintenance_update')
    send('maintenance_update')
    await vi.waitFor(() => expect(asked(calls)).toEqual([2, 2, 2]), { timeout: 3000 })

    server!.close()
    await vi.waitFor(() => expect(find(wrapper, 'maintenance-live').exists()).toBe(false))
  })

  it('does not say Live when the stream is refused', async () => {
    signedIn()
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    expect(find(wrapper, 'maintenance-live').exists()).toBe(false)
  })
})

describe('maintenance status card and shortcuts', () => {
  it.each([
    ['this month', { average_rating: 4.25 }, { average_rating: 3 }, /4\.3/],
    ['the year when the month has none', { average_rating: 0 }, { average_rating: 3 }, /3\.0/],
    ['N/A without any', { average_rating: 0 }, null, /N\/A/],
  ])('shows the satisfaction rating of %s', async (_, month, year, expected) => {
    signedIn({
      'GET /maintenance/dashboard': ok({
        category_breakdown: [],
        quick_stats: STATS,
        current_month: { metrics: month },
        year_to_date: { metrics: year },
      }),
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'maintenance-rating')
    expect(value(wrapper, 'rating')).toMatch(expected)
  })

  it('takes the statuses from the dashboard, with one call for the requests', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'maintenance-status-pending')
    const part = (id: string) => wrapper.get(`[data-testid="maintenance-status-${id}"]`)
    expect(part('pending').text()).toContain('3')
    expect(part('inProgress').text()).toContain('2')
    expect(part('completedThisMonth').text()).toContain('1')
    expect(part('total').text()).toBe('6')
    expect(part('share').text()).toBe('25%')
    expect(part('pending').get('a').attributes('href')).toContain('status=submitted')
    expect(calls.filter((c) => c.route === 'GET /maintenance/requests')).toHaveLength(1)
    expect(calls.filter((c) => c.route === 'GET /maintenance/dashboard')).toHaveLength(1)
  })

  it('does not pass missing figures for zero, and leaves the rest', async () => {
    signedIn({
      'GET /maintenance/dashboard': dashboard([{ category: 'plumbing', count: 2 }], null),
    })
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    await shown(wrapper, 'maintenance-status-error')
    expect(wrapper.find('[data-testid="maintenance-status-total"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('Plumbing')
    expect(value(wrapper, 'pending')).toBe('7')
  })

  it('links the shortcuts to the filtered list', async () => {
    signedIn()
    const { wrapper } = await mountAt(PATH)
    await loaded(wrapper)
    const href = (id: string) =>
      wrapper.get(`[data-testid="maintenance-action-${id}"] a`).attributes('href')
    expect(href('emergencies')).toContain('priority=emergency')
    expect(href('approvals')).toContain('status=submitted')
    expect(href('overdue')).toContain('overdue=true')
    expect(href('contractors')).toBe('/en/agency/operations/maintenance/contractors')
  })
})
