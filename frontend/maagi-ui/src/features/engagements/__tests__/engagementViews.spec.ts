import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/engagements.json'

const { getProps, getEngs, getStats, activate, close } = vi.hoisted(() => ({ getProps: vi.fn(), getEngs: vi.fn(), getStats: vi.fn(), activate: vi.fn(), close: vi.fn() }))
vi.mock('@/services/engagementApi', () => ({
  engagementApi: {
    getPropertiesWithEngagements: getProps,
    getEngagements: getEngs,
    getStatistics: getStats,
    activateEngagement: activate,
    closeEngagement: close
  }
}))
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn(), back: vi.fn() }),
  useRoute: () => ({ query: {}, params: {} })
}))
vi.mock('@/services/ownerService', () => ({
  ownerService: {
    getOwners: vi.fn().mockResolvedValue({ owners: [{ id: 'o1', company_name: 'Digital Connect Africa' }] }),
    computeOwnerName: (o: { company_name?: string }) => o.company_name || ''
  }
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }))

import EngagementListView from '../views/EngagementListView.vue'
import { useEngagementStore } from '@/stores/engagementStore'
import ListPagination from '@/components/common/ListPagination.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  missingWarn: false,
  messages: { en: { engagements: en, common: { loading: 'Loading', retry: 'Retry', pageOf: 'Page {current} of {total}', first: 'First', last: 'Last', previous: 'Previous', next: 'Next' } } }
})

const stubs = { 'router-link': { template: '<a><slot /></a>' } }

