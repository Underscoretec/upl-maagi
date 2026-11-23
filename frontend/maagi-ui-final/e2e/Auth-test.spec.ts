import { test, expect } from '@playwright/test'

// These tests exercise the login flow itself, so they must run unauthenticated.
// The chromium/firefox/webkit projects apply a shared storage state by default
// (logged in as agency admin) — override it to undefined so /login renders.
test.use({ storageState: { cookies: [], origins: [] } })

/**
 * Per-role login smoke tests.
 *
 * The login form has no <label>/aria-label/name attributes — only placeholders
 * (which are i18n-bound) and the stable `id="email"` / `id="password"`. So we
 * anchor on the IDs to avoid breakage on locale changes.
 *
 * The current submit flow:
 *   1. Type the email
 *   2. Press Enter on the email field (or click "Continue with email")
 *   3. Type the password
 *   4. Submit
 *
 * After login, the user lands on either the dashboard or their role-specific
 * landing page — we assert URL has left /login as a portable success signal.
 */
async function loginAs(page: import('@playwright/test').Page, email: string, password = 'password123') {
  await page.goto('/login?redirect=/')

  await page.locator('#email').fill(email)
  // The form has a two-stage flow on some envs (Continue → Password). When
  // the password field is visible immediately, the "Continue" button is
  // either absent or a no-op. Try-click is safe either way.
  const continueBtn = page.getByRole('button', { name: /continue with email/i })
  if (await continueBtn.isVisible().catch(() => false)) {
    await continueBtn.click()
  }
  await page.locator('#password').fill(password)
  await page.locator('form button[type="submit"]').click()

  await page.waitForURL((url) => !url.pathname.includes('/login'), { timeout: 30_000 })
  await expect(page).not.toHaveURL(/\/login/)
}

test('Authenticate as Manager', async ({ page }) => {
  await loginAs(page, 'manager@maagi-demo.com')
})

test('Authenticate as Agency Admin', async ({ page }) => {
  await loginAs(page, 'admin@maagi-demo.com')
})

test('Authenticate as Renter', async ({ page }) => {
  await loginAs(page, 'renter01@maagi-demo.com')
})

test('Authenticate as Property Owner', async ({ page }) => {
  await loginAs(page, 'amadou.diop@example.com')
})
