import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

// Stub vue-i18n
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, fallback?: string) => fallback ?? key,
  }),
}))

// Stub vue-router
const mockReplace = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ replace: mockReplace }),
  useRoute: () => ({ query: {} }),
}))

import LedgerFilterBar from '../LedgerFilterBar.vue'
import type { LedgerFilters } from '@/types/account'

// ============================================================
// Helpers
// ============================================================

function mountBar(
  activeTab: 'renter' | 'owner' | 'agency' = 'renter',
  modelValue: LedgerFilters = {}
) {
  return mount(LedgerFilterBar, {
    props: {
      activeTab,
      modelValue,
    },
    global: {
      stubs: {
        FunnelIcon: { template: '<span data-testid="funnel-icon" />' },
        ChevronDownIcon: { template: '<span data-testid="chevron-icon" />' },
      },
    },
  })
}

// ============================================================
// Tests
// ============================================================

describe('LedgerFilterBar — P10', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.useFakeTimers()
    mockReplace.mockClear()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  // ----------------------------------------------------------
  // Panel toggle
  // ----------------------------------------------------------

  it('panel starts closed', () => {
    const wrapper = mountBar()
    // The collapsible body uses v-show, so it's present in DOM but hidden
    const body = wrapper.find('[class*="border-t"]')
    expect(body.exists()).toBe(true)
    // v-show means display:none in collapsed state
    expect(body.isVisible()).toBe(false)
  })

  it('toggles open on header click', async () => {
    const wrapper = mountBar()
    const header = wrapper.find('[class*="cursor-pointer"]')
    await header.trigger('click')
    const body = wrapper.find('[class*="border-t"]')
    expect(body.isVisible()).toBe(true)
  })

  // ----------------------------------------------------------
  // Applied count badge
  // ----------------------------------------------------------

  it('badge is hidden when no filters applied', () => {
    const wrapper = mountBar()
    expect(wrapper.find('[data-testid="filter-count-badge"]').exists()).toBe(false)
  })

  it('badge shows count matching applied fields', () => {
    const wrapper = mountBar('renter', {
      dateFrom: '2026-01-01',
      propertyCode: 'P-A1',
      status: 'in_arrears',
    })
    const badge = wrapper.find('[data-testid="filter-count-badge"]')
    expect(badge.exists()).toBe(true)
    expect(badge.text()).toBe('3')
  })

  it('badge excludes renter-specific fields when tab is agency', () => {
    // renterCode and status should not count on agency tab
    const wrapper = mountBar('agency', {
      renterCode: 'R-AB12',
      status: 'active',
      dateFrom: '2026-01-01',
    })
    const badge = wrapper.find('[data-testid="filter-count-badge"]')
    // Only dateFrom should count
    expect(badge.exists()).toBe(true)
    expect(badge.text()).toBe('1')
  })

  // ----------------------------------------------------------
  // Tab-specific field visibility
  // ----------------------------------------------------------

  it('hides renter-code on agency tab', async () => {
    const wrapper = mountBar('agency')
    const header = wrapper.find('[class*="cursor-pointer"]')
    await header.trigger('click')
    const inputs = wrapper.findAll('input[type="text"]')
    // Only propertyCode and q should appear (no renterCode)
    // Find by checking placeholders via attribute
    const placeholders = inputs.map((i) => (i.element as HTMLInputElement).placeholder)
    // The i18n stub returns the key; renterCodePlaceholder key must not appear on agency tab
    expect(placeholders.some((p) => p.includes('renterCode'))).toBe(false)
  })

  it('shows renter-code on renter tab', async () => {
    const wrapper = mountBar('renter')
    const header = wrapper.find('[class*="cursor-pointer"]')
    await header.trigger('click')
    const inputs = wrapper.findAll('input[type="text"]')
    const placeholders = inputs.map((i) => (i.element as HTMLInputElement).placeholder)
    // The i18n stub returns the key; the renterCode placeholder key must appear
    expect(placeholders.some((p) => p.includes('renterCode'))).toBe(true)
  })

  it('hides status dropdown on agency tab', async () => {
    const wrapper = mountBar('agency')
    const header = wrapper.find('[class*="cursor-pointer"]')
    await header.trigger('click')
    const selects = wrapper.findAll('select')
    // Agency: only category, entryType selects (no status, no sourceType hidden on renter)
    // Actually on agency tab: category + entryType + sourceType = 3, no status
    expect(selects.length).toBe(3)
  })

  it('shows status dropdown on renter tab', async () => {
    const wrapper = mountBar('renter')
    const header = wrapper.find('[class*="cursor-pointer"]')
    await header.trigger('click')
    const selects = wrapper.findAll('select')
    // Renter: status + category + entryType = 3 (sourceType hidden on renter)
    expect(selects.length).toBe(3)
  })

  it('shows sourceType on owner tab but not renter', async () => {
    const renterWrapper = mountBar('renter')
    const renterHeader = renterWrapper.find('[class*="cursor-pointer"]')
    await renterHeader.trigger('click')
    const renterSelects = renterWrapper.findAll('select')

    const ownerWrapper = mountBar('owner')
    const ownerHeader = ownerWrapper.find('[class*="cursor-pointer"]')
    await ownerHeader.trigger('click')
    const ownerSelects = ownerWrapper.findAll('select')

    // Owner has one more select (sourceType) than renter
    expect(ownerSelects.length).toBe(renterSelects.length + 1)
  })

  // ----------------------------------------------------------
  // Emit update:modelValue + URL push
  // ----------------------------------------------------------

  it('emits update:modelValue when date input changes (debounced)', async () => {
    const wrapper = mountBar('renter')
    const header = wrapper.find('[class*="cursor-pointer"]')
    await header.trigger('click')
    const dateInputs = wrapper.findAll('input[type="date"]')
    await dateInputs[0].setValue('2026-01-01')
    await dateInputs[0].trigger('change')

    // Not emitted yet (no debounce for date — change fires emitChange directly)
    const emitted = wrapper.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    expect((emitted![emitted!.length - 1][0] as LedgerFilters).dateFrom).toBe('2026-01-01')
  })

  it('reflects date change in URL via router.replace', async () => {
    const wrapper = mountBar('renter')
    const header = wrapper.find('[class*="cursor-pointer"]')
    await header.trigger('click')
    const dateInputs = wrapper.findAll('input[type="date"]')
    await dateInputs[0].setValue('2026-03-01')
    await dateInputs[0].trigger('change')

    expect(mockReplace).toHaveBeenCalled()
    const call = mockReplace.mock.calls[mockReplace.mock.calls.length - 1][0]
    expect(call.query.date_from).toBe('2026-03-01')
  })

  it('debounces text input changes by 300 ms', async () => {
    const wrapper = mountBar('renter')
    const header = wrapper.find('[class*="cursor-pointer"]')
    await header.trigger('click')
    const textInputs = wrapper.findAll('input[type="text"]')
    await textInputs[0].setValue('P-XYZ')
    await textInputs[0].trigger('input')

    // Not emitted yet
    expect(wrapper.emitted('update:modelValue')).toBeFalsy()

    vi.runAllTimers()
    const emitted = wrapper.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
  })

  // ----------------------------------------------------------
  // Clear all
  // ----------------------------------------------------------

  it('clear-all button is hidden when no filters applied', () => {
    const wrapper = mountBar('renter', {})
    expect(wrapper.find('[data-testid="clear-all-btn"]').exists()).toBe(false)
  })

  it('clear-all resets all fields and emits empty filters', async () => {
    const wrapper = mountBar('renter', {
      dateFrom: '2026-01-01',
      propertyCode: 'P-A1',
      status: 'in_arrears',
    })

    const clearBtn = wrapper.find('[data-testid="clear-all-btn"]')
    expect(clearBtn.exists()).toBe(true)
    await clearBtn.trigger('click')

    const emitted = wrapper.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    const last = emitted![emitted!.length - 1][0] as LedgerFilters
    expect(last.dateFrom).toBeUndefined()
    expect(last.propertyCode).toBeUndefined()
    expect(last.status).toBeUndefined()
  })

  it('clear-all resets URL params', async () => {
    const wrapper = mountBar('renter', { dateFrom: '2026-01-01' })
    const clearBtn = wrapper.find('[data-testid="clear-all-btn"]')
    await clearBtn.trigger('click')

    const call = mockReplace.mock.calls[mockReplace.mock.calls.length - 1][0]
    expect(call.query.date_from).toBeUndefined()
  })

  // ----------------------------------------------------------
  // Preset buttons
  // ----------------------------------------------------------

  it('renders four preset buttons', async () => {
    const wrapper = mountBar('renter')
    const header = wrapper.find('[class*="cursor-pointer"]')
    await header.trigger('click')
    const presetButtons = wrapper.findAll('[class*="rounded-full"]')
    expect(presetButtons.length).toBeGreaterThanOrEqual(4)
  })

  // ----------------------------------------------------------
  // modelValue watcher (external reset)
  // ----------------------------------------------------------

  it('reacts to external modelValue change clearing filters', async () => {
    const wrapper = mountBar('renter', { dateFrom: '2026-01-01', propertyCode: 'P-A1' })
    // Simulate external clear (store.clearLedgerFilters)
    await wrapper.setProps({ modelValue: {} })
    // Badge should disappear
    expect(wrapper.find('[data-testid="filter-count-badge"]').exists()).toBe(false)
  })
})

