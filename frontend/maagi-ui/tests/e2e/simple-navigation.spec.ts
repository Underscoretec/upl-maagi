import { test, expect } from '@playwright/test'

test.describe('Simple Navigation Test', () => {
  test('should access login page and basic navigation', async ({ page }) => {
    // Navigate to application
    await page.goto('http://localhost:5173/')

    // Check if we're on login page or dashboard
    const url = page.url()

    if (url.includes('/login')) {
      // We're on login page
      console.log('On login page')

      // Try to login
      await page.fill('input[type="email"]', 'manager@maagi-demo.com')
      await page.fill('input[type="password"]', 'password123')

      // Look for submit button
      const submitButton = page.locator('button[type="submit"]')
      if (await submitButton.isVisible()) {
        await submitButton.click()
        console.log('Clicked login button')

        // Wait a bit for navigation
        await page.waitForTimeout(3000)
      }
    }

    // Check current URL
    const currentUrl = page.url()
    console.log('Current URL:', currentUrl)

    // Check for any navigation element
    const navElement = page.locator('nav').first()
    if (await navElement.isVisible({ timeout: 5000 })) {
      console.log('Navigation element found')

      // Count navigation items
      const navLinks = page.locator('nav a')
      const count = await navLinks.count()
      console.log(`Found ${count} navigation links`)

      // List all navigation links
      for (let i = 0; i < count; i++) {
        const text = await navLinks.nth(i).textContent()
        console.log(`Nav link ${i}: ${text}`)
      }
    } else {
      console.log('No navigation element found')

      // Check what's on the page
      const bodyText = await page.locator('body').textContent()
      console.log('Page content preview:', bodyText?.substring(0, 200))
    }

    // Take a screenshot for debugging
    await page.screenshot({ path: 'test-results/navigation-test.png', fullPage: true })

    // Basic assertion - page should load
    await expect(page).toHaveURL(/.*localhost:5173.*/)
  })
})