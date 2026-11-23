import { test, expect } from '@playwright/test'

test.describe('Tenant Operations Center - Express Creation Workflow', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to login page
    await page.goto('/login')

    // Login as system admin
    await page.fill('[data-testid="email-input"]', 'admin@maagi-demo.com')
    await page.fill('[data-testid="password-input"]', 'password123')
    await page.click('[data-testid="login-button"]')

    // Wait for dashboard to load
    await page.waitForURL('/dashboard')
    await expect(page.locator('h1')).toContainText('Dashboard')
  })

  test('should navigate to tenant operations center via sidebar', async ({ page }) => {
    // Wait for sidebar to be visible
    await expect(page.locator('[data-testid="navigation-sidebar"]')).toBeVisible()

    // Click on Tenant Operations Center in navigation
    await page.click('text=Tenant Operations Center')

    // Should navigate to operations center
    await page.waitForURL('/tenants/operations-center')
    await expect(page.locator('h1')).toContainText('Operations Center')
  })

  test('should trigger express creation via navigation quick action', async ({ page }) => {
    // Click the Express Tenant Creation quick action in sidebar
    await page.click('[data-testid="express-creation-quick-action"]')

    // Should navigate to operations center with action query
    await page.waitForURL('/tenants/operations-center?action=express-create')

    // Express creation modal should open automatically
    await expect(page.locator('[data-testid="express-creation-modal"]')).toBeVisible()
    await expect(page.locator('h3')).toContainText('Express Tenant Creation')
  })

  test('should complete express tenant creation workflow', async ({ page }) => {
    // Navigate to operations center
    await page.goto('/tenants/operations-center')

    // Wait for page to load
    await expect(page.locator('h1')).toContainText('Operations Center')

    // Click express creation button
    await page.click('[data-testid="express-creation-button"]')

    // Modal should open
    await expect(page.locator('[data-testid="express-creation-modal"]')).toBeVisible()

    // Step 1: Fill basic information
    await page.fill('[data-testid="organization-input"]', 'Test Real Estate Agency')
    await page.fill('[data-testid="email-input"]', 'admin@testrealestate.com')
    await page.selectOption('[data-testid="plan-select"]', 'pro')

    // Proceed to template step
    await page.click('[data-testid="next-button"]')

    // Step 2: Select template (if templates are available)
    const templateCard = page.locator('[data-testid^="template-card"]').first()
    if (await templateCard.count() > 0) {
      await templateCard.click()
      await page.click('[data-testid="next-button"]')
    }

    // Step 3: Review and create
    await expect(page.locator('[data-testid="step-review"]')).toBeVisible()
    await expect(page.locator('text=Test Real Estate Agency')).toBeVisible()
    await expect(page.locator('text=admin@testrealestate.com')).toBeVisible()

    // Create tenant
    await page.click('[data-testid="create-button"]')

    // Should show loading state
    await expect(page.locator('[data-testid="loading-state"]')).toBeVisible()

    // Wait for success (with longer timeout for API call)
    await expect(page.locator('[data-testid="success-state"]')).toBeVisible({ timeout: 30000 })

    // Should show success message
    await expect(page.locator('text=Tenant created successfully')).toBeVisible()

    // Modal should close automatically or have close button
    const closeButton = page.locator('[data-testid="close-button"]')
    if (await closeButton.isVisible()) {
      await closeButton.click()
    }

    // Should return to operations center
    await expect(page.locator('[data-testid="operations-center"]')).toBeVisible()

    // New tenant should appear in the list
    await expect(page.locator('text=Test Real Estate Agency')).toBeVisible()
  })

  test('should display dashboard statistics', async ({ page }) => {
    await page.goto('/tenants/operations-center')

    // Wait for stats to load
    await expect(page.locator('[data-testid^="stat-card"]')).toHaveCount(4)

    // Should display metric cards
    await expect(page.locator('text=Total Organizations')).toBeVisible()
    await expect(page.locator('text=Active Tenants')).toBeVisible()
    await expect(page.locator('text=Users')).toBeVisible()
    await expect(page.locator('text=Health Score')).toBeVisible()

    // Should show trend indicators
    await expect(page.locator('text=+').first()).toBeVisible()
  })

  test('should display performance metrics', async ({ page }) => {
    await page.goto('/tenants/operations-center')

    // Wait for performance metrics to load
    await expect(page.locator('[data-testid^="metric-card"]')).toHaveCount(4)

    // Should display performance metrics
    await expect(page.locator('text=Average Response Time')).toBeVisible()
    await expect(page.locator('text=System Uptime')).toBeVisible()
    await expect(page.locator('text=User Satisfaction')).toBeVisible()
    await expect(page.locator('text=Error Rate')).toBeVisible()

    // Should show metric values
    await expect(page.locator('text=ms').first()).toBeVisible()
    await expect(page.locator('text=%').first()).toBeVisible()
  })

  test('should display tenant list with filtering', async ({ page }) => {
    await page.goto('/tenants/operations-center')

    // Wait for tenant list to load
    await expect(page.locator('[data-testid^="tenant-row"]')).toHaveCount(4)

    // Test search functionality
    await page.fill('[data-testid="search-input"]', 'Senegal')
    await expect(page.locator('[data-testid^="tenant-row"]')).toHaveCount(1)
    await expect(page.locator('text=Senegal Real Estate Co.')).toBeVisible()

    // Clear search
    await page.fill('[data-testid="search-input"]', '')
    await expect(page.locator('[data-testid^="tenant-row"]')).toHaveCount(4)

    // Test status filter
    await page.selectOption('[data-testid="status-filter"]', 'active')
    const activeTenants = page.locator('[data-testid^="tenant-row"]')
    expect(await activeTenants.count()).toBeGreaterThan(0)
  })

  test('should refresh data when refresh button clicked', async ({ page }) => {
    await page.goto('/tenants/operations-center')

    // Wait for initial load
    await expect(page.locator('[data-testid="operations-center"]')).toBeVisible()

    // Click refresh button
    await page.click('[data-testid="refresh-button"]')

    // Should show loading indicator briefly
    await expect(page.locator('[data-testid="loading-indicator"]')).toBeVisible()

    // Data should reload
    await expect(page.locator('[data-testid^="tenant-row"]')).toHaveCount(4)
  })

  test('should open templates modal', async ({ page }) => {
    await page.goto('/tenants/operations-center')

    // Click templates button
    await page.click('[data-testid="templates-button"]')

    // Templates modal should open
    await expect(page.locator('[data-testid="templates-modal"]')).toBeVisible()
    await expect(page.locator('text=Tenant Templates')).toBeVisible()

    // Should display available templates
    await expect(page.locator('[data-testid^="template-card"]')).toHaveCount(4)

    // Close modal
    await page.click('[data-testid="close-button"]')
    await expect(page.locator('[data-testid="templates-modal"]')).not.toBeVisible()
  })

  test('should validate express creation form', async ({ page }) => {
    await page.goto('/tenants/operations-center')

    // Open express creation modal
    await page.click('[data-testid="express-creation-button"]')
    await expect(page.locator('[data-testid="express-creation-modal"]')).toBeVisible()

    // Try to proceed without filling required fields
    await page.click('[data-testid="next-button"]')

    // Should show validation errors
    await expect(page.locator('[data-testid="organization-error"]')).toBeVisible()
    await expect(page.locator('[data-testid="email-error"]')).toBeVisible()

    // Fill invalid email
    await page.fill('[data-testid="email-input"]', 'invalid-email')
    await expect(page.locator('text=Please enter a valid email')).toBeVisible()

    // Fill valid data
    await page.fill('[data-testid="organization-input"]', 'Valid Organization')
    await page.fill('[data-testid="email-input"]', 'admin@valid.com')
    await page.selectOption('[data-testid="plan-select"]', 'starter')

    // Should be able to proceed
    await page.click('[data-testid="next-button"]')
    await expect(page.locator('[data-testid="step-template"]')).toBeVisible()
  })

  test('should handle creation errors gracefully', async ({ page }) => {
    await page.goto('/tenants/operations-center')

    // Mock API error by intercepting request
    await page.route('**/api/v1/tenants/express', route => {
      route.fulfill({
        status: 500,
        contentType: 'application/json',
        body: JSON.stringify({ error: 'Internal server error' })
      })
    })

    // Open modal and fill form
    await page.click('[data-testid="express-creation-button"]')
    await page.fill('[data-testid="organization-input"]', 'Error Test Org')
    await page.fill('[data-testid="email-input"]', 'error@test.com')
    await page.selectOption('[data-testid="plan-select"]', 'pro')
    await page.click('[data-testid="next-button"]')

    // Skip template selection if needed
    const templateStep = page.locator('[data-testid="step-template"]')
    if (await templateStep.isVisible()) {
      await page.click('[data-testid="next-button"]')
    }

    // Try to create tenant
    await page.click('[data-testid="create-button"]')

    // Should show error state
    await expect(page.locator('[data-testid="error-state"]')).toBeVisible()
    await expect(page.locator('text=Failed to create tenant')).toBeVisible()

    // Should allow retry
    await expect(page.locator('[data-testid="retry-button"]')).toBeVisible()
  })

  test('should display real-time updates', async ({ page }) => {
    await page.goto('/tenants/operations-center')

    // Wait for initial load
    await expect(page.locator('[data-testid="operations-center"]')).toBeVisible()

    // Check for last updated timestamp
    await expect(page.locator('text=Last updated:')).toBeVisible()

    // Wait for potential real-time updates (metrics update every 30 seconds)
    // In a real scenario, we might need to wait longer or mock the intervals
    await page.waitForTimeout(2000)

    // Performance metrics should be visible and updating
    await expect(page.locator('[data-testid^="metric-card"]')).toHaveCount(4)
  })

  test('should be responsive on mobile', async ({ page, browserName }) => {
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 })
    await page.goto('/tenants/operations-center')

    // Wait for page to load
    await expect(page.locator('[data-testid="operations-center"]')).toBeVisible()

    // Navigation should be collapsed on mobile
    await expect(page.locator('[data-testid="mobile-menu-button"]')).toBeVisible()

    // Stats should stack vertically
    const statCards = page.locator('[data-testid^="stat-card"]')
    expect(await statCards.count()).toBe(4)

    // Modal should work on mobile
    await page.click('[data-testid="express-creation-button"]')
    await expect(page.locator('[data-testid="express-creation-modal"]')).toBeVisible()

    // Form should be responsive
    await page.fill('[data-testid="organization-input"]', 'Mobile Test Org')
    await expect(page.locator('[data-testid="organization-input"]')).toHaveValue('Mobile Test Org')
  })
})