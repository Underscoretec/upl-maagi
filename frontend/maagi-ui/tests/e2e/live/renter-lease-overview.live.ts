/**
 * Live end-to-end (real dev backend): /renter/lease/overview shows the signed-in renter's own lease from the
 * renter portal API (the agency GET /leases answers 403 to renters).
 *
 *   npx playwright test --project=live tests/e2e/live/renter-lease-overview.live.ts
 */
import { expect, test } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const RENTER = process.env.LIVE_RENTER_EMAIL || 'renter01@maagi-demo.com'

test('the lease overview shows the renter lease', async ({ page, request }) => {
  const login = await request.post(`${API}/api/v1/auth/login`, { data: { email: RENTER, password: PASSWORD } })
  const token = (await login.json()).data.access_token as string
  const mine = await (await request.get(`${API}/api/v1/renters/me/leases?status=active`, {
    headers: { Authorization: `Bearer ${token}` },
  })).json()
  const lease = (mine.data?.items ?? [])[0]
  test.skip(!lease, `${RENTER} has no active lease on this environment`)

  const agencyLeases: number[] = []
  page.on('response', (r) => {
    if (/\/api\/v1\/leases(\?|$)/.test(r.url())) agencyLeases.push(r.status())
  })

  await page.goto('/login')
  await page.fill('#identifier', RENTER)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })

  await page.goto('/renter/lease/overview')
  const card = page.locator('[data-testid="lease-card"]').filter({ hasText: lease.lease_number })
  await expect(card).toHaveCount(1, { timeout: 15_000 })
  await expect(card.locator('[data-testid="lease-property"]')).toHaveText(lease.property_name)
  if (lease.unit_number) await expect(card).toContainText(lease.unit_number)
  await expect(card.locator('[data-testid="lease-rent"]')).toContainText(String(lease.monthly_rent).slice(0, 3))
  expect(agencyLeases).toEqual([])
})
