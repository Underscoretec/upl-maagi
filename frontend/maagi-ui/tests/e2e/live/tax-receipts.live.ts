/**
 * Live end-to-end (real dev backend, no mocks): DGI receipts (quittances) and the payments they prove.
 *
 * On the test owner "E2E Tax" (its 2026 tax file): a payment by the owner is recorded with no receipt number; from the
 * tax file the agency chooses "Record a receipt", which opens the receipt page with that payment ticked and its post;
 * it types the number, date and amount, attaches a small PDF and saves (Received), verifies it (Verified), sees the
 * receipt number on the tax file, reopens and deletes it. A receipt added from a file alone (no QR code) is kept
 * "To complete". The DGI lookup is never exercised: the files carry no QR code and nothing calls the DGI website.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-receipts.live.ts --workers=1
 *
 * Everything it creates is named "E2E-RCPT-*" and removed afterwards (receipts deleted, the payment cancelled).
 * Env: see support/session.ts.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

const POST = '908'
const RUN = Date.now().toString(36).toUpperCase()
const NUMBER = `E2E-RCPT-${RUN}`
const PDF = {
  name: 'receipt.pdf',
  mimeType: 'application/pdf',
  buffer: Buffer.from('%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj 2 0 obj<</Type/Pages/Count 0/Kids[]>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n')
}
let session: LiveSession
let dossierId = ''
let paymentId = ''
let rowId = ''
const startedAt = new Date().toISOString()

async function data<T>(res: Awaited<ReturnType<APIRequestContext['get']>>): Promise<T> {
  expect(res.ok(), await res.text()).toBeTruthy()
  return (await res.json()).data as T
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const owners = await data<{ items: { id: string; first_name: string; last_name: string }[] }>(await c.get('/owners?search=E2E%20Tax&page_size=50'))
  const owner = owners.items.find((o) => o.first_name === 'E2E' && o.last_name === 'Tax')
  test.skip(!owner, 'the test owner "E2E Tax" does not exist on this environment')
  const files = await data<{ items: { id: string }[] }>(await c.get(`/tax/dossiers?owner_id=${owner!.id}&fiscal_year=2026`))
  test.skip(files.items.length === 0, 'the test owner has no 2026 tax file')
  dossierId = files.items[0].id
  // A payment by the owner with no receipt number, at post 908.
  const paid = await data<{ payment_id?: string }>(
    await c.patch(`/tax/dossiers/${dossierId}`, { action: 'record_owner_payment', date: `${new Date().toISOString().slice(0, 10)}T00:00:00Z`, amount: 1000, accounting_post: POST, notes: 'E2E-RCPT payment' })
  )
  paymentId = paid.payment_id ?? ''
  const file = await data<{ outside_payments: { id: string; payment_id?: string }[] | null }>(await c.get(`/tax/dossiers/${dossierId}`))
  rowId = (file.outside_payments ?? []).find((p) => p.payment_id === paymentId)?.id ?? ''
  expect(rowId, 'the payment shows on the tax file').not.toBe('')
})

test.afterAll(async ({ request }) => {
  if (!session || !dossierId) return
  const c = api(request, session)
  // Receipts of this run: reopen and delete them, then cancel the payment.
  const list = await c.get('/tax/receipts?search=E2E-RCPT&page_size=100')
  if (list.ok()) {
    const items = ((await list.json()).data?.items ?? []) as { id: string; status: string; created_at: string; number: string }[]
    for (const r of items.filter((x) => new Date(x.created_at) >= new Date(startedAt) || x.number === NUMBER)) {
      if (r.status === 'verified') await c.patch(`/tax/receipts/${r.id}`, { action: 'unverify' })
      await c.del(`/tax/receipts/${r.id}`)
    }
  }
  const all = await c.get('/tax/receipts?status=to_complete&page_size=100')
  if (all.ok()) {
    for (const r of (((await all.json()).data?.items ?? []) as { id: string; created_at: string; number: string }[]).filter((x) => !x.number && new Date(x.created_at) >= new Date(startedAt))) {
      await c.del(`/tax/receipts/${r.id}`)
    }
  }
  if (paymentId) await c.patch(`/tax/dossiers/${dossierId}`, { action: 'cancel_payment', payment_id: paymentId })
})

test('record a receipt from a payment of the tax file, verify it, see it on the tax file, reopen and delete it', async ({ page }) => {
  await signIn(page, session)
  await page.goto(`/property-tax/tax-files/${dossierId}`)
  await expect(page.getByTestId('tax-file-payments')).toBeVisible()

  // The payment has no receipt: "Record a receipt" opens the receipt page with it ticked and its post.
  const record = page.locator(`[data-testid="tax-file-payment-record-receipt"][data-record-id="${rowId}"]`)
  await expect(record).toBeVisible()
  await record.click()
  await expect(page.getByTestId('tax-receipt')).toBeVisible()
  await expect(page).toHaveURL(/\/property-tax\/receipts\/new\?/)
  await expect(page.getByTestId('receipt-post')).toHaveValue(POST)
  const tick = page.getByTestId(`receipt-picker-payment:${rowId}`).locator('input[type="checkbox"]')
  await expect(tick).toBeChecked()
  // The amount is suggested from the payment ticked until it is typed.
  await expect(page.getByTestId('receipt-amount')).toHaveValue(/^1000$/)

  // Without a file the receipt cannot be verified (and is not even saved until it has a file or a payment).
  await page.getByTestId('receipt-number').fill(NUMBER)
  await page.getByTestId('receipt-date').fill(new Date().toISOString().slice(0, 10))
  await page.getByTestId('receipt-file').setInputFiles(PDF)
  await page.getByTestId('receipt-save').click()
  await expect(page).toHaveURL(/\/property-tax\/receipts\/[0-9a-f-]{36}$/)
  await expect(page.getByTestId('receipt-status')).toContainText('Received')
  await expect(page.getByTestId('receipt-file-open')).toBeVisible()
  await expect(page.getByTestId('receipt-lines-total')).toContainText(/1\s?000/)
  await expect(page.getByTestId('receipt-gap')).toHaveCount(0)

  // Verify (design-system confirm).
  await page.getByTestId('receipt-verify').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page.getByTestId('receipt-status')).toContainText('Verified')
  await expect(page.getByTestId('receipt-reopen')).toBeVisible()
  await expect(page.getByTestId('receipt-save')).toHaveCount(0)
  await expect(page.getByTestId('receipt-number')).toBeDisabled()

  // The tax file shows the receipt number as a link, verified.
  await page.goto(`/property-tax/tax-files/${dossierId}`)
  await expect(page.getByTestId('tax-file-payments')).toBeVisible()
  const link = page.getByTestId('tax-file-payment-receipt-link').filter({ hasText: NUMBER })
  await expect(link).toBeVisible()

  // The list finds it by number.
  await page.goto('/property-tax/receipts')
  await page.getByTestId('receipts-search').fill(NUMBER)
  const listRow = page.locator('[data-testid^="receipt-row-"]').filter({ hasText: NUMBER })
  await expect(listRow).toHaveCount(1)
  await expect(listRow).toContainText('Verified')
  await listRow.click()

  // Reopen, then delete.
  await page.getByTestId('receipt-reopen').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page.getByTestId('receipt-status')).toContainText('Received')
  await page.getByTestId('receipt-delete').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page).toHaveURL(/\/property-tax\/receipts$/)
  await page.goto(`/property-tax/tax-files/${dossierId}`)
  await expect(page.locator(`[data-testid="tax-file-payment-record-receipt"][data-record-id="${rowId}"]`)).toBeVisible()
})

test('add a receipt from its file alone: it is kept to complete, with no DGI call', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/property-tax/receipts')
  await expect(page.getByTestId('tax-receipts')).toBeVisible()
  await page.getByTestId('receipts-files').setInputFiles(PDF)
  const uploads = page.getByTestId('receipts-uploads')
  await expect(uploads).toBeVisible()
  await expect(uploads.getByRole('button', { name: 'Open' })).toBeVisible()
  await uploads.getByRole('button', { name: 'Open' }).click()
  await expect(page.getByTestId('tax-receipt')).toBeVisible()
  await expect(page.getByTestId('receipt-status')).toContainText(/To complete|Reading/)
  await expect(page.getByTestId('receipt-file-open')).toBeVisible()
  // Verification waits for a payment.
  await expect(page.getByTestId('receipt-verify')).toBeDisabled()
  await expect(page.getByTestId('receipt-verify-reason')).toBeVisible()
  await page.getByTestId('receipt-delete').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page).toHaveURL(/\/property-tax\/receipts$/)
})
