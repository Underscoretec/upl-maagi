/**
 * Live end-to-end (real dev backend): an agency admin adds a payout destination from the Payment
 * Center's "New disbursement" dialog, and the backend stores it with the details it reads
 * (financial/domain/payment_destination.go). Covers mobile money (phone checked against the
 * country, sent as E.164) and bank transfer.
 *
 *   npx playwright test --project=live tests/e2e/live/payout-destination.live.ts
 *
 * Env: LIVE_API_BASE (http://localhost:8080), LIVE_ADMIN_EMAIL (admin@kcra.com), LIVE_PASSWORD.
 * Each test creates one destination on the agency's first owner and deletes it at the end; no
 * disbursement is recorded.
 */
import { expect, test, type APIRequestContext, type Page } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const ADMIN = process.env.LIVE_ADMIN_EMAIL || 'admin@kcra.com'

interface Owner {
  id: string
  name: string
}

let token = ''
let owner: Owner
const created: string[] = []

async function api(request: APIRequestContext) {
  const auth = { Authorization: `Bearer ${token}` }
  return {
    get: (path: string) => request.get(`${API}/api/v1${path}`, { headers: auth }),
    del: (path: string) => request.delete(`${API}/api/v1${path}`, { headers: auth }),
  }
}

test.beforeAll(async ({ request }) => {
  const login = await request.post(`${API}/api/v1/auth/login`, { data: { email: ADMIN, password: PASSWORD } })
  expect(login.ok(), `login ${ADMIN}`).toBeTruthy()
  token = (await login.json()).data.access_token
  // The payee picker lists the owners that have an account (the funds list), so take the first of those.
  const funds = await (await (await api(request)).get('/accounts/owners/funds')).json()
  const first = funds.data?.owners?.[0]
  test.skip(!first, `${ADMIN}'s agency has no owner who can be paid on this environment`)
  const detail = (await (await (await api(request)).get(`/owners/${first.owner_id}`)).json()).data
  const o = detail?.owner ?? detail
  owner = {
    id: first.owner_id,
    name: o.owner_type !== 'individual' && o.company_name ? o.company_name : `${o.first_name} ${o.last_name}`.trim(),
  }
})

test.afterAll(async ({ request }) => {
  const client = await api(request)
  for (const id of created) await client.del(`/payment-destinations/${id}`)
})

/** Signs in and walks the dialog to the destination step for the owner. */
async function openDestinationStep(page: Page): Promise<void> {
  await page.goto('/login')
  await page.fill('#identifier', ADMIN)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })

  await page.goto('/financial/payment-center')
  await page.getByTestId('new-disbursement-btn').click()
  await page.getByTestId('payee-type-owner').click()
  await page.getByTestId('payee-search').fill(owner.name.split(' ').at(-1) ?? owner.name)
  await page.getByTestId(`payee-option-${owner.id}`).click()
  await page.getByTestId('disbursement-continue').click()
  await page.getByTestId('add-destination-toggle').click()
}

/** Clicks Add, expects the API to store the destination, and returns it as read back. */
async function saveDestination(page: Page, request: APIRequestContext) {
  const response = page.waitForResponse((r) => r.url().endsWith('/api/v1/payment-destinations') && r.request().method() === 'POST')
  await page.getByTestId('create-destination-btn').click()
  const res = await response
  expect(res.status(), await res.text()).toBe(201)
  const id = (await res.json()).data.id as string
  created.push(id)

  // The new destination is listed and chosen for the disbursement.
  await expect(page.getByTestId(`destination-option-${id}`)).toHaveAttribute('aria-checked', 'true')

  const stored = await (await (await api(request)).get(`/payment-destinations/${id}`)).json()
  return stored.data as { kind: string; label: string; payee_id: string; payee_name: string; details: Record<string, string> }
}

test('mobile money destination: refuses a number that does not fit the country, stores it as E.164', async ({ page, request }) => {
  await openDestinationStep(page)
  const label = `E2E Wave ${Date.now().toString(36)}`

  await page.getByTestId('destination-kind').selectOption('mobile_money')
  await page.getByTestId('destination-field-display_label').fill(label)
  await page.getByTestId('destination-field-provider').selectOption('wave')
  await expect(page.getByTestId('destination-field-account_name')).toHaveValue(owner.name)

  const phone = page.getByTestId('destination-field-phone')
  await phone.getByTestId('phone-input-country').selectOption('CI')
  const number = phone.getByTestId('phone-input-number')

  // 09… is not a Côte d'Ivoire number: the field says so and Add stays disabled.
  await number.fill('0912345678')
  await number.blur()
  await expect(phone.getByTestId('phone-input-error')).toBeVisible()
  await expect(page.getByTestId('create-destination-btn')).toBeDisabled()

  await number.fill('0707080021')
  await number.blur()
  await expect(phone.getByTestId('phone-input-error')).toHaveCount(0)
  await expect(page.getByTestId('create-destination-btn')).toBeEnabled()

  const stored = await saveDestination(page, request)
  expect(stored.kind).toBe('mobile_money')
  expect(stored.label).toBe(label)
  expect(stored.payee_id).toBe(owner.id)
  expect(stored.payee_name).toBe(owner.name)
  expect(stored.details).toMatchObject({ provider: 'wave', phone: '+2250707080021', account_name: owner.name })
})

test('bank transfer destination: Add waits for the required details, then stores them', async ({ page, request }) => {
  await openDestinationStep(page)
  const label = `E2E Bank ${Date.now().toString(36)}`

  await expect(page.getByTestId('destination-kind')).toHaveValue('bank_transfer')
  await page.getByTestId('destination-field-display_label').fill(label)
  await page.getByTestId('destination-field-bank_name').fill('SGCI')
  await expect(page.getByTestId('create-destination-btn')).toBeDisabled()

  await page.getByTestId('destination-field-account_number').fill('CI008 01234 000123456789 12')
  await page.getByTestId('destination-field-swift_code').fill('SGCICIAB')
  await expect(page.getByTestId('create-destination-btn')).toBeEnabled()

  const stored = await saveDestination(page, request)
  expect(stored.kind).toBe('bank_transfer')
  expect(stored.details).toMatchObject({
    bank_name: 'SGCI',
    account_name: owner.name,
    // The API masks the account number: only its last four digits come back.
    account_number: '••••8912',
    swift_code: 'SGCICIAB',
  })
})
