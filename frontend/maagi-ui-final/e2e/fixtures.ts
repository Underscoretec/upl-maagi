import { test as base, type Page } from '@playwright/test'
import { expect } from '@playwright/test'

export const TEST_USER = {
  email: process.env.TEST_EMAIL || 'admin@primeaxisproperties.com',
  password: process.env.TEST_PASSWORD || 'password123',
}

export async function login(page: Page, email = TEST_USER.email, password = TEST_USER.password) {
  await page.goto('/login?redirect=/')

  // Anchor on input ids (`#email` / `#password`) — the form has no
  // labels/aria-labels, only placeholders, and the placeholder text is
  // i18n-bound so it varies with locale. IDs are the stable handle.
  await page.locator('#email').fill(email)
  await page.locator('#password').fill(password)

  // Submit via type=submit so the test doesn't break when the button label
  // changes ("Login" → "Sign in" or the FR equivalent).
  await page.locator('form button[type="submit"]').click()

  await page.waitForURL((url) => !url.pathname.includes('/login'), { timeout: 30000 })
  await expect(page).not.toHaveURL(/\/login/)
}

/**
 * Fixture: page is already logged in.
 *
 * Auth is handled once by `auth.setup.ts` (the `auth-setup` project) which
 * saves the JWT cookie/localStorage into `e2e/fixtures/.auth/agency.json`.
 * The chromium project in playwright.config.ts loads that storage state on
 * every test, so by the time we get here the page is already authenticated.
 *
 * We just navigate to `/` so each test starts from a known location, and
 * specs can chain `.click('Property Owners')` etc. from there. No second
 * login attempt — re-running login() on an already-authenticated session
 * just redirects away from /login and times out waiting for #email.
 */
export const test = base.extend<{ loggedInPage: Page }>({
  loggedInPage: async ({ page }, use) => {
    await page.goto('/')
    await use(page)
  },
})

export { expect }
