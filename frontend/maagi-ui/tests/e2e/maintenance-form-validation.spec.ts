import { test, expect } from '@playwright/test'

test.describe('Maintenance Request Form - Basic Validation', () => {
  test('should load form without JavaScript errors and submit properly', async ({ page }) => {
    // Capture console errors
    const consoleErrors: string[] = []
    page.on('console', (msg) => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text())
      }
    })
    
    // Capture uncaught exceptions  
    const pageErrors: string[] = []
    page.on('pageerror', (error) => {
      pageErrors.push(error.message)
    })

    // Mock auth for tenant01@maagi-demo.com
    await page.route('**/api/v1/auth/login', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            token: 'test-token',
            user: {
              id: '90ce7777-6748-43fb-a179-87a667834fe9',
              email: 'tenant01@maagi-demo.com',
              firstName: 'John',
              lastName: 'Tenant',
              roles: ['tenant']
            }
          }
        })
      })
    })

    // Mock lease API
    await page.route('**/api/v1/rental/leases*', async route => {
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

    // Mock maintenance API to return success
    let receivedPayload: any = null
    await page.route('**/api/v1/maintenance/requests', async route => {
      if (route.request().method() === 'POST') {
        try {
          receivedPayload = await route.request().postDataJSON()
        } catch (e) {
          // Might be FormData, that's ok
          receivedPayload = { type: 'FormData' }
        }
        
        await route.fulfill({
          status: 200,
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

    // Login
    await page.goto('/login')
    await page.fill('input[type="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')  
    await page.click('button[type="submit"]')
    
    // Navigate to maintenance form
    await page.goto('/renter/maintenance/request')
    
    // Wait for form to load
    await page.waitForTimeout(3000)

    // Check no JavaScript errors occurred during page load
    expect(pageErrors).toHaveLength(0)
    
    // Fill out the form
    await page.fill('input[placeholder*="Brief description of the issue"]', 'Test maintenance request')
    await page.selectOption('select[required]:first-of-type', 'hvac')
    await page.selectOption('select[required]:nth-of-type(2)', 'medium') 
    await page.fill('textarea[required]', 'Testing form submission')
    await page.fill('input[placeholder*="location"]', 'Kitchen')

    // Submit the form
    await page.click('button[type="submit"]')
    
    // Wait for submission
    await page.waitForTimeout(2000)

    // Verify no JavaScript errors occurred during submission
    const jsErrors = consoleErrors.filter(error => 
      error.includes('TypeError') || 
      error.includes('Cannot read properties of undefined') ||
      error.includes('ReferenceError')
    )
    expect(jsErrors).toHaveLength(0)
    
    // Verify form was submitted (payload received)
    expect(receivedPayload).toBeTruthy()
    
    // If it's JSON payload, verify structure
    if (receivedPayload.property_id) {
      expect(receivedPayload.requestor_type).toBe('tenant')
      expect(receivedPayload.contact_info).toBeDefined()
    }
    
    console.log('✅ Form submitted successfully without errors')
    console.log('📦 Received payload:', JSON.stringify(receivedPayload, null, 2))
  })
})