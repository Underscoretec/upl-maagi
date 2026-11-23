/**
 * Sidebar Navigation E2E Tests
 *
 * Validates that each role sees the correct sidebar navigation items.
 * Tests the actual rendered sidebar (NewFinalSidebar → role-specific nav components).
 *
 * Agency/Property Manager uses StableEnhancedNavigation with Proposal A grouping:
 *   Dashboard | Portfolio | Leasing | Finance | Operations | Settings
 */

import { test, expect } from '@playwright/test'

/**
 * Helper: collect all visible text from the sidebar nav area.
 */
async function getSidebarLabels(page: import('@playwright/test').Page): Promise<string[]> {
  await page.waitForSelector('nav', { timeout: 15000 })
  const labels = await page.locator('nav .nav-label, nav a span, nav button span').allInnerTexts()
  return labels.map(l => l.trim()).filter(Boolean)
}

/**
 * Helper: get collapsible section titles (group headers).
 */
async function getSectionTitles(page: import('@playwright/test').Page): Promise<string[]> {
  await page.waitForSelector('nav', { timeout: 15000 })
  // CollapsibleSection renders a button with the title text
  const titles = await page.locator('nav .space-y-1 > div > button > span.flex-1').allInnerTexts()
  return titles.map(t => t.trim()).filter(Boolean)
}

// ─── Agency Admin / Property Manager Sidebar (Proposal A) ──────────────────

test.describe('Agency Admin Sidebar - Proposal A Groups', () => {
  test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

  test('should display collapsible group headers', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const sections = await getSectionTitles(page)

    expect(sections).toContain('Portfolio')
    expect(sections).toContain('Leasing')
    expect(sections).toContain('Finance')
    expect(sections).toContain('Documents')
    expect(sections).toContain('Operations')
    expect(sections).toContain('Settings')
  })

  test('should display Dashboard at the top level', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const dashboardLink = page.locator('nav a:has(.nav-label:text("Dashboard"))').first()
    await expect(dashboardLink).toBeVisible()
  })

  test('should display Portfolio items (Property Owners, Properties, Sales Listings)', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const labels = await getSidebarLabels(page)

    // Portfolio is default-open, so its children should be visible
    expect(labels).toContain('Property Owners')
    expect(labels).toContain('Properties')
    expect(labels).toContain('Sales Listings')
  })

  test('should display Leasing items (Leases, Renters, Prospects & Screening)', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const labels = await getSidebarLabels(page)

    // Leasing is default-open
    expect(labels).toContain('Lease Dashboard')
    expect(labels).toContain('Leases')
    expect(labels).toContain('Renters')
    expect(labels).toContain('Prospects & Screening')
  })

  test('should expand Finance group on click', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    // Finance is default-closed; click to expand
    const financeHeader = page.locator('nav button:has(span:text("Finance"))').first()
    await financeHeader.click()

    // Wait for animation
    await page.waitForTimeout(300)

    const labels = await getSidebarLabels(page)

    expect(labels).toContain('Financial Overview')
    expect(labels).toContain('Payment Center')
    expect(labels).toContain('Tax Center')
    expect(labels).toContain('Schedules')
  })

  test('should expand Documents group on click', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const docsHeader = page.locator('nav button:has(span:text("Documents"))').first()
    await docsHeader.click()
    await page.waitForTimeout(300)

    const labels = await getSidebarLabels(page)

    expect(labels).toContain('Contracts & Leases')
    expect(labels).toContain('Invoices & Receipts')
    expect(labels).toContain('Statements')
    expect(labels).toContain('Tax Documents')
    expect(labels).toContain('Correspondence')
  })

  test('should expand Operations group on click', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const opsHeader = page.locator('nav button:has(span:text("Operations"))').first()
    await opsHeader.click()
    await page.waitForTimeout(300)

    const labels = await getSidebarLabels(page)

    expect(labels).toContain('Maintenance Dashboard')
    expect(labels).toContain('Maintenance Requests')
    expect(labels).toContain('Communication')
    expect(labels).toContain('Agency Operations')
  })

  test('should expand Settings group on click', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const settingsHeader = page.locator('nav button:has(span:text("Settings"))').first()
    await settingsHeader.click()
    await page.waitForTimeout(300)

    const labels = await getSidebarLabels(page)

    expect(labels).toContain('Configuration')
  })

  test('should NOT display system admin items', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const labels = await getSidebarLabels(page)

    const forbidden = ['Tenant Management', 'User Administration', 'Security & Compliance', 'System Administration']
    for (const item of forbidden) {
      expect(labels, `System admin item should not appear: ${item}`).not.toContain(item)
    }
  })

  test('should navigate when clicking a sidebar item', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    await page.locator('nav .nav-label:text("Properties")').first().click()
    await page.waitForLoadState('networkidle')

    expect(page.url()).toContain('propert')
  })

  test('should highlight active route', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const dashboardLink = page.locator('nav a:has(.nav-label:text("Dashboard"))').first()
    await expect(dashboardLink).toHaveClass(/nav-item-active/)
  })

  test('should collapse/expand groups by clicking header', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    // Portfolio is default-open; clicking should collapse it
    const portfolioHeader = page.locator('nav button:has(span:text("Portfolio"))').first()

    // Verify children visible
    await expect(page.locator('nav .nav-label:text("Property Owners")').first()).toBeVisible()

    // Collapse
    await portfolioHeader.click()
    await page.waitForTimeout(300)

    // Children should be hidden
    await expect(page.locator('nav .nav-label:text("Property Owners")').first()).not.toBeVisible()

    // Re-expand
    await portfolioHeader.click()
    await page.waitForTimeout(300)

    await expect(page.locator('nav .nav-label:text("Property Owners")').first()).toBeVisible()
  })
})

