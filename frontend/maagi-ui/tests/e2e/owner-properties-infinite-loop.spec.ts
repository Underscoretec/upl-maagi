import { test, expect } from '@playwright/test'

test.describe('Owner Properties Tab - Infinite Loop Fix', () => {
  test.beforeEach(async ({ page }) => {
    // Login as admin
    await page.goto('http://localhost:5173/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')

    // Wait for dashboard to load
    await page.waitForURL('**/dashboard')
    await expect(page.locator('text=Dashboard')).toBeVisible()
  })

  test('should load owner properties only once and not create infinite loop', async ({ page }) => {
    // Track API calls
    const apiCalls: string[] = []

    page.on('request', request => {
      const url = request.url()
      // Monitor both new RESTful endpoint and legacy endpoint
      if (url.includes('/owners/') && url.includes('/properties')) {
        const timestamp = new Date().toISOString()
        apiCalls.push(`${timestamp}: ${request.method()} ${url}`)
        console.log(`API Call detected: ${request.method()} ${url}`)
      }
    })

    // Navigate to owners list
    await page.goto('http://localhost:5173/owners')
    await page.waitForLoadState('networkidle')

    // Find and click on first owner
    const firstOwnerLink = page.locator('a[href*="/owners/"]').first()
    await expect(firstOwnerLink).toBeVisible()
    await firstOwnerLink.click()

    // Wait for owner detail page to load
    await page.waitForURL('**/owners/**')
    await page.waitForLoadState('networkidle')

    // Click on Properties tab
    const propertiesTab = page.locator('button:has-text("Properties"), button:has-text("Biens")')
    await expect(propertiesTab).toBeVisible()
    await propertiesTab.click()

    // Wait for properties to load
    await page.waitForTimeout(2000)

    // Initial API calls count
    const initialCallCount = apiCalls.length
    console.log(`Initial API calls count: ${initialCallCount}`)
    console.log('API calls made:', apiCalls)

    // Wait for 5 seconds and check if more calls are made
    await page.waitForTimeout(5000)

    const finalCallCount = apiCalls.length
    console.log(`Final API calls count after 5 seconds: ${finalCallCount}`)
    console.log('All API calls:', apiCalls)

    // Assert: Should have made at most 1 API call
    expect(apiCalls.length).toBeLessThanOrEqual(1)

    // If more than 1 call was made, it's an infinite loop
    if (apiCalls.length > 1) {
      throw new Error(`INFINITE LOOP DETECTED: Made ${apiCalls.length} API calls instead of 1:\n${apiCalls.join('\n')}`)
    }
  })

  test('should not reload properties when switching tabs back and forth', async ({ page }) => {
    const apiCalls: string[] = []

    page.on('request', request => {
      const url = request.url()
      // Monitor both new RESTful endpoint and legacy endpoint
      if (url.includes('/owners/') && url.includes('/properties')) {
        apiCalls.push(`${new Date().toISOString()}: ${request.method()} ${url}`)
        console.log(`API Call: ${url}`)
      }
    })

    // Navigate to owner detail
    await page.goto('http://localhost:5173/owners')
    await page.waitForLoadState('networkidle')

    const firstOwnerLink = page.locator('a[href*="/owners/"]').first()
    await firstOwnerLink.click()
    await page.waitForURL('**/owners/**')

    // Click Properties tab
    const propertiesTab = page.locator('button:has-text("Properties"), button:has-text("Biens")')
    await propertiesTab.click()
    await page.waitForTimeout(2000)

    const callsAfterFirstLoad = apiCalls.length
    console.log(`API calls after first load: ${callsAfterFirstLoad}`)

    // Switch to Overview tab
    const overviewTab = page.locator('button:has-text("Overview"), button:has-text("Aperçu")')
    await overviewTab.click()
    await page.waitForTimeout(1000)

    // Switch back to Properties tab
    await propertiesTab.click()
    await page.waitForTimeout(2000)

    // Switch again to Overview
    await overviewTab.click()
    await page.waitForTimeout(1000)

    // Switch back to Properties again
    await propertiesTab.click()
    await page.waitForTimeout(2000)

    const finalCalls = apiCalls.length
    console.log(`Final API calls after multiple tab switches: ${finalCalls}`)
    console.log('All calls:', apiCalls)

    // Should still be only 1 call due to KeepAlive
    expect(apiCalls.length).toBeLessThanOrEqual(1)

    if (apiCalls.length > 1) {
      throw new Error(`KeepAlive not working: Made ${apiCalls.length} API calls when switching tabs:\n${apiCalls.join('\n')}`)
    }
  })

  test('should show empty state when owner has no properties', async ({ page }) => {
    // Navigate to owner detail
    await page.goto('http://localhost:5173/owners')
    await page.waitForLoadState('networkidle')

    const firstOwnerLink = page.locator('a[href*="/owners/"]').first()
    await firstOwnerLink.click()
    await page.waitForURL('**/owners/**')

    // Click Properties tab
    const propertiesTab = page.locator('button:has-text("Properties"), button:has-text("Biens")')
    await propertiesTab.click()

    // Wait for content to load
    await page.waitForTimeout(2000)

    // Check for either properties or empty state
    const hasProperties = await page.locator('.grid-cols-1.md\\:grid-cols-2.lg\\:grid-cols-3').isVisible().catch(() => false)
    const hasEmptyState = await page.locator('text=/No properties|Aucune propriété/i').isVisible().catch(() => false)

    // One of them should be visible
    expect(hasProperties || hasEmptyState).toBe(true)

    console.log(`Properties visible: ${hasProperties}`)
    console.log(`Empty state visible: ${hasEmptyState}`)
  })

  test('should log component lifecycle to debug issue', async ({ page }) => {
    // Expose console logs
    page.on('console', msg => {
      if (msg.text().includes('loadProperties') ||
          msg.text().includes('OwnerPropertiesTab') ||
          msg.text().includes('fetchOwnerProperties')) {
        console.log(`Browser console: ${msg.text()}`)
      }
    })

    // Navigate to owner detail
    await page.goto('http://localhost:5173/owners')
    await page.waitForLoadState('networkidle')

    const firstOwnerLink = page.locator('a[href*="/owners/"]').first()
    await firstOwnerLink.click()
    await page.waitForURL('**/owners/**')

    // Click Properties tab
    const propertiesTab = page.locator('button:has-text("Properties"), button:has-text("Biens")')
    await propertiesTab.click()

    // Wait and observe
    await page.waitForTimeout(5000)
  })
})
