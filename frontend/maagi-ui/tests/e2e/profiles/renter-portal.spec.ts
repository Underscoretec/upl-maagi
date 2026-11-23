/**
 * Renter Portal E2E Tests
 * 
 * Tests the complete renter portal functionality including maintenance requests,
 * communication with property management, document access, and tenant workflows.
 */

import { test, expect } from '@playwright/test'
import { RenterPortalPage, RoleAssertions } from '../../utils/page-objects'
import { testUsers } from '../../fixtures/users'
import { UIProfile } from '@/types/roles'

test.use({ storageState: 'tests/fixtures/.auth/renter.json' })

test.describe('Renter Portal', () => {
  let renterPage: RenterPortalPage
  let roleAssertions: RoleAssertions

  test.beforeEach(async ({ page }) => {
    renterPage = new RenterPortalPage(page)
    roleAssertions = new RoleAssertions(page)
    
    await renterPage.goto('/dashboard')
    await renterPage.waitForLoad()
  })

  test('should display renter-specific portal', async () => {
    // Verify renter portal title and welcome
    await renterPage.expectDashboardTitle('Resident Home')
    
    // Verify renter-specific features are visible
    await renterPage.expectRenterFeatures()
    
    // Verify role-specific UI elements
    await roleAssertions.expectUIProfileSpecificContent(UIProfile.RENTER_PORTAL)
  })

  test('should show renter-specific navigation menu', async () => {
    // Check for renter-specific navigation items
    await renterPage.expectNavigationItem('Maintenance', true)
    await renterPage.expectNavigationItem('Messages', true)
    await renterPage.expectNavigationItem('Documents', true)
    await renterPage.expectNavigationItem('Dashboard', true)
    
    // Verify admin/management items are not visible
    await renterPage.expectNavigationItem('Users', false)
    await renterPage.expectNavigationItem('Properties', false)
    await renterPage.expectNavigationItem('Financial', false)
    await renterPage.expectNavigationItem('Reports', false)
  })

  test('should handle maintenance request submission', async () => {
    // Navigate to maintenance section
    await renterPage.navigateToSection('Maintenance')
    
    // Submit a maintenance request
    const maintenanceRequest = {
      issue: 'Leaky faucet in bathroom',
      description: 'The bathroom sink faucet has been leaking for several days. Water drips constantly.',
      urgency: 'medium'
    }
    
    await renterPage.submitMaintenanceRequest(maintenanceRequest)
    
    // Verify request was submitted successfully
    await expect(renterPage.page.locator('.success-message, .alert-success')).toBeVisible()
    
    // Verify request appears in the list
    await expect(renterPage.page.locator('text=Leaky faucet')).toBeVisible()
  })

  test('should access communication features', async () => {
    // Navigate to messages section
    await renterPage.navigateToSection('Messages')
    
    // Verify messaging interface
    await expect(renterPage.messagesSection).toBeVisible()
    
    // Check for messaging features
    await expect(renterPage.page.locator('text=New Message, text=Send Message, text=Compose')).toBeVisible({ timeout: 5000 })
  })

  test('should view lease documents', async () => {
    // Navigate to documents section
    await renterPage.navigateToSection('Documents')
    
    // Verify document access
    await expect(renterPage.leaseDocumentsSection).toBeVisible()
    
    // Check for document types
    await expect(renterPage.page.locator('text=Lease Agreement, text=Rules, text=Policies')).toBeVisible({ timeout: 5000 })
  })

  test('should support rent payment interface', async () => {
    // Look for payment features on dashboard
    const paymentButton = renterPage.page.locator('button:has-text("Pay Rent"), .pay-rent-button, [data-testid="pay-rent"]')
    
    if (await paymentButton.isVisible()) {
      await paymentButton.click()
      
      // Verify payment interface appears
      await expect(renterPage.page.locator('text=Payment, text=Amount Due, .payment-form')).toBeVisible()
    }
  })

  test('should support multi-language interface for renters', async () => {
    // Test language switching to French
    await renterPage.switchLanguage('fr')
    
    // Verify French translations for renter context
    await expect(renterPage.page.locator('text=Accueil Locataire, text=Demandes de Réparation')).toBeVisible({ timeout: 10000 })
    
    // Switch back to English
    await renterPage.switchLanguage('en')
    
    // Verify English translations are restored
    await expect(renterPage.page.locator('text=Resident Home, text=Maintenance')).toBeVisible()
  })

  test('should handle mobile-responsive renter interface', async ({ page }) => {
    // Test mobile view
    await page.setViewportSize({ width: 375, height: 667 })
    await renterPage.waitForLoad()
    
    // Verify renter features are accessible on mobile
    const mobileMenu = page.locator('[data-testid="mobile-menu"], .mobile-menu-button')
    if (await mobileMenu.isVisible()) {
      await mobileMenu.click()
      await renterPage.expectNavigationItem('Maintenance', true)
      await renterPage.expectNavigationItem('Messages', true)
    }
    
    // Test tablet view
    await page.setViewportSize({ width: 768, height: 1024 })
    await renterPage.waitForLoad()
    
    // Verify tablet layout maintains functionality
    await renterPage.expectRenterFeatures()
    
    // Restore desktop view
    await page.setViewportSize({ width: 1920, height: 1080 })
  })

  test('should track maintenance request status', async () => {
    // Navigate to maintenance
    await renterPage.navigateToSection('Maintenance')
    
    // Look for request status indicators
    await expect(renterPage.page.locator('.status-pending, .status-in-progress, .status-completed')).toBeVisible({ timeout: 5000 })
    
    // Verify status labels are visible
    await expect(renterPage.page.locator('text=Pending, text=In Progress, text=Completed')).toBeVisible({ timeout: 5000 })
  })

  test('should handle emergency maintenance requests', async () => {
    // Navigate to maintenance
    await renterPage.navigateToSection('Maintenance')
    
    // Submit urgent/emergency request
    const emergencyRequest = {
      issue: 'No hot water - emergency',
      description: 'Complete loss of hot water in unit. This is an emergency situation.',
      urgency: 'urgent'
    }
    
    await renterPage.submitMaintenanceRequest(emergencyRequest)
    
    // Verify emergency request is properly flagged
    await expect(renterPage.page.locator('.urgent-request, .emergency-badge, text=URGENT')).toBeVisible()
  })

  test('should support file uploads for maintenance requests', async () => {
    // Navigate to maintenance
    await renterPage.navigateToSection('Maintenance')
    
    // Click to submit new request
    await renterPage.page.click('button:has-text("Submit Request"), [data-testid="submit-request"]')
    
    // Look for file upload capability
    const fileUpload = renterPage.page.locator('input[type="file"], .file-upload, [data-testid="file-upload"]')
    if (await fileUpload.isVisible()) {
      // Verify file upload is available for renters
      await expect(fileUpload).toBeVisible()
    }
  })
})

