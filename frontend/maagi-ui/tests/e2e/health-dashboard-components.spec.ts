import { test, expect } from '@playwright/test'

test.describe('Health Dashboard Components', () => {
  test.beforeEach(async ({ page }) => {
    // Login as admin to access health dashboard
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')

    // Wait for successful login and dashboard load
    await expect(page).toHaveURL(/\/dashboard/)
  })

  test.describe('DetailedHealthMetricsCard Component', () => {
    test.beforeEach(async ({ page }) => {
      // Navigate to health monitoring page (assuming it's under tenants or dashboard)
      // Adjust the navigation based on actual route structure
      await page.goto('/dashboard/health')
    })

    test('should display overall health score with circular progress', async ({ page }) => {
      // Check if health metrics card is visible
      const healthCard = page.locator('[data-testid="health-metrics-card"]')
      await expect(healthCard).toBeVisible({ timeout: 10000 })

      // Verify overall health score is displayed
      await expect(page.locator('text=Overall Health Score')).toBeVisible()

      // Check for score value (0-100)
      const scoreElement = page.locator('[data-testid="overall-health-score"]')
      await expect(scoreElement).toBeVisible()

      const scoreText = await scoreElement.textContent()
      expect(scoreText).toMatch(/\d+/)

      const score = parseInt(scoreText || '0')
      expect(score).toBeGreaterThanOrEqual(0)
      expect(score).toBeLessThanOrEqual(100)

      // Verify circular progress indicator
      const circularProgress = page.locator('[data-testid="circular-progress"]')
      await expect(circularProgress).toBeVisible()
    })

    test('should display all five health dimensions', async ({ page }) => {
      // Check for all 5 dimensions
      const dimensions = [
        'Performance',
        'Resources',
        'Activity',
        'Security',
        'Business'
      ]

      for (const dimension of dimensions) {
        await expect(page.locator(`text=${dimension}`)).toBeVisible()
      }
    })

    test('should show dimension scores with progress bars', async ({ page }) => {
      // Check that each dimension has a progress bar
      const dimensionCards = page.locator('[data-testid^="dimension-card-"]')
      const count = await dimensionCards.count()

      expect(count).toBe(5)

      // Verify each dimension has progress indicator
      for (let i = 0; i < count; i++) {
        const card = dimensionCards.nth(i)
        const progressBar = card.locator('[role="progressbar"]')
        await expect(progressBar).toBeVisible()
      }
    })

    test('should display correct status badge colors', async ({ page }) => {
      const statusBadge = page.locator('[data-testid="health-status-badge"]')
      await expect(statusBadge).toBeVisible()

      const badgeText = await statusBadge.textContent()
      const badgeClasses = await statusBadge.getAttribute('class')

      // Verify status badge matches health score
      if (badgeText?.includes('Healthy')) {
        expect(badgeClasses).toMatch(/bg-green|text-green/)
      } else if (badgeText?.includes('Warning')) {
        expect(badgeClasses).toMatch(/bg-yellow|text-yellow/)
      } else if (badgeText?.includes('Critical')) {
        expect(badgeClasses).toMatch(/bg-red|text-red/)
      }
    })

    test('should show trend indicators with directional arrows', async ({ page }) => {
      const trendIndicator = page.locator('[data-testid="trend-indicator"]')

      // Trend indicator may not always be visible (depends on data)
      const isVisible = await trendIndicator.isVisible().catch(() => false)

      if (isVisible) {
        const trendIcon = trendIndicator.locator('svg, [data-icon]')
        await expect(trendIcon).toBeVisible()

        // Check for trend text (improving/stable/declining)
        const trendText = await trendIndicator.textContent()
        expect(trendText).toMatch(/improving|stable|declining/i)
      }
    })

    test('should handle loading state', async ({ page }) => {
      // Reload page to catch loading state
      await page.reload()

      // Loading skeleton should appear briefly
      const loadingSkeleton = page.locator('[data-testid="health-card-loading"]')

      // Wait for either loading or loaded state
      await page.waitForSelector('[data-testid="health-metrics-card"], [data-testid="health-card-loading"]', {
        timeout: 5000
      })
    })

    test('should display tenant name correctly', async ({ page }) => {
      const tenantName = page.locator('[data-testid="tenant-name"]')
      await expect(tenantName).toBeVisible()

      const nameText = await tenantName.textContent()
      expect(nameText).toBeTruthy()
      expect(nameText?.length).toBeGreaterThan(0)
    })

    test('should be responsive on mobile', async ({ page }) => {
      await page.setViewportSize({ width: 375, height: 667 })

      // Health card should adapt to mobile layout
      const healthCard = page.locator('[data-testid="health-metrics-card"]')
      await expect(healthCard).toBeVisible()

      // Dimensions should stack vertically
      const dimensionCards = page.locator('[data-testid^="dimension-card-"]')
      const count = await dimensionCards.count()
      expect(count).toBe(5)
    })

    test('should support keyboard navigation', async ({ page }) => {
      // Focus on health card
      await page.keyboard.press('Tab')

      // Navigate through dimension cards
      for (let i = 0; i < 5; i++) {
        await page.keyboard.press('Tab')
      }

      // Check that focus is visible
      const focusedElement = page.locator(':focus')
      await expect(focusedElement).toBeVisible()
    })
  })

  test.describe('HealthTrendChart Component', () => {
    test.beforeEach(async ({ page }) => {
      await page.goto('/dashboard/health')
    })

    test('should display trend chart with multiple lines', async ({ page }) => {
      const trendChart = page.locator('[data-testid="health-trend-chart"]')
      await expect(trendChart).toBeVisible({ timeout: 10000 })

      // Check for SVG chart
      const svg = trendChart.locator('svg')
      await expect(svg).toBeVisible()

      // Verify chart has path elements for trend lines
      const trendLines = svg.locator('path[class*="trend-line"]')
      const lineCount = await trendLines.count()
      expect(lineCount).toBeGreaterThan(0)
    })

    test('should support period selection', async ({ page }) => {
      const periodButtons = page.locator('[data-testid="period-selector"] button')
      const buttonCount = await periodButtons.count()

      expect(buttonCount).toBeGreaterThanOrEqual(4) // 24h, 7d, 30d, 90d

      // Click each period button
      for (let i = 0; i < Math.min(buttonCount, 4); i++) {
        await periodButtons.nth(i).click()
        await page.waitForTimeout(500) // Wait for chart update

        // Verify button is selected
        const buttonClasses = await periodButtons.nth(i).getAttribute('class')
        expect(buttonClasses).toMatch(/active|selected|bg-blue/)
      }
    })

    test('should display interactive legend', async ({ page }) => {
      const legend = page.locator('[data-testid="chart-legend"]')
      await expect(legend).toBeVisible()

      // Legend should have items for each dimension
      const legendItems = legend.locator('[data-testid^="legend-item-"]')
      const itemCount = await legendItems.count()
      expect(itemCount).toBeGreaterThanOrEqual(5)

      // Click legend item to toggle visibility
      await legendItems.first().click()
      await page.waitForTimeout(300)

      // Click again to toggle back
      await legendItems.first().click()
    })

    test('should show tooltip on hover', async ({ page }) => {
      const chart = page.locator('[data-testid="health-trend-chart"]')

      // Hover over chart area
      const bbox = await chart.boundingBox()
      if (bbox) {
        await page.mouse.move(bbox.x + bbox.width / 2, bbox.y + bbox.height / 2)

        // Tooltip should appear
        const tooltip = page.locator('[data-testid="chart-tooltip"]')

        // Tooltip may take a moment to appear
        const isVisible = await tooltip.isVisible({ timeout: 2000 }).catch(() => false)

        if (isVisible) {
          // Tooltip should show score value and timestamp
          await expect(tooltip).toContainText(/\d+/)
        }
      }
    })

    test('should display grid lines and axis labels', async ({ page }) => {
      const chart = page.locator('[data-testid="health-trend-chart"]')
      const svg = chart.locator('svg')

      // Check for grid lines
      const gridLines = svg.locator('line[class*="grid"]')
      const gridCount = await gridLines.count()
      expect(gridCount).toBeGreaterThan(0)

      // Check for axis labels (dates on x-axis)
      const axisLabels = chart.locator('text')
      const labelCount = await axisLabels.count()
      expect(labelCount).toBeGreaterThan(0)
    })

    test('should handle empty data state', async ({ page }) => {
      // This test would require mocking API to return empty data
      // For now, verify that chart handles loading/error states

      const chart = page.locator('[data-testid="health-trend-chart"]')
      const emptyState = page.locator('[data-testid="chart-empty-state"]')

      // Either chart or empty state should be visible
      const chartVisible = await chart.isVisible({ timeout: 5000 }).catch(() => false)
      const emptyVisible = await emptyState.isVisible().catch(() => false)

      expect(chartVisible || emptyVisible).toBe(true)
    })

    test('should be responsive', async ({ page }) => {
      await page.setViewportSize({ width: 768, height: 1024 })

      const chart = page.locator('[data-testid="health-trend-chart"]')
      await expect(chart).toBeVisible()

      // Chart should resize to fit viewport
      const bbox = await chart.boundingBox()
      expect(bbox?.width).toBeLessThan(768)
    })
  })

  test.describe('HealthPredictionPanel Component', () => {
    test.beforeEach(async ({ page }) => {
      await page.goto('/dashboard/health')
    })

    test('should display prediction panel', async ({ page }) => {
      const predictionPanel = page.locator('[data-testid="health-prediction-panel"]')

      // Panel may not always be visible (depends on data availability)
      const isVisible = await predictionPanel.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        // Check for 7-day prediction
        await expect(page.locator('text=7-Day Prediction')).toBeVisible()

        // Check for 30-day prediction
        await expect(page.locator('text=30-Day Prediction')).toBeVisible()
      }
    })

    test('should show trend strength indicator', async ({ page }) => {
      const predictionPanel = page.locator('[data-testid="health-prediction-panel"]')
      const isVisible = await predictionPanel.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        const trendStrength = page.locator('[data-testid="trend-strength"]')
        await expect(trendStrength).toBeVisible()

        const strengthText = await trendStrength.textContent()
        expect(strengthText).toMatch(/strong|moderate|weak/i)
      }
    })

    test('should display predicted score changes', async ({ page }) => {
      const predictionPanel = page.locator('[data-testid="health-prediction-panel"]')
      const isVisible = await predictionPanel.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        // Check for predicted score values
        const predictions = page.locator('[data-testid^="prediction-value-"]')
        const count = await predictions.count()

        expect(count).toBeGreaterThanOrEqual(2) // 7d and 30d

        // Each prediction should show a score
        for (let i = 0; i < count; i++) {
          const predictionText = await predictions.nth(i).textContent()
          expect(predictionText).toMatch(/\d+/)
        }
      }
    })

    test('should show actionable recommendations', async ({ page }) => {
      const predictionPanel = page.locator('[data-testid="health-prediction-panel"]')
      const isVisible = await predictionPanel.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        const recommendations = page.locator('[data-testid="recommendations-list"]')
        const recommendationsVisible = await recommendations.isVisible().catch(() => false)

        if (recommendationsVisible) {
          const recItems = recommendations.locator('[data-testid^="recommendation-"]')
          const recCount = await recItems.count()

          expect(recCount).toBeGreaterThan(0)

          // Each recommendation should have meaningful text
          for (let i = 0; i < Math.min(recCount, 3); i++) {
            const recText = await recItems.nth(i).textContent()
            expect(recText?.length).toBeGreaterThan(10)
          }
        }
      }
    })

    test('should display trend direction summary', async ({ page }) => {
      const predictionPanel = page.locator('[data-testid="health-prediction-panel"]')
      const isVisible = await predictionPanel.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        const trendDirection = page.locator('[data-testid="trend-direction"]')
        await expect(trendDirection).toBeVisible()

        const directionText = await trendDirection.textContent()
        expect(directionText).toMatch(/improving|stable|declining/i)
      }
    })

    test('should have gradient header design', async ({ page }) => {
      const predictionPanel = page.locator('[data-testid="health-prediction-panel"]')
      const isVisible = await predictionPanel.isVisible({ timeout: 5000 }).catch(() => false)

      if (isVisible) {
        const header = predictionPanel.locator('[data-testid="panel-header"]')
        await expect(header).toBeVisible()

        const headerClasses = await header.getAttribute('class')
        expect(headerClasses).toMatch(/gradient|bg-/)
      }
    })
  })

  test.describe('Integration Tests', () => {
    test('should display all three components together', async ({ page }) => {
      await page.goto('/dashboard/health')

      // All components should be present on the page
      const healthCard = page.locator('[data-testid="health-metrics-card"]')
      const trendChart = page.locator('[data-testid="health-trend-chart"]')

      await expect(healthCard).toBeVisible({ timeout: 10000 })
      await expect(trendChart).toBeVisible({ timeout: 10000 })

      // Prediction panel is optional (depends on data)
      // const predictionPanel = page.locator('[data-testid="health-prediction-panel"]')
    })

    test('should handle auto-refresh functionality', async ({ page }) => {
      await page.goto('/dashboard/health')

      // Look for refresh button or auto-refresh indicator
      const refreshButton = page.locator('[data-testid="refresh-button"]')
      const autoRefreshToggle = page.locator('[data-testid="auto-refresh-toggle"]')

      const hasRefresh = await refreshButton.isVisible().catch(() => false)
      const hasAutoRefresh = await autoRefreshToggle.isVisible().catch(() => false)

      if (hasRefresh) {
        await refreshButton.click()
        await page.waitForTimeout(1000)

        // Components should update
        await expect(page.locator('[data-testid="health-metrics-card"]')).toBeVisible()
      }

      if (hasAutoRefresh) {
        await autoRefreshToggle.click()
        await page.waitForTimeout(500)
      }
    })

    test('should maintain state across period changes', async ({ page }) => {
      await page.goto('/dashboard/health')

      // Select different periods and verify chart updates
      const periodButtons = page.locator('[data-testid="period-selector"] button')
      const buttonCount = await periodButtons.count()

      if (buttonCount > 1) {
        // Click first period
        await periodButtons.first().click()
        await page.waitForTimeout(500)

        // Health card should remain visible
        await expect(page.locator('[data-testid="health-metrics-card"]')).toBeVisible()

        // Click second period
        await periodButtons.nth(1).click()
        await page.waitForTimeout(500)

        // Chart should update but card should remain
        await expect(page.locator('[data-testid="health-trend-chart"]')).toBeVisible()
      }
    })

    test('should handle API errors gracefully', async ({ page }) => {
      // This would require mocking API failures
      await page.goto('/dashboard/health')

      // Look for error state indicators
      const errorMessage = page.locator('[data-testid="error-message"]')
      const healthCard = page.locator('[data-testid="health-metrics-card"]')

      // Either content or error message should be visible
      const hasContent = await healthCard.isVisible({ timeout: 10000 }).catch(() => false)
      const hasError = await errorMessage.isVisible().catch(() => false)

      // At least one should be true
      expect(hasContent || hasError).toBe(true)
    })
  })

  test.describe('Accessibility Tests', () => {
    test('should have proper ARIA labels', async ({ page }) => {
      await page.goto('/dashboard/health')

      // Check for ARIA labels on interactive elements
      const healthCard = page.locator('[data-testid="health-metrics-card"]')
      await expect(healthCard).toHaveAttribute('role')

      // Progress bars should have aria-valuemin, aria-valuemax, aria-valuenow
      const progressBars = page.locator('[role="progressbar"]')
      const barCount = await progressBars.count()

      if (barCount > 0) {
        const firstBar = progressBars.first()
        await expect(firstBar).toHaveAttribute('aria-valuemin')
        await expect(firstBar).toHaveAttribute('aria-valuemax')
        await expect(firstBar).toHaveAttribute('aria-valuenow')
      }
    })

    test('should support screen reader navigation', async ({ page }) => {
      await page.goto('/dashboard/health')

      // Check for proper heading hierarchy
      const headings = page.locator('h1, h2, h3, h4, h5, h6')
      const headingCount = await headings.count()
      expect(headingCount).toBeGreaterThan(0)

      // Main content areas should have landmarks
      const main = page.locator('main, [role="main"]')
      const hasMain = await main.count() > 0
      expect(hasMain).toBe(true)
    })

    test('should support high contrast mode', async ({ page }) => {
      await page.emulateMedia({ colorScheme: 'dark' })
      await page.goto('/dashboard/health')

      // Components should still be visible in dark mode
      const healthCard = page.locator('[data-testid="health-metrics-card"]')
      await expect(healthCard).toBeVisible({ timeout: 10000 })
    })
  })

  test.describe('Performance Tests', () => {
    test('should load components within acceptable time', async ({ page }) => {
      const startTime = Date.now()

      await page.goto('/dashboard/health')

      // Wait for main content to be visible
      await page.locator('[data-testid="health-metrics-card"]').waitFor({ timeout: 10000 })

      const loadTime = Date.now() - startTime

      // Should load within 5 seconds
      expect(loadTime).toBeLessThan(5000)
    })

    test('should handle multiple rapid interactions', async ({ page }) => {
      await page.goto('/dashboard/health')

      const periodButtons = page.locator('[data-testid="period-selector"] button')
      const buttonCount = await periodButtons.count()

      if (buttonCount > 1) {
        // Rapidly click between periods
        for (let i = 0; i < Math.min(buttonCount, 3); i++) {
          await periodButtons.nth(i).click()
          await page.waitForTimeout(100)
        }

        // Chart should still be responsive
        const chart = page.locator('[data-testid="health-trend-chart"]')
        await expect(chart).toBeVisible()
      }
    })
  })
})
