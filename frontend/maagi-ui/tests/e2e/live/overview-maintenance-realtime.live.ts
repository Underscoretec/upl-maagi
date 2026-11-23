/**
 * Live end-to-end (real dev backend): an agency user has the Overview open; a renter submits a
 * maintenance request from the portal. Without a reload, the "New maintenance requests" counter in
 * "To watch" goes up by one and the submission appears in Recent activity (SSE
 * /api/v1/realtime/sse/maintenance → maintenance_update → overview refetch). The counter links to
 * the maintenance list filtered on new requests.
 *
 *   npx playwright test --project=live tests/e2e/live/overview-maintenance-realtime.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_AGENCY_EMAIL (admin@maagi-demo.com), LIVE_RENTER_EMAIL
 * (renter01@maagi-demo.com, same agency), LIVE_PASSWORD. Creates one request per run (cancelled at the end).
 */
import { expect, test } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const AGENCY = process.env.LIVE_AGENCY_EMAIL || 'admin@maagi-demo.com'
const RENTER = process.env.LIVE_RENTER_EMAIL || 'renter01@maagi-demo.com'

test('a renter submission updates the Overview counter and recent activity live', async ({ page, request }) => {
  const login = async (email: string) =>
    (await (await request.post(`${API}/api/v1/auth/login`, { data: { email, password: PASSWORD } })).json()).data
      .access_token as string
  const renterToken = await login(RENTER)
  const leases = await (await request.get(`${API}/api/v1/renters/me/leases?status=active`, {
    headers: { Authorization: `Bearer ${renterToken}` },
  })).json()
  const lease = (leases.data?.items ?? [])[0]
  test.skip(!lease, `${RENTER} has no active lease on this environment`)

  // Agency user opens the Overview and waits for the live stream to connect.
  await page.goto('/login')
  await page.fill('#identifier', AGENCY)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })
  const sse = page.waitForResponse((r) => r.url().includes('/api/v1/realtime/sse/maintenance'), { timeout: 20_000 })
  await page.goto('/agency/overview')
  await sse

  const counter = page.getByTestId('to-watch-new-maintenance')
  const counterValue = async () =>
    (await counter.count()) ? Number((await counter.locator('span.font-bold').innerText()).trim()) : 0
  await expect(page.getByTestId('to-watch-card')).toBeVisible()
  const before = await counterValue()

  // The renter submits from the portal API.
  const title = `Overview leak ${Date.now().toString(36)}`
  const created = await request.post(`${API}/api/v1/renters/me/maintenance`, {
    headers: { Authorization: `Bearer ${renterToken}` },
    data: { property_id: lease.property_id, title, description: 'Overview realtime check. Playwright live spec.', category: 'plumbing', priority: 'medium' },
  })
  expect(created.status()).toBe(201)
  const requestId = (await created.json()).data.id as string

  try {
    // Without a reload: the counter goes up and the activity line appears.
    await expect.poll(counterValue, { timeout: 15_000 }).toBe(before + 1)
    const line = page.getByTestId('recent-activity-scroll').getByText(title)
    await expect(line).toBeVisible({ timeout: 15_000 })
    await expect(line).toContainText(/reported|a signalé/) // the agency user's language

    // The counter opens the maintenance list filtered on new requests, which lists it.
    await counter.click()
    await page.waitForURL((u) => u.pathname.includes('/maintenance') && u.searchParams.get('status') === 'submitted')
    await expect(page.getByText(title)).toBeVisible({ timeout: 15_000 })
  } finally {
    await request.patch(`${API}/api/v1/renters/me/maintenance/${requestId}`, {
      headers: { Authorization: `Bearer ${renterToken}` },
      data: { action: 'cancel', reason: 'Playwright live spec cleanup' },
    })
  }
})
