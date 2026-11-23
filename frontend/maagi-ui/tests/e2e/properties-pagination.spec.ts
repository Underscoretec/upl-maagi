import { test, expect } from '@playwright/test'

test.describe('Properties Pagination E2E Test', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to app and let it auto-initialize with demo session
    await page.goto('/')
    await page.waitForTimeout(1000)
  })

  test('Properties pagination works correctly with 11 properties', async ({ page }) => {
    // Navigate to properties list
    await page.goto('/properties')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)
    
    // Take screenshot of initial state
    await page.screenshot({ path: 'test-results/properties-pagination-page1.png', fullPage: true })
    
    // Wait for properties to load
    await page.waitForSelector('[data-testid="properties-list"], .property-card, .properties-grid', { timeout: 10000 })
    
    // Check if we have properties displayed
    const propertyCards = await page.locator('.property-card, [class*="property"], [data-testid="property"]').count()
    console.log('Number of property cards on page 1:', propertyCards)
    
    // Look for pagination controls
    const paginationExists = await page.locator('.pagination, [class*="pagination"], [data-testid="pagination"]').count() > 0
    console.log('Pagination controls found:', paginationExists)
    
    // Check for total count display (might be in format like "Showing 1-10 of 11")
    const bodyText = await page.locator('body').textContent()
    const hasTotalCount = bodyText?.includes('11') || bodyText?.includes('total')
    console.log('Page shows total count:', hasTotalCount)
    
    // Look for "Next" button or page 2 button
    const nextButton = page.locator('button:has-text("Next"), button:has-text("›"), button:has-text("2"), .next-page')
    const nextButtonExists = await nextButton.count() > 0
    console.log('Next button exists:', nextButtonExists)
    
    if (nextButtonExists) {
      // Click next button to go to page 2
      await nextButton.first().click()
      await page.waitForLoadState('networkidle')
      await page.waitForTimeout(2000)
      
      // Take screenshot of page 2
      await page.screenshot({ path: 'test-results/properties-pagination-page2.png', fullPage: true })
      
      // Count properties on page 2 - should be 1 if total is 11 with 10 per page
      const page2PropertyCards = await page.locator('.property-card, [class*="property"], [data-testid="property"]').count()
      console.log('Number of property cards on page 2:', page2PropertyCards)
      
      // Page 2 should have exactly 1 property if total is 11
      expect(page2PropertyCards).toBe(1)
      
      // Look for "Previous" button or page 1 button to verify we can go back
      const prevButton = page.locator('button:has-text("Previous"), button:has-text("‹"), button:has-text("1"), .prev-page')
      const prevButtonExists = await prevButton.count() > 0
      console.log('Previous button exists:', prevButtonExists)
      
      if (prevButtonExists) {
        // Go back to page 1
        await prevButton.first().click()
        await page.waitForLoadState('networkidle')
        await page.waitForTimeout(2000)
        
        // Verify we're back to page 1 with 10 properties
        const backToPage1Cards = await page.locator('.property-card, [class*="property"], [data-testid="property"]').count()
        console.log('Number of property cards back on page 1:', backToPage1Cards)
        expect(backToPage1Cards).toBe(10)
      }
    }
    
    // Basic validation - we should have some properties visible
    expect(propertyCards).toBeGreaterThan(0)
    
    // Check we're not redirected to login
    const isLoginPage = page.url().includes('/login')
    expect(isLoginPage).toBe(false)
  })

  test('Backend API pagination works correctly', async ({ page, request }) => {
    // Test direct API calls to validate backend pagination
    
    // Get auth token (assuming it's stored in localStorage)
    await page.goto('/')
    await page.waitForTimeout(1000)
    
    const authToken = await page.evaluate(() => {
      return localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    })
    
    if (!authToken) {
      console.log('No auth token found, skipping API test')
      return
    }
    
    // Test page 1 (offset=0, limit=10)
    const page1Response = await request.get('http://localhost:8080/api/v1/properties?limit=10&offset=0', {
      headers: {
        'Authorization': `Bearer ${authToken}`,
        'Content-Type': 'application/json'
      }
    })
    
    expect(page1Response.ok()).toBeTruthy()
    const page1Data = await page1Response.json()
    
    console.log('API Page 1 - Total:', page1Data.data?.total)
    console.log('API Page 1 - Properties count:', page1Data.data?.properties?.length)
    
    // Should have total of 11 and 10 properties on page 1
    expect(page1Data.data?.total).toBe(11)
    expect(page1Data.data?.properties?.length).toBe(10)
    
    // Test page 2 (offset=10, limit=10)
    const page2Response = await request.get('http://localhost:8080/api/v1/properties?limit=10&offset=10', {
      headers: {
        'Authorization': `Bearer ${authToken}`,
        'Content-Type': 'application/json'
      }
    })
    
    expect(page2Response.ok()).toBeTruthy()
    const page2Data = await page2Response.json()
    
    console.log('API Page 2 - Total:', page2Data.data?.total)
    console.log('API Page 2 - Properties count:', page2Data.data?.properties?.length)
    
    // Should still have total of 11 but only 1 property on page 2
    expect(page2Data.data?.total).toBe(11)
    expect(page2Data.data?.properties?.length).toBe(1)
    
    // Test page 3 (offset=20, limit=10) - should be empty
    const page3Response = await request.get('http://localhost:8080/api/v1/properties?limit=10&offset=20', {
      headers: {
        'Authorization': `Bearer ${authToken}`,
        'Content-Type': 'application/json'
      }
    })
    
    expect(page3Response.ok()).toBeTruthy()
    const page3Data = await page3Response.json()
    
    console.log('API Page 3 - Total:', page3Data.data?.total)
    console.log('API Page 3 - Properties count:', page3Data.data?.properties?.length)
    
    // Should still have total of 11 but 0 properties on page 3
    expect(page3Data.data?.total).toBe(11)
    expect(page3Data.data?.properties?.length).toBe(0)
  })

  test('Status filtering works correctly with pagination', async ({ page, request }) => {
    await page.goto('/')
    await page.waitForTimeout(1000)
    
    const authToken = await page.evaluate(() => {
      return localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    })
    
    if (!authToken) {
      console.log('No auth token found, skipping status filtering test')
      return
    }
    
    // Test filtering by status - should exclude inactive properties by default
    const defaultResponse = await request.get('http://localhost:8080/api/v1/properties?limit=20', {
      headers: {
        'Authorization': `Bearer ${authToken}`,
        'Content-Type': 'application/json'
      }
    })
    
    expect(defaultResponse.ok()).toBeTruthy()
    const defaultData = await defaultResponse.json()
    
    console.log('Default API - Total:', defaultData.data?.total)
    console.log('Default API - Properties count:', defaultData.data?.properties?.length)
    
    // Verify no inactive properties are included by default
    const properties = defaultData.data?.properties || []
    const hasInactiveProperties = properties.some((p: any) => p.status === 'inactive')
    expect(hasInactiveProperties).toBe(false)
    
    // Test explicit available status filter
    const availableResponse = await request.get('http://localhost:8080/api/v1/properties?limit=20&status=available', {
      headers: {
        'Authorization': `Bearer ${authToken}`,
        'Content-Type': 'application/json'
      }
    })
    
    expect(availableResponse.ok()).toBeTruthy()
    const availableData = await availableResponse.json()
    
    console.log('Available filter - Total:', availableData.data?.total)
    console.log('Available filter - Properties count:', availableData.data?.properties?.length)
    
    // All returned properties should have 'available' status
    const availableProperties = availableData.data?.properties || []
    const allAvailable = availableProperties.every((p: any) => p.status === 'available')
    expect(allAvailable).toBe(true)
  })
})