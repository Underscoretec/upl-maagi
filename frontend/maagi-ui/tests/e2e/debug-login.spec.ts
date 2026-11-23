import { test, expect } from '@playwright/test'

test.describe('Debug Admin Login', () => {
  test('debug admin login process', async ({ page }) => {
    // Enable logging
    page.on('console', msg => console.log('BROWSER:', msg.text()))
    page.on('response', response => {
      if (response.url().includes('/auth/login')) {
        console.log('LOGIN RESPONSE:', response.status(), response.statusText())
      }
    })
    page.on('requestfailed', request => {
      console.log('REQUEST FAILED:', request.url(), request.failure()?.errorText)
    })

    // Navigate to login page
    await page.goto('/login')
    
    // Wait for page to load
    await expect(page.locator('h2:has-text("Sign in to MAAGI")')).toBeVisible()
    
    // Enter admin credentials
    console.log('Entering admin credentials...')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    
    // Take screenshot before submitting
    await page.screenshot({ path: 'test-results/before-login.png', fullPage: true })
    
    // Submit form
    console.log('Submitting login form...')
    await page.click('button[type="submit"]')
    
    // Wait a bit and take screenshot
    await page.waitForTimeout(5000)
    await page.screenshot({ path: 'test-results/after-login-attempt.png', fullPage: true })
    
    // Check current URL
    console.log('Current URL after login attempt:', page.url())
    
    // Look for any error messages
    const errorElements = await page.locator('text*=error, text*=failed, text*=invalid, [role="alert"], .error, .alert-error').all()
    for (const element of errorElements) {
      const text = await element.textContent()
      console.log('Error element found:', text)
    }
    
    // Check if we're still on login page or moved to dashboard
    if (page.url().includes('/login')) {
      console.log('Still on login page - login failed')
      // Look for loading states
      const isLoading = await page.locator('.loading, .spinner, button:disabled').count()
      console.log('Loading elements found:', isLoading)
    } else {
      console.log('Navigated away from login page - login may have succeeded')
    }
    
    // Wait longer to see if navigation happens
    await page.waitForTimeout(10000)
    console.log('Final URL:', page.url())
    await page.screenshot({ path: 'test-results/final-state.png', fullPage: true })
  })
})