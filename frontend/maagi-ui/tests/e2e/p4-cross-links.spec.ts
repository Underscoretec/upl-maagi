/**
 * P4 — Row cross-links: Playwright E2E scenario
 *
 * Scenario: from a renter row, click "View owner side"
 *   → owner tab opens with counterparty_owner_id in the URL
 *   → clicking "Clear all" resets the filter (counterparty_owner_id removed)
 *
 * This test mocks all backend API calls so it runs without a live backend.
 * Authentication state is injected via localStorage (same pattern used by
 * the admin-login-direct.spec.ts suite for standalone tests).
 */

import { test, expect } from '@playwright/test'

// ─── Mock fixtures ────────────────────────────────────────────────────────────

const OWNER_ID = 'owner-uuid-p4-test'
const RENTER_ACC_ID = 'renter-acc-p4-test'
const TENANT_ID = 'tenant-uuid-demo'

/** Minimal auth response (mirrors the real API envelope) */
const mockAuthResponse = {
  success: true,
  data: {
    token: 'mock-jwt-token-p4',
    refresh_token: 'mock-refresh-p4',
    user: {
      id: 'user-finance-p4',
      email: 'finance@maagi-demo.com',
      first_name: 'Finance',
      last_name: 'Manager',
      tenant_id: TENANT_ID,
      roles: [
        {
          id: 'role-finance-1',
          name: 'Finance Manager',
          slug: 'finance_manager',
          ui_profile: 'financial_dashboard',
          category: 'agency',
          permissions: [],
        },
      ],
      primary_role: {
        slug: 'finance_manager',
        ui_profile: 'financial_dashboard',
      },
      preferred_language: 'en',
    },
  },
}

/** Minimal renter account list response */
const mockRenterAccountsResponse = {
  success: true,
  data: {
    accounts: [
      {
        id: RENTER_ACC_ID,
        tenant_id: TENANT_ID,
        renter_id: 'renter-uuid-1',
        lease_id: 'lease-uuid-1',
        property_id: 'prop-uuid-1',
        owner_id: OWNER_ID,
        renter_name: 'Marie P4 Curie',
        renter_email: 'marie.p4@example.com',
        status: 'current',
        balance: { amount: 0, currency: 'XOF' },
        security_deposit_held: { amount: 50000, currency: 'XOF' },
        currency: 'XOF',
        opened_at: '2024-01-01T00:00:00Z',
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-01T00:00:00Z',
        version: 1,
      },
    ],
    total_count: 1,
    page: 1,
    page_size: 20,
    total_pages: 1,
  },
}

/** Minimal owner account list response (returned after cross-link) */
const mockOwnerAccountsResponse = {
  success: true,
  data: {
    accounts: [],
    total_count: 0,
    page: 1,
    page_size: 20,
    total_pages: 1,
  },
}

/** Empty stats responses */
const emptyRenterStats = {
  success: true,
  data: {
    counts_by_status: {},
    total_count: 0,
    total_outstanding: { amount: 0, currency: 'XOF' },
  },
}

const emptyOwnerStats = {
  success: true,
  data: {
    counts_by_status: {},
    total_count: 0,
    total_owed: { amount: 0, currency: 'XOF' },
  },
}

// ─── Helper: install all API mocks before navigation ─────────────────────────

async function installApiMocks(page: any) {
  // Auth endpoints
  await page.route('**/api/v1/auth/login', (route: any) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(mockAuthResponse) })
  )
  await page.route('**/api/v1/auth/me', (route: any) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(mockAuthResponse) })
  )
  await page.route('**/api/v1/auth/refresh', (route: any) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(mockAuthResponse) })
  )

  // Renter accounts list (with and without query params)
  await page.route('**/api/v1/accounts/renter**', (route: any) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(mockRenterAccountsResponse) })
  )

  // Owner accounts list
  await page.route('**/api/v1/accounts/owner**', (route: any) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(mockOwnerAccountsResponse) })
  )

  // Stats
  await page.route('**/api/v1/accounts/renter/stats', (route: any) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(emptyRenterStats) })
  )
  await page.route('**/api/v1/accounts/owner/stats', (route: any) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(emptyOwnerStats) })
  )

  // Agency account + ledger + stats + period summary (not needed for this test but prevent 404s)
  await page.route('**/api/v1/accounts/agency**', (route: any) =>
    route.fulfill({
      status: 200, contentType: 'application/json',
      body: JSON.stringify({ success: true, data: { accounts: [], total_count: 0, page: 1, page_size: 20, total_pages: 1 } })
    })
  )

  // Feature flags / any other background requests
  await page.route('**/configs/**', (route: any) => route.abort())
}

