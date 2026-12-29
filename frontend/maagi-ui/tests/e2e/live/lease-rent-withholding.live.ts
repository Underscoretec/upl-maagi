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
import { optionValues } from './support/selectMenu'

let session: LiveSession
let companyLease = ''
let individualLease = ''
let companyBefore: { from: string; to?: string } | null = null
let companyRenter = ''
let companyRenterTaxNumber: string | null = null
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
    if (type === 'company' && !companyLease) {
      companyLease = l.id
      companyRenter = l.renter_id
      companyRenterTaxNumber = renter?.renter?.tax_number ?? renter?.tax_number ?? null
    }
    if (type === 'individual' && !individualLease) individualLease = l.id
  }
  if (companyLease) companyBefore = withholdingOf(await (await c.get(`/leases/${companyLease}`)).json())
  // The country may require the renter's tax number before it withholds: give it one for the test.
  if (companyRenter && !companyRenterTaxNumber) await c.patch(`/renters/${companyRenter}`, { tax_number: '1234567A' })
})

test.afterAll(async ({ request }) => {
  if (!session || !companyLease) return
  await api(request, session).patch(`/leases/${companyLease}`, { rent_withholding: companyBefore ?? { from: null } })
  if (companyRenter) await api(request, session).patch(`/renters/${companyRenter}`, { tax_number: companyRenterTaxNumber ?? '' })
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

test('the new lease form offers withholding to renters that are not private individuals', async ({ page }) => {
  test.skip(!available, 'the country has no withholding rule')
  await signIn(page, session)
  await page.goto('/leases/create')
  await page.getByTestId('party-mode-new').click()
  await page.getByTestId('new-renter-category').selectOption('company')
  await expect(page.getByTestId('rent-withholding')).toBeVisible()
  await page.getByTestId('withholds-tax').check()
  await expect(page.getByTestId('withholding-from')).toBeVisible()

  await page.getByTestId('new-renter-category').selectOption('individual')
  await expect(page.getByTestId('rent-withholding')).toHaveCount(0)

  // A sole proprietor withholds too.
  await page.getByTestId('new-renter-category').selectOption('individual_enterprise')
  await expect(page.getByTestId('rent-withholding')).toBeVisible()
})

test('the lease card asks for the renter tax number before withholding when the country requires it', async ({ page, request }) => {
  const rule = (await (await api(request, session).get('/leases/withholding-rule')).json())?.data?.rule
  test.skip(!available || !companyLease || !rule?.requires_renter_tax_number, 'no rule requiring the renter tax number, or no company lease')
  const c = api(request, session)
  await c.patch(`/leases/${companyLease}`, { rent_withholding: { from: null } })
  await c.patch(`/renters/${companyRenter}`, { tax_number: '' })

  await signIn(page, session)
  await page.goto(`/leases/${companyLease}`)
  const card = page.getByTestId('lease-rent-withholding')
  await card.getByTestId('withholding-edit').click()
  await expect(card.getByTestId('withholding-needs-tax-number')).toBeVisible()
  await expect(card.getByTestId('withholding-save')).toBeDisabled()

  await card.getByTestId('renter-tax-number').fill('1234567A')
  await card.getByTestId('renter-tax-number-save').click()
  await expect(card.getByTestId('renter-tax-number-known')).toBeVisible()
  await expect(card.getByTestId('withholding-save')).toBeEnabled()
  await expect.poll(async () => {
    const body = await (await c.get(`/renters/${companyRenter}`)).json()
    return body?.data?.renter?.tax_number ?? body?.data?.tax_number
  }).toBe('1234567A')
})

test('the new lease form asks an organisation renter for its legal form and tax number', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/leases/create')
  await page.getByTestId('party-mode-new').click()
  const category = page.getByTestId('new-renter-category')
  await category.selectOption('company')
  await expect(page.getByTestId('renter-tax-number')).toBeVisible()
  const legalForm = page.getByTestId('renter-legal-form')
  if (await legalForm.count()) {
    expect(await optionValues(page, 'renter-legal-form')).toContain('sci')
  }
  await category.selectOption('individual')
  await expect(page.getByTestId('renter-tax-number')).toHaveCount(0)
  await expect(page.getByTestId('renter-legal-form')).toHaveCount(0)
  await category.selectOption('individual_enterprise')
  await expect(page.getByTestId('renter-tax-number')).toBeVisible()
  await expect(page.getByTestId('renter-legal-form')).toHaveCount(0)
})
