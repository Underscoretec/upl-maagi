/**
 * B12 — Ledger filter bar: filter→list narrowing and tab isolation
 *
 * Tests (per acceptance criteria in ledger-filter-broken-and-tab-scoped.md):
 *   1. Renter tab — applying date_from filter re-fetches the ledger and the
 *      narrowed list is rendered (not the original unfiltered set).
 *   2. Owner tab — applying category filter re-fetches the ledger and the
 *      narrowed list is rendered.
 *   3. Agency tab — applying date_from filter re-fetches the agency ledger
 *      and the narrowed list is rendered.
 *   4. Tab switch clears filter state — filters set on renter tab do NOT
 *      appear in the request made for the owner tab.
 *   5. URL deep-link — visiting an account-detail URL with filter params in
 *      the querystring produces a pre-filtered ledger fetch.
 *
 * All backend calls are mocked; no live backend required.
 */

import { test, expect } from '@playwright/test'

// ─── Shared fixtures ──────────────────────────────────────────────────────────

const TENANT_ID = 'tenant-uuid-demo'
const RENTER_ACC_ID = 'renter-acc-b12'
const OWNER_ACC_ID  = 'owner-acc-b12'

const mockAuthResponse = {
  success: true,
  data: {
    token: 'mock-jwt-b12',
    refresh_token: 'mock-refresh-b12',
    user: {
      id: 'user-finance-b12',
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
          permissions: ['accounts:read', 'ledger:read'],
        },
      ],
      primary_role: { slug: 'finance_manager', ui_profile: 'financial_dashboard' },
      preferred_language: 'en',
    },
  },
}

function makeRenterAccountResponse(id: string) {
  return {
    success: true,
    data: {
      account: {
        id,
        tenant_id: TENANT_ID,
        renter_id: 'renter-person-1',
        renter_name: 'Test Renter',
        renter_email: 'renter@example.com',
        lease_id: 'lease-1',
        property_id: 'prop-1',
        owner_id: 'owner-person-1',
        status: 'current',
        balance: { amount: 0, currency: 'XOF' },
        currency: 'XOF',
        security_deposit_held: { amount: 0, currency: 'XOF' },
        opened_at: '2025-01-01T00:00:00Z',
        created_at: '2025-01-01T00:00:00Z',
        updated_at: '2025-01-01T00:00:00Z',
        version: 1,
      },
    },
  }
}

function makeOwnerAccountResponse(id: string) {
  return {
    success: true,
    data: {
      account: {
        id,
        tenant_id: TENANT_ID,
        owner_id: 'owner-person-1',
        owner_name: 'Test Owner',
        owner_email: 'owner@example.com',
        status: 'active',
        balance: { amount: 500000, currency: 'XOF' },
        currency: 'XOF',
        commission_rate: 10,
        opened_at: '2025-01-01T00:00:00Z',
        created_at: '2025-01-01T00:00:00Z',
        updated_at: '2025-01-01T00:00:00Z',
        version: 1,
      },
    },
  }
}

function makeLedgerResponse(entries: any[]) {
  return {
    success: true,
    data: {
      entries,
      total_count: entries.length,
      page: 1,
      page_size: 20,
      total_pages: entries.length > 0 ? 1 : 0,
    },
  }
}

const unfilteredEntry = {
  id: 'entry-unfiltered',
  account_id: RENTER_ACC_ID,
  account_type: 'renter',
  entry_type: 'charge',
  category: 'rent_collection',
  description: 'Charge January 2026',
  amount: { amount: 100000, currency: 'XOF' },
  balance: { amount: 100000, currency: 'XOF' },
  transaction_id: 'tx-1',
  occurred_at: '2025-06-01T00:00:00Z',
  posted_at: '2025-06-01T00:00:00Z',
  posted_by: 'system',
  created_at: '2025-06-01T00:00:00Z',
}

const filteredEntry = {
  id: 'entry-filtered',
  account_id: RENTER_ACC_ID,
  account_type: 'renter',
  entry_type: 'payment',
  category: 'rent_collection',
  description: 'Payment Jan 2026',
  amount: { amount: -100000, currency: 'XOF' },
  balance: { amount: 0, currency: 'XOF' },
  transaction_id: 'tx-2',
  occurred_at: '2026-01-15T00:00:00Z',
  posted_at: '2026-01-15T00:00:00Z',
  posted_by: 'system',
  created_at: '2026-01-15T00:00:00Z',
}

