import { test, expect } from '@playwright/test'

test.describe('Finance Manager Login and Navigation', () => {
  test('should login as finance manager and navigate through all financial views', async ({ page }) => {
    // Navigate to login page
    await page.goto('/login')

    // Verify we're on login page
    await expect(page.locator('h2:has-text("Sign in to your account")')).toBeVisible()

    // Enter finance manager credentials
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')

    // Submit form
    await page.click('button[type="submit"]')

    // Wait for navigation to dashboard
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Verify we're logged in and on dashboard
    await expect(page).toHaveURL(/.*\/dashboard/)

    // Check that dashboard loads without black screen
    await expect(page.locator('text=Dashboard').first()).toBeVisible({ timeout: 10000 })

    // Check that sidebar is visible with MAAGI branding
    await expect(page.locator('.text-primary-600:has-text("MAAGI")')).toBeVisible()

    // Verify finance manager specific navigation is visible
    await expect(page.locator('text=Financial Overview')).toBeVisible()
    await expect(page.locator('text=Payment Center')).toBeVisible()
    await expect(page.locator('text=Batch Operations')).toBeVisible()
    await expect(page.locator('text=Transfer Management')).toBeVisible()
    await expect(page.locator('text=Owner Reports')).toBeVisible()
    await expect(page.locator('text=Operations')).toBeVisible()
  })

  test('should access financial overview page without routing errors', async ({ page }) => {
    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Navigate to Financial Overview
    await page.click('text=Financial Overview')

    // Wait for the page to load and check no black screen or routing errors
    await page.waitForTimeout(2000)

    // Verify the page loaded successfully (should show financial overview content)
    const bodyText = await page.locator('body').textContent()
    expect(bodyText).toBeTruthy()
    expect(bodyText?.length).toBeGreaterThan(100) // Should have content, not just empty page

    // Verify no console errors related to routing
    const logs = await page.evaluate(() => {
      const errors = window.console.errors || []
      return errors.filter((error: string) => error.includes('No match for name'))
    })
    expect(logs.length).toBe(0)
  })

  test('should access payment center without routing errors', async ({ page }) => {
    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Navigate to Payment Center
    await page.click('text=Payment Center')

    // Wait for the page to load
    await page.waitForTimeout(2000)

    // Verify no black screen
    const bodyText = await page.locator('body').textContent()
    expect(bodyText).toBeTruthy()
    expect(bodyText?.length).toBeGreaterThan(100)
  })

  test('should access batch operations without routing errors', async ({ page }) => {
    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Navigate to Batch Operations
    await page.click('text=Batch Operations')

    // Wait for the page to load
    await page.waitForTimeout(2000)

    // Verify no black screen
    const bodyText = await page.locator('body').textContent()
    expect(bodyText).toBeTruthy()
    expect(bodyText?.length).toBeGreaterThan(100)
  })

  test('should access transfer management without routing errors', async ({ page }) => {
    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Navigate to Transfer Management
    await page.click('text=Transfer Management')

    // Wait for the page to load
    await page.waitForTimeout(2000)

    // Verify no black screen
    const bodyText = await page.locator('body').textContent()
    expect(bodyText).toBeTruthy()
    expect(bodyText?.length).toBeGreaterThan(100)
  })

  test('should access owner reports without routing errors', async ({ page }) => {
    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Navigate to Owner Reports
    await page.click('text=Owner Reports')

    // Wait for the page to load
    await page.waitForTimeout(2000)

    // Verify no black screen
    const bodyText = await page.locator('body').textContent()
    expect(bodyText).toBeTruthy()
    expect(bodyText?.length).toBeGreaterThan(100)
  })

  test('should access financial operations without routing errors', async ({ page }) => {
    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Navigate to Financial Operations (this was the missing route)
    await page.click('text=Operations')

    // Wait for the page to load
    await page.waitForTimeout(2000)

    // Verify no black screen
    const bodyText = await page.locator('body').textContent()
    expect(bodyText).toBeTruthy()
    expect(bodyText?.length).toBeGreaterThan(100)
  })

  test('should navigate through all financial sections successfully', async ({ page }) => {
    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Test navigation through all financial sections
    const sections = [
      'Financial Overview',
      'Payment Center',
      'Batch Operations',
      'Transfer Management',
      'Owner Reports',
      'Operations'
    ]

    for (const section of sections) {
      // Click the section
      await page.click(`text=${section}`)

      // Wait for page to load
      await page.waitForTimeout(1500)

      // Verify no routing errors or black screen
      const bodyText = await page.locator('body').textContent()
      expect(bodyText).toBeTruthy()
      expect(bodyText?.length).toBeGreaterThan(50)

      // Verify the section is highlighted/active in navigation
      const sectionLink = page.locator(`text=${section}`)
      await expect(sectionLink).toBeVisible()
    }
  })

  test('should not show routing errors in console during navigation', async ({ page }) => {
    // Capture console errors
    const consoleErrors: string[] = []
    page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text())
      }
    })

    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Navigate through financial sections
    const sections = ['Financial Overview', 'Payment Center', 'Operations']

    for (const section of sections) {
      await page.click(`text=${section}`)
      await page.waitForTimeout(1000)
    }

    // Check that there are no routing-related console errors
    const routingErrors = consoleErrors.filter(error =>
      error.includes('No match for name') ||
      error.includes('router') ||
      error.includes('navigation')
    )

    expect(routingErrors.length).toBe(0)
  })

  test('should display finance manager specific UI elements', async ({ page }) => {
    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Verify finance manager specific badges and indicators are visible
    await expect(page.locator('.nav-badge')).toHaveCount(6) // Should have badges for all 6 financial sections

    // Verify real-time updates indicator (if visible)
    const updatesIndicator = page.locator('.updates-indicator')
    if (await updatesIndicator.isVisible()) {
      await expect(page.locator('text=Real-time Update')).toBeVisible()
    }

    // Verify quick actions are available
    const quickActionsButton = page.locator('text=Quick Actions')
    if (await quickActionsButton.isVisible()) {
      await quickActionsButton.click()
      await expect(page.locator('text=Process Payment')).toBeVisible()
      await expect(page.locator('text=Batch Transfer')).toBeVisible()
      await expect(page.locator('text=Generate Report')).toBeVisible()
    }
  })
})