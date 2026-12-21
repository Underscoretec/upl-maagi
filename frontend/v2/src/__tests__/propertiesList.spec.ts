import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import type { ApiOwner } from '../features/owners/types'
import { filtersFromQuery } from '../features/properties/composables/usePropertyList'
import { propertyAddress, unitSummary } from '../features/properties/display'
import type { ApiProperty, ApiUnit } from '../features/properties/types'
import { applyBrand } from '../lib/brand'
import { formatMoney, formatRelativeTime } from '../lib/format'
import {
  authResponse,
  fail,
  lastCall,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
} from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const DAY = 86_400_000

function unit(n: number, status: string, extra: Partial<ApiUnit> = {}): ApiUnit {
  return {
    id: `unit-${n}`,
    unit_number: `A${n}`,
    unit_type: 'apartment',
    bedrooms: 2,
    bathrooms: 1,
    status,
    ...extra,
  }
}

// Invented places and people (docs/DEVELOPMENT_GUIDE.md §16).
function property(n: number, extra: Partial<ApiProperty> = {}): ApiProperty {
  return {
    id: `property-${n}`,
    title: `Résidence Test ${n}`,
    property_type: 'villa',
    property_status: 'fully_rented',
    address: { street: 'Rue des Jardins', city: 'Abidjan', country: 'CI' },
    neighborhood: 'Cocody',
    city: 'Abidjan',
    characteristics: { total_area: 120, bedrooms: 3, bathrooms: 2 },
    property_code: `VTEST-${n}`,
    owner_id: 'owner-1',
    is_multi_unit: true,
    total_units: 5,
    last_inspection_at: new Date(Date.now() - 40 * DAY).toISOString(),
    units: [
      unit(1, 'rented'),
      unit(2, 'rented'),
      unit(3, 'owner_occupied'),
      unit(4, 'rented', { market_rent: { amount: 150_000, currency: 'XOF' } }),
      unit(5, 'renovation'),
    ],
    ...extra,
  }
}

function owner(n: number, extra: Partial<ApiOwner> = {}): ApiOwner {
  return {
    id: `owner-${n}`,
    created_at: '2026-01-10T09:00:00Z',
    first_name: 'Awa',
    last_name: `Koné ${n}`,
    email: `awa${n}@example.com`,
    phone: '+2250700000000',
    owner_type: 'individual',
    status: 'active',
    verification_status: 'verified',
    id_verification_status: 'verified',
    properties_count: 1,
    ...extra,
  }
}

/** The backend's standard page (SendPaginatedResponse). */
function page<T>(items: T[], total = items.length, pageNumber = 1, pageSize = 20) {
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

type Handlers = Parameters<typeof mockApi>[0]

/** A returning agency user; GET /properties answers with `properties`, GET /owners with two owners. */
function signedIn(properties: Handlers[string], extra: Handlers = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: '*:*' }],
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /properties': properties,
    'GET /owners': page([owner(1), owner(2, { first_name: 'Yao', last_name: 'Kouadio' })]),
    ...extra,
  })
}

const propertyCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'GET /properties')

describe('property display', () => {
  it('joins street, neighbourhood and city without repeats', () => {
    expect(propertyAddress(property(1))).toBe('Rue des Jardins, Cocody, Abidjan')
    expect(
      propertyAddress(
        property(2, {
          address: { street: '', city: 'Abidjan', country: 'CI' },
          neighborhood: 'Abidjan',
        }),
      ),
    ).toBe('Abidjan')
  })

  it('counts units by occupancy, leaving out removed ones', () => {
    const summary = unitSummary([
      unit(1, 'rented'),
      unit(2, 'owner_occupied'),
      unit(3, 'available'),
      unit(4, 'renovation'),
      unit(5, 'inactive'),
      unit(6, 'something_new'),
    ])
    expect(summary).toEqual({
      total: 5,
      occupied: 2,
      available: 1,
      reserved: 0,
      renovation: 1,
      maintenance: 0,
    })
  })
})

describe('money and relative time', () => {
  it('formats amounts in minor units with the currency’s own exponent', () => {
    // French separates with no-break spaces (U+202F, U+00A0): compare them as plain spaces.
    const fr = formatMoney({ amount: 1_500_000, currency: 'XOF' }, 'fr')
    expect(fr.replace(/\s/g, ' ')).toBe('1 500 000 F CFA')
    expect(formatMoney({ amount: 1500, currency: 'EUR' }, 'en')).toBe('€15.00')
    expect(formatMoney({ amount: 42, currency: 'NOPE' }, 'en')).toBe('42 NOPE')
  })

  it('says how long ago in the largest natural unit', () => {
    const now = Date.parse('2026-12-08T12:00:00Z')
    const ago = (days: number) => new Date(now - days * DAY).toISOString()
    expect(formatRelativeTime(ago(0), 'en', now)).toBe('today')
    expect(formatRelativeTime(ago(3), 'en', now)).toBe('3 days ago')
    expect(formatRelativeTime(ago(14), 'en', now)).toBe('2 weeks ago')
    expect(formatRelativeTime(ago(40), 'fr', now)).toBe('le mois dernier')
    expect(formatRelativeTime(ago(800), 'en', now)).toBe('2 years ago')
  })
})

