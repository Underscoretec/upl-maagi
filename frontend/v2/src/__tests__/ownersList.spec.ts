import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { filtersFromQuery } from '../features/owners/composables/useOwnerList'
import { initials, ownerDisplayName } from '../features/owners/display'
import type { ApiOwner } from '../features/owners/types'
import { applyBrand } from '../lib/brand'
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

// Invented people (docs/DEVELOPMENT_GUIDE.md §16).
function owner(n: number, extra: Partial<ApiOwner> = {}): ApiOwner {
  return {
    id: `owner-${n}`,
    created_at: '2026-01-10T09:00:00Z',
    first_name: 'Awa',
    last_name: `Koné ${n}`,
    email: `awa${n}@example.com`,
    phone: '+2250700000000',
    owner_type: 'individual',
    owner_code: `P-TEST${n}`,
    status: 'active',
    verification_status: 'verified',
    id_verification_status: 'verified',
    properties_count: n,
    ...extra,
  }
}

/** The backend's standard page (SendPaginatedResponse). */
function page(items: ApiOwner[], total = items.length, pageNumber = 1) {
  const pageSize = 20
  const totalPages = Math.ceil(total / pageSize)
  return ok({
    items,
    total,
    page: pageNumber,
    page_size: pageSize,
    total_pages: totalPages,
    has_next: pageNumber < totalPages,
    has_previous: pageNumber > 1,
  })
}

/** A returning agency user; GET /owners answers with `owners`. */
function signedIn(owners: Parameters<typeof mockApi>[0][string]) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: '*:*' }],
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /owners': owners,
  })
}

const ownerCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'GET /owners')

describe('owner display', () => {
  it('names individuals by person and others by entity, with two initials', () => {
    expect(ownerDisplayName(owner(1))).toBe('Awa Koné 1')
    expect(
      ownerDisplayName(owner(2, { owner_type: 'company', company_name: 'Baobab Immobilier' })),
    ).toBe('Baobab Immobilier')
    expect(initials('Pierre Agbedjro')).toBe('PA')
    expect(initials('')).toBe('?')
  })

  it('reads filters from the URL and ignores invalid values', () => {
    expect(filtersFromQuery({})).toEqual({ page: 1 })
    expect(filtersFromQuery({ page: '3', status: 'pending' })).toEqual({
      page: 3,
      status: 'pending',
    })
    expect(filtersFromQuery({ page: '-2', status: 'deleted', search: '  ' })).toEqual({ page: 1 })
  })
})

describe('owners list', () => {
  it('shows the agency’s owners from the API', async () => {
    const calls = signedIn(
      page([
        owner(1),
        owner(2, {
          owner_type: 'joint_tenancy',
          status: 'pending',
          company_name: 'Famille Dosso',
          manager_name: 'Fatou Dosso',
        }),
      ]),
    )
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="owner-row"]')).toHaveLength(2))

    expect(ownerCalls(calls)[0]?.query).toEqual({ page: '1', page_size: '20' })
    const [first, second] = wrapper.findAll('[data-testid="owner-row"]')
    expect(first!.text()).toContain('Awa Koné 1')
    expect(first!.text()).toContain('P-TEST1')
    expect(first!.text()).toContain('Individual')
    expect(first!.text()).toContain('Active')
    expect(second!.text()).toContain('Famille Dosso')
    expect(second!.text()).toContain('Joint tenancy')
    expect(second!.text()).toContain('Pending')

    // Placeholder KPIs until the statistics endpoint exists.
    expect(wrapper.findAll('[data-testid="stat-card"]')).toHaveLength(4)
    expect(document.title).toBe('Owners · MAAGI')
  })

  it('renders in French', async () => {
    signedIn(page([owner(1)]))
    const { wrapper } = await mountAt('/fr/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-row"]').exists()).toBe(true))
    expect(wrapper.text()).toContain('Propriétaires')
    expect(wrapper.text()).toContain('Particulier')
    expect(wrapper.text()).toContain('Actif')
    // French puts a space before the colon.
    const statusPill = wrapper.get('[data-testid="status-filter"]')
    expect(statusPill.text()).toBe('Statut')
    expect(statusPill.attributes('aria-label')).toBe('Statut : Tous')
    expect(wrapper.get('[data-testid="pagination-summary"]').text()).toBe('1–1 sur 1')
  })

  it('filters by the status in the URL', async () => {
    const calls = signedIn(page([owner(1)]))
    await mountAt('/en/agency/owners?status=active')
    await vi.waitFor(() => expect(ownerCalls(calls)).toHaveLength(1))
    expect(ownerCalls(calls)[0]?.query.status).toBe('active')
  })

  it('moves between pages through the URL', async () => {
    const calls = signedIn((_body, _init, query) =>
      page([owner(Number(query.page) * 100)], 45, Number(query.page)),
    )
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="pagination-summary"]').text()).toBe('Showing 1–20 of 45'),
    )

    await wrapper.get('[data-testid="pagination-next"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query.page).toBe('2'))
    await vi.waitFor(() => expect(ownerCalls(calls).slice(-1)[0]?.query.page).toBe('2'))
    await vi.waitFor(() => expect(wrapper.text()).toContain('Awa Koné 200'))
  })

  it('says when no owner matches the filters, and clears them', async () => {
    signedIn(page([], 0))
    const { wrapper } = await mountAt('/en/agency/owners?status=inactive')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owners-empty"]').exists()).toBe(true))
    expect(wrapper.text()).toContain('No owners match these filters')

    const clear = wrapper.findAll('button').find((b) => b.text() === 'Clear filters')
    await clear!.trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query.status).toBeUndefined())
  })

  it('shows an error with a retry when the list fails', async () => {
    let fails = true
    signedIn(() => (fails ? fail(500, 'server_error') : page([owner(1)])))
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owners-error"]').exists()).toBe(true))
    expect(wrapper.text()).toContain('The owners could not be loaded.')

    fails = false
    await wrapper.get('[data-testid="owners-retry"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="owner-row"]')).toHaveLength(1))
  })

  it('explains a missing permission instead of a generic error', async () => {
    signedIn(fail(403, 'forbidden'))
    const { wrapper } = await mountAt('/en/agency/owners')
    await flushPromises()
    await vi.waitFor(() =>
      expect(wrapper.text()).toContain('You do not have access to the owners.'),
    )
  })
})
