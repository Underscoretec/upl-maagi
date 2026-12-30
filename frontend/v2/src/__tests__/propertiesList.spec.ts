import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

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

  it('combines owner and status: the backend applies both', () => {
    expect(filtersFromQuery({ owner: 'owner-1', status: 'available' })).toEqual({
      page: 1,
      ownerId: 'owner-1',
      status: 'available',
    })
  })

  it('reads draft, type, value, bedrooms, area, city and sort', () => {
    expect(
      filtersFromQuery({
        status: 'draft',
        type: 'villa',
        value_min: '1000000',
        value_max: '5000000',
        bedrooms: '3',
        area_min: '50.5',
        area_max: '200',
        city: '  Abidjan ',
        sort: 'value',
      }),
    ).toEqual({
      page: 1,
      status: 'draft',
      type: 'villa',
      minValue: 1_000_000,
      maxValue: 5_000_000,
      minBedrooms: 3,
      minArea: 50.5,
      maxArea: 200,
      city: 'Abidjan',
      sort: 'value',
    })
  })

  it('drops what the API would refuse instead of sending it', () => {
    expect(
      filtersFromQuery({
        type: 'castle',
        value_min: '-5',
        value_max: '1e9',
        bedrooms: '2.5',
        area_min: 'abc',
        city: '   ',
        // The default order, and anything that is not one of ours.
        sort: 'newest',
      }),
    ).toEqual({ page: 1 })
    expect(filtersFromQuery({ sort: 'constructor' })).toEqual({ page: 1 })
    expect(filtersFromQuery({ sort: '__proto__' })).toEqual({ page: 1 })
    // Upside down: the "to" end is dropped, the "from" end kept.
    expect(filtersFromQuery({ value_min: '500', value_max: '100' })).toEqual({
      page: 1,
      minValue: 500,
    })
    expect(filtersFromQuery({ city: 'x'.repeat(150) }).city).toHaveLength(100)
  })
})

describe('properties search', () => {
  it('searches on the server after a pause, keeping the other filters, from page 1', async () => {
    const calls = signedIn(page([property(1)], 45))
    const { wrapper } = await mountAt('/en/agency/properties?page=2&type=villa')
    await vi.waitFor(() => expect(propertyCalls(calls)).toHaveLength(1))
    await wrapper.get('[data-testid="properties-search"] input').setValue('cocody')
    expect(propertyCalls(calls)).toHaveLength(1)
    await vi.waitFor(() => expect(router.currentRoute.value.query.search).toBe('cocody'), {
      timeout: 2000,
    })
    expect(router.currentRoute.value.query.page).toBeUndefined()
    await vi.waitFor(() =>
      expect(lastCall(propertyCalls(calls))?.query).toMatchObject({
        search: 'cocody',
        type: 'villa',
        include: 'units',
      }),
    )
  })

  it('searches at once on Enter, and shows the empty state that offers to clear', async () => {
    const calls = signedIn((_body, _init, query) => (query.search ? page([]) : page([property(1)])))
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() => expect(propertyCalls(calls)).toHaveLength(1))
    const input = wrapper.get('[data-testid="properties-search"] input')
    await input.setValue('nowhere')
    await input.trigger('keydown', { key: 'Enter' })
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="properties-empty"]').text()).toContain(
        'No properties match these filters',
      ),
    )
  })
})