// ─── Property Manager Sidebar ──────────────────────────────────────────────

test.describe('Property Manager Sidebar', () => {
  test.use({ storageState: 'tests/fixtures/.auth/property.json' })

  test('should display Proposal A group headers', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const sections = await getSectionTitles(page)

    expect(sections).toContain('Portfolio')
    expect(sections).toContain('Leasing')
    expect(sections).toContain('Finance')
    expect(sections).toContain('Documents')
    expect(sections).toContain('Operations')
    expect(sections).toContain('Settings')
  })
})

// ─── Financial Manager Sidebar ─────────────────────────────────────────────

test.describe('Financial Manager Sidebar', () => {
  test.use({ storageState: 'tests/fixtures/.auth/financial.json' })

  test('should display financial-specific navigation', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const labels = await getSidebarLabels(page)

    const expectedItems = ['Financial Overview', 'Payment Center', 'Batch Operations']
    for (const item of expectedItems) {
      expect(labels, `Missing financial nav item: ${item}`).toContain(item)
    }
  })

  test('should NOT display agency group headers', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const sections = await getSectionTitles(page)

    // Financial manager uses FinancialEnhancedNavigation, not StableEnhancedNavigation
    expect(sections).not.toContain('Portfolio')
    expect(sections).not.toContain('Leasing')
  })
})

// ─── System Admin Sidebar ──────────────────────────────────────────────────

test.describe('System Admin Sidebar', () => {
  test.use({ storageState: 'tests/fixtures/.auth/admin.json' })

  test('should NOT display agency navigation groups', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const labels = await getSidebarLabels(page)

    expect(labels).not.toContain('Property Owners')
    expect(labels).not.toContain('Renters')
  })
})

// ─── Property Owner Sidebar ────────────────────────────────────────────────

test.describe('Property Owner Sidebar', () => {
  test.use({ storageState: 'tests/fixtures/.auth/owner.json' })

  test('should display owner portal navigation', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const labels = await getSidebarLabels(page)

    const expectedItems = ['Home', 'Finances', 'Properties', 'Documents']
    for (const item of expectedItems) {
      expect(labels, `Missing owner nav item: ${item}`).toContain(item)
    }
  })

  test('should NOT display agency items', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const labels = await getSidebarLabels(page)

    expect(labels).not.toContain('Agency Operations')
    expect(labels).not.toContain('Configuration')
  })
})

// ─── Renter Sidebar ────────────────────────────────────────────────────────

test.describe('Renter Sidebar', () => {
  test.use({ storageState: 'tests/fixtures/.auth/renter.json' })

  test('should display renter portal navigation', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const labels = await getSidebarLabels(page)

    const expectedItems = ['Pay Rent', 'Payment History']
    for (const item of expectedItems) {
      expect(labels, `Missing renter nav item: ${item}`).toContain(item)
    }
  })

  test('should NOT display agency or admin items', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const labels = await getSidebarLabels(page)

    expect(labels).not.toContain('Property Owners')
    expect(labels).not.toContain('Agency Operations')
    expect(labels).not.toContain('Tenant Management')
  })
})

// ─── Sidebar Common Elements ───────────────────────────────────────────────

test.describe('Sidebar Common Elements', () => {
  test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

  test('should display organization name', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    await expect(page.locator('text=MAAGI').first()).toBeVisible()
  })

  test('should display user info and sign out button', async ({ page }) => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')

    const avatar = page.locator('.rounded-full.bg-primary-600')
    await expect(avatar).toBeVisible()

    const signOut = page.locator('button:has-text("Sign"), button:has-text("Déconnexion")')
    await expect(signOut).toBeVisible()
  })
})
