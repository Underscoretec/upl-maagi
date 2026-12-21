/**
 * Live end-to-end (real dev backend, no mocks): the Tax files screens. The list pages, searches and
 * filters through the server; on a tax file without a notice the agency records a DGI notice through
 * the form, sees its instalments from the country calendar, then cancels it. The fiscal year
 * (LIVE_TAX_YEAR, default next year) is opened if it is not open yet; opening is kept (it is the
 * year's working set). The notice the spec records is cancelled before it ends.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-files.live.ts
 *   LIVE_SESSION_FILE=login.json npx playwright test --project=live tests/e2e/live/tax-files.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_ADMIN_EMAIL, LIVE_PASSWORD or LIVE_SESSION_FILE (see support/session.ts),
 * LIVE_TAX_YEAR. The agency needs active tax engagements and more than 20 of them for the paging check.
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

const YEAR = Number(process.env.LIVE_TAX_YEAR) || new Date().getFullYear() + 1
let session: LiveSession
let total = 0
let target: { id: string; name: string; type: string } | undefined
let recordedNotice = ''

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const open = await c.post('/tax/fiscal-years', { fiscal_year: YEAR })
  expect(open.ok(), await open.text()).toBeTruthy()
  const list = (await (await c.get(`/tax/dossiers?fiscal_year=${YEAR}&notice_state=missing&page_size=100`)).json()).data
  const all = (await (await c.get(`/tax/dossiers?fiscal_year=${YEAR}&page_size=1`)).json()).data
  total = all.total
  const pick = list.items.find((f: { taxpayer_type?: string }) => f.taxpayer_type === 'individual' || f.taxpayer_type === 'legal_entity')
  if (pick) target = { id: pick.id, name: pick.taxpayer.name, type: pick.taxpayer_type }
})

test.afterAll(async ({ request }) => {
  if (!session || !recordedNotice) return
  await api(request, session).patch(`/tax/notices/${recordedNotice}`, { action: 'cancel' })
})

test('the list pages, searches and filters through the server', async ({ page }) => {
  test.skip(total < 1, 'no tax file in the year')
  await signIn(page, session)
  await page.goto(`/property-tax/tax-files?year=${YEAR}`)
  const rows = page.locator('[data-testid^="tax-file-row-"]')
  await expect(page.getByTestId('tax-files-total')).toContainText(String(total))
  await expect(rows).toHaveCount(Math.min(total, 20))

  if (total > 20) {
    await page.getByTestId('list-pagination').getByRole('button', { name: '2', exact: true }).click()
    await expect(rows).toHaveCount(Math.min(total - 20, 20))
  }

  await page.getByTestId('tax-files-notice-filter').selectOption('missing')
  await expect(rows.first()).toBeVisible()
  await expect(page.locator('[data-testid^="tax-file-row-"]', { hasText: /\d/ }).first()).toBeVisible()

  await page.getByTestId('tax-files-notice-filter').selectOption('')
  test.skip(!target, 'no tax file without a notice')
  const word = target!.name.split(/\s+/).pop()!.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()
  await page.getByTestId('tax-files-search').fill(word)
  await expect(page.getByTestId(`tax-file-row-${target!.id}`)).toBeVisible()
  await expect(page.getByTestId('tax-files-total')).not.toContainText(String(total))
})

test('a DGI notice is recorded through the form, then cancelled', async ({ page, request }) => {
  test.skip(!target, 'no tax file without a notice')
  await signIn(page, session)
  await page.goto(`/property-tax/tax-files/${target!.id}`)
  await expect(page.getByTestId('tax-file-no-notice')).toBeVisible()

  await page.getByTestId('tax-file-record-notice').click()
  // Each tax is named as the country pack names it, in the page's language.
  const file = (await (await api(request, session).get(`/tax/dossiers/${target!.id}`)).json()).data
  const irf = file.components.find((c: { code: string }) => c.code === 'irf')
  const lang = (await page.evaluate(() => document.documentElement.lang || 'en')).slice(0, 2).toLowerCase()
  if (irf?.labels) await expect(page.locator('label[for="notice-irf"]')).toHaveText(irf.labels[lang] || irf.labels.en)
  await page.getByTestId('notice-number').fill(`LIVE-${Date.now()}`)
  await page.getByTestId('notice-issue-date').fill(`${YEAR}-02-10`)
  await page.getByTestId('notice-irf').fill('300000')
  await page.getByTestId('notice-tvha').fill('20001')
  await expect(page.getByTestId('notice-total')).toContainText('320')
  await page.getByTestId('notice-save').click()

  // Earlier cancelled instalments stay listed as history; the new notice adds its live ones.
  const live = page.locator('[data-testid="tax-file-instalment"]:not([data-status="cancelled"])')
  await expect(live).toHaveCount(target!.type === 'individual' ? 4 : 2)
  await expect(page.getByTestId('tax-file-notice')).toBeVisible()
  // The form's fields are the year's taxes from the country pack; the notice shows one line per tax entered.
  await expect(page.getByTestId('notice-line-irf')).toBeVisible()
  await expect(page.getByTestId('notice-line-tvha')).toBeVisible()
  await expect(page.getByTestId('tax-file-assessed')).toContainText('320')

  const detail = (await (await api(request, session).get(`/tax/dossiers/${target!.id}`)).json()).data
  recordedNotice = detail.notices.find((n: { status: string }) => n.status === 'recorded').id
  const sum = detail.obligations
    .filter((i: { notice_id?: string }) => i.notice_id === recordedNotice)
    .reduce((s: number, i: { amount: { amount: number } }) => s + i.amount.amount, 0)
  expect(sum).toBe(320001)

  await page.getByTestId('tax-file-cancel-notice').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page.getByTestId('tax-file-no-notice')).toBeVisible()
  await expect(page.getByTestId('tax-file-record-notice')).toBeVisible()
  recordedNotice = ''
  const after = (await (await api(request, session).get(`/tax/dossiers/${target!.id}`)).json()).data
  expect(after.obligations.every((i: { status: string }) => i.status === 'cancelled')).toBe(true)
  await expect(live).toHaveCount(0)
  expect(after.totals.assessed.amount).toBe(0)
})
