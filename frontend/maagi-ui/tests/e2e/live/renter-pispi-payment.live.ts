/**
 * Live end-to-end (real dev backend, PI-SPI mock rail): a renter pays with PI-SPI
 * request to pay. There is no redirect: the status page asks the renter to approve
 * in their banking app, which the mock rail stands in for (/pispi-app/<txId>). The
 * mock then posts a signed batch webhook; the API reads the request back before
 * applying it, and the status page (polling) shows the outcome without a reload.
 *
 *   npx playwright test --project=live tests/e2e/live/renter-pispi-payment.live.ts
 *
 * Needs the API running with MOMO_MOCK_PROVIDERS including `pispi`.
 * Env: LIVE_API_BASE, LIVE_AGENCY_EMAIL (admin@maagi-demo.com), LIVE_RENTER_EMAIL
 * (renter01@maagi-demo.com, same agency), LIVE_PASSWORD.
 * Data: configures a sandbox PI-SPI credential for the agency (idempotent). The
 * decline test leaves a failed payment; the approve test issues and settles its
 * own 100 XOF invoice to the renter; the link test pays 100 XOF toward the
 * renter's lease through a payment link (credit when nothing is due) and
 * downloads its receipt, which is also emailed to the renter with the PDF (mail catcher).
 */
import { expect, test, type APIRequestContext, type Page } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const AGENCY = process.env.LIVE_AGENCY_EMAIL || 'admin@maagi-demo.com'
const RENTER = process.env.LIVE_RENTER_EMAIL || 'renter01@maagi-demo.com'
const SHID = '3fa85f64-5717-4562-b3fc-2c963f66afa6'
const MAILHOG = process.env.LIVE_MAILHOG || 'http://localhost:8025'

async function login(request: APIRequestContext, email: string): Promise<string> {
  const res = await request.post(`${API}/api/v1/auth/login`, { data: { email, password: PASSWORD } })
  return (await res.json()).data.access_token as string
}

/** The agency's sandbox PI-SPI credential: payee alias, keys, client id, enabled. */
async function ensurePISPIGateway(request: APIRequestContext): Promise<void> {
  const token = await login(request, AGENCY)
  const res = await request.put(`${API}/api/v1/settings/payment-gateways/pispi`, {
    headers: { Authorization: `Bearer ${token}` },
    data: {
      environment: 'sandbox',
      merchant_id: 'agency-payee-shid',
      base_url: API, // the mock "banking app" is served by the dev API
      api_key: 'live-spec-api-key',
      secret_key: 'live-spec-client-secret',
      webhook_secret: 'live-spec-webhook-secret',
      settings: { client_id: 'live-spec-client', token_url: 'https://auth.pispi.test/token' },
      enabled: true,
    },
  })
  expect(res.status(), await res.text()).toBe(200)
}

async function signInRenter(page: Page): Promise<void> {
  await page.goto('/login')
  await page.fill('#identifier', RENTER)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })
}

/** Plays the payer in their banking app: opens the mock link and answers. */
async function answerInBankingApp(page: Page, answer: 'approve' | 'decline'): Promise<void> {
  const link = page.getByTestId('pispi-mock-approval-link')
  await expect(link).toBeVisible({ timeout: 15_000 })
  const bank = await page.context().newPage()
  await bank.goto((await link.getAttribute('href')) as string)
  await bank.locator(answer === 'approve' ? '#approveBtn' : '#declineBtn').click()
  await expect(bank.locator('#outcome')).toContainText(answer === 'approve' ? 'Approved' : 'Declined')
  await bank.close()
}

test.beforeEach(async ({ request }) => {
  await ensurePISPIGateway(request)
})

test('renter pays an invoice with PI-SPI from the portal, then declines in the banking app', async ({ page }) => {
  await signInRenter(page)
  await page.goto('/renter/invoices')
  const pay = page.locator('tbody button').first()
  // isVisible() does not wait; wait for the list to render the pay button.
  const payable = await pay.waitFor({ state: 'visible', timeout: 15_000 }).then(() => true, () => false)
  test.skip(!payable, `${RENTER} has no payable invoice`)
  await pay.click()

  await page.locator('input[name="mobile-money-provider"][value="pispi"]').check()
  await expect(page.locator('#momo-phone')).toHaveCount(0)
  await page.getByTestId('momo-alias').fill(SHID)
  await page.locator('form button[type="submit"]').click()

  // No redirect: the status page asks the renter to approve in their banking app.
  await page.waitForURL(/\/renter\/payments\/[^/]+\/status/, { timeout: 15_000 })
  await expect(page.getByTestId('pispi-pending-title')).toBeVisible()

  await answerInBankingApp(page, 'decline')
  await expect(page.getByTestId('payment-status-closed')).toBeVisible({ timeout: 20_000 })
})

