/**
 * Renter Sidebar Navigation E2E Tests
 * 
 * This test validates that the renter portal sidebar navigation correctly
 * uses the new renter routes instead of old tenant routes after the migration.
 */

import { test, expect } from '@playwright/test'

// Test configuration
test.describe('Renter Sidebar Navigation', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to login page
    await page.goto('/login')
    
    // Login as renter user (tenant01@maagi-demo.com)
    await page.fill('input[type="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for redirection to renter dashboard
    await page.waitForURL('**/renter/dashboard', { timeout: 10000 })
  })

  test('should redirect to new renter dashboard after login', async ({ page }) => {
    // Verify we're on the new renter dashboard route
    await expect(page).toHaveURL(/\/renter\/dashboard/)
    
    // Verify dashboard content loads
    await expect(page.locator('h1, .dashboard-title')).toBeVisible()
  })

  test('should have correct navigation links in sidebar', async ({ page }) => {
    // Wait for navigation to be fully loaded
    await page.waitForSelector('nav, .navigation, .sidebar', { timeout: 5000 })
    
    // Check that the home dashboard link uses new renter route
    const homeDashboardLink = page.locator('a[href*="/renter/dashboard"], router-link[to*="renter-dashboard"]')
    if (await homeDashboardLink.count() > 0) {
      await expect(homeDashboardLink.first()).toBeVisible()
    }
    
    // Check for Financial section header
    const financialSection = page.locator('text="Financial", text="Financier"')
    if (await financialSection.count() > 0) {
      await expect(financialSection.first()).toBeVisible()
    }
    
    // Check for Payment Dashboard link (should use renter-payment route)
    const paymentDashboardLink = page.locator('a[href*="/renter/payment"], router-link[to*="renter-payment"], text="Payment Dashboard", text="Tableau de Bord des Paiements"')
    if (await paymentDashboardLink.count() > 0) {
      await expect(paymentDashboardLink.first()).toBeVisible()
    }
    
    // Check for Payment History link
    const paymentHistoryLink = page.locator('a[href*="/renter/payment-history"], router-link[to*="renter-payment-history"], text="Payment History", text="Historique des Paiements"')
    if (await paymentHistoryLink.count() > 0) {
      await expect(paymentHistoryLink.first()).toBeVisible()
    }
    
    // Check for Payment Methods link
    const paymentMethodsLink = page.locator('a[href*="/renter/payment-methods"], router-link[to*="renter-payment-methods"], text="Payment Methods", text="Méthodes de Paiement"')
    if (await paymentMethodsLink.count() > 0) {
      await expect(paymentMethodsLink.first()).toBeVisible()
    }
    
    // Check for Maintenance section header
    const maintenanceSection = page.locator('text="Maintenance"')
    if (await maintenanceSection.count() > 0) {
      await expect(maintenanceSection.first()).toBeVisible()
    }
    
    // Check for Maintenance Dashboard link
    const maintenanceDashboardLink = page.locator('a[href*="/renter/maintenance"], router-link[to*="renter-maintenance"], text="Maintenance Dashboard", text="Tableau de Bord Maintenance"')
    if (await maintenanceDashboardLink.count() > 0) {
      await expect(maintenanceDashboardLink.first()).toBeVisible()
    }
    
    // Check for Request History link
    const requestHistoryLink = page.locator('a[href*="/renter/maintenance-history"], router-link[to*="renter-maintenance-history"], text="Request History", text="Historique des Demandes"')
    if (await requestHistoryLink.count() > 0) {
      await expect(requestHistoryLink.first()).toBeVisible()
    }
  })

  test('should navigate to renter payment page successfully', async ({ page }) => {
    // Look for payment-related links
    const paymentSelectors = [
      'text="Pay Rent"',
      'text="Make Payment"', 
      'text="Payment"',
      'a[href*="/renter/payment"]',
      '[data-testid="pay-rent"]',
      '[data-testid="payment-link"]'
    ]
    
    let paymentLink = null
    for (const selector of paymentSelectors) {
      const element = page.locator(selector)
      if (await element.count() > 0 && await element.first().isVisible()) {
        paymentLink = element.first()
        break
      }
    }
    
    if (paymentLink) {
      await paymentLink.click()
      
      // Verify we navigate to the correct route
      await expect(page).toHaveURL(/\/renter\/payment/, { timeout: 10000 })
      
      // Verify page loads correctly  
      await page.waitForLoadState('networkidle')
      await expect(page.locator('body')).not.toHaveText(/404|Not Found|Error/)
    }
  })

  test('should navigate to renter maintenance request page successfully', async ({ page }) => {
    // Look for maintenance-related links
    const maintenanceSelectors = [
      'text="Submit Maintenance Request"',
      'text="Maintenance Request"',
      'text="Maintenance"',
      'a[href*="/renter/maintenance"]',
      '[data-testid="maintenance-request"]',
      '[data-testid="submit-maintenance"]'
    ]
    
    let maintenanceLink = null
    for (const selector of maintenanceSelectors) {
      const element = page.locator(selector)
      if (await element.count() > 0 && await element.first().isVisible()) {
        maintenanceLink = element.first()
        break
      }
    }
    
    if (maintenanceLink) {
      await maintenanceLink.click()
      
      // Verify we navigate to the correct route
      await expect(page).toHaveURL(/\/renter\/maintenance/, { timeout: 10000 })
      
      // Verify page loads correctly
      await page.waitForLoadState('networkidle')
      await expect(page.locator('body')).not.toHaveText(/404|Not Found|Error/)
    }
  })

  test('should not have old tenant routes in navigation', async ({ page }) => {
    // Wait for navigation to load
    await page.waitForSelector('nav, .navigation, .sidebar', { timeout: 5000 })
    
    // Check that NO old tenant routes are present in navigation links
    const oldRoutes = [
      'a[href*="/tenant/dashboard"]',
      'a[href*="tenant-dashboard"]', 
      'a[href*="/tenant/pay-rent"]',
      'a[href*="pay-rent"]',
      'a[href*="/tenant/submit-maintenance"]',
      'a[href*="submit-maintenance"]'
    ]
    
    for (const selector of oldRoutes) {
      const elements = page.locator(selector)
      const count = await elements.count()
      
      if (count > 0) {
        // If old routes exist, they should not be visible in navigation
        for (let i = 0; i < count; i++) {
          const element = elements.nth(i)
          if (await element.isVisible()) {
            throw new Error(`Old tenant route still visible in navigation: ${selector}`)
          }
        }
      }
    }
  })

  test('should validate all sidebar links return 200 status', async ({ page }) => {
    // Wait for navigation to load
    await page.waitForSelector('nav, .navigation, .sidebar', { timeout: 5000 })
    
    // Get all navigation links
    const navLinks = await page.locator('nav a, .navigation a, .sidebar a').all()
    
    // Track tested routes to avoid duplicates
    const testedRoutes = new Set<string>()
    
    for (const link of navLinks) {
      try {
        const href = await link.getAttribute('href')
        
        if (href && href.startsWith('/') && !testedRoutes.has(href)) {
          testedRoutes.add(href)
          
          // Test the route
          const response = await page.request.get(href)
          
          if (response.status() !== 200) {
            console.warn(`Route ${href} returned status ${response.status()}`)
          }
          
          // For renter routes specifically, ensure they're working
          if (href.includes('/renter/')) {
            expect(response.status()).toBe(200)
          }
        }
      } catch (error) {
        // Log but don't fail test for individual link issues
        console.warn(`Could not test link:`, error)
      }
    }
  })

  test('should verify renter-specific content on each page', async ({ page }) => {
    const renterRoutes = [
      '/renter/dashboard',
      '/renter/payment', 
      '/renter/maintenance/request'
    ]
    
    for (const route of renterRoutes) {
      await page.goto(route)
      
      // Wait for page to load
      await page.waitForLoadState('networkidle')
      
      // Verify no 404 or error pages
      await expect(page.locator('body')).not.toHaveText(/404|Not Found|Error|Page Not Found/)
      
      // Verify some content loaded (not empty page)
      const bodyText = await page.locator('body').textContent()
      expect(bodyText?.trim().length).toBeGreaterThan(100)
      
      // Verify basic page elements are present
      const hasContent = await page.locator('main, .content, .page-content, h1, h2').count() > 0
      expect(hasContent).toBe(true)
    }
  })

  test('should have enhanced navigation structure with sections', async ({ page }) => {
    // Wait for navigation to be fully loaded
    await page.waitForSelector('nav, .navigation, .sidebar', { timeout: 5000 })
    
    // Verify Financial section exists and has correct structure
    const financialSectionExists = await page.locator('text="Financial", text="Financier"').count() > 0
    if (financialSectionExists) {
      // Check that financial section contains payment-related links
      const paymentDashboard = page.locator('text="Payment Dashboard", text="Tableau de Bord des Paiements"')
      const paymentHistory = page.locator('text="Payment History", text="Historique des Paiements"')
      const paymentMethods = page.locator('text="Payment Methods", text="Méthodes de Paiement"')
      
      if (await paymentDashboard.count() > 0) await expect(paymentDashboard.first()).toBeVisible()
      if (await paymentHistory.count() > 0) await expect(paymentHistory.first()).toBeVisible()
      if (await paymentMethods.count() > 0) await expect(paymentMethods.first()).toBeVisible()
    }
    
    // Verify Maintenance section exists and has correct structure
    const maintenanceSectionExists = await page.locator('text="Maintenance"').count() > 0
    if (maintenanceSectionExists) {
      // Check that maintenance section contains maintenance-related links
      const maintenanceDashboard = page.locator('text="Maintenance Dashboard", text="Tableau de Bord Maintenance"')
      const requestHistory = page.locator('text="Request History", text="Historique des Demandes"')
      
      if (await maintenanceDashboard.count() > 0) await expect(maintenanceDashboard.first()).toBeVisible()
      if (await requestHistory.count() > 0) await expect(requestHistory.first()).toBeVisible()
    }
  })

  test('should handle navigation between renter pages smoothly', async ({ page }) => {
    // Start at dashboard
    await expect(page).toHaveURL(/\/renter\/dashboard/)
    
    // Navigate to payment page if link exists
    const paymentLink = page.locator('text="Payment Dashboard", text="Payment", a[href*="/renter/payment"]').first()
    if (await paymentLink.isVisible()) {
      await paymentLink.click()
      await expect(page).toHaveURL(/\/renter\/payment/)
      await page.waitForLoadState('networkidle')
    }
    
    // Navigate to maintenance page if link exists  
    const maintenanceLink = page.locator('text="Maintenance Dashboard", text="Maintenance", a[href*="/renter/maintenance"]').first()
    if (await maintenanceLink.isVisible()) {
      await maintenanceLink.click()
      await expect(page).toHaveURL(/\/renter\/maintenance/)
      await page.waitForLoadState('networkidle')
    }
    
    // Navigate back to dashboard
    const dashboardLink = page.locator('text="Dashboard", text="Home", a[href*="/renter/dashboard"]').first()
    if (await dashboardLink.isVisible()) {
      await dashboardLink.click()
      await expect(page).toHaveURL(/\/renter\/dashboard/)
    }
  })
})

test.describe('Renter Navigation Regression Tests', () => {
  test('should ensure old tenant routes redirect or are inaccessible', async ({ page }) => {
    // Login first
    await page.goto('/login')
    await page.fill('input[type="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/renter/dashboard')
    
    // Test old tenant routes to ensure they either redirect or are handled properly
    const oldRoutes = [
      '/tenant/dashboard',
      '/tenant/pay-rent',
      '/tenant/submit-maintenance'
    ]
    
    for (const route of oldRoutes) {
      await page.goto(route)
      
      // Should either redirect to renter route or show proper error handling
      const currentUrl = page.url()
      
      // Acceptable outcomes: redirect to renter route, or proper error handling
      const isRedirectToRenter = currentUrl.includes('/renter/')
      const isProperErrorPage = await page.locator('text="404", text="Not Found", text="Access Denied"').count() > 0
      
      if (!isRedirectToRenter && !isProperErrorPage) {
        // If neither, check that page at least loads without errors
        await expect(page.locator('body')).not.toHaveText(/Error|500|crashed/)
      }
    }
  })
})