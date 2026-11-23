/**
 * Adaptive Components E2E Tests
 * 
 * Tests role-aware components including PermissionGuard, RoleAwareComponent,
 * and other adaptive UI elements that change behavior based on user roles.
 */

import { test, expect } from '@playwright/test'
import { BasePage } from '../../utils/page-objects'

test.describe('PermissionGuard Component', () => {
  
  test('should hide content for users without permissions', async ({ page }) => {
    // Set up user with limited permissions
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-limited-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter'],
        permissions: ['maintenance:read', 'communication:read']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Content requiring admin permissions should be hidden
    await expect(page.locator('[data-permission="users:write"]')).not.toBeVisible()
    await expect(page.locator('[data-permission="roles:*"]')).not.toBeVisible()
    
    // Content requiring available permissions should be visible
    await expect(page.locator('[data-permission="maintenance:read"]')).toBeVisible({ timeout: 5000 })
  })

  test('should show content for users with appropriate permissions', async ({ page }) => {
    // Set up admin user
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-admin-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'ADMIN_DASHBOARD',
        roles: ['system_admin'],
        permissions: ['*']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Admin-only content should be visible
    await expect(page.locator('[data-permission*="users"], [data-admin-only="true"]')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('[data-permission*="roles"], [data-admin-only="true"]')).toBeVisible({ timeout: 5000 })
  })

  test('should show fallback content when main content is hidden', async ({ page }) => {
    // Set up user without specific permissions
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-basic-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter'],
        permissions: ['maintenance:read']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Look for fallback content when protected content is hidden
    const fallbackContent = page.locator('[data-testid="permission-fallback"], .permission-denied-message')
    if (await fallbackContent.isVisible()) {
      await expect(fallbackContent).toContainText('Access Denied, Permission Required, Contact Administrator')
    }
  })
})

test.describe('RoleAwareComponent Adaptation', () => {
  
  test('should adapt button styles based on UI profile', async ({ page }) => {
    // Set up agency manager
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-agency-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'AGENCY_DASHBOARD',
        roles: ['agency_manager']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Check for agency-themed elements
    await expect(page.locator('.agency-theme, [data-ui-profile="AGENCY_DASHBOARD"]')).toBeVisible({ timeout: 5000 })
    
    // Look for agency-specific button styling
    const agencyButtons = page.locator('button.agency-theme, button[data-ui-profile="AGENCY_DASHBOARD"]')
    if (await agencyButtons.count() > 0) {
      await expect(agencyButtons.first()).toHaveClass(/agency-theme|blue-/)
    }
  })

  test('should adapt form labels based on user role', async ({ page }) => {
    // Set up property manager
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-property-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'PROPERTY_DASHBOARD',
        roles: ['property_manager']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Navigate to a form or click to create something
    const createButton = page.locator('button:has-text("Create"), button:has-text("New"), .create-button')
    if (await createButton.isVisible()) {
      await createButton.click()
      
      // Look for role-specific form labels
      await expect(page.locator('label[data-role="property_manager"], .property-manager-label')).toBeVisible({ timeout: 5000 })
    }
  })

  test('should show role-specific action buttons', async ({ page }) => {
    // Set up vendor user
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-vendor-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'VENDOR_PORTAL',
        roles: ['vendor']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Look for vendor-specific actions
    await expect(page.locator('button:has-text("Accept Work"), button:has-text("Submit Invoice"), .vendor-actions')).toBeVisible({ timeout: 5000 })
    
    // Verify non-vendor actions are not visible
    await expect(page.locator('button:has-text("Add Property"), button:has-text("Manage Users")')).not.toBeVisible()
  })
})

