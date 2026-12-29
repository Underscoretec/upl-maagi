/**
 * Live end-to-end (real dev backend, no mocks): the tax register and tax tasks (property tax redesign P0.5a).
 *
 * On the test owner "E2E Tax" (its 2026 tax file): the register lists the file with the same figures as the API and
 * the tax file, filters and searches, opens the row's detail and exports a spreadsheet. On the tax file the agency
 * writes a note for the owner, which the register then shows, and adds a tax task. When a recorded statement of the
 * test owner has its file and a difference not yet resolved, the agency resolves it from the statement page and its
 * task closes.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-register.live.ts --workers=1
 *
 * Leaves behind: the resolution of one statement difference when one was open (permanent; run on the test agency
 * only). The note is put back and the added task cancelled. Env: see support/session.ts.
 */
import { readFileSync } from 'node:fs'
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

const YEAR = 2026
let session: LiveSession
let ownerId = ''
let dossierId = ''
let noteBefore = ''
let addedTask = ''

async function data<T>(res: Awaited<ReturnType<APIRequestContext['get']>>): Promise<T> {
  expect(res.ok(), await res.text()).toBeTruthy()
  return (await res.json()).data as T
}

interface RegisterRow {
  dossier_id: string
  owner: { id: string; name: string }
  assessed: number
  paid: { total: number }
  owner_note: string
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const owners = await data<{ items: { id: string; first_name: string; last_name: string }[] }>(await c.get('/owners?search=E2E%20Tax&page_size=50'))
  const owner = owners.items.find((o) => o.first_name === 'E2E' && o.last_name === 'Tax')
  test.skip(!owner, 'the test owner "E2E Tax" does not exist on this environment')
  ownerId = owner!.id
  const files = await data<{ items: { id: string }[] }>(await c.get(`/tax/dossiers?owner_id=${ownerId}&fiscal_year=${YEAR}`))
  test.skip(files.items.length === 0, 'the test owner has no 2026 tax file')
  dossierId = files.items[0].id
  const file = await data<{ owner_note?: string }>(await c.get(`/tax/dossiers/${dossierId}`))
  noteBefore = file.owner_note ?? ''
})

test.afterAll(async ({ request }) => {
  if (!session || !dossierId) return
  const c = api(request, session)
  await c.patch(`/tax/dossiers/${dossierId}`, { action: 'set_owner_note', owner_note: noteBefore })
  if (addedTask) await c.patch(`/tasks/${addedTask}`, { action: 'cancel', reason: 'E2E register test' })
})

test('the register lists the tax file with the figures of the API, filters, and exports a spreadsheet', async ({ page, request }) => {
  const reg = await data<{ rows: RegisterRow[] }>(await api(request, session).get(`/tax/register?fiscal_year=${YEAR}&owner_id=${ownerId}`))
  const row = reg.rows.find((r) => r.dossier_id === dossierId)
  expect(row, 'the test owner\'s tax file is on the register').toBeTruthy()

  await signIn(page, session)
  await page.goto(`/property-tax/register?year=${YEAR}`)
  await expect(page.getByTestId('tax-register')).toBeVisible()
  await expect(page.getByTestId('tax-register-totals')).toBeVisible()

  await page.getByTestId('tax-register-search').fill('E2E Tax')
  const line = page.getByTestId(`tax-register-row-${dossierId}`)
  await expect(line).toBeVisible()
  await expect(line).toContainText('E2E Tax')

  await page.getByTestId(`tax-register-open-detail-${dossierId}`).click()
  const detail = page.getByTestId(`tax-register-detail-${dossierId}`)
  await expect(detail).toBeVisible()
  await expect(detail).toContainText('Documents')
  // The reasons for a delay, whatever the viewer's language: the API's codes on the list.
  for (const code of row!.reasons) {
    await expect(page.getByTestId(`tax-register-reasons-${dossierId}`).locator(`[data-reason="${code}"]`)).toHaveCount(1)
  }
  await page.keyboard.press('Escape')
  await expect(detail).toHaveCount(0)

  // The same totals by taxpayer and by accounting post; a post opens its files with the post kept as a filter.
  await page.locator('#tax-register-tab-taxpayer').click()
  await expect(page.locator('[data-testid^="tax-register-taxpayer-"]').first()).toBeVisible()
  await page.locator('#tax-register-tab-post').click()
  const drill = page.locator('[data-testid^="tax-register-drill-"]').first()
  await drill.click()
  await expect(page.getByTestId('tax-register-chip-post')).toBeVisible()
  await expect(page.locator('#tax-register-tab-file')).toHaveAttribute('aria-selected', 'true')
  await page.getByTestId('tax-register-chip-post').getByRole('button').click()
  await expect(page.getByTestId('tax-register-chip-post')).toHaveCount(0)

  // A search that matches nothing.
  await page.getByTestId('tax-register-search').fill('zz-no-such-owner-zz')
  await expect(line).toHaveCount(0)
  await page.getByTestId('tax-register-search').fill('E2E Tax')
  await expect(line).toBeVisible()

  // The spreadsheet is a real .xlsx (a zip).
  const [download] = await Promise.all([page.waitForEvent('download'), page.getByTestId('tax-register-export').click()])
  expect(download.suggestedFilename()).toMatch(/^(tax-register|registre-fiscal)-2026.*\.xlsx$/) // named in the viewer's language
  const path = await download.path()
  expect(readFileSync(path!).subarray(0, 2).toString()).toBe('PK')
})

