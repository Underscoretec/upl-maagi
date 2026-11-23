/**
 * E2E Test: Agency Onboarding Wizard Auto-Login Functionality
 *
 * This test validates that users completing the agency onboarding wizard
 * are automatically logged in and redirected to the dashboard WITHOUT
 * being sent to the login page.
 *
 * Test Flow:
 * 1. Navigate to setup wizard
 * 2. Complete all wizard steps (agency basics, plan, team size)
 * 3. Submit wizard completion
 * 4. Wait for backend provisioning (SSE/polling)
 * 5. Verify auth tokens are stored in localStorage
 * 6. Verify redirect to /dashboard (NOT /login)
 * 7. Verify user is authenticated and can access protected routes
 *
 * This test addresses the bug where users were redirected to /login
 * after completing wizard signup instead of being auto-logged in.
 */

import { test, expect, Page } from '@playwright/test'

// Test configuration
const TEST_TIMEOUT = 60000 // 60 seconds for full flow
const WIZARD_ID = Date.now().toString() // Unique wizard run ID
const TEST_EMAIL = `test-wizard-${WIZARD_ID}@maagi-e2e.com`
const TEST_AGENCY_NAME = `E2E Test Agency ${WIZARD_ID}`
const TEST_FIRST_NAME = 'John'
const TEST_LAST_NAME = 'Doe'

/**
 * Helper: Wait for and verify localStorage tokens
 */
async function waitForAuthTokens(page: Page, timeout = 10000): Promise<boolean> {
  const startTime = Date.now()

  while (Date.now() - startTime < timeout) {
    const accessToken = await page.evaluate(() => localStorage.getItem('maagi_access_token'))
    const userData = await page.evaluate(() => localStorage.getItem('maagi_user_data'))

    if (accessToken && userData) {
      console.log('✅ Auth tokens found in localStorage')
      return true
    }

    await page.waitForTimeout(500)
  }

  console.error('❌ Auth tokens NOT found in localStorage after timeout')
  return false
}

/**
 * Helper: Get console logs from page
 */
function setupConsoleLogging(page: Page) {
  page.on('console', msg => {
    const type = msg.type()
    const text = msg.text()

    // Log important console messages
    if (text.includes('🎯') || text.includes('✅') || text.includes('❌')) {
      console.log(`[Browser ${type}] ${text}`)
    }
  })
}

/**
 * Helper: Mock SSE endpoint for wizard completion
 * This ensures the test works even if backend is slow/unavailable
 */
async function mockWizardCompletion(page: Page) {
  await page.route('**/api/v1/auth/wizard-status/**', async (route) => {
    const mockResponse = {
      success: true,
      message: 'Account setup completed successfully',
      data: {
        status: 'completed',
        progress: 100,
        access_token: 'mock-access-token-' + Date.now(),
        refresh_token: 'mock-refresh-token-' + Date.now(),
        expires_in: 3600,
        user: {
          id: 'mock-user-id-' + WIZARD_ID,
          email: TEST_EMAIL,
          first_name: TEST_FIRST_NAME,
          last_name: TEST_LAST_NAME,
          status: 'active',
          tenant_id: 'mock-tenant-id-' + WIZARD_ID,
          primary_role: 'Agency Administrator',
          roles: [{
            id: 'mock-role-id',
            name: 'Agency Administrator',
            slug: 'agency_administrator',
            ui_profile: 'agency_dashboard',
            category: 'agency',
            permissions: ['properties:*', 'users:*', 'financial:*']
          }]
        }
      }
    }

    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(mockResponse)
    })
  })
}