describe('properties filters sent to the API', () => {
  it('sends every filter in the URL, with the sort column and order', async () => {
    const calls = signedIn(page([property(1)]))
    await mountAt(
      '/en/agency/properties?status=available&owner=owner-1&type=villa&value_min=1000&value_max=9000&bedrooms=2&area_min=40&city=Abidjan&sort=area',
    )
    await vi.waitFor(() => expect(propertyCalls(calls)).toHaveLength(1))
    expect(propertyCalls(calls)[0]?.query).toMatchObject({
      status: 'available',
      owner_id: 'owner-1',
      type: 'villa',
      min_price: '1000',
      max_price: '9000',
      min_bedrooms: '2',
      min_area: '40',
      city: 'Abidjan',
      sortBy: 'total_area',
      sortOrder: 'desc',
    })
    // Nothing that was not asked for.
    expect(propertyCalls(calls)[0]?.query).not.toHaveProperty('max_area')
  })

  it('sends no sort for the default order', async () => {
    const calls = signedIn(page([property(1)]))
    await mountAt('/en/agency/properties')
    await vi.waitFor(() => expect(propertyCalls(calls)).toHaveLength(1))
    expect(propertyCalls(calls)[0]?.query).not.toHaveProperty('sortBy')
  })

  it('shows “Clear filters” in the toolbar only while a filter applies, and clears them all', async () => {
    const calls = signedIn(page([property(1)]))
    const { wrapper } = await mountAt('/en/agency/properties?sort=area')
    await vi.waitFor(() => expect(propertyCalls(calls)).toHaveLength(1))
    // The order alone is not a filter.
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false)

    await router.replace('/en/agency/properties?type=villa&bedrooms=2&city=Abidjan&search=cocody')
    const clear = await vi.waitFor(() => wrapper.get('[data-testid="clear-filters"]'))
    await clear.trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({}))
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false),
    )
  })

  it('applies a type from the toolbar, from page 1', async () => {
    const calls = signedIn(page([property(1)], 45))
    const { wrapper } = await mountAt('/en/agency/properties?page=2')
    await vi.waitFor(() => expect(propertyCalls(calls)).toHaveLength(1))
    await wrapper.get('[data-testid="type-filter"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
    const item = [...document.querySelectorAll('[role="menuitemradio"]')].find(
      (el) => el.textContent?.trim() === 'Villa',
    )
    item!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await vi.waitFor(() => expect(router.currentRoute.value.query.type).toBe('villa'))
    expect(router.currentRoute.value.query.page).toBeUndefined()
    await vi.waitFor(() =>
      expect(lastCall(propertyCalls(calls))?.query).toMatchObject({ type: 'villa' }),
    )
  })
})

/** Open a filter's popover, type in its fields (by label), and apply. */
async function fillRange(
  wrapper: Awaited<ReturnType<typeof mountAt>>['wrapper'],
  testid: string,
  from: string,
  to: string,
) {
  await wrapper.get(`[data-testid="${testid}"]`).trigger('click')
  await flushPromises()
  const inputs = [
    ...document.querySelectorAll<HTMLInputElement>('[data-slot="popover-content"] input'),
  ]
  expect(inputs).toHaveLength(2)
  for (const [input, value] of [
    [inputs[0]!, from],
    [inputs[1]!, to],
  ] as const) {
    input.value = value
    input.dispatchEvent(new Event('input', { bubbles: true }))
  }
  await flushPromises()
  document.querySelector<HTMLFormElement>('[data-slot="popover-content"] form')!.requestSubmit()
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}

