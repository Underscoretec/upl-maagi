/**
 * Live end-to-end (real dev backend, no mocks): the DGI account statement and payments outside the Payment Center.
 *
 * On the test owner "E2E Tax" (its 2026 tax file, notice E2E-TAX-2026-001): the agency types an account statement
 * through the UI (one row for 2026 matched by the property's cadastral reference, one past-year row for 2025), checks
 * the rows against the total row, saves a draft and records it; the recorded statement shows each row's outcome and the
 * 2025 tax file it created. On the 2026 tax file the agency records a payment by the owner, sees it with its source and
 * "receipt missing", then cancels it; a paid-to-date below what MAAGI holds is refused with a sentence.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-statements.live.ts --workers=1
 *
 * Everything it creates is named "E2E statements test" (statement tax label, payment notes, receipt "E2E-STMT-*"); the
 * test owner's property gets the cadastral reference E2E-CAD-STMT when it has none. A statement records once and cannot
 * be removed: run this on the test agency only. Env: see support/session.ts.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

const CADASTRAL = 'E2E-CAD-STMT'
const LABEL = 'E2E statements test'
let session: LiveSession
let ownerId = ''
let dossierId = ''
let assetId = ''
let assetRef = ''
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
  ownerId = owner!.id
  const files = await data<{ items: { id: string; taxable_asset: { id: string; authority_reference: string } }[] }>(
    await c.get(`/tax/dossiers?owner_id=${ownerId}&fiscal_year=2026`),
  )
  test.skip(files.items.length === 0, 'the test owner has no 2026 tax file')
  dossierId = files.items[0].id
  assetId = files.items[0].taxable_asset.id
  assetRef = files.items[0].taxable_asset.authority_reference
  if (!assetRef) {
    const res = await c.patch(`/tax/taxable-assets/${assetId}`, { authority_reference: CADASTRAL })
    expect(res.ok(), await res.text()).toBeTruthy()
    assetRef = CADASTRAL
  }
})

test('type a DGI account statement, record it, and see what recording did', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto('/property-tax/statements')
  await expect(page.getByTestId('tax-statements')).toBeVisible()
  await page.getByTestId('statement-new').click()
  await expect(page.getByTestId('tax-statement')).toBeVisible()

  // Taxpayer, date, label
  await page.getByTestId('statement-taxpayer').click()
  await page.getByTestId('statement-taxpayer-search').fill('E2E Tax')
  await page.locator('[data-testid^="statement-taxpayer-option-"]').first().click()
  await page.getByTestId('statement-at').fill('2026-12-22T09:30')
  await page.getByTestId('statement-tax-label').fill(LABEL)

  // Row 1: 2026, the notice of the tax file (matched by year and property). Row 2: 2025, a past year.
  const fill = async (i: number, v: Record<string, string>) => {
    for (const [k, value] of Object.entries(v)) {
      const input = page.getByTestId(`statement-${k}-${i}`)
      await input.fill(value)
      await input.blur()
    }
  }
  await fill(0, { cadastral: assetRef, post: '908', year: '2026', amount_issued: '288000', paid: '80000', remaining: '208000' })
  await page.getByTestId('statement-add-row').click()
  await fill(1, { cadastral: assetRef, post: '908', year: '2025', amount_issued: '100000', paid: '40000', remaining: '60000' })

  // The rows do not add up to a wrong total row, and do to the right one.
  await page.getByTestId('statement-total-amount_issued').fill('999')
  await page.getByTestId('statement-total-amount_issued').blur()
  await expect(page.getByTestId('statement-total-check')).toContainText('differ')
  await expect(page.getByTestId('statement-gap-amount_issued')).toBeVisible()
  await expect(page.getByTestId('statement-record')).toBeDisabled()
  for (const [k, v] of Object.entries({ amount_issued: '388000', paid: '120000', remaining: '268000' })) {
    await page.getByTestId(`statement-total-${k}`).fill(v)
    await page.getByTestId(`statement-total-${k}`).blur()
  }
  await expect(page.getByTestId('statement-total-check')).toContainText('add up')

  // Save the draft: the page moves to the statement's own address.
  await page.getByTestId('statement-save-draft').click()
  await expect(page).toHaveURL(/\/property-tax\/statements\/[0-9a-f-]{36}$/)
  const statementId = page.url().split('/').pop()!
  await expect(page.getByTestId('statement-status')).toContainText('Draft')

  // Record it (confirmed in the design system's dialog).
  await page.getByTestId('statement-record').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page.getByTestId('statement-status')).toContainText('Recorded')
  await expect(page.getByTestId('statement-outcome')).toBeVisible()
  await expect(page.getByTestId('statement-match-0')).toContainText(/Matched by/)
  await expect(page.getByTestId('statement-match-1')).toContainText(/Past year created|Matched by year and property/)
  await expect(page.getByTestId('statement-file-link-0')).toBeVisible()
  await expect(page.getByTestId('statement-file-link-1')).toBeVisible()
  // On the first run the 2025 row writes an opening payment, shown in plain words; a later run adds only what is new.
  if (await page.getByTestId('statement-effects-1').count()) {
    await expect(page.getByTestId('statement-effects-1')).toContainText('Opening payment')
  }

  // Through the API: recorded, and the statement lists as recorded.
  const s = await data<{ status: string; rows: { dossier_id: string; match: string }[] }>(await api(request, session).get(`/tax/account-statements/${statementId}`))
  expect(s.status).toBe('recorded')
  expect(s.rows[0].dossier_id).toBe(dossierId)

  // Recorded without its file: flagged "File missing", in the list too, until the file is attached.
  await expect(page.getByTestId('statement-file-missing')).toBeVisible()
  await expect(page.getByTestId('statement-file-missing-help')).toBeVisible()
  await page.goto('/property-tax/statements')
  await expect(page.getByTestId(`statement-list-row-${statementId}`)).toContainText('Recorded')
  await expect(page.getByTestId(`statement-file-missing-${statementId}`)).toBeVisible()

  await page.goto(`/property-tax/statements/${statementId}`)
  await page.getByTestId('statement-file').setInputFiles({
    name: 'statement.pdf',
    mimeType: 'application/pdf',
    buffer: Buffer.from('%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj 2 0 obj<</Type/Pages/Count 0/Kids[]>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n')
  })
  await page.getByTestId('statement-file-attach').click()
  await expect(page.getByTestId('statement-file-missing')).toHaveCount(0)
  await expect(page.getByTestId('statement-file-open')).toBeVisible()
  await expect(page.getByTestId('statement-status')).toContainText('Recorded')
})

test.afterAll(async ({ request }) => {
  // Whatever a failed run left behind: payments by the owner made after the run began are cancelled.
  if (!session || !dossierId) return
  const c = api(request, session)
  const file = await data<{ outside_payments: { payment_id?: string; source: string; cancellable: boolean; created_at: string }[] | null }>(await c.get(`/tax/dossiers/${dossierId}`))
  const ids = new Set((file.outside_payments ?? []).filter((p) => p.source === 'owner_direct' && p.cancellable && p.payment_id && new Date(p.created_at) >= new Date(startedAt)).map((p) => p.payment_id!))
  for (const id of ids) await c.patch(`/tax/dossiers/${dossierId}`, { action: 'cancel_payment', payment_id: id })
})

test('record a payment by the owner on the tax file, see its source and receipt status, cancel it', async ({ page }) => {
  await signIn(page, session)
  await page.goto(`/property-tax/tax-files/${dossierId}`)
  await expect(page.getByTestId('tax-file-payments')).toBeVisible()
  const before = await page.getByTestId('tax-file-payment').count()

  // The accounting post belongs to the notice: changed from the notice, shown on it and on the tax file.
  await page.getByTestId('notice-accounting-post-edit').click()
  await page.getByTestId('notice-accounting-post-input').fill('908')
  await page.getByTestId('notice-accounting-post-save').click()
  await expect(page.getByTestId('notice-accounting-post-line')).toContainText('908')
  await expect(page.getByTestId('tax-file-accounting-post')).toContainText('908')

  // Paid to date below what MAAGI holds is refused with a sentence, never a code.
  await page.getByTestId('tax-file-paid-to-date').click()
  await page.getByTestId('paid-to-date-amount').fill('1')
  await page.getByTestId('paid-to-date-save').click()
  await expect(page.getByTestId('paid-to-date-error')).toContainText('already holds')
  await expect(page.getByTestId('paid-to-date-error')).not.toContainText('tax.payment')
  await page.getByTestId('paid-to-date-dialog').getByRole('button', { name: 'Cancel' }).click()
  await expect(page.getByTestId('paid-to-date-dialog')).toHaveCount(0)

  // A payment by the owner, instalments chosen (pre-filled by due date).
  await page.getByTestId('tax-file-record-owner-payment').click()
  await page.getByTestId('owner-payment-amount').fill('1000')
  await page.getByTestId('owner-payment-notes').fill(LABEL)
  await page.getByTestId('owner-payment-choose').check()
  await expect(page.getByTestId('owner-payment-allocated')).toContainText(/1\s000/)
  await page.getByTestId('owner-payment-save').click()
  await expect(page.getByTestId('owner-payment-dialog')).toHaveCount(0)

  await expect(page.getByTestId('tax-file-payment')).toHaveCount(before + 1)
  const cancelledBefore = await page.locator('[data-testid="tax-file-payment"][data-source="owner_direct"][data-status="cancelled"]').count()
  const row = page.locator('[data-testid="tax-file-payment"][data-source="owner_direct"][data-status="paid"]').first()
  await expect(row).toContainText('Paid by the owner')
  await expect(row.getByTestId('tax-file-payment-receipt')).toContainText('Receipt missing')

  // Cancel it.
  await row.getByTestId('tax-file-payment-cancel').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  // A cancelled payment stays in the list, marked cancelled, and cannot be cancelled again.
  await expect(page.locator('[data-testid="tax-file-payment"][data-source="owner_direct"][data-status="cancelled"]')).toHaveCount(cancelledBefore + 1)
  await expect(page.locator('[data-testid="tax-file-payment"][data-source="owner_direct"][data-status="paid"]')).toHaveCount(0)
})
