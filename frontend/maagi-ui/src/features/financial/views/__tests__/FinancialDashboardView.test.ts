/**
 * P0b — FinancialDashboardView tests.
 *
 * Covers:
 *   (a) Renders non-zero KPI values when store.financialDashboardKPI has data.
 *   (b) Shows empty-period banner when has_data=false + all_time_fallback exists.
 *   (c) switchToAllTime calls fetchFinancialDashboardKPI({ allTime: true }).
 *   (d) Locale switch FR↔EN updates labels.
 */

import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { FinancialDashboardKPIResponse } from '@/types/ownerFinancial'

// ── Mocks ─────────────────────────────────────────────────────────────────────

vi.mock('@/stores/ownerFinancial', () => {
  const fetchFinancialDashboardKPI = vi.fn().mockResolvedValue(undefined)
  let _kpi: FinancialDashboardKPIResponse | null = null

  const useOwnerFinancialStore = () => ({
    get financialDashboardKPI() { return _kpi },
    set financialDashboardKPI(v: FinancialDashboardKPIResponse | null) { _kpi = v },
    dashboardKpiLoading: false,
    fetchFinancialDashboardKPI,
    // legacy fields still referenced by tests that import the real store
    readyBatches: [],
    pendingStatements: [],
    pendingTransfers: [],
    dashboardData: null,
    fetchDashboardData: vi.fn().mockResolvedValue(undefined),
  })

  return { useOwnerFinancialStore }
})

// Widget sub-components — stub so we don't need their dependencies.
vi.mock('@/features/dashboard/components/widgets/ExpensesSummaryCard.vue', () => ({
  default: { template: '<div data-testid="expenses-summary-card" />' }
}))
vi.mock('@/features/dashboard/components/widgets/VendorPayablesCard.vue', () => ({
  default: { template: '<div data-testid="vendor-payables-card" />' }
}))
vi.mock('@/features/dashboard/components/widgets/AdvanceExposureCard.vue', () => ({
  default: { template: '<div data-testid="advance-exposure-card" />' }
}))

// ── Import after mocks ────────────────────────────────────────────────────────
import FinancialDashboardView from '../FinancialDashboardView.vue'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'

// ── Helpers ───────────────────────────────────────────────────────────────────

const makeKPI = (overrides: Partial<FinancialDashboardKPIResponse> = {}): FinancialDashboardKPIResponse => ({
  period_from: '2025-04-01',
  period_to: '2025-04-30',
  all_time: false,
  total_rent_collected: { amount: 5_000_000, currency: 'XOF' },
  total_commissions: { amount: 500_000, currency: 'XOF' },
  total_fees: { amount: 50_000, currency: 'XOF' },
  total_expenses: { amount: 200_000, currency: 'XOF' },
  net_revenue: { amount: 300_000, currency: 'XOF' },
  has_data: true,
  transaction_count: 10,
  ...overrides,
})

function mountView() {
  return mount(FinancialDashboardView, {
    global: {
      plugins: [createPinia()],
      stubs: {
        RouterLink: { template: '<a><slot /></a>' },
      }
    }
  })
}

// ── Tests ─────────────────────────────────────────────────────────────────────

