/**
 * Live end-to-end (real dev backend): an agency administrator records the agency's legal details
 * (the country's business_registration form) and a collection account (where renters pay).
 *
 *   npx playwright test --project=live tests/e2e/live/agency-legal-and-collection.live.ts
 *
 * Env: LIVE_API_BASE (http://localhost:8080), LIVE_PASSWORD, LIVE_LEGAL_AGENCY_EMAIL: the admin of a
 * Côte d'Ivoire agency used for tests (default admin@e2e-agency.test). The test replaces that
 * agency's legal details and deletes the collection account it adds.
 * Optional LIVE_SCREENSHOT_DIR: where to save screenshots of both screens.
 */
import { expect, test, type APIRequestContext, type Page } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const ADMIN = process.env.LIVE_LEGAL_AGENCY_EMAIL || 'admin@e2e-agency.test'
const SHOTS = process.env.LIVE_SCREENSHOT_DIR || ''

let token = ''
let agencyId = ''
const created: string[] = []

function api(request: APIRequestContext) {
  const headers = { Authorization: `Bearer ${token}` }
  return {
    get: (path: string) => request.get(`${API}/api/v1${path}`, { headers }),
    del: (path: string) => request.delete(`${API}/api/v1${path}`, { headers }),
  }
}

async function signIn(page: Page): Promise<void> {
  await page.goto('/login')
  await page.fill('#identifier', ADMIN)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })
}

async function shot(page: Page, name: string) {
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/${name}.png`, fullPage: true })
}

test.beforeAll(async ({ request }) => {
  const res = await request.post(`${API}/api/v1/auth/login`, { data: { email: ADMIN, password: PASSWORD } })
  test.skip(!res.ok(), `${ADMIN} cannot sign in on this environment`)
  token = (await res.json()).data.access_token
  const tenant = (await (await api(request).get('/tenants/current')).json()).data
  agencyId = tenant.id
  const schema = (await (await api(request).get('/settings/ui-schemas/business_registration')).json()).data
  test.skip(schema.empty, `${ADMIN}'s country has no legal details form`)
})

test.afterAll(async ({ request }) => {
  for (const id of created) await api(request).del(`/payment-destinations/${id}`)
})

test('legal details: the IDU replaces the separate numbers, and a malformed value is refused', async ({ page, request }) => {
  // Unchanged details are not re-sent, so each run records a different representative.
  const representative = `Test Représentant ${Date.now() % 100000}`
  await signIn(page)
  await page.goto('/configuration')
  await page.getByTestId('cfg-edit-profile').click()
  await page.getByTestId('branding-tab-legal').click()

  const tab = page.getByTestId('branding-legal-tab')
  await tab.locator('#legal-legal_form').selectOption('sarl')
  await tab.locator('#legal-share_capital').fill('1 000 000')
  await tab.locator('#legal-identification').selectOption('separate')
  await expect(tab.locator('#legal-rccm')).toBeVisible()
  await expect(tab.locator('#legal-idu')).toHaveCount(0)

  await tab.locator('#legal-identification').selectOption('idu')
  await expect(tab.locator('#legal-rccm')).toHaveCount(0)
  await tab.locator('#legal-idu').fill('ABJ-2005')
  await tab.locator('#legal-postal_box').fill('22 BP 278 Abidjan 22')
  await tab.locator('#legal-representative_name').fill(representative)
  await tab.locator('#legal-representative_title').fill('Gérant')

  // Refused in the form: nothing is sent.
  await page.getByTestId('branding-save').click()
  await expect(tab.locator('#legal-idu')).toHaveAttribute('aria-invalid', 'true')
  await shot(page, 'legal-details-invalid')

  await tab.locator('#legal-idu').fill('CI-ABJ-2005-B-3439')
  const saved = page.waitForResponse((r) => r.url().endsWith('/api/v1/tenants/current/legal-details') && r.request().method() === 'PUT')
  await page.getByTestId('branding-save').click()
  expect((await saved).status()).toBe(200)

  const legal = (await (await api(request).get('/tenants/current')).json()).data.company_info.legal
  expect(legal).toEqual({
    legal_form: 'sarl',
    share_capital: 1000000,
    identification: 'idu',
    idu: 'CI-ABJ-2005-B-3439',
    postal_box: '22 BP 278 Abidjan 22',
    representative_name: representative,
    representative_title: 'Gérant',
  })

  // Reopened, the dialog shows what was saved.
  await page.getByTestId('cfg-edit-profile').click()
  await page.getByTestId('branding-tab-legal').click()
  await expect(page.locator('#legal-idu')).toHaveValue('CI-ABJ-2005-B-3439')
  await shot(page, 'legal-details-saved')
})

test('collection accounts: add a bank account renters pay into, then remove it', async ({ page, request }) => {
  await signIn(page)
  await page.goto('/configuration?section=payments')
  const panel = page.getByTestId('collection-accounts-panel')
  await expect(panel).toBeVisible()

  await panel.getByTestId('collection-add').click()
  await panel.locator('#collection-label').fill('E2E BNI')
  await panel.locator('#collection-bank').selectOption({ index: 1 })
  await panel.locator('#collection-bank-account_name').fill('E2E TEST AGENCY')
  await panel.locator('#collection-bank-bank_code').fill('CI092')
  await panel.locator('#collection-bank-branch_code').fill('01009')
  await panel.locator('#collection-bank-account_number').fill('003395090008')
  await panel.locator('#collection-bank-rib_key').fill('74')
  await shot(page, 'collection-account-form')

  const response = page.waitForResponse((r) => r.url().endsWith('/api/v1/payment-destinations') && r.request().method() === 'POST')
  await panel.getByTestId('collection-save').click()
  const res = await response
  expect(res.status(), await res.text()).toBe(201)
  const id = (await res.json()).data.id as string
  created.push(id)

  const row = panel.getByTestId(`collection-account-${id}`)
  await expect(row).toContainText('E2E BNI')
  // Masked until an admin reveals it.
  await expect(row).toContainText('••••0008')
  await expect(row).not.toContainText('003395090008')
  await panel.getByTestId(`collection-reveal-${id}`).click()
  await expect(row).toContainText('CI092 01009 003395090008 74')
  await shot(page, 'collection-accounts')

  const listed = (await (await api(request).get(`/payment-destinations?payee_type=agency&payee_id=${agencyId}`)).json()).data.items
  const account = listed.find((a: { id: string }) => a.id === id)
  expect(account.purposes).toEqual(['collection'])
  expect(account.show_on_documents).toBe(true)

  await panel.getByTestId(`collection-remove-${id}`).click()
  await panel.getByTestId(`collection-remove-confirm-${id}`).click()
  await expect(row).toHaveCount(0)
  created.splice(created.indexOf(id), 1)
  const after = (await (await api(request).get(`/payment-destinations?payee_type=agency&payee_id=${agencyId}`)).json()).data.items
  expect(after.some((a: { id: string }) => a.id === id)).toBe(false)
})
