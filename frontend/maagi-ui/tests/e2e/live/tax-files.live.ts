/**
 * Live end-to-end (real dev backend, no mocks): the Tax files screens. The list pages, searches and
 * filters through the server; on a tax file without a notice the agency records a DGI notice as printed
 * (lines with nature code, base, rate and amount; an unknown code is kept and flagged), sees its
 * instalments from the country calendar, then cancels it; then records a notice by its total alone,
 * enters its lines (they must add up to the total) and cancels it. The fiscal year
 * (LIVE_TAX_YEAR, default next year) is opened if it is not open yet; opening is kept (it is the
 * year's working set). The notice the spec records is cancelled before it ends.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-files.live.ts
 *   LIVE_SESSION_FILE=login.json npx playwright test --project=live tests/e2e/live/tax-files.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_ADMIN_EMAIL, LIVE_PASSWORD or LIVE_SESSION_FILE (see support/session.ts),
 * LIVE_TAX_YEAR. The agency needs active tax engagements and more than 25 of them for the paging check.
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'
import { pickOption } from './support/selectMenu'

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

test('the list shows coverage, pages, groups, searches and filters by notice', async ({ page }) => {
  test.skip(total < 1, 'no tax file in the year')
  await signIn(page, session)
  await page.goto(`/property-tax/tax-files?year=${YEAR}`)
  await expect(page.getByTestId('tax-files-coverage')).toBeVisible()
  const rows = page.locator('[data-testid^="tax-file-row-"]')
  await expect(page.getByTestId('tax-files-total')).toContainText(String(total))

  // Grouped by taxpayer by default; without grouping the files page by 25.
  await expect(page.locator('[data-testid^="tax-files-row-group-"]').first()).toBeVisible()
  await pickOption(page, 'tax-files-group', 'none')
  await expect(page.locator('[data-testid^="tax-files-row-group-"]')).toHaveCount(0)
  await expect(rows).toHaveCount(Math.min(total, 25))
  if (total > 25) {
    await page.getByTestId('tax-files-next').click()
    await expect(rows).toHaveCount(Math.min(total - 25, 25))
  }

  await page.locator('#tax-files-tab-missing').click()
  await expect(page).toHaveURL(/tab=missing/)
  await expect(rows.first()).toBeVisible()

  await page.locator('#tax-files-tab-all').click()
  test.skip(!target, 'no tax file without a notice')
  const word = target!.name.split(/\s+/).pop()!.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()
  await page.getByTestId('tax-files-search').fill(word)
  await expect(page.getByTestId(`tax-file-row-${target!.id}`)).toBeVisible()
  await expect(page.getByTestId('tax-files-total')).not.toContainText(String(total))
})

test('a DGI notice is recorded as printed through the form, then cancelled', async ({ page, request }) => {
  test.skip(!target, 'no tax file without a notice')
  await signIn(page, session)
  await page.goto(`/property-tax/tax-files/${target!.id}`)
  await expect(page.getByTestId('tax-file-no-notice')).toBeVisible()

  await page.getByTestId('tax-file-record-notice').click()
  await page.getByTestId('notice-number').fill(`LIVE-${Date.now()}`)
  await page.getByTestId('notice-issue-date').fill(`${YEAR}-02-10`)
  await page.getByTestId('notice-article-number').fill(`${YEAR} 000 000 001`)
  // A code the country pack knows fills its nature; the amount is base × rate until it is typed.
  const file = (await (await api(request, session).get(`/tax/dossiers/${target!.id}`)).json()).data
  const known = (file.nature_codes ?? [])[0] as { code: string; label: string; component?: string } | undefined
  const code = known?.code ?? '000'
  await page.getByTestId('notice-line-code-0').fill(code)
  if (known) await expect(page.getByTestId('notice-line-nature-0')).toHaveValue(known.label)
  else await page.getByTestId('notice-line-nature-0').fill('Ligne de test')
  await page.getByTestId('notice-line-base-0').fill('30000000')
  await page.getByTestId('notice-line-rate-0').fill('1')
  await expect(page.getByTestId('notice-line-amount-0')).toHaveValue('300000')
  // A code the pack does not know is kept with the printed nature and flagged.
  await page.getByTestId('notice-line-add').click()
  await page.getByTestId('notice-line-code-1').fill('999')
  await page.getByTestId('notice-line-nature-1').fill('Ligne de test non rattachée')
  await page.getByTestId('notice-line-amount-1').fill('20001')
  await expect(page.getByTestId('notice-line-link-1')).not.toBeEmpty()
  await expect(page.getByTestId('notice-total')).toContainText('320')
  await page.getByTestId('notice-save').click()

  // Earlier cancelled instalments stay listed as history; the new notice adds its live ones.
  const live = page.locator('[data-testid="tax-file-instalment"]:not([data-status="cancelled"])')
  await expect(live).toHaveCount(target!.type === 'individual' ? 4 : 2)
  await expect(page.getByTestId('tax-file-notice')).toBeVisible()
  await expect(page.getByTestId(`notice-line-${code}`)).toBeVisible()
  await expect(page.getByTestId('notice-line-999')).toBeVisible()
  await expect(page.getByTestId('notice-unmapped-badge')).toBeVisible()
  await expect(page.getByTestId('notice-article')).toContainText(`${YEAR}000000001`)
  await expect(page.getByTestId('tax-file-assessed')).toContainText('320')

  const detail = (await (await api(request, session).get(`/tax/dossiers/${target!.id}`)).json()).data
  const notice = detail.notices.find((n: { status: string }) => n.status === 'recorded')
  recordedNotice = notice.id
  expect(notice.article_number).toBe(`${YEAR}000000001`)
  expect(notice.lines.find((l: { nature_code: string }) => l.nature_code === '999').unmapped).toBe(true)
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

test('a notice recorded by its total is flagged until its lines are entered', async ({ page, request }) => {
  test.skip(!target, 'no tax file without a notice')
  await signIn(page, session)
  await page.goto(`/property-tax/tax-files/${target!.id}`)
  await expect(page.getByTestId('tax-file-no-notice')).toBeVisible()

  await page.getByTestId('tax-file-record-notice').click()
  await page.getByTestId('notice-number').fill(`LIVE-T-${Date.now()}`)
  await page.getByTestId('notice-issue-date').fill(`${YEAR}-02-10`)
  await page.getByTestId('notice-total-only').check()
  await page.getByTestId('notice-total-amount').fill('320001')
  await page.getByTestId('notice-save').click()

  const live = page.locator('[data-testid="tax-file-instalment"]:not([data-status="cancelled"])')
  await expect(live).toHaveCount(target!.type === 'individual' ? 4 : 2)
  await expect(page.getByTestId('notice-lines-to-complete')).toBeVisible()
  const detail = (await (await api(request, session).get(`/tax/dossiers/${target!.id}`)).json()).data
  recordedNotice = detail.notices.find((n: { status: string }) => n.status === 'recorded').id
  expect(detail.totals.lines_to_complete_count).toBe(1)

  // The lines must add up to the recorded total before they can be saved.
  await page.getByTestId('tax-file-complete-lines').click()
  await page.getByTestId('notice-line-code-0').fill('999')
  await page.getByTestId('notice-line-nature-0').fill('Ligne de test')
  await page.getByTestId('notice-line-amount-0').fill('320000')
  await expect(page.getByTestId('complete-save')).toBeDisabled()
  await page.getByTestId('notice-line-amount-0').fill('320001')
  await page.getByTestId('complete-save').click()
  await expect(page.getByTestId('notice-lines-to-complete')).toHaveCount(0)
  await expect(page.getByTestId('notice-line-999')).toBeVisible()
  await expect(live).toHaveCount(target!.type === 'individual' ? 4 : 2)

  await page.getByTestId('tax-file-cancel-notice').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page.getByTestId('tax-file-no-notice')).toBeVisible()
  recordedNotice = ''
})
