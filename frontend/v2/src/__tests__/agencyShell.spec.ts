import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { hasPermission } from '../features/auth/permissions'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { applyBrand, BRAND_STORAGE_KEY } from '../lib/brand'
import { AGENCY_NAV, visibleNav } from '../workspaces/agency/navigation'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

/** A returning agency user with these permissions; the API serves brand and agency. */
function agencyUser(permissions: string[], extra: Record<string, unknown> = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Property Manager',
    slug: 'property_manager',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    // Like the real refresh response: no tenant_name.
    'POST /auth/refresh': () =>
      ok(authResponse('agency_dashboard', { tenant_name: undefined, primary_role: role })),
    'GET /settings/brand': ok({ primary_color: '#7c3aed' }),
    'GET /tenants/current': ok({
      id: 'tenant-1',
      name: 'KCRA Homes',
      currency: 'XOF',
      country: 'CI',
    }),
    ...extra,
  })
}

const menuText = (wrapper: Awaited<ReturnType<typeof mountAt>>['wrapper']) =>
  wrapper.get('[data-sidebar="content"]').text()

describe('hasPermission', () => {
  it('matches exact permissions and wildcards like the backend', () => {
    expect(hasPermission(['owners:read'], 'owners:read')).toBe(true)
    expect(hasPermission(['owners:read'], 'owners:write')).toBe(false)
    expect(hasPermission(['payment_gateways:*'], 'payment_gateways:create')).toBe(true)
    expect(hasPermission(['*:view'], 'tax:view')).toBe(true)
    expect(hasPermission(['*:*'], 'anything:at_all')).toBe(true)
    expect(hasPermission(['*:*'], 'malformed')).toBe(false)
    expect(hasPermission([], 'tax:view')).toBe(false)
  })
})

describe('agency menu', () => {
  it('hides sections and pages the user may not use', () => {
    const ids = (perms: string[]) =>
      visibleNav(AGENCY_NAV, (p) => hasPermission(perms, p)).map((s) => s.id)

    expect(ids([])).not.toContain('finance')
    expect(ids(['*:*'])).toEqual(['home', 'portfolio', 'leasing', 'finance', 'operations'])

    const finance = visibleNav(AGENCY_NAV, (p) => hasPermission(['financial:view'], p)).find(
      (s) => s.id === 'finance',
    )
    // Invoices and expenses need financial:read, as GET /invoices and GET /expenses do.
    expect(finance?.pages?.map((p) => p.id)).toEqual(['controlCenter'])
    const withInvoices = visibleNav(AGENCY_NAV, (p) =>
      hasPermission(['financial:view', 'financial:read'], p),
    ).find((s) => s.id === 'finance')
    expect(withInvoices?.pages?.map((p) => p.id)).toEqual([
      'controlCenter',
      'ownerAdvances',
      'invoices',
      'expenses',
    ])
  })

  it('shows the full menu to an agency owner (*:*)', async () => {
    agencyUser(['*:*'])
    const { wrapper } = await mountAt('/en/agency')
    const text = menuText(wrapper)
    for (const label of ['Home', 'Portfolio', 'Leasing', 'Finance', 'Operations']) {
      expect(text).toContain(label)
    }
  })

  it('leaves out what is not in this release, even for an agency owner', async () => {
    const pages = (perms: string[]) =>
      visibleNav(AGENCY_NAV, (p) => hasPermission(perms, p)).flatMap((s) =>
        (s.pages ?? (s.page ? [s.page] : [])).map((page) => page.id),
      )
    const all = pages(['*:*'])
    for (const id of ['sales', 'taxCenter', 'documents', 'performance']) {
      expect(all).not.toContain(id)
    }
    expect(all).toEqual(expect.arrayContaining(['prospects', 'leases', 'renters', 'ledger']))
    const operations = visibleNav(AGENCY_NAV, () => true).find((s) => s.id === 'operations')
    expect(operations?.pages?.map((p) => p.id)).toEqual([
      'maintenance',
      'maintenanceRequests',
      'moves',
      'vendors',
      'schedules',
      'calendar',
      'team',
    ])

    agencyUser(['*:*'])
    const { wrapper } = await mountAt('/en/agency')
    const text = menuText(wrapper)
    for (const label of ['Sales', 'Tax', 'Documents']) {
      expect(text).not.toContain(label)
    }
  })

  it('does not route a page that is not in this release', async () => {
    agencyUser(['*:*'])
    const { wrapper } = await mountAt('/en/agency/sales')
    expect(router.currentRoute.value.name).toBe('not-found')
    expect(wrapper.text()).toContain('Page not found')
  })

  it('shows a property manager only what their permissions allow', async () => {
    agencyUser(['owners:read', 'leases:read'])
    const { wrapper } = await mountAt('/en/agency')
    const text = menuText(wrapper)
    expect(text).toContain('Portfolio')
    expect(text).not.toContain('Finance')
    expect(text).not.toContain('Tax')
  })

  it('opens the group of the current page and marks the page', async () => {
    agencyUser(['*:*'])
    const { wrapper } = await mountAt('/en/agency/renters')
    const current = wrapper.get('[data-sidebar="content"] a[aria-current="page"]')
    expect(current.text()).toBe('Renters')
    expect(document.title).toBe('Renters · MAAGI')
  })

  it('sends a user to the agency home when a page needs a permission they lack', async () => {
    agencyUser(['owners:read'])
    await mountAt('/en/agency/finance/ledger')
    expect(router.currentRoute.value.fullPath).toBe('/en/agency')
  })
})

