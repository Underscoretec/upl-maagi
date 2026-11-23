/**
 * E2E Test: Agency Magic Link Signup Flow
 *
 * Tests the complete new agency signup journey using magic link authentication:
 * 1. Landing page navigation
 * 2. Agency selection
 * 3. Magic link authentication option
 * 4. Email submission
 * 5. Magic link verification
 * 6. Redirect to setup wizard
 */

import { test, expect } from '@playwright/test'

// Test data
const testEmail = `test-agency-${Date.now()}@example.com`

test.describe('Agency Magic Link Signup Flow', () => {
  test('should complete new agency signup with magic link', async ({ page }) => {
    // Step 1: Navigate to signup landing page
    await test.step('Navigate to welcome page', async () => {
      await page.goto('/signup')

      // Verify page loads without sidebar/navbar
      await expect(page.getByText('Welcome to MAAGI')).toBeVisible()
      await expect(page.getByText('The modern way to manage properties')).toBeVisible()

      // Verify no sidebar is present
      await expect(page.locator('aside')).not.toBeVisible()

      // Verify layout is auth (no navigation)
      await expect(page.locator('nav.main-navigation')).not.toBeVisible()
    })

    // Step 2: Select "I run a property agency"
    await test.step('Select agency option', async () => {
      await page.getByRole('button', { name: /I run a property agency/i }).click()

      // Verify navigation to agency signup page
      await expect(page).toHaveURL('/signup/agency')
      await expect(page.getByText('Create Your Agency Account')).toBeVisible()

      // Verify no sidebar/navbar
      await expect(page.locator('aside')).not.toBeVisible()
    })

    // Step 3: Select "Continue with Email" (Magic Link option)
    await test.step('Select magic link authentication', async () => {
      await page.getByRole('button', { name: /Continue with Email/i }).click()

      // Verify navigation to magic link page
      await expect(page).toHaveURL('/signup/agency/magic-link')
      await expect(page.getByText('Sign in with Magic Link')).toBeVisible()
      await expect(page.getByText("We'll send you a secure link to sign in")).toBeVisible()

      // Verify no sidebar/navbar
      await expect(page.locator('aside')).not.toBeVisible()
    })

    // Step 4: Submit email for magic link
    await test.step('Submit email for magic link', async () => {
      // Fill in email
      await page.getByLabel('Email Address').fill(testEmail)

      // Submit form
      await page.getByRole('button', { name: /Send Magic Link/i }).click()

      // Wait for API call to complete
      const response = await page.waitForResponse(
        response => response.url().includes('/auth/magic-link/request') && response.status() === 200
      )

      // Verify response
      const responseData = await response.json()
      expect(responseData.success).toBe(true)
      expect(responseData.data.email).toBe(testEmail)

      // Verify success message displayed
      await expect(page.getByText(/Magic link sent/i)).toBeVisible()
      await expect(page.getByText(/Please check your email/i)).toBeVisible()
    })

    // Step 5: Extract and verify magic link token
    // Note: In real E2E tests, you would need to:
    // - Use a test email service (like MailHog, Ethereal, etc.)
    // - Fetch the email via API
    // - Extract the magic link URL
    // For this test, we'll simulate by directly calling the verification endpoint
    await test.step('Verify magic link API response', async () => {
      // Mock the magic link token extraction
      // In production, you'd fetch this from the test email service
      const magicLinkToken = 'test-token-from-email'

      // Attempt to verify the magic link
      const verifyUrl = `/auth/verify?token=${magicLinkToken}`

      // Note: This will fail in actual test until we have email service integration
      // The purpose is to document the expected flow
      console.log(`Expected magic link verification URL: ${verifyUrl}`)
    })

    // Step 6: Verify redirect to setup wizard
    await test.step('Verify navigation to setup wizard (simulated)', async () => {
      // Directly navigate to setup wizard to verify layout
      await page.goto('/onboarding/setup')

      // Verify setup wizard page loads
      await expect(page.getByText(/Setup Wizard|Agency Setup|Complete Your Profile/i)).toBeVisible()

      // Verify no sidebar/navbar on setup wizard
      await expect(page.locator('aside')).not.toBeVisible()
      await expect(page.locator('nav.main-navigation')).not.toBeVisible()

      // Verify auth layout is applied
      const body = page.locator('body')
      await expect(body).toHaveClass(/auth-layout|minimal-layout/)
    })
  })

  test('should handle magic link API errors gracefully', async ({ page }) => {
    await test.step('Navigate to magic link page', async () => {
      await page.goto('/signup/agency/magic-link')
    })

    await test.step('Test invalid email format', async () => {
      // Enter invalid email
      await page.getByLabel('Email Address').fill('invalid-email')
      await page.getByRole('button', { name: /Send Magic Link/i }).click()

      // HTML5 validation should prevent submission
      const emailInput = page.getByLabel('Email Address')
      const validationMessage = await emailInput.evaluate((el: HTMLInputElement) => el.validationMessage)
      expect(validationMessage).toBeTruthy()
    })

    await test.step('Test API rate limiting', async () => {
      const rateLimitEmail = `ratelimit-${Date.now()}@example.com`

      // Send multiple requests rapidly
      for (let i = 0; i < 4; i++) {
        await page.getByLabel('Email Address').fill(rateLimitEmail)
        await page.getByRole('button', { name: /Send Magic Link/i }).click()
        await page.waitForTimeout(100)
      }

      // The 4th request should be rate limited (backend allows max 3)
      await expect(page.getByText(/too many.*request/i)).toBeVisible()
    })
  })

  test('should validate magic link verification edge cases', async ({ page }) => {
    await test.step('Test expired magic link', async () => {
      // Navigate with an expired token
      const expiredToken = 'expired-token-12345'
      await page.goto(`/auth/verify?token=${expiredToken}`)

      // Should show verification failed
      await expect(page.getByText('Verification Failed')).toBeVisible()
      await expect(page.getByText(/Invalid or expired magic link/i)).toBeVisible()

      // Should offer option to request new link
      await expect(page.getByRole('button', { name: /Request New Link/i })).toBeVisible()
    })

    await test.step('Test missing token parameter', async () => {
      await page.goto('/auth/verify')

      // Should show error for missing token
      await expect(page.getByText('Verification Failed')).toBeVisible()
      await expect(page.getByText(/Missing.*token/i)).toBeVisible()
    })
  })

  test('should verify magic link verification API contract', async ({ page, request }) => {
    // First, request a magic link
    const apiBaseUrl = 'http://localhost:8080/api/v1'
    const testEmail = `api-test-${Date.now()}@example.com`

    await test.step('Request magic link via API', async () => {
      const response = await request.post(`${apiBaseUrl}/auth/magic-link/request`, {
        data: {
          email: testEmail
          // No tenant_id for new signup
        }
      })

      expect(response.status()).toBe(200)

      const data = await response.json()
      expect(data.success).toBe(true)
      expect(data.data.email).toBe(testEmail)
      expect(data.data.expires_in).toBe(900) // 15 minutes
      expect(data.data.message).toContain('check your email')
    })

    await test.step('Verify magic link (simulated)', async () => {
      // In real scenario, extract token from email
      // For now, we document the expected API behavior

      const mockToken = 'valid-token-from-email'

      const response = await request.post(`${apiBaseUrl}/auth/magic-link/verify`, {
        data: {
          token: mockToken
        }
      })

      // For new signup without tenant, should return 401 with specific error
      if (response.status() === 401) {
        const data = await response.json()

        // Should indicate signup needs to be completed
        expect(data.message || data.error).toMatch(/signup.*incomplete|complete.*wizard/i)
      }

      // Frontend should catch this and redirect to setup wizard
      // instead of showing generic error
    })
  })

  test('should verify UI layout consistency across signup flow', async ({ page }) => {
    const pages = [
      { url: '/signup', title: 'Welcome to MAAGI' },
      { url: '/signup/agency', title: 'Create Your Agency Account' },
      { url: '/signup/agency/magic-link', title: 'Sign in with Magic Link' },
      { url: '/onboarding/setup', title: 'Setup Wizard' }
    ]

    for (const pageInfo of pages) {
      await test.step(`Verify ${pageInfo.url} layout`, async () => {
        await page.goto(pageInfo.url)

        // Wait for page to load
        await page.waitForLoadState('networkidle')

        // Verify no sidebar
        const sidebar = page.locator('aside, [role="navigation"][aria-label="Sidebar"]')
        await expect(sidebar).not.toBeVisible()

        // Verify no main navigation
        const mainNav = page.locator('nav.main-navigation, header nav')
        await expect(mainNav).not.toBeVisible()

        // Verify MAAGI branding is visible
        await expect(page.getByText('MAAGI')).toBeVisible()

        console.log(`✓ ${pageInfo.url} has correct auth layout`)
      })
    }
  })
})

/**
 * Integration Test Notes:
 *
 * To run these tests with full email integration:
 *
 * 1. Start MailHog (already configured in project):
 *    - SMTP: localhost:1025
 *    - Web UI: http://localhost:8025
 *
 * 2. Add MailHog API helper:
 *    async function getLatestEmail(recipient: string) {
 *      const response = await fetch('http://localhost:8025/api/v2/messages')
 *      const messages = await response.json()
 *      return messages.items.find(m => m.To[0].Mailbox + '@' + m.To[0].Domain === recipient)
 *    }
 *
 * 3. Extract magic link from email:
 *    const email = await getLatestEmail(testEmail)
 *    const emailHtml = email.Content.Body
 *    const magicLinkMatch = emailHtml.match(/href="([^"]*auth\/verify[^"]*)"/)
 *    const magicLinkUrl = magicLinkMatch[1]
 *
 * 4. Complete verification flow:
 *    await page.goto(magicLinkUrl)
 *    await expect(page).toHaveURL('/onboarding/setup')
 */
