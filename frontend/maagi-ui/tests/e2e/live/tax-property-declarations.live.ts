/**
 * Live end-to-end (real dev backend, no mocks): property declarations on the tax files (property tax redesign P1.3).
 *
 * The declarations page shows the fiscal year's campaigns per category. On the test owner "E2E Tax", a supplementary
 * declaration is added from the tax file, prepared (the form filled from the records, the fee calculated), marked
 * ready and cancelled. Nothing is filed, so no fee is charged; no campaign is started (it would touch other owners).
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-property-declarations.live.ts --workers=1
 *
 * Leaves behind: the cancelled declaration (kept as history). Env: see support/session.ts.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'
import { optionValues, pickOption } from './support/selectMenu'

let session: LiveSession
let dossierId = ''
let fiscalYear = 0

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
  const years = await data<{ fiscal_year: number }[]>(await c.get('/tax/fiscal-years'))
  for (const y of (years ?? []).map((f) => f.fiscal_year).sort((a, b) => b - a)) {
    const reg = await data<{ rows: { dossier_id: string }[] }>(await c.get(`/tax/register?fiscal_year=${y}&owner_id=${owner!.id}`))
    if (reg.rows?.length) {
      dossierId = reg.rows[0].dossier_id
      fiscalYear = y
      break
    }
  }
  test.skip(!dossierId, 'the test owner has no tax file')
})

test('campaigns listed; a supplementary declaration prepared, marked ready and cancelled', async ({ page }) => {
  await signIn(page, session)

  await page.goto(`/property-tax/declarations?year=${fiscalYear}`)
  await expect(page.getByTestId('property-declarations-campaigns')).toBeVisible()
  await expect(page.locator('[data-testid^="property-declarations-campaign-"]').first()).toBeVisible()
  await expect(page.getByTestId('property-declarations-summary')).toBeVisible()
  await page.getByTestId('property-declarations-view-done').click()
  await expect(page.getByTestId('property-declarations-view-done')).toHaveAttribute('aria-pressed', 'true')
  await expect(page).toHaveURL(/view=done/)

  await page.goto(`/property-tax/tax-files/${dossierId}`)
  await page.getByTestId('tax-file-declaration-add').click()
  await pickOption(page, 'tax-file-declaration-kind', 'supplementary')
  await expect.poll(() => optionValues(page, 'tax-file-declaration-trigger')).not.toHaveLength(0)
  const [trigger] = await optionValues(page, 'tax-file-declaration-trigger')
  await pickOption(page, 'tax-file-declaration-trigger', trigger)
  await page.getByTestId('tax-file-declaration-save').click()

  await expect(page).toHaveURL(/\/property-tax\/property-declarations\//)
  await expect(page.getByTestId('property-declaration-status')).toHaveAttribute('data-tone', 'neutral')
  await page.getByTestId('property-declaration-prepare').click()
  await expect(page.getByTestId('property-declaration-form')).toBeVisible()
  await expect(page.getByTestId('property-declaration-fee')).toBeVisible()
  await page.getByTestId('property-declaration-mark-ready').click()
  await expect(page.getByTestId('property-declaration-submit')).toBeVisible()

  await page.getByTestId('property-declaration-cancel').click()
  await page.getByTestId('confirm-dialog-input').fill('Live test')
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page.getByTestId('property-declaration-status')).toHaveAttribute('data-tone', 'neutral')
  await expect(page.getByTestId('property-declaration-steps')).toHaveCount(0)
  await expect(page.getByTestId('property-declaration-cancel')).toHaveCount(0)
})