// ─────────────────────────────────────────────────────────────────────────────
// Helper: inject auth state into browser localStorage
// ─────────────────────────────────────────────────────────────────────────────

async function injectAuth(page: import('@playwright/test').Page) {
  await page.addInitScript((auth) => {
    const user = auth.data.user
    const userStr = JSON.stringify({
      id: user.id,
      email: user.email,
      firstName: user.first_name,
      lastName: user.last_name,
      tenantId: user.tenant_id,
      roles: user.roles,
      primaryRole: user.primary_role,
      preferredLanguage: user.preferred_language,
    })
    localStorage.setItem('auth_token', auth.data.token)
    localStorage.setItem('refresh_token', auth.data.refresh_token)
    localStorage.setItem('user', userStr)
  }, mockAuthResponse)
}

// ─────────────────────────────────────────────────────────────────────────────
// Test 1 — Renter tab: date filter re-fetches and list updates
// ─────────────────────────────────────────────────────────────────────────────

test('B12-1: renter account ledger — date filter re-fetches and list narrows', async ({ page }) => {
  await injectAuth(page)

  // Mock account detail
  await page.route('**/api/v1/accounts/renters/' + RENTER_ACC_ID, async (route) => {
    await route.fulfill({ json: makeRenterAccountResponse(RENTER_ACC_ID) })
  })

  // Track filter query params on ledger calls
  const ledgerRequests: string[] = []

  // First call (unfiltered) returns unfilteredEntry
  // Second call (filtered by date) returns filteredEntry
  let callCount = 0
  await page.route('**/api/v1/accounts/renters/' + RENTER_ACC_ID + '/ledger**', async (route) => {
    const url = new URL(route.request().url())
    ledgerRequests.push(url.search)
    callCount++
    const entries = callCount === 1 ? [unfilteredEntry] : [filteredEntry]
    await route.fulfill({ json: makeLedgerResponse(entries) })
  })

  await page.goto('/accounts/renter/' + RENTER_ACC_ID)
  await page.waitForLoadState('networkidle')

  // Should see the unfiltered charge entry initially
  await expect(page.getByText('Charge January 2026')).toBeVisible()

  // Open filter bar
  await page.click('[class*="cursor-pointer"]')

  // Set date_from filter
  const dateInputs = await page.locator('input[type="date"]').all()
  await dateInputs[0].fill('2026-01-01')
  await dateInputs[0].dispatchEvent('change')

  // Wait for the filtered request to complete
  await page.waitForLoadState('networkidle')

  // The list must show the filtered entry, not the original one
  await expect(page.getByText('Payment Jan 2026')).toBeVisible()
  await expect(page.getByText('Charge January 2026')).not.toBeVisible()

  // Verify that the second ledger request included date_from
  const filteredRequest = ledgerRequests[ledgerRequests.length - 1]
  expect(filteredRequest).toContain('date_from=2026-01-01')
})

// ─────────────────────────────────────────────────────────────────────────────
// Test 2 — Owner tab: category filter re-fetches and list updates
// ─────────────────────────────────────────────────────────────────────────────

