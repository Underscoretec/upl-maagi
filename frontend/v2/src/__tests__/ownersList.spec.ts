import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { filtersFromQuery } from '../features/owners/composables/useOwnerList'
import { initials, ownerDisplayName } from '../features/owners/display'
import { ownerKpis } from '../features/owners/stats'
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
const STATS = {
  total: { count: 13, previous_month: 10, change: 3, change_percent: 30 },
  by_status: { active: { count: 12, previous_month: 10, change: 2, change_percent: 20 } },
  by_owner_type: {
    individual: { count: 9, previous_month: 8, change: 1, change_percent: 12.5 },
    company: { count: 3, previous_month: 2, change: 1, change_percent: 50 },
    trust: { count: 1, previous_month: 0, change: 1 },
  },
}

function signedIn(
  owners: Parameters<typeof mockApi>[0][string],
  stats: Parameters<typeof mockApi>[0][string] = () => ok(STATS),
) {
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
    'GET /owners/stats': stats,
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

describe('owner statistics', () => {
  it('adds up every type but individual as corporate, with a change only when last month had owners', () => {
    const kpis = ownerKpis(STATS)
    expect(kpis.total).toMatchObject({ value: 13, change: 30 })
    expect(kpis.active.value).toBe(12)
    expect(kpis.individual).toMatchObject({ value: 9, change: 12.5 })
    // company 3 + trust 1 = 4, against 2 + 0 last month: +100 %.
    expect(kpis.corporate).toMatchObject({ value: 4, change: 100 })
  })

  it('gives zero and no change for what the server does not count, never a made-up number', () => {
    const kpis = ownerKpis({
      total: { count: 0, previous_month: 0, change: 0 },
      by_status: {},
      by_owner_type: {},
    })
    expect(kpis.active).toEqual({ id: 'active', value: 0, change: null })
    expect(kpis.corporate).toEqual({ id: 'corporate', value: 0, change: null })
    expect(kpis.total.change).toBeNull()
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

    // The cards come from GET /owners/stats, not from the loaded page.
    expect(wrapper.findAll('[data-testid^="owner-kpi-"]')).toHaveLength(4)
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="owner-kpi-total"]').text()).toContain('13'),
    )
    expect(wrapper.get('[data-testid="owner-kpi-active"]').text()).toContain('12')
    expect(wrapper.get('[data-testid="owner-kpi-individual"]').text()).toContain('9')
    // Corporate adds every type but individual: 3 + 1.
    expect(wrapper.get('[data-testid="owner-kpi-corporate"]').text()).toContain('4')
    // The list's own requests never carry the stats.
    expect(ownerCalls(calls)).toHaveLength(1)
    expect(document.title).toBe('Owners · MAAGI')
  })

  it('shows "—" and no change when the statistics cannot be loaded', async () => {
    signedIn(page([owner(1)]), () => fail(500, 'server_error'))
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-row"]').exists()).toBe(true))
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="owner-kpi-total"]').text()).toContain('—'),
    )
    // The list itself still works, and no invented figure appears.
    expect(wrapper.get('[data-testid="owner-kpi-total"]').text()).not.toContain('%')
  })

  it('has no contact person or manager column: the API has no staff assignment yet', async () => {
    signedIn(page([owner(1)]))
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-row"]').exists()).toBe(true))
    expect(wrapper.text()).not.toContain('Contact person')
    expect(wrapper.text()).not.toContain('Fatou Dosso')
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

  it('filters by owner type in the URL, and ignores a type the API does not know', async () => {
    expect(filtersFromQuery({ type: 'company' })).toEqual({ page: 1, ownerType: 'company' })
    expect(filtersFromQuery({ type: 'alien' })).toEqual({ page: 1 })
    const calls = signedIn(page([owner(1)]))
    await mountAt('/en/agency/owners?type=company&status=active')
    await vi.waitFor(() => expect(ownerCalls(calls)).toHaveLength(1))
    expect(ownerCalls(calls)[0]?.query).toMatchObject({ owner_type: 'company', status: 'active' })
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
