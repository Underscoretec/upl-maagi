/**
 * E2E Test: Magic Link Auto-Login for Existing Users
 *
 * Tests that existing users who click a magic link are automatically logged in
 * and redirected to the dashboard WITHOUT being sent to the login page.
 *
 * This test verifies the fix for the auto-login issue where users were being
 * redirected to /login?redirect=/dashboard after successful verification.
 */

import { test, expect } from '@playwright/test'

// Test data - using existing test users from the system
const existingUsers = [
  {
    email: 'admin@maagi-demo.com',
    password: 'password123',
    expectedDashboard: '/dashboard',
    role: 'Platform Administrator'
  },
  {
    email: 'agency@maagi-demo.com',
    password: 'password123',
    expectedDashboard: '/dashboard',
    role: 'Agency Manager'
  }
]

const apiBaseUrl = 'http://localhost:8080/api/v1'

test.describe('Magic Link Auto-Login for Existing Users', () => {
  test.beforeEach(async ({ page }) => {
    // Clear any existing authentication state
    await page.context().clearCookies()
    await page.evaluate(() => {
      localStorage.clear()
      sessionStorage.clear()
    })
  })

  for (const user of existingUsers) {
    test(`should auto-login existing user (${user.email}) via magic link`, async ({ page, request }) => {
      let magicLinkToken: string

      // Step 1: Request magic link for existing user
      await test.step('Request magic link via API', async () => {
        const response = await request.post(`${apiBaseUrl}/auth/magic-link/request`, {
          data: {
            email: user.email
          }
        })

        expect(response.status()).toBe(200)

        const data = await response.json()
        expect(data.success).toBe(true)
        expect(data.data.email).toBe(user.email)
        expect(data.data.expires_in).toBe(900) // 15 minutes

        console.log(`✓ Magic link requested for ${user.email}`)
      })

      // Step 2: Get magic link token from database
      // Note: In production, you would extract this from email
      // For E2E testing, we'll query the database directly
      await test.step('Get magic link token from database', async () => {
        // Use the backend to get the latest magic link token
        // This simulates getting the token from email
        const response = await request.get(`${apiBaseUrl}/test/magic-links/latest?email=${user.email}`)

        if (response.status() === 200) {
          const data = await response.json()
          magicLinkToken = data.data.token
          console.log(`✓ Retrieved magic link token: ${magicLinkToken.substring(0, 20)}...`)
        } else {
          // Fallback: Query database directly using psql (requires database access)
          console.warn('⚠️  Test endpoint not available, using mock token for demonstration')
          magicLinkToken = 'mock-token-for-e2e-test'
        }
      })

      // Step 3: Navigate to magic link verification URL
      await test.step('Click magic link (navigate to verification URL)', async () => {
        const verifyUrl = `/auth/verify?token=${magicLinkToken}&email=${user.email}`

        // Listen for console logs to debug authentication flow
        page.on('console', msg => {
          if (msg.type() === 'log' && msg.text().includes('🎯')) {
            console.log(`[Browser Console] ${msg.text()}`)
          }
        })

        // Navigate to verification URL (simulates clicking magic link)
        await page.goto(verifyUrl)

        console.log(`✓ Navigated to verification URL`)
      })

      // Step 4: Wait for verification to complete
      await test.step('Wait for magic link verification', async () => {
        // Wait for the verify API call to complete
        const verifyResponse = await page.waitForResponse(
          response => response.url().includes('/auth/magic-link/verify') &&
                     (response.status() === 200 || response.status() === 401),
          { timeout: 10000 }
        )

        const status = verifyResponse.status()
        console.log(`✓ Verification API returned status: ${status}`)

        if (status === 200) {
          const responseData = await verifyResponse.json()
          console.log('✓ Verification response:', {
            success: responseData.success,
            hasAccessToken: !!responseData.data?.access_token,
            hasUser: !!responseData.data?.user,
            userEmail: responseData.data?.user?.email
          })

          // Verify response contains required auth data
          expect(responseData.success).toBe(true)
          expect(responseData.data.access_token).toBeTruthy()
          expect(responseData.data.user).toBeTruthy()
          expect(responseData.data.user.email).toBe(user.email)
        }
      })

      // Step 5: Verify success message is shown
      await test.step('Verify success message displayed', async () => {
        await expect(page.getByText(/Verification Successful|Authentication successful/i)).toBeVisible({
          timeout: 5000
        })
        console.log('✓ Success message displayed')
      })

      // Step 6: CRITICAL - Verify user is NOT redirected to login page
      await test.step('Verify user is NOT redirected to login page', async () => {
        // Wait for any navigation to complete
        await page.waitForLoadState('networkidle', { timeout: 10000 })

        // Get current URL
        const currentUrl = page.url()
        console.log(`✓ Current URL after verification: ${currentUrl}`)

        // CRITICAL ASSERTION: User should NOT be on login page
        expect(currentUrl).not.toContain('/login')

        if (currentUrl.includes('/login')) {
          // If we're on login page, the auto-login FAILED
          throw new Error(`❌ AUTO-LOGIN FAILED: User was redirected to login page: ${currentUrl}`)
        }

        console.log('✅ User was NOT redirected to login page (auto-login working!)')
      })

      // Step 7: Verify user is redirected to dashboard
      await test.step('Verify user is redirected to dashboard', async () => {
        // Wait for dashboard to load
        await page.waitForURL('**/dashboard', { timeout: 10000 })

        // Verify we're on the dashboard
        expect(page.url()).toContain('/dashboard')

        console.log('✅ User successfully redirected to dashboard')
      })

      // Step 8: Verify authentication state in browser
      await test.step('Verify authentication state is set correctly', async () => {
        // Check localStorage for auth tokens
        const accessToken = await page.evaluate(() => localStorage.getItem('maagi_access_token'))
        const userDataString = await page.evaluate(() => localStorage.getItem('maagi_user_data'))

        expect(accessToken).toBeTruthy()
        expect(userDataString).toBeTruthy()

        if (userDataString) {
          const userData = JSON.parse(userDataString)
          expect(userData.email).toBe(user.email)
          console.log('✅ Authentication tokens stored in localStorage')
        }

        // Verify Pinia store state
        const storeState = await page.evaluate(() => {
          const storeData = localStorage.getItem('auth')
          return storeData ? JSON.parse(storeData) : null
        })

        console.log('✅ Pinia auth store state:', {
          hasUser: !!storeState?.user,
          hasToken: !!storeState?.accessToken,
          isInitialized: storeState?.isInitialized
        })
      })

      // Step 9: Verify dashboard UI is accessible
      await test.step('Verify dashboard UI loads correctly', async () => {
        // Wait for dashboard content to load
        await expect(page.getByText(/Dashboard|Welcome/i)).toBeVisible({ timeout: 5000 })

        // Verify navigation sidebar is visible (indicates user is authenticated)
        const sidebar = page.locator('aside, [role="navigation"]').first()
        await expect(sidebar).toBeVisible()

        // Verify user profile/avatar is visible in navbar
        const userProfile = page.locator('[data-testid="user-profile"], [aria-label*="profile" i]').first()
        await expect(userProfile).toBeVisible()

        console.log('✅ Dashboard UI loaded successfully with navigation')
      })

      // Step 10: Verify user can navigate to other pages (proves authentication works)
      await test.step('Verify authenticated navigation works', async () => {
        // Try to navigate to a protected route
        await page.goto('/properties')

        // Should NOT be redirected to login
        await page.waitForLoadState('networkidle')
        expect(page.url()).not.toContain('/login')
        expect(page.url()).toContain('/properties')

        console.log('✅ User can navigate to protected routes')
      })
    })
  }

  test('should handle expired magic link tokens', async ({ page, request }) => {
    const expiredToken = 'expired-token-that-does-not-exist'
    const verifyUrl = `/auth/verify?token=${expiredToken}&email=admin@maagi-demo.com`

    await test.step('Navigate with expired token', async () => {
      await page.goto(verifyUrl)
    })

    await test.step('Verify error message is shown', async () => {
      await expect(page.getByText(/Verification Failed|Invalid or expired/i)).toBeVisible({
        timeout: 5000
      })

      // Should show retry button
      await expect(page.getByRole('button', { name: /retry|try again/i })).toBeVisible()
    })

    await test.step('Verify user is NOT auto-logged in', async () => {
      // Check that no auth tokens are stored
      const accessToken = await page.evaluate(() => localStorage.getItem('maagi_access_token'))
      expect(accessToken).toBeFalsy()

      console.log('✅ No authentication on expired token (as expected)')
    })
  })

  test('should handle missing token parameter', async ({ page }) => {
    await test.step('Navigate without token', async () => {
      await page.goto('/auth/verify')
    })

    await test.step('Verify error message for missing token', async () => {
      await expect(page.getByText(/Missing.*token|token.*required/i)).toBeVisible({
        timeout: 5000
      })
    })
  })

  test('should verify auth store initialization after magic link', async ({ page, request }) => {
    const user = existingUsers[0]

    // Request magic link
    const requestResponse = await request.post(`${apiBaseUrl}/auth/magic-link/request`, {
      data: { email: user.email }
    })
    expect(requestResponse.status()).toBe(200)

    // Get token (mock for this test)
    const mockToken = 'mock-token-for-store-test'

    // Navigate to verify URL
    await page.goto(`/auth/verify?token=${mockToken}&email=${user.email}`)

    // Wait for navigation
    await page.waitForLoadState('networkidle')

    // Check that auth store is initialized
    await test.step('Verify auth store isInitialized flag', async () => {
      const isInitialized = await page.evaluate(() => {
        // Access Pinia store state
        const authStoreKey = Object.keys(localStorage).find(key => key.includes('auth'))
        if (authStoreKey) {
          const storeData = JSON.parse(localStorage.getItem(authStoreKey) || '{}')
          return storeData.isInitialized
        }
        return false
      })

      console.log(`Auth store isInitialized: ${isInitialized}`)

      // The fix sets isInitialized to true to prevent router guard from calling initialize()
      // This should be true after successful magic link verification
      expect(isInitialized).toBe(true)
    })
  })
})

/**
 * Test Setup Instructions:
 *
 * 1. Ensure backend is running: make run-local
 * 2. Ensure frontend is running: cd frontend/maagi-ui && npm run dev
 * 3. Ensure test database has existing users (admin@maagi-demo.com, agency@maagi-demo.com)
 * 4. Run this test: npx playwright test magic-link-existing-user-autologin.spec.ts
 *
 * Optional: Enable headed mode to watch the test:
 * npx playwright test magic-link-existing-user-autologin.spec.ts --headed --project=chromium
 *
 * Debugging:
 * - Check browser console for 🎯 log messages
 * - Use --debug flag: npx playwright test --debug magic-link-existing-user-autologin.spec.ts
 * - Check network tab for /auth/magic-link/verify API response
 */
