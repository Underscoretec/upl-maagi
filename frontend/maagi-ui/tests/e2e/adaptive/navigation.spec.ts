/**
 * Adaptive Navigation E2E Tests
 * 
 * Tests the adaptive navigation component that changes based on user roles,
 * permissions, and UI profiles. Validates correct menu items, visibility,
 * and role-specific navigation behavior.
 */

import { test, expect } from '@playwright/test'
import { BasePage, createDashboardPage } from '../../utils/page-objects'
import { testUsers } from '../../fixtures/users'
import { UIProfile } from '@/types/roles'

test.describe('Adaptive Navigation - Role-Based Menus', () => {
  
  test('should display admin-specific navigation menu', async ({ page }) => {
    // Use admin authentication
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
    
    // Verify admin-specific navigation items
    await expect(page.locator('nav text=Users, nav text=Gestion Utilisateurs')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('nav text=Roles, nav text=Rôles')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('nav text=System Settings, nav text=Paramètres Système')).toBeVisible({ timeout: 5000 })
    
    // Verify non-admin items are not shown
    await expect(page.locator('nav text=My Properties')).not.toBeVisible()
    await expect(page.locator('nav text=Work Orders')).not.toBeVisible()
  })

  test('should display agency manager navigation menu', async ({ page }) => {
    // Use agency manager authentication
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-agency-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'AGENCY_DASHBOARD',
        roles: ['agency_manager'],
        permissions: ['properties:*', 'owners:*', 'financial:read']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Verify agency-specific navigation items
    await expect(page.locator('nav text=Properties, nav text=Biens')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('nav text=Owners, nav text=Propriétaires')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('nav text=Financial, nav text=Financier')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('nav text=Reports, nav text=Rapports')).toBeVisible({ timeout: 5000 })
    
    // Verify admin-only items are not shown
    await expect(page.locator('nav text=System Settings')).not.toBeVisible()
    await expect(page.locator('nav text=Users')).not.toBeVisible()
  })

  test('should display renter-specific navigation menu', async ({ page }) => {
    // Use renter authentication
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-renter-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter'],
        permissions: ['maintenance:create', 'communication:*', 'documents:read']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Verify renter-specific navigation items
    await expect(page.locator('nav text=Maintenance, nav text=Demandes de Réparation')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('nav text=Messages, nav text=Communication')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('nav text=Documents, nav text=Documents de Bail')).toBeVisible({ timeout: 5000 })
    
    // Verify management items are not shown
    await expect(page.locator('nav text=Properties')).not.toBeVisible()
    await expect(page.locator('nav text=Users')).not.toBeVisible()
    await expect(page.locator('nav text=Financial')).not.toBeVisible()
  })

  test('should display vendor-specific navigation menu', async ({ page }) => {
    // Use vendor authentication
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-vendor-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'VENDOR_PORTAL',
        roles: ['vendor'],
        permissions: ['maintenance:*', 'work_orders:*', 'invoices:write']
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Verify vendor-specific navigation items
    await expect(page.locator('nav text=Work Orders, nav text=Ordres de Travail')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('nav text=Invoices, nav text=Facturation')).toBeVisible({ timeout: 5000 })
    
    // Verify non-vendor items are not shown
    await expect(page.locator('nav text=Properties')).not.toBeVisible()
    await expect(page.locator('nav text=Owners')).not.toBeVisible()
  })
})

test.describe('Adaptive Navigation - Permission-Based Visibility', () => {
  
  test('should hide navigation items based on missing permissions', async ({ page }) => {
    // Use limited permissions
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-limited-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'PROPERTY_DASHBOARD',
        roles: ['property_manager'],
        permissions: ['maintenance:read', 'communication:read'] // Limited permissions
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Should show items with read permissions
    await expect(page.locator('nav text=Maintenance')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('nav text=Communication')).toBeVisible({ timeout: 5000 })
    
    // Should hide items without permissions
    await expect(page.locator('nav text=Financial')).not.toBeVisible()
    await expect(page.locator('nav text=Users')).not.toBeVisible()
  })

  test('should show all navigation items with admin permissions', async ({ page }) => {
    // Use admin permissions (all access)
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-admin-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'ADMIN_DASHBOARD',
        roles: ['system_admin'],
        permissions: ['*'] // All permissions
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Should show all admin navigation items
    const adminItems = ['Dashboard', 'Users', 'Roles', 'System Settings']
    
    for (const item of adminItems) {
      await expect(page.locator(`nav text=${item}`)).toBeVisible({ timeout: 2000 })
    }
  })
})

