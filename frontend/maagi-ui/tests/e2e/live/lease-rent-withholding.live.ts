/**
 * Live end-to-end (real dev backend, no mocks): renter withholding at source on leases. On the lease page
 * a lease whose renter is a company can be set to withhold and cleared; a lease whose renter is an
 * individual is refused with a translated message. On the new lease form the switch shows for a company
 * renter and not for an individual. Uses existing leases of the tenant and puts each one back as it was.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/lease-rent-withholding.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_ADMIN_EMAIL, LIVE_PASSWORD or LIVE_SESSION_FILE (see support/session.ts).
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession
let companyLease = ''
let individualLease = ''
let companyBefore: { from: string; to?: string } | null = null
let available = false

const withholdingOf = (body: any) => body?.data?.lease?.rent_withholding ?? body?.data?.rent_withholding ?? null

test.describe.configure({ mode: 'serial' })

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const rule = await (await c.get('/leases/withholding-rule')).json()
  available = !!rule?.data?.available
  const leases = (await (await c.get('/leases?status=active&page_size=100')).json()).data
  for (const l of leases.leases ?? leases.items ?? leases) {
    if (!l.renter_id || (companyLease && individualLease)) continue
    const renter = (await (await c.get(`/renters/${l.renter_id}`)).json()).data
    const type = renter?.renter?.renter_type ?? renter?.renter_type
    if (type === 'company' && !companyLease) companyLease = l.id
    if (type === 'individual' && !individualLease) individualLease = l.id
  }
  if (companyLease) companyBefore = withholdingOf(await (await c.get(`/leases/${companyLease}`)).json())
})

test.afterAll(async ({ request }) => {
  if (!session || !companyLease) return
  await api(request, session).patch(`/leases/${companyLease}`, { rent_withholding: companyBefore ?? { from: null } })
})

test('a company renter is set to withhold on the lease page, then stops', async ({ page, request }) => {
  test.skip(!available || !companyLease, 'no withholding rule or no lease with a company renter')
  const c = api(request, session)
  await c.patch(`/leases/${companyLease}`, { rent_withholding: { from: null } })

  await signIn(page, session)
  await page.goto(`/leases/${companyLease}`)
  const card = page.getByTestId('lease-rent-withholding')
  await expect(card).toBeVisible()
  const year = new Date().getFullYear()
  await card.getByTestId('withholding-edit').click()
  await card.getByTestId('withholding-from-detail').fill(`${year}-02-01`)
  await card.getByTestId('withholding-save').click()
  await expect(card.getByTestId('withholding-stop')).toBeVisible()

  const saved = withholdingOf(await (await c.get(`/leases/${companyLease}`)).json())
  expect(saved?.from?.slice(0, 10)).toBe(`${year}-02-01`)

  await card.getByTestId('withholding-stop').click()
  await expect(card.getByTestId('withholding-stop')).toHaveCount(0)
  expect(withholdingOf(await (await c.get(`/leases/${companyLease}`)).json())).toBeNull()
})

test('an individual renter is refused with a translated message', async ({ page, request }) => {
  test.skip(!available || !individualLease, 'no withholding rule or no lease with an individual renter')
  await signIn(page, session)
  await page.goto(`/leases/${individualLease}`)
  const card = page.getByTestId('lease-rent-withholding')
  await card.getByTestId('withholding-edit').click()
  await card.getByTestId('withholding-from-detail').fill(`${new Date().getFullYear()}-02-01`)
  await card.getByTestId('withholding-save').click()
  const error = card.getByTestId('withholding-error')
  await expect(error).toBeVisible()
  await expect(error).not.toContainText('rental.lease')
  expect(withholdingOf(await (await api(request, session).get(`/leases/${individualLease}`)).json())).toBeNull()
})

test('the new lease form offers withholding for a company renter only', async ({ page }) => {
  test.skip(!available, 'the country has no withholding rule')
  await signIn(page, session)
  await page.goto('/leases/create')
  await page.getByTestId('party-mode-new').click()
  await page.getByTestId('renter-type-company').click()
  await expect(page.getByTestId('rent-withholding')).toBeVisible()
  await page.getByTestId('withholds-tax').check()
  await expect(page.getByTestId('withholding-from')).toBeVisible()

  await page.getByTestId('renter-type-individual').click()
  await expect(page.getByTestId('rent-withholding')).toHaveCount(0)
})
