/**
 * Agency Dashboard E2E Tests
 * 
 * Tests the complete agency dashboard functionality including property management,
 * owner relations, financial oversight, and agency-specific workflows.
 */

import { test, expect } from '@playwright/test'
import { AgencyDashboardPage, RoleAssertions } from '../../utils/page-objects'
import { testUsers } from '../../fixtures/users'
import { UIProfile } from '@/types/roles'

test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

test.describe('Agency Dashboard', () => {
  let agencyPage: AgencyDashboardPage
  let roleAssertions: RoleAssertions

  test.beforeEach(async ({ page }) => {
    agencyPage = new AgencyDashboardPage(page)
    roleAssertions = new RoleAssertions(page)
    
    await agencyPage.goto('/dashboard')
    await agencyPage.waitForLoad()
  })

  test('should display agency-specific dashboard', async () => {
    // Verify agency dashboard title and content
    await agencyPage.expectDashboardTitle('Agency Management')
    
    // Verify agency-specific features are visible
    await agencyPage.expectAgencyFeatures()
    
    // Verify role-specific UI elements
    await roleAssertions.expectUIProfileSpecificContent(UIProfile.AGENCY_DASHBOARD)
  })

  test('should show agency-specific navigation menu', async () => {
    // Check for agency-specific navigation items
    await agencyPage.expectNavigationItem('Properties', true)
    await agencyPage.expectNavigationItem('Owners', true)
    await agencyPage.expectNavigationItem('Financial', true)
    await agencyPage.expectNavigationItem('Reports', true)
    
    // Verify admin-only items are not visible
    await agencyPage.expectNavigationItem('System Settings', false)
    await agencyPage.expectNavigationItem('Users', false)
    
    // Verify other role-specific items are not visible
    await agencyPage.expectNavigationItem('Work Orders', false)
    await agencyPage.expectNavigationItem('My Properties', false)
  })

  test('should handle property management workflows', async () => {
    // Navigate to properties section
    await agencyPage.navigateToSection('Properties')
    
    // Test property creation
    const newProperty = {
      name: 'Test Property',
      address: '123 Test Street, Test City, TC 12345',
      ownerId: 'owner-001'
    }
    
    await agencyPage.addNewProperty(newProperty)
    
    // Verify property was created
    await expect(agencyPage.page.locator('.success-message, .alert-success')).toBeVisible()
  })

  test('should manage property owners', async () => {
    // Navigate to owners section
    await agencyPage.navigateToSection('Owners')
    
    // Verify owners management interface
    await expect(agencyPage.ownersSection).toBeVisible()
    
    // Check for owner-related actions
    await expect(agencyPage.page.locator('text=Add Owner, text=Contact Owner')).toBeVisible({ timeout: 5000 })
  })

  test('should access financial overview', async () => {
    // Navigate to financial section
    await agencyPage.navigateToSection('Financial')
    
    // Verify financial interface is available
    await expect(agencyPage.financialSection).toBeVisible()
    
    // Look for financial metrics and reports
    await expect(agencyPage.page.locator('text=Revenue, text=Expenses, text=Profit')).toBeVisible({ timeout: 5000 })
  })

  test('should generate and view reports', async () => {
    // Navigate to reports section
    await agencyPage.navigateToSection('Reports')
    
    // Verify reports interface
    await expect(agencyPage.reportsSection).toBeVisible()
    
    // Check for report types
    await expect(agencyPage.page.locator('text=Property Report, text=Financial Report, text=Occupancy Report')).toBeVisible({ timeout: 5000 })
  })

  test('should support multi-language interface', async () => {
    // Test language switching to French
    await agencyPage.switchLanguage('fr')
    
    // Verify French translations for agency context
    await expect(agencyPage.page.locator('text=Gestion d\'Agence, text=Biens')).toBeVisible({ timeout: 10000 })
    
    // Switch back to English
    await agencyPage.switchLanguage('en')
    
    // Verify English translations are restored
    await expect(agencyPage.page.locator('text=Agency Management, text=Properties')).toBeVisible()
  })

  test('should maintain proper permissions across sections', async () => {
    // Test navigation through different sections
    const sections = ['Properties', 'Owners', 'Financial', 'Reports']
    
    for (const section of sections) {
      await agencyPage.navigateToSection(section)
      await agencyPage.waitForLoad()
      
      // Verify section is accessible and loaded
      await expect(agencyPage.page.locator(`h1, h2, .section-title`)).toContainText(section, { timeout: 5000 })
    }
  })

  test('should handle responsive design for agency interface', async ({ page }) => {
    // Test mobile view
    await page.setViewportSize({ width: 375, height: 667 })
    await agencyPage.waitForLoad()
    
    // Verify agency features are accessible on mobile
    const mobileMenu = page.locator('[data-testid="mobile-menu"], .mobile-menu-button')
    if (await mobileMenu.isVisible()) {
      await mobileMenu.click()
      await agencyPage.expectNavigationItem('Properties', true)
    }
    
    // Test tablet view
    await page.setViewportSize({ width: 768, height: 1024 })
    await agencyPage.waitForLoad()
    
    // Verify tablet layout
    await agencyPage.expectAgencyFeatures()
    
    // Restore desktop view
    await page.setViewportSize({ width: 1920, height: 1080 })
  })

  test('should handle agency-specific data loading', async () => {
    // Test data loading states
    await agencyPage.page.reload()
    
    // Should show loading state initially
    await expect(agencyPage.page.locator('.loading, .spinner, text=Loading')).toBeVisible({ timeout: 2000 })
    
    // Should load agency data
    await agencyPage.waitForLoad()
    await agencyPage.expectAgencyFeatures()
  })

  test('should support agency-specific search and filtering', async () => {
    // Navigate to properties
    await agencyPage.navigateToSection('Properties')
    
    // Test search functionality
    const searchInput = agencyPage.page.locator('input[type="search"], input[placeholder*="search"], .search-input')
    if (await searchInput.isVisible()) {
      await searchInput.fill('Test Property')
      await agencyPage.page.keyboard.press('Enter')
      await agencyPage.waitForLoad()
    }
    
    // Test filtering
    const filterButton = agencyPage.page.locator('button:has-text("Filter"), .filter-button, [data-testid="filter"]')
    if (await filterButton.isVisible()) {
      await filterButton.click()
      await expect(agencyPage.page.locator('.filter-menu, .filter-panel')).toBeVisible()
    }
  })
})