test.describe('Adaptive Navigation - Responsive Behavior', () => {
  
  test('should adapt navigation for mobile viewport', async ({ page }) => {
    // Use agency authentication
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-agency-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'AGENCY_DASHBOARD',
        roles: ['agency_manager']
      }))
    })
    
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Look for mobile menu button
    const mobileMenuButton = page.locator('[data-testid="mobile-menu"], .mobile-menu-button, .hamburger-menu')
    
    if (await mobileMenuButton.isVisible()) {
      // Click mobile menu button
      await mobileMenuButton.click()
      
      // Navigation should become visible
      await expect(page.locator('nav, .navigation-menu')).toBeVisible()
      
      // Should still show correct role-based items
      await expect(page.locator('nav text=Properties')).toBeVisible()
    }
  })

  test('should maintain navigation state on screen size changes', async ({ page }) => {
    // Use property manager authentication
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
    
    // Start with desktop
    await page.setViewportSize({ width: 1920, height: 1080 })
    await expect(page.locator('nav text=Maintenance')).toBeVisible()
    
    // Change to tablet
    await page.setViewportSize({ width: 768, height: 1024 })
    await basePage.waitForLoad()
    await expect(page.locator('nav text=Maintenance')).toBeVisible({ timeout: 5000 })
    
    // Change to mobile
    await page.setViewportSize({ width: 375, height: 667 })
    await basePage.waitForLoad()
    
    // Navigation might be hidden behind mobile menu, but menu button should exist
    const hasNavigation = await page.locator('nav text=Maintenance').isVisible() ||
                           await page.locator('[data-testid="mobile-menu"], .mobile-menu-button').isVisible()
    
    expect(hasNavigation).toBeTruthy()
  })
})

test.describe('Adaptive Navigation - Language Support', () => {
  
  test('should display navigation in French for agency manager', async ({ page }) => {
    // Set up French language preference
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-agency-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'AGENCY_DASHBOARD',
        roles: ['agency_manager'],
        preferences: { language: 'fr' }
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Switch to French if not already
    const languageSwitcher = page.locator('[data-testid="language-switcher"], .language-switcher')
    if (await languageSwitcher.isVisible()) {
      await languageSwitcher.click()
      await page.click('text=Français, text=FR, [data-lang="fr"]')
      await basePage.waitForLoad()
    }
    
    // Verify French navigation labels for agency context
    await expect(page.locator('nav text=Biens')).toBeVisible({ timeout: 10000 })
    await expect(page.locator('nav text=Gestion d\'Agence, nav text=Tableau de Bord Agence')).toBeVisible({ timeout: 5000 })
  })

  test('should display navigation in French for renter portal', async ({ page }) => {
    // Set up French language preference for renter
    await page.context().addInitScript(() => {
      localStorage.setItem('auth_token', 'mock-renter-token')
      localStorage.setItem('user_profile', JSON.stringify({
        uiProfile: 'RENTER_PORTAL',
        roles: ['renter'],
        preferences: { language: 'fr' }
      }))
    })
    
    const basePage = new BasePage(page)
    await basePage.goto('/dashboard')
    await basePage.waitForLoad()
    
    // Switch to French
    const languageSwitcher = page.locator('[data-testid="language-switcher"], .language-switcher')
    if (await languageSwitcher.isVisible()) {
      await languageSwitcher.click()
      await page.click('text=Français, text=FR, [data-lang="fr"]')
      await basePage.waitForLoad()
    }
    
    // Verify French navigation labels for renter context
    await expect(page.locator('nav text=Demandes de Réparation')).toBeVisible({ timeout: 10000 })
    await expect(page.locator('nav text=Messages')).toBeVisible({ timeout: 5000 })
    await expect(page.locator('nav text=Documents de Bail')).toBeVisible({ timeout: 5000 })
  })

  test('should switch navigation language dynamically', async ({ page }) => {
    // Use admin authentication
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
    
    // Start with English
    await expect(page.locator('nav text=System Administration')).toBeVisible({ timeout: 5000 })
    
    // Switch to French
    await basePage.switchLanguage('fr')
    
    // Verify French labels appear
    await expect(page.locator('nav text=Administration Système')).toBeVisible({ timeout: 10000 })
    await expect(page.locator('nav text=Gestion Utilisateurs')).toBeVisible({ timeout: 5000 })
    
    // Switch back to English
    await basePage.switchLanguage('en')
    
    // Verify English labels return
    await expect(page.locator('nav text=System Administration')).toBeVisible({ timeout: 10000 })
    await expect(page.locator('nav text=Users')).toBeVisible({ timeout: 5000 })
  })
})

test.describe('Adaptive Navigation - Integration', () => {
  
  test('should maintain navigation state during role switching', async ({ page }) => {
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
    
    // Verify initial role navigation
    await expect(page.locator('nav text=Maintenance')).toBeVisible({ timeout: 5000 })
    
    // Switch roles if role switcher exists
    const roleSwitcher = page.locator('[data-testid="role-switcher"], .role-switcher')
    if (await roleSwitcher.isVisible()) {
      await roleSwitcher.click()
      await page.click('text=Property Owner, text=Owner')
      await basePage.waitForLoad()
      
      // Navigation should update to owner view
      await expect(page.locator('nav text=My Properties')).toBeVisible({ timeout: 10000 })
    }
  })
})