test('B12-2: owner account ledger — category filter re-fetches and list narrows', async ({ page }) => {
  await injectAuth(page)

  const unfilteredOwnerEntry = {
    ...unfilteredEntry,
    id: 'owner-entry-unfiltered',
    account_id: OWNER_ACC_ID,
    account_type: 'owner',
    category: 'vendor_payment',
    description: 'Vendor payment Feb 2026',
    occurred_at: '2026-02-01T00:00:00Z',
    posted_at: '2026-02-01T00:00:00Z',
    created_at: '2026-02-01T00:00:00Z',
    transaction_id: 'tx-owner-1',
  }

  const filteredOwnerEntry = {
    ...filteredEntry,
    id: 'owner-entry-filtered',
    account_id: OWNER_ACC_ID,
    account_type: 'owner',
    category: 'owner_period_payout',
    description: 'Owner payout Q1',
    occurred_at: '2026-03-01T00:00:00Z',
    posted_at: '2026-03-01T00:00:00Z',
    created_at: '2026-03-01T00:00:00Z',
    transaction_id: 'tx-owner-2',
  }

  await page.route('**/api/v1/accounts/owners/' + OWNER_ACC_ID, async (route) => {
    await route.fulfill({ json: makeOwnerAccountResponse(OWNER_ACC_ID) })
  })

  const ledgerRequests: string[] = []
  let callCount = 0
  await page.route('**/api/v1/accounts/owners/' + OWNER_ACC_ID + '/ledger**', async (route) => {
    const url = new URL(route.request().url())
    ledgerRequests.push(url.search)
    callCount++
    const entries = callCount === 1 ? [unfilteredOwnerEntry] : [filteredOwnerEntry]
    await route.fulfill({ json: makeLedgerResponse(entries) })
  })

  await page.goto('/accounts/owner/' + OWNER_ACC_ID)
  await page.waitForLoadState('networkidle')

  // Should see the unfiltered vendor_payment entry
  await expect(page.getByText('Vendor payment Feb 2026')).toBeVisible()

  // Open filter bar and select a category
  await page.click('[class*="cursor-pointer"]')
  const selects = await page.locator('select').all()
  // Find the category select (it has the rent_collection / owner_period_payout options)
  // Category select is always rendered (not tab-conditional), so it should be one of the selects
  for (const select of selects) {
    const options = await select.locator('option').allTextContents()
    if (options.some(o => o.includes('owner_period_payout') || o.includes('owner period payout'))) {
      await select.selectOption({ value: 'owner_period_payout' })
      await select.dispatchEvent('change')
      break
    }
  }

  await page.waitForLoadState('networkidle')

  // Filtered entry should appear
  await expect(page.getByText('Owner payout Q1')).toBeVisible()
  await expect(page.getByText('Vendor payment Feb 2026')).not.toBeVisible()

  // Verify category param in the request
  const filteredRequest = ledgerRequests[ledgerRequests.length - 1]
  expect(filteredRequest).toContain('category=owner_period_payout')
})

// ─────────────────────────────────────────────────────────────────────────────
// Test 3 — Agency tab: date filter re-fetches the agency ledger
// ─────────────────────────────────────────────────────────────────────────────