describe('EngagementListView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    getProps.mockReset()
    getEngs.mockReset()
    getStats.mockReset()
    activate.mockReset()
    getStats.mockResolvedValue({
      total: 12,
      by_status: { active: 7, scheduled: 1, paused: 1, draft: 1, closed: 2 },
      by_type: { rental: 6, sales: 2, tax: 4 },
      by_type_and_status: { rental: { active: 5 }, sales: { active: 2 }, tax: {} },
      expiring_soon: 3,
      properties_without_active_rental: 58,
      drafts_count: 1
    })
  })

  it('lists properties with a summary and expands to the engagements, current first then history', async () => {
    getProps.mockResolvedValue({
      items: [
        {
          property_id: 'p1',
          property_title: 'Villa Basse',
          property_neighborhood: 'Modeste',
          property_district: 'Grand-Bassam',
          owner_name: 'Digital Connect Africa',
          lease_overrides: 0,
          engagements: [
            { id: 'e1', reference: 'ENG-0248', engagement_type: 'rental', status: 'active', start_date: '2026-07-01T00:00:00Z', commission_type: 'percent', commission_rate: 8 },
            { id: 'e2', reference: 'ENG-0251', engagement_type: 'tax', status: 'scheduled', start_date: '2027-01-01T00:00:00Z', commission_type: 'fixed', commission_amount: 75000 },
            { id: 'e3', reference: 'ENG-0118', engagement_type: 'rental', status: 'closed', start_date: '2025-07-01T00:00:00Z', end_date: '2026-06-30T00:00:00Z', commission_type: 'tiered', commission_tiers: [{ up_to: 500000, rate: 8 }, { up_to: null, rate: 5 }] }
          ]
        }
      ],
      total: 1,
      page: 1,
      page_size: 20
    })
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
    await flushPromises()

    const row = w.get('[data-testid="property-row-p1"]')
    expect(row.text()).toContain('Villa Basse')
    expect(row.text()).toContain('Digital Connect Africa')
    // Collapsed: the services only, no status or counts (they are in the expanded rows).
    expect(row.find('[data-testid="service-chip-rental"]').exists()).toBe(true)
    expect(row.find('[data-testid^="count-"]').exists()).toBe(false)
    expect(row.get('[data-testid="row-summary"]').text()).not.toMatch(/active|closed|scheduled/i)

    await row.get('button[aria-expanded]').trigger('click')
    const text = row.text()
    expect(text).toContain('ENG-0248')
    expect(text).toContain('8% of rent collected')
    expect(text).toContain('Open-ended')
    expect(text).toContain('Scheduled')
    expect(text).toContain('History')
    expect(text.indexOf('History')).toBeGreaterThan(text.indexOf('ENG-0251'))
    expect(text.indexOf('History')).toBeLessThan(text.indexOf('ENG-0118'))
    expect(text).toContain('8% up to')
    expect(getProps).toHaveBeenCalledWith(expect.objectContaining({ page: 1, page_size: 20 }))
  })

  it('shows a generic translated error, never backend details', async () => {
    getProps.mockRejectedValue(Object.assign(new Error('pq: boom'), { code: 'ENGAGEMENT_UNEXPECTED_ERROR' }))
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    expect(w.text()).toContain('Failed to load engagements')
    expect(w.text()).not.toContain('pq: boom')
    expect(w.text()).not.toContain('ENGAGEMENT_')
  })

  it('renders four attention cards and status pills with counts, and filters when clicked', async () => {
    getProps.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20 })
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    expect(w.get('[data-testid="kpi-cards"]').element.children).toHaveLength(4)
    const active = w.get('[data-testid="kpi-active"]')
    expect(active.get('[data-testid="kpi-value"]').text()).toBe('7')
    expect(active.get('[data-testid="kpi-sub"]').text()).toBe('5 rental · 2 sales')
    expect(w.get('[data-testid="kpi-scheduled"] [data-testid="kpi-value"]').text()).toBe('1')
    expect(w.get('[data-testid="kpi-expiring"] [data-testid="kpi-value"]').text()).toBe('3')
    expect(w.get('[data-testid="kpi-expiring"]').classes()).toContain('bg-amber-50')
    expect(w.get('[data-testid="kpi-draft"] [data-testid="kpi-value"]').text()).toBe('1')

    expect(w.get('[data-testid="pill-all"]').text()).toBe('All (12)')
    expect(w.get('[data-testid="pill-active"]').text()).toBe('Active (7)')
    expect(w.get('[data-testid="pill-closed"]').text()).toBe('Closed (2)')
    expect(w.find('select[aria-label="Filter by status"]').exists()).toBe(false)

    await active.trigger('click')
    await flushPromises()
    expect(getProps).toHaveBeenLastCalledWith(expect.objectContaining({ status: 'active', page: 1 }))
    await w.get('[data-testid="pill-closed"]').trigger('click')
    await flushPromises()
    expect(getProps).toHaveBeenLastCalledWith(expect.objectContaining({ status: 'closed' }))
    await w.get('[data-testid="pill-all"]').trigger('click')
    await flushPromises()
    expect(getProps).toHaveBeenLastCalledWith(expect.objectContaining({ status: undefined }))
  })

  it('applies an owner filter to the request and resets the page', async () => {
    vi.useFakeTimers()
    try {
      getProps.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20 })
      const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
      await flushPromises()
      const input = w.get('[data-testid="owner-filter-input"]')
      await input.setValue('Dig')
      await vi.advanceTimersByTimeAsync(300)
      await flushPromises()
      await w.get('[data-testid="owner-filter-result"]').trigger('click')
      await flushPromises()
      expect(getProps).toHaveBeenLastCalledWith(expect.objectContaining({ owner_id: 'o1', page: 1 }))
      await w.get('[data-testid="owner-filter-clear"]').trigger('click')
      await flushPromises()
      expect(getProps).toHaveBeenLastCalledWith(expect.objectContaining({ owner_id: undefined }))
    } finally {
      vi.useRealTimers()
    }
  })

  it('uses the shared pager, requests the selected page and resets to page 1 on filter change', async () => {
    getProps.mockResolvedValue({ items: [{ property_id: 'p1', property_title: 'A', lease_overrides: 0, engagements: [] }], total: 45, page: 1, page_size: 20 })
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    const pager = w.getComponent(ListPagination)
    expect(pager.props('total')).toBe(45)
    expect(pager.props('limit')).toBe(20)

    pager.vm.$emit('update:page', 2)
    await flushPromises()
    expect(getProps).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2, page_size: 20 }))

    await w.get('[data-testid="kpi-active"]').trigger('click')
    await flushPromises()
    expect(getProps).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, status: 'active' }))
  })

  it('keeps the add button as an icon and puts row actions in an accessible kebab menu', async () => {
    getProps.mockResolvedValue({
      items: [{ property_id: 'p1', property_title: 'Villa', lease_overrides: 0, engagements: [
        { id: 'e1', reference: 'ENG-1', engagement_type: 'rental', status: 'active', commission_type: 'percent', commission_rate: 8 }
      ] }],
      total: 1, page: 1, page_size: 20
    })
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs }, attachTo: document.body })
    await flushPromises()
    const add = w.get('[data-testid="add-engagement"]')
    expect(add.attributes('aria-label')).toBe('Add engagement')
    expect(add.attributes('title')).toBe('Add engagement')
    expect(add.text()).toBe('')

    await w.get('button[aria-expanded][aria-controls]').trigger('click')
    const kebab = w.get('[data-testid="row-actions"]')
    expect(kebab.attributes('aria-label')).toBe('Actions for ENG-1')
    expect(kebab.attributes('aria-haspopup')).toBe('menu')
    await kebab.trigger('click')
    await flushPromises()
    const menu = document.body.querySelector('[role="menu"]')!
    const labels = Array.from(menu.querySelectorAll('[role="menuitem"]')).map(b => b.textContent?.trim())
    expect(labels).toEqual(['View Details', 'Edit', 'Pause', 'Close'])
    expect(document.activeElement?.getAttribute('role')).toBe('menuitem')

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(document.body.querySelector('[role="menu"]')).toBeNull()
    w.unmount()
  })

  const propertyRow = (engagements: unknown[]) => ({ property_id: 'p1', property_title: 'Villa', lease_overrides: 0, engagements })

  it('service filter: the request carries type and only that service stays visible', async () => {
    getProps.mockResolvedValue({
      items: [propertyRow([
        { id: 'e1', reference: 'ENG-1', engagement_type: 'rental', status: 'active', commission_type: 'percent', commission_rate: 8 },
        { id: 'e2', reference: 'ENG-2', engagement_type: 'tax', status: 'closed', commission_type: 'fixed', commission_amount: 1000 }
      ])],
      total: 1, matching_engagements: 1, page: 1, page_size: 20
    })
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    expect(w.find('[data-testid="service-chip-tax"]').exists()).toBe(true)

    await w.get('select[aria-label="Filter by service"]').setValue('rental')
    await flushPromises()
    expect(getProps).toHaveBeenLastCalledWith(expect.objectContaining({ type: 'rental', page: 1 }))
    expect(w.find('[data-testid="service-chip-rental"]').exists()).toBe(true)
    expect(w.find('[data-testid="service-chip-tax"]').exists()).toBe(false)
    // pills count the selected service
    expect(w.get('[data-testid="pill-active"]').text()).toBe('Active (5)')
    expect(w.get('[data-testid="pill-all"]').text()).toBe('All (6)')
  })

  it('every collapsed row names its services, even when all are closed', async () => {
    getProps.mockResolvedValue({
      items: [propertyRow([{ id: 'e1', reference: 'ENG-1', engagement_type: 'rental', status: 'closed' }])],
      total: 1, matching_engagements: 1, page: 1, page_size: 20
    })
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    const chip = w.get('[data-testid="service-chip-rental"]')
    expect(chip.text()).toContain('Rental')
    expect(chip.text()).not.toContain('Closed')
  })

  it('shows "x properties · y matching engagements" by property and "y engagements" in the flat list', async () => {
    getProps.mockResolvedValue({ items: [propertyRow([])], total: 189, matching_engagements: 327, page: 1, page_size: 20 })
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    expect(w.get('[data-testid="count-line"]').text()).toBe('189 properties · 327 matching engagements')
  })

  it('expiring and without-rental chips send their flags; the KPI card is a shortcut only when there are matches', async () => {
    getProps.mockResolvedValue({ items: [], total: 0, matching_engagements: 0, page: 1, page_size: 20 })
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    await w.get('[data-testid="chip-without-rental"]').trigger('click')
    await flushPromises()
    expect(getProps).toHaveBeenLastCalledWith(expect.objectContaining({ without_active_rental: true }))
    await w.get('[data-testid="kpi-expiring"]').trigger('click')
    await flushPromises()
    expect(getProps).toHaveBeenLastCalledWith(expect.objectContaining({ expiring: true, page: 1 }))
    expect(w.get('[data-testid="chip-expiring"]').attributes('aria-pressed')).toBe('true')
  })

  it('hides the without-rental chip when nothing matches and the expiring card is inert at zero', async () => {
    getStats.mockResolvedValue({ total: 1, by_status: { active: 1 }, by_type: {}, by_type_and_status: {}, expiring_soon: 0, properties_without_active_rental: 0, drafts_count: 0 })
    getProps.mockResolvedValue({ items: [], total: 0, matching_engagements: 0, page: 1, page_size: 20 })
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    expect(w.find('[data-testid="chip-without-rental"]').exists()).toBe(false)
    expect(w.get('[data-testid="kpi-expiring"]').element.tagName).toBe('DIV')
  })

  it('refreshes statistics and the list after any mutation', async () => {
    getProps.mockResolvedValue({ items: [], total: 0, matching_engagements: 0, page: 1, page_size: 20 })
    const w = mount(EngagementListView, { global: { plugins: [i18n], stubs } })
    await flushPromises()
    const props0 = getProps.mock.calls.length
    const stats0 = getStats.mock.calls.length
    useEngagementStore().mutationVersion++
    await flushPromises()
    expect(getProps.mock.calls.length).toBe(props0 + 1)
    expect(getStats.mock.calls.length).toBe(stats0 + 1)
    w.unmount()
  })

  describe('activating from the kebab, in one step', () => {
    const future = new Date(Date.now() + 10 * 86400000).toISOString().slice(0, 10)
    const sibling = { id: 'a1', property_id: 'p1', reference: 'ENG-0248', engagement_type: 'rental', status: 'active', start_date: '2026-01-01T00:00:00Z' }
    const draft = (start: string) => ({ id: 'd1', property_id: 'p1', reference: 'ENG-0300', engagement_type: 'rental', status: 'draft', start_date: `${start}T00:00:00Z` })

    async function openActivate(engagements: unknown[]) {
      getProps.mockResolvedValue({ items: [propertyRow(engagements)], total: 1, matching_engagements: engagements.length, page: 1, page_size: 20 })
      const w = mount(EngagementListView, { global: { plugins: [i18n], stubs }, attachTo: document.body })
      await flushPromises()
      await w.get('button[aria-expanded][aria-controls]').trigger('click')
      const kebab = w.findAll('[data-testid="row-actions"]').find(k => k.attributes('aria-label') === 'Actions for ENG-0300')!
      await kebab.trigger('click')
      await flushPromises()
      ;(document.body.querySelector('[data-testid="action-activate"]') as HTMLElement).click()
      await flushPromises()
      return w
    }

    it('activates directly when nothing else is active', async () => {
      activate.mockResolvedValue({ id: 'd1', status: 'active' })
      const w = await openActivate([draft('2026-01-01')])
      expect(activate).toHaveBeenCalledWith('d1', { replaceActive: false })
      expect(document.body.querySelector('[data-testid="replace-dialog"]')).toBeNull()
      w.unmount()
    })

    it('schedules directly when the start date is in the future', async () => {
      activate.mockResolvedValue({ id: 'd1', status: 'scheduled', start_date: `${future}T00:00:00Z` })
      const w = await openActivate([sibling, draft(future)])
      expect(activate).toHaveBeenCalledTimes(1)
      expect(activate.mock.calls[0][1]).toEqual({ replaceActive: false })
      expect(document.body.querySelector('[data-testid="replace-dialog"]')).toBeNull()
      w.unmount()
    })

    it('asks before replacing the active engagement now, then sends replace_active', async () => {
      activate.mockResolvedValue({ id: 'd1', status: 'active' })
      const w = await openActivate([sibling, draft('2026-02-01')])
      expect(activate).not.toHaveBeenCalled()
      const dialog = document.body.querySelector('[data-testid="replace-dialog"]')!
      expect(dialog.textContent).toContain('Replace ENG-0248 now?')
      ;(document.body.querySelector('[data-testid="confirm-replace"]') as HTMLElement).click()
      await flushPromises()
      expect(activate).toHaveBeenCalledWith('d1', { replaceActive: true })
      w.unmount()
    })
  })

  describe('closing from the kebab, with an end date', () => {
    const today = new Date()
    const todayValue = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, '0')}-${String(today.getDate()).padStart(2, '0')}`

    async function openClose() {
      const eng = { id: 'a1', property_id: 'p1', reference: 'ENG-0248', engagement_type: 'rental', status: 'active', start_date: '2026-01-01T00:00:00Z' }
      getProps.mockResolvedValue({ items: [propertyRow([eng])], total: 1, matching_engagements: 1, page: 1, page_size: 20 })
      const w = mount(EngagementListView, { global: { plugins: [i18n], stubs }, attachTo: document.body })
      await flushPromises()
      await w.get('button[aria-expanded][aria-controls]').trigger('click')
      await w.get('[data-testid="row-actions"]').trigger('click')
      await flushPromises()
      ;(document.body.querySelector('[data-testid="action-close"]') as HTMLElement).click()
      await flushPromises()
      return w
    }

    it('asks for the end date (today, bounded by start and today) and sends it', async () => {
      close.mockResolvedValue({ id: 'a1', status: 'closed' })
      const w = await openClose()
      expect(close).not.toHaveBeenCalled()
      const input = document.body.querySelector('[data-testid="close-end-date"]') as HTMLInputElement
      expect(input.value).toBe(todayValue)
      expect(input.min).toBe('2026-01-01')
      expect(input.max).toBe(todayValue)
      input.value = '2026-03-15'
      input.dispatchEvent(new Event('input'))
      ;(document.body.querySelector('[data-testid="close-confirm"]') as HTMLElement).click()
      await flushPromises()
      expect(close).toHaveBeenCalledWith('a1', '2026-03-15')
      expect(document.body.querySelector('[data-testid="close-dialog"]')).toBeNull()
      w.unmount()
    })

    it('keeping it open closes the dialog without a request', async () => {
      close.mockReset()
      const w = await openClose()
      ;(document.body.querySelector('[data-testid="close-cancel"]') as HTMLElement).click()
      await flushPromises()
      expect(close).not.toHaveBeenCalled()
      expect(document.body.querySelector('[data-testid="close-dialog"]')).toBeNull()
      w.unmount()
    })
  })
})
