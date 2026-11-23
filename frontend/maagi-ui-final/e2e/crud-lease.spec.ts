import { test, expect } from './fixtures.js'
import { getTbodyRowAt, getOpenActionsMenu } from './helpers/actions.js'

const FIRST_ROW = 0

/** Start = tomorrow, End = tomorrow + 31 days (for Create Lease date pickers with data-date). */
function getLeaseStartEndISO(): [string, string] {
  const start = new Date()
  start.setDate(start.getDate() + 1)
  const end = new Date(start)
  end.setDate(end.getDate() + 31)
  return [start.toISOString().slice(0, 10), end.toISOString().slice(0, 10)]
}

/** Open end-date picker and go to the month that contains endISO, then click that date. */
async function selectEndDate(page: import('@playwright/test').Page, endISO: string) {
  await page.getByRole('combobox', { name: 'Select end date' }).click()
  const endButton = page.locator(`button[data-date="${endISO}"]`)
  const nextMonthInEndPicker = page.getByRole('button', { name: 'Next month' }).last()
  for (let i = 0; i < 12; i++) {
    if (await endButton.isVisible().catch(() => false)) break
    await nextMonthInEndPicker.click()
  }
  await endButton.click()
}

test.describe('Lease CRUD', () => {
  test.setTimeout(60_000)

  test('Create lease', async ({ loggedInPage: page }) => {
    const [startISO, endISO] = getLeaseStartEndISO()

    await page.getByRole('button', { name: 'Leases' }).click()
    await page.getByRole('button', { name: 'Create Lease' }).click()

    await page.getByRole('button', { name: 'Select a renter' }).click()
    await page.getByRole('button', { name: /\(.*@/ }).first().click()
    await page.getByRole('button', { name: 'Select a property' }).click()
    await page.getByRole('button', { name: / · / }).first().click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    await expect(page.getByRole('heading', { name: /Rent & Dates/i })).toBeVisible()
    await page.getByRole('textbox', { name: 'Enter amount' }).first().fill('600000')
    await page.getByRole('textbox', { name: 'Enter amount' }).nth(1).fill('2000')
    await page.getByRole('combobox', { name: 'Select start date' }).click()
    await page.locator(`button[data-date="${startISO}"]`).click()
    await selectEndDate(page, endISO)
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    const paymentSection = page
      .locator('div')
      .filter({ has: page.getByRole('heading', { name: /Payment Terms/i }) })
    // await expect(paymentSection).toBeVisible()
    await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()
    // await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('button', { name: 'Create Lease' }).click()

    await expect(page).toHaveURL(/\/lease-management\/[^/]+$/)
    await expect(page.locator('h1, h2').first()).toBeVisible()
  })

  test('Create draft lease without renter', async ({ loggedInPage: page }) => {
    const [startISO, endISO] = getLeaseStartEndISO()

    await page.getByRole('button', { name: 'Leases' }).click()
    await page.getByRole('button', { name: 'Create Lease' }).click()

    // Same step 1 as Create lease but skip renter; select property + unit then Next
    await page.getByRole('button', { name: 'Select a property' }).click()
    await page.getByRole('button', { name: / · / }).first().click()
    // await page.getByRole('combobox', { name: /Select a unit/i }).selectOption({ index: 1 })
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    // Step 2: Rent & Dates — same flow as Create lease
    await expect(page.getByRole('heading', { name: /Rent & Dates/i })).toBeVisible()
    await page.getByRole('textbox', { name: 'Enter amount' }).first().fill('500000')
    await page.getByRole('textbox', { name: 'Enter amount' }).nth(1).fill('1000')
    await page.getByRole('combobox', { name: 'Select start date' }).click()
    await page.locator(`button[data-date="${startISO}"]`).click()
    await selectEndDate(page, endISO)
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    // Steps 3–5: same as Create lease — two Nexts then Create Lease
    await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('button', { name: 'Create Lease' }).click()

    await expect(page).toHaveURL(/\/lease-management\/[^/]+$/)
    await expect(page.locator('h1, h2').first()).toBeVisible()
  })

  test('Update lease', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: 'Leases' }).click()
    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await getOpenActionsMenu(page).getByRole('button', { name: 'Edit', exact: true }).click()

    await expect(page).toHaveURL(/\/lease-management\/[^/]+\/edit/)
    await page.getByRole('button', { name: /Save/i }).click()
    await expect(page).toHaveURL(/\/lease-management\/[^/]+$/)
  })
})
