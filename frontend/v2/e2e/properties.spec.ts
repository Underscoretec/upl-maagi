import { expect, test, type Page } from '@playwright/test'

import { fail, mockApi, ok, paged } from './support/api'

const OWNER = {
  id: 'owner-1',
  created_at: '2026-01-10T09:00:00Z',
  owner_type: 'individual',
  first_name: 'Awa',
  last_name: 'Koné',
  email: 'awa@example.com',
  phone: '+2250700000000',
  owner_code: 'P-00001',
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: 1,
}

const unit = (n: number, status: string, extra: Record<string, unknown> = {}) => ({
  id: `unit-${n}`,
  unit_number: `A${n}`,
  unit_type: 'apartment',
  bedrooms: 2,
  bathrooms: 1,
  status,
  ...extra,
})

const PROPERTY = {
  id: 'property-1',
  title: 'Résidence Test',
  property_type: 'villa',
  property_status: 'available',
  address: { street: 'Rue des Jardins', city: 'Abidjan', country: 'CI' },
  neighborhood: 'Cocody',
  city: 'Abidjan',
  country: 'CI',
  characteristics: { total_area: 120, bedrooms: 3, bathrooms: 2 },
  property_code: 'VTEST-1',
  owner_id: 'owner-1',
  is_multi_unit: true,
  total_units: 3,
  last_inspection_at: '2026-06-01T09:00:00Z',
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
        monthly_rent: 250000,
        balance: 75000,
        currency: 'XOF',
      },
    }),
    unit(2, 'available'),
    unit(3, 'rented', { market_rent: { amount: 150000, currency: 'XOF' } }),
  ],
}

const BASE = {
  'GET /properties': paged([PROPERTY]),
  'GET /properties/stats': ok({ total: 1, by_status: { available: 1 } }),
  'GET /owners': paged([OWNER]),
}

const rows = (page: Page) => page.getByTestId('property-card')
/** The "from" or "to" field of the open range filter. */
const range = (page: Page, end: 'min' | 'max') =>
  page.locator(`[data-slot="popover-content"] input[name="${end}"]`)