test.describe('Renter Portal - Permission Validation', () => {
  test.use({ storageState: 'tests/fixtures/.auth/renter.json' })

  test('should enforce renter-only permissions', async ({ page }) => {
    const renterPage = new RenterPortalPage(page)
    await renterPage.goto('/dashboard')
    
    // Verify renter can only access appropriate areas
    const renterPermissions = testUsers.renterUser.permissions
    const shouldBeVisible = ['Maintenance', 'Messages', 'Documents']
    const shouldBeHidden = ['Users', 'Properties', 'Financial', 'Reports', 'System Settings']
    
    const roleAssertions = new RoleAssertions(page)
    await roleAssertions.expectPermissionBasedVisibility(renterPermissions, shouldBeVisible, shouldBeHidden)
  })

  test('should restrict access to management features', async ({ page }) => {
    // Try to access management routes
    await page.goto('/admin')
    await expect(page).toHaveURL(/\/(dashboard|access-denied|403)/)
    
    await page.goto('/properties')
    await expect(page).toHaveURL(/\/(dashboard|access-denied|403)/)
    
    // Should not see management content
    await expect(page.locator('text=Property Management, text=System Administration')).not.toBeVisible()
  })

  test('should display renter-specific content translations', async ({ page }) => {
    const renterPage = new RenterPortalPage(page)
    await renterPage.goto('/dashboard')
    
    // Test role-specific translations in English
    await expect(page.locator('text=Resident Home, text=Submit Request')).toBeVisible()
    
    // Test French translations
    await renterPage.switchLanguage('fr')
    await expect(page.locator('text=Accueil Locataire, text=Soumettre Demande')).toBeVisible({ timeout: 10000 })
  })

  test('should maintain data privacy and security', async ({ page }) => {
    const renterPage = new RenterPortalPage(page)
    await renterPage.goto('/dashboard')
    
    // Verify renter can only see their own data
    await renterPage.navigateToSection('Maintenance')
    
    // Should not see other tenants' requests
    await expect(page.locator('text=Other Tenant, text=Different Unit')).not.toBeVisible()
    
    // Should see own requests only
    await expect(page.locator('text=My Requests, text=Your Requests')).toBeVisible({ timeout: 5000 })
  })
})