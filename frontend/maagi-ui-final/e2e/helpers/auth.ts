import { Page } from '@playwright/test'

/**
 * Helper function to login before tests
 * You may need to adjust credentials based on your test environment
 */
export async function login(
  page: Page,
  email: string = process.env.TEST_EMAIL || 'manager@maagi-demo.com',
  password: string = process.env.TEST_PASSWORD || 'password123',
) {
  // Check if already logged in
  await page.goto('/', { waitUntil: 'domcontentloaded' })
  await page.waitForLoadState('networkidle', { timeout: 10000 }).catch(() => {
    // Network idle might timeout, continue anyway
  })

  if (!page.url().includes('/login')) {
    // Check if we have a valid token
    const token = await page.evaluate(() => localStorage.getItem('maagi_access_token'))
    if (token) {
      // Already logged in
      return
    }
  }

  // Navigate to login page
  await page.goto('/login', { waitUntil: 'domcontentloaded' })
  await page.waitForLoadState('networkidle', { timeout: 10000 }).catch(() => {
    // Network idle might timeout, continue anyway
  })
  await page.waitForTimeout(1000) // Give Vue time to render

  // Step 1: Enter email
  const emailInput = page.locator('input[type="email"], input#email').first()
  await emailInput.waitFor({ state: 'visible', timeout: 10000 })
  await emailInput.fill(email)
  await page.waitForTimeout(300)

  // Step 2: Click "Continue with email" button
  const continueButton = page.locator('button:has-text("Continue with email")').first()
  await continueButton.waitFor({ state: 'visible', timeout: 5000 })
  await continueButton.click()

  // Step 3: Wait for password form to appear (Vue reactive update)
  await page.waitForTimeout(1000) // Give Vue time to switch forms

  // Wait for password field to be visible
  const passwordInput = page.locator('input[type="password"], input#password').first()
  await passwordInput.waitFor({ state: 'visible', timeout: 10000 })

  // Step 4: Fill password
  await passwordInput.fill(password)
  await page.waitForTimeout(300)

  // Step 5: Verify email is still filled (it should be in the password form)
  const emailInPasswordForm = page.locator('input#password-email, input[type="email"]').first()
  const emailValue = await emailInPasswordForm.inputValue().catch(() => '')
  if (!emailValue || emailValue !== email) {
    await emailInPasswordForm.fill(email)
  }

  // Step 6: Click login button
  const loginButton = page
    .locator('button:has-text("Login"), button:has-text("Sign in"), button[type="submit"]')
    .first()
  await loginButton.waitFor({ state: 'visible', timeout: 5000 })
  await loginButton.click()

  // Step 7: Wait for navigation after login or token to be stored
  // Try multiple ways to verify login succeeded
  try {
    // Wait for URL to change (preferred method)
    await page.waitForURL((url) => !url.pathname.includes('/login'), { timeout: 30000 })
  } catch {
    // If URL doesn't change, check for token in localStorage
    let tokenFound = false
    for (let i = 0; i < 20; i++) {
      const token = await page.evaluate(() => localStorage.getItem('maagi_access_token'))
      if (token) {
        tokenFound = true
        break
      }
      await page.waitForTimeout(500)
    }

    if (!tokenFound) {
      // Check if we're still on login page
      const currentUrl = page.url()
      if (currentUrl.includes('/login')) {
        // Check for error message
        const errorMessage = await page
          .locator('.error, [role="alert"], .text-red, [class*="error"]')
          .first()
          .textContent()
          .catch(() => '')
        throw new Error(`Login failed - still on login page. Error: ${errorMessage}`)
      }
    }
  }

  await page.waitForLoadState('networkidle', { timeout: 10000 }).catch(() => {
    // Network idle might timeout, but that's okay if we're logged in
  })
  await page.waitForTimeout(1000) // Give time for token to be stored

  // Step 8: Verify we're logged in
  const currentUrl = page.url()
  if (currentUrl.includes('/login')) {
    // Check for error message
    const errorMessage = await page
      .locator('.error, [role="alert"], .text-red, [class*="error"]')
      .first()
      .textContent()
      .catch(() => '')
    throw new Error(`Login failed - still on login page. Error: ${errorMessage}`)
  }

  // Verify token is stored
  const token = await page.evaluate(() => localStorage.getItem('maagi_access_token'))
  if (!token) {
    // Try one more time after a short wait
    await page.waitForTimeout(1000)
    const tokenRetry = await page.evaluate(() => localStorage.getItem('maagi_access_token'))
    if (!tokenRetry) {
      console.warn('Warning: Login succeeded but token not found in localStorage')
    }
  }
}

/**
 * Helper to check if user is logged in
 */
export async function isLoggedIn(page: Page): Promise<boolean> {
  const currentUrl = page.url()
  return !currentUrl.includes('/login')
}