test.describe('properties list filters', () => {
  test('sends every filter to the server, with the sort, and keeps them in the URL', async ({
    page,
  }) => {
    const api = await mockApi(page, BASE)
    await page.goto(
      '/en/agency/properties?status=available&owner=owner-1&type=villa&value_min=1000&value_max=9000&bedrooms=2&area_min=40&city=Abidjan&sort=area',
    )
    await expect(rows(page)).toHaveCount(1)

    expect(api.last('GET /properties')?.query).toMatchObject({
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
    expect(api.last('GET /properties')?.query).not.toHaveProperty('max_area')
  })

  test('drops what the API would refuse instead of sending it', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await page.goto(
      '/en/agency/properties?type=castle&value_min=-5&bedrooms=2.5&area_min=abc&sort=__proto__',
    )
    await expect(rows(page)).toHaveCount(1)
    const query = api.last('GET /properties')!.query
    for (const key of ['type', 'min_price', 'min_bedrooms', 'min_area', 'sortBy']) {
      expect(query).not.toHaveProperty(key)
    }
  })

  test('applies a property type from the toolbar', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await page.goto('/en/agency/properties')
    await expect(rows(page)).toHaveCount(1)

    await page.getByTestId('type-filter').click()
    await page.getByRole('menuitemradio', { name: 'Villa' }).click()
    await expect(page).toHaveURL(/type=villa/)
    await expect.poll(() => api.last('GET /properties')?.query.type).toBe('villa')
  })

  test('applies a value range in the agency currency, from the toolbar', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await page.goto('/en/agency/properties')
    await expect(rows(page)).toHaveCount(1)

    await page.getByTestId('value-filter').click()
    await range(page, 'min').fill('1000')
    await range(page, 'max').fill('5000')
    await page
      .locator('[data-slot="popover-content"]')
      .getByRole('button', { name: 'Apply' })
      .click()

    await expect(page).toHaveURL(/value_min=1000/)
    await expect
      .poll(() => api.last('GET /properties')?.query)
      .toMatchObject({
        min_price: '1000',
        max_price: '5000',
      })
    await expect(page.getByTestId('value-filter')).toContainText('1,000 – 5,000')
  })

  test('uses the decimals of the agency currency (EUR: two)', async ({ page }) => {
    const api = await mockApi(page, {
      ...BASE,
      'GET /tenants/current': ok({ id: 't', name: 'A', currency: 'EUR', country: 'FR' }),
    })
    await page.goto('/en/agency/properties')
    await expect(rows(page)).toHaveCount(1)

    await page.getByTestId('value-filter').click()
    await range(page, 'min').fill('1500,50')
    await page
      .locator('[data-slot="popover-content"]')
      .getByRole('button', { name: 'Apply' })
      .click()
    // 1 500,50 EUR is 150050 in minor units.
    await expect.poll(() => api.last('GET /properties')?.query.min_price).toBe('150050')
  })

  test('refuses a range upside down, and a decimal XOF does not have', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await page.goto('/en/agency/properties')
    await expect(rows(page)).toHaveCount(1)
    const before = api.calls('GET /properties').length

    await page.getByTestId('area-filter').click()
    await range(page, 'min').fill('200')
    await range(page, 'max').fill('50')
    await page
      .locator('[data-slot="popover-content"]')
      .getByRole('button', { name: 'Apply' })
      .click()
    await expect(page.getByText('“To” must not be below “From”.')).toBeVisible()
    await expect(page).not.toHaveURL(/area_min/)

    await page.keyboard.press('Escape')
    await page.getByTestId('value-filter').click()
    await range(page, 'min').fill('1000,5')
    await page
      .locator('[data-slot="popover-content"]')
      .getByRole('button', { name: 'Apply' })
      .click()
    await expect(page.getByText('Too many decimals.')).toBeVisible()
    expect(api.calls('GET /properties').length).toBe(before)
  })

  test('filters by city, owner and status together, then clears them', async ({ page }) => {
    const api = await mockApi(page, { ...BASE, 'GET /properties': paged([]) })
    await page.goto('/en/agency/properties?status=draft&owner=owner-1&city=Abidjan')
    await expect(page.getByTestId('properties-empty')).toContainText(
      'No properties match these filters',
    )
    // Draft is a real status now, and owner and status apply together.
    expect(api.last('GET /properties')?.query).toMatchObject({
      status: 'draft',
      owner_id: 'owner-1',
      city: 'Abidjan',
    })
    await page.getByRole('button', { name: 'Clear filters' }).click()
    await expect(page).toHaveURL(/\/en\/agency\/properties$/)
  })

  test('sorts from the toolbar, and sends no sort for the default order', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await page.goto('/en/agency/properties')
    await expect(rows(page)).toHaveCount(1)
    expect(api.last('GET /properties')?.query).not.toHaveProperty('sortBy')

    await page.getByTestId('sort-filter').click()
    await page.getByRole('menuitemradio', { name: 'Highest value' }).click()
    await expect(page).toHaveURL(/sort=value/)
    await expect
      .poll(() => api.last('GET /properties')?.query)
      .toMatchObject({ sortBy: 'current_value', sortOrder: 'desc' })
  })
})

test.describe('properties list content', () => {
  test('shows no invented rent or repair figures', async ({ page }) => {
    await mockApi(page, BASE)
    await page.goto('/en/agency/properties')
    await expect(rows(page)).toHaveCount(1)
    await expect(rows(page).first()).not.toContainText('Rent collected')
    await expect(rows(page).first()).not.toContainText('Open repairs')
  })

  test('shows each unit’s tenant, rent and what is due, from the units alone', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await page.goto('/en/agency/properties')
    await page.getByTestId('property-units-toggle').click()

    const table = page.getByTestId('property-units')
    await expect(table).toContainText('Aya Traoré')
    await expect(table).toContainText('250,000')
    await expect(table).toContainText('Dec 20, 2025')
    await expect(page.getByTestId('unit-due-A1')).toContainText('75,000')
    // No lease: nothing due, and the asking rent where there is one.
    await expect(page.getByTestId('unit-due-A2')).toHaveText('—')
    await expect(table).toContainText('150,000')
    // One request for the units, none per lease.
    expect(api.calls('GET /leases')).toHaveLength(0)
  })
})

