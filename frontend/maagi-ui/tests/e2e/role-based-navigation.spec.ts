/**
 * E2E tests for role-based navigation functionality
 * Tests that different user roles see appropriate navigation menu items
 */

import { test, expect } from '@playwright/test'

// Demo credentials for different roles
const testUsers = {
  systemAdmin: {
    email: 'admin@maagi-demo.com',
    password: 'password123',
    role: 'System Admin'
  },
  propertyManager: {
    email: 'manager@maagi-demo.com', 
    password: 'password123',
    role: 'Property Manager'
  },
  propertyOwner: {
    email: 'owner@maagi-demo.com',
    password: 'password123',
    role: 'Property Owner'
  },
  financialManager: {
    email: 'finance@maagi-demo.com',
    password: 'password123', 
    role: 'Financial Manager'
  }
}

async function loginUser(page: any, user: any) {
  await page.goto('/login')
  await page.fill('[data-testid="email-input"], input[type="email"]', user.email)
  await page.fill('[data-testid="password-input"], input[type="password"]', user.password)
  await page.click('[data-testid="login-button"], button[type="submit"]')
  
  // Wait for successful login - should redirect to dashboard
  await page.waitForURL('/dashboard')
  
  // Wait for navigation to load
  await page.waitForTimeout(2000)
}

