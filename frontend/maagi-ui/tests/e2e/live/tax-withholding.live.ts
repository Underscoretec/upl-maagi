/**
 * Live end-to-end (real dev backend, no mocks): the Withholding page of the Tax menu lists the renter
 * withholding proof requests the API returns (one per lease, owner and owner instalment date), or says
 * none exist yet; opening a request shows the documents the country asks for.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-withholding.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_ADMIN_EMAIL, LIVE_PASSWORD or LIVE_SESSION_FILE (see support/session.ts).
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
})

test('the Withholding page lists what the API returns', async ({ page, request }) => {
  const res = await api(request, session).get('/tax/withholding-proofs')
  expect(res.ok(), await res.text()).toBeTruthy()
  const data = (await res.json()).data

  await signIn(page, session)
  await page.goto('/property-tax')
  const nav = page.getByTestId('nav-tax-withholding')
  if (!(await nav.isVisible())) await page.getByRole('button', { name: /^(Tax|Fiscalité)$/ }).click()
  await nav.click()
  await expect(page).toHaveURL(/\/property-tax\/withholding/)
  await expect(page.getByTestId('tax-withholding')).toBeVisible()

  if (data.items.length === 0) {
    await expect(page.getByTestId('withholding-empty')).toBeVisible()
    return
  }
  const first = data.items[0]
  const row = page.getByTestId(`withholding-row-${first.id}`)
  await expect(row).toBeVisible()
  await row.click()
  const detail = page.getByTestId('withholding-detail')
  await expect(detail).toBeVisible()
  for (const code of first.required_proofs as string[]) {
    await expect(detail.getByTestId(`proof-${code}`)).toBeVisible()
  }
  await expect(detail).not.toContainText('payment_receipt')
})
