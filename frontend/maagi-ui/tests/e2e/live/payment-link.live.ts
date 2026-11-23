/**
 * Live end-to-end (real dev backend): a renter pays from a payment link without
 * signing in. The agency issues a link for a lease (not sent: channel "none");
 * the page opens in a browser with no session, shows the balance, starts a
 * payment, waits for the provider and shows the outcome. A newer link replaces
 * the old one, and an unknown token is refused.
 *
 *   npx playwright test --project=live tests/e2e/live/payment-link.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_AGENCY_EMAIL (admin@kcra.com: the agency whose leases
 * carry open balances on dev), LIVE_PASSWORD.
 * Data: issues links (rows in financial.payment_links) and one 100 XOF Mock
 * Mobile Money payment that the mock DECLINES (phone ending 0000), so no balance
 * is settled. Paying records the renter's payment preference.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const AGENCY = process.env.LIVE_AGENCY_EMAIL || 'admin@kcra.com'
const DECLINED_PHONE = '+2250700000000' // the mock declines numbers ending in 0000

async function agencyToken(request: APIRequestContext): Promise<string> {
  const res = await request.post(`${API}/api/v1/auth/login`, { data: { email: AGENCY, password: PASSWORD } })
  return (await res.json()).data.access_token as string
}

/** Issues (unsent) links for active leases until one has a balance payable with mock_momo. */
async function linkWithBalance(request: APIRequestContext, token: string) {
  const auth = { Authorization: `Bearer ${token}` }
  const leases = (await (await request.get(`${API}/api/v1/leases?status=active&limit=25`, { headers: auth })).json()).data?.items ?? []
  for (const lease of leases) {
    const issued = await request.post(`${API}/api/v1/payment-links`, { headers: auth, data: { lease_id: lease.id, channel: 'none' } })
    if (issued.status() !== 201) continue
    const link = (await issued.json()).data
    const tokenPart = String(link.url).split('/pay/')[1]
    const summary = (await (await request.get(`${API}/api/v1/public/payment-links/${tokenPart}`)).json()).data
    if (summary?.balance?.balance > 0 && summary.providers?.includes('mock_momo')) {
      return { leaseId: lease.id as string, url: link.url as string, path: `/pay/${tokenPart}`, summary }
    }
  }
  return null
}

test('a renter opens a payment link without signing in and pays; a declined payment can be retried', async ({ browser, request }) => {
  const token = await agencyToken(request)
  const link = await linkWithBalance(request, token)
  test.skip(!link, `no active lease of ${AGENCY} has a balance payable with Mock Mobile Money`)

  // A fresh context: no session, no stored token.
  const context = await browser.newContext()
  const page = await context.newPage()
  await page.goto(link!.path)

  await expect(page.getByTestId('paylink-form')).toBeVisible({ timeout: 15_000 })
  await expect(page.getByTestId('paylink-agency')).not.toHaveText('')
  await expect(page.getByTestId('paylink-balance')).toContainText(/\d/)

  await page.locator('input[name="paylink-provider"][value="mock_momo"]').check()
  const useOther = page.getByTestId('paylink-use-other')
  if (await useOther.count()) await useOther.check()
  await page.getByTestId('paylink-identifier').fill(DECLINED_PHONE)
  if (await page.getByTestId('paylink-amount').count()) await page.getByTestId('paylink-amount').fill('100')
  await page.getByTestId('paylink-submit').click()

  // The mock declines: the page comes back to the form with an explanation,
  // without a reload, and the renter can try again.
  await expect(page.getByTestId('paylink-notice')).toBeVisible({ timeout: 20_000 })
  await expect(page.getByTestId('paylink-form')).toBeVisible()

  // The saved number is now offered, masked.
  await page.reload()
  await page.locator('input[name="paylink-provider"][value="mock_momo"]').check()
  await expect(page.getByTestId('paylink-use-saved')).toBeVisible()
  await expect(page.locator('body')).toContainText('•••• 00')
  await expect(page.locator('body')).not.toContainText('0700000000')

  // A newer link replaces this one.
  await request.post(`${API}/api/v1/payment-links`, {
    headers: { Authorization: `Bearer ${token}` }, data: { lease_id: link!.leaseId, channel: 'none' },
  })
  await page.reload()
  await expect(page.getByTestId('paylink-unusable')).toBeVisible({ timeout: 15_000 })
  await context.close()
})

test('an unknown payment link is refused', async ({ browser }) => {
  const context = await browser.newContext()
  const page = await context.newPage()
  await page.goto('/pay/' + 'A'.repeat(43))
  await expect(page.getByTestId('paylink-unusable')).toBeVisible({ timeout: 15_000 })
  await expect(page.getByTestId('paylink-form')).toHaveCount(0)
  await context.close()
})