test.describe('fields that were missing', () => {
  const MULTI = {
    ...PROPERTY,
    ownership_model: 'co_ownership',
    units: [unit(1, 'available', { floor_number: 3 }), unit(2, 'available')],
  }

  test('shows the floor of each unit', async ({ page }) => {
    await mockApi(page, { ...BASE, 'GET /properties': paged([MULTI]) })
    await page.goto('/en/agency/properties')
    await page.getByTestId('property-units-toggle').click()
    await expect(page.getByTestId('unit-floor-A1')).toHaveText('3')
    // No floor on file: a dash, not 0.
    await expect(page.getByTestId('unit-floor-A2')).toHaveText('—')
    await expect(page.getByRole('columnheader', { name: 'Floor' })).toBeVisible()
  })

  test('shows how a multi-unit property is owned', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /properties/property-1': ok({ property: MULTI }),
      'GET /properties/property-1/units': ok({ units: MULTI.units }),
      'GET /properties/property-1/engagements': ok([]),
      'GET /owners/owner-1': ok(OWNER),
      'GET /leases': paged([]),
      'GET /expenses': paged([]),
    })
    await page.goto('/en/agency/properties/property-1')
    await expect(page.getByRole('region', { name: 'Characteristics' })).toContainText('Ownership')
    await expect(page.getByRole('region', { name: 'Characteristics' })).toContainText(
      'Co-ownership',
    )
  })

  test('shows deposit, payment terms and a safe contract link on the rental tab', async ({
    page,
  }) => {
    const lease = (n: number, extra: Record<string, unknown>) => ({
      id: `lease-${n}`,
      lease_number: `BAIL-000${n}`,
      unit_id: null,
      renter_name: `Aya Traoré ${n}`,
      monthly_rent: { amount: 250000, currency: 'XOF' },
      start_date: '2026-03-01T00:00:00Z',
      end_date: '2027-02-28T00:00:00Z',
      status: 'active',
      ...extra,
    })
    await mockApi(page, {
      ...BASE,
      'GET /properties/property-1': ok({
        property: { ...PROPERTY, is_multi_unit: false, units: null },
      }),
      'GET /properties/property-1/engagements': ok([]),
      'GET /owners/owner-1': ok(OWNER),
      'GET /expenses': paged([]),
      'GET /leases': paged([
        lease(1, {
          security_deposit: { amount: 500000, currency: 'XOF' },
          signed_contract_url: 'https://files.example.com/signed.pdf',
          lease_terms: { payment_day: 5, grace_period_days: 3, late_fee_percentage: 2 },
        }),
        lease(2, { contract_url: 'javascript:alert(1)' }),
        lease(3, {}),
      ]),
    })
    await page.goto('/en/agency/properties/property-1?tab=rental')
    const rows = page.getByTestId('lease-row')
    await expect(rows).toHaveCount(3)

    await expect(rows.nth(0).getByTestId('lease-deposit')).toContainText('500,000')
    await expect(rows.nth(0).getByTestId('lease-terms')).toHaveText(
      "Rent due on day 5 · 3 days' grace · 2% late fee",
    )
    const link = rows.nth(0).getByTestId('lease-contract-link')
    await expect(link).toHaveText('Signed contract')
    await expect(link).toHaveAttribute('href', 'https://files.example.com/signed.pdf')
    await expect(link).toHaveAttribute('rel', 'noopener noreferrer')

    // A contract with an unsafe address: "On file", never a link.
    await expect(rows.nth(1).getByTestId('lease-contract-onfile')).toBeVisible()
    await expect(rows.nth(1).getByTestId('lease-contract-link')).toHaveCount(0)
    // Nothing on file: dashes.
    await expect(rows.nth(2).getByTestId('lease-deposit')).toHaveText('—')
    await expect(rows.nth(2).getByTestId('lease-terms')).toHaveCount(0)
  })
})

