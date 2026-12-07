import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { hasPermission } from '../features/auth/permissions'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { applyBrand } from '../lib/brand'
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
    'GET /tenants/current': ok({ id: 'tenant-1', name: 'KCRA Homes' }),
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
    expect(ids([])).not.toContain('tax')
    expect(ids(['*:*'])).toEqual(AGENCY_NAV.map((s) => s.id))

    const finance = visibleNav(AGENCY_NAV, (p) => hasPermission(['financial:view'], p)).find(
      (s) => s.id === 'finance',
    )
    expect(finance?.pages?.map((p) => p.id)).toEqual(['controlCenter', 'invoices', 'expenses'])
  })

  it('shows the full menu to an agency owner (*:*)', async () => {
    agencyUser(['*:*'])
    const { wrapper } = await mountAt('/en/agency')
    const text = menuText(wrapper)
    for (const label of [
      'Home',
      'Portfolio',
      'Leasing',
      'Tax',
      'Finance',
      'Operations',
      'Settings',
    ]) {
      expect(text).toContain(label)
    }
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
    const { wrapper } = await mountAt('/en/agency/owners')
    const current = wrapper.get('[data-sidebar="content"] a[aria-current="page"]')
    expect(current.text()).toBe('Owners')
    expect(wrapper.text()).toContain('Coming soon')
    expect(document.title).toBe('Owners · MAAGI')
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
  })

  it("ignores the backend's placeholder colour and a failing brand request", async () => {
    agencyUser(['*:*'], { 'GET /settings/brand': ok({ primary_color: '#1A73E8' }) })
    await mountAt('/en/agency')
    await flushPromises()
    expect(document.getElementById('maagi-brand')).toBeNull()

    agencyUser(['*:*'], { 'GET /settings/brand': fail(403, 'forbidden') })
    await mountAt('/en/agency/owners')
    await flushPromises()
    expect(document.getElementById('maagi-brand')).toBeNull()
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
