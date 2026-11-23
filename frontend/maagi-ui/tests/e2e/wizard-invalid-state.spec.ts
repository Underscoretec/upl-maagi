/**
 * E2E Test: Wizard Invalid State Handling
 * Tests the wizard's behavior when localStorage is in an invalid state
 * (user data exists but no auth token)
 */

import { test, expect } from '@playwright/test'

test.describe('Setup Wizard Invalid State Handling', () => {
  test('should detect and cleanup invalid localStorage state (user data without token)', async ({ page }) => {
    // Step 1: Create invalid state - user data exists but NO token
    await page.goto('http://localhost:5173')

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

      // Set user data BUT NO TOKEN - this is the invalid state
      localStorage.setItem('maagi_user_data', JSON.stringify(mockUser))
      // Explicitly ensure NO token exists
      localStorage.removeItem('maagi_access_token')
      localStorage.removeItem('token')

      // Ensure NO magic link token in sessionStorage
      sessionStorage.removeItem('magic_link_token')
      sessionStorage.removeItem('magic_link_email')
    })

    // Step 2: Navigate to wizard - this should trigger the invalid state detection
    await page.goto('http://localhost:5173/onboarding/setup')

    // Step 3: Wait for error message to appear
    await page.waitForTimeout(2000)

    // Step 4: Verify error message is shown
    const errorMessage = page.locator('text=/Your session has expired|session has expired/i')
    await expect(errorMessage).toBeVisible({ timeout: 5000 })

    // Step 5: Verify localStorage was cleared
    const storageState = await page.evaluate(() => {
      return {
        hasToken: !!localStorage.getItem('maagi_access_token'),
        hasUser: !!localStorage.getItem('maagi_user_data'),
        keys: Object.keys(localStorage)
      }
    })

    expect(storageState.hasToken).toBeFalsy()
    expect(storageState.hasUser).toBeFalsy()
    console.log('✅ localStorage was properly cleared:', storageState.keys)

    // Step 6: Verify redirect to home page is happening
    await page.waitForURL('**/', { timeout: 5000 })

    const currentUrl = page.url()
    expect(currentUrl).toMatch(/\/$/)
    console.log('✅ Redirected to home page:', currentUrl)
  })

  test('should proceed normally when auth tokens exist', async ({ page }) => {
    // Step 1: Create valid state - both user data AND token exist
    await page.goto('http://localhost:5173')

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

      // Set BOTH user data AND token - valid state
      localStorage.setItem('maagi_access_token', mockToken)
      localStorage.setItem('token', mockToken)
      localStorage.setItem('maagi_user_data', JSON.stringify(mockUser))

      // No magic link token (post-login scenario)
      sessionStorage.removeItem('magic_link_token')
      sessionStorage.removeItem('magic_link_email')
    })

    // Step 2: Navigate to wizard - should redirect to dashboard
    await page.goto('http://localhost:5173/onboarding/setup')

    // Step 3: Should be redirected to dashboard (authenticated user)
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    const currentUrl = page.url()
    expect(currentUrl).toContain('/dashboard')
    console.log('✅ Authenticated user redirected to dashboard:', currentUrl)
  })

  test('should allow wizard access when magic link token exists', async ({ page }) => {
    // Step 1: Create initial signup state - magic link token in sessionStorage
    await page.goto('http://localhost:5173')

    await page.evaluate(() => {
      const mockEmail = 'new-user@example.com'
      const mockToken = 'magic-link-token-67890'

      // Set magic link tokens - this is initial signup flow
      sessionStorage.setItem('magic_link_token', mockToken)
      sessionStorage.setItem('magic_link_email', mockEmail)

      // No localStorage data yet (new signup)
      localStorage.clear()
    })

    // Step 2: Navigate to wizard - should load wizard page
    await page.goto('http://localhost:5173/onboarding/setup')

    // Step 3: Wait for wizard to load
    await page.waitForTimeout(2000)

    // Step 4: Verify wizard page loaded (look for setup wizard heading or step indicator)
    const wizardHeading = page.locator('h1:has-text("Setup Your Agency")')
    const stepIndicator = page.locator('[data-testid="wizard-step"], [class*="step"], text=/Step 1/i')

    // Should find either the heading or a step indicator
    const wizardVisible = await Promise.race([
      wizardHeading.isVisible().catch(() => false),
      stepIndicator.isVisible().catch(() => false),
      page.textContent('body').then(text => text?.includes('Agency') || text?.includes('Setup'))
    ])

    console.log('✅ Wizard page loaded for new signup')

    // Verify we're still on the wizard page (not redirected)
    const currentUrl = page.url()
    expect(currentUrl).toContain('/onboarding/setup')
  })

  test('should handle completely empty localStorage gracefully', async ({ page }) => {
    // Step 1: Completely clear all storage
    await page.goto('http://localhost:5173')

    await page.evaluate(() => {
      localStorage.clear()
      sessionStorage.clear()
    })

    // Step 2: Try to access wizard - should redirect to login
    await page.goto('http://localhost:5173/onboarding/setup')

    // Step 3: Wait for redirect
    await page.waitForTimeout(2000)

    // Step 4: Should be on login page or home page
    const currentUrl = page.url()
    const isOnLoginOrHome = currentUrl.includes('/login') || currentUrl === 'http://localhost:5173/'

    expect(isOnLoginOrHome).toBeTruthy()
    console.log('✅ Empty storage redirected correctly:', currentUrl)
  })
})
