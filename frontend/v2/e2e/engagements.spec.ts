import { expect, test, type Page } from '@playwright/test'

import { fail, mockApi, ok, paged } from './support/api'

const engagement = (n: number, extra: Record<string, unknown> = {}) => ({
  id: `eng-${n}`,
  reference: `ENG-00${n}`,
  property_id: 'property-1',
  owner_id: 'owner-1',
  engagement_type: 'rental',
  status: 'active',
  start_date: '2026-03-01T00:00:00Z',
  end_date: null,
  commission_type: 'percent',
  commission_rate: 8,
  property_title: 'Résidence Test',
  property_neighborhood: 'Cocody',
  property_city: 'Abidjan',
  owner_name: 'Awa Koné',
  created_at: '2026-02-01T09:00:00Z',
  updated_at: '2026-02-01T09:00:00Z',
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
  characteristics: { total_area: 120, bedrooms: 3, bathrooms: 2 },
  property_code: 'VTEST-1',
  owner_id: 'owner-1',
  is_multi_unit: false,
}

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

const BASE = {
  'GET /engagements': paged([engagement(1)]),
  'GET /engagements/statistics': ok({
    total: 1,
    by_status: { active: 1 },
    by_type: { rental: 1 },
    by_type_and_status: {},
    expiring_soon: 0,
    drafts_count: 0,
    properties_without_active_rental: 0,
  }),
  'GET /properties': paged([PROPERTY]),
  'GET /properties/property-1': ok({ property: PROPERTY }),
  'GET /properties/property-1/engagements': ok([engagement(1)]),
  'GET /owners/owner-1': ok(OWNER),
}

const lease = (n: number, status: string) => ({
  id: `lease-${n}`,
  lease_number: `BAIL-000${n}`,
  unit_id: null,
  renter_name: `Aya Traoré ${n}`,
  monthly_rent: { amount: 250000, currency: 'XOF' },
  start_date: '2026-03-01T00:00:00Z',
  end_date: '2027-02-28T00:00:00Z',
  status,
})

/** Pick a day in the open calendar of a date field. */
async function pickAnyDay(page: Page, testid: string) {
  await page.getByTestId(testid).click()
  await page.locator('[data-reka-calendar-cell-trigger]:not([data-outside-view])').first().click()
}

test.describe('engagement dates', () => {
  test('locks the start date of an active engagement, with a hint', async ({ page }) => {
    await mockApi(page, { ...BASE, 'GET /engagements/eng-1': ok(engagement(1)) })
    await page.goto('/en/agency/engagements/eng-1/edit')
    await expect(page.getByTestId('engagement-form')).toBeVisible()
    await expect(page.getByTestId('engagement-start')).toBeDisabled()
    await expect(page.getByText("The start date can't change", { exact: false })).toBeVisible()
  })

  test('locks it for a paused engagement too', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1, { status: 'paused' })),
    })
    await page.goto('/en/agency/engagements/eng-1/edit')
    await expect(page.getByTestId('engagement-start')).toBeDisabled()
  })

  test('leaves the start date editable on a draft', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1, { status: 'draft' })),
    })
    await page.goto('/en/agency/engagements/eng-1/edit')
    await expect(page.getByTestId('engagement-form')).toBeVisible()
    await expect(page.getByTestId('engagement-start')).toBeEnabled()
  })

  test('saves the notes of an active engagement without sending the locked start date', async ({
    page,
  }) => {
    const api = await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1)),
      'PATCH /engagements/eng-1': ok(engagement(1, { notes: 'Keys at the agency' })),
    })
    await page.goto('/en/agency/engagements/eng-1/edit')
    await page.getByTestId('engagement-notes').fill('Keys at the agency')
    await page.getByTestId('engagement-save').click()

    await expect(page).toHaveURL(/\/en\/agency\/engagements\/eng-1$/)
    const body = api.last('PATCH /engagements/eng-1')?.body as Record<string, unknown>
    expect(body).toMatchObject({ notes: 'Keys at the agency' })
    expect(body).not.toHaveProperty('start_date')
  })

  test('explains a refused start date change in the user’s words', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1)),
      'PATCH /engagements/eng-1': fail(400, 'ENGAGEMENT_START_DATE_LOCKED', 'raw backend text'),
    })
    await page.goto('/en/agency/engagements/eng-1/edit')
    await page.getByTestId('engagement-notes').fill('x')
    await page.getByTestId('engagement-save').click()
    const alert = page.getByTestId('engagement-form-error')
    await expect(alert).toContainText("The start date can't change once the engagement is active")
    await expect(alert).not.toContainText('raw backend text')
  })
})