test('B12-3: agency tab — date filter re-fetches and list narrows', async ({ page }) => {
  await injectAuth(page)

  const mockRenterList = {
    success: true,
    data: { items: [], total_count: 0, page: 1, page_size: 20, total_pages: 0 },
  }
  const mockOwnerStats = {
    success: true,
    data: { counts_by_status: {}, total_count: 0, total_owed: { amount: 0, currency: 'XOF' } },
  }
  const mockRenterStats = {
    success: true,
    data: { counts_by_status: {}, total_count: 0, total_outstanding: { amount: 0, currency: 'XOF' } },
  }
  const mockAgencyStats = {
    success: true,
    data: {
      account: { id: 'agency-1', name: 'Agency', status: 'active', balance: { amount: 0, currency: 'XOF' }, currency: 'XOF', fiscal_year_start: 1, opened_at: '2025-01-01T00:00:00Z', created_at: '2025-01-01T00:00:00Z', updated_at: '2025-01-01T00:00:00Z', version: 1 },
      net_balance: { amount: 0, currency: 'XOF' },
      mtd_income: { amount: 0, currency: 'XOF' },
      mtd_expenses: { amount: 0, currency: 'XOF' },
    },
  }

  const unfilteredAgencyEntry = {
    id: 'agency-entry-1',
    account_id: 'agency-1',
    account_type: 'agency',
    entry_type: 'credit',
    category: 'agency_commission_earned',
    description: 'Commission Dec 2025',
    amount: { amount: 50000, currency: 'XOF' },
    balance: { amount: 50000, currency: 'XOF' },
    transaction_id: 'tx-agency-1',
    occurred_at: '2025-12-01T00:00:00Z',
    posted_at: '2025-12-01T00:00:00Z',
    posted_by: 'system',
    created_at: '2025-12-01T00:00:00Z',
  }
  const filteredAgencyEntry = {
    id: 'agency-entry-2',
    account_id: 'agency-1',
    account_type: 'agency',
    entry_type: 'credit',
    category: 'agency_commission_earned',
    description: 'Commission Jan 2026',
    amount: { amount: 60000, currency: 'XOF' },
    balance: { amount: 110000, currency: 'XOF' },
    transaction_id: 'tx-agency-2',
    occurred_at: '2026-01-05T00:00:00Z',
    posted_at: '2026-01-05T00:00:00Z',
    posted_by: 'system',
    created_at: '2026-01-05T00:00:00Z',
  }

  await page.route('**/api/v1/accounts/renters*', async (route) => {
    await route.fulfill({ json: mockRenterList })
  })
  await page.route('**/api/v1/accounts/renters/stats', async (route) => {
    await route.fulfill({ json: mockRenterStats })
  })
  await page.route('**/api/v1/accounts/owners/stats', async (route) => {
    await route.fulfill({ json: mockOwnerStats })
  })
  await page.route('**/api/v1/accounts/agency/stats', async (route) => {
    await route.fulfill({ json: mockAgencyStats })
  })
  await page.route('**/api/v1/accounts/agency/period-summary**', async (route) => {
    await route.fulfill({ json: { success: true, data: { commission_earned: { amount: 0, currency: 'XOF' }, operating_outflow: { amount: 0, currency: 'XOF' }, net_position: { amount: 0, currency: 'XOF' }, period_start: '', period_end: '' } } })
  })

  const ledgerRequests: string[] = []
  let agencyCallCount = 0
  await page.route('**/api/v1/accounts/agency/ledger**', async (route) => {
    const url = new URL(route.request().url())
    ledgerRequests.push(url.search)
    agencyCallCount++
    const entries = agencyCallCount === 1 ? [unfilteredAgencyEntry] : [filteredAgencyEntry]
    await route.fulfill({ json: makeLedgerResponse(entries) })
  })

  // Land on the accounts list, then click the agency tab
  await page.goto('/accounts')
  await page.waitForLoadState('networkidle')

  await page.click('button:has-text("Agency")')
  await page.waitForLoadState('networkidle')

  // Should see the unfiltered Dec 2025 commission entry
  await expect(page.getByText('Commission Dec 2025')).toBeVisible()

  // Open filter bar and apply date_from
  await page.click('[class*="cursor-pointer"]')
  const dateInputs = await page.locator('input[type="date"]').all()
  await dateInputs[0].fill('2026-01-01')
  await dateInputs[0].dispatchEvent('change')

  await page.waitForLoadState('networkidle')

  // Filtered entry should appear
  await expect(page.getByText('Commission Jan 2026')).toBeVisible()
  await expect(page.getByText('Commission Dec 2025')).not.toBeVisible()

  // Verify date_from param in the agency ledger request
  const filteredRequest = ledgerRequests[ledgerRequests.length - 1]
  expect(filteredRequest).toContain('date_from=2026-01-01')
})

// ─────────────────────────────────────────────────────────────────────────────
// Test 4 — Tab switch clears filter — renterCode set on renter tab does NOT
//           appear in owner tab ledger request
// ─────────────────────────────────────────────────────────────────────────────

