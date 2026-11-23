/**
 * OverviewView — Home UI workstream, Slice 1 unit tests
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { ref } from 'vue'
import enHome from '@/locales/enhanced/en/home.json'
import type { AgencyOverviewResponse } from '@/services/reportingApi'

const mockOverview: AgencyOverviewResponse = {
  kpis: {
    active_owners: 91,
    managed_properties: 130,
    occupancy_rate: 83.2,
    active_leases: 298,
  },
  portfolio: { total: 140, rented: 107, vacant: 23, maintenance: 6, reserved: 0, available_soon: 6 },
  leasing: {
    active_prospects: 12,
    viewings_this_week: 5,
    applications_under_review: 4,
    planned_move_ins: 2,
    leases_expiring_60d: 6,
  },
  mandates: {
    by_type: { rental: 104, sales: 21, tax: 33 },
    expiring_soon: 7,
  },
  to_watch: {
    urgent_maintenance: 2,
    new_maintenance: 4,
    owner_decisions_pending: 3,
    leases_expiring: 6,
    statements_not_distributed: 1,
  },
  recent_activity: [
    { type: 'move_in', summary: 'Tenant move-in — Apt A101', at: '2026-09-08T10:00:00Z' },
  ],
  financial_cycle: {
    rent_collection_rate: 75,
    overdue_accounts: 11,
    transactions_to_reconcile: 7,
  },
  trends: {
    baseline_date: '2026-08-09',
    metrics: {
      active_owners: { direction: 'up', delta: 4 },
      managed_properties: { direction: 'flat', delta: 0 },
      occupancy_rate: { direction: 'down', delta: -1.4 },
      active_leases: { direction: 'up', delta: 12 },
    },
  },
  last_updated: '2026-09-08T12:00:00Z',
}

// KPI-dashboard feeds the engagement type×status bars. Totals match the
// overview's by_type (104/21/33) so the Engagements card totals stay stable.
const mockKpiDashboard = {
  owner_count: 91, active_owner_count: 91, inactive_owner_count: 0,
  property_count: 130, properties_with_leases: 0, properties_vacant: 0,
  renter_count: 0, maintenance_count: { submitted: 0, in_progress: 0, completed: 0 },
  revenue: { amount: 0, currency: 'XOF' },
  engagement_stats: {
    total: 158, by_status: {}, by_type: { rental: 104, sales: 21, tax: 33 },
    by_type_and_status: {
      rental: { active: 70, draft: 20, closed: 14 },
      sales: { active: 12, draft: 5, closed: 4 },
      tax: { active: 20, draft: 8, closed: 5 },
    },
    expiring_soon: 7, drafts_count: 33,
  },
  last_updated: '2026-09-08T12:00:00Z',
} as unknown as import('@/services/reportingApi').KPIDashboardResponse

vi.mock('@/services/reportingApi', () => ({
  reportingApi: {
    getAgencyOverview: vi.fn(),
    getKPIDashboard: vi.fn(),
  },
}))

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: vi.fn(() => ({ hasPermission: () => true })),
}))

vi.mock('@/composables/useDashboardRealtimeKPIs.v2', () => ({
  useDashboardRealtimeKPIs: vi.fn(() => ({
    isConnected: ref(false),
    ownerCount: ref(0),
    propertyCount: ref(0),
    renterCount: ref(0),
    maintenanceCounts: ref({ submitted: 0, in_progress: 0, completed: 0 }),
    monthlyRevenue: ref({ amount: 0, currency: 'XOF' }),
    leaseStats: ref({
      totalLeases: 0,
      activeLeases: 0,
      draftLeases: 0,
      expiringLeases: 0,
      expiredLeases: 0,
      terminatedLeases: 0,
      totalMonthlyRent: 0,
      averageRent: 0,
      occupancyRate: 0,
      renewalRate: 0,
    }),
    connect: vi.fn(),
    disconnect: vi.fn(),
  })),
}))

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: { home: enHome },
  },
})

// PermissionGuard depends on the app's user-context store; stub it as a
// passthrough so these tests focus on OverviewView's own data wiring rather
// than re-testing permission gating (covered by PermissionGuard's own tests).
const mountOptions = {
  global: {
    plugins: [i18n],
    stubs: {
      PermissionGuard: { template: '<div><slot /></div>' },
      // No router installed in these unit tests — render links as anchors so
      // drill-down targets don't need a full router. Keyed by both names since
      // the view uses both <router-link> and <component :is="'router-link'">.
      RouterLink: { props: ['to'], template: '<a><slot /></a>' },
      'router-link': { props: ['to'], template: '<a><slot /></a>' },
    },
  },
}

describe('OverviewView', () => {
  beforeEach(async () => {
    vi.clearAllMocks()
    const { reportingApi } = await import('@/services/reportingApi')
    ;(reportingApi.getAgencyOverview as ReturnType<typeof vi.fn>).mockResolvedValue(mockOverview)
    ;(reportingApi.getKPIDashboard as ReturnType<typeof vi.fn>).mockResolvedValue(mockKpiDashboard)
  })

  it('shows a loading state before the overview resolves', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    expect(wrapper.text()).toContain('Loading overview')
  })

  it('renders the 4 KPI tiles after load', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    expect(wrapper.text()).toContain('Active owners')
    expect(wrapper.text()).toContain('91')
    expect(wrapper.text()).toContain('Managed properties')
    expect(wrapper.text()).toContain('130')
    expect(wrapper.text()).toContain('Occupancy rate')
    expect(wrapper.text()).toContain('83.2%')
    expect(wrapper.text()).toContain('Active leases')
    expect(wrapper.text()).toContain('298')
  })

  it('renders the Engagements-by-type block as per-type totals + status legend', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    const mandatesCard = wrapper.find('[data-testid="mandates-card"]')
    expect(mandatesCard.exists()).toBe(true)
    // per-type totals (from the kpi-dashboard by_type_and_status matrix)
    expect(mandatesCard.text()).toContain('104')
    expect(mandatesCard.text()).toContain('21')
    expect(mandatesCard.text()).toContain('33')
    // status legend buckets
    expect(mandatesCard.text()).toContain('Active')
    expect(mandatesCard.text()).toContain('In setup')
  })

  it('renders the Portfolio and Leasing pipeline blocks', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    expect(wrapper.text()).toContain('Portfolio')
    expect(wrapper.text()).toContain('107')
    expect(wrapper.text()).toContain('Leasing & commitments')
    expect(wrapper.find('[data-testid="leasing-card"]').text()).toContain('Applications')
  })

  it('surfaces Reserved as its own portfolio bucket when > 0', async () => {
    const { reportingApi } = await import('@/services/reportingApi')
    ;(reportingApi.getAgencyOverview as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ...mockOverview,
      portfolio: { total: 140, rented: 100, vacant: 20, maintenance: 6, reserved: 14, available_soon: 6 },
    })
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    const portfolio = wrapper.find('[data-testid="portfolio-card"]')
    expect(portfolio.text()).toContain('Reserved')
    expect(portfolio.text()).toContain('14')
  })

  it('renders the financial cycle block when the guard allows it through', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    const financialCard = wrapper.find('[data-testid="financial-cycle-card"]')
    expect(financialCard.exists()).toBe(true)
    expect(financialCard.text()).toContain('75.0%')
    expect(financialCard.text()).toContain('11')
  })

  it('renders recent activity items', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    expect(wrapper.text()).toContain('Tenant move-in — Apt A101')
  })

  it('caps the recent-activity feed in a scrollable container', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    const scroll = wrapper.find('[data-testid="recent-activity-scroll"]')
    expect(scroll.exists()).toBe(true)
    expect(scroll.classes()).toContain('overflow-y-auto')
    expect(scroll.classes()).toContain('max-h-[17.5rem]') // five h-14 rows
  })

  it('renders KPI trend markers when trends are present', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    // count deltas render signed ("+4 this month"); occupancy renders in points
    expect(wrapper.text()).toContain('+4')
    expect(wrapper.text()).toContain('+12')
    expect(wrapper.text()).toContain('-1.4 pp')
  })

  it('omits trend markers when the response has no trends (no baseline yet)', async () => {
    const { reportingApi } = await import('@/services/reportingApi')
    const { trends: _omit, ...noTrends } = mockOverview
    ;(reportingApi.getAgencyOverview as ReturnType<typeof vi.fn>).mockResolvedValueOnce(noTrends)

    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    expect(wrapper.text()).not.toContain('this month')
  })

  it('renders the "To watch" card from to_watch + overdue', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    const card = wrapper.find('[data-testid="to-watch-card"]')
    expect(card.exists()).toBe(true)
    expect(card.text()).toContain('To watch')
    // to_watch items (all > 0 in the mock) render as rows
    expect(wrapper.find('[data-testid="to-watch-urgent-maintenance"]').text()).toContain('Urgent maintenance')
    expect(wrapper.find('[data-testid="to-watch-urgent-maintenance"]').text()).toContain('2')
    expect(wrapper.find('[data-testid="to-watch-new-maintenance"]').text()).toContain('New maintenance requests')
    expect(wrapper.find('[data-testid="to-watch-new-maintenance"]').text()).toContain('4')
    expect(wrapper.find('[data-testid="to-watch-leases-expiring"]').exists()).toBe(true)
    // overdue accounts row appears because financial:view is granted
    expect(wrapper.find('[data-testid="to-watch-overdue-accounts"]').exists()).toBe(true)
  })

  it('limits "To watch" to the five most important notices, most pressing first', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    // Six notices are > 0 in the mock; the least pressing (statements) is left out,
    // and units available is not a notice at all.
    const rows = wrapper.findAll('[data-testid^="to-watch-"]').filter((r) => r.attributes('data-testid') !== 'to-watch-card')
    expect(rows.map((r) => r.attributes('data-testid'))).toEqual([
      'to-watch-overdue-accounts',
      'to-watch-urgent-maintenance',
      'to-watch-new-maintenance',
      'to-watch-owner-decisions',
      'to-watch-leases-expiring',
    ])
  })

  it('shows the caught-up state when nothing needs attention', async () => {
    const { reportingApi } = await import('@/services/reportingApi')
    ;(reportingApi.getAgencyOverview as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ...mockOverview,
      portfolio: { ...mockOverview.portfolio, vacant: 0 },
      leasing: { ...mockOverview.leasing, leases_expiring_60d: 0 },
      to_watch: { urgent_maintenance: 0, new_maintenance: 0, owner_decisions_pending: 0, leases_expiring: 0, statements_not_distributed: 0 },
      financial_cycle: { rent_collection_rate: 100, overdue_accounts: 0, transactions_to_reconcile: 0 },
    })

    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    expect(wrapper.find('[data-testid="to-watch-card"]').text()).toContain("You're all caught up")
    expect(wrapper.find('[data-testid="to-watch-urgent-maintenance"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="to-watch-new-maintenance"]').exists()).toBe(false)
  })

  it('words new maintenance requests in recent activity and keeps other summaries', async () => {
    const { reportingApi } = await import('@/services/reportingApi')
    ;(reportingApi.getAgencyOverview as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ...mockOverview,
      recent_activity: [
        { type: 'maintenance', summary: 'fallback', at: '2026-09-09T10:00:00Z', code: 'maintenance_request_created', params: { requester: 'Jean Dupont', title: 'Leaking tap', unit: '204', property: 'Résidence Plateau' } },
        { type: 'maintenance', summary: 'fallback', at: '2026-09-09T09:00:00Z', code: 'maintenance_request_created', params: { requester: '', title: 'Broken gate', unit: '', property: 'Résidence Plateau' } },
        { type: 'move_in', summary: 'Tenant move-in — Apt A101', at: '2026-09-08T10:00:00Z' },
      ],
    })

    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    expect(wrapper.text()).toContain('Jean Dupont reported “Leaking tap”, unit 204')
    expect(wrapper.text()).toContain('Someone reported “Broken gate”, Résidence Plateau')
    expect(wrapper.text()).toContain('Tenant move-in — Apt A101')
    expect(wrapper.text()).not.toContain('fallback')
  })

  it('renders the quick-actions card with create shortcuts', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    expect(wrapper.find('[data-testid="quick-actions-card"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="quick-action-new-lease"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="quick-action-add-owner"]').exists()).toBe(true)
  })

  it('surfaces occupied / total unit counts in the portfolio card', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    const units = wrapper.find('[data-testid="kpi-occupancy"]')
    expect(units.exists()).toBe(true)
    // rented 107 of total 140 (from the mock)
    expect(units.text()).toContain('107')
    expect(units.text()).toContain('140')
  })

  it('renders the occupancy donut in the portfolio card', async () => {
    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    const portfolio = wrapper.find('[data-testid="portfolio-card"]')
    expect(portfolio.exists()).toBe(true)
    expect(portfolio.find('svg').exists()).toBe(true)
    // Center shows the authoritative KPI occupancy (83.2% here), not a
    // count-derived percentage, so it matches the Occupancy KPI tile.
    expect(portfolio.text()).toContain('83.2%')
    // legend surfaces Occupied / Vacant / Total (no mingled statuses)
    expect(portfolio.text()).toContain('Occupied units')
    expect(portfolio.text()).toContain('107')
    expect(portfolio.text()).toContain('Total units')
    expect(portfolio.text()).toContain('140')
  })

  it('shows an error state and retries on failure', async () => {
    const { reportingApi } = await import('@/services/reportingApi')
    ;(reportingApi.getAgencyOverview as ReturnType<typeof vi.fn>).mockRejectedValueOnce(new Error('boom'))

    const { default: OverviewView } = await import('../OverviewView.vue')
    const wrapper = mount(OverviewView, mountOptions)
    await flushPromises()

    expect(wrapper.text()).toContain('Unable to load the overview')

    ;(reportingApi.getAgencyOverview as ReturnType<typeof vi.fn>).mockResolvedValueOnce(mockOverview)
    await wrapper.find('button').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Active owners')
  })
})
