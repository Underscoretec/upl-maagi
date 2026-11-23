import { test, expect } from '@playwright/test'

test.describe('Properties Screen Fixes', () => {
  test.beforeEach(async ({ page }) => {
    // Set up mock authentication
    await page.goto('/')
    await page.evaluate(() => {
      localStorage.setItem('token', 'demo-token-123')
    })
  })

  test('Debug Properties List View', async ({ page }) => {
    console.log('Testing Properties List View...')
    
    const consoleMessages: string[] = []
    const jsErrors: string[] = []
    
    // Capture console messages
    page.on('console', msg => {
      const text = msg.text()
      consoleMessages.push(`${msg.type()}: ${text}`)
      if (msg.type() === 'error' || msg.type() === 'warning') {
        console.log(`Console ${msg.type()}: ${text}`)
      }
    })
    
    // Capture JavaScript errors
    page.on('pageerror', error => {
      jsErrors.push(error.message)
      console.log('JavaScript error:', error.message)
    })
    
    // Navigate to properties list
    await page.goto('/properties')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)
    
    // Take screenshot
    await page.screenshot({ path: 'test-results/properties-list-debug.png', fullPage: true })
    
    // Check page content
    const bodyText = await page.locator('body').textContent()
    console.log('Page URL:', page.url())
    console.log('Body text preview:', bodyText?.substring(0, 500))
    
    // Check for specific elements
    const elements = {
      h1: await page.locator('h1').count(),
      hasPropertiesTitle: await page.locator('text="Properties"').count(),
      hasPropertyCards: await page.locator('[class*="property-card"], [class*="PropertyCard"]').count(),
      hasTable: await page.locator('table').count(),
      hasEmptyState: await page.locator('text="No properties"').count(),
      hasCreateButton: await page.locator('text="Create Property"').count(),
      hasSearchInput: await page.locator('input[type="text"]').count(),
      hasFilterButton: await page.locator('button:has-text("Filter")').count(),
      hasLoadingSpinner: await page.locator('.animate-spin').count(),
      errorElements: await page.locator('.error, [class*="error"]').count()
    }
    
    console.log('Elements found:', elements)
    console.log('JavaScript errors:', jsErrors)
    console.log('Console errors/warnings:', consoleMessages.filter(m => m.startsWith('error:') || m.startsWith('warning:')))
    
    // Check if PropertyList component is rendered
    const hasPropertyList = await page.locator('[class*="PropertyList"], [data-component="PropertyList"]').count()
    console.log('PropertyList component rendered:', hasPropertyList > 0)
    
    // Check network requests
    const apiCalls: string[] = []
    page.on('request', request => {
      if (request.url().includes('/api/')) {
        apiCalls.push(`${request.method()} ${request.url()}`)
      }
    })
    
    await page.waitForTimeout(1000)
    console.log('API calls made:', apiCalls)
    
    // Verify page is not empty
    expect(bodyText?.length).toBeGreaterThan(100)
  })

  test('Debug Properties Create View', async ({ page }) => {
    console.log('Testing Properties Create View...')
    
    const consoleMessages: string[] = []
    const jsErrors: string[] = []
    
    // Capture console messages
    page.on('console', msg => {
      const text = msg.text()
      consoleMessages.push(`${msg.type()}: ${text}`)
      if (msg.type() === 'error' || msg.type() === 'warning') {
        console.log(`Console ${msg.type()}: ${text}`)
      }
    })
    
    // Capture JavaScript errors
    page.on('pageerror', error => {
      jsErrors.push(error.message)
      console.log('JavaScript error:', error.message)
    })
    
    // Navigate to create property
    await page.goto('/properties/create')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)
    
    // Take screenshot
    await page.screenshot({ path: 'test-results/properties-create-debug.png', fullPage: true })
    
    // Check page content
    const bodyText = await page.locator('body').textContent()
    console.log('Page URL:', page.url())
    console.log('Body text preview:', bodyText?.substring(0, 500))
    
    // Check for form elements
    const formElements = {
      h1: await page.locator('h1').count(),
      hasCreateTitle: await page.locator('text="Create Property", text="Add Property"').count(),
      forms: await page.locator('form').count(),
      textInputs: await page.locator('input[type="text"]').count(),
      numberInputs: await page.locator('input[type="number"]').count(),
      selects: await page.locator('select').count(),
      textareas: await page.locator('textarea').count(),
      submitButton: await page.locator('button[type="submit"]').count(),
      cancelButton: await page.locator('button:has-text("Cancel")').count(),
      hasPropertyForm: await page.locator('[class*="PropertyForm"], [data-component="PropertyForm"]').count(),
      errorMessages: await page.locator('.error-message, [class*="error"]').count()
    }
    
    console.log('Form elements found:', formElements)
    console.log('JavaScript errors:', jsErrors)
    console.log('Console errors/warnings:', consoleMessages.filter(m => m.startsWith('error:') || m.startsWith('warning:')))
    
    // Check if form is interactive
    if (formElements.textInputs > 0) {
      const firstInput = page.locator('input[type="text"]').first()
      await firstInput.click()
      await firstInput.type('Test')
      const value = await firstInput.inputValue()
      console.log('Form is interactive:', value === 'Test')
    }
    
    // Verify page is not empty
    expect(bodyText?.length).toBeGreaterThan(100)
  })

  test('Fix and verify Properties screens', async ({ page }) => {
    // First check Properties list
    await page.goto('/properties')
    await page.waitForLoadState('networkidle')
    
    const listBodyText = await page.locator('body').textContent()
    const hasPropertiesContent = listBodyText?.includes('Properties') || false
    
    console.log('Properties list has content:', hasPropertiesContent)
    
    // Then check Create Property
    await page.goto('/properties/create')
    await page.waitForLoadState('networkidle')
    
    const createBodyText = await page.locator('body').textContent()
    const hasCreateContent = createBodyText?.includes('Property') || false
    
    console.log('Create Property has content:', hasCreateContent)
    
    // Take final screenshots
    await page.goto('/properties')
    await page.waitForTimeout(1000)
    await page.screenshot({ path: 'test-results/properties-list-final.png', fullPage: true })
    
    await page.goto('/properties/create')
    await page.waitForTimeout(1000)
    await page.screenshot({ path: 'test-results/properties-create-final.png', fullPage: true })
    
    // Assertions
    expect(hasPropertiesContent).toBe(true)
    expect(hasCreateContent).toBe(true)
  })
})