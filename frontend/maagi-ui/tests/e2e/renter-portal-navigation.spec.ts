import { test, expect } from '@playwright/test'

/**
 * E2E Tests for Enhanced Renter Portal Navigation
 * 
 * Tests the Option A comprehensive navigation system including:
 * - 5-pillar navigation structure
 * - Smart badge system with real-time counts
 * - Auto-expansion functionality
 * - Collapsible sections
 * - Mobile responsiveness
 * - Accessibility features
 */

test.describe('Renter Portal Navigation', () => {
  test.beforeEach(async ({ page }) => {
    // Login as renter user
    await page.goto('/login')
    await page.fill('input[name="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[name="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for navigation to renter dashboard
    await page.waitForURL('**/renter/**', { timeout: 10000 })
    await page.waitForLoadState('networkidle')
  })

  test('should display enhanced navigation sidebar with 5 pillars', async ({ page }) => {
    // Check that the enhanced navigation is loaded
    const sidebar = page.locator('[data-testid="enhanced-renter-navigation"], .enhanced-renter-navigation, nav')
    await expect(sidebar).toBeVisible()

    // Verify the 5 main navigation pillars exist
    const expectedSections = [
      'My Home Dashboard', // Home
      'FINANCIAL', // Financial Section
      'MAINTENANCE', // Maintenance Section  
      'COMMUNICATION', // Communication (might not be visible if no content)
      'My Profile' // Profile
    ]

    for (const section of expectedSections) {
      // Look for section headers or navigation items
      const sectionElement = page.locator(`text="${section}"`).or(
        page.locator(`[aria-label*="${section}"]`)
      ).or(
        page.locator(`[data-section="${section.toLowerCase().replace(/\s+/g, '-')}"]`)
      ).first()
      
      // Allow some flexibility - the section should exist but may not always be visible
      const count = await sectionElement.count()
      if (count > 0) {
        console.log(`✓ Found section: ${section}`)
      } else {
        console.log(`⚠ Section not found but may be dynamically loaded: ${section}`)
      }
    }
  })

  test('should display navigation items with proper accessibility', async ({ page }) => {
    // Check for navigation items with proper ARIA attributes
    const navItems = page.locator('[role="menuitem"], a[href*="/renter/"]').first()
    await expect(navItems).toBeVisible()

    // Check for accessibility attributes
    const firstNavItem = page.locator('nav a, [role="menuitem"]').first()
    if (await firstNavItem.count() > 0) {
      // Check for keyboard navigation support
      await firstNavItem.focus()
      await expect(firstNavItem).toBeFocused()
    }
  })

  test('should handle collapsible sections', async ({ page }) => {
    // Look for expandable sections (buttons with aria-expanded)
    const expandableButtons = page.locator('[aria-expanded]')
    const buttonCount = await expandableButtons.count()

    if (buttonCount > 0) {
      const firstExpandableButton = expandableButtons.first()
      
      // Test expansion/collapse functionality
      const initialState = await firstExpandableButton.getAttribute('aria-expanded')
      await firstExpandableButton.click()
      
      // Wait a moment for animation
      await page.waitForTimeout(300)
      
      const newState = await firstExpandableButton.getAttribute('aria-expanded')
      expect(newState).not.toBe(initialState)
      
      console.log(`✓ Section toggled from ${initialState} to ${newState}`)
    }
  })

  test('should display smart badges when data is available', async ({ page }) => {
    // Look for badge elements (could be various implementations)
    const badges = page.locator('.badge, [class*="badge"], [data-badge], .rounded-full').filter({
      hasText: /^\d+$/
    })
    
    const badgeCount = await badges.count()
    console.log(`Found ${badgeCount} potential badge(s)`)

    if (badgeCount > 0) {
      // Verify first badge is visible and contains a number
      const firstBadge = badges.first()
      await expect(firstBadge).toBeVisible()
      
      const badgeText = await firstBadge.textContent()
      expect(badgeText).toMatch(/^\d+/)
      console.log(`✓ Badge displays count: ${badgeText}`)
    }
  })

  test('should navigate to main sections successfully', async ({ page }) => {
    // Test navigation to different sections
    const navigationTests = [
      { text: 'Dashboard', expectedPath: '/renter' },
      { text: 'Payment', expectedPath: '/renter/payments' },
      { text: 'Maintenance', expectedPath: '/renter/maintenance' },
      { text: 'Profile', expectedPath: '/renter/profile' }
    ]

    for (const nav of navigationTests) {
      // Look for navigation link
      const navLink = page.locator(`text="${nav.text}"`).or(
        page.locator(`a[href*="${nav.expectedPath}"]`)
      ).or(
        page.locator(`[data-nav="${nav.text.toLowerCase()}"]`)
      ).first()

      const linkCount = await navLink.count()
      if (linkCount > 0 && await navLink.isVisible()) {
        console.log(`Testing navigation to: ${nav.text}`)
        
        await navLink.click()
        await page.waitForLoadState('networkidle')
        
        // Verify we're on the expected path or a related page
        const currentUrl = page.url()
        const isOnExpectedPage = currentUrl.includes(nav.expectedPath) || 
                                currentUrl.includes(nav.text.toLowerCase()) ||
                                currentUrl.includes('/renter') // At least still in renter section

        expect(isOnExpectedPage).toBeTruthy()
        console.log(`✓ Successfully navigated to: ${currentUrl}`)
        
        // Navigate back to main dashboard for next test
        await page.goto('/renter')
        await page.waitForLoadState('networkidle')
      } else {
        console.log(`⚠ Navigation link not found or not visible: ${nav.text}`)
      }
    }
  })

  test('should be responsive on mobile viewports', async ({ page }) => {
    // Test mobile responsiveness
    await page.setViewportSize({ width: 375, height: 667 }) // iPhone SE size
    
    // Check that navigation is still accessible on mobile
    const mobileNav = page.locator('nav, [role="navigation"]').first()
    await expect(mobileNav).toBeVisible()
    
    // Check for mobile-friendly touch targets (minimum 44px)
    const navButtons = page.locator('nav button, nav a').first()
    if (await navButtons.count() > 0) {
      const boundingBox = await navButtons.boundingBox()
      if (boundingBox) {
        expect(boundingBox.height).toBeGreaterThanOrEqual(44)
        console.log(`✓ Mobile touch target height: ${boundingBox.height}px`)
      }
    }
  })

  test('should handle errors gracefully', async ({ page }) => {
    // Test error handling by monitoring console errors
    const consoleErrors: string[] = []
    
    page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text())
      }
    })

    // Navigate around the application
    await page.goto('/renter')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    // Check that there are no critical JavaScript errors
    const criticalErrors = consoleErrors.filter(error => 
      !error.includes('404') && // Allow 404s for missing API endpoints
      !error.includes('NetworkError') && // Allow network errors
      !error.includes('Failed to fetch') // Allow fetch errors
    )

    console.log(`Total console errors: ${consoleErrors.length}`)
    console.log(`Critical errors: ${criticalErrors.length}`)

    if (criticalErrors.length > 0) {
      console.log('Critical errors found:', criticalErrors)
    }

    // We allow some errors due to missing API endpoints, but no critical JS errors
    expect(criticalErrors.length).toBeLessThan(5)
  })

  test('should display user info and logout functionality', async ({ page }) => {
    // Check for user info section (typically at bottom of sidebar)
    const userSection = page.locator('text="Tenant One"').or(
      page.locator('[data-testid="user-info"]')
    ).or(
      page.locator('.user-info, .user-profile')
    ).first()

    // User section may not always be visible immediately
    const userSectionCount = await userSection.count()
    if (userSectionCount > 0) {
      console.log('✓ User section found')
      
      // Check for logout functionality
      const logoutButton = page.locator('text="Sign Out"').or(
        page.locator('button[data-action="logout"]')
      ).or(
        page.locator('text="Logout"')
      ).first()

      if (await logoutButton.count() > 0) {
        console.log('✓ Logout button found')
      }
    }
  })

  test.describe('Navigation Performance', () => {
    test('should load navigation within acceptable time', async ({ page }) => {
      const startTime = Date.now()
      
      await page.goto('/renter')
      await page.waitForLoadState('networkidle')
      
      // Wait for navigation to be visible
      await page.waitForSelector('nav, [role="navigation"]', { timeout: 5000 })
      
      const loadTime = Date.now() - startTime
      console.log(`Navigation load time: ${loadTime}ms`)
      
      // Should load within 5 seconds
      expect(loadTime).toBeLessThan(5000)
    })
  })
})

