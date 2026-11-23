import { test, expect } from '@playwright/test'

test.describe('Property Creation Flow', () => {
  // Helper to login before each test
  test.beforeEach(async ({ page }) => {
    // Login with admin credentials
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for dashboard to load
    await page.waitForURL('**/dashboard', { timeout: 10000 })
  })

  test('should navigate to property creation form', async ({ page }) => {
    // Click on Properties in sidebar
    await page.click('text=Properties')
    await page.waitForURL('**/properties', { timeout: 5000 })
    
    // Click Add Property button
    await page.click('text=Add Property')
    await page.waitForURL('**/properties/create', { timeout: 5000 })
    
    // Verify we're on the create property page
    await expect(page.locator('h1')).toContainText('Create Property')
    await expect(page.locator('text=Add a new property to your portfolio')).toBeVisible()
  })

  test('should display form with correct fields', async ({ page }) => {
    // Navigate to create property page
    await page.goto('/properties/create')
    
    // Check Basic Information section
    await expect(page.locator('text=Basic Information')).toBeVisible()
    
    // Check required fields are present
    await expect(page.locator('label:has-text("Property Title")')).toBeVisible()
    await expect(page.locator('label:has-text("Property Type")')).toBeVisible()
    await expect(page.locator('label:has-text("Status")')).toBeVisible()
    await expect(page.locator('label:has-text("Price")')).toBeVisible()
    await expect(page.locator('label:has-text("Currency")')).toBeVisible()
    await expect(page.locator('label:has-text("Description")')).toBeVisible()
    
    // Check Location section
    await expect(page.locator('text=Location')).toBeVisible()
    await expect(page.locator('label:has-text("Address")')).toBeVisible()
    await expect(page.locator('label:has-text("City")')).toBeVisible()
    await expect(page.locator('label:has-text("Region")')).toBeVisible()
    
    // Check Property Details section
    await expect(page.locator('text=Property Details')).toBeVisible()
    await expect(page.locator('label:has-text("Bedrooms")')).toBeVisible()
    await expect(page.locator('label:has-text("Bathrooms")')).toBeVisible()
    await expect(page.locator('label:has-text("Area")')).toBeVisible()
  })

  test('should validate required fields', async ({ page }) => {
    await page.goto('/properties/create')
    
    // Try to submit without filling required fields
    await page.click('button:has-text("Create Property")')
    
    // Check for HTML5 validation messages (browser native)
    const titleInput = page.locator('input[id="title"]')
    const isInvalid = await titleInput.evaluate((el: HTMLInputElement) => !el.validity.valid)
    expect(isInvalid).toBeTruthy()
  })

  test('should create property successfully with valid data', async ({ page }) => {
    await page.goto('/properties/create')
    
    // Fill in basic information
    await page.fill('input[id="title"]', 'Test Villa in Dakar')
    await page.selectOption('select[id="type"]', 'house')
    await page.selectOption('select[id="status"]', 'available')
    await page.fill('input[id="price"]', '250000000')
    await page.selectOption('select[id="currency"]', 'XOF')
    await page.fill('textarea', 'Beautiful villa with ocean view, 5 bedrooms, swimming pool and garden.')
    
    // Fill in location
    await page.fill('input[id="address"]', '123 Test Street')
    await page.fill('input[id="city"]', 'Dakar')
    await page.fill('input[id="region"]', 'Dakar Region')
    await page.fill('input[id="postalCode"]', '10000')
    
    // Fill in property details
    await page.fill('input[id="bedrooms"]', '5')
    await page.fill('input[id="bathrooms"]', '3')
    await page.fill('input[id="area"]', '450')
    await page.fill('input[id="yearBuilt"]', '2022')
    
    // Check some features
    const hasParkingCheckbox = page.locator('input[type="checkbox"][id="hasParking"]')
    if (await hasParkingCheckbox.isVisible()) {
      await hasParkingCheckbox.check()
    }
    
    const hasPoolCheckbox = page.locator('input[type="checkbox"][id="hasPool"]')
    if (await hasPoolCheckbox.isVisible()) {
      await hasPoolCheckbox.check()
    }
    
    // Submit the form
    await page.click('button:has-text("Create Property")')
    
    // Wait for either success or error
    try {
      // Check for success - might redirect to property list or show success message
      await Promise.race([
        page.waitForURL('**/properties', { timeout: 10000 }),
        page.waitForSelector('text=Property created successfully', { timeout: 10000 }),
        page.waitForSelector('text=Success', { timeout: 10000 })
      ])
      
      // If we're redirected to properties list, check if the new property appears
      if (page.url().includes('/properties')) {
        await expect(page.locator('text=Test Villa in Dakar')).toBeVisible({ timeout: 5000 })
      }
    } catch (error) {
      // If property creation fails, capture the error for debugging
      const errorMessage = await page.locator('text=error, text=failed, [role="alert"], .error, .alert-error').first().textContent()
      console.log('Property creation failed with error:', errorMessage)
      
      // Take a screenshot for debugging
      await page.screenshot({ path: 'test-results/property-creation-error.png', fullPage: true })
      
      // Check console for errors
      page.on('console', msg => {
        if (msg.type() === 'error') {
          console.log('Console error:', msg.text())
        }
      })
      
      // Let the test fail with the error message
      throw new Error(`Property creation failed: ${errorMessage || 'Unknown error'}`)
    }
  })

  test('should handle API errors gracefully', async ({ page }) => {
    await page.goto('/properties/create')
    
    // Intercept the API call to simulate an error
    await page.route('**/api/v1/properties', route => {
      route.fulfill({
        status: 500,
        contentType: 'application/json',
        body: JSON.stringify({
          error: 'Internal Server Error',
          message: 'Failed to create property'
        })
      })
    })
    
    // Fill in minimal required data
    await page.fill('input[id="title"]', 'Test Property')
    await page.selectOption('select[id="type"]', 'apartment')
    await page.selectOption('select[id="status"]', 'available')
    await page.fill('input[id="price"]', '100000')
    await page.selectOption('select[id="currency"]', 'USD')
    await page.fill('textarea', 'Test description')
    await page.fill('input[id="address"]', 'Test Address')
    await page.fill('input[id="city"]', 'Test City')
    await page.fill('input[id="region"]', 'Test Region')
    await page.fill('input[id="bedrooms"]', '2')
    await page.fill('input[id="bathrooms"]', '1')
    await page.fill('input[id="area"]', '100')
    
    // Submit the form
    await page.click('button:has-text("Create Property")')
    
    // Should show error message
    await expect(page.locator('text=Failed to create property, text=Error, text=Something went wrong').first()).toBeVisible({ timeout: 5000 })
  })

  test('should retain form data after validation error', async ({ page }) => {
    await page.goto('/properties/create')
    
    // Fill in some data but leave required fields empty
    await page.fill('input[id="title"]', 'Test Property Title')
    await page.selectOption('select[id="type"]', 'apartment')
    // Leave status empty (required)
    await page.fill('input[id="price"]', '150000')
    
    // Try to submit
    await page.click('button:has-text("Create Property")')
    
    // Form should not be submitted, data should be retained
    await expect(page.locator('input[id="title"]')).toHaveValue('Test Property Title')
    await expect(page.locator('select[id="type"]')).toHaveValue('apartment')
    await expect(page.locator('input[id="price"]')).toHaveValue('150000')
  })

  test('should have legible text in form inputs', async ({ page }) => {
    await page.goto('/properties/create')
    
    // Type in the title field
    const titleInput = page.locator('input[id="title"]')
    await titleInput.fill('Test Property with Readable Text')
    
    // Check that the text color is dark enough to be readable
    const textColor = await titleInput.evaluate((el) => {
      const styles = window.getComputedStyle(el)
      return styles.color
    })
    
    // Parse RGB values
    const rgbMatch = textColor.match(/rgb\((\d+),\s*(\d+),\s*(\d+)\)/)
    if (rgbMatch) {
      const [, r, g, b] = rgbMatch.map(Number)
      
      // Calculate relative luminance
      const luminance = (0.299 * r + 0.587 * g + 0.114 * b) / 255
      
      // Text should be dark (luminance < 0.5 for good contrast on white background)
      expect(luminance).toBeLessThan(0.5)
    } else {
      // If we can't parse the color, at least check it's not transparent or too light
      expect(textColor).not.toContain('rgba(0, 0, 0, 0)')
      expect(textColor).not.toContain('transparent')
    }
    
    // Visual check - text should be visible
    await expect(titleInput).toHaveValue('Test Property with Readable Text')
    await expect(titleInput).toBeVisible()
  })
})