test.describe('new engagement errors', () => {
  test('says the property has no owner, instead of "could not be saved"', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'POST /engagements': fail(400, 'ENGAGEMENT_PROPERTY_HAS_NO_OWNER', 'property has no owner'),
    })
    await page.goto('/en/agency/engagements/new?property_id=property-1&type=rental')
    await expect(page.getByTestId('engagement-property')).toContainText('Résidence Test')
    await pickAnyDay(page, 'engagement-start')
    await page.getByTestId('commission-rate').fill('8')
    await page.getByTestId('engagement-save').click()

    await expect(page.getByTestId('engagement-form-error')).toContainText(
      'This property has no owner',
    )
  })
})

test.describe('engagement page: fields that were missing', () => {
  test('puts the owner’s title before their name', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1, { owner_salutation: 'mrs' })),
      'GET /leases': paged([]),
    })
    await page.goto('/en/agency/engagements/eng-1')
    await expect(page.getByTestId('engagement-owner')).toHaveText('Mrs Awa Koné')
  })

  test('shows no title for a company, or for a code it does not know', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1, { owner_salutation: 'sir' })),
      'GET /leases': paged([]),
    })
    await page.goto('/en/agency/engagements/eng-1')
    await expect(page.getByTestId('engagement-owner')).toHaveText('Awa Koné')
  })

  test('shows deposit, terms and the contract of each lease', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1)),
      'GET /leases': paged([
        {
          ...lease(1, 'active'),
          security_deposit: { amount: 750000, currency: 'XOF' },
          contract_url: 'https://files.example.com/contract.pdf',
          lease_terms: { payment_day: 1, grace_period_days: 1, late_fee_percentage: 0 },
        },
      ]),
    })
    await page.goto('/en/agency/engagements/eng-1')
    const row = page.getByTestId('engagement-lease-row')
    await expect(row.getByTestId('lease-deposit')).toContainText('Deposit')
    await expect(row.getByTestId('lease-deposit')).toContainText('750,000')
    await expect(row.getByTestId('lease-terms')).toHaveText("Rent due on day 1 · 1 day's grace")
    await expect(row.getByTestId('lease-contract-link')).toHaveText('Contract')
    await expect(row.getByTestId('lease-contract-link')).toHaveAttribute('target', '_blank')
  })
})

test.describe('engagement page', () => {
  test('lists the leases signed under a rental engagement', async ({ page }) => {
    const api = await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1)),
      'GET /leases': ok({
        items: [lease(1, 'active'), lease(2, 'expired')],
        total: 52,
        page: 1,
        page_size: 50,
        total_pages: 2,
        has_next: true,
        has_previous: false,
      }),
    })
    await page.goto('/en/agency/engagements/eng-1')

    const rows = page.getByTestId('engagement-lease-row')
    await expect(rows).toHaveCount(2)
    await expect(rows.first()).toContainText('BAIL-0001')
    await expect(rows.first()).toContainText('Aya Traoré 1')
    await expect(rows.first()).toContainText('250,000')
    await expect(rows.first()).toContainText('Active')
    await expect(page.getByTestId('engagement-leases-more')).toHaveText('and 50 more leases')
    expect(api.last('GET /leases')?.query).toMatchObject({ engagement_id: 'eng-1' })
  })

  test('says so when no lease was signed yet', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1)),
      'GET /leases': paged([]),
    })
    await page.goto('/en/agency/engagements/eng-1')
    await expect(page.getByTestId('engagement-leases')).toContainText(
      'No lease has been signed under this engagement yet.',
    )
  })

  test('keeps the page and offers a retry when the leases cannot be loaded', async ({ page }) => {
    await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1)),
      'GET /leases': fail(403, 'forbidden'),
    })
    await page.goto('/en/agency/engagements/eng-1')
    await expect(page.getByTestId('engagement-leases')).toContainText(
      'The leases could not be loaded.',
    )
    await expect(
      page.getByTestId('engagement-leases').getByRole('button', { name: 'Try again' }),
    ).toBeVisible()
    await expect(page.getByTestId('engagement-detail-header')).toBeVisible()
  })

  test('has no leases card for a sales engagement, and asks for no leases', async ({ page }) => {
    const api = await mockApi(page, {
      ...BASE,
      'GET /engagements/eng-1': ok(engagement(1, { engagement_type: 'sales' })),
    })
    await page.goto('/en/agency/engagements/eng-1')
    await expect(page.getByTestId('engagement-detail-header')).toBeVisible()
    await expect(page.getByTestId('engagement-leases')).toHaveCount(0)
    expect(api.calls('GET /leases')).toHaveLength(0)
  })
})

test.describe('engagements list', () => {
  test('asks the server for the engagements ending soon', async ({ page }) => {
    const api = await mockApi(page, BASE)
    await page.goto('/en/agency/engagements?expiring=1')
    await expect(page.getByTestId('engagements-table')).toBeVisible()
    expect(api.last('GET /engagements')?.query).toMatchObject({ expiring: 'true' })
  })
})