describe('agency context', () => {
  it("paints the workspace in the agency's colour and restores MAAGI's on sign-out", async () => {
    agencyUser(['*:*'], { 'POST /auth/logout': ok(null) })
    const { auth } = await mountAt('/en/agency')
    await vi.waitFor(() =>
      expect(document.getElementById('maagi-brand')?.textContent).toContain('#7c3aed'),
    )

    await auth.logout()
    await flushPromises()
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('login'))
    expect(document.getElementById('maagi-brand')).toBeNull()
    expect(localStorage.getItem(BRAND_STORAGE_KEY)).toBeNull()
  })

  it("keeps the agency's colour inside its workspace, and remembers it on the way out", async () => {
    agencyUser(['*:*'])
    await mountAt('/en/agency')
    await vi.waitFor(() => expect(document.getElementById('maagi-brand')).not.toBeNull())

    // MAAGI's own pages (home, not found…) keep MAAGI's colour.
    for (const path of ['/en', '/en/no-such-page']) {
      await router.push(path)
      await flushPromises()
      expect(document.getElementById('maagi-brand')).toBeNull()
    }
    // Still signed in: the colour is remembered for the way back.
    expect(localStorage.getItem(BRAND_STORAGE_KEY)).toContain('#7c3aed')

    await router.push('/en/agency/owners')
    await flushPromises()
    expect(document.getElementById('maagi-brand')?.textContent).toContain('#7c3aed')
  })

  it('forgets a saved colour when the session had expired before startup', async () => {
    applyBrand('#7c3aed')
    localStorage.setItem(REFRESH_TOKEN_KEY, 'expired-refresh')
    mockApi({ 'POST /auth/refresh': fail(401, 'unauthorized') })
    await mountAt('/en/agency')
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('login'))
    expect(document.getElementById('maagi-brand')).toBeNull()
    expect(localStorage.getItem(BRAND_STORAGE_KEY)).toBeNull()
  })

  it('uses the colour exactly as the backend sends it, defaults included', async () => {
    // #1A73E8 is the backend's default for an agency that never chose one: still the backend's call.
    agencyUser(['*:*'], { 'GET /settings/brand': ok({ primary_color: '#1A73E8' }) })
    await mountAt('/en/agency')
    await vi.waitFor(() =>
      expect(document.getElementById('maagi-brand')?.textContent).toContain('--primary:#1a73e8'),
    )
    expect(document.getElementById('maagi-brand')?.textContent).toContain(
      '--primary-accent:#1a73e8',
    )
  })

  it.each([
    ['forbidden', fail(403, 'forbidden')],
    ['server error', fail(500, 'internal')],
    ['no settings', ok(null)],
    ['no colour', ok({})],
    ['null colour', ok({ primary_color: null })],
    ['empty colour', ok({ primary_color: '' })],
    ['not a hex colour', ok({ primary_color: 'blue' })],
    ['not a string', ok({ primary_color: 123 })],
  ])("keeps MAAGI's colour when there is no valid colour: %s", async (_case, reply) => {
    const calls = agencyUser(['*:*'], { 'GET /settings/brand': reply })
    await mountAt('/en/agency/leases')
    await vi.waitFor(() => expect(calls.some((c) => c.route === 'GET /settings/brand')).toBe(true))
    await flushPromises()
    expect(document.getElementById('maagi-brand')).toBeNull()
  })

  it('keeps the last known colour when the request fails, drops it when the agency has none', async () => {
    applyBrand('#7c3aed')
    agencyUser(['*:*'], { 'GET /settings/brand': fail(500, 'internal') })
    const { wrapper } = await mountAt('/en/agency')
    await flushPromises()
    expect(document.getElementById('maagi-brand')?.textContent).toContain('#7c3aed')
    wrapper.unmount()

    agencyUser(['*:*'], { 'GET /settings/brand': ok({ primary_color: '' }) })
    await mountAt('/en/agency')
    await vi.waitFor(() => expect(document.getElementById('maagi-brand')).toBeNull())
    expect(localStorage.getItem(BRAND_STORAGE_KEY)).toBeNull()
  })

  it('loads the agency name when the session was restored without it', async () => {
    const calls = agencyUser(['*:*'])
    const { wrapper } = await mountAt('/en/agency')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="agency-name"]').text()).toBe('KCRA Homes'),
    )
    expect(calls.some((c) => c.route === 'GET /tenants/current')).toBe(true)
  })
})
