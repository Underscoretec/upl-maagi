/**
 * Admin Tenant Management E2E Tests
 *
 * Tests the tenant management functionality in the admin dashboard including
 * operations center, express creation, templates, and health monitoring.
 * Verifies proper i18n translations in both English and French.
 */

import { test, expect } from '@playwright/test'

test.use({ storageState: 'tests/fixtures/.auth/admin.json' })

test.describe('Admin Tenant Management', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to dashboard and wait for admin redirect to system overview
    await page.goto('/dashboard')
    await page.waitForURL('**/system/overview', { timeout: 10000 })
  })

  test('should navigate to tenant operations center', async ({ page }) => {
    // Click on Tenant Operations Center link
    await page.click('text="Operations Center"')
    await page.waitForURL('**/tenants/operations-center')

    // Verify page loads correctly
    await expect(page.locator('h1, h2, h3').filter({ hasText: 'Operations Center' }).first()).toBeVisible()

    // Verify key elements are present
    await expect(page.locator('text="Centralized tenant management and monitoring"')).toBeVisible()
    await expect(page.locator('button:has-text("Create Express Tenant")')).toBeVisible()

    // Verify no raw i18n keys are visible
    await expect(page.locator('text="tenant.operationsCenter"')).not.toBeVisible()
    await expect(page.locator('text="tenant.actions"')).not.toBeVisible()
  })

  test('should navigate to tenant templates', async ({ page }) => {
    // Click on Tenant Templates link
    await page.click('text="Tenant Templates"')
    await page.waitForURL('**/tenants/templates')

    // Verify page loads correctly
    await expect(page.locator('h1, h2, h3').filter({ hasText: 'Tenant Templates' }).first()).toBeVisible()

    // Verify key elements are present
    await expect(page.locator('text="Predefined configurations for rapid tenant deployment"')).toBeVisible()

    // Verify no raw i18n keys are visible
    await expect(page.locator('text="tenant.templates"')).not.toBeVisible()
    await expect(page.locator('text="tenant.actions"')).not.toBeVisible()
  })

  test('should navigate to tenant health monitoring', async ({ page }) => {
    // Click on Health Monitoring link
    await page.click('text="Health Monitoring"')
    await page.waitForURL('**/tenants/health-monitoring')

    // Verify page loads correctly
    await expect(page.locator('h1, h2, h3').filter({ hasText: 'Health Monitoring' }).first()).toBeVisible()

    // Verify key elements are present
    await expect(page.locator('text="Monitor tenant system health and performance"')).toBeVisible()

    // Verify no raw i18n keys are visible
    await expect(page.locator('text="tenant.health"')).not.toBeVisible()
    await expect(page.locator('text="tenant.filters"')).not.toBeVisible()
  })

  test('should show express tenant creation modal', async ({ page }) => {
    await page.click('text="Operations Center"')
    await page.waitForURL('**/tenants/operations-center')

    // Click the Express Tenant Creation button
    await page.click('button:has-text("Express Tenant Creation")')

    // Verify modal or form appears
    await expect(page.locator('[role="dialog"], .modal, .overlay').first()).toBeVisible({ timeout: 5000 })
  })

  test('should verify French translations work correctly', async ({ page }) => {
    // First go to operations center in English
    await page.click('text="Operations Center"')
    await page.waitForURL('**/tenants/operations-center')

    // Switch to French (look for language switcher)
    const langSwitcher = page.locator('[data-testid="language-switcher"], .language-selector, button:has-text("EN"), button:has-text("FR")')
    if (await langSwitcher.isVisible()) {
      await langSwitcher.click()
      await page.click('text="FR", text="Français"')

      // Wait for translations to load
      await page.waitForTimeout(1000)

      // Verify French translations are loaded
      await expect(page.locator('text="Centre d\'Opérations"')).toBeVisible({ timeout: 5000 })
      await expect(page.locator('text="Gestion et surveillance centralisées des locataires"')).toBeVisible()

      // Test other pages in French
      await page.click('text="Modèles de Locataires"')
      await expect(page.locator('text="Configurations prédéfinies pour un déploiement rapide des locataires"')).toBeVisible()

      await page.click('text="Surveillance de la Santé"')
      await expect(page.locator('text="Surveiller la santé et les performances du système des locataires"')).toBeVisible()

      // Verify no raw i18n keys in French
      await expect(page.locator('text="tenant.operationsCenter"')).not.toBeVisible()
      await expect(page.locator('text="tenant.templates"')).not.toBeVisible()
      await expect(page.locator('text="tenant.health"')).not.toBeVisible()
    } else {
      // If no language switcher found, skip this test
      test.skip('Language switcher not found')
    }
  })

  test('should handle navigation between tenant management pages', async ({ page }) => {
    // Test navigation flow between all tenant management pages
    const pages = [
      { link: 'Operations Center', url: '**/tenants/operations-center', title: 'Operations Center' },
      { link: 'Tenant Templates', url: '**/tenants/templates', title: 'Tenant Templates' },
      { link: 'Health Monitoring', url: '**/tenants/health-monitoring', title: 'Health Monitoring' }
    ]

    for (const testPage of pages) {
      await page.click(`text="${testPage.link}"`)
      await page.waitForURL(testPage.url, { timeout: 10000 })

      // Verify page loads correctly
      await expect(page.locator('h1, h2, h3').filter({ hasText: testPage.title }).first()).toBeVisible()

      // Verify no loading states are stuck
      await expect(page.locator('text="Loading", .loading, .spinner')).not.toBeVisible({ timeout: 5000 })
    }
  })

  test('should verify all sidebar navigation links work', async ({ page }) => {
    // Get all tenant management navigation links
    const tenantLinks = page.locator('.sidebar, .navigation').locator('a, button').filter({
      hasText: /Operations Center|Tenant Templates|Health Monitoring|Express Tenant Creation/
    })

    const linkCount = await tenantLinks.count()

    for (let i = 0; i < linkCount; i++) {
      const link = tenantLinks.nth(i)
      const linkText = await link.textContent()

      if (linkText && !linkText.includes('tenant.')) {
        await link.click()

        // Wait for navigation or modal
        await page.waitForTimeout(1000)

        // Verify we're not on an error page
        await expect(page.locator('text="404", text="Page not found", text="Error"')).not.toBeVisible()

        // If it's a modal button, check for modal; otherwise check for page navigation
        if (linkText.includes('Express')) {
          await expect(page.locator('[role="dialog"], .modal, .overlay').first()).toBeVisible({ timeout: 2000 })
          // Close modal if opened
          const closeBtn = page.locator('[aria-label="Close"], button:has-text("Cancel"), button:has-text("×")')
          if (await closeBtn.isVisible()) {
            await closeBtn.click()
          }
        }
      }
    }
  })

  test('should verify no console errors during navigation', async ({ page }) => {
    const consoleErrors: string[] = []

    page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text())
      }
    })

    // Navigate through all tenant management pages
    await page.click('text="Operations Center"')
    await page.waitForTimeout(1000)

    await page.click('text="Tenant Templates"')
    await page.waitForTimeout(1000)

    await page.click('text="Health Monitoring"')
    await page.waitForTimeout(1000)

    // Filter out known acceptable errors (if any)
    const significantErrors = consoleErrors.filter(error =>
      !error.includes('WebSocket') &&
      !error.includes('favicon') &&
      !error.includes('Failed to load resource')
    )

    expect(significantErrors).toEqual([])
  })

  test('should verify responsive design on mobile', async ({ page }) => {
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 })

    // Navigate to operations center
    await page.click('text="Operations Center"')
    await page.waitForURL('**/tenants/operations-center')

    // Verify page is responsive and content is accessible
    await expect(page.locator('h1, h2, h3').filter({ hasText: 'Operations Center' }).first()).toBeVisible()

    // Check that content doesn't overflow
    const body = page.locator('body')
    const bodyBounds = await body.boundingBox()
    expect(bodyBounds?.width).toBeLessThanOrEqual(375)

    // Verify key elements are still accessible on mobile
    await expect(page.locator('text="Centralized tenant management"')).toBeVisible()
  })
})

test.describe('Admin Tenant Management - Debug Panel', () => {
  test.use({ storageState: 'tests/fixtures/.auth/admin.json' })

  test('should show admin detection in debug panel', async ({ page }) => {
    await page.goto('/dashboard')
    await page.waitForURL('**/system/overview', { timeout: 10000 })

    // Look for debug panel (only visible in development)
    const debugPanel = page.locator('.debug, [data-testid="debug-panel"]').first()

    if (await debugPanel.isVisible()) {
      // Verify admin detection is working
      await expect(debugPanel.locator('text="Is System Admin: true"')).toBeVisible()
      await expect(debugPanel.locator('text="UI Profile: ADMIN_DASHBOARD"')).toBeVisible()
    }
  })
})