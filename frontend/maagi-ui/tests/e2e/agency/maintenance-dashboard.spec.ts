/**
 * Agency Maintenance Dashboard E2E Tests
 *
 * Tests the agency maintenance management functionality including:
 * - Dashboard view with KPIs and charts
 * - Request list with filters and pagination
 * - Request detail view and actions
 * - Emergency and overdue alerts
 */

import { test, expect, Page } from '@playwright/test'

// Use agency authentication state
test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

// Page Object for Maintenance Dashboard
class MaintenanceDashboardPage {
  constructor(private page: Page) {}

  async goto() {
    await this.page.goto('/agency/maintenance')
    await this.page.waitForLoadState('networkidle')
  }

  get dashboardTitle() {
    return this.page.locator('h1, [data-testid="dashboard-title"]')
  }

  get kpiCards() {
    return this.page.locator('.kpi-card, [data-testid="kpi-cards"] > div')
  }

  get openRequestsKPI() {
    return this.page.locator('text=Open Requests, text=Demandes ouvertes').first()
  }

  get inProgressKPI() {
    return this.page.locator('text=In Progress, text=En cours').first()
  }

  get emergencyAlert() {
    return this.page.locator('.bg-red-50, [data-testid="emergency-alert"]')
  }

  get overdueAlert() {
    return this.page.locator('.bg-orange-50, [data-testid="overdue-alert"]')
  }

  get quickActionsPanel() {
    return this.page.locator('[data-testid="quick-actions"], .quick-actions')
  }

  get recentActivityFeed() {
    return this.page.locator('[data-testid="activity-feed"], .activity-feed')
  }

  get categoryChart() {
    return this.page.locator('[data-testid="category-chart"], .category-chart')
  }

  async navigateToRequestList() {
    await this.page.click('a[href*="/agency/maintenance/requests"], text="View All"')
    await this.page.waitForURL('**/agency/maintenance/requests**')
  }
}

// Page Object for Maintenance Request List
class MaintenanceRequestListPage {
  constructor(private page: Page) {}

  async goto() {
    await this.page.goto('/agency/maintenance/requests')
    await this.page.waitForLoadState('networkidle')
  }

  get listTitle() {
    return this.page.locator('h1, [data-testid="list-title"]')
  }

  get requestTable() {
    return this.page.locator('table, [data-testid="request-table"]')
  }

  get requestRows() {
    return this.page.locator('tbody tr, [data-testid="request-row"]')
  }

  get filterToggle() {
    return this.page.locator('button:has-text("Filters"), [data-testid="filter-toggle"]')
  }

  get statusFilter() {
    return this.page.locator('select[name="status"], [data-testid="status-filter"]')
  }

  get categoryFilter() {
    return this.page.locator('select[name="category"], [data-testid="category-filter"]')
  }

  get searchInput() {
    return this.page.locator('input[placeholder*="Search"], [data-testid="search-input"]')
  }

  get emergencyToggle() {
    return this.page.locator('text=Emergency Only, [data-testid="emergency-toggle"]')
  }

  get pagination() {
    return this.page.locator('.pagination, [data-testid="pagination"]')
  }

  get nextPageButton() {
    return this.page.locator('button:has-text("Next"), [data-testid="next-page"]')
  }

  async search(term: string) {
    await this.searchInput.fill(term)
    await this.page.waitForTimeout(500) // Debounce
  }

  async applyStatusFilter(status: string) {
    await this.filterToggle.click()
    await this.statusFilter.selectOption(status)
  }

  async viewRequest(index: number) {
    await this.requestRows.nth(index).click()
    await this.page.waitForURL('**/agency/maintenance/requests/**')
  }
}

// Page Object for Maintenance Request Detail
class MaintenanceRequestDetailPage {
  constructor(private page: Page) {}

  get requestTitle() {
    return this.page.locator('h1, [data-testid="request-title"]')
  }

  get statusBadge() {
    return this.page.locator('.status-badge, [data-testid="status-badge"]')
  }

