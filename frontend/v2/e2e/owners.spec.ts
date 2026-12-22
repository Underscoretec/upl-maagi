import { expect, test } from '@playwright/test'

import { fail, mockApi, ok, paged } from './support/api'

const OWNER = {
  id: 'owner-1',
  created_at: '2026-01-10T09:00:00Z',
  first_name: 'Awa',
  last_name: 'Koné',
  email: 'awa@example.com',
  phone: '+2250700000000',
  owner_type: 'individual',
  owner_code: 'P-00001',
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: 2,
}

const STATS = {
  total: { count: 13, previous_month: 10, change: 3, change_percent: 30 },
  by_status: { active: { count: 12, previous_month: 10, change: 2, change_percent: 20 } },
  by_owner_type: {
    individual: { count: 9, previous_month: 8, change: 1, change_percent: 12.5 },
    company: { count: 3, previous_month: 2, change: 1, change_percent: 50 },
    trust: { count: 1, previous_month: 0, change: 1 },
  },
}

test.describe('owners list', () => {
  test('shows the real counts from GET /owners/stats, not invented numbers', async ({ page }) => {
    await mockApi(page, { 'GET /owners': paged([OWNER]), 'GET /owners/stats': ok(STATS) })
    await page.goto('/en/agency/owners')

    await expect(page.getByTestId('owner-kpi-total')).toContainText('13')
    await expect(page.getByTestId('owner-kpi-active')).toContainText('12')
    await expect(page.getByTestId('owner-kpi-individual')).toContainText('9')
    // Corporate = every type but individual: company 3 + trust 1.
    await expect(page.getByTestId('owner-kpi-corporate')).toContainText('4')
    await expect(page.getByTestId('owner-kpi-total')).toContainText('+30%')
  })

  test('shows a dash when the statistics fail, and the list still works', async ({ page }) => {
    await mockApi(page, {
      'GET /owners': paged([OWNER]),
      'GET /owners/stats': fail(500, 'server_error'),
    })
    await page.goto('/en/agency/owners')
    await expect(page.getByTestId('owner-row')).toHaveCount(1)
    await expect(page.getByTestId('owner-kpi-total')).toContainText('—')
  })

  test('has no invented contact person or manager column', async ({ page }) => {
    await mockApi(page, { 'GET /owners': paged([OWNER]), 'GET /owners/stats': ok(STATS) })
    await page.goto('/en/agency/owners')
    await expect(page.getByTestId('owner-row')).toHaveCount(1)
    await expect(page.getByRole('columnheader', { name: 'Contact person' })).toHaveCount(0)
    await expect(page.getByText('Fatou Dosso')).toHaveCount(0)
  })

  test('filters by owner type on the server and keeps it in the URL', async ({ page }) => {
    const api = await mockApi(page, {
      'GET /owners': paged([OWNER]),
      'GET /owners/stats': ok(STATS),
    })
    await page.goto('/en/agency/owners')
    await expect(page.getByTestId('owner-row')).toHaveCount(1)

    await page.getByTestId('type-filter').click()
    await page.getByRole('menuitemradio', { name: 'Company' }).click()

    await expect(page).toHaveURL(/type=company/)
    await expect.poll(() => api.last('GET /owners')?.query.owner_type).toBe('company')

    // Reloading keeps the filter.
    await page.reload()
    await expect(page.getByTestId('type-filter')).toContainText('Company')
  })

  test('ignores an owner type the API does not know', async ({ page }) => {
    const api = await mockApi(page, {
      'GET /owners': paged([OWNER]),
      'GET /owners/stats': ok(STATS),
    })
    await page.goto('/en/agency/owners?type=alien')
    await expect(page.getByTestId('owner-row')).toHaveCount(1)
    expect(api.last('GET /owners')?.query).not.toHaveProperty('owner_type')
  })
})