describe('properties filters in the URL', () => {
  it('reads valid values and ignores the rest', () => {
    expect(filtersFromQuery({})).toEqual({ page: 1 })
    expect(filtersFromQuery({ page: '3', status: 'fully_rented', search: ' villa ' })).toEqual({
      page: 3,
      status: 'fully_rented',
      search: 'villa',
    })
    expect(filtersFromQuery({ page: '-1', status: 'inactive' })).toEqual({ page: 1 })
  })

  it('never combines owner and status, which the backend would silently ignore', () => {
    expect(filtersFromQuery({ owner: 'owner-1', status: 'available' })).toEqual({
      page: 1,
      ownerId: 'owner-1',
    })
  })
})

describe('properties list', () => {
  it('shows each property with its owner, characteristics, units and last inspection', async () => {
    const calls = signedIn(page([property(1)]))
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="property-card"]')).toHaveLength(1))

    expect(propertyCalls(calls)[0]?.query).toMatchObject({
      page: '1',
      page_size: '20',
      include: 'units',
    })

    const card = wrapper.get('[data-testid="property-card"]')
    expect(card.text()).toContain('Résidence Test 1')
    expect(card.text()).toContain('VTEST-1')
    expect(card.text()).toContain('Villa')
    expect(card.get('[data-testid="property-status"]').text()).toBe('Fully rented')
    expect(card.text()).toContain('Rue des Jardins, Cocody, Abidjan')
    expect(card.get('[data-testid="property-owner"]').text()).toContain('Owner: Awa Koné 1')
    expect(card.text()).toContain('120 m²')
    expect(card.text()).toContain('3 bedrooms')
    expect(card.text()).toContain('2 bathrooms')
    expect(card.text()).toContain('5 units · 4 occupied · 1 under renovation')
    expect(card.get('[data-testid="property-inspection"]').text()).toBe('last month')
  })

  it('counts the agency’s properties by status, and links each count to its filter', async () => {
    const calls = signedIn(page([property(1)]), {
      'GET /properties/stats': ok({
        total: 1240,
        by_status: { available: 5, partially_rented: 6, fully_rented: 11, maintenance: 0 },
      }),
    })
    const { wrapper } = await mountAt('/en/agency/properties')
    const kpi = (id: string) => wrapper.get(`[data-testid="property-kpi-${id}"]`)
    await vi.waitFor(() => expect(kpi('total').text()).toContain('1,240'))

    expect(kpi('fullyRented').text()).toContain('11')
    expect(kpi('partiallyRented').text()).toContain('6')
    expect(kpi('available').text()).toContain('5')
    expect(kpi('maintenance').text()).toContain('0')
    // No history in the API: no invented change vs last month.
    expect(wrapper.get('[data-testid="property-kpis"]').text()).not.toContain('vs last month')

    await kpi('available').get('a').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query.status).toBe('available'))
    await vi.waitFor(() =>
      expect(lastCall(propertyCalls(calls))?.query).toMatchObject({ status: 'available' }),
    )
  })

  it('shows a dash when the counts cannot be loaded', async () => {
    signedIn(page([property(1)]), { 'GET /properties/stats': fail(500, 'internal_error') })
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() => wrapper.get('[data-testid="property-card"]'))
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="property-kpi-total"]').text()).toContain('—'),
    )
  })

  it('expands the units of a property into a table with their tenants', async () => {
    const calls = signedIn(page([property(1)]), {
      'GET /leases': page([
        {
          id: 'lease-1',
          lease_number: 'BAIL-0001',
          unit_id: 'unit-1',
          renter_name: 'Aya Traoré',
          monthly_rent: { amount: 250_000, currency: 'XOF' },
          start_date: '2026-01-01T00:00:00Z',
          end_date: '2026-12-31T00:00:00Z',
          move_in_date: '2025-12-20T00:00:00Z',
          // Notice given: the tenant is leaving early.
          termination_date: '2026-06-30T00:00:00Z',
          status: 'active',
        },
      ]),
    })
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="property-units-toggle"]').exists()).toBe(true),
    )
    expect(wrapper.find('[data-testid="property-units"]').exists()).toBe(false)
    expect(calls.some((call) => call.route === 'GET /leases')).toBe(false)

    await wrapper.get('[data-testid="property-units-toggle"]').trigger('click')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="property-units"]').text()).toContain('Aya Traoré'),
    )
    const rows = wrapper.findAll('[data-testid="unit-row"]')
    expect(rows).toHaveLength(5)
    expect(rows[0]!.text()).toContain('A1')
    expect(rows[0]!.text()).toContain('Notice')
    expect(rows[0]!.text()).toContain('250,000')
    expect(rows[0]!.text()).toContain('Dec 20, 2025')
    expect(rows[0]!.text()).toContain('Dec 31, 2026')
    expect(rows[1]!.text()).toContain('Occupied')
    expect(rows[3]!.text()).toContain('150,000')
    expect(rows[4]!.text()).toContain('Renovation')
    expect(lastCall(calls.filter((call) => call.route === 'GET /leases'))?.query).toMatchObject({
      property_id: 'property-1',
    })
  })

  it('shows the unit count without breakdown when the backend sends no units (search)', async () => {
    signedIn(page([property(1, { units: null, total_units: 3 })]))
    const { wrapper } = await mountAt('/en/agency/properties?search=villa')
    await vi.waitFor(() => expect(wrapper.text()).toContain('3 units'))
    expect(wrapper.find('[data-testid="property-units-toggle"]').exists()).toBe(false)
  })

  it('looks up owners missing from the first 100 one by one', async () => {
    const calls = signedIn(page([property(1, { owner_id: 'owner-far' })]), {
      'GET /owners': page([owner(1)], 140, 1, 100),
      'GET /owners/owner-far': ok(
        owner(9, { id: 'owner-far', first_name: 'Mariam', last_name: 'Bamba' }),
      ),
    })
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="property-owner"]').text()).toContain('Mariam Bamba'),
    )
    expect(calls.filter((c) => c.route === 'GET /owners/owner-far')).toHaveLength(1)
    expect(calls.find((c) => c.route === 'GET /owners')?.query.page_size).toBe('100')
  })

  it('says the owner is unknown when names cannot be loaded', async () => {
    signedIn(page([property(1)]), { 'GET /owners': fail(403, 'forbidden') })
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="property-owner"]').text()).toBe('Owner unknown'),
    )
  })

  it('filters by status, and an owner replaces the status', async () => {
    const calls = signedIn(page([property(1)]))
    const { wrapper } = await mountAt('/en/agency/properties?page=2')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="property-card"]').exists()).toBe(true),
    )

    await router.replace({ query: { status: 'available' } })
    await vi.waitFor(() => expect(lastCall(propertyCalls(calls))?.query.status).toBe('available'))

    // What the owner pill does (usePropertyList.setOwner).
    await router.replace({ query: { owner: 'owner-2' } })
    await vi.waitFor(() => expect(lastCall(propertyCalls(calls))?.query.owner_id).toBe('owner-2'))
    expect(lastCall(propertyCalls(calls))?.query.status).toBeUndefined()
    expect(wrapper.get('[data-testid="owner-filter"]').text()).toContain('Yao Kouadio')
  })

  it('offers to clear filters when nothing matches', async () => {
    signedIn(page([]))
    const { wrapper } = await mountAt('/en/agency/properties?status=sold')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="properties-empty"]').exists()).toBe(true),
    )
    expect(wrapper.text()).toContain('No properties match these filters')

    await wrapper.get('[data-testid="properties-empty"] button').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({}))
  })

  it('explains a missing permission and offers a retry on errors', async () => {
    signedIn(fail(403, 'forbidden'))
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="properties-error"]').text()).toContain(
        'You do not have access to the properties.',
      ),
    )
  })

  it('refreshes on demand', async () => {
    const calls = signedIn(page([property(1)]))
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="property-card"]').exists()).toBe(true),
    )
    const before = propertyCalls(calls).length

    await wrapper.get('[data-testid="properties-refresh"]').trigger('click')
    await vi.waitFor(() => expect(propertyCalls(calls).length).toBe(before + 1))
  })

  it('speaks French', async () => {
    setBrowserLanguages(['fr-FR'])
    signedIn(page([property(1)]))
    const { wrapper } = await mountAt('/fr/agency/properties')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="property-card"]').exists()).toBe(true),
    )
    const text = wrapper.text()
    expect(text).toContain('Propriétaire : Awa Koné 1')
    expect(text).toContain('3 chambres')
    expect(text).toContain('5 lots · 4 occupé(s) · 1 en rénovation')
    expect(text).toContain('le mois dernier')
    const statusPill = wrapper.get('[data-testid="status-filter"]')
    expect(statusPill.text()).toBe('Statut')
    expect(statusPill.attributes('aria-label')).toBe('Statut : Tous')
  })
})
