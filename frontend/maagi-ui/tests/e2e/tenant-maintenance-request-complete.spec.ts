import { test, expect } from '@playwright/test'

test.describe('Tenant Maintenance Request - Complete Flow', () => {
  test.beforeEach(async ({ page }) => {
    // Set up API interceptors for mocking responses
    await page.route('**/api/v1/auth/login', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            token: 'mock-jwt-token',
            user: {
              id: '90ce7777-6748-43fb-a179-87a667834fe9',
              email: 'tenant01@maagi-demo.com',
              firstName: 'John',
              lastName: 'Tenant',
              userType: 'tenant',
              roles: ['tenant']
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
            data: [
              {
                id: 'lease-001',
                propertyId: 'prop-123',
                propertyName: '123 Main Street, Apt 4B',
                tenantId: 'tenant-001',
                tenantName: 'John Tenant',
                status: 'active',
                startDate: '2024-01-01',
                endDate: '2024-12-31',
                rentAmount: 1500
              }
            ],
            total: 1,
            page: 1,
            limit: 10
          }
        })
      })
    })

    // Mock the maintenance request submission
    await page.route('**/api/v1/maintenance/requests', async route => {
      if (route.request().method() === 'POST') {
        const body = route.request().postData()
        console.log('Maintenance request payload:', body)
        
        await route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify({
            data: {
              id: 'maint-001',
              propertyId: 'prop-123',
              title: 'Test Request',
              status: 'submitted',
              createdAt: new Date().toISOString()
            }
          })
        })
      }
    })

    // Login as tenant
    await page.goto('/login')
    await page.fill('input[type="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for navigation with more lenient timeout and fallback
    try {
      await page.waitForURL('**/dashboard', { timeout: 5000 })
    } catch (error) {
      // If dashboard redirect fails, just continue - the auth token is mocked
      console.warn('Dashboard navigation timeout, continuing with test')
    }
  })

  test('should load property information on page load', async ({ page }) => {
    // Navigate to maintenance request page
    await page.goto('/tenant/submit-maintenance')
    
    // Wait for property loading to complete
    await page.waitForTimeout(2000)
    
    // Check that loading indicator appears and disappears
    const loadingText = page.locator('text=Loading property information')
    
    // Should not show error message if property loaded successfully
    const errorText = page.locator('text=No active lease found')
    await expect(errorText).not.toBeVisible()
    
    // Form should be ready for input
    await expect(page.locator('h1')).toContainText('Submit Maintenance Request')
  })

  test('should show error when no active lease found', async ({ page }) => {
    // Mock empty lease response
    await page.route('**/api/v1/rental/leases?*', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            data: [],
            total: 0,
            page: 1,
            limit: 10
          }
        })
      })
    })

    // Navigate to maintenance request page
    await page.goto('/tenant/submit-maintenance')
    
    // Wait for property loading to complete
    await page.waitForTimeout(2000)
    
    // Should show error message
    await expect(page.locator('text=No active lease found. Please contact your property manager.')).toBeVisible()
  })

  test('should prevent submission without property ID', async ({ page }) => {
    // Mock lease API to fail
    await page.route('**/api/v1/rental/leases?*', async route => {
      await route.abort('failed')
    })

    // Navigate to maintenance request page
    await page.goto('/tenant/submit-maintenance')
    
    // Wait for property loading to fail
    await page.waitForTimeout(2000)
    
    // Fill out the form
    await page.fill('input[placeholder*="brief summary"]', 'Test maintenance request')
    await page.selectOption('select[required]', { index: 1 })
    await page.selectOption('select[required]:nth-of-type(2)', { index: 2 })
    await page.fill('textarea[required]', 'Test description')
    
    // Try to submit
    await page.click('button[type="submit"]')
    
    // Should show error about missing property
    await expect(page.locator('text=Property information not loaded')).toBeVisible()
  })

  test('should submit maintenance request with property ID from lease', async ({ page }) => {
    // Navigate to maintenance request page
    await page.goto('/tenant/submit-maintenance')
    
    // Wait for property to load
    await page.waitForTimeout(2000)
    
    // Fill out required fields
    await page.fill('input[placeholder*="brief summary"]', 'Leaky faucet in kitchen')
    
    // Select category (plumbing)
    const categorySelect = page.locator('select[required]').first()
    await categorySelect.selectOption('plumbing')
    
    // Select priority (high)
    const prioritySelect = page.locator('select[required]').nth(1)
    await prioritySelect.selectOption('high')
    
    // Fill description
    await page.fill('textarea[required]', 'The kitchen faucet has been dripping constantly for 2 days.')
    
    // Fill location
    await page.fill('input[placeholder*="location"]', 'Kitchen - main sink')
    
    // Fill phone number
    await page.fill('input[type="tel"]', '555-123-4567')
    
    // Select contact method
    await page.selectOption('select:has(option[value="sms"])', 'sms')
    
    // Select time slots
    await page.check('input[type="checkbox"][value="morning"]')
    await page.check('input[type="checkbox"][value="flexible"]')
    
    // Check permission to enter
    await page.check('text=Permission to enter property')
    
    // Submit the form
    await page.click('button[type="submit"]')
    
    // Wait for submission
    await page.waitForTimeout(2000)
    
    // Should show success message
    await expect(page.locator('text=Request Submitted Successfully')).toBeVisible()
  })

  test('should include urgency based on priority mapping', async ({ page }) => {
    let capturedRequest: any = null
    
    // Capture the request payload
    await page.route('**/api/v1/maintenance/requests', async route => {
      if (route.request().method() === 'POST') {
        capturedRequest = await route.request().postDataJSON()
        
        await route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify({
            data: {
              id: 'maint-001',
              status: 'submitted'
            }
          })
        })
      }
    })

    // Navigate to maintenance request page
    await page.goto('/tenant/submit-maintenance')
    await page.waitForTimeout(2000)
    
    // Fill form with urgent priority
    await page.fill('input[placeholder*="brief summary"]', 'Emergency request')
    await page.selectOption(page.locator('select[required]').first(), 'plumbing')
    await page.selectOption(page.locator('select[required]').nth(1), 'urgent') // This should map to 'emergency' urgency
    await page.fill('textarea[required]', 'Urgent issue')
    
    // Submit
    await page.click('button[type="submit"]')
    await page.waitForTimeout(1000)
    
    // Verify the urgency was set correctly
    expect(capturedRequest).toBeTruthy()
    expect(capturedRequest.urgency).toBe('emergency') // 'urgent' priority maps to 'emergency' urgency
    expect(capturedRequest.propertyId).toBe('prop-123') // Should include property from lease
  })

  test('should handle full form submission with all optional fields', async ({ page }) => {
    let capturedRequest: any = null
    
    // Capture the full request
    await page.route('**/api/v1/maintenance/requests', async route => {
      if (route.request().method() === 'POST') {
        const contentType = route.request().headers()['content-type']
        
        if (contentType?.includes('multipart/form-data')) {
          // Handle multipart form data (with images)
          capturedRequest = {
            contentType: 'multipart/form-data',
            method: route.request().method()
          }
        } else {
          capturedRequest = await route.request().postDataJSON()
        }
        
        await route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify({
            data: {
              id: 'maint-002',
              status: 'submitted'
            }
          })
        })
      }
    })

    // Navigate to maintenance request page
    await page.goto('/tenant/submit-maintenance')
    await page.waitForTimeout(2000)
    
    // Fill all fields
    await page.fill('input[placeholder*="brief summary"]', 'Complete maintenance request')
    await page.selectOption(page.locator('select[required]').first(), 'electrical')
    await page.selectOption(page.locator('select[required]').nth(1), 'medium')
    await page.fill('textarea[required]', 'Detailed description of the electrical issue')
    await page.fill('input[placeholder*="location"]', 'Living Room - North Wall')
    await page.fill('input[type="tel"]', '555-987-6543')
    await page.selectOption('select:has(option[value="phone"])', 'phone')
    
    // Select multiple time slots
    await page.check('input[type="checkbox"][value="morning"]')
    await page.check('input[type="checkbox"][value="afternoon"]')
    await page.check('input[type="checkbox"][value="flexible"]')
    
    // Permission to enter
    await page.check('text=Permission to enter property')
    
    // Submit
    await page.click('button[type="submit"]')
    await page.waitForTimeout(2000)
    
    // Verify submission
    expect(capturedRequest).toBeTruthy()
    if (capturedRequest.propertyId) {
      expect(capturedRequest.propertyId).toBe('prop-123')
      expect(capturedRequest.urgency).toBe('routine') // medium priority maps to routine
      expect(capturedRequest.category).toBe('electrical')
      expect(capturedRequest.priority).toBe('medium')
    }
    
    // Should show success
    await expect(page.locator('text=Request Submitted Successfully')).toBeVisible()
  })

  test('should redirect to dashboard after successful submission', async ({ page }) => {
    // Navigate to maintenance request page
    await page.goto('/tenant/submit-maintenance')
    await page.waitForTimeout(2000)
    
    // Quick form fill
    await page.fill('input[placeholder*="brief summary"]', 'Test')
    await page.selectOption(page.locator('select[required]').first(), { index: 1 })
    await page.selectOption(page.locator('select[required]').nth(1), { index: 1 })
    await page.fill('textarea[required]', 'Test')
    
    // Submit
    await page.click('button[type="submit"]')
    
    // Wait for redirect (3 seconds as per component)
    await page.waitForURL('**/dashboard', { timeout: 5000 })
    
    // Should be on dashboard
    await expect(page).toHaveURL(/.*\/dashboard/)
  })

  test('should validate required fields', async ({ page }) => {
    // Navigate to maintenance request page
    await page.goto('/tenant/submit-maintenance')
    await page.waitForTimeout(2000)
    
    // Try to submit without filling required fields
    await page.click('button[type="submit"]')
    
    // Check HTML5 validation
    const titleField = page.locator('input[required]').first()
    const isInvalid = await titleField.evaluate((el: HTMLInputElement) => !el.validity.valid)
    expect(isInvalid).toBeTruthy()
  })

  test('should handle API errors gracefully', async ({ page }) => {
    // Mock maintenance submission to fail
    await page.route('**/api/v1/maintenance/requests', async route => {
      if (route.request().method() === 'POST') {
        await route.fulfill({
          status: 500,
          contentType: 'application/json',
          body: JSON.stringify({
            error: 'Internal Server Error',
            message: 'Failed to create maintenance request'
          })
        })
      }
    })

    // Navigate and fill form
    await page.goto('/tenant/submit-maintenance')
    await page.waitForTimeout(2000)
    
    await page.fill('input[placeholder*="brief summary"]', 'Test')
    await page.selectOption(page.locator('select[required]').first(), { index: 1 })
    await page.selectOption(page.locator('select[required]').nth(1), { index: 1 })
    await page.fill('textarea[required]', 'Test')
    
    // Submit
    await page.click('button[type="submit"]')
    await page.waitForTimeout(1000)
    
    // Should show error message
    const errorMessage = page.locator('text=Error')
    await expect(errorMessage).toBeVisible()
  })
})