describe('range filters', () => {
  it('sends the value range in minor units of the agency currency (EUR: two decimals)', async () => {
    const calls = signedIn(page([property(1)]), {
      'GET /tenants/current': ok({ id: 't', name: 'A', currency: 'EUR', country: 'FR' }),
    })
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() => expect(propertyCalls(calls)).toHaveLength(1))
    await fillRange(wrapper, 'value-filter', '1500,50', '2000')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.query).toMatchObject({
        value_min: '150050',
        value_max: '200000',
      }),
    )
    await vi.waitFor(() =>
      expect(lastCall(propertyCalls(calls))?.query).toMatchObject({
        min_price: '150050',
        max_price: '200000',
      }),
    )
  })

  it('refuses a range upside down, and sends nothing', async () => {
    const calls = signedIn(page([property(1)]))
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() => expect(propertyCalls(calls)).toHaveLength(1))
    await fillRange(wrapper, 'area-filter', '200', '50')
    expect(document.body.textContent).toContain('“To” must not be below “From”.')
    expect(router.currentRoute.value.query.area_min).toBeUndefined()
    expect(propertyCalls(calls)).toHaveLength(1)
  })

  it('refuses decimals the currency does not have (XOF has none)', async () => {
    const calls = signedIn(page([property(1)]))
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() => expect(propertyCalls(calls)).toHaveLength(1))
    await fillRange(wrapper, 'value-filter', '1000,5', '')
    expect(document.body.textContent).toContain('Too many decimals.')
    expect(router.currentRoute.value.query.value_min).toBeUndefined()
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

  it('shows the open repairs of each property, and a dash for rent collected (no API figure)', async () => {
    const calls = signedIn(page([property(1)]), {
      'GET /maintenance/requests': ok({ requests: [], total: 2, page: 1, page_size: 1 }),
    })
    const { wrapper } = await mountAt('/en/agency/properties')
    const repairs = () => wrapper.get('[data-testid="property-open-repairs"]')
    await vi.waitFor(() => expect(repairs().text()).toBe('2'))

    expect(calls.find((call) => call.route === 'GET /maintenance/requests')?.query).toEqual({
      propertyId: 'property-1',
      status:
        'submitted,reviewing,assessing,approved,assigned,scheduled,in_progress,on_hold,follow_up',
      page: '1',
      page_size: '1',
    })
    expect(repairs().get('span').classes()).toContain('text-warning')
    const rent = wrapper.get('[data-testid="property-rent-collected"]')
    expect(rent.text()).toContain('—')
    expect(rent.text()).toContain('Not available yet')
  })

  it('shows a dash for open repairs when they cannot be loaded', async () => {
    signedIn(page([property(1)]), { 'GET /maintenance/requests': fail(403, 'forbidden') })
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="property-open-repairs"]').text()).toBe('—'),
    )
  })

  it('adds up the rooms of the units for a building that has none of its own', async () => {
    signedIn(
      page([
        property(1, {
          property_type: 'building',
          characteristics: { total_area: 260, bedrooms: 0, bathrooms: 0 },
          total_units: 2,
          units: [
            unit(1, 'available', { bedrooms: 2, bathrooms: 1 }),
            unit(2, 'available', { bedrooms: 3, bathrooms: 2 }),
          ],
        }),
      ]),
    )
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() => wrapper.get('[data-testid="property-card"]'))

    const facts = wrapper.get('[aria-label="Characteristics"]').findAll('li')
    expect(facts.map((fact) => fact.text())).toEqual(['260 m²', '3 bathrooms', '5 bedrooms'])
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

  it('expands the units of a property into a table with their tenants, from the units alone', async () => {
    const leased = property(1, {
      units: [
        unit(1, 'rented', {
          current_lease: {
            lease_id: 'lease-1',
            lease_number: 'BAIL-0001',
            status: 'active',
            renter_name: 'Aya Traoré',
            start_date: '2026-01-01T00:00:00Z',
            end_date: '2026-12-31T00:00:00Z',
            move_in_date: '2025-12-20T00:00:00Z',
            monthly_rent: 250_000,
            balance: 75_000,
            currency: 'XOF',
          },
        }),
        unit(2, 'rented'),
        unit(3, 'owner_occupied'),
        unit(4, 'rented', { market_rent: { amount: 150_000, currency: 'XOF' } }),
        unit(5, 'renovation'),
      ],
    })
    const calls = signedIn(page([leased]))
    const { wrapper } = await mountAt('/en/agency/properties')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="property-units-toggle"]').exists()).toBe(true),
    )
    expect(wrapper.find('[data-testid="property-units"]').exists()).toBe(false)

    await wrapper.get('[data-testid="property-units-toggle"]').trigger('click')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="property-units"]').text()).toContain('Aya Traoré'),
    )
    const rows = wrapper.findAll('[data-testid="unit-row"]')
    expect(rows).toHaveLength(5)
    expect(rows[0]!.text()).toContain('A1')
    expect(rows[0]!.text()).toContain('Occupied')
    expect(rows[0]!.text()).toContain('250,000')
    expect(rows[0]!.text()).toContain('Dec 20, 2025')
    expect(rows[0]!.text()).toContain('Dec 31, 2026')
    // What the renter owes now.
    expect(wrapper.get('[data-testid="unit-due-A1"]').text()).toContain('75,000')
    // No lease: no tenant and nothing due, the asking rent when there is one.
    expect(wrapper.get('[data-testid="unit-due-A2"]').text()).toBe('—')
    expect(rows[3]!.text()).toContain('150,000')
    expect(rows[4]!.text()).toContain('Renovation')
    // The lease details come with the units: no request per lease.
    expect(calls.some((call) => call.route === 'GET /leases')).toBe(false)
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
