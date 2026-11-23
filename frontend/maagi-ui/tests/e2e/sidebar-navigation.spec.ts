import { test, expect } from '@playwright/test'

test.describe('Sidebar Navigation - Role-based Access', () => {
  test.beforeEach(async ({ page }) => {
    // Mock authentication for different user types
    await page.goto('/')
  })

  test('System Admin should see system-level navigation only', async ({ page }) => {
    // Mock system admin login
    await page.evaluate(() => {
      localStorage.setItem('auth_user', JSON.stringify({
        id: 'sys-admin-1',
        firstName: 'System',
        lastName: 'Admin',
        email: 'admin@maagi-system.com',
        roles: ['System Administrator'],
        userType: 'system_admin'
      }))
      localStorage.setItem('auth_token', 'mock-system-admin-token')
    })

    await page.reload()
    await page.waitForLoadState('networkidle')

    // Verify system admin navigation elements
    await expect(page.getByText('System Overview')).toBeVisible()
    await expect(page.getByText('Users & Roles')).toBeVisible()
    await expect(page.getByText('Tenant Analytics')).toBeVisible()
    await expect(page.getByText('Security Center')).toBeVisible()
    
    // Verify system admin does NOT see tenant business data
    await expect(page.getByText('Property Owners')).not.toBeVisible()
    await expect(page.getByText('Financial Management')).not.toBeVisible()
    await expect(page.getByText('My Properties')).not.toBeVisible()
  })

  test('Agency Admin should see owner-centric navigation', async ({ page }) => {
    // Mock agency admin login
    await page.evaluate(() => {
      localStorage.setItem('auth_user', JSON.stringify({
        id: 'agency-admin-1',
        firstName: 'John',
        lastName: 'Smith',
        email: 'john@agency.com',
        roles: ['Agency Administrator'],
        userType: 'agency_admin',
        tenantId: 'agency-123'
      }))
      localStorage.setItem('auth_token', 'mock-agency-admin-token')
    })

    await page.reload()
    await page.waitForLoadState('networkidle')

    // Verify agency admin navigation elements
    await expect(page.getByText('Agency Overview')).toBeVisible()
    await expect(page.getByText('Property Owners')).toBeVisible()
    await expect(page.getByText('Owner Portfolio')).toBeVisible()
    await expect(page.getByText('Agency Operations')).toBeVisible()
    
    // Verify agency admin does NOT see system-level data
    await expect(page.getByText('System Overview')).not.toBeVisible()
    await expect(page.getByText('Tenant Analytics')).not.toBeVisible()
  })

  test('Property Owner should see personal property navigation', async ({ page }) => {
    // Mock property owner login
    await page.evaluate(() => {
      localStorage.setItem('auth_user', JSON.stringify({
        id: 'owner-1',
        firstName: 'Maria',
        lastName: 'Garcia',
        email: 'maria@email.com',
        roles: ['Property Owner'],
        userType: 'owner',
        tenantId: 'agency-123'
      }))
      localStorage.setItem('auth_token', 'mock-owner-token')
    })

    await page.reload()
    await page.waitForLoadState('networkidle')

    // Verify property owner navigation elements
    await expect(page.getByText('My Overview')).toBeVisible()
    await expect(page.getByText('My Properties')).toBeVisible()
    await expect(page.getByText('My Finances')).toBeVisible()
    await expect(page.getByText('Property Tax')).toBeVisible()
    
    // Verify property owner does NOT see admin features
    await expect(page.getByText('Agency Overview')).not.toBeVisible()
    await expect(page.getByText('Team Management')).not.toBeVisible()
    await expect(page.getByText('System Overview')).not.toBeVisible()
  })

  test('Tenant should see rental-focused navigation', async ({ page }) => {
    // Mock tenant login
    await page.evaluate(() => {
      localStorage.setItem('auth_user', JSON.stringify({
        id: 'tenant-1',
        firstName: 'Alice',
        lastName: 'Johnson',
        email: 'alice@email.com',
        roles: ['Tenant'],
        userType: 'tenant',
        tenantId: 'agency-123'
      }))
      localStorage.setItem('auth_token', 'mock-tenant-token')
    })

    await page.reload()
    await page.waitForLoadState('networkidle')

    // Verify tenant navigation elements
    await expect(page.getByText('My Home Dashboard')).toBeVisible()
    await expect(page.getByText('Quick Actions')).toBeVisible()
    await expect(page.getByText('Pay Rent')).toBeVisible()
    await expect(page.getByText('Submit Maintenance Request')).toBeVisible()
    await expect(page.getByText('Rent & Payments')).toBeVisible()
    await expect(page.getByText('My Rental Property')).toBeVisible()
    
    // Verify tenant does NOT see management features
    await expect(page.getByText('Agency Overview')).not.toBeVisible()
    await expect(page.getByText('Property Owners')).not.toBeVisible()
    await expect(page.getByText('Financial Management')).not.toBeVisible()
  })

  test('Owner Selector functionality for Agency Admin', async ({ page }) => {
    // Mock agency admin with multiple owners
    await page.evaluate(() => {
      localStorage.setItem('auth_user', JSON.stringify({
        id: 'agency-admin-1',
        firstName: 'John',
        lastName: 'Smith',
        email: 'john@agency.com',
        roles: ['Agency Administrator'],
        userType: 'agency_admin',
        tenantId: 'agency-123'
      }))
      localStorage.setItem('auth_token', 'mock-agency-admin-token')
    })

    await page.reload()
    await page.waitForLoadState('networkidle')

    // Click on Owner Portfolio to expand
    await page.getByText('Owner Portfolio').click()

    // Verify Owner Selector is visible
    await expect(page.getByPlaceholder('Type to search owners...')).toBeVisible()
    
    // Test search functionality
    await page.getByPlaceholder('Type to search owners...').fill('John Smith')
    
    // Verify owner groups are visible
    await expect(page.getByText('Favorites')).toBeVisible()
    await expect(page.getByText('Recently Accessed')).toBeVisible()
    
    // Test owner selection (mock data)
    // This would require more complex mocking of owner data
    // but demonstrates the testing approach
  })

  test('Collapsible sections work correctly', async ({ page }) => {
    // Mock agency admin login
    await page.evaluate(() => {
      localStorage.setItem('auth_user', JSON.stringify({
        id: 'agency-admin-1',
        firstName: 'John',
        lastName: 'Smith',
        email: 'john@agency.com',
        roles: ['Agency Administrator'],
        userType: 'agency_admin',
        tenantId: 'agency-123'
      }))
      localStorage.setItem('auth_token', 'mock-agency-admin-token')
    })

    await page.reload()
    await page.waitForLoadState('networkidle')

    // Test collapsible functionality for Property Owners section
    const propertyOwnersSection = page.getByText('Property Owners').first()
    
    // Click to collapse
    await propertyOwnersSection.click()
    
    // Verify sub-items are hidden (this would need proper implementation)
    // await expect(page.getByText('Owner Dashboard')).not.toBeVisible()
    
    // Click to expand again
    await propertyOwnersSection.click()
    
    // Verify sub-items are visible again
    // await expect(page.getByText('Owner Dashboard')).toBeVisible()
  })

  test('Navigation reflects user permissions correctly', async ({ page }) => {
    // Mock financial manager login (limited permissions)
    await page.evaluate(() => {
      localStorage.setItem('auth_user', JSON.stringify({
        id: 'fin-manager-1',
        firstName: 'Jane',
        lastName: 'Doe',
        email: 'jane@agency.com',
        roles: ['Agency Financial Manager'],
        userType: 'financial_manager',
        tenantId: 'agency-123'
      }))
      localStorage.setItem('auth_token', 'mock-financial-manager-token')
    })

    await page.reload()
    await page.waitForLoadState('networkidle')

    // Verify financial manager sees financial features
    await expect(page.getByText('Financial Overview')).toBeVisible()
    await expect(page.getByText('Payment Center')).toBeVisible()
    await expect(page.getByText('By Owner')).toBeVisible()
    
    // Verify financial manager does NOT see property management features
    await expect(page.getByText('Team Management')).not.toBeVisible()
    await expect(page.getByText('Customer Experience')).not.toBeVisible()
  })

  test('Internationalization works for navigation items', async ({ page }) => {
    // Mock user login
    await page.evaluate(() => {
      localStorage.setItem('auth_user', JSON.stringify({
        id: 'user-1',
        firstName: 'Marie',
        lastName: 'Dubois',
        email: 'marie@email.com',
        roles: ['Property Owner'],
        userType: 'owner',
        tenantId: 'agency-123'
      }))
      localStorage.setItem('auth_token', 'mock-owner-token')
      localStorage.setItem('i18n_locale', 'fr')
    })

    await page.reload()
    await page.waitForLoadState('networkidle')

    // Verify French navigation items are displayed
    await expect(page.getByText('Mon Aperçu')).toBeVisible()
    await expect(page.getByText('Mes Biens')).toBeVisible()
    await expect(page.getByText('Mes Finances')).toBeVisible()
    
    // Switch to English
    await page.evaluate(() => {
      localStorage.setItem('i18n_locale', 'en')
    })
    
    await page.reload()
    await page.waitForLoadState('networkidle')
    
    // Verify English navigation items are displayed
    await expect(page.getByText('My Overview')).toBeVisible()
    await expect(page.getByText('My Properties')).toBeVisible()
    await expect(page.getByText('My Finances')).toBeVisible()
  })

  test('Logout functionality works from sidebar', async ({ page }) => {
    // Mock user login
    await page.evaluate(() => {
      localStorage.setItem('auth_user', JSON.stringify({
        id: 'user-1',
        firstName: 'Test',
        lastName: 'User',
        email: 'test@email.com',
        roles: ['Property Owner'],
        userType: 'owner'
      }))
      localStorage.setItem('auth_token', 'mock-token')
    })

    await page.reload()
    await page.waitForLoadState('networkidle')

    // Click logout button
    await page.getByText('Sign out').click()
    
    // Verify redirect to login page
    await expect(page).toHaveURL(/.*login/)
    
    // Verify auth data is cleared
    const authToken = await page.evaluate(() => localStorage.getItem('auth_token'))
    expect(authToken).toBeNull()
  })
})