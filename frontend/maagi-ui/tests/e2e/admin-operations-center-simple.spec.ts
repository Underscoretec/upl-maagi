import { test, expect } from '@playwright/test'

test('Platform Admin Operations Center Navigation', async ({ page, baseURL }) => {
  console.log('\n🧪 Testing Platform Admin Operations Center\n')
  console.log(`Using baseURL: ${baseURL}`)

  // Enable console logging
  page.on('console', msg => console.log('Browser:', msg.text()))

  // Route magic link URLs from production domain to local dev server
  await page.route('https://app.maagi.com/**', route => {
    const url = new URL(route.request().url())
    const localUrl = `${baseURL}${url.pathname}${url.search}`
    console.log(`🔀 Redirecting: ${route.request().url()} → ${localUrl}`)
    route.fulfill({
      status: 302,
      headers: { Location: localUrl }
    })
  })

  // Go to login (using relative path with baseURL)
  await page.goto('/login')
  await page.waitForLoadState('networkidle')

  // Login
  await page.fill('input[type="email"]', 'admin@maagi-demo.com')
  await page.fill('input[type="password"]', 'password123')
  await page.click('button[type="submit"]')

  // Wait for navigation
  await page.waitForURL(/\/(dashboard|system)/, { timeout: 15000 })
  console.log('✅ Logged in, URL:', page.url())

  await page.waitForTimeout(2000)

  // Navigate to system overview if needed
  if (!page.url().includes('/system/overview')) {
    await page.goto('/system/overview')
    await page.waitForLoadState('networkidle')
  }

  console.log('📍 On system overview')

  // Find Operations Center button
  const opsCenterBtn = page.locator('button:has-text("Operations Center")')
  await expect(opsCenterBtn).toBeVisible({ timeout: 5000 })
  console.log('✅ Found Operations Center button')

  // Check if expanded
  const expanded = await opsCenterBtn.getAttribute('aria-expanded')
  console.log(`Expanded state: ${expanded}`)

  if (expanded === 'false') {
    console.log('🖱️ Clicking to expand...')
    await opsCenterBtn.click()
    await page.waitForTimeout(500)
  }

  // Find Operations Center link
  const opsCenterLink = page.locator('a[href="/tenants/operations-center"]')
  const linkVisible = await opsCenterLink.isVisible()
  console.log(`Operations Center link visible: ${linkVisible}`)

  if (linkVisible) {
    console.log('🖱️ Clicking Operations Center link...')
    await opsCenterLink.click()
    await page.waitForTimeout(2000)

    console.log('Final URL:', page.url())

    // Check if navigated
    if (page.url().includes('/tenants/operations-center')) {
      console.log('✅ SUCCESS: Navigated to Operations Center')
    } else {
      console.log('❌ FAILED: Did not navigate')
    }
  }

  // Screenshot
  await page.screenshot({ path: '/tmp/ops-center-test.png', fullPage: true })
  console.log('📸 Screenshot saved')
})