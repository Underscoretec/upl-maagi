/**
 * Live end-to-end (real dev backend, no mocks): the Payment Center screens as an agency admin uses
 * them. Every tab opens with its content; New Disbursement walks payee → amount and account →
 * review for an owner, a vendor's approved bills and another payee; a bill is paid through a
 * vendor payment from Payables (Pay → Prepare payment) and then shows its payment in progress; a
 * vendor gets a payment account on its page; every vendor is listed in New Disbursement; New
 * advance on the Owner advances page opens the advance dialog for the owner picked. The API smoke (scripts/ops/smoke-e2e-payment-center.sh)
 * covers sending, confirming and the ledger; this covers what the screens do.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/payment-center.live.ts
 *
 * Env: LIVE_API_BASE (http://localhost:8080), LIVE_ADMIN_EMAIL (admin@e2e-agency.test),
 * LIVE_PASSWORD. Run it on a test agency: it creates two small agency bills for the agency's first
 * vendor (left voided), a payment account (deleted) and payments it cancels; nothing is sent.
 */
import { expect, test, type APIRequestContext, type Page } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const ADMIN = process.env.LIVE_ADMIN_EMAIL || 'admin@e2e-agency.test'
const PASSWORD = process.env.LIVE_PASSWORD || ''
const RUN = `Live test ${Date.now()}`
const TODAY = new Date().toISOString().slice(0, 10)

let token = ''
let vendor: { id: string; name: string }
const bills: string[] = []
const disbursements: string[] = []
const accounts: string[] = []

function client(request: APIRequestContext) {
  const headers = { Authorization: `Bearer ${token}` }
  return {
    get: (path: string) => request.get(`${API}/api/v1${path}`, { headers }),
    post: (path: string, data: unknown) => request.post(`${API}/api/v1${path}`, { headers, data }),
    patch: (path: string, data: unknown) => request.patch(`${API}/api/v1${path}`, { headers, data }),
    del: (path: string) => request.delete(`${API}/api/v1${path}`, { headers }),
  }
}

/** An approved agency bill from the vendor, for the vendor payment tests. */
async function approvedBill(request: APIRequestContext, amount: number): Promise<string> {
  const api = client(request)
  const res = await api.post('/expenses', {
    category: 'other', description: `${RUN} — bill`, amount: { amount, currency: 'XOF' },
    bearer_type: 'agency', incurred_date: TODAY, due_date: TODAY, vendor_id: vendor.id,
  })
  expect(res.ok(), await res.text()).toBeTruthy()
  const id = (await res.json()).data.id as string
  bills.push(id)
  for (const action of ['submit', 'approve']) {
    const r = await api.patch(`/expenses/${id}`, { action })
    expect(r.ok(), `${action}: ${await r.text()}`).toBeTruthy()
  }
  return id
}

test.beforeAll(async ({ request }) => {
  test.skip(!PASSWORD, 'LIVE_PASSWORD is not set')
  const login = await request.post(`${API}/api/v1/auth/login`, { data: { email: ADMIN, password: PASSWORD } })
  expect(login.ok(), `login ${ADMIN}`).toBeTruthy()
  token = (await login.json()).data.access_token
  const v = (await (await client(request).get('/vendors?limit=1')).json()).data?.items?.[0]
  test.skip(!v, `${ADMIN}'s agency has no vendor`)
  vendor = { id: v.id, name: v.display_name }
})

test.afterAll(async ({ request }) => {
  if (!token) return
  const api = client(request)
  for (const id of disbursements) await api.patch(`/disbursements/${id}`, { action: 'cancel', reason: `${RUN} (cleanup)` })
  for (const id of bills) await api.patch(`/expenses/${id}`, { action: 'void', reason: `${RUN} (cleanup)` })
  for (const id of accounts) await api.del(`/payment-destinations/${id}`)
})

async function signIn(page: Page): Promise<void> {
  await page.goto('/login')
  await page.fill('#identifier', ADMIN)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })
}

/** Records the id of every disbursement the page creates, so afterAll cancels it. */
function trackCreated(page: Page): void {
  page.on('response', async (r) => {
    if (r.request().method() === 'POST' && r.url().endsWith('/api/v1/disbursements') && r.status() === 201) {
      disbursements.push((await r.json()).data.id)
    }
  })
}

test.describe.configure({ mode: 'serial' })

test('every tab opens with its content', async ({ page }) => {
  await signIn(page)
  await page.goto('/financial/payment-center')
  await expect(page.getByTestId('funds-tab')).toBeVisible()
  await page.getByTestId('payment-center-tab-payables').click()
  await expect(page.getByTestId('payables-steps')).toBeVisible()
  await page.getByTestId('payment-center-tab-batches').click()
  await expect(page.getByTestId('batches-tab')).toBeVisible()
  await page.getByTestId('payment-center-tab-approvals').click()
  await expect(page.getByTestId('approvals-tab')).toBeVisible()
  await page.getByTestId('payment-center-tab-history').click()
  await expect(page.getByTestId('history-period')).toBeVisible()
})

