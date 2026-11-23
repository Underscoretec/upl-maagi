import { test, expect } from '@playwright/test'

test.describe('Renter Maintenance Request - Form Submission', () => {
  test.beforeEach(async ({ page }) => {
    // Set up API interceptors for authentication
    await page.route('**/api/v1/auth/login', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            token: 'mock-renter-jwt-token',
            user: {
              id: 'renter-001',
              email: 'renter@test.maagi.com',
              firstName: 'John',
              lastName: 'Renter',
              userType: 'renter',
              roles: ['renter'],
              uiProfile: 'RENTER_PORTAL'
            }
          }
        })
      })
    })

    // Mock the lease API to return an active lease with propertyId
    await page.route('**/api/v1/rental/leases?*', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            data: [{
              id: 'lease-renter-001',
              propertyId: '550e8400-e29b-41d4-a716-446655440400',
              propertyName: '123 Test Street, Unit 4B',
              tenantId: 'renter-001',
              tenantName: 'John Renter',
              status: 'active',
              startDate: '2024-01-01',
              endDate: '2024-12-31',
              rentAmount: 1200
            }],
            total: 1,
            page: 1,
            limit: 10
          }
        })
      })
    })

    // Login as renter
    await page.goto('/login')
    await page.fill('input[type="email"]', 'renter@test.maagi.com')
    await page.fill('input[type="password"]', 'TestRenter123!')
    await page.click('button[type="submit"]')
    
    // Wait for navigation to renter dashboard
    try {
      await page.waitForURL('**/dashboard', { timeout: 5000 })
    } catch (error) {
      console.warn('Dashboard navigation timeout, continuing with test')
    }
  })

  test('should display proper translations for dropdown options', async ({ page }) => {
    // Navigate to maintenance request page
    await page.goto('/renter/maintenance/request')
    
    // Wait for property loading to complete
    await page.waitForTimeout(2000)
    
    // Check that category dropdown has translated options
    const categorySelect = page.locator('select[required]').first()
    await expect(categorySelect.locator('option[value="plumbing"]')).toHaveText('Plumbing')
    await expect(categorySelect.locator('option[value="electrical"]')).toHaveText('Electrical')
    await expect(categorySelect.locator('option[value="hvac"]')).toHaveText('HVAC')
    await expect(categorySelect.locator('option[value="appliances"]')).toHaveText('Appliances')
    
    // Check that priority dropdown has translated options
    const prioritySelect = page.locator('select[required]').nth(1)
    await expect(prioritySelect.locator('option[value="low"]')).toHaveText('Low')
    await expect(prioritySelect.locator('option[value="medium"]')).toHaveText('Medium')
    await expect(prioritySelect.locator('option[value="high"]')).toHaveText('High')
    await expect(prioritySelect.locator('option[value="urgent"]')).toHaveText('Urgent')
  })

  test('should submit maintenance request without images (JSON path)', async ({ page }) => {
    let capturedRequest: any = null
    let usedFormData = false
    
    // Capture the request payload and track which path was used
    await page.route('**/api/v1/maintenance/requests', async route => {
      if (route.request().method() === 'POST') {
        const contentType = route.request().headers()['content-type']
        
        if (contentType?.includes('multipart/form-data')) {
          usedFormData = true
          console.log('API used FormData path')
        } else {
          usedFormData = false
          console.log('API used JSON path')
          capturedRequest = await route.request().postDataJSON()
        }
        
        await route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify({
            data: {
              id: 'maint-renter-001',
              propertyId: '550e8400-e29b-41d4-a716-446655440400',
              title: 'Test HVAC Request',
              description: 'Testing form submission without images',
              category: 'hvac',
              priority: 'medium',
              urgency: 'routine',
              location: 'Kitchen',
              status: 'submitted',
              tenantVisible: true,
              warrantyIssue: false,
              createdAt: new Date().toISOString()
            }
          })
        })
      }
    })

    // Navigate to maintenance request page
    await page.goto('/renter/maintenance/request')
    await page.waitForTimeout(2000)
    
    // Fill out required fields (no images)
    await page.fill('input[placeholder*="Brief description"]', 'Test HVAC Request')
    await page.selectOption('select[required]', 'hvac')
    await page.selectOption('select[required]:nth-of-type(2)', 'medium')
    await page.fill('textarea[required]', 'Testing form submission without images')
    await page.fill('input[placeholder*="location"]', 'Kitchen')
    
    // Submit the form
    await page.click('button[type="submit"]')
    await page.waitForTimeout(2000)
    
    // Verify that JSON path was used (not FormData)
    expect(usedFormData).toBe(false)
    
    // Verify the request payload
    expect(capturedRequest).toBeTruthy()
    expect(capturedRequest.propertyId).toBe('550e8400-e29b-41d4-a716-446655440400')
    expect(capturedRequest.title).toBe('Test HVAC Request')
    expect(capturedRequest.description).toBe('Testing form submission without images')
    expect(capturedRequest.category).toBe('hvac')
    expect(capturedRequest.priority).toBe('medium')
    expect(capturedRequest.urgency).toBe('routine')
    expect(capturedRequest.location).toBe('Kitchen')
    expect(capturedRequest.tenantVisible).toBe(true)
    expect(capturedRequest.warrantyIssue).toBe(false)
    expect(capturedRequest.images).toEqual([]) // Empty array, not undefined or with empty objects
    
    // Verify success message
    await expect(page.locator('text=Request Submitted Successfully')).toBeVisible()
  })

  test('should submit maintenance request with images (FormData path)', async ({ page }) => {
    let usedFormData = false
    let capturedHeaders: any = {}
    
    // Capture the request and track which path was used
    await page.route('**/api/v1/maintenance/requests', async route => {
      if (route.request().method() === 'POST') {
        capturedHeaders = route.request().headers()
        const contentType = capturedHeaders['content-type']
        
        if (contentType?.includes('multipart/form-data')) {
          usedFormData = true
          console.log('API used FormData path with images')
        } else {
          usedFormData = false
          console.log('API used JSON path')
        }
        
        await route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify({
            data: {
              id: 'maint-renter-002',
              propertyId: '550e8400-e29b-41d4-a716-446655440400',
              status: 'submitted'
            }
          })
        })
      }
    })

    // Navigate to maintenance request page
    await page.goto('/renter/maintenance/request')
    await page.waitForTimeout(2000)
    
    // Fill out required fields
    await page.fill('input[placeholder*="Brief description"]', 'Plumbing Issue with Photo')
    await page.selectOption('select[required]', 'plumbing')
    await page.selectOption('select[required]:nth-of-type(2)', 'high')
    await page.fill('textarea[required]', 'Leaky faucet with photo evidence')
    await page.fill('input[placeholder*="location"]', 'Bathroom')
    
    // Create a mock image file and upload it
    const fileContent = Buffer.from('mock image content')
    await page.setInputFiles('input[type="file"]', {
      name: 'leak-photo.jpg',
      mimeType: 'image/jpeg',
      buffer: fileContent
    })
    
    // Wait for image preview to appear
    await expect(page.locator('.image-preview, img[src*="blob:"]')).toBeVisible()
    
    // Submit the form
    await page.click('button[type="submit"]')
    await page.waitForTimeout(2000)
    
    // Verify that FormData path was used (with images)
    expect(usedFormData).toBe(true)
    expect(capturedHeaders['content-type']).toContain('multipart/form-data')
    
    // Verify success message
    await expect(page.locator('text=Request Submitted Successfully')).toBeVisible()
  })

  test('should map priority to urgency correctly', async ({ page }) => {
    const testCases = [
      { priority: 'low', expectedUrgency: 'planned' },
      { priority: 'medium', expectedUrgency: 'routine' },
      { priority: 'high', expectedUrgency: 'urgent' },
      { priority: 'urgent', expectedUrgency: 'emergency' }
    ]
    
    for (const testCase of testCases) {
      let capturedRequest: any = null
      
      // Reset the route for each test case
      await page.route('**/api/v1/maintenance/requests', async route => {
        if (route.request().method() === 'POST') {
          capturedRequest = await route.request().postDataJSON()
          await route.fulfill({
            status: 201,
            contentType: 'application/json',
            body: JSON.stringify({
              data: { id: `test-${testCase.priority}`, status: 'submitted' }
            })
          })
        }
      })

      // Navigate to fresh form
      await page.goto('/renter/maintenance/request')
      await page.waitForTimeout(1000)
      
      // Fill form with specific priority
      await page.fill('input[placeholder*="Brief description"]', `Test ${testCase.priority} priority`)
      await page.selectOption('select[required]', 'electrical')
      await page.selectOption('select[required]:nth-of-type(2)', testCase.priority)
      await page.fill('textarea[required]', `Testing ${testCase.priority} priority mapping`)
      
      // Submit
      await page.click('button[type="submit"]')
      await page.waitForTimeout(1000)
      
      // Verify priority to urgency mapping
      expect(capturedRequest).toBeTruthy()
      expect(capturedRequest.priority).toBe(testCase.priority)
      expect(capturedRequest.urgency).toBe(testCase.expectedUrgency)
    }
  })

  test('should handle API errors gracefully', async ({ page }) => {
    // Mock maintenance submission to return 400 error
    await page.route('**/api/v1/maintenance/requests', async route => {
      if (route.request().method() === 'POST') {
        await route.fulfill({
          status: 400,
          contentType: 'application/json',
          body: JSON.stringify({
            error: 'Bad Request',
            message: 'Invalid request payload',
            details: 'Test error for form validation'
          })
        })
      }
    })

    // Navigate to maintenance request page
    await page.goto('/renter/maintenance/request')
    await page.waitForTimeout(2000)
    
    // Fill and submit form
    await page.fill('input[placeholder*="Brief description"]', 'Test Error Handling')
    await page.selectOption('select[required]', 'plumbing')
    await page.selectOption('select[required]:nth-of-type(2)', 'medium')
    await page.fill('textarea[required]', 'Testing error handling')
    
    // Submit
    await page.click('button[type="submit"]')
    await page.waitForTimeout(2000)
    
    // Should not show success message
    await expect(page.locator('text=Request Submitted Successfully')).not.toBeVisible()
    
    // Form should remain visible (no redirect)
    await expect(page.locator('h1:has-text("Submit Maintenance Request")')).toBeVisible()
  })

  test('should validate required fields', async ({ page }) => {
    // Navigate to maintenance request page
    await page.goto('/renter/maintenance/request')
    await page.waitForTimeout(2000)
    
    // Try to submit without filling required fields
    await page.click('button[type="submit"]')
    
    // Check HTML5 validation for required fields
    const titleField = page.locator('input[required][placeholder*="Brief description"]')
    const categoryField = page.locator('select[required]').first()
    const priorityField = page.locator('select[required]').nth(1)
    const descriptionField = page.locator('textarea[required]')
    
    // Check that at least one of the required fields is invalid
    const titleInvalid = await titleField.evaluate((el: HTMLInputElement) => !el.validity.valid)
    const categoryInvalid = await categoryField.evaluate((el: HTMLSelectElement) => !el.validity.valid)
    const priorityInvalid = await priorityField.evaluate((el: HTMLSelectElement) => !el.validity.valid)
    const descriptionInvalid = await descriptionField.evaluate((el: HTMLTextAreaElement) => !el.validity.valid)
    
    expect(titleInvalid || categoryInvalid || priorityInvalid || descriptionInvalid).toBeTruthy()
  })

  test('should load property information from active lease', async ({ page }) => {
    // Navigate to maintenance request page
    await page.goto('/renter/maintenance/request')
    
    // Wait for property loading
    await page.waitForTimeout(2000)
    
    // Should not show property loading error
    await expect(page.locator('text=No active lease found')).not.toBeVisible()
    await expect(page.locator('text=Unable to load property information')).not.toBeVisible()
    
    // Form should be accessible for input
    await expect(page.locator('h1:has-text("Submit Maintenance Request")')).toBeVisible()
    await expect(page.locator('input[placeholder*="Brief description"]')).toBeEnabled()
  })

  test('should prevent submission without property information', async ({ page }) => {
    // Mock lease API to return empty results
    await page.route('**/api/v1/rental/leases?*', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: { data: [], total: 0, page: 1, limit: 10 }
        })
      })
    })

    // Navigate to maintenance request page
    await page.goto('/renter/maintenance/request')
    await page.waitForTimeout(2000)
    
    // Should show property error
    await expect(page.locator('text=No active lease found. Please contact your property manager.')).toBeVisible()
    
    // Try to submit form anyway
    await page.fill('input[placeholder*="Brief description"]', 'Test without property')
    await page.selectOption('select[required]', 'other')
    await page.selectOption('select[required]:nth-of-type(2)', 'low')
    await page.fill('textarea[required]', 'Test')
    
    await page.click('button[type="submit"]')
    await page.waitForTimeout(1000)
    
    // Should show property error message
    await expect(page.locator('text=Property information not loaded')).toBeVisible()
  })

  test('should redirect to dashboard after successful submission', async ({ page }) => {
    // Mock successful submission
    await page.route('**/api/v1/maintenance/requests', async route => {
      if (route.request().method() === 'POST') {
        await route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify({
            data: { id: 'test-redirect', status: 'submitted' }
          })
        })
      }
    })

    // Navigate and submit form
    await page.goto('/renter/maintenance/request')
    await page.waitForTimeout(2000)
    
    await page.fill('input[placeholder*="Brief description"]', 'Test Redirect')
    await page.selectOption('select[required]', 'cleaning')
    await page.selectOption('select[required]:nth-of-type(2)', 'low')
    await page.fill('textarea[required]', 'Test redirect after submission')
    
    await page.click('button[type="submit"]')
    
    // Wait for redirect (3 seconds as per component)
    await page.waitForURL('**/dashboard', { timeout: 5000 })
    
    // Should be on renter dashboard
    await expect(page).toHaveURL(/.*\/(dashboard|renter)/)
  })
})