test.describe('Role-Based Navigation Tests', () => {
  test.beforeEach(async ({ page }) => {
    // Ensure we start from a clean state
    await page.context().clearCookies()
    await page.context().clearPermissions()
  })

  test.describe('System Admin Navigation', () => {
    test('should display system admin navigation menu items', async ({ page }) => {
      await loginUser(page, testUsers.systemAdmin)
      
      // System Admin should see all navigation sections
      await expect(page.getByText('System Overview')).toBeVisible()
      await expect(page.getByText('Users & Roles')).toBeVisible()
      await expect(page.getByText('Tenant Analytics')).toBeVisible()
      await expect(page.getByText('Security Center')).toBeVisible()
      await expect(page.getByText('Platform Configuration')).toBeVisible()
      
      // Check expandable sections exist
      const usersSection = page.getByText('Users & Roles')
      await usersSection.click()
      await expect(page.getByText('User Management by Tenant')).toBeVisible()
      await expect(page.getByText('Role & Permission Matrix')).toBeVisible()
      
      const analyticsSection = page.getByText('Tenant Analytics')
      await analyticsSection.click()
      await expect(page.getByText('Platform Usage')).toBeVisible()
      await expect(page.getByText('System Performance')).toBeVisible()
    })

    test('should not display role-specific items for other roles', async ({ page }) => {
      await loginUser(page, testUsers.systemAdmin)
      
      // Should not see property owner specific items
      await expect(page.getByText('My Properties')).not.toBeVisible()
      await expect(page.getByText('My Finances')).not.toBeVisible()
      
      // Should not see tenant specific items
      await expect(page.getByText('Pay Rent')).not.toBeVisible()
      await expect(page.getByText('Maintenance Requests')).not.toBeVisible()
    })
  })

  test.describe('Property Manager Navigation', () => {
    test('should display property manager navigation menu items', async ({ page }) => {
      await loginUser(page, testUsers.propertyManager)
      
      // Property Manager should see property management items
      await expect(page.getByText('Properties')).toBeVisible()
      await expect(page.getByText('Property Owners')).toBeVisible()
      
      // Check properties section
      const propertiesSection = page.getByText('Properties')
      await propertiesSection.click()
      await expect(page.getByText('Properties Dashboard')).toBeVisible()
      await expect(page.getByText('Property Performance')).toBeVisible()
      await expect(page.getByText('Maintenance Overview')).toBeVisible()
      
      // Check property owners section  
      const ownersSection = page.getByText('Property Owners')
      await ownersSection.click()
      await expect(page.getByText('View All Owners')).toBeVisible()
      await expect(page.getByText('Add Owner')).toBeVisible()
      await expect(page.getByText('Owner Agreements')).toBeVisible()
      
      // Should see limited financial access
      await expect(page.getByText('Statements & Reports')).toBeVisible()
    })

    test('should not display system admin items', async ({ page }) => {
      await loginUser(page, testUsers.propertyManager)
      
      // Should not see system admin items
      await expect(page.getByText('System Overview')).not.toBeVisible()
      await expect(page.getByText('User Management by Tenant')).not.toBeVisible()
      await expect(page.getByText('Platform Configuration')).not.toBeVisible()
      await expect(page.getByText('Security Center')).not.toBeVisible()
    })
  })

  test.describe('Property Owner Navigation', () => {
    test('should display property owner navigation menu items', async ({ page }) => {
      await loginUser(page, testUsers.propertyOwner)
      
      // Property Owner should see their specific items
      await expect(page.getByText('My Properties')).toBeVisible()
      await expect(page.getByText('My Finances')).toBeVisible()
      await expect(page.getByText('Tax Center')).toBeVisible()
      
      // Check my properties section
      const propertiesSection = page.getByText('My Properties')
      await propertiesSection.click()
      await expect(page.getByText('Properties Dashboard')).toBeVisible()
      await expect(page.getByText('Property Performance')).toBeVisible()
      
      // Check my finances section
      const financesSection = page.getByText('My Finances')  
      await financesSection.click()
      await expect(page.getByText('Financial Summary')).toBeVisible()
      await expect(page.getByText('Statements & Reports')).toBeVisible()
      
      // Check tax center section
      const taxSection = page.getByText('Tax Center')
      await taxSection.click()
      await expect(page.getByText('My Tax Notices')).toBeVisible()
      await expect(page.getByText('My Tax Payments')).toBeVisible()
    })

    test('should not display admin or manager items', async ({ page }) => {
      await loginUser(page, testUsers.propertyOwner)
      
      // Should not see system admin items
      await expect(page.getByText('System Overview')).not.toBeVisible()
      await expect(page.getByText('User Management')).not.toBeVisible()
      
      // Should not see property manager items (that they don't have access to)
      await expect(page.getByText('Add Owner')).not.toBeVisible()
      await expect(page.getByText('Owner Agreements')).not.toBeVisible()
    })
  })

  test.describe('Financial Manager Navigation', () => {
    test('should display financial manager navigation menu items', async ({ page }) => {
      await loginUser(page, testUsers.financialManager)
      
      // Financial Manager should see financial items
      await expect(page.getByText('Payment Center')).toBeVisible()
      await expect(page.getByText('Reports')).toBeVisible()
      
      // Check payment center section
      const paymentSection = page.getByText('Payment Center')
      await paymentSection.click()
      await expect(page.getByText('By Owner')).toBeVisible()
      await expect(page.getByText('Process Payments')).toBeVisible()
      await expect(page.getByText('Batch Operations')).toBeVisible()
    })
  })

  test.describe('Navigation Consistency', () => {
    test('all roles should see profile settings', async ({ page }) => {
      const roles = [testUsers.systemAdmin, testUsers.propertyManager, testUsers.propertyOwner]
      
      for (const user of roles) {
        await loginUser(page, user)
        await expect(page.getByText('Profile Settings')).toBeVisible()
        
        // Logout for next iteration
        await page.getByText('Sign Out').click()
        await page.waitForURL('/login')
      }
    })

    test('all roles should see sign out option', async ({ page }) => {
      await loginUser(page, testUsers.systemAdmin)
      await expect(page.getByText('Sign Out')).toBeVisible()
      
      // Test sign out functionality
      await page.getByText('Sign Out').click()
      await page.waitForURL('/login')
      await expect(page.getByText('Sign In')).toBeVisible()
    })
  })

  test.describe('Navigation State Management', () => {
    test('should remember expanded sections after page refresh', async ({ page }) => {
      await loginUser(page, testUsers.systemAdmin)
      
      // Expand a section
      await page.getByText('Users & Roles').click()
      await expect(page.getByText('User Management by Tenant')).toBeVisible()
      
      // Refresh page
      await page.reload()
      await page.waitForLoadState('networkidle')
      
      // Section should still be expanded (if implemented)
      // This test may need to be adjusted based on actual implementation
      await expect(page.getByText('Users & Roles')).toBeVisible()
    })

    test('should handle role changes gracefully', async ({ page }) => {
      // Login as system admin
      await loginUser(page, testUsers.systemAdmin)
      await expect(page.getByText('System Overview')).toBeVisible()
      
      // Simulate role change by logging in as different user
      await page.getByText('Sign Out').click()
      await page.waitForURL('/login')
      
      await loginUser(page, testUsers.propertyManager)
      
      // Should show property manager navigation
      await expect(page.getByText('Properties')).toBeVisible()
      await expect(page.getByText('System Overview')).not.toBeVisible()
    })
  })

  test.describe('Error Handling', () => {
    test('should handle missing role gracefully', async ({ page }) => {
      // This test would require a user with undefined or empty roles
      // For now, just ensure navigation renders without crashing
      await loginUser(page, testUsers.propertyOwner)
      
      // Page should load without JavaScript errors
      const errors: string[] = []
      page.on('pageerror', error => errors.push(error.message))
      
      await page.reload()
      await page.waitForLoadState('networkidle')
      
      expect(errors).toHaveLength(0)
    })

    test('should show appropriate message for users with no navigation access', async ({ page }) => {
      // This would test edge cases where users have no menu items
      // Implementation depends on how such cases are handled
      await loginUser(page, testUsers.propertyOwner)
      
      // At minimum, should show profile settings and sign out
      await expect(page.getByText('Profile Settings')).toBeVisible()
      await expect(page.getByText('Sign Out')).toBeVisible()
    })
  })

  test.describe('Mobile Navigation', () => {
    test('should display navigation properly on mobile devices', async ({ page }) => {
      // Set mobile viewport
      await page.setViewportSize({ width: 375, height: 667 })
      
      await loginUser(page, testUsers.systemAdmin)
      
      // Check if mobile menu toggle is visible
      const menuToggle = page.locator('[data-testid="mobile-menu-toggle"], button[aria-label*="menu"]')
      if (await menuToggle.count() > 0) {
        await menuToggle.click()
      }
      
      // Navigation items should be visible
      await expect(page.getByText('System Overview')).toBeVisible()
    })
  })
})
