import { test, expect } from '@playwright/test'

test.describe('Renter Maintenance Request Form - Backend Integration Test', () => {
  
  test('should submit maintenance request with correct backend payload format', async ({ page }) => {
    let capturedRequest: any = null
    let usedFormData = false
    
    // Mock successful login for tenant01@maagi-demo.com
    await page.route('**/api/v1/auth/login', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            token: 'mock-tenant-jwt-token',
            user: {
              id: '90ce7777-6748-43fb-a179-87a667834fe9',
              email: 'tenant01@maagi-demo.com',
              firstName: 'John',
              lastName: 'Tenant',
              roles: ['tenant'],
              uiProfile: 'RENTER_PORTAL'
            }
          }
        })
      })
    })

    // Mock lease API with property
    await page.route('**/api/v1/rental/leases?*', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            data: [{
              id: 'lease-001',
              propertyId: '550e8400-e29b-41d4-a716-446655440400',
              status: 'active'
            }]
          }
        })
      })
    })
    
    // Capture maintenance request submission
    await page.route('**/api/v1/maintenance/requests', async route => {
      if (route.request().method() === 'POST') {
        const contentType = route.request().headers()['content-type']
        
        if (contentType?.includes('multipart/form-data')) {
          usedFormData = true
          console.log('Used FormData path')
        } else {
          usedFormData = false
          console.log('Used JSON path')
          capturedRequest = await route.request().postDataJSON()
          console.log('Captured request:', capturedRequest)
        }
        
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

    // Login first with actual test credentials
    await page.goto('/login')
    await page.fill('input[type="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Navigate to maintenance request form
    await page.goto('/renter/maintenance/request')
    
    // Wait for property to load
    await page.waitForTimeout(3000)
    
    // Fill out the form (no images)
    await page.fill('input[placeholder*="Brief description of the issue"]', 'Test maintenance request')
    await page.selectOption('select[required]', 'hvac')
    await page.selectOption('select[required]:nth-of-type(2)', 'medium')
    await page.fill('textarea[required]', 'This is a test maintenance request without images')
    await page.fill('input[placeholder*="location"]', 'Living Room')
    
    // Submit the form
    await page.click('button[type="submit"]')
    
    // Wait for submission
    await page.waitForTimeout(3000)
    
    // Verify JSON path was used (not FormData)
    expect(usedFormData).toBe(false)
    
    // Verify backend payload structure (snake_case format)
    expect(capturedRequest).toBeTruthy()
    expect(capturedRequest.property_id).toBe('550e8400-e29b-41d4-a716-446655440400')
    expect(capturedRequest.requestor_id).toBe('90ce7777-6748-43fb-a179-87a667834fe9')
    expect(capturedRequest.requestor_type).toBe('tenant')
    expect(capturedRequest.title).toBe('Test maintenance request')
    expect(capturedRequest.description).toBe('This is a test maintenance request without images')
    expect(capturedRequest.category).toBe('hvac')
    expect(capturedRequest.priority).toBe('medium')
    expect(capturedRequest.location).toBe('Living Room')
    expect(capturedRequest.is_recurring).toBe(false)
    expect(capturedRequest.is_warranty_claim).toBe(false)
    
    // Verify required contact_info structure
    expect(capturedRequest.contact_info).toBeDefined()
    expect(capturedRequest.contact_info.name).toBeTruthy()
    expect(capturedRequest.contact_info.email).toBe('tenant01@maagi-demo.com')
    expect(capturedRequest.contact_info.preferred_contact).toBe('email')
    
    // Verify old frontend fields are NOT present
    expect(capturedRequest.propertyId).toBeUndefined()
    expect(capturedRequest.tenantId).toBeUndefined()
    expect(capturedRequest.urgency).toBeUndefined()
    expect(capturedRequest.tenantVisible).toBeUndefined()
    expect(capturedRequest.warrantyIssue).toBeUndefined()
    expect(Array.isArray(capturedRequest.before_images)).toBe(true)
    expect(capturedRequest.before_images).toEqual([]) // Empty array, not undefined
    expect(capturedRequest.images).toBeUndefined() // Old field should not exist
  })

  test('should handle all priority levels correctly', async ({ page }) => {
    const priorityValues = ['low', 'medium', 'high', 'urgent']

    for (const priority of priorityValues) {
      let capturedRequest: any = null
      
      // Reset routes for each test
      await page.route('**/api/v1/auth/login', async route => {
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            data: { token: 'mock', user: { id: '1', roles: ['renter'] } }
          })
        })
      })

      await page.route('**/api/v1/rental/leases?*', async route => {
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            data: { data: [{ id: 'lease', propertyId: 'prop-123', status: 'active' }] }
          })
        })
      })
      
      await page.route('**/api/v1/maintenance/requests', async route => {
        if (route.request().method() === 'POST') {
          capturedRequest = await route.request().postDataJSON()
          await route.fulfill({
            status: 201,
            contentType: 'application/json',
            body: JSON.stringify({ data: { id: 'test', status: 'submitted' } })
          })
        }
      })

      // Quick login and navigate
      await page.goto('/login')
      await page.fill('input[type="email"]', 'test@test.com')
      await page.fill('input[type="password"]', 'password')
      await page.click('button[type="submit"]')
      
      await page.goto('/renter/maintenance/request')
      await page.waitForTimeout(2000)
      
      // Fill form with specific priority
      await page.fill('input[placeholder*="Brief description of the issue"]', `Test ${priority} priority`)
      await page.selectOption('select[required]', 'electrical')
      await page.selectOption('select[required]:nth-of-type(2)', priority)
      await page.fill('textarea[required]', `Testing ${priority} priority level`)
      
      await page.click('button[type="submit"]')
      await page.waitForTimeout(1000)
      
      // Verify priority is correctly set
      expect(capturedRequest?.priority).toBe(priority)
      expect(capturedRequest?.requestor_type).toBe('tenant')
      // No urgency field should be sent to backend
    }
  })

  test('should validate translated dropdown options are visible', async ({ page }) => {
    // Mock auth and lease
    await page.route('**/api/v1/auth/login', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: { token: 'mock', user: { id: '1', roles: ['renter'] } }
        })
      })
    })

    await page.route('**/api/v1/rental/leases?*', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: { data: [{ id: 'lease', propertyId: 'prop', status: 'active' }] }
        })
      })
    })
    
    await page.goto('/login')
    await page.fill('input[type="email"]', 'test@test.com')
    await page.fill('input[type="password"]', 'password')
    await page.click('button[type="submit"]')
    
    await page.goto('/renter/maintenance/request')
    await page.waitForTimeout(2000)
    
    // Check category dropdown translations
    const categoryOptions = page.locator('select[required] option')
    await expect(categoryOptions.filter({ hasText: 'Plumbing' })).toBeVisible()
    await expect(categoryOptions.filter({ hasText: 'Electrical' })).toBeVisible()
    await expect(categoryOptions.filter({ hasText: 'HVAC' })).toBeVisible()
    
    // Check priority dropdown translations
    const priorityOptions = page.locator('select[required]:nth-of-type(2) option')
    await expect(priorityOptions.filter({ hasText: 'Low' })).toBeVisible()
    await expect(priorityOptions.filter({ hasText: 'Medium' })).toBeVisible()
    await expect(priorityOptions.filter({ hasText: 'High' })).toBeVisible()
    await expect(priorityOptions.filter({ hasText: 'Urgent' })).toBeVisible()
  })
})