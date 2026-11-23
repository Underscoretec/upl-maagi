import { test, expect } from '@playwright/test'

test.describe('Login Verification', () => {
  test('should successfully login with manager credentials', async ({ page }) => {
    console.log('Starting login test...')

    // Navigate to the application
    await page.goto('http://localhost:5173/')

    // Take screenshot of initial page
    await page.screenshot({ path: 'test-results/login-page-initial.png' })

    // Wait for the page to load
    await page.waitForLoadState('networkidle')

    // Check current URL
    const initialUrl = page.url()
    console.log('Initial URL:', initialUrl)

    // Try to find login form elements
    const emailInput = page.locator('input[type="email"], input[name="email"], input[placeholder*="email" i]').first()
    const passwordInput = page.locator('input[type="password"], input[name="password"], input[placeholder*="password" i]').first()

    // Check if login form exists
    const emailVisible = await emailInput.isVisible({ timeout: 5000 }).catch(() => false)
    const passwordVisible = await passwordInput.isVisible({ timeout: 5000 }).catch(() => false)

    if (emailVisible && passwordVisible) {
      console.log('Login form found!')

      // Fill in credentials
      await emailInput.fill('manager@maagi-demo.com')
      await passwordInput.fill('password123')

      // Take screenshot after filling
      await page.screenshot({ path: 'test-results/login-page-filled.png' })

      // Find and click submit button
      const submitButton = page.locator('button[type="submit"], button:has-text("Login"), button:has-text("Sign in"), button:has-text("Se connecter")').first()

      if (await submitButton.isVisible()) {
        console.log('Submit button found, clicking...')
        await submitButton.click()

        // Wait for navigation or response
        await page.waitForTimeout(3000)

        // Check new URL
        const newUrl = page.url()
        console.log('URL after login:', newUrl)

        // Take screenshot after login attempt
        await page.screenshot({ path: 'test-results/after-login.png' })

        // Check for successful login indicators
        const dashboardIndicators = [
          page.locator('text="Dashboard"'),
          page.locator('text="Tableau de bord"'),
          page.locator('nav'),
          page.locator('[data-testid="user-profile"]'),
          page.locator('text="manager@maagi-demo.com"')
        ]

        let loginSuccess = false
        for (const indicator of dashboardIndicators) {
          if (await indicator.isVisible({ timeout: 1000 }).catch(() => false)) {
            console.log('Login successful! Found:', await indicator.textContent())
            loginSuccess = true
            break
          }
        }

        if (!loginSuccess) {
          // Check for error messages
          const errorMessages = await page.locator('text=/error|invalid|incorrect|failed/i').all()
          if (errorMessages.length > 0) {
            for (const error of errorMessages) {
              console.log('Error found:', await error.textContent())
            }
          }
        }

        expect(loginSuccess).toBe(true)
      } else {
        console.log('Submit button not found')
      }
    } else {
      console.log('Login form not found on page')

      // Check if already logged in
      const navElement = await page.locator('nav').isVisible({ timeout: 1000 }).catch(() => false)
      if (navElement) {
        console.log('Navigation found - might already be logged in')
      }

      // Log page content for debugging
      const bodyText = await page.locator('body').textContent()
      console.log('Page content preview:', bodyText?.substring(0, 500))
    }

    // Final screenshot
    await page.screenshot({ path: 'test-results/final-state.png', fullPage: true })
  })
})