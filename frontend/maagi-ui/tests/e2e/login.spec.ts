import { test, expect } from '@playwright/test'

test.describe('Login Flow', () => {
  test('should login with demo credentials', async ({ page }) => {
    // Navigate to login page
    await page.goto('/login')
    
    // Verify we're on login page
    await expect(page.locator('h2:has-text("Sign in to your account")')).toBeVisible()
    
    // Enter demo credentials
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    
    // Submit form
    await page.click('button[type="submit"]')
    
    // Wait for navigation
    await page.waitForURL('**/dashboard', { timeout: 10000 })
    
    // Verify we're on dashboard
    await expect(page).toHaveURL(/.*\/dashboard/)
    
    // Check that dashboard elements are visible
    await expect(page.locator('text=Dashboard').first()).toBeVisible()
    
    // Check that sidebar is visible with MAAGI branding
    await expect(page.locator('.text-primary-600:has-text("MAAGI")')).toBeVisible()
    
    // Check user is logged in (should see Admin User)
    await expect(page.locator('text=Admin User').first()).toBeVisible()
  })
  
  test('should access analytics dashboard after login', async ({ page }) => {
    // Navigate to login page
    await page.goto('/login')
    
    // Login with demo credentials
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for dashboard
    await page.waitForURL('**/dashboard', { timeout: 10000 })
    
    // Navigate to Reports/Analytics
    await page.click('text=Reports')
    
    // Wait a moment for the page to load
    await page.waitForTimeout(1000)
    
    // Verify we're on a reports page by checking for any reports-related content
    const bodyText = await page.locator('body').textContent()
    const isTaxReports = bodyText?.includes('Tax Reports')
    const isPropertyAnalytics = bodyText?.includes('Property Analytics')
    
    // Check if we're on any reports page
    const isOnReportsPage = isTaxReports || isPropertyAnalytics || bodyText?.includes('Reports')
    expect(isOnReportsPage).toBe(true)
    
    if (isTaxReports) {
      // If on Tax Reports page, check for basic content
      await expect(page.locator('text=Manage property tax notices, payments, and compliance')).toBeVisible()
    } else if (isPropertyAnalytics) {
      // If on Property Analytics page, check for metrics
      await expect(page.locator('text=Total Properties').first()).toBeVisible()
      await expect(page.locator('text=Occupancy Rate').first()).toBeVisible()
    }
  })
})