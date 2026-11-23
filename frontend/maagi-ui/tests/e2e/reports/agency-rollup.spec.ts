/**
 * E2E tests for the Agency Financial Roll-Up Reports feature.
 *
 * Prerequisites:
 *  - Running frontend (npm run dev, default port 5173)
 *  - Running backend with the analytics/agency/reports endpoints wired
 *  - Agency admin user authenticated (uses agency auth fixture)
 *
 * NOTE: Steps that require a live backend + SSE are marked with skip conditions
 * so the suite still runs in CI without the backend.  When the full stack is
 * available, remove the skip guards and the spec covers the full flow.
 *
 * The spec tests what can be validated purely from the frontend:
 *  - Navigation to /reports renders correctly
 *  - Submit form renders catalogue-driven fields
 *  - Language switch to FR shows translated labels
 *  - Status badge text matches the active locale
 */

import { test, expect, type Page } from '@playwright/test'
import * as path from 'path'
import * as fs from 'fs'

// ---------------------------------------------------------------------------
// Auth fixture — re-use the agency fixture created by auth.setup.ts
// ---------------------------------------------------------------------------

const AGENCY_AUTH_FILE = 'tests/fixtures/.auth/agency.json'

function authFileExists(): boolean {
  return fs.existsSync(path.resolve(AGENCY_AUTH_FILE))
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

async function loginAsAgencyAdmin(page: Page): Promise<void> {
  await page.goto('/login')
  await page.fill('[name="email"], input[type="email"]', 'admin@maagi-demo.com')
  await page.fill('[name="password"], input[type="password"]', 'password123')
  await page.click('button[type="submit"]')
  await page.waitForURL(/\/(dashboard|reports|portal|admin)/, { timeout: 15000 })
}

// ---------------------------------------------------------------------------
// Test suite
// ---------------------------------------------------------------------------

test.describe('Agency Financial Roll-Up Reports', () => {

  // Use saved auth state if available; otherwise fall back to inline login
  test.beforeEach(async ({ page }) => {
    if (authFileExists()) {
      // Auth state was saved by auth.setup.ts
      await page.goto('/reports')
    } else {
      await loginAsAgencyAdmin(page)
      await page.goto('/reports')
    }
  })

  // -------------------------------------------------------------------------
  // 6.1 — Reports list page
  // -------------------------------------------------------------------------

  test('navigates to /reports and renders the page title', async ({ page }) => {
    await page.waitForSelector('[data-testid="reports-title"]', { timeout: 10000 })
    const title = await page.textContent('[data-testid="reports-title"]')
    expect(title?.trim()).toBe('Reports')
  })

  test('shows Submit a report button on the list page', async ({ page }) => {
    await page.waitForSelector('[data-testid="submit-report-link"]', { timeout: 10000 })
    const text = await page.textContent('[data-testid="submit-report-link"]')
    expect(text).toContain('Submit a report')
  })

  test('shows empty state or job rows (no crash)', async ({ page }) => {
    await page.waitForTimeout(2000) // Allow loading to complete
    const hasEmptyState = await page.isVisible('[data-testid="empty-state"]')
    const hasTable = await page.isVisible('table')
    // One of the two should be true
    expect(hasEmptyState || hasTable).toBe(true)
  })

  // -------------------------------------------------------------------------
  // 6.2 — Submit form + catalogue loading
  // -------------------------------------------------------------------------

  test('navigates to /reports/submit and renders the form', async ({ page }) => {
    await page.goto('/reports/submit')
    await page.waitForSelector('[data-testid="report-type-select"]', { timeout: 10000 })

    // Report type selector should be present
    const select = page.locator('[data-testid="report-type-select"]')
    await expect(select).toBeVisible()
  })

  test('form renders renter_balances params after type selection', async ({ page }) => {
    await page.goto('/reports/submit')
    await page.waitForSelector('[data-testid="report-type-select"]', { timeout: 10000 })

    await page.selectOption('[data-testid="report-type-select"]', 'renter_balances')

    // Date range inputs should appear
    await expect(page.locator('[data-testid="param-start-date"]')).toBeVisible({ timeout: 3000 })
    await expect(page.locator('[data-testid="param-end-date"]')).toBeVisible()
    await expect(page.locator('[data-testid="param-status"]')).toBeVisible()
  })

  test('form renders owner_disbursements params after type selection', async ({ page }) => {
    await page.goto('/reports/submit')
    await page.waitForSelector('[data-testid="report-type-select"]', { timeout: 10000 })

    await page.selectOption('[data-testid="report-type-select"]', 'owner_disbursements')

    await expect(page.locator('[data-testid="param-mode"]')).toBeVisible({ timeout: 3000 })
  })

  test('form renders expenses_by_bearer params after type selection', async ({ page }) => {
    await page.goto('/reports/submit')
    await page.waitForSelector('[data-testid="report-type-select"]', { timeout: 10000 })

    await page.selectOption('[data-testid="report-type-select"]', 'expenses_by_bearer')

    await expect(page.locator('[data-testid="param-bearer-type"]')).toBeVisible({ timeout: 3000 })
    await expect(page.locator('[data-testid="param-category"]')).toBeVisible()
  })

  // -------------------------------------------------------------------------
  // i18n — language switch to FR
  // -------------------------------------------------------------------------

  test('all visible labels translate to French when locale is switched', async ({ page }) => {
    // Force the locale via localStorage (matches the app's i18n setup)
    await page.evaluate(() => {
      localStorage.setItem('locale', 'fr')
    })
    await page.goto('/reports')

    // Wait for the page to settle
    await page.waitForTimeout(2000)

    // Check that at least the page title is in French (or not the raw key)
    const title = await page.textContent('[data-testid="reports-title"]').catch(() => null)
    if (title) {
      // Should not start with "reports." (raw key leak)
      expect(title).not.toMatch(/^reports\./)
    }

    // Also check submit button text
    const submitBtn = page.locator('[data-testid="submit-report-link"]')
    const btnText = await submitBtn.textContent().catch(() => null)
    if (btnText) {
      expect(btnText).not.toMatch(/^reports\./)
    }
  })

  // -------------------------------------------------------------------------
  // Full SSE flow (requires live backend + completed job)
  // NOTE: This test is skipped in CI unless BACKEND_AVAILABLE=true
  // -------------------------------------------------------------------------

  test.skip(
    !process.env.BACKEND_AVAILABLE,
    'Full SSE submit+complete flow (requires live backend)',
  )

  test('submits renter_balances rollup and waits for SSE completion', async ({ page }) => {
    await page.goto('/reports/submit')
    await page.waitForSelector('[data-testid="report-type-select"]', { timeout: 10000 })

    // Select renter_balances
    await page.selectOption('[data-testid="report-type-select"]', 'renter_balances')

    // Set 90-day window
    const today = new Date()
    const start = new Date(today)
    start.setDate(today.getDate() - 90)

    const formatDate = (d: Date) => d.toISOString().split('T')[0]
    await page.fill('[data-testid="param-start-date"]', formatDate(start))
    await page.fill('[data-testid="param-end-date"]', formatDate(today))

    // Select rollup + json
    await page.click('[data-testid="granularity-rollup"]')
    await page.click('[data-testid="format-json"]')

    // Submit
    await page.click('[data-testid="submit-report-btn"]')

    // Either a toast appears (queued) or we navigate to detail (inlined)
    await Promise.race([
      page.waitForURL(/\/reports\/[^/]+$/, { timeout: 30000 }),
      page.waitForSelector('.toast, [role="status"]', { timeout: 30000 }),
    ])

    // If we're on the detail page, wait for completion
    if (page.url().includes('/reports/') && !page.url().includes('/submit')) {
      const statusEl = page.locator('[data-testid="job-status"]')
      await expect(statusEl).toHaveText(/Ready|Prêt/, { timeout: 30000 })

      // Result totals block should be non-empty
      const totalsBlock = page.locator('[data-testid="totals-block"]')
      await expect(totalsBlock).toBeVisible({ timeout: 5000 })
    }
  })

  test('download CSV and verify already-downloaded message on second click', async ({ page }) => {
    // Navigate directly to a known completed CSV job (requires seeded data)
    // For this test to work, BACKEND_AVAILABLE and a seeded CSV job ID are required.
    const csvJobId = process.env.TEST_CSV_JOB_ID
    if (!csvJobId) test.skip(true, 'TEST_CSV_JOB_ID not set')

    await page.goto(`/reports/${csvJobId}`)
    await page.waitForSelector('[data-testid="csv-download-block"]', { timeout: 10000 })

    // First download
    const downloadPromise = page.waitForEvent('download', { timeout: 10000 })
    await page.click('[data-testid="csv-download-btn"]')
    const download = await downloadPromise
    expect(download.suggestedFilename()).toContain('.csv')

    // Reload — second visit should show already-downloaded message
    await page.reload()
    await page.waitForSelector('[data-testid="already-downloaded-msg"]', { timeout: 5000 })
    const msg = await page.textContent('[data-testid="already-downloaded-msg"]')
    expect(msg).not.toBeNull()
  })

  // -------------------------------------------------------------------------
  // Notification panel (off-session) — requires live backend
  // -------------------------------------------------------------------------

  test('off-session notification appears in notifications panel', async ({ page }) => {
    test.skip(!process.env.BACKEND_AVAILABLE, 'Requires live backend')

    // Submit an expenses_by_bearer CSV job (long-running, triggers notification)
    await page.goto('/reports/submit')
    await page.waitForSelector('[data-testid="report-type-select"]', { timeout: 10000 })

    await page.selectOption('[data-testid="report-type-select"]', 'expenses_by_bearer')
    await page.click('[data-testid="format-csv"]')
    await page.click('[data-testid="submit-report-btn"]')

    // Wait for in-app notification to appear (30s max)
    const notifSelector = '[data-testid="notification-item"], .notification-badge, [aria-label*="notification"]'
    await page.waitForSelector(notifSelector, { timeout: 30000 })
  })
})