test('an approved PI-SPI request settles and the status page shows it without a reload', async ({ page, request }) => {
  // Setup: the agency issues a small invoice to the renter (each run settles its own).
  const agencyToken = await login(request, AGENCY)
  const renterToken = await login(request, RENTER)
  const mine = await (await request.get(`${API}/api/v1/renters/me/invoices?page_size=1`, {
    headers: { Authorization: `Bearer ${renterToken}` },
  })).json()
  const clientId = mine.data?.invoices?.[0]?.client_id
  test.skip(!clientId, `${RENTER} has no renter profile with invoices on this environment`)

  const agency = { Authorization: `Bearer ${agencyToken}` }
  const invoiceRes = await request.post(`${API}/api/v1/invoices`, {
    headers: agency,
    data: {
      client_id: clientId, client_name: 'PI-SPI live spec', client_email: 'pispi-live-spec@example.com', title: 'PI-SPI live spec',
      due_date: new Date(Date.now() + 7 * 864e5).toISOString(), currency: 'XOF',
      items: [{ description: 'PI-SPI live spec', quantity: 1, unit_price: 100 }],
    },
  })
  expect(invoiceRes.status(), await invoiceRes.text()).toBe(201)
  const invoiceId = (await invoiceRes.json()).data.id as string
  const sent = await request.patch(`${API}/api/v1/invoices/${invoiceId}`, { headers: agency, data: { action: 'send', recipient_email: 'pispi-live-spec@example.com' } })
  expect(sent.ok(), await sent.text()).toBeTruthy()

  const created = await request.post(`${API}/api/v1/renters/me/payments`, {
    headers: { Authorization: `Bearer ${renterToken}` },
    data: { provider: 'pispi', payer_alias: SHID, invoice_id: invoiceId },
  })
  expect(created.status(), await created.text()).toBe(201)
  const payment = (await created.json()).data
  expect(payment.provider).toBe('pispi')
  expect(payment.redirect_url ?? '').toBe('')

  await signInRenter(page)
  await page.goto(`/renter/payments/${payment.id}/status`)
  await expect(page.getByTestId('pispi-pending-title')).toBeVisible({ timeout: 15_000 })

  await answerInBankingApp(page, 'approve')
  await expect(page.getByTestId('payment-status-completed')).toBeVisible({ timeout: 20_000 })

  // The API agrees: the payment is completed.
  const read = await (await request.get(`${API}/api/v1/renters/me/payments/${payment.id}`, {
    headers: { Authorization: `Bearer ${renterToken}` },
  })).json()
  expect(read.data.status).toBe('completed')
})

test('a payment through a link settles and its receipt downloads from the link page', async ({ browser, request }) => {
  const agencyToken = await login(request, AGENCY)
  const renterToken = await login(request, RENTER)
  const leases = (await (await request.get(`${API}/api/v1/renters/me/leases`, {
    headers: { Authorization: `Bearer ${renterToken}` },
  })).json()).data?.items ?? []
  const leaseId = leases[0]?.lease_id as string | undefined
  test.skip(!leaseId, `${RENTER} has no lease on this environment`)

  // Sent by email, so the receipt comes back by email with the PDF attached.
  const issued = await request.post(`${API}/api/v1/payment-links`, {
    headers: { Authorization: `Bearer ${agencyToken}` }, data: { lease_id: leaseId, channel: 'email' },
  })
  expect(issued.status(), await issued.text()).toBe(201)
  const path = new URL((await issued.json()).data.url).pathname

  const context = await browser.newContext({ acceptDownloads: true })
  const page = await context.newPage()
  await page.goto(path)
  await expect(page.getByTestId('paylink-agency')).not.toHaveText('', { timeout: 15_000 })
  test.skip(!(await page.getByTestId('paylink-amount').count()), 'this agency does not let the renter choose a 100 XOF amount')

  await page.locator('input[name="paylink-provider"][value="pispi"]').check()
  const useOther = page.getByTestId('paylink-use-other')
  if (await useOther.count()) await useOther.check()
  await page.getByTestId('paylink-identifier').fill(SHID)
  await page.getByTestId('paylink-amount').fill('100')
  await page.getByTestId('paylink-submit').click()

  // Approve in the (mock) banking app; the link page shows the outcome by itself.
  const approval = page.getByTestId('paylink-mock-approval')
  await expect(approval).toBeVisible({ timeout: 15_000 })
  const bank = await context.newPage()
  await bank.goto((await approval.getAttribute('href')) as string)
  await bank.locator('#approveBtn').click()
  await expect(bank.locator('#outcome')).toContainText('Approved')
  await bank.close()
  await expect(page.getByTestId('paylink-paid')).toBeVisible({ timeout: 20_000 })

  // The receipt is issued just after; the page offers it, and the PDF downloads.
  await expect(page.getByTestId('paylink-receipt-download')).toBeVisible({ timeout: 30_000 })
  const [download] = await Promise.all([page.waitForEvent('download'), page.getByTestId('paylink-receipt-download').click()])
  expect(download.suggestedFilename()).toMatch(/\.pdf$/)
  const bytes = await (await import('node:fs/promises')).readFile((await download.path()) as string)
  expect(bytes.subarray(0, 4).toString()).toBe('%PDF')

  // The receipt is also emailed to the renter (the link's channel), PDF attached.
  const receiptNumber = ((await page.getByTestId('paylink-receipt').innerText()).match(/REC-[A-Z0-9-]+/) ?? [''])[0]
  expect(receiptNumber).not.toBe('')
  const receiptEmail = async () => {
    const res = await request.get(`${MAILHOG}/api/v2/search?kind=containing&query=${encodeURIComponent(receiptNumber)}`)
    const items: { Content: { Headers: Record<string, string[]> }; MIME?: { Parts?: { Headers?: Record<string, string[]> }[] } }[] = (await res.json()).items ?? []
    return items.find((m) => (m.Content.Headers['Content-Type']?.[0] ?? '').startsWith('multipart/mixed')) ?? null
  }
  await expect.poll(receiptEmail, { timeout: 20_000 }).not.toBeNull()
  const mail = await receiptEmail()
  const parts = (mail?.MIME?.Parts ?? []).map((p) => p.Headers?.['Content-Type']?.[0] ?? '')
  expect(parts.some((ct) => ct.startsWith('application/pdf'))).toBe(true)
  await context.close()
})