test('New Disbursement: three steps, an owner shows their funds', async ({ page }) => {
  await signIn(page)
  await page.goto('/financial/payment-center')
  await page.getByTestId('new-disbursement-btn').click()
  const dialog = page.getByTestId('record-disbursement-modal')
  await expect(dialog.getByTestId('disbursement-steps').locator('li')).toHaveCount(3)
  await expect(dialog.getByTestId('payee-search-results')).toBeVisible()
  const firstOwner = dialog.locator('[role=option]:not([aria-disabled])').first()
  test.skip(await firstOwner.count() === 0, 'no owner who can be paid')
  await firstOwner.click()
  await dialog.getByTestId('disbursement-continue').click()
  await expect(dialog.getByTestId('disbursement-owner-funds')).toBeVisible()
  await expect(dialog.getByTestId('disbursement-accounts')).toBeVisible()
  await dialog.getByTestId('disbursement-cancel').click()
  await expect(dialog).toBeHidden()
})

test("a vendor's bill is paid through a vendor payment from Payables", async ({ page, request }) => {
  const bill = await approvedBill(request, 700)
  const other = await approvedBill(request, 300)
  trackCreated(page)
  await signIn(page)
  await page.goto('/financial/payment-center?tab=payables')
  await page.getByTestId(`payables-bill-pay-${bill}`).click()
  await page.getByTestId(`payables-bill-prepare-${bill}`).click()

  const dialog = page.getByTestId('record-disbursement-modal')
  await expect(dialog.getByTestId(`bill-option-${bill}`)).toBeChecked()
  await expect(dialog.getByTestId(`bill-option-${other}`)).not.toBeChecked()
  await dialog.getByTestId('destination-option-none').click()
  await dialog.getByTestId('disbursement-continue').click()
  await expect(dialog.getByTestId('review-for')).toContainText('1')
  const created = page.waitForResponse((r) => r.url().endsWith('/api/v1/disbursements') && r.request().method() === 'POST')
  await dialog.getByTestId('disbursement-submit').click()
  const res = await created
  expect(res.status(), await res.text()).toBe(201)
  const body = (await res.json()).data
  expect(body.payee_type).toBe('vendor')
  expect(body.amount.amount).toBe(700)

  await expect(page.getByTestId(`payables-bill-in-progress-${bill}`)).toBeVisible()
  await expect(page.getByTestId(`payables-bill-pay-${other}`)).toBeVisible()
})

test('New Disbursement to anyone else needs a reason', async ({ page }) => {
  trackCreated(page)
  await signIn(page)
  await page.goto('/financial/payment-center')
  await page.getByTestId('new-disbursement-btn').click()
  const dialog = page.getByTestId('record-disbursement-modal')
  await dialog.getByTestId('payee-type-other').click()
  await dialog.getByTestId('payee-free-name').fill(`${RUN} payee`)
  await dialog.getByTestId('disbursement-continue').click()
  await dialog.getByTestId('disbursement-amount').fill('100')
  await expect(dialog.getByTestId('disbursement-continue')).toBeDisabled()
  await dialog.getByTestId('disbursement-reason').fill(RUN)
  await dialog.getByTestId('disbursement-continue').click()
  const created = page.waitForResponse((r) => r.url().endsWith('/api/v1/disbursements') && r.request().method() === 'POST')
  await dialog.getByTestId('disbursement-submit').click()
  expect((await created).status()).toBe(201)
})

test('a vendor gets a payment account on its page', async ({ page }) => {
  await signIn(page)
  await page.goto(`/vendors/${vendor.id}?tab=payment-accounts`)
  await expect(page.getByTestId('vendor-payment-accounts')).toBeVisible()
  await page.getByTestId('vendor-account-add').click()
  const form = page.getByTestId('vendor-account-form')
  await form.getByTestId('destination-kind').selectOption('cash_pickup')
  await form.getByTestId('destination-field-display_label').fill(`${RUN} cash`)
  await form.getByTestId('destination-field-pickup_location').fill('Agency front desk')
  const saved = page.waitForResponse((r) => r.url().endsWith('/api/v1/payment-destinations') && r.request().method() === 'POST')
  await page.getByTestId('vendor-account-save').click()
  const res = await saved
  expect(res.status(), await res.text()).toBe(201)
  const id = (await res.json()).data.id as string
  accounts.push(id)
  await expect(page.getByTestId(`vendor-account-${id}`)).toBeVisible()
})

test('New Disbursement lists every vendor, with a way to record a bill when none is approved', async ({ page }) => {
  await signIn(page)
  await page.goto('/financial/payment-center')
  await page.getByTestId('new-disbursement-btn').click()
  const dialog = page.getByTestId('record-disbursement-modal')
  await dialog.getByTestId('payee-type-vendor').click()
  const row = dialog.getByTestId(`payee-option-${vendor.id}`)
  await expect(row).toBeVisible()
  if (await row.getAttribute('aria-disabled')) {
    await expect(dialog.getByTestId(`payee-action-${vendor.id}`)).toBeVisible()
  }
  await dialog.getByTestId('disbursement-cancel').click()
})

test('New advance picks an owner, then opens the advance dialog', async ({ page }) => {
  await signIn(page)
  await page.goto('/financial/owner-advances')
  await page.getByTestId('new-advance-btn').click()
  const picker = page.getByTestId('new-advance-picker')
  await expect(picker.getByTestId('new-advance-payout-hint')).toBeVisible()
  await expect(picker.getByTestId('new-advance-owners')).toBeVisible()
  const first = picker.locator('[role=option]:not([aria-disabled])').first()
  test.skip(await first.count() === 0, 'no owner who can get an advance')
  await first.click()
  await expect(picker).toBeHidden()
  await expect(page.getByTestId('record-advance-dialog')).toBeVisible()
  await page.getByTestId('advance-requested-amount').fill('1000')
  await expect(page.getByTestId('funds-check')).toBeVisible()
})
