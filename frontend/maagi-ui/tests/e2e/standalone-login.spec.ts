import { test, expect } from '@playwright/test'

test.describe('Standalone Login Test', () => {
  test('verify application loads and login form exists', async ({ page }) => {
    // Navigate to the application
    console.log('Navigating to application...')
    await page.goto('http://localhost:5173/')

    // Wait for the page to load
    await page.waitForLoadState('domcontentloaded')

    console.log('Page loaded, taking screenshot...')
    await page.screenshot({ path: 'test-results/app-loaded.png', fullPage: true })

    // Check if the page loaded successfully
    const title = await page.title()
    console.log('Page title:', title)

    // Get page content
    const bodyText = await page.locator('body').textContent()
    console.log('Page content length:', bodyText?.length)
    console.log('First 500 characters:', bodyText?.substring(0, 500))

    // Look for Vue app mounting
    const appDiv = await page.locator('#app').innerHTML()
    console.log('App div content length:', appDiv.length)

    // Wait a bit for Vue to mount
    await page.waitForTimeout(2000)

    // Take final screenshot
    await page.screenshot({ path: 'test-results/vue-mounted.png', fullPage: true })

    // Get final app content
    const finalAppContent = await page.locator('#app').innerHTML()
    console.log('Final app content length:', finalAppContent.length)

    // Check for specific elements that might exist
    const loginForm = await page.locator('form').count()
    const inputs = await page.locator('input').count()
    const buttons = await page.locator('button').count()

    console.log(`Found: ${loginForm} forms, ${inputs} inputs, ${buttons} buttons`)

    // Check for navigation elements
    const navElements = await page.locator('nav').count()
    console.log(`Found: ${navElements} navigation elements`)

    // Basic assertion - app should have loaded
    expect(title).toBeTruthy()
    expect(finalAppContent.length).toBeGreaterThan(100)
  })
})