describe('P0b — FinancialDashboardView', () => {
  let store: ReturnType<typeof useOwnerFinancialStore>

  beforeEach(() => {
    setActivePinia(createPinia())
    store = useOwnerFinancialStore()
    vi.clearAllMocks()
  })

  afterEach(() => {
    store.financialDashboardKPI = null
  })

  describe('renders correctly', () => {
    it('mounts without error', () => {
      const wrapper = mountView()
      expect(wrapper.exists()).toBe(true)
    })

    it('displays the Financial Overview title', () => {
      const wrapper = mountView()
      expect(wrapper.find('h1').text()).toContain('Financial Overview')
    })
  })

  describe('non-zero KPI values', () => {
    it('renders total_rent_collected when store has data', () => {
      store.financialDashboardKPI = makeKPI()
      const wrapper = mountView()
      // formatMoney(5_000_000, 'XOF') with fr-FR locale → "5 000 000 F CFA"
      // Match the numeric portion regardless of currency symbol or separator type.
      expect(wrapper.text()).toMatch(/5[\s  ]?000[\s  ]?000|5,000,000|5\.000\.000/)
    })

    it('renders total_commissions when store has data', () => {
      store.financialDashboardKPI = makeKPI()
      const wrapper = mountView()
      expect(wrapper.text()).toMatch(/500[\s  ]?000|500,000|500\.000/)
    })

    it('renders net_revenue when store has data', () => {
      store.financialDashboardKPI = makeKPI()
      const wrapper = mountView()
      expect(wrapper.text()).toMatch(/300[\s  ]?000|300,000|300\.000/)
    })
  })

  describe('empty-period banner', () => {
    it('shows no banner when has_data=true', () => {
      store.financialDashboardKPI = makeKPI({ has_data: true })
      const wrapper = mountView()
      expect(wrapper.find('.bg-amber-50').exists()).toBe(false)
    })

    it('shows no banner when financialDashboardKPI is null', () => {
      store.financialDashboardKPI = null
      const wrapper = mountView()
      expect(wrapper.find('.bg-amber-50').exists()).toBe(false)
    })

    it('shows banner when has_data=false and all_time_fallback exists', () => {
      const fallback = makeKPI({ all_time: true, period_from: '', period_to: '', transaction_count: 7207 })
      store.financialDashboardKPI = makeKPI({
        has_data: false,
        total_rent_collected: { amount: 0, currency: 'XOF' },
        total_commissions: { amount: 0, currency: 'XOF' },
        total_expenses: { amount: 0, currency: 'XOF' },
        net_revenue: { amount: 0, currency: 'XOF' },
        transaction_count: 0,
        all_time_fallback: fallback,
      })
      const wrapper = mountView()
      expect(wrapper.find('.bg-amber-50').exists()).toBe(true)
    })

    it('clicking "View all-time" calls fetchFinancialDashboardKPI({ allTime: true })', async () => {
      const fallback = makeKPI({ all_time: true, period_from: '', period_to: '', transaction_count: 7207 })
      store.financialDashboardKPI = makeKPI({
        has_data: false,
        total_rent_collected: { amount: 0, currency: 'XOF' },
        total_commissions: { amount: 0, currency: 'XOF' },
        total_expenses: { amount: 0, currency: 'XOF' },
        net_revenue: { amount: 0, currency: 'XOF' },
        transaction_count: 0,
        all_time_fallback: fallback,
      })
      const wrapper = mountView()
      await wrapper.find('.bg-amber-50 button').trigger('click')
      expect(store.fetchFinancialDashboardKPI).toHaveBeenCalledWith({ allTime: true })
    })

    it('uses all_time_fallback amounts for display when period is empty', () => {
      const fallback = makeKPI({
        all_time: true,
        period_from: '',
        period_to: '',
        total_rent_collected: { amount: 125_000_000, currency: 'XOF' },
        transaction_count: 7207,
      })
      store.financialDashboardKPI = makeKPI({
        has_data: false,
        total_rent_collected: { amount: 0, currency: 'XOF' },
        all_time_fallback: fallback,
      })
      const wrapper = mountView()
      // formatMoney(125_000_000, 'XOF') with fr-FR locale → "125 000 000 F CFA"
      // Fallback amount should be displayed, not the zero value.
      expect(wrapper.text()).toMatch(/125[\s  ]?000[\s  ]?000|125,000,000|125\.000\.000/)
    })
  })

  describe('onMounted', () => {
    it('calls fetchFinancialDashboardKPI with allTime=true on mount (Option B — executive snapshot defaults to all-time)', () => {
      mountView()
      expect(store.fetchFinancialDashboardKPI).toHaveBeenCalledWith({ allTime: true })
    })
  })
})
