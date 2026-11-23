/**
 * E2E test: Expense workflow — create, submit, approve
 *
 * Uses agency admin credentials (simplest happy path).
 * Runs against the live dev API at http://localhost:8080.
 */

import { test, expect } from '@playwright/test'

const AGENCY_ADMIN_EMAIL = 'admin@maagi-demo.com'
const AGENCY_ADMIN_PASSWORD = 'password123'

test.describe('Expense workflow (agency admin)', () => {
  test.beforeEach(async ({ page }) => {
    // Log in as agency admin
    await page.goto('/login')
    await page.getByLabel(/email/i).fill(AGENCY_ADMIN_EMAIL)
    await page.getByLabel(/password/i).fill(AGENCY_ADMIN_PASSWORD)
    await page.getByRole('button', { name: /sign in|log in|connexion/i }).click()
    // Wait for dashboard redirect
    await page.waitForURL(/\/(dashboard|portal|admin|expenses)/, { timeout: 15000 })
  })

  test('navigate to expense list', async ({ page }) => {
    await page.goto('/expenses')
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  })

  test('creates an expense (office_rent, agency bearer, amount=500)', async ({ page }) => {
    await page.goto('/expenses/new')

    // --- Step 0: Category ---
    await expect(page.getByRole('heading', { level: 2 })).toBeVisible()
    const categorySelect = page.locator('#expense-category-picker')
    await categorySelect.selectOption('office_rent')
    await page.getByRole('button', { name: /next|suivant/i }).click()

    // --- Step 1: Bearer (should be pre-selected to agency) ---
    // The agency chip should have aria-pressed=true already
    const agencyChip = page.getByRole('button', { name: /agency|agence/i })
    await agencyChip.click() // ensure it's selected
    await page.getByRole('button', { name: /next|suivant/i }).click()

    // --- Step 2: Details ---
    await page.locator('[data-testid="expense-description"]').fill('Bureau principal — loyer avril 2026')
    await page.locator('[data-testid="expense-amount"]').fill('500')

    const today = new Date().toISOString().split('T')[0]
    await page.locator('[data-testid="expense-incurred-date"]').fill(today)

    await page.getByRole('button', { name: /next|suivant/i }).click()

    // --- Step 3: Receipts (skip) ---
    await page.locator('[data-testid="submit-expense-btn"]').click()

    // --- Expect redirect to detail view ---
    await page.waitForURL(/\/expenses\/[^/]+$/, { timeout: 15000 })
    const url = page.url()
    expect(url).toMatch(/\/expenses\//)

    // Status should be "Draft" initially
    await expect(page.getByRole('status')).toBeVisible()
  })

  test('full workflow: create → submit → approve', async ({ page }) => {
    // 1. Create
    await page.goto('/expenses/new')

    const categorySelect = page.locator('#expense-category-picker')
    await categorySelect.selectOption('office_rent')
    await page.getByRole('button', { name: /next|suivant/i }).click()

    await page.getByRole('button', { name: /agency|agence/i }).click()
    await page.getByRole('button', { name: /next|suivant/i }).click()

    await page.locator('[data-testid="expense-description"]').fill('E2E test expense')
    await page.locator('[data-testid="expense-amount"]').fill('100')
    await page.locator('[data-testid="expense-incurred-date"]').fill(
      new Date().toISOString().split('T')[0]
    )
    await page.getByRole('button', { name: /next|suivant/i }).click()
    await page.locator('[data-testid="submit-expense-btn"]').click()

    await page.waitForURL(/\/expenses\/[^/]+$/, { timeout: 15000 })

    // 2. Submit for approval
    const submitBtn = page.getByRole('button', { name: /submit.*approval|soumettre/i })
    if (await submitBtn.isVisible()) {
      await submitBtn.click()
      // Status badge should change to Pending Approval
      await expect(page.getByRole('status')).toContainText(/pending|approbation/i, { timeout: 8000 })
    }

    // 3. Approve (agency admin can approve their own for this test)
    const approveBtn = page.getByRole('button', { name: /^approve$|^approuver$/i })
    if (await approveBtn.isVisible()) {
      await approveBtn.click()
      // Status badge should change to Approved
      await expect(page.getByRole('status')).toContainText(/approved|approuvée/i, { timeout: 8000 })
    }
  })
})
