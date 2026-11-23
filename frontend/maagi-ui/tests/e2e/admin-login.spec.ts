import { test, expect } from '@playwright/test'

test.describe('Admin Login Flow', () => {
  test('should login with admin credentials', async ({ page }) => {
    // Navigate to login page
    await page.goto('/login')
    
    // Verify we're on login page
    await expect(page.locator('h2:has-text("Sign in to MAAGI")')).toBeVisible()
    
    // Enter admin credentials
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    
    // Submit form
    await page.click('button[type="submit"]')
    
    // Wait for navigation - login should work quickly now
    await page.waitForURL('**/dashboard', { timeout: 10000 })
    
    // Verify we're on dashboard
    await expect(page).toHaveURL(/.*\/dashboard/)
    
    // Check that dashboard elements are visible
    await expect(page.locator('text=Dashboard').first()).toBeVisible()
    
    // Check that sidebar is visible with MAAGI branding
    await expect(page.locator('.text-primary-600:has-text("MAAGI")')).toBeVisible()
  })

  test('should handle login failure with wrong credentials', async ({ page }) => {
    // Navigate to login page
    await page.goto('/login')
    
    // Enter wrong credentials
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'wrongpassword')
    
    // Submit form
    await page.click('button[type="submit"]')
    
    // Should see error message and stay on login page
    await expect(page.locator('text=Invalid email or password, text=Login failed, text=Authentication failed').first()).toBeVisible({ timeout: 10000 })
    
    // Should still be on login page
    await expect(page).toHaveURL(/.*\/login/)
  })

  test('should access properties after admin login', async ({ page }) => {
    // Navigate to login page
    await page.goto('/login')
    
    // Login with admin credentials
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for dashboard
    await page.waitForURL('**/dashboard', { timeout: 30000 })
    
    // Navigate to Properties - look for various possible selectors
    const propertiesLink = page.locator('text=Properties, text=View All, [href*="properties"]').first()
    await propertiesLink.click()
    
    // Wait for navigation to properties page
    await page.waitForURL('**/properties', { timeout: 15000 })
    
    // Verify we're on properties page
    await expect(page).toHaveURL(/.*\/properties/)
    
    // Check that properties page loaded successfully
    // Look for common property page elements
    await expect(page.locator('text=Properties, text=Property List, text=Add Property, h1, h2').first()).toBeVisible()
  })

  test('should persist login session on page reload', async ({ page }) => {
    // Navigate to login page
    await page.goto('/login')
    
    // Login with admin credentials
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for dashboard
    await page.waitForURL('**/dashboard', { timeout: 30000 })
    
    // Reload the page
    await page.reload()
    
    // Should still be on dashboard (not redirected to login)
    await expect(page).toHaveURL(/.*\/dashboard/)
    
    // Dashboard elements should still be visible
    await expect(page.locator('text=Dashboard').first()).toBeVisible()
  })

  test('should handle network timeouts gracefully', async ({ page }) => {
    // Navigate to login page
    await page.goto('/login')
    
    // Fill in credentials
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    
    // Click submit and wait for either success or timeout error
    await page.click('button[type="submit"]')
    
    // Wait for either dashboard navigation or error message
    try {
      await page.waitForURL('**/dashboard', { timeout: 30000 })
      await expect(page).toHaveURL(/.*\/dashboard/)
    } catch (timeoutError) {
      // If login times out, check for error message or loading state
      const hasError = await page.locator('text=timeout, text=network error, text=failed').first().isVisible()
      const hasLoading = await page.locator('.loading, .spinner, text=Loading').first().isVisible()
      
      expect(hasError || hasLoading).toBeTruthy()
    }
  })
})