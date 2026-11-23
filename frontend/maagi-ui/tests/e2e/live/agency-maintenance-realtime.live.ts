/**
 * Live end-to-end (real dev backend): an agency user has the maintenance request list open; a renter
 * submits a request from the portal; it appears on the agency page in real time (SSE
 * /api/v1/realtime/sse/maintenance → maintenance_update) — no reload.
 *
 *   npx playwright test --project=live tests/e2e/live/agency-maintenance-realtime.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_AGENCY_EMAIL (admin@maagi-demo.com), LIVE_RENTER_EMAIL
 * (renter01@maagi-demo.com, same agency), LIVE_PASSWORD. Creates one request per run (cancelled at the end).
 */
import { expect, test } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const AGENCY = process.env.LIVE_AGENCY_EMAIL || 'admin@maagi-demo.com'
const RENTER = process.env.LIVE_RENTER_EMAIL || 'renter01@maagi-demo.com'

test('a renter submission shows up live on the agency maintenance page', async ({ page, request }) => {
  const login = async (email: string) =>
    (await (await request.post(`${API}/api/v1/auth/login`, { data: { email, password: PASSWORD } })).json()).data
      .access_token as string
  const renterToken = await login(RENTER)
  const leases = await (await request.get(`${API}/api/v1/renters/me/leases?status=active`, {
    headers: { Authorization: `Bearer ${renterToken}` },
  })).json()
  const lease = (leases.data?.items ?? [])[0]
  test.skip(!lease, `${RENTER} has no active lease on this environment`)

  // Agency user opens the maintenance request list and waits for the live stream to connect.
  await page.goto('/login')
  await page.fill('#identifier', AGENCY)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })
  const sse = page.waitForResponse((r) => r.url().includes('/api/v1/realtime/sse/maintenance'), { timeout: 20_000 })
  await page.goto('/agency/maintenance/requests')
  await sse

  // The renter submits from the portal API.
  const title = `Live leak ${Date.now().toString(36)}`
  const created = await request.post(`${API}/api/v1/renters/me/maintenance`, {
    headers: { Authorization: `Bearer ${renterToken}` },
    data: { property_id: lease.property_id, title, description: 'Realtime check. Playwright live spec.', category: 'plumbing', priority: 'high' },
  })
  expect(created.status()).toBe(201)
  const requestId = (await created.json()).data.id as string

  // It appears on the already-open agency page without a reload.
  await expect(page.getByText(title)).toBeVisible({ timeout: 15_000 })

  await request.patch(`${API}/api/v1/renters/me/maintenance/${requestId}`, {
    headers: { Authorization: `Bearer ${renterToken}` },
    data: { action: 'cancel', reason: 'Playwright live spec cleanup' },
  })
})
