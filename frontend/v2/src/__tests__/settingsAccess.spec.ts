import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { applyBrand } from '../lib/brand'
import { authResponse, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

/** A returning agency user holding one role, with every permission. */
function signedInAs(slug: string, name = slug, more: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = { name, slug, ui_profile: 'agency_dashboard', permissions: [{ slug: '*:*' }] }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /settings/brand': ok({}),
    ...more,
  })
}

const SETTINGS_LINK = '[data-sidebar="content"] a[href="/en/agency/settings"]'

describe('who may open the settings', () => {
  it.each(['agency_admin', 'agency_owner'])('%s sees the menu entry and the page', async (role) => {
    signedInAs(role)
    const { wrapper } = await mountAt('/en/agency/settings')
    expect(router.currentRoute.value.name).toBe('agency.settings')
    expect(wrapper.find(SETTINGS_LINK).exists()).toBe(true)
    expect(wrapper.get('h1').text()).toBe('Settings')
  })

  it('accepts the role by its display name, like the backend', async () => {
    signedInAs('custom-slug', 'Agency Owner')
    await mountAt('/en/agency/settings')
    expect(router.currentRoute.value.name).toBe('agency.settings')
  })

  it.each(['property_manager', 'financial_manager', 'agent'])(
    '%s has no menu entry and is sent home, even with every permission',
    async (role) => {
      signedInAs(role)
      const { wrapper } = await mountAt('/en/agency/settings?tab=workflows')
      expect(router.currentRoute.value.fullPath).toBe('/en/agency')
      expect(wrapper.find(SETTINGS_LINK).exists()).toBe(false)
    },
  )

  it('asks a signed-out visitor to sign in', async () => {
    mockApi({})
    await mountAt('/en/agency/settings')
    expect(router.currentRoute.value.name).toBe('login')
  })

  it('closes the page when the role is taken away while it is open', async () => {
    signedInAs('agency_admin')
    const { wrapper, auth } = await mountAt('/en/agency/settings')

    mockApi({
      'POST /auth/refresh': ok(
        authResponse('agency_dashboard', {
          primary_role: { name: 'Property Manager', slug: 'property_manager' },
        }),
      ),
    })
    await auth.refresh()
    await flushPromises()

    expect(wrapper.find('[data-testid="settings-no-access"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="settings-tab-brand"]').exists()).toBe(false)
    expect(wrapper.find(SETTINGS_LINK).exists()).toBe(false)
  })
})

describe('settings tabs', () => {
  const activeTab = (wrapper: Awaited<ReturnType<typeof mountAt>>['wrapper']) =>
    wrapper.get('[role="tab"][aria-selected="true"]').text()

  it.each([
    ['', 'Overview'],
    ['?tab=brand', 'Brand'],
    ['?tab=workflows', 'Workflows'],
    ['?tab=billing', 'Overview'],
    ['?tab=', 'Overview'],
    ['?tab=workflows&tab=brand', 'Overview'],
  ])('%s opens %s', async (query, label) => {
    signedInAs('agency_admin')
    const { wrapper } = await mountAt(`/en/agency/settings${query}`)
    expect(activeTab(wrapper)).toBe(label)
  })

  it('keeps the chosen tab in the URL', async () => {
    signedInAs('agency_admin')
    const { wrapper } = await mountAt('/en/agency/settings')

    await wrapper.get('[data-testid="settings-tab-workflows"]').trigger('mousedown', { button: 0 })
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ tab: 'workflows' })

    await wrapper.get('[data-testid="settings-tab-overview"]').trigger('mousedown', { button: 0 })
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({})
  })

  it('is in French on a French page', async () => {
    signedInAs('agency_admin')
    const { wrapper } = await mountAt('/fr/agency/settings?tab=workflows')
    expect(wrapper.get('h1').text()).toBe('Paramètres')
    expect(activeTab(wrapper)).toBe('Processus')
  })
})

describe('settings overview', () => {
  async function overview(agency: ReturnType<typeof ok>, path = '/en/agency/settings') {
    signedInAs('agency_admin', 'agency_admin', { 'GET /tenants/current': agency })
    const { wrapper } = await mountAt(path)
    await flushPromises()
    return wrapper
  }

  const agency = ok({
    id: 'a1',
    name: 'Butler Homes',
    country: 'CI',
    currency: 'XOF',
    localization: { primary_language: 'fr', timezone: 'Africa/Abidjan' },
  })

  it('has one card for each section, and opens it', async () => {
    const wrapper = await overview(agency)
    expect(wrapper.findAll('[data-testid^="settings-area-"]')).toHaveLength(2)

    await wrapper.get('[data-testid="settings-area-workflows"]').trigger('click', { button: 0 })
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ tab: 'workflows' })
  })

  it('shows the agency and its country defaults', async () => {
    const wrapper = await overview(agency)
    expect(wrapper.get('[data-testid="overview-agency"]').text()).toContain('Butler Homes')
    const country = wrapper.get('[data-testid="overview-country"]').text()
    for (const value of ["Côte d'Ivoire", 'XOF', 'Africa/Abidjan', 'Français', 'Locked']) {
      expect(country).toContain(value)
    }
  })

  it('shows a dash for what the agency does not have', async () => {
    const wrapper = await overview(ok({ id: 'a1', name: 'Bare' }))
    expect(wrapper.findAll('[data-testid="overview-country"] dd').map((d) => d.text())).toEqual([
      '—',
      '—',
      '—',
      'Locked',
    ])
  })
})
