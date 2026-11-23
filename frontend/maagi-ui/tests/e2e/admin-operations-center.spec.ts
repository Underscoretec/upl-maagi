import { test, expect } from '@playwright/test'

test.describe('Platform Administrator Operations Center Navigation', () => {
  test('should login as admin and test Operations Center navigation', async ({ page }) => {
    console.log('\n🧪 Starting Platform Administrator Operations Center Test\n')

    // Enable console logging
    page.on('console', msg => {
      const text = msg.text()
      if (text.includes('🔄') || text.includes('🔍') || text.includes('🚀') || text.includes('❌')) {
        console.log('Browser Console:', text)
      }
    })

    // Navigate to login page
    console.log('📍 Navigating to login page...')
    await page.goto('http://localhost:5173/login')
    await page.waitForLoadState('networkidle')

    // Clear any existing session
    await page.evaluate(() => {
      localStorage.clear()
      sessionStorage.clear()
    })
    console.log('✅ Cleared browser storage')

    // Fill in login credentials
    console.log('🔐 Filling login credentials...')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')

    // Click login button
    console.log('🚀 Submitting login...')
    await page.click('button[type="submit"]')

    // Wait for redirect after login
    console.log('⏳ Waiting for redirect...')
    await page.waitForURL(/\/(dashboard|system)/, { timeout: 10000 })
    const currentUrl = page.url()
    console.log(`✅ Redirected to: ${currentUrl}`)

    // Wait for page to be fully loaded
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(1000)

    // Check if we're on system overview or dashboard
    const isSystemOverview = currentUrl.includes('/system/overview')
    console.log(`📍 Is System Overview: ${isSystemOverview}`)

    // Navigate to system overview if not already there
    if (!isSystemOverview) {
      console.log('🔄 Navigating to system overview...')
      await page.goto('http://localhost:5173/system/overview')
      await page.waitForLoadState('networkidle')
      await page.waitForTimeout(500)
    }

    // Verify we're on system overview
    await expect(page).toHaveURL(/\/system\/overview/)
    console.log('✅ On System Overview page')

    // Check for System Admin navigation
    console.log('🔍 Looking for System Admin navigation...')
    const systemAdminNav = page.locator('text=System Overview').or(page.locator('text=Operations Center'))
    await expect(systemAdminNav.first()).toBeVisible({ timeout: 5000 })
    console.log('✅ System Admin navigation is visible')

    // Look for Operations Center button/menu
    console.log('🔍 Looking for Operations Center menu...')
    const operationsCenterButton = page.locator('button:has-text("Operations Center")')

    if (await operationsCenterButton.count() > 0) {
      console.log('✅ Found Operations Center button')

      // Check if it's collapsed/expandable
      const isExpanded = await operationsCenterButton.getAttribute('aria-expanded')
      console.log(`📍 Operations Center menu expanded: ${isExpanded}`)

      if (isExpanded === 'false' || isExpanded === null) {
        console.log('🖱️ Clicking to expand Operations Center menu...')
        await operationsCenterButton.click()
        await page.waitForTimeout(500)
      }

      // Look for submenu items
      console.log('🔍 Looking for Operations Center submenu items...')
      const submenuItems = [
        'Operations Center',
        'Express Tenant Creation',
        'Tenant Templates',
        'Health Monitoring'
      ]

      for (const item of submenuItems) {
        const link = page.locator(`a:has-text("${item}")`)
        const linkCount = await link.count()
        console.log(`  - ${item}: ${linkCount > 0 ? '✅ Found' : '❌ Not found'}`)

        if (linkCount > 0) {
          const href = await link.first().getAttribute('href')
          const isVisible = await link.first().isVisible()
          console.log(`    href: ${href}, visible: ${isVisible}`)
        }
      }

      // Try clicking on "Operations Center" link
      console.log('🖱️ Attempting to click "Operations Center" link...')
      const operationsCenterLink = page.locator('a:has-text("Operations Center")').first()

      if (await operationsCenterLink.count() > 0) {
        const href = await operationsCenterLink.getAttribute('href')
        console.log(`  Link href: ${href}`)

        // Check if link is enabled and visible
        const isVisible = await operationsCenterLink.isVisible()
        const isEnabled = await operationsCenterLink.isEnabled()
        console.log(`  Visible: ${isVisible}, Enabled: ${isEnabled}`)

        if (isVisible) {
          console.log('🖱️ Clicking Operations Center link...')
          await operationsCenterLink.click()
          await page.waitForTimeout(1000)

          const newUrl = page.url()
          console.log(`📍 After click, URL: ${newUrl}`)

          // Check if navigation happened
          if (newUrl.includes('/tenants/operations-center')) {
            console.log('✅ Successfully navigated to Operations Center')
          } else {
            console.log('❌ Navigation did not occur')
          }
        } else {
          console.log('❌ Operations Center link is not visible')
        }
      } else {
        console.log('❌ Operations Center link not found')
      }
    } else {
      console.log('❌ Operations Center button not found')
    }

    // Take a screenshot for debugging
    await page.screenshot({ path: 'test-results/operations-center-test.png', fullPage: true })
    console.log('📸 Screenshot saved to test-results/operations-center-test.png')

    // Log final page state
    console.log('\n📊 Final Page State:')
    console.log(`  URL: ${page.url()}`)
    console.log(`  Title: ${await page.title()}`)

    // Get all navigation links
    const allLinks = await page.locator('nav a').all()
    console.log(`  Total navigation links: ${allLinks.length}`)
  })
})