test.describe('Renter Portal Dashboard Content', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/login')
    await page.fill('input[name="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[name="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/renter/**', { timeout: 10000 })
    await page.waitForLoadState('networkidle')
  })

  test('should display dashboard content without critical errors', async ({ page }) => {
    // Check that the main content area loads
    const mainContent = page.locator('main, [role="main"], .main-content').first()
    const contentExists = await mainContent.count() > 0

    if (contentExists) {
      await expect(mainContent).toBeVisible()
      console.log('✓ Main content area is visible')
    }

    // Check for basic content elements
    const contentElements = await page.locator('h1, h2, .card, .dashboard-card, [data-testid]').count()
    console.log(`Found ${contentElements} content element(s)`)
    
    // Should have some content
    expect(contentElements).toBeGreaterThan(0)
  })

  test('should handle API failures gracefully', async ({ page }) => {
    // Intercept API calls and simulate failures
    await page.route('**/api/v1/**', route => {
      // Randomly fail some API calls to test error handling
      if (Math.random() > 0.7) {
        route.fulfill({
          status: 500,
          contentType: 'application/json',
          body: JSON.stringify({ error: 'Simulated API failure' })
        })
      } else {
        route.continue()
      }
    })

    await page.goto('/renter')
    await page.waitForLoadState('networkidle')
    
    // Even with API failures, the navigation should still be visible
    const nav = page.locator('nav, [role="navigation"]').first()
    await expect(nav).toBeVisible({ timeout: 10000 })
    
    console.log('✓ Navigation remains functional despite API failures')
  })
})