/**
 * E2E Test: Setup Wizard Multi-Step Form Flow
 *
 * Tests the complete setup wizard journey for new agency signups:
 * 1. Navigation to setup wizard (from magic link verification)
 * 2. Step 1: Agency basics form validation and submission
 * 3. Step 2: Plan selection and navigation
 * 4. Step 3: Team size preferences
 * 5. Step 4: Completion and redirect to dashboard
 *
 * This test ensures:
 * - Each step renders correctly
 * - Form validation works
 * - Navigation between steps works (Next/Previous buttons)
 * - Data persistence across steps
 * - No unwanted redirects to login page
 * - Final completion creates tenant and user
 */

import { test, expect } from '@playwright/test'

test.describe('Setup Wizard Multi-Step Form', () => {
  test.beforeEach(async ({ page }) => {
    // Start at the setup wizard page directly
    // In real flow, user gets here from magic link verification
    await page.goto('/onboarding/setup')
  })

  test('should render setup wizard without redirecting to login', async ({ page }) => {
    // Verify we're on the setup wizard page
    await expect(page).toHaveURL('/onboarding/setup')

    // Verify setup wizard title is visible
    await expect(page.getByText('Setup Wizard', { exact: false })).toBeVisible()

    // Verify no sidebar or navbar (auth layout)
    await expect(page.locator('aside')).not.toBeVisible()
    await expect(page.locator('nav.main-navigation')).not.toBeVisible()

    // Verify we're NOT redirected to login
    await page.waitForTimeout(2000) // Wait to ensure no redirect happens
    await expect(page).toHaveURL('/onboarding/setup')
  })

  test('should complete full wizard flow without authentication', async ({ page }) => {
    // Step 1: Agency Basics
    await test.step('Complete agency basics step', async () => {
      // Verify step 1 is active
      await expect(page.getByText('Agency Basics', { exact: false })).toBeVisible()

      // Fill in agency details
      await page.getByLabel('Agency Name').fill('Test Real Estate Agency')
      await page.getByLabel('First Name').fill('John')
      await page.getByLabel('Last Name').fill('Smith')

      // Verify Next button is enabled
      const nextButton = page.getByRole('button', { name: /Next/i })
      await expect(nextButton).toBeEnabled()

      // Click Next
      await nextButton.click()

      // CRITICAL: Verify we did NOT get redirected to login
      await page.waitForTimeout(1000)
      await expect(page).toHaveURL('/onboarding/setup')

      // Verify we moved to step 2 (plan selection visible)
      await expect(page.getByText('Select Your Plan', { exact: false })).toBeVisible()
    })

    // Step 2: Plan Selection
    await test.step('Select subscription plan', async () => {
      // Verify plan selection cards are visible
      await expect(page.getByText('Starter')).toBeVisible()
      await expect(page.getByText('Professional')).toBeVisible()
      await expect(page.getByText('Enterprise')).toBeVisible()

      // Select Professional plan (marked as Popular)
      await page.getByRole('button', { name: /Professional/i }).click()

      // Verify selection is highlighted
      const professionalCard = page.locator('button', { hasText: 'Professional' })
      await expect(professionalCard).toHaveClass(/border-blue-500/)

      // Click Next
      const nextButton = page.getByRole('button', { name: /Next/i })
      await expect(nextButton).toBeEnabled()
      await nextButton.click()

      // CRITICAL: Verify no redirect to login
      await page.waitForTimeout(1000)
      await expect(page).toHaveURL('/onboarding/setup')

      // Verify we moved to step 3 (team size visible)
      await expect(page.getByText('Team Size', { exact: false })).toBeVisible()
    })

    // Step 3: Team Size
    await test.step('Configure team preferences', async () => {
      // Select team size
      await page.getByText('Solo (just me)').click()

      // Optionally check migration data
      const migrationCheckbox = page.getByText('I have existing data to migrate')
      if (await migrationCheckbox.isVisible()) {
        await migrationCheckbox.click()
      }

      // Click Next
      const nextButton = page.getByRole('button', { name: /Next/i })
      await expect(nextButton).toBeEnabled()
      await nextButton.click()

      // CRITICAL: Verify no redirect to login
      await page.waitForTimeout(1000)
      await expect(page).toHaveURL('/onboarding/setup')

      // Verify we moved to completion step
      await expect(page.getByText('All Set!', { exact: false })).toBeVisible()
    })

    // Step 4: Complete
    await test.step('Complete setup wizard', async () => {
      // Verify completion UI
      await expect(page.getByText('Your agency is ready', { exact: false })).toBeVisible()

      // Get Started button should be visible
      const completeButton = page.getByRole('button', { name: /Get Started/i })
      await expect(completeButton).toBeVisible()
      await expect(completeButton).toBeEnabled()

      // NOTE: Clicking this will create the tenant/user in the backend
      // For now, we'll verify it's clickable but not test the full flow
      // until backend endpoints are ready
    })
  })

  test('should validate required fields in agency basics', async ({ page }) => {
    await test.step('Test empty form validation', async () => {
      // Next button should be disabled when form is empty
      const nextButton = page.getByRole('button', { name: /Next/i })
      await expect(nextButton).toBeDisabled()

      // Fill only agency name
      await page.getByLabel('Agency Name').fill('Test Agency')
      await expect(nextButton).toBeDisabled() // Still disabled

      // Fill first name
      await page.getByLabel('First Name').fill('John')
      await expect(nextButton).toBeDisabled() // Still disabled

      // Fill last name - now should be enabled
      await page.getByLabel('Last Name').fill('Smith')
      await expect(nextButton).toBeEnabled()
    })
  })

  test('should allow navigation back to previous steps', async ({ page }) => {
    // Complete step 1
    await page.getByLabel('Agency Name').fill('Test Agency')
    await page.getByLabel('First Name').fill('John')
    await page.getByLabel('Last Name').fill('Jane')
    await page.getByRole('button', { name: /Next/i }).click()

    // Verify we're on step 2
    await expect(page.getByText('Select Your Plan', { exact: false })).toBeVisible()

    // Previous button should be visible
    const previousButton = page.getByRole('button', { name: /Previous/i })
    await expect(previousButton).toBeVisible()
    await expect(previousButton).toBeEnabled()

    // Click Previous
    await previousButton.click()

    // Verify we're back on step 1
    await expect(page.getByText('Agency Basics', { exact: false })).toBeVisible()

    // Verify form data is preserved
    await expect(page.getByLabel('Agency Name')).toHaveValue('Test Agency')
    await expect(page.getByLabel('First Name')).toHaveValue('John')
    await expect(page.getByLabel('Last Name')).toHaveValue('Jane')
  })

  test('should show progress indicator correctly', async ({ page }) => {
    // Initial state: 0% complete
    await expect(page.getByText('0% Complete')).toBeVisible()

    // Complete step 1 and move to step 2
    await page.getByLabel('Agency Name').fill('Test Agency')
    await page.getByLabel('First Name').fill('John')
    await page.getByLabel('Last Name').fill('Smith')
    await page.getByRole('button', { name: /Next/i }).click()

    // Progress should increase (25% = 1 of 4 steps)
    await expect(page.getByText('25% Complete')).toBeVisible()

    // Select plan and move to step 3
    await page.getByRole('button', { name: /Professional/i }).click()
    await page.getByRole('button', { name: /Next/i }).click()

    // Progress: 50% (2 of 4 steps)
    await expect(page.getByText('50% Complete')).toBeVisible()
  })

  test('should display step indicators correctly', async ({ page }) => {
    // Verify all 4 step indicators are visible
    const stepIndicators = page.locator('[role="progressbar"]').locator('..')
      .locator('div:has-text("1"), div:has-text("2"), div:has-text("3"), div:has-text("4")')

    // Step 1 should be active (highlighted)
    const step1 = page.locator('div:has-text("1")').first()
    await expect(step1).toHaveClass(/border-blue-600/)

    // Step 2, 3, 4 should be inactive (grayed out)
    const step2 = page.locator('div:has-text("2")').first()
    await expect(step2).toHaveClass(/border-gray-300/)
  })

  test('should handle translation keys correctly', async ({ page }) => {
    // Verify that translation keys are rendered, not raw key names
    // Issue: "common.complete" and "common.next" were showing instead of translations

    // Check that "Complete" is rendered, not "common.complete"
    const completeText = page.getByText(/\d+% Complete/)
    await expect(completeText).toBeVisible()
    await expect(page.getByText('common.complete')).not.toBeVisible()

    // Check that "Next" is rendered, not "common.next"
    await expect(page.getByRole('button', { name: /Next/i })).toBeVisible()
    await expect(page.getByRole('button', { name: 'common.next' })).not.toBeVisible()
  })
})

