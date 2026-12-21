import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { reactive } from 'vue'
import StableEnhancedNavigation from '../StableEnhancedNavigation.vue'
import FinancialEnhancedNavigation from '../FinancialEnhancedNavigation.vue'

// Controllable permission catalog: {} = still loading, otherwise resource -> actions.
const perms = reactive<{ value: Record<string, string[]> }>({ value: {} })

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({
    getAllPermissions: () => perms.value,
    hasPermission: (resource: string, action: string) =>
      (perms.value[resource] || []).includes(action)
  })
}))
vi.mock('@/composables/useBillingDocumentCulture', () => ({
  useBillingDocumentCulture: () => ({ billingDocLabelKey: { value: 'navigation.invoices' } })
}))
vi.mock('@/services/badgeService', () => ({
  useBadgeService: () => ({
    badgeService: {
      getBadges: () => ({ count: 0 }),
      initializeBadges: async () => {},
      refreshSection: () => {}
    },
    isConnected: { value: false }
  })
}))
vi.mock('@/stores/owner', () => ({ useOwnerStore: () => ({}) }))
vi.mock('@/stores/property', () => ({ usePropertyStore: () => ({}) }))
vi.mock('vue-i18n', async (orig) => {
  const actual = await orig<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (k: string, d?: string) => (typeof d === 'string' ? d : k) })
  }
})

const stubs = {
  RouterLink: {
    props: ['to'],
    template: '<a :data-to="JSON.stringify(to)"><slot /></a>'
  },
  CollapsibleSection: {
    props: ['title'],
    template: '<section :data-title="title"><slot /></section>'
  }
}
const mountStable = () =>
  mount(StableEnhancedNavigation, {
    global: { stubs, mocks: { $t: (k: string) => k } }
  })
const mountFinancial = () =>
  mount(FinancialEnhancedNavigation, {
    global: { stubs, mocks: { $t: (k: string) => k } }
  })
const hasInsightsLink = (html: string) => html.includes('navigation.insightsReports')

describe('Insights navigation gating (agency menu)', () => {
  beforeEach(() => {
    perms.value = {}
  })

  it('is hidden while permissions are still loading', () => {
    const w = mountStable()
    expect(w.find('[data-title="navigation.groups.insights"]').exists()).toBe(false)
    expect(hasInsightsLink(w.html())).toBe(false)
  })

  it('is hidden when resolved without insights:view', () => {
    perms.value = { financial: ['view'] }
    const w = mountStable()
    expect(w.find('[data-title="navigation.groups.insights"]').exists()).toBe(false)
  })

  it('is shown with insights:view and links to the Reports home', () => {
    perms.value = { insights: ['view'] }
    const w = mountStable()
    const group = w.find('[data-title="navigation.groups.insights"]')
    expect(group.exists()).toBe(true)
    expect(group.html()).toContain('navigation.insightsReports')
  })

  it('no longer lists Financial Reports under Operations', () => {
    perms.value = { insights: ['view'] }
    const w = mountStable()
    const ops = w.find('[data-title="navigation.groups.operations"]')
    expect(ops.html()).not.toContain('navigation.financialReports')
  })
})

describe('Insights navigation gating (finance manager menu)', () => {
  beforeEach(() => {
    perms.value = {}
  })

  it('is hidden while loading and without the permission', () => {
    expect(hasInsightsLink(mountFinancial().html())).toBe(false)
    perms.value = { financial: ['view'] }
    expect(hasInsightsLink(mountFinancial().html())).toBe(false)
  })

  it('is shown with insights:view', () => {
    perms.value = { insights: ['view'] }
    expect(hasInsightsLink(mountFinancial().html())).toBe(true)
  })
})

describe('Tax navigation gating (agency menu)', () => {
  beforeEach(() => {
    perms.value = {}
  })

  it('is hidden while permissions are still loading (fails closed)', () => {
    const w = mountStable()
    expect(w.find('[data-title="Tax"]').exists()).toBe(false)
  })

  it('is hidden when resolved without tax:view', () => {
    perms.value = { financial: ['view'] }
    expect(mountStable().find('[data-title="Tax"]').exists()).toBe(false)
  })

  it('is shown with tax:view', () => {
    perms.value = { tax: ['view'] }
    expect(mountStable().find('[data-title="Tax"]').exists()).toBe(true)
  })
})
