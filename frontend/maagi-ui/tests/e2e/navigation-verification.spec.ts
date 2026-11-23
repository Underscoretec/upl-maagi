import { test, expect } from '@playwright/test'

test.describe('Navigation Verification - Agency Manager', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to login page
    await page.goto('http://localhost:5173/login')

    // Login as agency manager
    await page.fill('input[type="email"]', 'manager@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')

    // Wait for navigation to dashboard
    await page.waitForURL('**/dashboard/**', { timeout: 10000 })
  })

  test('should display proper navigation menu for agency manager', async ({ page }) => {
    // Check main navigation is visible
    const navigation = page.locator('nav[role="navigation"]')
    await expect(navigation).toBeVisible()

    // Verify agency-specific menu items are present
    const expectedMenuItems = [
      'Dashboard',
      'Properties',
      'Clients',
      'Sales',
      'Operations',
      'Reports'
    ]

    for (const item of expectedMenuItems) {
      const menuItem = navigation.locator(`text="${item}"`)
      await expect(menuItem).toBeVisible()
    }

    // Verify admin-only items are NOT visible
    const adminOnlyItems = ['System Settings', 'User Management', 'Platform Analytics']
    for (const item of adminOnlyItems) {
      const menuItem = navigation.locator(`text="${item}"`)
      await expect(menuItem).not.toBeVisible()
    }
  })

  test('should navigate to Properties section', async ({ page }) => {
    // Click on Properties in navigation
    await page.click('nav >> text="Properties"')

    // Wait for Properties section to load
    await page.waitForSelector('text="Property Management"', { timeout: 5000 })

    // Verify Properties section components are present
    await expect(page.locator('text="Active Listings"')).toBeVisible()
    await expect(page.locator('text="Property Status"')).toBeVisible()

    // Check for property workflow indicators
    const workflowIndicators = page.locator('[data-testid="workflow-indicator"]')
    await expect(workflowIndicators.first()).toBeVisible()
  })

  test('should navigate to Sales section', async ({ page }) => {
    // Click on Sales in navigation
    await page.click('nav >> text="Sales"')

    // Wait for Sales section to load
    await page.waitForSelector('text="Sales Pipeline"', { timeout: 5000 })

    // Verify Sales pipeline stages are present
    const pipelineStages = [
      'New Lead',
      'Qualified',
      'Viewing Scheduled',
      'Offer Made',
      'Negotiation',
      'Closed Won'
    ]

    for (const stage of pipelineStages) {
      await expect(page.locator(`text="${stage}"`)).toBeVisible()
    }

    // Check for lead cards
    const leadCards = page.locator('[data-testid="lead-card"]')
    await expect(leadCards.first()).toBeVisible()
  })

  test('should navigate to Operations section', async ({ page }) => {
    // Click on Operations in navigation
    await page.click('nav >> text="Operations"')

    // Wait for Operations section to load
    await page.waitForSelector('text="Agency Operations"', { timeout: 5000 })

    // Verify Operations components are present
    await expect(page.locator('text="Staff Management"')).toBeVisible()
    await expect(page.locator('text="Performance Analytics"')).toBeVisible()
    await expect(page.locator('text="KPI Tracking"')).toBeVisible()

    // Check for staff cards
    const staffCards = page.locator('[data-testid="staff-card"]')
    await expect(staffCards.first()).toBeVisible()
  })

  test('should display user profile with correct role', async ({ page }) => {
    // Check user profile dropdown
    const profileButton = page.locator('[data-testid="user-profile-button"]')
    await expect(profileButton).toBeVisible()
    await profileButton.click()

    // Verify user name and role
    await expect(page.locator('text="Agency Manager"')).toBeVisible()
    await expect(page.locator('text="manager@maagi-demo.com"')).toBeVisible()

    // Check profile menu options
    const profileMenuItems = ['Profile Settings', 'Preferences', 'Logout']
    for (const item of profileMenuItems) {
      await expect(page.locator(`text="${item}"`)).toBeVisible()
    }
  })

  test('should handle responsive navigation on mobile', async ({ page }) => {
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 })

    // Check for mobile menu button
    const mobileMenuButton = page.locator('[data-testid="mobile-menu-button"]')
    await expect(mobileMenuButton).toBeVisible()

    // Open mobile menu
    await mobileMenuButton.click()

    // Verify navigation items are visible in mobile menu
    const mobileNav = page.locator('[data-testid="mobile-navigation"]')
    await expect(mobileNav).toBeVisible()

    // Check menu items are present
    await expect(mobileNav.locator('text="Dashboard"')).toBeVisible()
    await expect(mobileNav.locator('text="Properties"')).toBeVisible()
    await expect(mobileNav.locator('text="Sales"')).toBeVisible()
  })

  test('should display breadcrumb navigation', async ({ page }) => {
    // Navigate to Properties section
    await page.click('nav >> text="Properties"')
    await page.waitForSelector('text="Property Management"')

    // Check breadcrumb
    const breadcrumb = page.locator('[data-testid="breadcrumb"]')
    await expect(breadcrumb).toBeVisible()
    await expect(breadcrumb.locator('text="Dashboard"')).toBeVisible()
    await expect(breadcrumb.locator('text="Properties"')).toBeVisible()

    // Click on a property to go deeper
    const propertyCard = page.locator('[data-testid="property-card"]').first()
    await propertyCard.click()

    // Verify breadcrumb updates
    await expect(breadcrumb.locator('text="Property Details"')).toBeVisible()
  })

  test('should show role-specific quick actions', async ({ page }) => {
    // Check for quick action buttons
    const quickActions = page.locator('[data-testid="quick-actions"]')
    await expect(quickActions).toBeVisible()

    // Verify agency-specific quick actions
    const agencyActions = [
      'Add Property',
      'New Lead',
      'Schedule Viewing',
      'Create Report'
    ]

    for (const action of agencyActions) {
      await expect(quickActions.locator(`text="${action}"`)).toBeVisible()
    }
  })

  test('should handle language switching', async ({ page }) => {
    // Find language switcher
    const languageSwitcher = page.locator('[data-testid="language-switcher"]')
    await expect(languageSwitcher).toBeVisible()

    // Switch to French
    await languageSwitcher.click()
    await page.click('text="Français"')

    // Verify navigation items are in French
    await expect(page.locator('nav >> text="Tableau de bord"')).toBeVisible()
    await expect(page.locator('nav >> text="Biens"')).toBeVisible()
    await expect(page.locator('nav >> text="Ventes"')).toBeVisible()

    // Switch back to English
    await languageSwitcher.click()
    await page.click('text="English"')

    // Verify items are back in English
    await expect(page.locator('nav >> text="Dashboard"')).toBeVisible()
    await expect(page.locator('nav >> text="Properties"')).toBeVisible()
  })

  test('should display notification center', async ({ page }) => {
    // Check notification bell icon
    const notificationBell = page.locator('[data-testid="notification-bell"]')
    await expect(notificationBell).toBeVisible()

    // Click to open notifications
    await notificationBell.click()

    // Verify notification panel opens
    const notificationPanel = page.locator('[data-testid="notification-panel"]')
    await expect(notificationPanel).toBeVisible()

    // Check for notification categories
    await expect(notificationPanel.locator('text="All"')).toBeVisible()
    await expect(notificationPanel.locator('text="Properties"')).toBeVisible()
    await expect(notificationPanel.locator('text="Sales"')).toBeVisible()
    await expect(notificationPanel.locator('text="Tasks"')).toBeVisible()
  })
})