test.describe('new owner', () => {
  async function fillCompany(page: import('@playwright/test').Page) {
    await page.goto('/en/agency/owners/new')
    await page.getByTestId('owner-type-company').click()
    await page.locator('input[name="company_name"]').fill('Baobab Immobilier')
    await page.locator('input[name="manager_name"]').fill('Yao Kouadio')
    await page.locator('input[name="email"]').fill('contact@baobab.example')
  }

  const CREATED = {
    ...OWNER,
    id: 'owner-9',
    owner_type: 'company',
    first_name: '',
    last_name: '',
    company_name: 'Baobab Immobilier',
    owner_code: 'P-00042',
  }

  test('puts a backend phone error on the phone field, in the user’s words', async ({ page }) => {
    await mockApi(page, {
      'GET /owners': paged([]),
      'GET /owners/stats': ok(STATS),
      'POST /owners': fail(400, 'INVALID_PHONE', 'phone: bad format (backend text)'),
    })
    await fillCompany(page)
    await page.getByTestId('owner-form-submit').click()

    await expect(page.getByText('Enter a valid phone number', { exact: false })).toBeVisible()
    // The backend's own text is never shown.
    await expect(page.getByText('backend text')).toHaveCount(0)
  })

  test('says on the list when the portal invitation could not be sent', async ({ page }) => {
    await mockApi(page, {
      'GET /owners': paged([]),
      'GET /owners/stats': ok(STATS),
      'POST /owners': ok({
        ...CREATED,
        invitation_status: 'failed',
        invitation_error: 'dial tcp 10.0.0.5:587: connection refused',
      }),
    })
    await fillCompany(page)
    await page.getByTestId('owner-form-submit').click()

    const notice = page.getByTestId('owner-notice')
    await expect(notice).toContainText('Baobab Immobilier was added with ID P-00042.')
    await expect(notice).toContainText('The portal invitation could not be sent.')
    await expect(notice).not.toContainText('connection refused')
    await expect(page.getByTestId('owner-notice-invite')).toHaveAttribute(
      'href',
      '/en/agency/owners/owner-9',
    )
  })

  test('confirms a sent invitation', async ({ page }) => {
    await mockApi(page, {
      'GET /owners': paged([]),
      'GET /owners/stats': ok(STATS),
      'POST /owners': ok({ ...CREATED, invitation_status: 'pending' }),
    })
    await fillCompany(page)
    await page.getByTestId('owner-form-submit').click()
    await expect(page.getByTestId('owner-notice')).toContainText('The portal invitation was sent.')
  })
})

test.describe('owner page', () => {
  const DETAIL = {
    ...OWNER,
    version: 1,
    invitation_status: 'none',
    has_linked_user: false,
    has_identity_docs: false,
    owner_type: 'company',
    first_name: '',
    last_name: '',
    company_name: 'Baobab Immobilier',
    manager_name: 'Yao Kouadio',
    salutation: null,
    manager_salutation: 'mrs',
  }
  const handlers = (owner: Record<string, unknown>) => ({
    'GET /owners': paged([OWNER]),
    'GET /owners/stats': ok(STATS),
    'GET /owners/owner-1': ok(owner),
    'GET /owners/owner-1/bank-accounts': ok([]),
    'GET /owners/owner-1/documents': paged([]),
    'GET /owners/owner-1/properties': ok({ properties: [], total: 0 }),
  })

  test('shows the title of the representative, and the owner’s own when there is one', async ({
    page,
  }) => {
    await mockApi(page, handlers({ ...DETAIL, salutation: 'dr' }))
    await page.goto('/en/agency/owners/owner-1')
    await expect(page.getByTestId('owner-manager-name')).toHaveText('Mrs Yao Kouadio')
    await expect(page.getByTestId('owner-salutation')).toHaveText('Dr')
  })

  test('shows no title row when there is none, and never an unknown code', async ({ page }) => {
    await mockApi(page, handlers({ ...DETAIL, manager_salutation: '<b>sir</b>' }))
    await page.goto('/en/agency/owners/owner-1')
    await expect(page.getByTestId('owner-manager-name')).toHaveText('Yao Kouadio')
    await expect(page.getByTestId('owner-salutation')).toHaveCount(0)
  })

  test('words the title in French', async ({ page }) => {
    await mockApi(page, handlers(DETAIL))
    await page.goto('/fr/agency/owners/owner-1')
    await expect(page.getByTestId('owner-manager-name')).toHaveText('Mme Yao Kouadio')
  })
})
