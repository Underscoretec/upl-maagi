/**
 * Tax overview and owner tax status read from the tax files (property tax redesign P0.4e follow-up).
 * Opens the overview, follows the register to an owner's summary, and checks both show the tax files.
 */
import { expect, test } from '@playwright/test'
import { canSignIn, openSession, signIn } from './support/session'

test('the overview and the owner summary read the tax files', async ({ page, request }) => {
  test.skip(!canSignIn, 'live credentials are not set')
  const session = await openSession(request)
  await signIn(page, session)

  await page.goto('/property-tax')
  await expect(page.getByTestId('tax-overview-totals').or(page.getByTestId('tax-overview-not-open'))).toBeVisible()
  const notOpen = page.getByTestId('tax-overview-not-open')
  test.skip(await notOpen.isVisible().catch(() => false), 'no fiscal year opened on this tenant')
  await expect(page.getByTestId('tax-overview-totals')).toBeVisible()
  await expect(page.getByTestId('tax-overview-attention')).toBeVisible()
  await expect(page.getByTestId('tax-overview-portfolio')).toContainText(/\d/)
  // The overdue total opens the register on the overdue files.
  await page.getByTestId('tax-overview-total-overdue').click()
  await expect(page).toHaveURL(/\/property-tax\/register\?.*flag=overdue/)

  await page.goto('/property-tax/register')
  const owner = page.locator('[data-testid^="tax-register-owner-"]').first()
  await owner.waitFor({ timeout: 15_000 }).catch(() => undefined)
  test.skip((await owner.count()) === 0, 'no tax file on this tenant')
  await owner.click()
  await expect(page).toHaveURL(/\/property-tax\/owners\/[^/]+\/summary/)
  await expect(page.getByTestId('owner-tax-summary-years')).toBeVisible()
  await expect(page.locator('[data-testid^="owner-tax-summary-file-"]').first()).toBeVisible()
})
