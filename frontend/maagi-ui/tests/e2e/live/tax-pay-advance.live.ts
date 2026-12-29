/**
 * Live end-to-end (real dev backend, no mocks): advancing an owner's shortfall when paying property tax (property tax
 * redesign P0.4c).
 *
 * A draft payment to the tax authority is created through the API for one payable instalment, with the part the
 * owner's free reserve does not cover as an advance. The owner's advance appears with the draft (source tax_payment),
 * the payment cannot be sent while the advance waits, approving the advance does not pay it, and cancelling the
 * payment withdraws it. Nothing is deposited. The Pay tax dialog offers the advance on an owner short of reserve.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-pay-advance.live.ts --workers=1
 *
 * Leaves behind: the cancelled draft and the withdrawn (rejected) advance. Env: see support/session.ts.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

interface Money { amount: number; currency: string }
interface Row {
  id: string
  accounting_post: string
  taxpayer: { owner_id: string }
  payable: Money
  reserve_available: Money
  reserve_committed: Money
}
interface Advance { id: string; status: string; source?: string; tax_payment_id?: string; principal_amount: Money }

let session: LiveSession
let row: Row | undefined
let draftId = ''

const free = (r: Row) => Math.max(0, r.reserve_available.amount - r.reserve_committed.amount)

async function advanceFor(request: APIRequestContext, ownerId: string, paymentId: string): Promise<Advance | undefined> {
  const res = await api(request, session).get(`/owners/${ownerId}/advances?limit=100`)
  expect(res.ok(), await res.text()).toBeTruthy()
  const body = (await res.json()).data
  return ((body.items ?? body.advances ?? []) as Advance[]).find((a) => a.tax_payment_id === paymentId)
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const body = (await (await api(request, session).get('/tax/obligations?payable=true&page_size=200')).json()).data
  row = ((body.items ?? []) as Row[]).find((r) => r.payable.amount > free(r))
})

test.afterAll(async ({ request }) => {
  if (session && draftId) await api(request, session).patch(`/disbursements/${draftId}`, { action: 'cancel', reason: 'live test' })
})

test('advance a shortfall: requested with the draft, holds the send, withdrawn on cancel', async ({ page, request }) => {
  test.skip(!row, 'no payable instalment beyond its owner\'s free reserve on this environment')
  const r = row!
  const c = api(request, session)
  const fromReserve = free(r)
  const advance = r.payable.amount - fromReserve
  const created = await c.post('/disbursements', {
    payee_type: 'tax_authority',
    payee_id: r.taxpayer.owner_id,
    payee_name_hint: 'Tax authority',
    method: 'bank_transfer',
    amount: { amount: r.payable.amount, currency: r.payable.currency },
    ...(r.accounting_post ? { accounting_post: r.accounting_post } : {}),
    tax_allocations: [{ obligation_id: r.id, from_reserve: fromReserve, advance }],
  })
  expect(created.ok(), await created.text()).toBeTruthy()
  draftId = (await created.json()).data.id as string

  const requested = await advanceFor(request, r.taxpayer.owner_id, draftId)
  expect(requested, 'the owner\'s advance is requested with the draft').toBeTruthy()
  expect(requested!.source).toBe('tax_payment')
  expect(requested!.status).toBe('requested')
  expect(requested!.principal_amount.amount).toBe(advance)

  expect((await c.patch(`/disbursements/${draftId}`, { action: 'request_signature' })).ok()).toBeTruthy()
  const held = await c.patch(`/disbursements/${draftId}`, { action: 'mark_deposited', deposit_reference: `LIVE-${Date.now()}` })
  expect(held.status()).toBe(409)
  expect((await held.json()).error?.code ?? (await held.json()).code).toBe('TAX_PAYMENT_ADVANCE_PENDING')

  // Approval pays nothing by itself (when the agency has the funds to approve it).
  const approve = await c.patch(`/owners/${r.taxpayer.owner_id}/advances/${requested!.id}`, { action: 'approve' })
  if (approve.ok()) expect((await advanceFor(request, r.taxpayer.owner_id, draftId))!.status).toBe('approved')

  const cancelled = await c.patch(`/disbursements/${draftId}`, { action: 'cancel', reason: 'live test' })
  expect(cancelled.ok(), await cancelled.text()).toBeTruthy()
  const id = draftId
  draftId = ''
  expect((await advanceFor(request, r.taxpayer.owner_id, id))!.status).toBe('rejected')

  // The dialog offers the advance on an owner short of reserve.
  await signIn(page, session)
  await page.goto('/financial/payment-center')
  await page.getByTestId('payment-center-tab-payables').click()
  await page.getByTestId('pay-tax-btn').click()
  await expect(page.getByTestId('pay-tax-dialog')).toBeVisible()
  const ticks = page.locator('[data-testid^="pay-tax-tick-"]')
  for (let i = 0; i < (await ticks.count()); i++) await ticks.nth(i).uncheck()
  await page.getByTestId(`pay-tax-tick-${r.id}`).check()
  await expect(page.getByTestId(`pay-tax-advance-${r.taxpayer.owner_id}`)).toBeVisible()
  await page.getByTestId(`pay-tax-advance-${r.taxpayer.owner_id}`).check()
  await expect(page.getByTestId('pay-tax-advance-note')).toBeVisible()
  await expect(page.getByTestId('pay-tax-submit')).toBeEnabled()
})
