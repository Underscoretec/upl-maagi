/**
 * Live end-to-end (real dev backend, no mocks): the owner's tax report and the document pack (property tax redesign
 * P0.5c).
 *
 * On the test owner "E2E Tax": the documents page shows the report of the year read from the records; printing it
 * adds it to the reports list with its PDF; sending it emails the owner (the dev mail catcher) and records where it
 * went; the document pack downloads as a ZIP.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-owner-report.live.ts --workers=1
 *
 * Leaves behind: the printed reports (kept as history) and their documents. Env: see support/session.ts.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession
let profileId = ''
let ownerId = ''
let year = new Date().getFullYear()

async function data<T>(res: Awaited<ReturnType<APIRequestContext['get']>>): Promise<T> {
  expect(res.ok(), await res.text()).toBeTruthy()
  return (await res.json()).data as T
}

interface ReportView {
  report: { files: unknown[]; totals: { assessed: number } }
  history: { id: string; sent_at?: string; document_id?: string }[]
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const owners = await data<{ items: { id: string; first_name: string; last_name: string }[] }>(await c.get('/owners?search=E2E%20Tax&page_size=50'))
  const owner = owners.items.find((o) => o.first_name === 'E2E' && o.last_name === 'Tax')
  test.skip(!owner, 'the test owner "E2E Tax" does not exist on this environment')
  ownerId = owner!.id
  const reg = await data<{ fiscal_year: number; rows: { taxpayer_profile_id?: string }[] }>(await c.get(`/tax/register?owner_id=${ownerId}`))
  year = reg.fiscal_year || year
  profileId = (reg.rows ?? []).find((r) => r.taxpayer_profile_id)?.taxpayer_profile_id ?? ''
  test.skip(!profileId, 'the test owner has no taxpayer profile with a tax file')
})

test('the report is shown, printed and sent; the document pack downloads', async ({ page, request }) => {
  const c = api(request, session)
  const before = await data<ReportView>(await c.get(`/tax/owner-reports?owner_id=${ownerId}&fiscal_year=${year}`))
  test.skip(before.report.files.length === 0, 'the test owner has no tax file this year')

  await signIn(page, session)
  await page.goto(`/property-tax/accounts/${profileId}/documents`)
  await expect(page.getByTestId('owner-report-panel')).toBeVisible()
  await page.getByTestId('owner-report-year').selectOption(String(year))
  await expect(page.getByTestId('owner-report-totals')).toBeVisible()

  // Send: printed, emailed, recorded with where it went.
  await page.getByTestId('owner-report-send').click()
  await page.getByTestId('owner-report-send-submit').click()
  await expect
    .poll(
      async () => {
        const h = (await data<ReportView>(await c.get(`/tax/owner-reports?owner_id=${ownerId}&fiscal_year=${year}`))).history
        return h.length > before.history.length && !!h[0].document_id
      },
      { timeout: 90_000, intervals: [2_000] }
    )
    .toBe(true)
  const after = await data<ReportView>(await c.get(`/tax/owner-reports?owner_id=${ownerId}&fiscal_year=${year}`))
  const sent = after.history[0]
  expect(sent.document_id).toBeTruthy()
  await expect(page.getByTestId(`owner-report-history-${sent.id}`)).toBeVisible()

  // The printed report's PDF opens.
  await expect
    .poll(async () => (await c.get(`/tax/owner-reports/${sent.id}/file?owner_id=${ownerId}`)).status(), { timeout: 60_000, intervals: [2_000] })
    .toBe(200)

  // The document pack downloads as a ZIP.
  const pack = await c.get(`/tax/accounts/${profileId}/document-pack?lang=en`)
  expect(pack.status(), await pack.text()).toBe(200)
  expect(pack.headers()['content-type']).toContain('application/zip')
  expect((await pack.body()).subarray(0, 2).toString()).toBe('PK')
})
