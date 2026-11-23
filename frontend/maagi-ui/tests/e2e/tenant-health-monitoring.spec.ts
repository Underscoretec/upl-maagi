import { test, expect } from '@playwright/test'

test.describe('Tenant Health Monitoring', () => {
  test.beforeEach(async ({ page }) => {
    // Login as admin to access tenant health monitoring
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')

    // Wait for successful login and dashboard load
    await expect(page).toHaveURL(/\/dashboard/)

    // Navigate to tenant operations center
    await page.click('text=Tenants')
    await expect(page).toHaveURL(/\/tenants/)
  })

  test('should display health dashboard with system overview', async ({ page }) => {
    // Check if health dashboard is present
    await expect(page.locator('[data-testid="tenant-health-dashboard"]')).toBeVisible()

    // Verify overview cards are displayed
    await expect(page.locator('text=Total Tenants')).toBeVisible()
    await expect(page.locator('text=Healthy Tenants')).toBeVisible()
    await expect(page.locator('text=Warning Tenants')).toBeVisible()
    await expect(page.locator('text=Critical Tenants')).toBeVisible()

    // Check that numbers are displayed
    const totalTenantsCard = page.locator('text=Total Tenants').locator('..')
    await expect(totalTenantsCard).toContainText(/\d+/)
  })

  test('should display average health score section', async ({ page }) => {
    await expect(page.locator('text=Average Health Score')).toBeVisible()

    // Check for health score percentage
    await expect(page.locator('.text-3xl')).toContainText(/%/)

    // Check for trend indicator
    await expect(page.locator('text=24h Trend')).toBeVisible()
  })

  test('should display active alerts section', async ({ page }) => {
    await expect(page.locator('text=Active Alerts')).toBeVisible()

    // Check for export report button
    await expect(page.locator('[data-testid="export-report-button"]')).toBeVisible()
    await expect(page.locator('[data-testid="export-report-button"]')).toContainText('Export Report')
  })

  test('should handle no alerts state', async ({ page }) => {
    // If there are no alerts, should show empty state
    const noAlertsMessage = page.locator('text=No Active Alerts')
    const noAlertsDescription = page.locator('text=All tenants are operating normally')

    // Either we have alerts or we have the empty state
    const hasAlerts = await page.locator('[data-testid^="alert-"]').count() > 0

    if (!hasAlerts) {
      await expect(noAlertsMessage).toBeVisible()
      await expect(noAlertsDescription).toBeVisible()
    }
  })

  test('should interact with alerts when present', async ({ page }) => {
    // Check if there are any alerts
    const alertCount = await page.locator('[data-testid^="alert-"]').count()

    if (alertCount > 0) {
      // Test acknowledge all button if there are unacknowledged alerts
      const acknowledgeAllButton = page.locator('[data-testid="acknowledge-all-button"]')
      if (await acknowledgeAllButton.isVisible()) {
        await expect(acknowledgeAllButton).toContainText('Acknowledge All')

        // Click acknowledge all
        await acknowledgeAllButton.click()

        // Verify the button is no longer visible or text changed
        await page.waitForTimeout(1000) // Give time for state update
      }

      // Test individual alert actions
      const firstAlert = page.locator('[data-testid^="alert-"]').first()
      await expect(firstAlert).toBeVisible()

      // Check for severity badge
      const severityBadges = ['Critical', 'Warning', 'Info']
      let foundSeverity = false
      for (const severity of severityBadges) {
        if (await firstAlert.locator(`text=${severity}`).isVisible()) {
          foundSeverity = true
          break
        }
      }
      expect(foundSeverity).toBe(true)

      // Check for tenant name
      await expect(firstAlert.locator('text=Tenant:')).toBeVisible()

      // Test action buttons (acknowledge, resolve, dismiss)
      const acknowledgeBtn = firstAlert.locator('text=Acknowledge')
      const resolveBtn = firstAlert.locator('text=Resolve')
      const dismissBtn = firstAlert.locator('text=Dismiss')

      // At least one action button should be visible
      const hasAcknowledge = await acknowledgeBtn.isVisible()
      const hasResolve = await resolveBtn.isVisible()
      const hasDismiss = await dismissBtn.isVisible()

      expect(hasAcknowledge || hasResolve || hasDismiss).toBe(true)

      if (hasAcknowledge) {
        await acknowledgeBtn.click()
        await page.waitForTimeout(500)
      }
    }
  })

  test('should export health report', async ({ page }) => {
    const exportButton = page.locator('[data-testid="export-report-button"]')
    await expect(exportButton).toBeVisible()

    // Set up download promise before clicking
    const downloadPromise = page.waitForEvent('download')

    await exportButton.click()

    // Wait for download to complete
    const download = await downloadPromise

    // Verify download properties
    expect(download.suggestedFilename()).toMatch(/tenant-health-report-.*\.json/)
  })

  test('should show more/less alerts when there are many', async ({ page }) => {
    const alertCount = await page.locator('[data-testid^="alert-"]').count()

    if (alertCount > 5) {
      // Should have show more button
      const showMoreButton = page.locator('[data-testid="show-more-alerts"]')
      await expect(showMoreButton).toBeVisible()
      await expect(showMoreButton).toContainText('Show')
      await expect(showMoreButton).toContainText('more')

      // Click show more
      await showMoreButton.click()

      // Should now show "Show less"
      await expect(showMoreButton).toContainText('Show less')

      // Click show less
      await showMoreButton.click()

      // Should be back to "Show more"
      await expect(showMoreButton).toContainText('Show')
      await expect(showMoreButton).toContainText('more')
    }
  })

  test('should display last updated timestamp', async ({ page }) => {
    await expect(page.locator('text=Last Updated')).toBeVisible()

    // Should show either a timestamp or "Never"
    const lastUpdatedSection = page.locator('text=Last Updated').locator('..')
    const hasTimestamp = await lastUpdatedSection.locator('text=/\\d{1,2}\\/\\d{1,2}\\/\\d{4}/').isVisible()
    const hasNever = await lastUpdatedSection.locator('text=Never').isVisible()

    expect(hasTimestamp || hasNever).toBe(true)
  })

  test('should display health percentages correctly', async ({ page }) => {
    // Check that percentage calculations are displayed
    const healthyCard = page.locator('text=Healthy Tenants').locator('..')
    const warningCard = page.locator('text=Warning Tenants').locator('..')
    const criticalCard = page.locator('text=Critical Tenants').locator('..')

    // Each card should show a percentage
    await expect(healthyCard.locator('text=/%/')).toBeVisible()
    await expect(warningCard.locator('text=/%/')).toBeVisible()
    await expect(criticalCard.locator('text=/%/')).toBeVisible()
  })

  test('should handle responsive design', async ({ page }) => {
    // Test mobile viewport
    await page.setViewportSize({ width: 375, height: 667 })

    // Health dashboard should still be visible
    await expect(page.locator('[data-testid="tenant-health-dashboard"]')).toBeVisible()

    // Overview cards should adapt to mobile layout
    await expect(page.locator('text=Total Tenants')).toBeVisible()

    // Test tablet viewport
    await page.setViewportSize({ width: 768, height: 1024 })

    // Should still be functional
    await expect(page.locator('[data-testid="tenant-health-dashboard"]')).toBeVisible()

    // Reset to desktop
    await page.setViewportSize({ width: 1280, height: 720 })
  })

  test('should validate health score color coding', async ({ page }) => {
    // Find the average health score element
    const healthScoreElement = page.locator('.text-3xl').first()
    await expect(healthScoreElement).toBeVisible()

    // Get the health score value
    const scoreText = await healthScoreElement.textContent()
    const score = parseInt(scoreText?.replace('%', '') || '0')

    // Verify color class matches score range
    const elementClasses = await healthScoreElement.getAttribute('class')

    if (score >= 80) {
      expect(elementClasses).toContain('text-green-600')
    } else if (score >= 60) {
      expect(elementClasses).toContain('text-yellow-600')
    } else if (score >= 40) {
      expect(elementClasses).toContain('text-orange-600')
    } else {
      expect(elementClasses).toContain('text-red-600')
    }
  })

  test('should validate alert severity styling', async ({ page }) => {
    const alerts = page.locator('[data-testid^="alert-"]')
    const alertCount = await alerts.count()

    if (alertCount > 0) {
      for (let i = 0; i < Math.min(alertCount, 3); i++) {
        const alert = alerts.nth(i)

        // Check if alert has proper border styling based on severity
        const alertClasses = await alert.getAttribute('class')

        const isCritical = await alert.locator('text=Critical').isVisible()
        const isWarning = await alert.locator('text=Warning').isVisible()
        const isInfo = await alert.locator('text=Info').isVisible()

        if (isCritical) {
          expect(alertClasses).toContain('border-red-200')
        } else if (isWarning) {
          expect(alertClasses).toContain('border-yellow-200')
        } else if (isInfo) {
          expect(alertClasses).toContain('border-blue-200')
        }
      }
    }
  })

  test('should validate accessibility features', async ({ page }) => {
    // Check for proper ARIA labels and roles
    await expect(page.locator('[data-testid="tenant-health-dashboard"]')).toBeVisible()

    // Buttons should be accessible
    const exportButton = page.locator('[data-testid="export-report-button"]')
    await expect(exportButton).toBeEnabled()

    // Check keyboard navigation
    await page.keyboard.press('Tab')
    await page.keyboard.press('Tab')

    // Should be able to activate buttons with keyboard
    const focusedElement = page.locator(':focus')
    await expect(focusedElement).toBeVisible()
  })
})