test.describe('Navigation Accessibility', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('http://localhost:5173/login')
    await page.fill('input[type="email"]', 'manager@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard/**')
  })

  test('should support keyboard navigation', async ({ page }) => {
    // Focus on first navigation item
    await page.keyboard.press('Tab')
    await page.keyboard.press('Tab')

    // Navigate through menu items with arrow keys
    await page.keyboard.press('ArrowRight')
    await page.keyboard.press('ArrowRight')

    // Activate menu item with Enter
    await page.keyboard.press('Enter')

    // Verify navigation occurred
    await expect(page.url()).toContain('/properties')
  })

  test('should have proper ARIA labels', async ({ page }) => {
    // Check main navigation ARIA attributes
    const nav = page.locator('nav[role="navigation"]')
    await expect(nav).toHaveAttribute('aria-label', 'Main navigation')

    // Check menu items have proper roles
    const menuItems = nav.locator('[role="menuitem"]')
    await expect(menuItems.first()).toBeVisible()

    // Check for skip links
    const skipLink = page.locator('text="Skip to main content"')
    await page.keyboard.press('Tab')
    await expect(skipLink).toBeVisible()
  })

  test('should announce navigation changes to screen readers', async ({ page }) => {
    // Check for live region
    const liveRegion = page.locator('[aria-live="polite"]')
    await expect(liveRegion).toBeAttached()

    // Navigate to a different section
    await page.click('nav >> text="Properties"')

    // Verify live region updates
    await expect(liveRegion).toContainText('Navigated to Properties')
  })
})

test.describe('Navigation Performance', () => {
  test('should load navigation quickly', async ({ page }) => {
    const startTime = Date.now()

    await page.goto('http://localhost:5173/login')
    await page.fill('input[type="email"]', 'manager@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')

    // Wait for navigation to be fully loaded
    await page.waitForSelector('nav[role="navigation"]')

    const loadTime = Date.now() - startTime

    // Navigation should load within 3 seconds
    expect(loadTime).toBeLessThan(3000)
  })

  test('should cache navigation state', async ({ page }) => {
    // Initial navigation
    await page.goto('http://localhost:5173/login')
    await page.fill('input[type="email"]', 'manager@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForSelector('nav[role="navigation"]')

    // Navigate to Properties
    await page.click('nav >> text="Properties"')
    await page.waitForSelector('text="Property Management"')

    // Go back to dashboard
    await page.click('nav >> text="Dashboard"')

    // Navigate back to Properties (should be faster due to caching)
    const startTime = Date.now()
    await page.click('nav >> text="Properties"')
    await page.waitForSelector('text="Property Management"')
    const loadTime = Date.now() - startTime

    // Cached navigation should be very fast
    expect(loadTime).toBeLessThan(500)
  })
})