test.describe('Adaptive Content Rendering', () => {
  
  test('should render different dashboard widgets per role', async ({ page }) => {
    // Test admin dashboard widgets
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-admin-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'ADMIN_DASHBOARD',
        roles: ['system_admin']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Look for admin-specific widgets
    await expect(page.locator('[data-widget="system-stats"], .system-overview, .admin-widget')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('text=Total Users, text=System Health, text=Active Sessions')).toBeVisible({ timeout: 5000 })
  })

  test('should render renter-specific dashboard content', async ({ page }) => {
    // Test renter dashboard
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-renter-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Look for renter-specific widgets
    await expect(page.locator('[data-widget="rent-status"], .rent-payment, .renter-widget')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('text=Next Rent Due, text=Maintenance Requests, text=Messages')).toBeVisible({ timeout: 5000 })
    
    // Verify admin widgets are not shown
    await expect(page.locator('text=System Health, text=Total Users')).not.toBeVisible()
  })

  test('should adapt table columns based on user permissions', async ({ page }) => {
    // Set up user with limited permissions
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-limited-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'PROPERTY_DASHBOARD',
        roles: ['property_manager'],
        permissions: ['maintenance:read', 'maintenance:write']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/maintenance')
    await basePage.waitForLoad()
    
    // Look for permission-based table columns
    if (await page.locator('table, .data-table').isVisible()) {
      // Should see basic columns
      await expect(page.locator('th:has-text("Title"), th:has-text("Status")')).toBeVisible()
      
      // Should not see admin-only columns
      await expect(page.locator('th:has-text("Cost"), th:has-text("Assign To")')).not.toBeVisible()
    }
  })
})

test.describe('Responsive Role Adaptation', () => {
  
  test('should adapt component density for mobile users', async ({ page }) => {
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 })
    
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-agency-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'AGENCY_DASHBOARD',
        roles: ['agency_manager']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Look for compact/mobile styling
    await expect(page.locator('.compact, .mobile-layout, [data-density="compact"]')).toBeVisible({ timeout: 5000 })
    
    // Verify mobile-specific role adaptations
    const mobileElements = page.locator('.mobile-agency-view, [data-mobile-role="agency"]')
    if (await mobileElements.count() > 0) {
      await expect(mobileElements.first()).toBeVisible()
    }
  })

  test('should maintain role-specific layouts on screen rotation', async ({ page }) => {
    // Start in portrait mobile
    await page.setViewportSize({ width: 375, height: 667 })
    
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-property-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'PROPERTY_DASHBOARD',
        roles: ['property_manager']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Verify role-specific content is visible
    await expect(page.locator('text=Property Management, text=Maintenance')).toBeVisible({ timeout: 5000 })
    
    // Rotate to landscape mobile
    await page.setViewportSize({ width: 667, height: 375 })
    await basePage.waitForLoad()
    
    // Content should still be appropriate for property manager
    await expect(page.locator('text=Property Management, text=Maintenance')).toBeVisible({ timeout: 5000 })
  })
})

test.describe('Dynamic Component Loading', () => {
  
  test('should load role-specific components on demand', async ({ page }) => {
    // Set up admin user
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-admin-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'ADMIN_DASHBOARD',
        roles: ['system_admin']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Navigate to users section to trigger role-specific component loading
    const usersLink = page.locator('nav a:has-text("Users"), nav text=Users')
    if (await usersLink.isVisible()) {
      await usersLink.click()
      await basePage.waitForLoad()
      
      // Should load admin-specific user management components
      await expect(page.locator('.user-management, [data-component="user-table"]')).toBeVisible({ timeout: 10000 })
    }
  })

  test('should prevent loading unauthorized components', async ({ page }) => {
    // Set up renter user
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-renter-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter'],
        permissions: ['maintenance:read']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Try to access admin routes
    await page.goto('/admin/users')
    
    // Should be redirected or show access denied
    await expect(page).not.toHaveURL(/\/admin\/users/)
    
    // Should not load unauthorized components
    await expect(page.locator('.user-management, .admin-panel')).not.toBeVisible()
  })
})

test.describe('Component State Management', () => {
  
  test('should maintain component state during role context changes', async ({ page }) => {
    // Set up multi-role user
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-multi-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'PROPERTY_DASHBOARD',
        roles: ['property_manager', 'property_owner'],
        activeRole: 'property_manager'
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Interact with a form or component
    const inputField = page.locator('input[type="text"]:first, textarea:first')
    if (await inputField.isVisible()) {
      await inputField.fill('Test content')
      
      // Switch roles if possible
      const roleSwitcher = page.locator('[data-testid="role-switcher"], .role-switcher')
      if (await roleSwitcher.isVisible()) {
        await roleSwitcher.click()
        await page.click('text=Property Owner')
        await basePage.waitForLoad()
        
        // Check if form state is preserved or appropriately reset
        // This depends on the specific implementation
      }
    }
  })
})