test.describe('Agency Dashboard - Permission Validation', () => {
  test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

  test('should enforce agency manager permissions', async ({ page }) => {
    const agencyPage = new AgencyDashboardPage(page)
    await agencyPage.goto('/dashboard')
    
    // Verify agency manager can access appropriate areas
    const agencyPermissions = testUsers.agencyManager.permissions
    const shouldBeVisible = ['Properties', 'Owners', 'Financial', 'Reports']
    const shouldBeHidden = ['System Settings', 'Users', 'Roles']
    
    const roleAssertions = new RoleAssertions(page)
    await roleAssertions.expectPermissionBasedVisibility(agencyPermissions, shouldBeVisible, shouldBeHidden)
  })

  test('should display agency-specific content translations', async ({ page }) => {
    const agencyPage = new AgencyDashboardPage(page)
    await agencyPage.goto('/dashboard')
    
    // Test role-specific translations in English
    await expect(page.locator('text=Agency Management')).toBeVisible()
    
    // Test French translations
    await agencyPage.switchLanguage('fr')
    await expect(page.locator('text=Gestion d\'Agence')).toBeVisible({ timeout: 10000 })
  })

  test('should restrict access to admin-only features', async ({ page }) => {
    // Try to access admin-only routes
    await page.goto('/admin/users')
    
    // Should be redirected or show access denied
    await expect(page).toHaveURL(/\/(dashboard|access-denied|403)/)
    
    // Should not see admin-specific content
    await expect(page.locator('text=System Administration')).not.toBeVisible()
  })
})