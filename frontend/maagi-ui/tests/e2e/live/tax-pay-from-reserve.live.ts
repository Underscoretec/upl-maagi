/**
 * Live end-to-end (real dev backend, no mocks): paying property tax from an owner's tax reserve.
 * From the Payment Center the agency opens Pay tax, keeps one instalment ticked with an amount the
 * owner's free reserve covers and creates the payment (a draft disbursement to the tax authority).
 * Path B runs first, while nothing is used: a draft for the instalment is created through the API and
 * cancelled; its allocation shows released and the allocated amount and free reserve are back.
 * Path A: the payment is signed and marked deposited through the API; the instalment's paid amount
 * grows, the owner's reserve falls by the amount and the tax file page lists the payment.
 *
 * Seeding a tax reserve through the API is not possible in one test (it needs an owner-approved
 * funding plan, then a renter payment allocated to that owner), so the spec uses an owner that
 * already has a free reserve and skips otherwise.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-pay-from-reserve.live.ts
 *   LIVE_SESSION_FILE=login.json npx playwright test --project=live tests/e2e/live/tax-pay-from-reserve.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_ADMIN_EMAIL, LIVE_PASSWORD or LIVE_SESSION_FILE (see support/session.ts).
 * Run it on a test agency: the payment of path A is deposited (it moves real ledger balances there);
 * the draft of path B is cancelled.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

interface Money { amount: number; currency: string }
interface Row {
  id: string
  dossier_id: string
  fiscal_year: number
  accounting_post: string
  taxpayer: { owner_id: string; name: string }
  paid: Money
  allocated: Money
  payable: Money
  reserve_available: Money
  reserve_committed: Money
}
interface Allocation { id: string; disbursement_id: string; installment_id: string; status: string; from_reserve: number }

let session: LiveSession
let target: (Row & { free: number }) | undefined
const toCancel: string[] = []

const free = (r: Row) => r.reserve_available.amount - r.reserve_committed.amount

async function payableRows(request: APIRequestContext, ownerId?: string): Promise<Row[]> {
  const q = `/tax/obligations?payable=true&page_size=100${ownerId ? `&owner_id=${ownerId}` : ''}`
  const body = (await (await api(request, session).get(q)).json()).data
  return (body.items ?? []) as Row[]
}

async function dossier(request: APIRequestContext, id: string) {
  const res = await api(request, session).get(`/tax/dossiers/${id}`)
  expect(res.ok(), await res.text()).toBeTruthy()
  return (await res.json()).data as { obligations: Row[]; payments: Allocation[] | null }
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const rows = await payableRows(request)
  const pick = rows.find((r) => free(r) > 0 && r.payable.amount > 0)
  if (pick) target = { ...pick, free: free(pick) }
})

test.afterAll(async ({ request }) => {
  if (!session) return
  for (const id of toCancel) await api(request, session).patch(`/disbursements/${id}`, { action: 'cancel', reason: 'live test' })
})

test('cancel a tax draft, then pay tax from the reserve through the dialog and deposit it', async ({ page, request }) => {
  test.skip(
    !target,
    'no owner with a tax reserve and a payable instalment on this environment; set one up with an approved funding plan and a collected rent',
  )
  const row = target!
  const currency = row.payable.currency
  const exponent = ['XOF', 'XAF', 'JPY', 'KRW', 'GNF'].includes(currency) ? 0 : 2
  const amount = Math.min(row.payable.amount, row.free)
  const before = (await dossier(request, row.dossier_id)).obligations.find((o) => o.id === row.id)!

  // Path B first, while the instalment and the reserve are untouched: a draft for the instalment, cancelled.
  const c = api(request, session)
  const allocatedBefore = before.allocated.amount
  const created = await c.post('/disbursements', {
    payee_type: 'tax_authority',
    payee_id: row.taxpayer.owner_id,
    payee_name_hint: 'Tax authority',
    method: 'bank_transfer',
    amount: { amount, currency },
    ...(row.accounting_post ? { accounting_post: row.accounting_post } : {}),
    tax_allocations: [{ obligation_id: row.id, from_reserve: amount, advance: 0 }],
  })
  expect(created.ok(), await created.text()).toBeTruthy()
  const draftId = (await created.json()).data.id as string
  toCancel.push(draftId)
  const during = (await payableRows(request, row.taxpayer.owner_id)).find((r) => r.id === row.id)!
  expect(during.allocated.amount).toBe(allocatedBefore + amount)
  const cancelled = await c.patch(`/disbursements/${draftId}`, { action: 'cancel', reason: 'live test' })
  expect(cancelled.ok(), await cancelled.text()).toBeTruthy()
  toCancel.pop()
  const released = (await dossier(request, row.dossier_id)).payments?.find((p) => p.disbursement_id === draftId)
  expect(released?.status).toBe('released')
  const back = (await payableRows(request, row.taxpayer.owner_id)).find((r) => r.id === row.id)!
  expect(back.allocated.amount).toBe(allocatedBefore)
  expect(free(back)).toBe(row.free)

  // The dialog: keep only this instalment ticked, with an amount the reserve covers.
  await signIn(page, session)
  await page.goto('/financial/payment-center')
  await page.getByTestId('payment-center-tab-payables').click()
  await page.getByTestId('pay-tax-btn').click()
  await expect(page.getByTestId('pay-tax-dialog')).toBeVisible()
  await expect(page.getByTestId(`pay-tax-row-${row.id}`)).toBeVisible()
  const ticks = page.locator('[data-testid^="pay-tax-tick-"]')
  for (let i = 0; i < (await ticks.count()); i++) await ticks.nth(i).uncheck()
  await page.getByTestId(`pay-tax-tick-${row.id}`).check()
  await page.getByTestId(`pay-tax-amount-${row.id}`).fill(String(amount / 10 ** exponent))
  await expect(page.getByTestId('pay-tax-submit')).toBeEnabled()
  await page.getByTestId('pay-tax-submit').click()
  await expect(page.getByTestId('pay-tax-dialog')).toHaveCount(0)

  // The draft exists: the tax file lists it as planned.
  let planned: Allocation | undefined
  await expect.poll(async () => {
    planned = (await dossier(request, row.dossier_id)).payments?.find((p) => p.installment_id === row.id && p.status === 'planned')
    return planned?.disbursement_id ?? ''
  }).not.toBe('')
  const disbursementId = planned!.disbursement_id
  toCancel.push(disbursementId)
  await page.goto(`/financial/payment-center?d=${disbursementId}`)
  await expect(page.getByTestId('disbursement-tax-allocations')).toBeVisible()

  // Path A: signed and deposited through the API.
  for (const body of [{ action: 'request_signature' }, { action: 'mark_deposited', deposit_reference: `LIVE-${Date.now()}` }]) {
    const res = await c.patch(`/disbursements/${disbursementId}`, body)
    expect(res.ok(), await res.text()).toBeTruthy()
  }
  toCancel.pop()
  const after = (await dossier(request, row.dossier_id)).obligations.find((o) => o.id === row.id)!
  expect(after.paid.amount).toBe(before.paid.amount + amount)
  // A partly paid instalment past its due date reads as overdue.
  expect(['paid', 'partial', 'overdue']).toContain((after as unknown as { status: string }).status)
  const ownerRows = await payableRows(request, row.taxpayer.owner_id)
  if (ownerRows.length > 0) expect(free(ownerRows[0])).toBe(row.free - amount)
  await page.goto(`/property-tax/tax-files/${row.dossier_id}`)
  await expect(page.getByTestId('tax-file-payments')).toBeVisible()
  await expect(page.locator('[data-testid="tax-file-payment"][data-status="sent"]').first()).toBeVisible()
})
