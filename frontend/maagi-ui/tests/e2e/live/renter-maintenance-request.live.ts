/**
 * Live end-to-end (real dev backend): a renter submits a maintenance request from the renter portal for
 * their own unit, and the request really exists on the server afterwards.
 *
 *   npx playwright test --project=live tests/e2e/live/renter-maintenance-request.live.ts
 *
 * Env: LIVE_API_BASE (http://localhost:8080), LIVE_RENTER_EMAIL (renter01@maagi-demo.com),
 * LIVE_PASSWORD (password123). Creates one maintenance request per run on the renter's property.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const RENTER = process.env.LIVE_RENTER_EMAIL || 'renter01@maagi-demo.com'
const ADMIN = process.env.LIVE_ADMIN_EMAIL || 'admin@maagi-demo.com'

type Req = { id?: string; title?: string; unit_id?: string; property_id?: string; requestor_id?: string }

/** The renter's own requests, from the renter-scoped endpoint. */
async function myRequests(request: APIRequestContext, token: string): Promise<Req[]> {
  const r = await request.get(`${API}/api/v1/renters/me/maintenance?limit=100`, { headers: { Authorization: `Bearer ${token}` } })
  expect(r.status()).toBe(200)
  return ((await r.json()).data?.items ?? []) as Req[]
}

test('a renter submits a maintenance request for their own unit', async ({ page, request }) => {
  // The renter's own active leases, as the portal API returns them.
  const login = await request.post(`${API}/api/v1/auth/login`, { data: { email: RENTER, password: PASSWORD } })
  const token = (await login.json()).data.access_token as string
  const mine = await (await request.get(`${API}/api/v1/renters/me/leases?status=active`, {
    headers: { Authorization: `Bearer ${token}` },
  })).json()
  const lease = (mine.data?.items ?? [])[0]
  test.skip(!lease, `${RENTER} has no active lease on this environment`)

  await page.goto('/login')
  await page.fill('#identifier', RENTER)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })

  await page.goto('/renter/maintenance')
  await page.getByRole('link', { name: /new request/i }).first().click()
  await page.waitForURL(/\/renter\/maintenance\/request/)

  // The renter's units are offered (this list used to come back empty: 403 on the agency lease list).
  const leaseSelect = page.locator('select').first()
  await expect(leaseSelect.locator(`option[value="${lease.lease_id}"]`)).toHaveCount(1, { timeout: 15_000 })
  if (lease.unit_number) await expect(leaseSelect).toContainText(lease.unit_number)
  await leaseSelect.selectOption(lease.lease_id)

  const title = `Leaking tap ${Date.now().toString(36)}`
  const form = page.locator('form').filter({ has: leaseSelect })
  await form.locator('input[type="text"]').first().fill(title)
  await form.locator('textarea').first().fill('The kitchen tap drips constantly. Playwright live spec.')
  await form.locator('select').nth(1).selectOption('plumbing')
  await form.locator('select').nth(2).selectOption('medium')
  await form.locator('button[type="submit"]').click()

  // The request exists on the server, in the renter's own list, on the renter's unit.
  await expect
    .poll(async () => (await myRequests(request, token)).find((i) => i.title === title)?.unit_id ?? null, {
      timeout: 20_000,
      message: 'the submitted request is stored on the renter unit (GET /renters/me/maintenance)',
    })
    .toBe(lease.unit_id)
})

