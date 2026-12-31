import { expect, test, type Page } from '@playwright/test'

import { mockApi, ok, paged } from './support/api'

const OVERVIEW = {
  kpis: { active_owners: 2, managed_properties: 3, occupancy_rate: 0, active_leases: 0 },
  portfolio: { total: 4, rented: 0, vacant: 4, maintenance: 0, reserved: 0 },
  leasing: {},
  mandates: { by_type: { rental: 2 } },
  to_watch: {},
  financial_cycle: { rent_collection_rate: 0, overdue_accounts: 0, transactions_to_reconcile: 0 },
  recent_activity: [
    { type: 'property', summary: 'Added Résidence Test', at: '2026-12-30T12:00:00Z' },
    { type: 'maintenance', summary: 'Leak reported', at: '2026-12-29T09:00:00Z' },
  ],
  last_updated: '2026-12-31T06:00:00Z',
}

const HELD = {
  key: 'payout_held:owner-1',
  kind: 'payout_held',
  group: 'action',
  entity_id: 'owner-1',
  payee_type: 'owner',
  payee_id: 'owner-1',
  payee_name: 'Awa Koné',
  amount: 0,
  currency: 'XOF',
  since: null,
  reference: '',
  batch_id: null,
  detail: '',
  assignee_id: null,
}

async function open(page: Page, path = '/en/agency') {
  const api = await mockApi(page, {
    'GET /reporting/agency-overview': ok(OVERVIEW),
    'GET /reporting/kpi-dashboard': ok({
      engagement_stats: { by_type_and_status: { rental: { active: 2 } } },
    }),
    'GET /payment-exceptions': ok({ items: [HELD], total: 1, currency: 'XOF' }),
    'GET /owners': paged([]),
    'GET /leases': paged([]),
  })
  await page.goto(path)
  await expect(page.getByTestId('dashboard')).toBeVisible()
  return api
}

test('shows the figures, the watch list and the quick actions', async ({ page }) => {
  await open(page)
  await expect(page.getByTestId('kpi-units')).toHaveText('4')
  await expect(page.getByTestId('portfolio-vacant')).toContainText('4')
  await expect(page.getByTestId('engagement-rental')).toHaveAttribute('aria-label', /Active: 2/)
  await expect(page.getByTestId('watch-item')).toContainText('Awa Koné')
  await expect(page.getByTestId('watch-item')).toContainText('Payout held')
  await expect(page.getByTestId('quick-actions').getByRole('link')).toHaveCount(6)
})

test('the activity tabs filter the list', async ({ page }) => {
  await open(page)
  const card = page.getByTestId('activity-card')
  await expect(page.getByTestId('activity-item')).toHaveCount(2)
  await card.getByRole('tab', { name: /^Maintenance/ }).click()
  await expect(page.getByTestId('activity-item')).toHaveText(/Leak reported/)
  await card.getByRole('tab', { name: /^Finance/ }).click()
  await expect(card).toContainText('No recent activity.')
})

test('filtered destinations apply their filter', async ({ page }) => {
  const api = await open(page)
  await page.getByRole('link', { name: 'View details: Active owners' }).click()
  await expect(page).toHaveURL(/\/en\/agency\/owners\?status=active/)
  await expect.poll(() => api.last('GET /owners')?.query.status).toBe('active')

  await page.goBack()
  await page.getByTestId('leasing-expiring').click()
  await expect(page).toHaveURL(/\/en\/agency\/leases\?expiring=1/)
  await expect.poll(() => api.last('GET /leases')?.query.expiring_in_days).toBe('60')
})

test('the activity tabs work from the keyboard', async ({ page }) => {
  await open(page)
  const card = page.getByTestId('activity-card')
  await card.getByRole('tab', { name: /^All/ }).focus()
  await page.keyboard.press('ArrowRight')
  await expect(card.getByRole('tab', { name: /^Maintenance/ })).toHaveAttribute(
    'aria-selected',
    'true',
  )
})

for (const width of [360, 900, 1440]) {
  test(`French in dark mode fits at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 })
    await page.addInitScript(() => localStorage.setItem('maagi.theme', 'dark'))
    await open(page, '/fr/agency')
    await expect(page.getByTestId('engagement-rental')).toBeVisible()
    await expect(page.locator('html')).toHaveClass(/dark/)
    expect(
      await page.locator('html').evaluate((el) => el.scrollWidth - el.clientWidth),
    ).toBeLessThanOrEqual(0)
  })
}