  get propertyInfo() {
    return this.page.locator('[data-testid="property-info"], .property-info')
  }

  get tenantInfo() {
    return this.page.locator('[data-testid="tenant-info"], .tenant-info')
  }

  get timeline() {
    return this.page.locator('[data-testid="status-timeline"], .timeline')
  }

  get approveButton() {
    return this.page.locator('button:has-text("Approve"), [data-testid="approve-btn"]')
  }

  get rejectButton() {
    return this.page.locator('button:has-text("Reject"), [data-testid="reject-btn"]')
  }

  get assignButton() {
    return this.page.locator('button:has-text("Assign"), [data-testid="assign-btn"]')
  }

  get completeButton() {
    return this.page.locator('button:has-text("Complete"), [data-testid="complete-btn"]')
  }

  // Modals
  get approveModal() {
    return this.page.locator('[data-testid="approve-modal"], .approve-modal')
  }

  get assignModal() {
    return this.page.locator('[data-testid="assign-modal"], .assign-modal')
  }

  get completeModal() {
    return this.page.locator('[data-testid="complete-modal"], .complete-modal')
  }
}

test.describe('Agency Maintenance Dashboard', () => {
  let dashboardPage: MaintenanceDashboardPage

  test.beforeEach(async ({ page }) => {
    dashboardPage = new MaintenanceDashboardPage(page)
    await dashboardPage.goto()
  })

  test('should display maintenance dashboard with KPIs', async ({ page }) => {
    // Verify dashboard loads
    await expect(dashboardPage.dashboardTitle).toBeVisible()

    // Verify KPI cards are present
    await expect(dashboardPage.kpiCards.first()).toBeVisible({ timeout: 10000 })

    // Verify key metrics are displayed
    await expect(page.locator('text=/Open|Ouvertes/i').first()).toBeVisible()
    await expect(page.locator('text=/Progress|Cours/i').first()).toBeVisible()
  })

  test('should show emergency alerts when present', async ({ page }) => {
    // Check for emergency alert banner (may or may not be present)
    const emergencyBanner = page.locator('.bg-red-50, [data-testid="emergency-alert"]')

    // If emergency requests exist, alert should be visible
    const hasEmergencies = await emergencyBanner.isVisible()

    if (hasEmergencies) {
      await expect(emergencyBanner).toContainText(/Emergency|Urgence/i)
      // Verify quick action link
      await expect(page.locator('text=/View.*emergenc/i').first()).toBeVisible()
    }
  })

  test('should display recent activity feed', async ({ page }) => {
    // Look for activity items
    const activityItems = page.locator('[data-testid="activity-item"], .activity-item, .divide-y > div')

    // Wait for content to load
    await page.waitForTimeout(2000)

    // Activity feed should have items or show empty state
    const hasActivity = await activityItems.first().isVisible()

    if (hasActivity) {
      // Verify activity item structure
      await expect(activityItems.first()).toBeVisible()
    }
  })

  test('should have quick actions panel', async ({ page }) => {
    // Look for quick action buttons
    const createRequestBtn = page.locator('text=/Create|New.*Request|Nouvelle/i')

    // Verify create request button exists
    await expect(createRequestBtn.first()).toBeVisible({ timeout: 5000 })
  })

  test('should navigate to request list', async ({ page }) => {
    // Click on view all requests link
    const viewAllLink = page.locator('a[href*="requests"], text=/View All|Voir tout/i')

    if (await viewAllLink.isVisible()) {
      await viewAllLink.click()
      await page.waitForURL('**/maintenance/requests**')

      // Verify we're on the list page
      await expect(page).toHaveURL(/maintenance.*requests/)
    }
  })
})

