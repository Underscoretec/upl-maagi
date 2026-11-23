/**
 * E2E Test: Setup Wizard Completion Flow
 * Tests the wizard completion for authenticated users
 */

import { test, expect } from '@playwright/test'

test.describe('Setup Wizard Completion', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to the application
    await page.goto('http://localhost:5173')
  })

  test('should complete wizard and redirect to dashboard for authenticated user', async ({ page }) => {
    // Step 1: Simulate user authentication (from magic link or previous login)
    // Store auth tokens in localStorage to simulate authenticated state
    await page.evaluate(() => {
      const mockUser = {
        id: 'test-user-id',
        email: 'test@example.com',
        firstName: 'Test',
        lastName: 'User',
        tenantId: 'test-tenant-id',
        roles: ['agency_admin'],
        primaryRole: 'Agency Administrator',
        uiProfile: 'AGENCY_DASHBOARD'
      }

      const mockToken = 'mock-jwt-token-12345'

      localStorage.setItem('maagi_access_token', mockToken)
      localStorage.setItem('token', mockToken)
      localStorage.setItem('maagi_user_data', JSON.stringify(mockUser))

      // Ensure NO magic link token in sessionStorage (post-login scenario)
      sessionStorage.removeItem('magic_link_token')
      sessionStorage.removeItem('magic_link_email')
    })

    // Step 2: Navigate to setup wizard
    await page.goto('http://localhost:5173/onboarding/setup')

    // Wait for the wizard to load
    await page.waitForSelector('h1:has-text("Setup Your Agency")', { timeout: 5000 })

    // Step 3: Fill out agency basics (Step 1)
    await page.fill('input#agencyName', 'Test Agency')
    await page.fill('input#firstName', 'John')
    await page.fill('input#lastName', 'Doe')

    // Click Next
    await page.click('button:has-text("Next")')

    // Wait for step 2 to load
    await page.waitForSelector('h2:has-text("Choose Your Plan")', { timeout: 3000 })

    // Step 4: Select subscription plan (Step 2)
    await page.click('button:has-text("Professional")')

    // Click Next
    await page.click('button:has-text("Next")')

    // Wait for step 3 to load
    await page.waitForSelector('h2:has-text("Tell Us About Your Team")', { timeout: 3000 })

    // Step 5: Select team size (Step 3)
    await page.click('input[type="radio"][value="2-10"]')

    // Step 6: Complete setup
    const completeButton = page.locator('button:has-text("Complete Setup")')
    await completeButton.click()

    // Step 7: Verify console logs show authenticated flow
    const consoleLogs: string[] = []
    page.on('console', msg => {
      if (msg.type() === 'log') {
        consoleLogs.push(msg.text())
      }
    })

    // Wait a moment for console logs
    await page.waitForTimeout(500)

    // Check that the authenticated flow was detected
    const hasAuthenticatedLog = consoleLogs.some(log =>
      log.includes('User already authenticated - redirecting to dashboard')
    )
    expect(hasAuthenticatedLog).toBeTruthy()

    // Step 8: Verify redirect to dashboard
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    // Verify we're on the dashboard
    const currentUrl = page.url()
    expect(currentUrl).toContain('/dashboard')

    // Step 9: Verify no error messages in console
    const hasTokenError = consoleLogs.some(log =>
      log.includes('Auth tokens missing from localStorage')
    )
    expect(hasTokenError).toBeFalsy()

    // Step 10: Verify auth state is still valid
    const authState = await page.evaluate(() => {
      return {
        hasToken: !!localStorage.getItem('maagi_access_token'),
        hasUser: !!localStorage.getItem('maagi_user_data')
      }
    })

    expect(authState.hasToken).toBeTruthy()
    expect(authState.hasUser).toBeTruthy()
  })

  test('should handle initial signup flow with magic link token', async ({ page }) => {
    // This test would verify the async signup flow
    // Skipping for now as it requires backend integration
    test.skip()
  })

  test('should show error if auth tokens are truly missing', async ({ page }) => {
    // Step 1: Clear all auth data
    await page.evaluate(() => {
      localStorage.clear()
      sessionStorage.clear()
    })

    // Step 2: Try to access wizard without authentication
    await page.goto('http://localhost:5173/onboarding/setup')

    // Step 3: Should be redirected to login or show auth error
    await page.waitForTimeout(2000)

    const currentUrl = page.url()
    // Should either redirect to login or stay on wizard with error
    const isOnLogin = currentUrl.includes('/login') || currentUrl.includes('/auth')
    const hasErrorMessage = await page.locator('text=Auth').count() > 0

    expect(isOnLogin || hasErrorMessage).toBeTruthy()
  })
})
