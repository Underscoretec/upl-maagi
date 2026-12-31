import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import {
  axisMax,
  byDay,
  changeOf,
  daysSince,
  engagementRows,
  inTab,
  portfolioParts,
} from '../features/home/display'
import { authResponse, fail, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const overview = (over: Record<string, unknown> = {}) =>
  ok({
    kpis: { active_owners: 11, managed_properties: 3, occupancy_rate: 25, active_leases: 1 },
    portfolio: { total: 4, rented: 1, vacant: 3, maintenance: 0, reserved: 0 },
    leasing: { active_prospects: 2, leases_expiring_60d: 1 },
    mandates: { by_type: { rental: 2 } },
    to_watch: { urgent_maintenance: 2, new_maintenance: 0 },
    recent_activity: [],
    financial_cycle: {
      rent_collection_rate: 40,
      overdue_accounts: 1,
      transactions_to_reconcile: 0,
    },
    trends: { metrics: { active_owners: { direction: 'up', delta: 1 } } },
    last_updated: '2026-12-30T12:00:00Z',
    ...over,
  })

function signedIn(permissions: string[], handlers: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  const role = {
    name: 'Role',
    slug: 'role',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /reporting/agency-overview': overview(),
    'GET /reporting/kpi-dashboard': ok({}),
    'GET /payment-exceptions': ok({ items: [], currency: 'XOF' }),
    ...handlers,
  })
}

async function open() {
  const { wrapper } = await mountAt('/en/agency')
  await vi.waitFor(
    () => expect(wrapper.find('[data-testid="portfolio-rented"]').exists()).toBe(true),
    {
      timeout: 5000,
    },
  )
  await flushPromises()
  return wrapper
}

describe('dashboard figures', () => {
  it('works the percentage change out from the count change', () => {
    expect(changeOf({ direction: 'up', delta: 1 }, 11)?.value).toBeCloseTo(10)
    expect(changeOf({ direction: 'down', delta: 1 }, 9)?.value).toBeCloseTo(-10)
    expect(changeOf({ direction: 'up', delta: 3 }, 3)).toBeUndefined()
    expect(changeOf(undefined, 3)).toBeUndefined()
    expect(changeOf({ direction: 'up', delta: 2 }, 50, true)?.value).toBe(2)
  })

  it('adds up the portfolio and shows extra rows only above zero', () => {
    const view = portfolioParts({ total: 5, rented: 1, vacant: 2, maintenance: 1, reserved: 0 })
    expect(view.parts.map((p) => [p.id, p.count])).toEqual([
      ['rented', 1],
      ['vacant', 2],
      ['maintenance', 1],
      ['other', 1],
    ])
  })

  it('splits engagements by status and falls back to the per-type counts', () => {
    expect(engagementRows({ tax: { draft: 1, paused: 1, ended: 2 } }, {})[0]?.buckets).toEqual({
      active: 0,
      setup: 2,
      closed: 2,
    })
    expect(engagementRows({}, { rental: 2, tax: 0 }).map((r) => r.type)).toEqual(['rental'])
    expect(axisMax(0)).toBeGreaterThan(0)
    expect(axisMax(38)).toBe(50)
  })

  it('keeps unknown activity under All only and groups it by day', () => {
    const items = [
      { type: 'lease', summary: 'a', at: '2026-12-30T10:00:00' },
      { type: 'mystery', summary: 'b', at: '2026-12-30T09:00:00' },
      { type: 'payment', summary: 'c', at: '2026-12-29T09:00:00' },
    ]
    expect(inTab(items, 'all')).toHaveLength(3)
    expect(inTab(items, 'properties').map((i) => i.summary)).toEqual(['a'])
    expect(byDay(items).map((g) => g.items.length)).toEqual([2, 1])
    expect(daysSince(null)).toBeUndefined()
  })
})

describe('dashboard page', () => {
  it('shows the figures, money and finance links to someone with full access', async () => {
    signedIn(['*:*'], {
      'GET /payment-exceptions': ok({
        items: [
          {
            key: 'payout_held:1',
            kind: 'payout_held',
            payee_name: 'Estate of Nair',
            amount: 0,
            currency: '',
            since: null,
          },
        ],
        currency: 'XOF',
      }),
    })
    const wrapper = await open()
    expect(wrapper.get('[data-testid="kpi-owners"]').text()).toBe('11')
    expect(wrapper.text()).toContain('+10%')
    expect(wrapper.get('[data-testid="collection-rate"]').text()).toBe('40%')
    const row = wrapper.get('[data-testid="watch-item"]').text()
    expect(row).toContain('Estate of Nair')
    expect(row).toContain('Payout held')
    expect(row).not.toContain('waiting')
    expect(wrapper.find('[data-testid="action-recordPayment"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="alerts-card"]').exists()).toBe(false)
  })

  it('shows count alerts and no money without finance access', async () => {
    const calls = signedIn(['owners:read'], {
      'GET /reporting/agency-overview': overview({ financial_cycle: undefined }),
    })
    const wrapper = await open()
    expect(wrapper.get('[data-testid="alert-urgentMaintenance"]').text()).toContain('2')
    expect(wrapper.find('[data-testid="alert-newMaintenance"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="payments-card"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="action-recordPayment"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="action-addOwner"]').exists()).toBe(false)
    expect(calls.some((c) => c.route === 'GET /payment-exceptions')).toBe(false)
  })

  it('shows an error with a retry, not zeros, when the overview fails', async () => {
    signedIn(['*:*'], { 'GET /reporting/agency-overview': fail(500, 'internal') })
    const { wrapper } = await mountAt('/en/agency')
    await vi.waitFor(
      () => expect(wrapper.find('[data-testid="dashboard-retry"]').exists()).toBe(true),
      { timeout: 5000 },
    )
    expect(wrapper.find('[data-testid="kpi-owners"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="quick-actions"]').exists()).toBe(true)
  })

  it('says so, with a retry, when the engagement split fails', async () => {
    let answers = 0
    signedIn(['*:*'], {
      'GET /reporting/kpi-dashboard': () => (++answers === 1 ? fail(500, 'internal') : ok({})),
    })
    const wrapper = await open()
    const card = () => wrapper.get('[data-testid="engagements-card"]')
    await vi.waitFor(() =>
      expect(card().find('[data-testid="dashboard-retry"]').exists()).toBe(true),
    )
    // The per-type counts from the overview stay on screen.
    expect(card().find('[data-testid="engagement-rental"]').exists()).toBe(true)
    await card().get('[data-testid="dashboard-retry"]').trigger('click')
    await vi.waitFor(() =>
      expect(card().find('[data-testid="dashboard-retry"]').exists()).toBe(false),
    )
  })

  it('calls activity from earlier today "today", late in the day too', async () => {
    vi.useFakeTimers({ toFake: ['Date'], now: new Date(2026, 11, 30, 23, 0) })
    try {
      const at = new Date(2026, 11, 30, 22, 0).toISOString()
      signedIn(['*:*'], {
        'GET /reporting/agency-overview': overview({
          recent_activity: [{ type: 'payment', summary: 'Rent received', at }],
        }),
      })
      const wrapper = await open()
      const text = wrapper.get('[data-testid="activity-card"]').text()
      expect(text).toContain('today')
      expect(text).not.toContain('yesterday')
    } finally {
      vi.useRealTimers()
    }
  })
})