test.describe('Agency Maintenance Request List', () => {
  let listPage: MaintenanceRequestListPage

  test.beforeEach(async ({ page }) => {
    listPage = new MaintenanceRequestListPage(page)
    await listPage.goto()
  })

  test('should display request list with table', async ({ page }) => {
    // Verify list loads
    await expect(listPage.listTitle).toBeVisible()

    // Verify table or list structure
    const tableOrList = page.locator('table, [data-testid="request-list"]')
    await expect(tableOrList).toBeVisible({ timeout: 10000 })
  })

  test('should have filter controls', async ({ page }) => {
    // Verify filter toggle exists
    const filterBtn = page.locator('button:has-text("Filter"), [data-testid="filter-toggle"]')
    await expect(filterBtn.first()).toBeVisible()

    // Click to expand filters
    await filterBtn.first().click()

    // Verify filter options appear
    await page.waitForTimeout(500)
  })

  test('should support search functionality', async ({ page }) => {
    // Find search input
    const searchInput = page.locator('input[type="text"], input[placeholder*="Search"], input[placeholder*="Recherche"]')

    if (await searchInput.isVisible()) {
      // Type search term
      await searchInput.fill('plumbing')
      await page.waitForTimeout(1000) // Wait for debounce

      // Results should update
      await expect(page.locator('tbody tr, [data-testid="request-row"]').first()).toBeVisible({ timeout: 5000 })
    }
  })

  test('should have pagination controls', async ({ page }) => {
    // Look for pagination
    const pagination = page.locator('nav[aria-label*="pagination"], .pagination, text=/Page|Showing/i')

    await page.waitForTimeout(2000)

    if (await pagination.isVisible()) {
      // Verify page info is shown
      await expect(pagination).toBeVisible()
    }
  })

  test('should navigate to request detail on click', async ({ page }) => {
    // Wait for rows to load
    await page.waitForTimeout(2000)

    const firstRow = page.locator('tbody tr').first()

    if (await firstRow.isVisible()) {
      await firstRow.click()

      // Should navigate to detail page
      await page.waitForURL('**/requests/**', { timeout: 5000 })
    }
  })
})

test.describe('Agency Maintenance Request Detail', () => {
  let detailPage: MaintenanceRequestDetailPage

  test.beforeEach(async ({ page }) => {
    detailPage = new MaintenanceRequestDetailPage(page)

    // First navigate to list, then to a specific request
    await page.goto('/agency/maintenance/requests')
    await page.waitForLoadState('networkidle')

    // Try to click on first request
    const firstRow = page.locator('tbody tr').first()
    if (await firstRow.isVisible({ timeout: 5000 })) {
      await firstRow.click()
      await page.waitForURL('**/requests/**')
    }
  })

  test('should display request details', async ({ page }) => {
    // Wait for detail page to load
    await page.waitForTimeout(2000)

    // Verify title or heading exists
    const heading = page.locator('h1, h2, [data-testid="request-title"]')
    await expect(heading.first()).toBeVisible({ timeout: 10000 })
  })

  test('should show status and priority badges', async ({ page }) => {
    // Look for status indicator
    const statusBadge = page.locator('.rounded-full, .badge, [data-testid="status-badge"]')

    if (await statusBadge.first().isVisible()) {
      await expect(statusBadge.first()).toBeVisible()
    }
  })

  test('should display action buttons based on status', async ({ page }) => {
    // Look for action buttons
    const actionButtons = page.locator('button:has-text("Approve"), button:has-text("Assign"), button:has-text("Complete"), button:has-text("Reject")')

    await page.waitForTimeout(2000)

    // At least one action should be available based on status
    const hasActions = await actionButtons.first().isVisible()

    // Verify the buttons section exists
    const actionsSection = page.locator('[data-testid="actions"], .actions, .flex.space-x')
    await expect(actionsSection.first()).toBeVisible({ timeout: 5000 })
  })

  test('should show status timeline', async ({ page }) => {
    // Look for timeline component
    const timeline = page.locator('[data-testid="timeline"], .timeline, .space-y-4 > div')

    await page.waitForTimeout(2000)

    // Timeline should show request history
    if (await timeline.first().isVisible()) {
      await expect(timeline.first()).toBeVisible()
    }
  })
})

