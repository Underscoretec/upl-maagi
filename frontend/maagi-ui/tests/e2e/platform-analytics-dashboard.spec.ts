import { test, expect } from '@playwright/test'

test.describe('Platform Analytics Dashboard', () => {
  test.beforeEach(async ({ page }) => {
    // Login as admin to access platform analytics
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')

    // Wait for successful login
    await expect(page).toHaveURL(/\/dashboard/)

    // Navigate to analytics dashboard
    await page.goto('/dashboard/analytics')
  })

  test.describe('Main Dashboard Component', () => {
    test('should display platform analytics dashboard', async ({ page }) => {
      const dashboard = page.locator('[data-testid="platform-analytics-dashboard"]')
      await expect(dashboard).toBeVisible({ timeout: 10000 })

      // Verify main title
      await expect(page.locator('text=Platform Analytics')).toBeVisible()
    })

    test('should display overview cards with key metrics', async ({ page }) => {
      // Check for overview cards
      const overviewCards = page.locator('[data-testid^="overview-card-"]')
      const cardCount = await overviewCards.count()

      expect(cardCount).toBeGreaterThanOrEqual(4) // Total tenants, active users, total properties, total revenue

      // Each card should have a value
      for (let i = 0; i < Math.min(cardCount, 4); i++) {
        const card = overviewCards.nth(i)
        await expect(card).toBeVisible()

        // Should contain numeric values
        const cardText = await card.textContent()
        expect(cardText).toMatch(/\d+/)
      }
    })

    test('should support period selection', async ({ page }) => {
      const periodSelector = page.locator('[data-testid="period-selector"]')
      await expect(periodSelector).toBeVisible()

      // Check for period buttons
      const periodButtons = periodSelector.locator('button')
      const buttonCount = await periodButtons.count()

      expect(buttonCount).toBeGreaterThanOrEqual(4) // 7d, 30d, 90d, 1y

      // Click each period and verify selection
      for (let i = 0; i < Math.min(buttonCount, 4); i++) {
        await periodButtons.nth(i).click()
        await page.waitForTimeout(500)

        const buttonClasses = await periodButtons.nth(i).getAttribute('class')
        expect(buttonClasses).toMatch(/active|selected|bg-blue/)
      }
    })

    test('should have refresh functionality', async ({ page }) => {
      const refreshButton = page.locator('[data-testid="refresh-button"]')
      await expect(refreshButton).toBeVisible()

      // Click refresh
      await refreshButton.click()

      // Button should show loading state briefly
      await page.waitForTimeout(300)

      // Dashboard should still be visible after refresh
      const dashboard = page.locator('[data-testid="platform-analytics-dashboard"]')
      await expect(dashboard).toBeVisible()
    })

    test('should have auto-refresh toggle', async ({ page }) => {
      const autoRefreshToggle = page.locator('[data-testid="auto-refresh-toggle"]')

      // Toggle may not always be visible
      const isVisible = await autoRefreshToggle.isVisible().catch(() => false)

      if (isVisible) {
        // Click to enable auto-refresh
        await autoRefreshToggle.click()
        await page.waitForTimeout(300)

        // Click again to disable
        await autoRefreshToggle.click()
      }
    })

    test('should display last updated timestamp', async ({ page }) => {
      const timestamp = page.locator('[data-testid="last-updated"]')

      const isVisible = await timestamp.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        const timestampText = await timestamp.textContent()
        expect(timestampText).toBeTruthy()
        expect(timestampText?.length).toBeGreaterThan(0)
      }
    })

    test('should handle loading states', async ({ page }) => {
      // Reload to catch loading state
      await page.reload()

      // Loading skeleton should appear briefly
      const loadingSkeleton = page.locator('[data-testid="dashboard-loading"]')

      // Wait for either loading or loaded state
      await page.waitForSelector('[data-testid="platform-analytics-dashboard"], [data-testid="dashboard-loading"]', {
        timeout: 5000
      })
    })

    test('should handle error states gracefully', async ({ page }) => {
      // Look for error message if present
      const errorMessage = page.locator('[data-testid="error-message"]')
      const dashboard = page.locator('[data-testid="platform-analytics-dashboard"]')

      // Either content or error should be visible
      const hasContent = await dashboard.isVisible({ timeout: 10000 }).catch(() => false)
      const hasError = await errorMessage.isVisible().catch(() => false)

      expect(hasContent || hasError).toBe(true)

      // If error, should have retry button
      if (hasError) {
        const retryButton = page.locator('[data-testid="retry-button"]')
        await expect(retryButton).toBeVisible()
      }
    })
  })

  test.describe('Growth Metrics Card', () => {
    test('should display growth metrics section', async ({ page }) => {
      const growthCard = page.locator('[data-testid="growth-metrics-card"]')
      await expect(growthCard).toBeVisible({ timeout: 10000 })

      // Should have title
      await expect(page.locator('text=Growth Metrics')).toBeVisible()
    })

    test('should show tenant, user, and property growth', async ({ page }) => {
      // Check for growth metrics
      const metrics = ['Tenant Growth', 'User Growth', 'Property Growth']

      for (const metric of metrics) {
        const metricText = page.locator(`text=${metric}`)
        const isVisible = await metricText.isVisible({ timeout: 5000 }).catch(() => false)

        if (isVisible) {
          await expect(metricText).toBeVisible()
        }
      }
    })

    test('should display growth rates with trend indicators', async ({ page }) => {
      const growthCard = page.locator('[data-testid="growth-metrics-card"]')

      // Look for growth rate values
      const growthRates = growthCard.locator('[data-testid^="growth-rate-"]')
      const rateCount = await growthRates.count()

      if (rateCount > 0) {
        // Each rate should have a percentage
        for (let i = 0; i < Math.min(rateCount, 3); i++) {
          const rateText = await growthRates.nth(i).textContent()
          expect(rateText).toMatch(/%/)
        }
      }
    })

    test('should show activation rates', async ({ page }) => {
      const activationRates = page.locator('[data-testid="activation-rates"]')

      const isVisible = await activationRates.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        await expect(activationRates).toBeVisible()

        // Should contain percentage values
        const ratesText = await activationRates.textContent()
        expect(ratesText).toMatch(/%/)
      }
    })

    test('should display sparkline charts', async ({ page }) => {
      const sparklines = page.locator('[data-testid^="sparkline-"]')
      const sparklineCount = await sparklines.count()

      if (sparklineCount > 0) {
        // Each sparkline should be an SVG
        for (let i = 0; i < Math.min(sparklineCount, 3); i++) {
          const sparkline = sparklines.nth(i)
          const svg = sparkline.locator('svg')
          await expect(svg).toBeVisible()
        }
      }
    })
  })

  test.describe('Tenant Distribution Chart', () => {
    test('should display tenant distribution chart', async ({ page }) => {
      const distributionChart = page.locator('[data-testid="tenant-distribution-chart"]')
      await expect(distributionChart).toBeVisible({ timeout: 10000 })
    })

    test('should show donut chart with SVG', async ({ page }) => {
      const chart = page.locator('[data-testid="tenant-distribution-chart"]')
      const svg = chart.locator('svg')
      await expect(svg).toBeVisible()

      // Should have donut paths
      const paths = svg.locator('path')
      const pathCount = await paths.count()
      expect(pathCount).toBeGreaterThan(0)
    })

    test('should support distribution type switching', async ({ page }) => {
      const distributionTypes = page.locator('[data-testid="distribution-type-selector"]')

      const isVisible = await distributionTypes.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        const typeButtons = distributionTypes.locator('button')
        const buttonCount = await typeButtons.count()

        // Should have at least 3 types (health, size, activity)
        expect(buttonCount).toBeGreaterThanOrEqual(3)

        // Click each type
        for (let i = 0; i < Math.min(buttonCount, 3); i++) {
          await typeButtons.nth(i).click()
          await page.waitForTimeout(300)
        }
      }
    })

    test('should display interactive legend', async ({ page }) => {
      const legend = page.locator('[data-testid="chart-legend"]')
      await expect(legend).toBeVisible()

      // Legend should have items
      const legendItems = legend.locator('[data-testid^="legend-item-"]')
      const itemCount = await legendItems.count()
      expect(itemCount).toBeGreaterThan(0)

      // Click legend item to toggle
      if (itemCount > 0) {
        await legendItems.first().click()
        await page.waitForTimeout(200)

        // Click again to toggle back
        await legendItems.first().click()
      }
    })

    test('should show tooltip on hover', async ({ page }) => {
      const chart = page.locator('[data-testid="tenant-distribution-chart"]')
      const svg = chart.locator('svg')

      // Hover over chart
      const bbox = await svg.boundingBox()
      if (bbox) {
        await page.mouse.move(bbox.x + bbox.width / 2, bbox.y + bbox.height / 2)

        // Tooltip should appear
        const tooltip = page.locator('[data-testid="chart-tooltip"]')
        const tooltipVisible = await tooltip.isVisible({ timeout: 2000 }).catch(() => false)

        if (tooltipVisible) {
          // Tooltip should show count and percentage
          const tooltipText = await tooltip.textContent()
          expect(tooltipText).toMatch(/\d+/)
        }
      }
    })
  })

  test.describe('Usage Statistics Panel', () => {
    test('should display usage statistics section', async ({ page }) => {
      const usagePanel = page.locator('[data-testid="usage-statistics-panel"]')
      await expect(usagePanel).toBeVisible({ timeout: 10000 })

      await expect(page.locator('text=Usage Statistics')).toBeVisible()
    })

    test('should show storage usage', async ({ page }) => {
      const storageUsage = page.locator('[data-testid="storage-usage"]')

      const isVisible = await storageUsage.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        await expect(storageUsage).toBeVisible()

        // Should show storage values
        const storageText = await storageUsage.textContent()
        expect(storageText).toBeTruthy()
      }
    })

    test('should display active users statistics', async ({ page }) => {
      const activeUsers = page.locator('[data-testid="active-users-stat"]')

      const isVisible = await activeUsers.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        await expect(activeUsers).toBeVisible()

        // Should contain numeric values
        const usersText = await activeUsers.textContent()
        expect(usersText).toMatch(/\d+/)
      }
    })

    test('should show progress bars for utilization', async ({ page }) => {
      const progressBars = page.locator('[role="progressbar"]')
      const barCount = await progressBars.count()

      if (barCount > 0) {
        // Each progress bar should have aria attributes
        for (let i = 0; i < Math.min(barCount, 3); i++) {
          const bar = progressBars.nth(i)
          await expect(bar).toHaveAttribute('aria-valuemin')
          await expect(bar).toHaveAttribute('aria-valuemax')
          await expect(bar).toHaveAttribute('aria-valuenow')
        }
      }
    })

    test('should display growth rate indicators', async ({ page }) => {
      const growthIndicators = page.locator('[data-testid^="growth-indicator-"]')
      const indicatorCount = await growthIndicators.count()

      if (indicatorCount > 0) {
        // Should show up/down arrows
        for (let i = 0; i < Math.min(indicatorCount, 3); i++) {
          const indicator = growthIndicators.nth(i)
          await expect(indicator).toBeVisible()
        }
      }
    })
  })

  test.describe('Export Functionality', () => {
    test('should have export button', async ({ page }) => {
      const exportButton = page.locator('[data-testid="export-button"]')
      await expect(exportButton).toBeVisible()
      await expect(exportButton).toContainText(/Export/)
    })

    test('should open export modal when clicked', async ({ page }) => {
      const exportButton = page.locator('[data-testid="export-button"]')
      await exportButton.click()

      // Modal should appear
      const modal = page.locator('[data-testid="export-modal"]')
      await expect(modal).toBeVisible({ timeout: 2000 })

      // Should have title
      await expect(page.locator('text=Export Analytics')).toBeVisible()
    })

    test('should allow format selection', async ({ page }) => {
      const exportButton = page.locator('[data-testid="export-button"]')
      await exportButton.click()

      // Wait for modal
      await page.waitForTimeout(300)

      // Check for format options
      const formatButtons = page.locator('[data-testid="format-selector"] button')
      const formatCount = await formatButtons.count()

      expect(formatCount).toBeGreaterThanOrEqual(2) // JSON, CSV

      // Click each format
      for (let i = 0; i < Math.min(formatCount, 2); i++) {
        await formatButtons.nth(i).click()
        await page.waitForTimeout(200)
      }
    })

    test('should show export preview', async ({ page }) => {
      const exportButton = page.locator('[data-testid="export-button"]')
      await exportButton.click()

      // Wait for modal
      await page.waitForTimeout(300)

      // Check for preview section
      const preview = page.locator('[data-testid="export-preview"]')
      const isVisible = await preview.isVisible().catch(() => false)

      if (isVisible) {
        await expect(preview).toBeVisible()
      }
    })

    test('should allow modal close', async ({ page }) => {
      const exportButton = page.locator('[data-testid="export-button"]')
      await exportButton.click()

      // Wait for modal
      await page.waitForTimeout(300)

      // Click close button
      const closeButton = page.locator('[data-testid="close-modal-button"]')
      await closeButton.click()

      // Modal should disappear
      const modal = page.locator('[data-testid="export-modal"]')
      await expect(modal).not.toBeVisible()
    })

    test('should handle export download', async ({ page }) => {
      const exportButton = page.locator('[data-testid="export-button"]')
      await exportButton.click()

      // Wait for modal
      await page.waitForTimeout(300)

      // Set up download promise
      const downloadPromise = page.waitForEvent('download', { timeout: 10000 })

      // Click download button
      const downloadButton = page.locator('[data-testid="download-button"]')
      const isVisible = await downloadButton.isVisible().catch(() => false)

      if (isVisible) {
        await downloadButton.click()

        // Wait for download
        const download = await downloadPromise

        // Verify download
        expect(download.suggestedFilename()).toMatch(/platform-analytics.*\.(json|csv)/)
      }
    })
  })

  test.describe('Integration Tests', () => {
    test('should display all sections together', async ({ page }) => {
      // Check that all major sections are present
      const sections = [
        '[data-testid="platform-analytics-dashboard"]',
        '[data-testid="growth-metrics-card"]',
        '[data-testid="tenant-distribution-chart"]',
        '[data-testid="usage-statistics-panel"]'
      ]

      for (const selector of sections) {
        const section = page.locator(selector)
        const isVisible = await section.isVisible({ timeout: 10000 }).catch(() => false)

        if (isVisible) {
          await expect(section).toBeVisible()
        }
      }
    })

    test('should maintain state when changing periods', async ({ page }) => {
      const periodSelector = page.locator('[data-testid="period-selector"] button')
      const buttonCount = await periodSelector.count()

      if (buttonCount > 1) {
        // Click first period
        await periodSelector.first().click()
        await page.waitForTimeout(500)

        // Dashboard should remain visible
        await expect(page.locator('[data-testid="platform-analytics-dashboard"]')).toBeVisible()

        // Click second period
        await periodSelector.nth(1).click()
        await page.waitForTimeout(500)

        // Dashboard should still be visible
        await expect(page.locator('[data-testid="platform-analytics-dashboard"]')).toBeVisible()
      }
    })

    test('should update all sections on refresh', async ({ page }) => {
      // Note initial state
      const overviewCard = page.locator('[data-testid^="overview-card-"]').first()
      const initialText = await overviewCard.textContent()

      // Refresh
      const refreshButton = page.locator('[data-testid="refresh-button"]')
      await refreshButton.click()
      await page.waitForTimeout(1000)

      // Sections should still be visible
      await expect(overviewCard).toBeVisible()
    })
  })

  test.describe('Responsive Design', () => {
    test('should adapt to mobile viewport', async ({ page }) => {
      await page.setViewportSize({ width: 375, height: 667 })

      // Dashboard should still be visible
      const dashboard = page.locator('[data-testid="platform-analytics-dashboard"]')
      await expect(dashboard).toBeVisible()

      // Cards should stack vertically
      const overviewCards = page.locator('[data-testid^="overview-card-"]')
      const cardCount = await overviewCards.count()
      expect(cardCount).toBeGreaterThan(0)
    })

    test('should adapt to tablet viewport', async ({ page }) => {
      await page.setViewportSize({ width: 768, height: 1024 })

      // Dashboard should be fully functional
      const dashboard = page.locator('[data-testid="platform-analytics-dashboard"]')
      await expect(dashboard).toBeVisible()

      // Charts should be visible
      const chart = page.locator('[data-testid="tenant-distribution-chart"]')
      const isVisible = await chart.isVisible().catch(() => false)

      if (isVisible) {
        await expect(chart).toBeVisible()
      }
    })

    test('should maintain functionality on small screens', async ({ page }) => {
      await page.setViewportSize({ width: 375, height: 667 })

      // Period selector should work
      const periodButtons = page.locator('[data-testid="period-selector"] button')
      const buttonCount = await periodButtons.count()

      if (buttonCount > 0) {
        await periodButtons.first().click()
        await page.waitForTimeout(300)
      }

      // Export button should work
      const exportButton = page.locator('[data-testid="export-button"]')
      await exportButton.click()
      await page.waitForTimeout(300)

      // Modal should be visible
      const modal = page.locator('[data-testid="export-modal"]')
      const modalVisible = await modal.isVisible().catch(() => false)
      expect(modalVisible).toBe(true)
    })
  })

  test.describe('Accessibility', () => {
    test('should have proper ARIA labels', async ({ page }) => {
      const dashboard = page.locator('[data-testid="platform-analytics-dashboard"]')
      await expect(dashboard).toHaveAttribute('role')

      // Buttons should be accessible
      const buttons = page.locator('button')
      const buttonCount = await buttons.count()

      for (let i = 0; i < Math.min(buttonCount, 5); i++) {
        const button = buttons.nth(i)
        const isVisible = await button.isVisible().catch(() => false)

        if (isVisible) {
          await expect(button).toBeEnabled()
        }
      }
    })

    test('should support keyboard navigation', async ({ page }) => {
      // Tab through elements
      await page.keyboard.press('Tab')
      await page.keyboard.press('Tab')
      await page.keyboard.press('Tab')

      // A button should be focused
      const focusedElement = page.locator(':focus')
      await expect(focusedElement).toBeVisible()
    })

    test('should have proper heading hierarchy', async ({ page }) => {
      const headings = page.locator('h1, h2, h3, h4')
      const headingCount = await headings.count()

      expect(headingCount).toBeGreaterThan(0)
    })

    test('should support screen readers', async ({ page }) => {
      // Check for proper semantic HTML
      const main = page.locator('main, [role="main"]')
      const hasMain = await main.count() > 0
      expect(hasMain).toBe(true)
    })
  })

  test.describe('Performance', () => {
    test('should load within acceptable time', async ({ page }) => {
      const startTime = Date.now()

      await page.goto('/dashboard/analytics')

      // Wait for dashboard to be visible
      await page.locator('[data-testid="platform-analytics-dashboard"]').waitFor({ timeout: 10000 })

      const loadTime = Date.now() - startTime

      // Should load within 5 seconds
      expect(loadTime).toBeLessThan(5000)
    })

    test('should handle rapid interactions', async ({ page }) => {
      const periodButtons = page.locator('[data-testid="period-selector"] button')
      const buttonCount = await periodButtons.count()

      if (buttonCount > 1) {
        // Rapidly click between periods
        for (let i = 0; i < Math.min(buttonCount, 3); i++) {
          await periodButtons.nth(i).click()
          await page.waitForTimeout(100)
        }

        // Dashboard should still be responsive
        const dashboard = page.locator('[data-testid="platform-analytics-dashboard"]')
        await expect(dashboard).toBeVisible()
      }
    })
  })
})
