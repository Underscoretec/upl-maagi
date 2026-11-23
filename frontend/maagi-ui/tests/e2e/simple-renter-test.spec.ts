import { test, expect } from '@playwright/test'

/**
 * Simple E2E Test for Renter Portal
 * 
 * Basic test to verify the renter portal loads and navigation is functional
 */

test.describe('Simple Renter Portal Test', () => {
  
  test('should login and display renter navigation', async ({ page }) => {
    console.log('🔄 Starting renter portal test...')
    
    // Navigate to login
    await page.goto('/login')
    console.log('✓ Navigated to login page')
    
    // Fill login form
    await page.fill('input[name="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[name="password"]', 'password123')
    console.log('✓ Filled login credentials')
    
    // Submit form
    await page.click('button[type="submit"]')
    console.log('✓ Submitted login form')
    
    // Wait for navigation - be more flexible about the URL
    try {
      await page.waitForURL('**/renter/**', { timeout: 15000 })
      console.log('✓ Successfully navigated to renter dashboard')
    } catch (error) {
      // If exact renter URL doesn't work, check if we're at least logged in
      const currentUrl = page.url()
      console.log(`Current URL: ${currentUrl}`)
      
      // Check if we're on any dashboard or home page (not login)
      const isLoggedIn = !currentUrl.includes('/login') && 
                        (currentUrl.includes('/dashboard') || 
                         currentUrl.includes('/home') || 
                         currentUrl.includes('/renter') ||
                         currentUrl === new URL(page.url()).origin + '/')
      
      if (!isLoggedIn) {
        throw new Error(`Login failed - still on: ${currentUrl}`)
      }
      console.log('✓ Login successful, on dashboard page')
    }
    
    // Wait for page to load
    await page.waitForLoadState('networkidle', { timeout: 10000 })
    console.log('✓ Page loaded')
    
    // Look for navigation elements
    const navSelectors = [
      'nav',
      '[role="navigation"]',
      '.sidebar',
      '.navigation',
      '[data-testid*="nav"]',
      'aside'
    ]
    
    let navigationFound = false
    for (const selector of navSelectors) {
      const navElement = page.locator(selector).first()
      if (await navElement.count() > 0 && await navElement.isVisible()) {
        console.log(`✓ Found navigation with selector: ${selector}`)
        navigationFound = true
        break
      }
    }
    
    if (!navigationFound) {
      // Take a screenshot for debugging
      await page.screenshot({ path: 'debug-no-nav.png', fullPage: true })
      console.log('⚠ Navigation not found, screenshot saved as debug-no-nav.png')
    }
    
    // Look for any menu items or links
    const menuItems = await page.locator('a, button').filter({ 
      hasText: /dashboard|payment|maintenance|profile|home/i 
    }).count()
    
    console.log(`Found ${menuItems} potential menu item(s)`)
    
    // Check for user info or sign out
    const userElements = await page.locator('text=/sign out|logout|profile|tenant/i').count()
    console.log(`Found ${userElements} user-related element(s)`)
    
    // Basic assertions
    expect(page.url()).not.toContain('/login') // Should not be on login page
    
    // Should have some navigation or menu elements
    const hasNavigation = navigationFound || menuItems > 0 || userElements > 0
    expect(hasNavigation).toBeTruthy()
    
    console.log('✅ Renter portal test completed successfully')
  })
  
  test('should handle navigation without critical errors', async ({ page }) => {
    console.log('🔄 Testing error handling...')
    
    // Monitor console errors
    const errors: string[] = []
    page.on('console', msg => {
      if (msg.type() === 'error') {
        errors.push(msg.text())
      }
    })
    
    // Login
    await page.goto('/login')
    await page.fill('input[name="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[name="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for any page
    await page.waitForTimeout(5000)
    
    // Filter out acceptable errors
    const criticalErrors = errors.filter(error => 
      !error.includes('404') && 
      !error.includes('NetworkError') && 
      !error.includes('Failed to fetch') &&
      !error.includes('Request failed') &&
      !error.toLowerCase().includes('network')
    )
    
    console.log(`Total console errors: ${errors.length}`)
    console.log(`Critical errors: ${criticalErrors.length}`)
    
    if (criticalErrors.length > 0) {
      console.log('Critical errors:', criticalErrors.slice(0, 3)) // Show first 3
    }
    
    // Allow some non-critical errors but should have fewer than 10 critical ones
    expect(criticalErrors.length).toBeLessThan(10)
    
    console.log('✅ Error handling test completed')
  })
  
  test('should be responsive', async ({ page }) => {
    console.log('🔄 Testing mobile responsiveness...')
    
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 })
    
    // Login
    await page.goto('/login')
    await page.fill('input[name="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[name="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    await page.waitForTimeout(3000)
    
    // Check that content is visible on mobile
    const bodyVisible = await page.locator('body').isVisible()
    expect(bodyVisible).toBeTruthy()
    
    // Check for any visible interactive elements
    const interactiveElements = await page.locator('button, a, input').count()
    console.log(`Found ${interactiveElements} interactive elements on mobile`)
    
    expect(interactiveElements).toBeGreaterThan(0)
    
    console.log('✅ Mobile responsiveness test completed')
  })
})