// ============================================================
// applyDeepLinkFilters (store helper) — unit tests
// ============================================================

describe('applyDeepLinkFilters', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('seeds all P10 fields from route query', async () => {
    const { useAccountStore } = await import('@/stores/accountStore')
    const store = useAccountStore()

    store.applyDeepLinkFilters({
      date_from: '2026-01-01',
      date_to: '2026-12-31',
      property_code: 'P-M9K3Y',
      renter_code: 'R-AB12',
      status: 'in_arrears',
      category: 'rent_collection',
      entry_type: 'payment',
      source_type: 'import_job',
      q: 'loyer',
      amount_min: '1000',
      amount_max: '50000',
    })

    expect(store.ledgerFilters.dateFrom).toBe('2026-01-01')
    expect(store.ledgerFilters.dateTo).toBe('2026-12-31')
    expect(store.ledgerFilters.propertyCode).toBe('P-M9K3Y')
    expect(store.ledgerFilters.renterCode).toBe('R-AB12')
    expect(store.ledgerFilters.status).toBe('in_arrears')
    expect(store.ledgerFilters.category).toBe('rent_collection')
    expect(store.ledgerFilters.entryType).toBe('payment')
    expect(store.ledgerFilters.sourceType).toBe('import_job')
    expect(store.ledgerFilters.q).toBe('loyer')
    expect(store.ledgerFilters.amountMin).toBe(1000)
    expect(store.ledgerFilters.amountMax).toBe(50000)
  })

  it('ignores invalid numeric values', async () => {
    const { useAccountStore } = await import('@/stores/accountStore')
    const store = useAccountStore()

    store.applyDeepLinkFilters({
      amount_min: 'not-a-number',
      amount_max: '',
    })

    expect(store.ledgerFilters.amountMin).toBeUndefined()
    expect(store.ledgerFilters.amountMax).toBeUndefined()
  })

  it('empty route query produces empty filters', async () => {
    const { useAccountStore } = await import('@/stores/accountStore')
    const store = useAccountStore()

    store.applyDeepLinkFilters({})
    const f = store.ledgerFilters
    expect(f.dateFrom).toBeUndefined()
    expect(f.propertyCode).toBeUndefined()
    expect(f.status).toBeUndefined()
  })
})
