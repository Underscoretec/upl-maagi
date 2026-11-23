/**
 * LeasingTabs — the shared Renters/Leases/Calendar sub-nav rendered inside each
 * leasing screen (below title + KPIs). Active tab is derived from the route.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enLeasing from '@/locales/enhanced/en/leasing.json'

vi.mock('vue-router', () => ({
  useRoute: () => ({ name: 'leasing-renters' }),
}))

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { leasing: enLeasing } } })

const mountOptions = {
  global: {
    plugins: [i18n],
    stubs: {
      RouterLink: { props: ['to'], template: '<a :data-to="JSON.stringify(to)"><slot /></a>' },
      'router-link': { props: ['to'], template: '<a :data-to="JSON.stringify(to)"><slot /></a>' },
    },
  },
}

describe('LeasingTabs', () => {
  it('renders the three consolidated tabs (Renters/Leases/Calendar); Prospects/Overview are not tabs', async () => {
    const { default: Tabs } = await import('../LeasingTabs.vue')
    const wrapper = mount(Tabs, mountOptions)
    for (const key of ['renters', 'leases', 'calendar']) {
      expect(wrapper.find(`[data-testid="leasing-tab-${key}"]`).exists()).toBe(true)
    }
    expect(wrapper.find('[data-testid="leasing-tab-overview"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="leasing-tab-prospects"]').exists()).toBe(false)
  })

  it('marks the active tab from the current route', async () => {
    const { default: Tabs } = await import('../LeasingTabs.vue')
    const wrapper = mount(Tabs, mountOptions)
    expect(wrapper.find('[data-testid="leasing-tab-renters"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.find('[data-testid="leasing-tab-leases"]').attributes('aria-selected')).toBe('false')
  })

  it('shows the active count next to the active tab only', async () => {
    const { default: Tabs } = await import('../LeasingTabs.vue')
    const wrapper = mount(Tabs, { ...mountOptions, props: { activeCount: 604 } })
    expect(wrapper.find('[data-testid="leasing-tab-renters"]').text()).toContain('(604)')
    expect(wrapper.find('[data-testid="leasing-tab-leases"]').text()).not.toContain('604')
  })
})