test('B12-4: tab switch clears filter — renterCode does not leak to owner tab request', async ({ page }) => {
  await injectAuth(page)

  const mockRenterList = {
    success: true,
    data: { items: [], total_count: 0, page: 1, page_size: 20, total_pages: 0 },
  }
  const mockOwnerList = {
    success: true,
    data: { items: [], total_count: 0, page: 1, page_size: 20, total_pages: 0 },
  }
  const mockRenterStats = {
    success: true,
    data: { counts_by_status: {}, total_count: 0, total_outstanding: { amount: 0, currency: 'XOF' } },
  }
  const mockOwnerStats = {
    success: true,
    data: { counts_by_status: {}, total_count: 0, total_owed: { amount: 0, currency: 'XOF' } },
  }
  const mockAgencyStats = {
    success: true,
    data: { net_balance: { amount: 0, currency: 'XOF' }, mtd_income: { amount: 0, currency: 'XOF' }, mtd_expenses: { amount: 0, currency: 'XOF' } },
  }

  await page.route('**/api/v1/accounts/renters/stats', async (route) => {
    await route.fulfill({ json: mockRenterStats })
  })
  await page.route('**/api/v1/accounts/owners/stats', async (route) => {
    await route.fulfill({ json: mockOwnerStats })
  })
  await page.route('**/api/v1/accounts/agency/stats', async (route) => {
    await route.fulfill({ json: mockAgencyStats })
  })

  const renterListRequests: string[] = []
  await page.route('**/api/v1/accounts/renters*', async (route) => {
    const url = new URL(route.request().url())
    // Exclude /stats and /stats suffixed endpoints
    if (!url.pathname.endsWith('/stats')) {
      renterListRequests.push(url.search)
    }
    await route.fulfill({ json: mockRenterList })
  })

  const ownerListRequests: string[] = []
  await page.route('**/api/v1/accounts/owners*', async (route) => {
    const url = new URL(route.request().url())
    if (!url.pathname.endsWith('/stats') && !url.pathname.endsWith('/pending-payout')) {
      ownerListRequests.push(url.search)
    }
    await route.fulfill({ json: mockOwnerList })
  })

  await page.goto('/accounts')
  await page.waitForLoadState('networkidle')

  // We should be on the renter tab by default.
  // Open filter bar and set renterCode
  await page.click('[class*="cursor-pointer"]')

  const textInputs = await page.locator('input[type="text"]').all()
  // Find the renterCode input by its presence (visible on renter tab)
  // The renterCode placeholder key contains 'renterCode' in the test i18n stub,
  // but in production it may be translated. We use the second text input (after propertyCode).
  if (textInputs.length >= 2) {
    await textInputs[1].fill('R-AB12')
    await textInputs[1].dispatchEvent('input')
    // Wait for debounce
    await page.waitForTimeout(400)
    await page.waitForLoadState('networkidle')
  }

  // Now switch to the owner tab
  await page.click('button:has-text("Owner")')
  await page.waitForLoadState('networkidle')

  // The owner list request must NOT contain renter_code
  const ownerRequest = ownerListRequests[ownerListRequests.length - 1] || ''
  expect(ownerRequest).not.toContain('renter_code')
})

// ─────────────────────────────────────────────────────────────────────────────
// Test 5 — URL deep-link: visiting an account-detail URL with filter params
//           produces a pre-filtered ledger fetch
// ─────────────────────────────────────────────────────────────────────────────

test('B12-5: URL deep-link seeds filters from query params', async ({ page }) => {
  await injectAuth(page)

  await page.route('**/api/v1/accounts/renters/' + RENTER_ACC_ID, async (route) => {
    await route.fulfill({ json: makeRenterAccountResponse(RENTER_ACC_ID) })
  })

  const ledgerRequests: string[] = []
  await page.route('**/api/v1/accounts/renters/' + RENTER_ACC_ID + '/ledger**', async (route) => {
    const url = new URL(route.request().url())
    ledgerRequests.push(url.search)
    await route.fulfill({ json: makeLedgerResponse([filteredEntry]) })
  })

  // Navigate with filter params in the URL
  await page.goto(
    '/accounts/renter/' + RENTER_ACC_ID +
    '?date_from=2026-01-01&date_to=2026-12-31&category=rent_collection&entry_type=payment'
  )
  await page.waitForLoadState('networkidle')

  // The initial ledger fetch should have included the deep-link filter params
  expect(ledgerRequests.length).toBeGreaterThan(0)
  const firstRequest = ledgerRequests[0]
  expect(firstRequest).toContain('date_from=2026-01-01')
  expect(firstRequest).toContain('date_to=2026-12-31')
  expect(firstRequest).toContain('category=rent_collection')
  expect(firstRequest).toContain('entry_type=payment')

  // The filter badge should show active filters (panel auto-expands)
  const badge = page.locator('[data-testid="filter-count-badge"]')
  await expect(badge).toBeVisible()
})