test('the request modal (maintenance history) offers the renter units and really submits', async ({ page, request }) => {
  const login = await request.post(`${API}/api/v1/auth/login`, { data: { email: RENTER, password: PASSWORD } })
  const token = (await login.json()).data.access_token as string
  const mine = await (await request.get(`${API}/api/v1/renters/me/leases?status=active`, {
    headers: { Authorization: `Bearer ${token}` },
  })).json()
  const lease = (mine.data?.items ?? [])[0]
  test.skip(!lease, `${RENTER} has no active lease on this environment`)

  await page.goto('/login')
  await page.fill('#identifier', RENTER)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })

  await page.goto('/renter/maintenance/history')
  await page.getByRole('button', { name: /submit request/i }).first().click()
  const modal = page.locator('form').filter({ has: page.locator(`option[value="${lease.lease_id}"]`) })
  await expect(modal).toHaveCount(1, { timeout: 15_000 })
  const leaseSelect = modal.locator('select').first()
  await leaseSelect.selectOption(lease.lease_id)

  const title = `Broken window ${Date.now().toString(36)}`
  await modal.locator('input[type="text"]').first().fill(title)
  await modal.locator('textarea').first().fill('The bedroom window does not close. Playwright live spec.')
  await modal.locator('select').nth(1).selectOption('general')
  await modal.locator('select').nth(2).selectOption('medium')
  await modal.getByPlaceholder(/location/i).fill('Bedroom')
  await modal.locator('button[type="submit"]').click()

  await expect
    .poll(async () => (await myRequests(request, token)).find((i) => i.title === title)?.unit_id ?? null, {
      timeout: 20_000,
      message: 'the modal request is stored on the renter unit (GET /renters/me/maintenance)',
    })
    .toBe(lease.unit_id)
})

test('the renter list contains only the renter own requests (no other renter or unit leaks)', async ({ request }) => {
  const login = await request.post(`${API}/api/v1/auth/login`, { data: { email: RENTER, password: PASSWORD } })
  const loginBody = (await login.json()).data
  const token = loginBody.access_token as string
  const leases = await (await request.get(`${API}/api/v1/renters/me/leases?limit=100`, { headers: { Authorization: `Bearer ${token}` } })).json()
  const myUnits = new Set<string>((leases.data?.items ?? []).map((l: { unit_id?: string }) => l.unit_id).filter(Boolean))

  // An agency admin sees every request; pick one on a unit the renter does not lease.
  const adminLogin = await request.post(`${API}/api/v1/auth/login`, { data: { email: ADMIN, password: PASSWORD } })
  const adminToken = (await adminLogin.json()).data.access_token as string
  const agency = await (await request.get(`${API}/api/v1/maintenance/requests?page_size=100`, { headers: { Authorization: `Bearer ${adminToken}` } })).json()
  const all = (agency.data?.items ?? agency.data?.requests ?? []) as Req[]
  // The renter's request identities: the user id, and the renter profile id (requests the agency filed
  // on the renter's behalf carry the profile id).
  const profile = (await (await request.get(`${API}/api/v1/renters/me`, { headers: { Authorization: `Bearer ${token}` } })).json()).data
  const myIds = new Set<string>([loginBody.user?.id, profile?.id, profile?.user_id].filter(Boolean))
  const isMine = (r: Req) => (r.requestor_id && myIds.has(r.requestor_id)) || (r.unit_id && myUnits.has(r.unit_id))
  const foreign = all.find((r) => !isMine(r))
  test.skip(!foreign, 'no maintenance request from another renter or on another unit in this environment')

  const mine = await myRequests(request, token)
  expect(mine.map((r) => r.id)).not.toContain(foreign!.id)
  // Own scope: filed by (or for) the renter, or on a unit the renter leases — never property-wide.
  for (const r of mine) {
    expect(isMine(r), `request ${r.id} (requestor ${r.requestor_id}, unit ${r.unit_id}) is not the renter's`).toBeTruthy()
  }

  // The agency list is no longer open to renters.
  const agencyAsRenter = await request.get(`${API}/api/v1/maintenance/requests`, { headers: { Authorization: `Bearer ${token}` } })
  expect(agencyAsRenter.status()).toBe(403)
})

test('the renter maintenance page lists the renter own requests', async ({ page, request }) => {
  const login = await request.post(`${API}/api/v1/auth/login`, { data: { email: RENTER, password: PASSWORD } })
  const token = (await login.json()).data.access_token as string
  const mine = await myRequests(request, token)
  test.skip(mine.length === 0, 'the renter has no maintenance request yet')

  await page.goto('/login')
  await page.fill('#identifier', RENTER)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })

  await page.goto('/renter/maintenance')
  await expect(page.getByText(mine[0].title!, { exact: false }).first()).toBeVisible({ timeout: 15_000 })
})
