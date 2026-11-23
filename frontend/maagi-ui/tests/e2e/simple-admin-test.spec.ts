import { test, expect } from '@playwright/test'

test.use({ storageState: undefined }) // Don't use any auth state

test('Platform Admin UI Profile Detection', async ({ page }) => {
  // Enable console logging
  page.on('console', msg => console.log('BROWSER:', msg.text()))

  // Navigate to login
  await page.goto('http://localhost:5174/')

  // Wait for page load
  await page.waitForLoadState('domcontentloaded')

  // Clear any existing storage
  await page.evaluate(() => {
    localStorage.clear()
    sessionStorage.clear()
  })

  // Fill login form
  await page.waitForSelector('input[type="email"]', { timeout: 10000 })
  await page.fill('input[type="email"]', 'admin@maagi-demo.com')
  await page.fill('input[type="password"]', 'password123')

  // Submit login
  await page.click('button[type="submit"]')

  // Wait a bit for login to process
  await page.waitForTimeout(3000)

  // Check browser state
  const browserState = await page.evaluate(() => {
    // Try to access Pinia store
    const pinia = (window as any).__pinia__
    if (!pinia) return { error: 'Pinia not found' }

    const authStore = pinia.state.value.auth
    if (!authStore) return { error: 'Auth store not found' }

    return {
      user: authStore.user,
      isAuthenticated: authStore.isAuthenticated,
      uiProfile: authStore.uiProfile
    }
  })

  console.log('\n=== Browser State ===')
  console.log(JSON.stringify(browserState, null, 2))

  // Take screenshot
  await page.screenshot({ path: '/tmp/admin-test-state.png', fullPage: true })
  console.log('\n📸 Screenshot: /tmp/admin-test-state.png')
})