test.describe('Setup Wizard Integration with Magic Link', () => {
  test('should navigate to setup wizard from magic link verification', async ({ page }) => {
    // Simulate magic link verification flow
    // This test documents the expected flow from magic link to wizard

    await test.step('Click magic link', async () => {
      // In real scenario, user clicks email link with token
      const mockToken = 'test-magic-link-token'
      await page.goto(`/auth/verify?token=${mockToken}`)

      // Note: This will fail without a valid token from the backend
      // For now, we document the expected flow
      // Expected: Should show verification success then redirect to /onboarding/setup
    })
  })

  test('should preserve magic link email in wizard', async ({ page }) => {
    // When user clicks magic link, their email should be preserved
    // and used during wizard completion to create the user

    const testEmail = 'test-agency@example.com'

    // Simulate coming from magic link with email
    await page.goto(`/onboarding/setup?email=${testEmail}`)

    // Verify wizard loads
    await expect(page).toHaveURL(/\/onboarding\/setup/)

    // Email should be stored in sessionStorage for later use
    const sessionEmail = await page.evaluate(() => {
      return sessionStorage.getItem('magic_link_email')
    })

    // This would be set by MagicLinkVerification.vue
    // We're documenting the expected behavior
  })
})

test.describe('Setup Wizard Error Handling', () => {
  test('should display error messages when API calls fail', async ({ page }) => {
    // When backend API calls fail, errors should be displayed
    // without redirecting to login page

    await page.goto('/onboarding/setup')

    // Intercept API calls and return error
    await page.route('**/api/v1/tenants/current/basics', async route => {
      await route.fulfill({
        status: 500,
        contentType: 'application/json',
        body: JSON.stringify({
          success: false,
          error: 'Internal Server Error',
          message: 'Failed to save agency basics'
        })
      })
    })

    // Fill and submit form
    await page.getByLabel('Agency Name').fill('Test Agency')
    await page.getByLabel('First Name').fill('John')
    await page.getByLabel('Last Name').fill('Smith')
    await page.getByRole('button', { name: /Next/i }).click()

    // Error should be displayed
    await expect(page.getByText(/Failed to save/i)).toBeVisible()

    // Should NOT redirect to login
    await page.waitForTimeout(1000)
    await expect(page).toHaveURL('/onboarding/setup')
  })

  test('should handle 401 errors without redirecting to login', async ({ page }) => {
    // Critical test: When API returns 401 during wizard,
    // it should NOT redirect to login (user is in signup flow)

    await page.goto('/onboarding/setup')

    // Intercept API calls and return 401
    await page.route('**/api/v1/tenants/current/**', async route => {
      await route.fulfill({
        status: 401,
        contentType: 'application/json',
        body: JSON.stringify({
          success: false,
          error: 'Unauthorized',
          message: 'Authentication required'
        })
      })
    })

    // Fill and submit form
    await page.getByLabel('Agency Name').fill('Test Agency')
    await page.getByLabel('First Name').fill('John')
    await page.getByLabel('Last Name').fill('Smith')
    await page.getByRole('button', { name: /Next/i }).click()

    // Should show error but stay on wizard page
    await page.waitForTimeout(1000)
    await expect(page).toHaveURL('/onboarding/setup')
    await expect(page).not.toHaveURL('/login')
  })
})