test.describe('property page', () => {
  const DETAIL = {
    ...BASE,
    'GET /properties/property-1': ok({
      property: {
        ...PROPERTY,
        is_multi_unit: false,
        units: null,
        landmark: 'Behind the Cocody market',
        virtual_tour_url: 'https://tour.example.com/villa',
        gps: { latitude: 5.36, longitude: -4.0083 },
      },
    }),
    'GET /properties/property-1/engagements': ok([]),
    'GET /owners/owner-1': ok(OWNER),
    'GET /leases': paged([]),
    'GET /expenses': paged([]),
  }

  test('shows the landmark and a virtual tour link that opens safely in a new tab', async ({
    page,
  }) => {
    await mockApi(page, DETAIL)
    await page.goto('/en/agency/properties/property-1')
    const header = page.getByTestId('property-detail-header')
    await expect(header).toContainText('Near Behind the Cocody market')
    const link = page.getByTestId('property-tour-link')
    await expect(link).toHaveAttribute('href', 'https://tour.example.com/villa')
    await expect(link).toHaveAttribute('target', '_blank')
    await expect(link).toHaveAttribute('rel', 'noopener noreferrer')
  })

  test('never turns a non-https tour address into a link', async ({ page }) => {
    await mockApi(page, {
      ...DETAIL,
      'GET /properties/property-1': ok({
        property: {
          ...PROPERTY,
          is_multi_unit: false,
          units: null,
          virtual_tour_url: 'javascript:alert(1)',
        },
      }),
    })
    await page.goto('/en/agency/properties/property-1')
    await expect(page.getByTestId('property-detail-header')).toContainText('Résidence Test')
    await expect(page.getByTestId('property-tour-link')).toHaveCount(0)
  })

  const UNIT_STATS = {
    property_id: 'property-1',
    total_units: 4,
    available_units: 1,
    rented_units: 3,
    owner_occupied_units: 0,
    maintenance_units: 0,
    renovation_units: 0,
    reserved_units: 0,
    inactive_units: 0,
    occupancy_rate: 75,
  }

  test('shows the occupancy the API computes, with the units behind it', async ({ page }) => {
    const api = await mockApi(page, {
      ...DETAIL,
      'GET /properties/property-1/units/stats': ok(UNIT_STATS),
    })
    await page.goto('/en/agency/properties/property-1')
    await expect(page.getByTestId('kpi-occupancy')).toContainText('75%')
    await expect(page.getByTestId('kpi-occupancy-hint')).toHaveText('3 of 4 units let')
    expect(api.calls('GET /properties/property-1/units/stats')).toHaveLength(1)
  })

  test('keeps the page working and falls back when the statistics fail', async ({ page }) => {
    await mockApi(page, {
      ...DETAIL,
      'GET /properties/property-1': ok({
        property: {
          ...PROPERTY,
          is_multi_unit: false,
          units: null,
          property_status: 'fully_rented',
        },
      }),
      'GET /properties/property-1/units/stats': fail(500, 'server_error'),
    })
    await page.goto('/en/agency/properties/property-1')
    await expect(page.getByTestId('property-detail-header')).toBeVisible()
    // No figure from the API: the single-unit property’s status decides, and no hint is claimed.
    await expect(page.getByTestId('kpi-occupancy')).toContainText('100%', { timeout: 10000 })
    await expect(page.getByTestId('kpi-occupancy-hint')).toHaveCount(0)
  })

  test('shows a dash when no unit can be let', async ({ page }) => {
    await mockApi(page, {
      ...DETAIL,
      'GET /properties/property-1/units/stats': ok({
        ...UNIT_STATS,
        total_units: 2,
        rented_units: 0,
        available_units: 0,
        owner_occupied_units: 2,
        occupancy_rate: 0,
      }),
    })
    await page.goto('/en/agency/properties/property-1')
    await expect(page.getByTestId('kpi-occupancy-hint')).toHaveText('No unit to let')
    await expect(page.getByTestId('kpi-occupancy')).toContainText('—')
  })

  test('has three figure cards: rent collected is gone until the API has it', async ({ page }) => {
    await mockApi(page, DETAIL)
    await page.goto('/en/agency/properties/property-1')
    await expect(page.getByTestId('property-kpis')).toBeVisible()
    await expect(page.getByTestId('kpi-rentCollected')).toHaveCount(0)
    await expect(page.getByTestId('kpi-occupancy')).toBeVisible()
  })
})

test.describe('new property', () => {
  test('puts a new property in the agency’s own country', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /tenants/current': ok({ id: 't', name: 'Teranga', currency: 'XOF', country: 'SN' }),
    })
    await page.goto('/en/agency/properties/new')
    // The field is read-only and shows the agency's country.
    await expect(page.getByTestId('property-country')).toHaveValue(/Senegal/)
  })

  test('saves nothing, and says why, when the agency cannot be loaded', async ({ page }) => {
    const api = await mockApi(page, {
      ...BASE,
      'GET /tenants/current': fail(500, 'server_error'),
      'POST /properties': ok({ property: PROPERTY }),
    })
    await page.goto('/en/agency/properties/new')
    await page.getByTestId('property-type').click()
    await page.getByTestId('property-type-land').click()
    await page.locator('input[name="title"]').fill('Terrain Test')
    await page.getByTestId('property-draft').click()

    await expect(page.getByText('currency could not be loaded', { exact: false })).toBeVisible()
    expect(api.calls('POST /properties')).toHaveLength(0)
  })
})