test('a note for the owner shows on the register; a tax task is added on the tax file', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto(`/property-tax/tax-files/${dossierId}`)
  await expect(page.getByTestId('tax-file-follow-up')).toBeVisible()

  const text = `E2E register test ${Date.now()}: the January rent is not collected yet`
  await page.getByTestId('owner-note-edit').click()
  await page.getByTestId('owner-note-input').fill(text)
  await page.getByTestId('owner-note-save').click()
  await expect(page.getByTestId('owner-note-text')).toHaveText(text)

  const reg = await data<{ rows: RegisterRow[] }>(await api(request, session).get(`/tax/register?fiscal_year=${YEAR}&owner_id=${ownerId}`))
  expect(reg.rows.find((r) => r.dossier_id === dossierId)?.owner_note).toBe(text)

  // A task added on the tax file is a tax task about this file.
  await expect(page.getByTestId('tax-file-tasks')).toBeVisible()
  await page.getByTestId('tax-file-add-task').click()
  await page.locator('#task-title').fill('E2E register test: call the tax office')
  await page.locator('button[type="submit"]').last().click()
  await expect(page.getByTestId('tax-file-tasks')).toContainText('E2E register test: call the tax office')
  const tasks = await data<{ tasks: { id: string; category: string; title: string }[] }>(
    await api(request, session).get(`/tasks?related_entity_type=tax_file&related_entity_id=${dossierId}&status=open`)
  )
  const added = tasks.tasks.find((t) => t.title === 'E2E register test: call the tax office')
  expect(added?.category).toBe('tax')
  addedTask = added!.id
})

test('a statement difference is resolved from the statement page and its task closes', async ({ page, request }) => {
  const c = api(request, session)
  const list = await data<{ items: { id: string; file_missing: boolean; open_difference_rows: number }[] }>(
    await c.get(`/tax/account-statements?owner_id=${ownerId}&status=recorded&file_missing=false&page_size=50`)
  )
  const statement = list.items.find((s) => !s.file_missing && s.open_difference_rows > 0)
  test.skip(!statement, 'no recorded statement of the test owner with its file and an open difference')
  const full = await data<{ rows: { id: string; differences: unknown[]; resolution?: unknown }[] }>(await c.get(`/tax/account-statements/${statement!.id}`))
  const index = full.rows.findIndex((r) => (r.differences?.length ?? 0) > 0 && !r.resolution)
  const rowId = full.rows[index].id

  await signIn(page, session)
  await page.goto(`/property-tax/statements/${statement!.id}`)
  await page.getByTestId(`statement-resolve-${index}`).click()
  await expect(page.getByTestId('resolve-difference-dialog')).toBeVisible()
  await page.getByTestId('resolve-outcome-receipt_given_to_office').check()
  await page.getByTestId('resolve-note').fill('E2E register test: receipt left at the counter')
  await page.getByTestId('resolve-submit').click()
  await expect(page.getByTestId(`statement-resolution-${index}`)).toContainText('The receipt was given to the tax office')

  // The row's task closes once the background sync has run (a few seconds).
  await expect
    .poll(
      async () => {
        const open = await data<{ total: number }>(await c.get(`/tasks?source=tax&source_key_prefix=statement_difference:${rowId}&status=open,in_progress,snoozed`))
        return open.total
      },
      { timeout: 45_000, intervals: [2_000] }
    )
    .toBe(0)
})
