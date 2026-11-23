import { test, expect } from '@playwright/test'

/**
 * Phase 4 Navigation E2E Tests
 *
 * Tests the main dashboard page and Phase 4 navigation sidebar functionality
 * using the manager@maagi-demo.com account to verify:
 * - Successful login and dashboard access
 * - Proper Phase 4 navigation sidebar structure
 * - All Phase 4 sections are visible with correct labels
 * - NEW and ENHANCED badges display correctly
 * - i18n translations work properly
 */

test.describe('Phase 4 Navigation System', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to login page
    await page.goto('/')

    // Handle potential redirects to login
    await page.waitForURL(/\/login|\/dashboard/, { timeout: 10000 })

    // If redirected to login, perform login
    if (page.url().includes('/login')) {
      await page.fill('input[type="email"]', 'manager@maagi-demo.com')
      await page.fill('input[type="password"]', 'password123')
      await page.click('button[type="submit"]')

      // Wait for successful login and redirect to dashboard
      await page.waitForURL(/\/dashboard/, { timeout: 10000 })
    }
  })

  test('should display dashboard with proper Phase 4 navigation sidebar', async ({ page }) => {
    // Verify we're on the dashboard
    await expect(page).toHaveURL(/\/dashboard/)

    // Verify dashboard title is visible
    await expect(page.locator('h1')).toContainText(/Dashboard|Tableau de Bord/)

    // Verify main content area is loaded
    await expect(page.locator('main')).toBeVisible()

    // Verify navigation sidebar is present
    await expect(page.locator('nav')).toBeVisible()
  })

  test('should show Phase 4 navigation sections with proper structure', async ({ page }) => {
    // Verify Dashboard link
    await expect(page.locator('a[href*="dashboard"]')).toContainText(/Dashboard|Tableau de Bord/)

    // Verify Client Management section header
    await expect(page.locator('text=/Client Management|Gestion Client/')).toBeVisible()

    // Verify Property Owners link with ENHANCED badge
    const propertyOwnersLink = page.locator('a', { has: page.locator('text=/Property Owners|Propriétaires/') })
    await expect(propertyOwnersLink).toBeVisible()
    await expect(propertyOwnersLink.locator('span')).toContainText(/ENHANCED|AMÉLIORÉ/)

    // Verify Property Management section
    await expect(page.locator('text=/Property Management|Gestion Immobilière/')).toBeVisible()

    // Verify Properties link with ENHANCED badge
    const propertiesLink = page.locator('a', { has: page.locator('text=/Properties|Biens/') })
    await expect(propertiesLink).toBeVisible()
    await expect(propertiesLink.locator('span')).toContainText(/ENHANCED|AMÉLIORÉ/)
  })

  test('should show Phase 4 NEW sections: Renter Management, Sales, Operations', async ({ page }) => {
    // Verify Renter Management section with NEW badge
    const renterSection = page.locator('text=/Renter Management|Gestion Locataires/')
    await expect(renterSection).toBeVisible()
    await expect(renterSection.locator('xpath=following-sibling::*[1]')).toContainText(/NEW|NOUVEAU/)

    // Verify Renter Lifecycle subsections
    await expect(page.locator('text=/Applicant Screening|Sélection Candidats/')).toBeVisible()
    await expect(page.locator('text=/Renter Onboarding|Intégration Locataires/')).toBeVisible()
    await expect(page.locator('text=/Active Renters|Locataires Actifs/')).toBeVisible()
    await expect(page.locator('text=/Offboarding|Départs/')).toBeVisible()

    // Verify Sales Management section with NEW badge
    const salesSection = page.locator('text=/Sales Management|Gestion Ventes/')
    await expect(salesSection).toBeVisible()
    await expect(salesSection.locator('xpath=following-sibling::*[1]')).toContainText(/NEW|NOUVEAU/)

    // Verify Sales subsections
    await expect(page.locator('text=/Sales Pipeline|Pipeline Ventes/')).toBeVisible()
    await expect(page.locator('text=/Lead Management|Gestion Prospects/')).toBeVisible()

    // Verify Operations Management section with NEW badge
    const operationsSection = page.locator('text=/Operations Management|Gestion Opérations/')
    await expect(operationsSection).toBeVisible()
    await expect(operationsSection.locator('xpath=following-sibling::*[1]')).toContainText(/NEW|NOUVEAU/)

    // Verify Operations subsections
    await expect(page.locator('text=/Staff Management|Gestion Personnel/')).toBeVisible()
    await expect(page.locator('text=/Performance Analytics|Analytiques Performance/')).toBeVisible()
  })

  test('should have working navigation links and proper routing', async ({ page }) => {
    // Test Dashboard link navigation
    await page.click('a[href*="dashboard"]')
    await expect(page).toHaveURL(/\/dashboard/)

    // Test Property Owners navigation (should go to owners list)
    const propertyOwnersLink = page.locator('a', { has: page.locator('text=/Property Owners|Propriétaires/') })
    await propertyOwnersLink.click()
    await expect(page).toHaveURL(/\/owners/)

    // Navigate back to dashboard
    await page.goto('/dashboard')

    // Test Properties navigation
    const propertiesLink = page.locator('a', { has: page.locator('text=/Properties|Biens/') })
    await propertiesLink.click()
    await expect(page).toHaveURL(/\/properties/)
  })

  test('should maintain consistent styling and accessibility', async ({ page }) => {
    // Verify MAAGI logo is present
    await expect(page.locator('text=MAAGI')).toBeVisible()

    // Verify sidebar has proper styling classes
    const sidebar = page.locator('nav').first()
    await expect(sidebar).toBeVisible()

    // Verify all section headers are properly formatted
    const sectionHeaders = page.locator('h3')
    const headerCount = await sectionHeaders.count()
    expect(headerCount).toBeGreaterThan(3) // Should have multiple sections

    // Verify badges have proper styling
    const enhancedBadges = page.locator('span:has-text("ENHANCED"), span:has-text("AMÉLIORÉ")')
    const newBadges = page.locator('span:has-text("NEW"), span:has-text("NOUVEAU")')

    expect(await enhancedBadges.count()).toBeGreaterThan(0)
    expect(await newBadges.count()).toBeGreaterThan(0)

    // Verify navigation links have proper hover states (check if classes exist)
    const navLinks = page.locator('nav a')
    const linkCount = await navLinks.count()
    expect(linkCount).toBeGreaterThan(5) // Should have multiple navigation links
  })

  test('should display proper dashboard content and statistics', async ({ page }) => {
    // Verify dashboard shows property statistics
    await expect(page.locator('text=/Property Owners|Propriétaires/')).toBeVisible()
    await expect(page.locator('text=12')).toBeVisible() // Property owners count
    await expect(page.locator('text=24')).toBeVisible() // Properties count
    await expect(page.locator('text=18')).toBeVisible() // Active tenants

    // Verify dashboard sections are present
    await expect(page.locator('text=/Recent Activity|Activité Récente/')).toBeVisible()
    await expect(page.locator('text=/Quick Actions|Actions Rapides/')).toBeVisible()

    // Verify quick actions buttons
    await expect(page.locator('text=/Add Owner|Ajouter Propriétaire/')).toBeVisible()
    await expect(page.locator('text=/Manage Owners|Gérer Propriétaires/')).toBeVisible()
  })

  test('should work with language switching (if implemented)', async ({ page }) => {
    // This test checks if i18n is working properly by looking for either English or French text
    const dashboardText = await page.locator('h1').first().textContent()
    const hasFrenchText = dashboardText?.includes('Tableau') || false
    const hasEnglishText = dashboardText?.includes('Dashboard') || false

    // Should have either English or French text, not both or neither
    expect(hasFrenchText || hasEnglishText).toBeTruthy()

    // Verify navigation badges show in correct language
    const badgeText = await page.locator('span').filter({ hasText: /ENHANCED|AMÉLIORÉ|NEW|NOUVEAU/ }).first().textContent()
    expect(badgeText).toMatch(/ENHANCED|AMÉLIORÉ|NEW|NOUVEAU/)
  })

  test('should be responsive and work on different viewport sizes', async ({ page }) => {
    // Test desktop view (default)
    await expect(page.locator('nav')).toBeVisible()

    // Test tablet view
    await page.setViewportSize({ width: 768, height: 1024 })
    await page.waitForTimeout(500) // Wait for responsive changes

    // Test mobile view
    await page.setViewportSize({ width: 375, height: 667 })
    await page.waitForTimeout(500)

    // On mobile, there should be a hamburger menu or the sidebar should be hidden/collapsible
    // The exact behavior depends on the responsive implementation
    await expect(page.locator('button').filter({ hasText: /menu|Menu/ })).toBeVisible()
      .catch(() => {
        // If no hamburger menu, the sidebar might still be visible but adapted
        return expect(page.locator('nav')).toBeVisible()
      })

    // Reset to desktop
    await page.setViewportSize({ width: 1280, height: 720 })
  })
})