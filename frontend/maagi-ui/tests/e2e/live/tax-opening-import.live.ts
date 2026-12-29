/**
 * Live end-to-end (real dev backend, no mocks): the tax opening position import is started from the tax screens
 * (property tax redesign P0.4e). From the register and from the tax files list, "Import the opening position" opens
 * the import on its template step, which lists the template's columns with what goes in each, and the template
 * downloads under its own name with the template's columns. Nothing is imported. (The old declarations page and
 * dashboard no longer start this import.)
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-opening-import.live.ts --workers=1
 *
 * Env: see support/session.ts.
 */
import { readFileSync } from 'node:fs'
import { expect, test } from '@playwright/test'
import { canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
})

test('the register opens the import with the template columns and the named template', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/property-tax/register')
  await page.getByTestId('tax-register-more').click()
  await page.getByTestId('tax-register-import-opening').click()
  await expect(page.getByTestId('tax-opening-columns')).toBeVisible()
  await expect(page.getByTestId('tax-opening-column-taxpayer_account')).toBeVisible()
  await expect(page.getByTestId('tax-opening-column-internal_notes')).toBeVisible()

  const [download] = await Promise.all([page.waitForEvent('download'), page.getByTestId('import-download-template').click()])
  expect(download.suggestedFilename()).toMatch(/^(situation_fiscale_ouverture_modele|tax_opening_position_template)\.csv$/)
  const path = await download.path()
  const header = readFileSync(path!, 'utf-8').split('\n')[0]
  expect(header.startsWith('owner_code,legacy_owner_id,property_code,legacy_property_id,fiscal_year,taxpayer_account')).toBe(true)
  expect(header.trim().endsWith('internal_notes')).toBe(true)
})

test('the tax files list opens the same import', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/property-tax/tax-files')
  await page.getByTestId('tax-files-import-opening').click()
  await expect(page.getByTestId('tax-opening-columns')).toBeVisible()
})