// ─── Test suite ───────────────────────────────────────────────────────────────

test.describe('P4 — "View owner side" cross-link from renter row', () => {
  test.beforeEach(async ({ page }) => {
    // Install API mocks before any navigation
    await installApiMocks(page)

    // Inject a fake auth token into localStorage so the app skips the login wall.
    // We navigate to the root first (blank page) to execute script, then
    // navigate to the target URL.
    await page.addInitScript(() => {
      // Minimal auth state that MAAGI reads from localStorage on boot
      const fakeUser = {
        id: 'user-finance-p4',
        email: 'finance@maagi-demo.com',
        first_name: 'Finance',
        last_name: 'Manager',
        roles: [{ slug: 'finance_manager', ui_profile: 'financial_dashboard', category: 'agency', permissions: [] }],
        primary_role: { slug: 'finance_manager', ui_profile: 'financial_dashboard' },
        tenant_id: 'tenant-uuid-demo',
        preferred_language: 'en',
      }
      localStorage.setItem('auth_token', 'mock-jwt-token-p4')
      localStorage.setItem('refresh_token', 'mock-refresh-p4')
      localStorage.setItem('user', JSON.stringify(fakeUser))
    })
  })

  test('clicking "View owner side" on a renter row navigates to owner tab with counterparty_owner_id', async ({ page }) => {
    // Navigate to accounts list, renter tab
    await page.goto('/accounts?tab=renter', { waitUntil: 'networkidle' })

    // Wait for the renter tab to be active (indicated by the active border class on the tab button)
    await page.waitForSelector('[data-testid="tab-subtitle"]', { timeout: 10000 })

    // The renter account row should be visible
    await expect(page.getByText('Marie P4 Curie')).toBeVisible({ timeout: 10000 })

    // Find and click the "View owner side" cross-link button
    const viewOwnerSideBtn = page.getByTestId('view-owner-side-btn')
    await expect(viewOwnerSideBtn).toBeVisible()
    await viewOwnerSideBtn.click()

    // After click, the URL should contain tab=owner and counterparty_owner_id
    await expect(page).toHaveURL(/tab=owner/, { timeout: 5000 })
    await expect(page).toHaveURL(new RegExp(`counterparty_owner_id=${OWNER_ID}`), { timeout: 5000 })
  })

  test('"Clear all" on the filter bar removes counterparty_owner_id from the URL', async ({ page }) => {
    // Start directly on the owner tab with a pre-applied counterparty_owner_id deep-link
    await page.goto(
      `/accounts?tab=owner&counterparty_owner_id=${OWNER_ID}`,
      { waitUntil: 'networkidle' }
    )

    await page.waitForSelector('[data-testid="tab-subtitle"]', { timeout: 10000 })

    // The filter bar should show the filter is active (applied count > 0)
    // Expand the filter bar if it's collapsed
    const filterBarToggle = page.locator('[data-testid="filter-bar-toggle"]')
    if (await filterBarToggle.isVisible()) {
      await filterBarToggle.click()
    }

    // The "Clear all" button should be visible (filters are active)
    const clearAllBtn = page.getByTestId('clear-all-btn')
    await expect(clearAllBtn).toBeVisible({ timeout: 5000 })

    // Click "Clear all"
    await clearAllBtn.click()

    // The URL should no longer contain counterparty_owner_id
    await page.waitForFunction(
      (ownerId) => !window.location.search.includes(`counterparty_owner_id=${ownerId}`),
      OWNER_ID,
      { timeout: 5000 }
    )
    const url = new URL(page.url())
    expect(url.searchParams.has('counterparty_owner_id')).toBe(false)
  })
})
