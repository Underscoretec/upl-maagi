/**
 * Live end-to-end (real dev backend): an owner's bank accounts and the Payment Center's payout
 * destinations are the same records (financial.party_accounts), and the owner routes only reach
 * owners of the caller's agency.
 *
 *   npx playwright test --project=live tests/e2e/live/owner-bank-accounts.live.ts
 *
 * Env: LIVE_API_BASE (http://localhost:8080), LIVE_ADMIN_EMAIL (admin@kcra.com), LIVE_PASSWORD.
 * Optional LIVE_OTHER_AGENCY_EMAIL: an admin of another agency; when set, the test also checks
 * that this agency cannot read, change or delete the first agency's owner accounts.
 * Each test adds one account to the agency's first owner and deletes it at the end.
 */
import { expect, test, type APIRequestContext, type Page } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const ADMIN = process.env.LIVE_ADMIN_EMAIL || 'admin@kcra.com'
const OTHER_AGENCY = process.env.LIVE_OTHER_AGENCY_EMAIL || ''

let token = ''
let ownerId = ''
const created: string[] = []

async function login(request: APIRequestContext, email: string): Promise<string> {
  const res = await request.post(`${API}/api/v1/auth/login`, { data: { email, password: PASSWORD } })
  expect(res.ok(), `login ${email}`).toBeTruthy()
  return (await res.json()).data.access_token
}

function client(request: APIRequestContext, bearer: string) {
  const headers = { Authorization: `Bearer ${bearer}` }
  return {
    get: (path: string) => request.get(`${API}/api/v1${path}`, { headers }),
    post: (path: string, data: unknown) => request.post(`${API}/api/v1${path}`, { headers, data }),
    patch: (path: string, data: unknown) => request.patch(`${API}/api/v1${path}`, { headers, data }),
    del: (path: string) => request.delete(`${API}/api/v1${path}`, { headers }),
  }
}

/** The owner's active payout destinations, as the Payment Center lists them. */
async function destinations(request: APIRequestContext): Promise<{ id: string; details: Record<string, string> }[]> {
  const res = await client(request, token).get(`/payment-destinations?payee_type=owner&payee_id=${ownerId}`)
  expect(res.ok(), await res.text()).toBeTruthy()
  const body = await res.json()
  return body.data?.items ?? body.data ?? []
}

test.beforeAll(async ({ request }) => {
  token = await login(request, ADMIN)
  const owners = await (await client(request, token).get('/owners?limit=1')).json()
  const first = owners.data?.items?.[0]
  test.skip(!first, `${ADMIN}'s agency has no owners on this environment`)
  ownerId = first.id
})

test.afterAll(async ({ request }) => {
  for (const id of created) await client(request, token).del(`/owners/${ownerId}/bank-accounts/${id}`)
})

async function signIn(page: Page): Promise<void> {
  await page.goto('/login')
  await page.fill('#identifier', ADMIN)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })
}

test('an account added on the owner page is the Payment Center destination, and deleting it removes both', async ({ page, request }) => {
  const number = `E2E${Date.now()}`

  await signIn(page)
  await page.goto(`/owners/${ownerId}?tab=payment-destinations`)
  await page.getByTestId('add-bank-account-btn').click()
  // The drawer is the one of the owner wizard: a bank from the list, the holder and the number.
  await page.getByTestId('bank-account-bank-select').click()
  // A bank from the agency's list, not "Other bank" (the only option until the list has loaded).
  const bank = page.locator('[role="option"]:not([data-testid$="-option-__other__"])').first()
  await expect(bank).toBeVisible()
  await bank.click()
  await page.getByTestId('bank-account-holder').fill('E2E Holder')
  await page.getByTestId('bank-account-number').fill(number)

  const response = page.waitForResponse((r) => r.url().endsWith(`/api/v1/owners/${ownerId}/bank-accounts`) && r.request().method() === 'POST')
  await page.getByTestId('bank-account-save').click()
  const res = await response
  expect(res.status(), await res.text()).toBe(201)
  const accountId = (await res.json()).data.id as string
  created.push(accountId)

  // Listed on the owner page, with the number masked.
  const row = page.getByTestId(`bank-account-row-${accountId}`)
  await expect(row).toBeVisible()
  await expect(page.getByTestId('bank-accounts-list')).not.toContainText(number)

  // The Payment Center pays into the same record: same id, full number for the payout.
  const listed = (await destinations(request)).find((d) => d.id === accountId)
  expect(listed, 'the new account is a payout destination of the owner').toBeTruthy()
  // The list masks the number; the payout reads the full one.
  expect(listed!.details.account_number).toBe(`••••${number.slice(-4)}`)
  expect(listed!.details.account_name).toBe('E2E Holder')

  // Deleting it on the owner page removes it from the Payment Center too.
  const deleted = page.waitForResponse((r) => r.url().endsWith(`/bank-accounts/${accountId}`) && r.request().method() === 'DELETE')
  await page.getByTestId(`bank-account-delete-${accountId}`).click()
  await page.getByTestId('confirm-dialog-confirm').click()
  expect((await deleted).status()).toBe(204)
  created.splice(created.indexOf(accountId), 1)
  await expect(row).toHaveCount(0)
  expect((await destinations(request)).some((d) => d.id === accountId)).toBe(false)
})

test('owner routes answer 404 for an owner or account outside the agency', async ({ request }) => {
  const api = client(request, token)
  const res = await api.post(`/owners/${ownerId}/bank-accounts`, {
    account_holder_name: 'E2E Isolation', bank_name: 'SGBCI', account_number: `ISO${Date.now()}`,
  })
  expect(res.status(), await res.text()).toBe(201)
  const accountId = (await res.json()).data.id as string
  created.push(accountId)

  // An owner id that is not one of this agency's owners.
  const unknownOwner = '00000000-0000-4000-8000-000000000001'
  expect((await api.get(`/owners/${unknownOwner}/bank-accounts`)).status()).toBe(404)
  expect((await api.patch(`/owners/${unknownOwner}/bank-accounts/${accountId}`, { bank_name: 'Changed' })).status()).toBe(404)
  expect((await api.del(`/owners/${unknownOwner}/bank-accounts/${accountId}`)).status()).toBe(404)

  // The account is unchanged and still listed.
  const list = await (await api.get(`/owners/${ownerId}/bank-accounts`)).json()
  const mine = (list.data as { id: string; bank_name: string }[]).find((a) => a.id === accountId)
  expect(mine?.bank_name).toBe('SGBCI')

  if (OTHER_AGENCY) {
    const other = client(request, await login(request, OTHER_AGENCY))
    expect((await other.get(`/owners/${ownerId}/bank-accounts`)).status()).toBe(404)
    expect((await other.get(`/owners/${ownerId}/bank-accounts/full`)).status()).toBe(404)
    expect((await other.post(`/owners/${ownerId}/bank-accounts`, {
      account_holder_name: 'Intrus', bank_name: 'X', account_number: '999',
    })).status()).toBe(404)
    expect((await other.patch(`/owners/${ownerId}/bank-accounts/${accountId}`, { account_number: '999999' })).status()).toBe(404)
    expect((await other.del(`/owners/${ownerId}/bank-accounts/${accountId}`)).status()).toBe(404)
    expect((await other.get(`/payment-destinations/${accountId}`)).status()).toBe(404)
    const after = await (await api.get(`/owners/${ownerId}/bank-accounts`)).json()
    expect((after.data as { id: string }[]).some((a) => a.id === accountId)).toBe(true)
  }
})