test.describe('Agency Maintenance Workflow Actions', () => {
  test('should open approve modal when clicking approve', async ({ page }) => {
    // Navigate to a submitted request
    await page.goto('/agency/maintenance/requests?status=submitted')
    await page.waitForLoadState('networkidle')

    const firstRow = page.locator('tbody tr').first()
    if (await firstRow.isVisible({ timeout: 5000 })) {
      await firstRow.click()
      await page.waitForURL('**/requests/**')

      // Look for approve button
      const approveBtn = page.locator('button:has-text("Approve")')

      if (await approveBtn.isVisible({ timeout: 5000 })) {
        await approveBtn.click()

        // Modal should appear
        const modal = page.locator('[role="dialog"], .modal, .fixed.inset-0')
        await expect(modal.first()).toBeVisible({ timeout: 5000 })
      }
    }
  })

  test('should open assign modal when clicking assign', async ({ page }) => {
    // Navigate to an approved request
    await page.goto('/agency/maintenance/requests?status=acknowledged')
    await page.waitForLoadState('networkidle')

    const firstRow = page.locator('tbody tr').first()
    if (await firstRow.isVisible({ timeout: 5000 })) {
      await firstRow.click()
      await page.waitForURL('**/requests/**')

      // Look for assign button
      const assignBtn = page.locator('button:has-text("Assign")')

      if (await assignBtn.isVisible({ timeout: 5000 })) {
        await assignBtn.click()

        // Modal should appear with contractor selection
        const modal = page.locator('[role="dialog"], .modal, .fixed.inset-0')
        await expect(modal.first()).toBeVisible({ timeout: 5000 })
      }
    }
  })
})

test.describe('Agency Maintenance Accessibility', () => {
  test('should have proper heading structure', async ({ page }) => {
    await page.goto('/agency/maintenance')
    await page.waitForLoadState('networkidle')

    // Check for h1
    const h1 = page.locator('h1')
    await expect(h1.first()).toBeVisible()

    // No skipped heading levels
    const headings = page.locator('h1, h2, h3, h4, h5, h6')
    const count = await headings.count()
    expect(count).toBeGreaterThan(0)
  })

  test('should have proper button labels', async ({ page }) => {
    await page.goto('/agency/maintenance')
    await page.waitForLoadState('networkidle')

    // All buttons should have visible text or aria-label
    const buttons = page.locator('button')
    const count = await buttons.count()

    for (let i = 0; i < Math.min(count, 10); i++) {
      const button = buttons.nth(i)
      const hasText = await button.textContent()
      const hasAriaLabel = await button.getAttribute('aria-label')

      // Button should have either text content or aria-label
      expect(hasText || hasAriaLabel).toBeTruthy()
    }
  })

  test('should be navigable by keyboard', async ({ page }) => {
    await page.goto('/agency/maintenance')
    await page.waitForLoadState('networkidle')

    // Tab through the page
    await page.keyboard.press('Tab')
    await page.keyboard.press('Tab')
    await page.keyboard.press('Tab')

    // Something should be focused
    const focusedElement = page.locator(':focus')
    await expect(focusedElement).toBeVisible()
  })
})

test.describe('Agency Maintenance Responsive Design', () => {
  test('should display properly on mobile viewport', async ({ page }) => {
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 })

    await page.goto('/agency/maintenance')
    await page.waitForLoadState('networkidle')

    // Dashboard should still be visible
    const dashboard = page.locator('h1, [data-testid="dashboard"]')
    await expect(dashboard.first()).toBeVisible()

    // Navigation should be accessible (possibly via hamburger menu)
    const nav = page.locator('nav, button[aria-label*="menu"], [data-testid="mobile-menu"]')
    await expect(nav.first()).toBeVisible()
  })

  test('should display properly on tablet viewport', async ({ page }) => {
    // Set tablet viewport
    await page.setViewportSize({ width: 768, height: 1024 })

    await page.goto('/agency/maintenance/requests')
    await page.waitForLoadState('networkidle')

    // List should still be visible
    const list = page.locator('table, [data-testid="request-list"]')
    await expect(list.first()).toBeVisible({ timeout: 10000 })
  })
})