test.describe('Agency Wizard Auto-Login', () => {
  test.setTimeout(TEST_TIMEOUT)

  test.beforeEach(async ({ page }) => {
    // Setup console logging to capture debug messages
    setupConsoleLogging(page)

    // Mock wizard completion endpoint for reliable testing
    await mockWizardCompletion(page)
  })

  test('should auto-login user after wizard completion and redirect to dashboard', async ({ page }) => {
    console.log('🧪 Starting auto-login test with email:', TEST_EMAIL)

    // Step 1: Navigate to setup wizard
    await test.step('Navigate to setup wizard', async () => {
      await page.goto('/onboarding/setup')
      await expect(page).toHaveURL('/onboarding/setup')
      console.log('✅ Navigated to setup wizard')
    })

    // Step 2: Complete Agency Basics
    await test.step('Complete Agency Basics step', async () => {
      await expect(page.getByText(/Agency Basics|Setup Wizard/i)).toBeVisible({ timeout: 10000 })

      await page.getByLabel(/Agency Name/i).fill(TEST_AGENCY_NAME)
      await page.getByLabel(/First Name/i).fill(TEST_FIRST_NAME)
      await page.getByLabel(/Last Name/i).fill(TEST_LAST_NAME)

      console.log('✅ Filled agency basics form')

      const nextButton = page.getByRole('button', { name: /Next/i })
      await expect(nextButton).toBeEnabled()
      await nextButton.click()

      // Verify we didn't get redirected to login
      await page.waitForTimeout(1000)
      await expect(page).toHaveURL('/onboarding/setup')
      console.log('✅ Moved to plan selection (no redirect to login)')
    })

    // Step 3: Select Plan
    await test.step('Select subscription plan', async () => {
      await expect(page.getByText(/Select Your Plan|Plan Selection/i)).toBeVisible({ timeout: 5000 })

      // Click Professional plan
      const professionalButton = page.locator('button').filter({ hasText: /Professional/i }).first()
      await professionalButton.click()

      console.log('✅ Selected Professional plan')

      const nextButton = page.getByRole('button', { name: /Next/i })
      await expect(nextButton).toBeEnabled()
      await nextButton.click()

      await page.waitForTimeout(1000)
      await expect(page).toHaveURL('/onboarding/setup')
      console.log('✅ Moved to team size (no redirect to login)')
    })

    // Step 4: Select Team Size
    await test.step('Select team size', async () => {
      await expect(page.getByText(/Team Size|How many people/i)).toBeVisible({ timeout: 5000 })

      // Select Solo option
      const soloOption = page.locator('label').filter({ hasText: /Solo|just me/i }).first()
      await soloOption.click()

      console.log('✅ Selected team size')
    })

    // Step 5: Complete Wizard and Monitor Auto-Login
    await test.step('Complete wizard and verify auto-login', async () => {
      // Look for Complete/Get Started button
      const completeButton = page.getByRole('button', { name: /Complete Setup|Get Started/i })
      await expect(completeButton).toBeVisible({ timeout: 5000 })
      await expect(completeButton).toBeEnabled()

      console.log('🎯 Clicking Complete Setup button...')
      await completeButton.click()

      // Wait for provisioning status to appear
      console.log('⏳ Waiting for provisioning to complete...')

      // Give provisioning time to complete (max 20 seconds)
      await page.waitForTimeout(2000)

      // Check for provisioning progress indicators
      const provisioningText = page.getByText(/provisioning|creating|setting up/i)
      if (await provisioningText.isVisible().catch(() => false)) {
        console.log('⏳ Provisioning in progress, waiting...')
        await page.waitForTimeout(5000) // Wait longer for provisioning
      }

      // CRITICAL: Wait for auth tokens to be stored in localStorage
      console.log('🔍 Checking for auth tokens in localStorage...')
      const hasTokens = await waitForAuthTokens(page, 15000)
      expect(hasTokens).toBe(true)

      // Verify tokens are actually stored
      const accessToken = await page.evaluate(() => localStorage.getItem('maagi_access_token'))
      const userData = await page.evaluate(() => localStorage.getItem('maagi_user_data'))

      expect(accessToken).toBeTruthy()
      expect(userData).toBeTruthy()
      console.log('✅ Auth tokens stored in localStorage:', {
        hasAccessToken: !!accessToken,
        hasUserData: !!userData,
        tokenPrefix: accessToken?.substring(0, 20)
      })

      // CRITICAL: Verify redirect to dashboard (NOT login)
      console.log('🔍 Checking final redirect destination...')

      // Wait for navigation to complete (max 10 seconds)
      await page.waitForURL(url => {
        const path = new URL(url).pathname
        return path === '/dashboard' || path.startsWith('/agency') || path.startsWith('/system')
      }, { timeout: 10000 })

      // Verify we are NOT on login page
      const currentURL = page.url()
      expect(currentURL).not.toContain('/login')
      console.log('✅ Successfully redirected to:', currentURL)

      // Verify we are on an authenticated route
      expect(['/dashboard', '/agency', '/system'].some(route =>
        currentURL.includes(route)
      )).toBe(true)
    })

    // Step 6: Verify User is Authenticated
    await test.step('Verify user can access protected routes', async () => {
      // Try to navigate to a protected route
      await page.goto('/users')

      // Wait for navigation
      await page.waitForLoadState('networkidle')

      // Verify we DIDN'T get redirected to login
      const url = page.url()
      expect(url).not.toContain('/login')
      console.log('✅ Can access protected route /users without redirect to login')

      // Navigate to dashboard
      await page.goto('/dashboard')
      await page.waitForLoadState('networkidle')

      // Verify dashboard loads (not login page)
      expect(page.url()).not.toContain('/login')
      console.log('✅ Dashboard loads successfully (authenticated)')
    })

    // Step 7: Verify Auth State in Browser Console
    await test.step('Verify auth state via browser console', async () => {
      const authState = await page.evaluate(() => {
        return {
          hasAccessToken: !!localStorage.getItem('maagi_access_token'),
          hasRefreshToken: !!localStorage.getItem('maagi_refresh_token'),
          hasUserData: !!localStorage.getItem('maagi_user_data'),
          legacyToken: !!localStorage.getItem('token')
        }
      })

      console.log('🔍 Final auth state:', authState)

      expect(authState.hasAccessToken).toBe(true)
      expect(authState.hasUserData).toBe(true)
      console.log('✅ All auth checks passed!')
    })
  })

  test('should display console logs during auth initialization', async ({ page }) => {
    const consoleLogs: string[] = []

    page.on('console', msg => {
      const text = msg.text()
      if (text.includes('initializeFromWizardSignup') ||
          text.includes('Auth store initialized') ||
          text.includes('Wizard complete')) {
        consoleLogs.push(text)
      }
    })

    await page.goto('/onboarding/setup')

    // Complete wizard quickly
    await page.getByLabel(/Agency Name/i).fill(TEST_AGENCY_NAME)
    await page.getByLabel(/First Name/i).fill(TEST_FIRST_NAME)
    await page.getByLabel(/Last Name/i).fill(TEST_LAST_NAME)
    await page.getByRole('button', { name: /Next/i }).click()

    await page.waitForTimeout(1000)

    const professionalButton = page.locator('button').filter({ hasText: /Professional/i }).first()
    await professionalButton.click()
    await page.getByRole('button', { name: /Next/i }).click()

    await page.waitForTimeout(1000)

    const soloOption = page.locator('label').filter({ hasText: /Solo|just me/i }).first()
    await soloOption.click()

    const completeButton = page.getByRole('button', { name: /Complete Setup|Get Started/i })
    await completeButton.click()

    // Wait for logs to appear
    await page.waitForTimeout(5000)

    // Verify expected console logs appeared
    console.log('📝 Console logs captured:', consoleLogs)

    // Should have at least one log from our auth initialization
    expect(consoleLogs.length).toBeGreaterThan(0)
  })

  test('should handle slow provisioning gracefully', async ({ page }) => {
    // Override mock to simulate slow provisioning
    await page.route('**/api/v1/auth/wizard-status/**', async (route, request) => {
      // First few calls return "processing"
      const url = request.url()
      const callCount = await page.evaluate(() => {
        const count = parseInt(sessionStorage.getItem('wizard_call_count') || '0')
        sessionStorage.setItem('wizard_call_count', (count + 1).toString())
        return count
      })

      if (callCount < 3) {
        // Still processing
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            success: true,
            data: {
              status: 'processing',
              progress: 50 + (callCount * 10),
              message: 'Setting up your account...'
            }
          })
        })
      } else {
        // Complete
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            success: true,
            message: 'Account setup completed successfully',
            data: {
              status: 'completed',
              progress: 100,
              access_token: 'mock-access-token-slow',
              refresh_token: 'mock-refresh-token-slow',
              expires_in: 3600,
              user: {
                id: 'mock-user-slow',
                email: TEST_EMAIL,
                first_name: TEST_FIRST_NAME,
                last_name: TEST_LAST_NAME,
                status: 'active',
                tenant_id: 'mock-tenant-slow',
                primary_role: 'Agency Administrator',
                roles: [{
                  id: 'role-1',
                  name: 'Agency Administrator',
                  slug: 'agency_administrator',
                  ui_profile: 'agency_dashboard',
                  category: 'agency'
                }]
              }
            }
          })
        })
      }
    })

    await page.goto('/onboarding/setup')

    // Complete wizard
    await page.getByLabel(/Agency Name/i).fill(TEST_AGENCY_NAME)
    await page.getByLabel(/First Name/i).fill(TEST_FIRST_NAME)
    await page.getByLabel(/Last Name/i).fill(TEST_LAST_NAME)
    await page.getByRole('button', { name: /Next/i }).click()
    await page.waitForTimeout(1000)

    const professionalButton = page.locator('button').filter({ hasText: /Professional/i }).first()
    await professionalButton.click()
    await page.getByRole('button', { name: /Next/i }).click()
    await page.waitForTimeout(1000)

    const soloOption = page.locator('label').filter({ hasText: /Solo|just me/i }).first()
    await soloOption.click()

    const completeButton = page.getByRole('button', { name: /Complete Setup|Get Started/i })
    await completeButton.click()

    // Should see provisioning progress
    await expect(page.getByText(/provisioning|setting up|processing/i)).toBeVisible({ timeout: 5000 })
    console.log('✅ Provisioning progress indicator visible')

    // Wait for completion
    const hasTokens = await waitForAuthTokens(page, 20000)
    expect(hasTokens).toBe(true)

    // Should redirect to dashboard
    await page.waitForURL(url => !url.includes('/login'), { timeout: 10000 })
    expect(page.url()).not.toContain('/login')
    console.log('✅ Successfully handled slow provisioning and auto-logged in')
  })
})
