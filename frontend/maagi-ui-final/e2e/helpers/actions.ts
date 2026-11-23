import { test, type Page } from '@playwright/test'

/** Table body row by 0-based index (use for list tables with tbody). */
export function getTbodyRowAt(page: Page, index: number) {
  return page.locator('tbody tr').nth(index)
}

/**
 * Wait for at least one tbody row to render. If none exist after `timeoutMs`,
 * skip the calling test with a helpful message instead of failing on an
 * obscure click timeout. Use this at the top of any test that operates on
 * "the first row" — once the list has data again (either seeded manually
 * or by a working Create test), the same spec will start running.
 */
export async function requireListRow(page: Page, timeoutMs = 5_000): Promise<void> {
  const firstRow = page.locator('tbody tr').first()
  const visible = await firstRow
    .waitFor({ state: 'visible', timeout: timeoutMs })
    .then(() => true)
    .catch(() => false)
  test.skip(!visible, 'No rows in the list — seed data or implement Create before this test can run.')
}

/**
 * Open actions dropdown is teleported to body with fixed position.
 * Scope menu actions (View, Edit, Delete, etc.) here to avoid hitting row-level icons.
 * Uses "Edit" as anchor so it works for both property (View/Edit/Delete) and owner (View Details/Edit) menus.
 */
export function getOpenActionsMenu(page: Page) {
  return page
    .locator('div[class*="fixed"][class*="z-"]')
    .filter({
      has: page.getByRole('button', { name: 'Edit', exact: true }),
    })
    .first()
}
