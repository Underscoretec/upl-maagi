/**
 * Drives the app's SelectMenu dropdown in live specs: the trigger carries the data-testid, the options are
 * `${testid}-option-${value}` and are teleported to the body (so they are found from the page).
 */
import { expect, type Page } from '@playwright/test'

/** Opens the menu and picks the option with this value. */
export async function pickOption(page: Page, testid: string, value: string): Promise<void> {
  const trigger = page.getByTestId(testid)
  if ((await trigger.getAttribute('aria-expanded')) !== 'true') await trigger.click()
  await page.getByTestId(`${testid}-option-${value}`).click()
  await expect(page.getByTestId(`${testid}-menu`)).toHaveCount(0)
}

/** The option values of the menu, opened and closed again. */
export async function optionValues(page: Page, testid: string): Promise<string[]> {
  const trigger = page.getByTestId(testid)
  await trigger.click()
  const prefix = `${testid}-option-`
  const values = await page
    .locator(`[role="option"][data-testid^="${prefix}"]`)
    .evaluateAll((els, p) => els.map((e) => (e.getAttribute('data-testid') ?? '').slice(p.length)), prefix)
  await page.keyboard.press('Escape')
  return values
}

/** Types in the search box of an open menu. */
export async function searchOptions(page: Page, testid: string, text: string): Promise<void> {
  const trigger = page.getByTestId(testid)
  if ((await trigger.getAttribute('aria-expanded')) !== 'true') await trigger.click()
  await page.getByTestId(`${testid}-search`).fill(text)
}
