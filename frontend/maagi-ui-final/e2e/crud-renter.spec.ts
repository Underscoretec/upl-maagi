import { test, expect } from './fixtures.js'
import { getTbodyRowAt } from './helpers/actions.js'

const FIRST_ROW = 0

/** Unique prefix to avoid duplicate email/name. */
function uniquePrefix() {
  return `e2e-${Date.now()}`
}

/** Unique numeric suffix (last 9 digits of timestamp) for phones to avoid "already in use". */
function uniquePhoneSuffix() {
  return String(Date.now()).slice(-9)
}

/** Tomorrow's date in YYYY-MM-DD for move-in (date picker uses data-date). */
function tomorrowISO() {
  const d = new Date()
  d.setDate(d.getDate() + 1)
  return d.toISOString().slice(0, 10)
}

/** Start = tomorrow, End = tomorrow + 31 days (for Create Lease date pickers with data-date). */
function getLeaseStartEndISO(): [string, string] {
  const start = new Date()
  start.setDate(start.getDate() + 1)
  const end = new Date(start)
  end.setDate(end.getDate() + 31)
  return [start.toISOString().slice(0, 10), end.toISOString().slice(0, 10)]
}

test.describe('Renter CRUD', () => {
  test.setTimeout(90_000)

  // TODO(#480 follow-up): the renter onboarding form requires:
  //   1. A draft lease to exist (Step 1 picker — "Select a draft lease")
  //   2. Two date-picker interactions (date of birth + move-in)
  // Both need test-data fixtures and DatePicker selectors that match the
  // current SearchableSelect-style year picker. Skipping until the
  // engagement→draft-lease seed fixture lands. (Reported by Mike,
  // 2026-05-16.)
  test.skip('Create renter', async ({ loggedInPage: page }) => {
    const prefix = uniquePrefix()
    const phoneSuffix = uniquePhoneSuffix()
    await page.getByRole('button', { name: /^Renters$|^Renter Management$/ }).click()
    await expect(page.getByRole('button', { name: 'Add renter' })).toBeVisible()
    await page.getByRole('button', { name: 'Add renter' }).click()

    await expect(page).toHaveURL(/\/renter-management\/onboard/)
    // Step 1: Select a draft lease (required — no renter without a lease)
    await page.getByRole('button', { name: 'Select a draft lease' }).click()
    await page.getByRole('button', { name: / · |draft|Unit|Lease/i }).first().click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    await expect(page.getByRole('heading', { name: /Personal Information/i })).toBeVisible()
    await page.getByRole('textbox', { name: /First Name/i }).fill(`Kofi-${prefix}`)
    await page.getByRole('textbox', { name: /Last Name/i }).fill('Test')
    await page.getByRole('textbox', { name: /Email Address/i }).fill(`${prefix}@renter-e2e.com`)
    await page.getByRole('textbox', { name: /Phone Number/i }).fill(`+233${phoneSuffix}`)
    await page.getByRole('combobox', { name: 'Select date of birth' }).click()
    await page.getByRole('button', { name: /Select year, current year is/ }).click()
    await page.getByRole('button', { name: '2003', exact: true }).click()
    await page.getByRole('combobox', { name: 'Select date of birth' }).click()
    await page.getByLabel('Nationality').selectOption('Ghana')
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    await expect(page.getByRole('heading', { name: /Address|Contact/i })).toBeVisible()
    await page.getByRole('textbox', { name: 'Street Address' }).fill('Street test')
    await page.getByRole('textbox', { name: 'City' }).fill('Test city')
    await page.getByRole('textbox', { name: 'District' }).fill('test district')
    await page.getByRole('textbox', { name: 'Region' }).fill('test region')
    await page.getByRole('textbox', { name: 'Country' }).fill('Test country')
    await page.getByRole('textbox', { name: 'Postal Code' }).fill('323')
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    await expect(page.getByRole('heading', { name: /Employment/i })).toBeVisible()
    await page.getByLabel('Employment Status').selectOption('employed')
    await page.getByRole('textbox', { name: 'Employer Name' }).fill(`Employer-${prefix}`)
    await page.getByRole('textbox', { name: 'Employer Phone' }).fill(`+44${phoneSuffix}`)
    await page.getByRole('spinbutton', { name: 'Monthly Income' }).fill('20000')
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    const emergencySection = page
      .locator('div')
      .filter({ has: page.getByRole('heading', { name: /Emergency Contact/i }) })
    // await expect(emergencySection).toBeVisible()
    await page.getByRole('textbox', { name: 'Contact Name' }).fill(`Contact-${prefix}`)
    await page.getByLabel('Relationship').selectOption('parent')
    await emergencySection.getByRole('textbox', { name: 'Phone Number' }).fill(`+234${phoneSuffix}`)
    await emergencySection
      .getByRole('textbox', { name: 'Email Address' })
      .fill(`emergency-${prefix}@e2e.com`)
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    await expect(page.getByRole('heading', { name: /Preferences/i })).toBeVisible()
    await page.getByRole('spinbutton', { name: 'Maximum Budget' }).fill('20000')
    await page.getByRole('combobox', { name: 'Select move-in date' }).click()
    await page.locator(`button[data-date="${tomorrowISO()}"]`).click()
    await page.getByRole('spinbutton', { name: 'Number of Occupants' }).fill('4')
    await page.getByRole('spinbutton', { name: 'Lease Duration (months)' }).fill('8')
    await page.getByRole('checkbox', { name: 'Do you have pets?' }).check()
    await page.getByRole('textbox', { name: 'Pet Details' }).fill('Fair test')
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    await expect(page.getByRole('heading', { name: /Review/i })).toBeVisible()
    await page.getByRole('button', { name: 'Submit' }).click()
    await expect(page.getByRole('heading', { name: 'Renter created successfully' })).toBeVisible()
  })

  test('Read (view) renter details', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: /^Renters$|^Renter Management$/ }).click()
    await expect(page.getByRole('button', { name: 'Add renter' })).toBeVisible()

    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await page.getByRole('button', { name: 'View Details' }).first().click()

    await expect(page).toHaveURL(/\/renter-management\/[^/]+$/)
  })

  // Depends on a renter existing — skipped until Create renter is unblocked.
  test.skip('Update renter', async ({ loggedInPage: page }) => {
    await page.getByRole('button', { name: /^Renters$|^Renter Management$/ }).click()
    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await page.getByRole('button', { name: 'Edit', exact: true }).first().click()

    await expect(page).toHaveURL(/\/renter-management\/[^/]+\/edit/)
    await page.getByRole('button', { name: /Save changes|Save/i }).click()
    await expect(page).toHaveURL(/\/renter-management\/[^/]+$/)
  })

  // Depends on a renter + draft lease — see Create renter TODO.
  test.skip('Create lease from renter detail', async ({ loggedInPage: page }) => {
    const [startISO, endISO] = getLeaseStartEndISO()

    await page.getByRole('button', { name: /^Renters$|^Renter Management$/ }).click()
    await expect(page.getByRole('button', { name: 'Add renter' })).toBeVisible()
    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await page.getByRole('button', { name: 'View Details' }).first().click()

    await expect(page).toHaveURL(/\/renter-management\/[^/]+$/)
    await page.getByRole('button', { name: 'Create Lease' }).click()

    await expect(page).toHaveURL(/\/lease-management\/create/)
    await page.getByRole('button', { name: /Select a renter|\(.*@/ }).first().click()
    await page.getByRole('button', { name: /\(.*@/ }).first().click()
    await page.getByRole('button', { name: 'Select a property' }).click()
    await page.getByRole('button', { name: / · / }).first().click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    await expect(page.getByRole('heading', { name: /Rent & Dates/i })).toBeVisible()
    await page.getByRole('textbox', { name: 'Enter amount' }).first().fill('200000')
    await page.getByRole('textbox', { name: 'Enter amount' }).nth(1).fill('2000')
    await page.getByRole('combobox', { name: 'Select start date' }).click()
    await page.locator(`button[data-date="${startISO}"]`).click()
    await page.getByRole('combobox', { name: 'Select end date' }).click()
    await page.locator(`button[data-date="${endISO}"]`).click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    const paymentSection = page
      .locator('div')
      .filter({ has: page.getByRole('heading', { name: /Payment Terms/i }) })
    await expect(paymentSection).toBeVisible()
    await page.getByRole('button', { name: 'Next', exact: true }).click()

    await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('button', { name: 'Complete' }).click()

    await expect(page.getByRole('button', { name: 'View Lease' })).toBeVisible({ timeout: 10000 })
    await page.getByRole('button', { name: 'View Lease' }).click()
    await expect(page).toHaveURL(/\/lease-management\/[^/]+$/)
    await expect(page.locator('h1, h2').first()).toBeVisible()
  })

  // Depends on a renter — see Create renter TODO.
  test.skip('Generate invoice for renter', async ({ loggedInPage: page }) => {
    const [startISO] = getLeaseStartEndISO()

    await page.getByRole('button', { name: /^Renters$|^Renter Management$/ }).click()
    await expect(page.getByRole('button', { name: 'Add renter' })).toBeVisible()
    await getTbodyRowAt(page, FIRST_ROW).getByLabel('Actions menu').click()
    await page.getByRole('button', { name: 'View Details' }).first().click()
    await expect(page).toHaveURL(/\/renter-management\/[^/]+$/)

    await page.getByRole('button', { name: 'Create Lease' }).click()
    await expect(page).toHaveURL(/\/lease-management\/create/)
    await page.getByRole('button', { name: /Select a renter|\(.*@/ }).first().click()
    await page.getByRole('button', { name: /\(.*@/ }).first().click()
    await page.getByRole('button', { name: 'Select a property' }).click()
    await page.getByRole('button', { name: / · / }).first().click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('textbox', { name: 'Enter amount' }).first().fill('200000')
    await page.getByRole('textbox', { name: 'Enter amount' }).nth(1).fill('2000')
    await page.getByRole('combobox', { name: 'Select start date' }).click()
    await page.locator(`button[data-date="${startISO}"]`).click()
    const endDate = new Date(startISO)
    endDate.setDate(endDate.getDate() + 31)
    const endISO = endDate.toISOString().slice(0, 10)
    await page.getByRole('combobox', { name: 'Select end date' }).click()
    await page.locator(`button[data-date="${endISO}"]`).click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('button', { name: 'Next', exact: true }).click()
    await page.getByRole('button', { name: 'Complete' }).click()
    await expect(page.getByRole('button', { name: 'View Lease' })).toBeVisible({ timeout: 10000 })
    await page.getByRole('button', { name: 'View Lease' }).click()
    await expect(page).toHaveURL(/\/lease-management\/[^/]+$/)

    await page.getByRole('link', { name: 'View renter' }).click()
    await expect(page).toHaveURL(/\/renter-management\/[^/]+$/)
    await page.getByRole('button', { name: 'Generate invoice' }).click()

    await expect(page.getByRole('heading', { name: /Generate Invoice for/i })).toBeVisible({ timeout: 8000 })
    await page.getByRole('button', { name: 'Continue' }).click({ timeout: 2000 }).catch(() => {})
    await expect(page.getByRole('combobox', { name: 'Select date' }).first()).toBeVisible({ timeout: 5000 })
    await page.getByRole('combobox', { name: 'Select date' }).first().click()
    await page.locator(`button[data-date="${startISO}"]`).first().click()
    await page.locator('form').getByRole('button', { name: 'Generate invoice' }).click()
    await expect(page.getByRole('heading', { name: /Generate Invoice for/i })).not.toBeVisible({ timeout: 15000 })

    await expect(page.getByRole('cell', { name: /F CFA|XOF|200,?000|160,?000/ })).toBeVisible({ timeout: 10000 })
  })
})
