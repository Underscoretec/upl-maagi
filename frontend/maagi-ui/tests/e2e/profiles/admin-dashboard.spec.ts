/**
 * Admin Dashboard E2E Tests
 * 
 * Tests the complete admin dashboard functionality including user management,
 * role management, system settings, and administrative workflows.
 */

import { test, expect } from '@playwright/test'
import { AdminDashboardPage, RoleAssertions } from '../../utils/page-objects'
import { testUsers } from '../../fixtures/users'
import { UIProfile } from '@/types/roles'

test.use({ storageState: 'tests/fixtures/.auth/admin.json' })

test.describe('Admin Dashboard', () => {
  let adminPage: AdminDashboardPage
  let roleAssertions: RoleAssertions

  test.beforeEach(async ({ page }) => {
    adminPage = new AdminDashboardPage(page)
    roleAssertions = new RoleAssertions(page)
    
    await adminPage.goto('/dashboard')
    await adminPage.waitForLoad()
  })

  test('should display admin-specific dashboard', async () => {
    // Verify admin dashboard title
    await adminPage.expectDashboardTitle('System Administration')
    
    // Verify admin-specific features are visible
    await adminPage.expectAdminFeatures()
    
    // Verify role-specific UI elements
    await roleAssertions.expectUIProfileSpecificContent(UIProfile.ADMIN_DASHBOARD)
  })

  test('should show admin-specific navigation menu', async () => {
    // Check for admin-specific navigation items
    await adminPage.expectNavigationItem('Users', true)
    await adminPage.expectNavigationItem('Roles', true)
    await adminPage.expectNavigationItem('System Settings', true)
    await adminPage.expectNavigationItem('Organizations', true)
    
    // Verify other role-specific items are not visible
    await adminPage.expectNavigationItem('My Properties', false)
    await adminPage.expectNavigationItem('Work Orders', false)
  })

  test('should allow user management workflows', async () => {
    // Navigate to users section
    await adminPage.navigateToSection('Users')
    
    // Test user creation
    const newUser = {
      firstName: 'Test',
      lastName: 'User',
      email: 'test.user@example.com',
      roles: ['property_manager']
    }
    
    await adminPage.createNewUser(newUser)
    
    // Verify user was created (look for success message or user in list)
    await expect(adminPage.page.locator('.success-message, .alert-success')).toBeVisible()
  })

  test('should handle role management', async () => {
    // Navigate to roles section
    await adminPage.navigateToSection('Roles')
    
    // Verify role management interface is available
    await expect(adminPage.rolesSection).toBeVisible()
    
    // Check for ability to manage permissions
    await expect(adminPage.page.locator('text=Permissions')).toBeVisible()
  })

  test('should access system settings', async () => {
    // Navigate to system settings
    await adminPage.navigateToSection('System Settings')
    
    // Verify system settings are accessible
    await expect(adminPage.systemSettingsSection).toBeVisible()
    
    // Look for common admin settings
    await expect(adminPage.page.locator('text=Configuration, text=Security, text=Backup')).toBeVisible({ timeout: 5000 })
  })

  test('should support multi-language interface', async () => {
    // Test language switching to French
    await adminPage.switchLanguage('fr')
    
    // Verify French translations are loaded
    await expect(adminPage.page.locator('text=Administration Système')).toBeVisible({ timeout: 10000 })
    
    // Switch back to English
    await adminPage.switchLanguage('en')
    
    // Verify English translations are restored
    await expect(adminPage.page.locator('text=System Administration')).toBeVisible()
  })

  test('should maintain session and permissions across navigation', async () => {
    // Navigate between different admin sections
    await adminPage.navigateToSection('Users')
    await adminPage.waitForLoad()
    
    await adminPage.navigateToSection('Roles')
    await adminPage.waitForLoad()
    
    await adminPage.navigateToSection('Dashboard')
    await adminPage.waitForLoad()
    
    // Verify admin privileges are maintained
    await adminPage.expectAdminFeatures()
  })

  test('should handle admin-specific responsive design', async ({ page }) => {
    // Test mobile view
    await page.setViewportSize({ width: 375, height: 667 })
    await adminPage.waitForLoad()
    
    // Verify mobile navigation works
    const mobileMenu = page.locator('[data-testid="mobile-menu"], .mobile-menu-button')
    if (await mobileMenu.isVisible()) {
      await mobileMenu.click()
      await expect(adminPage.navigationMenu).toBeVisible()
    }
    
    // Test tablet view
    await page.setViewportSize({ width: 768, height: 1024 })
    await adminPage.waitForLoad()
    
    // Verify admin features are still accessible
    await adminPage.expectAdminFeatures()
    
    // Restore desktop view
    await page.setViewportSize({ width: 1920, height: 1080 })
  })

  test('should handle error scenarios gracefully', async () => {
    // Test network error handling
    await adminPage.page.route('**/api/**', route => {
      route.abort('failed')
    })
    
    await adminPage.navigateToSection('Users')
    
    // Should show error message, not crash
    await expect(adminPage.page.locator('.error-message, .alert-error, text=Error')).toBeVisible({ timeout: 10000 })
  })

  test('should support keyboard navigation', async () => {
    // Test tab navigation through admin interface
    await adminPage.page.keyboard.press('Tab')
    await adminPage.page.keyboard.press('Tab')
    
    // Verify focus is visible and functional
    await expect(adminPage.page.locator(':focus')).toBeVisible()
    
    // Test enter key on focused navigation item
    const focusedElement = adminPage.page.locator(':focus')
    await focusedElement.press('Enter')
    
    // Should navigate or perform action
    await adminPage.waitForLoad()
  })
})

test.describe('Admin Dashboard - Permission Validation', () => {
  test.use({ storageState: 'tests/fixtures/.auth/admin.json' })

  test('should enforce admin-only permissions', async ({ page }) => {
    const adminPage = new AdminDashboardPage(page)
    await adminPage.goto('/dashboard')
    
    // Verify admin can access all system areas
    const adminPermissions = testUsers.systemAdmin.permissions
    const shouldBeVisible = ['Users', 'Roles', 'System Settings', 'Organizations']
    const shouldBeHidden: string[] = []
    
    const roleAssertions = new RoleAssertions(page)
    await roleAssertions.expectPermissionBasedVisibility(adminPermissions, shouldBeVisible, shouldBeHidden)
  })

  test('should display admin-specific content translations', async ({ page }) => {
    const adminPage = new AdminDashboardPage(page)
    await adminPage.goto('/dashboard')
    
    // Test role-specific translations
    await expect(page.locator('text=System Administration, text=Administration Système')).toBeVisible({ timeout: 5000 })
  })
})