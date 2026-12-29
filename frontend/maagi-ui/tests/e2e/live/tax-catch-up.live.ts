/**
 * Live end-to-end (real dev backend, no mocks): the catch-up schedule and arrears payment plans (property tax redesign
 * P0.4g).
 *
 * On the test owner "E2E Tax": the tax file shows its catch-up when an instalment was missed (what is owed spread over
 * the coming due dates, or due now after the last one), the register shows the next catch-up payment, Pay tax receives
 * the pre-fill, and an arrears payment plan is recorded and cancelled on the taxpayer's page.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-catch-up.live.ts --workers=1
 *
 * Leaves behind: the cancelled plan (kept as history). Env: see support/session.ts.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession
let profileId = ''
let dossierId = ''

async function data<T>(res: Awaited<ReturnType<APIRequestContext['get']>>): Promise<T> {
  expect(res.ok(), await res.text()).toBeTruthy()
  return (await res.json()).data as T
}

interface CatchUp {
  behind: boolean
  owed: number
  overdue: number
  due_now: number
  next_amount: number
  coming: { date: string; catch_up: number }[]
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const owners = await data<{ items: { id: string; first_name: string; last_name: string }[] }>(await c.get('/owners?search=E2E%20Tax&page_size=50'))
  const owner = owners.items.find((o) => o.first_name === 'E2E' && o.last_name === 'Tax')
  test.skip(!owner, 'the test owner "E2E Tax" does not exist on this environment')
  const reg = await data<{ rows: { dossier_id: string; taxpayer_profile_id?: string; overdue_amount: number }[] }>(
    await c.get(`/tax/register?owner_id=${owner!.id}`)
  )
  const row = (reg.rows ?? []).find((r) => r.taxpayer_profile_id && r.overdue_amount > 0)
  test.skip(!row, 'the test owner has no tax file with an overdue instalment')
  profileId = row!.taxpayer_profile_id!
  dossierId = row!.dossier_id
})

test('catch-up on the tax file, the register and Pay tax; an arrears plan recorded and cancelled', async ({ page, request }) => {
  const c = api(request, session)
  const file = await data<{ catch_up?: CatchUp }>(await c.get(`/tax/dossiers/${dossierId}`))
  expect(file.catch_up, 'the tax file carries its catch-up').toBeTruthy()
  const cu = file.catch_up!
  expect(cu.behind).toBe(true)
  // What is owed is either spread over the coming dates or due now: never lost.
  const spread = cu.coming.reduce((s, x) => s + x.catch_up, 0) + cu.due_now
  expect(spread).toBe(cu.owed)

  await signIn(page, session)
  await page.goto(`/property-tax/tax-files/${dossierId}`)
  await expect(page.getByTestId('tax-file-catch-up')).toBeVisible()

  await page.goto('/property-tax/register')
  await page.getByTestId('tax-register-search').fill('E2E Tax')
  await expect(page.getByTestId(`tax-register-catch-up-${dossierId}`)).toBeVisible()

  // Pay tax: the file's instalments carry the catch-up pre-fill.
  const payable = await data<{ items?: { dossier_id: string; catch_up?: { amount: number } }[] } | { dossier_id: string; catch_up?: { amount: number } }[]>(
    await c.get('/tax/obligations?payable=true&limit=500')
  )
  const items = Array.isArray(payable) ? payable : (payable.items ?? [])
  const mine = items.filter((i) => i.dossier_id === dossierId)
  if (mine.length) expect(mine.some((i) => i.catch_up !== undefined)).toBe(true)

  // An arrears plan, recorded and cancelled on the taxpayer's page.
  await page.goto(`/property-tax/accounts/${profileId}/documents`)
  await expect(page.getByTestId('arrears-plans-panel')).toBeVisible()
  await page.getByTestId('arrears-plan-new').click()
  await page.getByTestId('arrears-plan-reference').fill('E2E catch-up test')
  const y = new Date().getFullYear()
  await page.getByTestId('arrears-plan-agreed-on').fill(`${y}-01-05`)
  await page.getByTestId('arrears-plan-date-0').fill(`${y + 1}-03-31`)
  await page.getByTestId('arrears-plan-amount-0').fill('1000')
  await page.getByTestId('arrears-plan-save').click()
  let planId = ''
  await expect
    .poll(async () => {
      const plans = await data<{ plans: { id: string; reference: string; status: string }[] }>(await c.get(`/tax/accounts/${profileId}/arrears-plans`))
      planId = plans.plans.find((p) => p.reference === 'E2E catch-up test' && p.status === 'active')?.id ?? ''
      return planId
    }, { timeout: 30_000, intervals: [1_000] })
    .not.toBe('')
  await page.getByTestId(`arrears-plan-cancel-${planId}`).click()
  await page.getByTestId('arrears-plan-cancel-submit').click()
  await expect(page.getByTestId(`arrears-plan-${planId}`)).toHaveAttribute('data-status', 'cancelled')
})
