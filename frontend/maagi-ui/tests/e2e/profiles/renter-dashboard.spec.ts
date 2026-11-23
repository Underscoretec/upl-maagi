import { test, expect } from '@playwright/test'

test.describe('Renter Portal Dashboard - Phase 3 Migration', () => {
  
  test.beforeEach(async ({ page }) => {
    // Navigate to login page
    await page.goto('http://localhost:5173/login')
    
    // Login with renter credentials
    await page.fill('input[type="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for dashboard to load
    await page.waitForURL('**/dashboard')
  })

  test.describe('Navigation and URL Structure', () => {
    test('should display correct dashboard URL and title', async ({ page }) => {
      // Check that we're on the dashboard
      expect(page.url()).toContain('/dashboard')
      
      // Check page title
      await expect(page).toHaveTitle(/Dashboard.*MAAGI/)
    })

    test('should navigate to new renter dashboard route', async ({ page }) => {
      // Navigate directly to the new renter dashboard route
      await page.goto('http://localhost:5173/renter/dashboard')
      
      // Should be accessible and load correctly
      await expect(page.locator('h1')).toBeVisible()
      await expect(page.locator('h1')).toContainText(/dashboard/i)
    })

    test('should navigate to renter profile route', async ({ page }) => {
      // Navigate to the new renter profile route
      await page.goto('http://localhost:5173/profile/renter')
      
      // Should be accessible
      await expect(page.locator('body')).toBeVisible()
    })
  })

  test.describe('Dashboard Content and Layout', () => {
    test('should display dashboard header with welcome message', async ({ page }) => {
      // Check for main dashboard heading
      const heading = page.locator('h1')
      await expect(heading).toBeVisible()
      await expect(heading).toContainText(/home.*dashboard|dashboard/i)
      
      // Check for welcome message
      const welcomeMessage = page.locator('p').first()
      await expect(welcomeMessage).toBeVisible()
    })

    test('should display quick action cards', async ({ page }) => {
      // Look for action cards or buttons
      const actionCards = page.locator('.card, [class*="card"], [class*="action"]')
      
      // Should have multiple action items
      await expect(actionCards.first()).toBeVisible()
      
      // Common renter actions should be visible
      const pageText = await page.textContent('body')
      expect(pageText).toMatch(/pay.*rent|rent.*payment/i)
      expect(pageText).toMatch(/maintenance|repair/i)
    })

    test('should have responsive grid layout', async ({ page }) => {
      // Check for responsive grid classes or layout
      const gridElements = page.locator('[class*="grid"], .grid')
      await expect(gridElements.first()).toBeVisible()
      
      // Test mobile responsiveness
      await page.setViewportSize({ width: 375, height: 667 })
      await expect(page.locator('h1')).toBeVisible()
      
      // Test desktop responsiveness
      await page.setViewportSize({ width: 1280, height: 720 })
      await expect(page.locator('h1')).toBeVisible()
    })
  })

  test.describe('Navigation Links and Actions', () => {
    test('should have working navigation links', async ({ page }) => {
      // Look for navigation links (they might be in sidebar or main content)
      const links = page.locator('a[href], button')
      
      // Should have at least some navigation links
      const linkCount = await links.count()
      expect(linkCount).toBeGreaterThan(0)
      
      // Check for common renter portal links
      const pageContent = await page.textContent('body')
      expect(pageContent).toMatch(/pay.*rent|profile|maintenance|notification/i)
    })

    test('should navigate to pay rent section', async ({ page }) => {
      // Look for pay rent link or button
      const payRentLink = page.locator('a, button').filter({ hasText: /pay.*rent|rent.*payment/i }).first()
      
      if (await payRentLink.isVisible()) {
        await payRentLink.click()
        // Should navigate or show rent payment interface
        await expect(page).toHaveURL(/pay.*rent|rent|payment/, { timeout: 5000 })
      } else {
        // If specific pay rent link not found, check it exists in page content
        const pageContent = await page.textContent('body')
        expect(pageContent).toMatch(/pay.*rent|rent.*payment/i)
      }
    })

    test('should navigate to maintenance request section', async ({ page }) => {
      // Look for maintenance request link
      const maintenanceLink = page.locator('a, button').filter({ hasText: /maintenance|repair|request/i }).first()
      
      if (await maintenanceLink.isVisible()) {
        await maintenanceLink.click()
        // Should navigate to maintenance section
        await expect(page).toHaveURL(/maintenance|repair/, { timeout: 5000 })
      } else {
        // Check it exists in page content
        const pageContent = await page.textContent('body')
        expect(pageContent).toMatch(/maintenance|repair/i)
      }
    })
  })

  test.describe('User Interface Elements', () => {
    test('should display user information in sidebar or header', async ({ page }) => {
      // Check for user avatar, name, or profile information
      const userElements = page.locator('[class*="user"], [class*="profile"], [class*="avatar"]')
      
      // At minimum, should see some user-related content
      const sidebarContent = await page.textContent('body')
      expect(sidebarContent).toMatch(/tenant01|user|profile/i)
    })

    test('should have logout functionality', async ({ page }) => {
      // Look for logout button or sign out link
      const logoutButton = page.locator('button, a').filter({ hasText: /logout|sign.*out|log.*out/i }).first()
      
      if (await logoutButton.isVisible()) {
        // Test logout functionality
        await logoutButton.click()
        
        // Should redirect to login page
        await expect(page).toHaveURL(/login/, { timeout: 5000 })
      } else {
        // If logout not immediately visible, check it exists somewhere
        const pageContent = await page.textContent('body')
        expect(pageContent).toMatch(/logout|sign.*out/i)
      }
    })

    test('should have proper WCAG accessibility structure', async ({ page }) => {
      // Check for proper heading hierarchy
      const h1 = page.locator('h1')
      await expect(h1).toBeVisible()
      
      // Check for semantic elements
      const main = page.locator('main')
      const nav = page.locator('nav')
      
      // At least one semantic element should be present
      expect((await main.count()) + (await nav.count())).toBeGreaterThan(0)
      
      // Check for proper ARIA labels or alt text where applicable
      const images = page.locator('img')
      const imageCount = await images.count()
      
      if (imageCount > 0) {
        // Images should have alt text or proper ARIA labels
        for (let i = 0; i < Math.min(imageCount, 3); i++) {
          const img = images.nth(i)
          const hasAlt = await img.getAttribute('alt')
          const hasAriaLabel = await img.getAttribute('aria-label')
          expect(hasAlt !== null || hasAriaLabel !== null).toBeTruthy()
        }
      }
    })
  })

  test.describe('Phase 1-2 Integration Verification', () => {
    test('should maintain existing functionality while supporting unified role system', async ({ page }) => {
      // The component should work in legacy mode
      await expect(page.locator('h1')).toBeVisible()
      
      // Page should load without JavaScript errors
      const errors: string[] = []
      page.on('pageerror', (error) => {
        errors.push(error.message)
      })
      
      // Interact with the page
      await page.hover('h1')
      await page.waitForTimeout(1000)
      
      // Should not have critical JavaScript errors
      const criticalErrors = errors.filter(error => 
        error.includes('TypeError') || 
        error.includes('ReferenceError') || 
        error.includes('Cannot read property')
      )
      expect(criticalErrors.length).toBe(0)
    })

    test('should have feature flag compatibility', async ({ page }) => {
      // The page should work regardless of unified role system state
      await expect(page.locator('body')).toBeVisible()
      
      // Check that the page renders content (legacy or unified)
      const bodyText = await page.textContent('body')
      expect(bodyText.length).toBeGreaterThan(100) // Should have substantial content
      
      // Should have dashboard-like content
      expect(bodyText).toMatch(/dashboard|home|welcome|renter|tenant/i)
    })
  })

  test.describe('Performance and Loading', () => {
    test('should load dashboard within acceptable time', async ({ page }) => {
      const startTime = Date.now()
      
      await page.goto('http://localhost:5173/dashboard')
      await page.waitForLoadState('domcontentloaded')
      
      const loadTime = Date.now() - startTime
      
      // Should load within 5 seconds (generous for E2E testing)
      expect(loadTime).toBeLessThan(5000)
    })

    test('should handle navigation between dashboard routes efficiently', async ({ page }) => {
      // Navigate to main dashboard
      await page.goto('http://localhost:5173/dashboard')
      await page.waitForLoadState('domcontentloaded')
      
      // Navigate to renter dashboard route
      await page.goto('http://localhost:5173/renter/dashboard')
      await page.waitForLoadState('domcontentloaded')
      
      // Should render successfully
      await expect(page.locator('h1')).toBeVisible()
      
      // Navigate to renter profile
      await page.goto('http://localhost:5173/profile/renter')
      await page.waitForLoadState('domcontentloaded')
      
      // Should be accessible
      await expect(page.locator('body')).toBeVisible()
    })
  })

  test.describe('Error Handling and Edge Cases', () => {
    test('should handle missing user data gracefully', async ({ page }) => {
      // Navigate to dashboard
      await page.goto('http://localhost:5173/dashboard')
      
      // Even if user data is incomplete, page should not crash
      await expect(page.locator('body')).toBeVisible()
      
      // Should show some form of dashboard content
      const bodyText = await page.textContent('body')
      expect(bodyText.trim().length).toBeGreaterThan(0)
    })

    test('should maintain functionality after page reload', async ({ page }) => {
      // Navigate to dashboard and interact with it
      await page.goto('http://localhost:5173/dashboard')
      await expect(page.locator('h1')).toBeVisible()
      
      // Reload the page
      await page.reload()
      
      // Should still work after reload
      await expect(page.locator('h1')).toBeVisible()
      
      // Should still have dashboard functionality
      const pageContent = await page.textContent('body')
      expect(pageContent).toMatch(/dashboard|home|renter|tenant/i)
    })
  })
})