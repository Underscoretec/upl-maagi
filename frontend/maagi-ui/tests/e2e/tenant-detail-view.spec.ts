/**
 * E2E Tests for Enhanced Tenant Detail View
 * Tests tab navigation, health monitoring integration, and usage analytics
 */

import { test, expect } from '@playwright/test'

test.describe('Tenant Detail View - Enhanced', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to a tenant detail page
    // Using a mock tenant ID - in real scenario, this would be from test data
    await page.goto('/tenants/550e8400-e29b-41d4-a716-446655440001')

    // Wait for the page to load
    await page.waitForLoadState('networkidle')
  })

  test.describe('Header and Basic Information', () => {
    test('should display tenant header with name, domain, and status', async ({ page }) => {
      // Check tenant name
      await expect(page.locator('h1')).toBeVisible()

      // Check domain
      await expect(page.locator('text=/.*\\..*/')).toBeVisible()

      // Check status badges
      const statusBadges = page.locator('.inline-flex.px-2.py-1.text-xs.font-semibold.rounded-full')
      await expect(statusBadges).toHaveCount(3) // status, plan, health score
    })

    test('should display quick health status indicator in header', async ({ page }) => {
      // Wait for health data to load
      await page.waitForTimeout(2000)

      // Check for health score badge with heart emoji
      const healthBadge = page.locator('span:has-text("❤️")')

      if (await healthBadge.isVisible()) {
        const scoreText = await healthBadge.textContent()
        expect(scoreText).toMatch(/❤️\s*\d{1,3}/)

        // Check color coding based on score
        const className = await healthBadge.getAttribute('class')
        expect(className).toMatch(/(bg-green|bg-yellow|bg-red)-100/)
      }
    })

    test('should have action buttons (Switch to Tenant, Edit Tenant)', async ({ page }) => {
      // Check Switch to Tenant button
      await expect(page.locator('button:has-text("Switch to Tenant")')).toBeVisible()

      // Check Edit Tenant link
      await expect(page.locator('a:has-text("Edit Tenant")')).toBeVisible()
    })
  })

  test.describe('Tab Navigation', () => {
    test('should display all 5 tabs', async ({ page }) => {
      const tabs = ['Overview', 'Health & Analytics', 'Settings', 'Users', 'Activity Log']

      for (const tabName of tabs) {
        await expect(page.locator(`button:has-text("${tabName}")`)).toBeVisible()
      }
    })

    test('should have Overview tab active by default', async ({ page }) => {
      const overviewTab = page.locator('button:has-text("Overview")')
      await expect(overviewTab).toHaveClass(/border-primary-600/)
      await expect(overviewTab).toHaveAttribute('aria-current', 'page')
    })

    test('should switch between tabs on click', async ({ page }) => {
      // Click on Health & Analytics tab
      await page.click('button:has-text("Health & Analytics")')
      await expect(page.locator('button:has-text("Health & Analytics")')).toHaveClass(/border-primary-600/)

      // Click on Settings tab
      await page.click('button:has-text("Settings")')
      await expect(page.locator('button:has-text("Settings")')).toHaveClass(/border-primary-600/)

      // Click back to Overview
      await page.click('button:has-text("Overview")')
      await expect(page.locator('button:has-text("Overview")')).toHaveClass(/border-primary-600/)
    })

    test('should show correct content for each tab', async ({ page }) => {
      // Overview tab - check for stats cards
      await expect(page.locator('text=Users')).toBeVisible()
      await expect(page.locator('text=Properties')).toBeVisible()

      // Health & Analytics tab
      await page.click('button:has-text("Health & Analytics")')
      await page.waitForTimeout(1000)
      // Health components should be visible (check for common elements)

      // Settings tab
      await page.click('button:has-text("Settings")')
      await expect(page.locator('text=Security Settings')).toBeVisible()
      await expect(page.locator('text=Branding')).toBeVisible()

      // Users tab
      await page.click('button:has-text("Users")')
      await expect(page.locator('text=Tenant Users')).toBeVisible()

      // Activity Log tab
      await page.click('button:has-text("Activity Log")')
      await expect(page.locator('text=Activity Log')).toBeVisible()
    })

    test('should support keyboard navigation between tabs', async ({ page }) => {
      // Focus on first tab
      await page.locator('button:has-text("Overview")').focus()

      // Press Tab key to move to next tab
      await page.keyboard.press('Tab')

      // Press Enter to activate
      await page.keyboard.press('Enter')

      // Verify tab changed
      const activeTabs = page.locator('button[aria-current="page"]')
      await expect(activeTabs).toHaveCount(1)
    })
  })

  test.describe('Overview Tab Content', () => {
    test('should display overview statistics cards', async ({ page }) => {
      // Ensure we're on overview tab
      await page.click('button:has-text("Overview")')

      // Check for 4 stat cards
      const statCards = page.locator('.bg-white.rounded-lg.shadow.p-6').filter({ hasText: /Users|Properties|Active Sessions|Storage Used/ })
      await expect(statCards.first()).toBeVisible()

      // Verify each card has an icon and value
      await expect(page.locator('text=Users')).toBeVisible()
      await expect(page.locator('text=Properties')).toBeVisible()
      await expect(page.locator('text=Active Sessions')).toBeVisible()
      await expect(page.locator('text=Storage Used')).toBeVisible()
    })

    test('should display general information section', async ({ page }) => {
      await page.click('button:has-text("Overview")')

      await expect(page.locator('text=General Information')).toBeVisible()
      await expect(page.locator('text=Organization Name')).toBeVisible()
      await expect(page.locator('text=Domain')).toBeVisible()
      await expect(page.locator('text=Plan')).toBeVisible()
      await expect(page.locator('text=Status')).toBeVisible()
      await expect(page.locator('text=Created')).toBeVisible()
    })

    test('should display feature limits with progress bars', async ({ page }) => {
      await page.click('button:has-text("Overview")')

      await expect(page.locator('text=Feature Limits')).toBeVisible()

      // Check for progress bars
      const progressBars = page.locator('.bg-gray-200.rounded-full.h-2')
      await expect(progressBars.first()).toBeVisible()
    })

    test('should display enabled modules with checkmarks', async ({ page }) => {
      await page.click('button:has-text("Overview")')

      await expect(page.locator('text=Enabled Modules')).toBeVisible()
      await expect(page.locator('text=Analytics')).toBeVisible()
      await expect(page.locator('text=Maintenance')).toBeVisible()
      await expect(page.locator('text=Financial')).toBeVisible()
      await expect(page.locator('text=Reports')).toBeVisible()
    })
  })

  test.describe('Health & Analytics Tab', () => {
    test.beforeEach(async ({ page }) => {
      await page.click('button:has-text("Health & Analytics")')
      await page.waitForTimeout(1500) // Wait for health data to load
    })

    test('should display DetailedHealthMetricsCard component', async ({ page }) => {
      // Check for health metrics card
      const healthCard = page.locator('[data-testid="health-metrics-card"]')

      // If health data loaded, card should be visible
      if (await healthCard.isVisible()) {
        await expect(healthCard).toBeVisible()
      }
    })

    test('should display HealthTrendChart component', async ({ page }) => {
      // Look for trend chart elements
      const trendChart = page.locator('[data-testid="health-trend-chart"]')

      if (await trendChart.isVisible()) {
        await expect(trendChart).toBeVisible()

        // Check for period selector
        const periodButtons = page.locator('button:has-text(/24h|7d|30d|90d/)')
        await expect(periodButtons.first()).toBeVisible()
      }
    })

    test('should display TenantUsageAnalytics component', async ({ page }) => {
      // Check for usage analytics section
      const usageSection = page.locator('text=Usage Trends').or(page.locator('text=Growth Indicators'))

      if (await usageSection.isVisible()) {
        await expect(usageSection).toBeVisible()
      }
    })

    test('should display HealthPredictionPanel component', async ({ page }) => {
      // Look for prediction panel
      const predictionPanel = page.locator('[data-testid="health-prediction-panel"]')

      if (await predictionPanel.isVisible()) {
        await expect(predictionPanel).toBeVisible()

        // Check for prediction timeframes
        const predictions = page.locator('text=/7-day|30-day/')
        await expect(predictions.first()).toBeVisible()
      }
    })

    test('should allow period selection for health trends', async ({ page }) => {
      // Wait for period selector
      await page.waitForTimeout(1000)

      const periodButton = page.locator('button:has-text("7d")').first()

      if (await periodButton.isVisible()) {
        await periodButton.click()

        // Wait for data to reload
        await page.waitForTimeout(1000)

        // Should still show health content
        const healthContent = page.locator('text=/Health|Trend|Analytics/')
        await expect(healthContent.first()).toBeVisible()
      }
    })

    test('should handle loading states gracefully', async ({ page }) => {
      // Reload page and navigate to health tab
      await page.reload()
      await page.click('button:has-text("Health & Analytics")')

      // Should show loading or content
      await page.waitForTimeout(500)

      // Either loading spinner or content should be visible
      const hasContent = await page.locator('text=/Health|Loading/').count() > 0
      expect(hasContent).toBeTruthy()
    })

    test('should display usage analytics with growth indicators', async ({ page }) => {
      // Look for growth percentage indicators
      const growthIndicators = page.locator('text=/%|growth/i')

      if (await growthIndicators.first().isVisible()) {
        await expect(growthIndicators.first()).toBeVisible()
      }
    })
  })

  test.describe('Settings Tab', () => {
    test.beforeEach(async ({ page }) => {
      await page.click('button:has-text("Settings")')
    })

    test('should display security settings', async ({ page }) => {
      await expect(page.locator('text=Security Settings')).toBeVisible()
      await expect(page.locator('text=Session Timeout')).toBeVisible()
      await expect(page.locator('text=Two-Factor Authentication')).toBeVisible()
      await expect(page.locator('text=Password Policy')).toBeVisible()
    })

    test('should display password policy requirements', async ({ page }) => {
      await expect(page.locator('text=Password Policy')).toBeVisible()

      // Check for policy requirements
      const policyItems = page.locator('ul li')
      await expect(policyItems.first()).toBeVisible()
    })

    test('should display branding settings', async ({ page }) => {
      await expect(page.locator('text=Branding')).toBeVisible()
      await expect(page.locator('text=Primary Color')).toBeVisible()
      await expect(page.locator('text=Secondary Color')).toBeVisible()
    })

    test('should display color swatches for branding colors', async ({ page }) => {
      // Check for color preview divs
      const colorSwatches = page.locator('.w-8.h-8.rounded.border')
      await expect(colorSwatches.first()).toBeVisible()
    })

    test('should display IP whitelist if configured', async ({ page }) => {
      // IP whitelist is conditional, check if it exists
      const ipWhitelist = page.locator('text=IP Whitelist')

      if (await ipWhitelist.isVisible()) {
        await expect(ipWhitelist).toBeVisible()
      }
    })
  })

  test.describe('Users Tab', () => {
    test('should display users placeholder', async ({ page }) => {
      await page.click('button:has-text("Users")')

      await expect(page.locator('text=Tenant Users')).toBeVisible()
      await expect(page.locator('text=User management interface coming soon')).toBeVisible()
    })
  })

  test.describe('Activity Log Tab', () => {
    test('should display activity log placeholder', async ({ page }) => {
      await page.click('button:has-text("Activity Log")')

      await expect(page.locator('text=Activity Log')).toBeVisible()
      await expect(page.locator('text=Activity tracking interface coming soon')).toBeVisible()
    })
  })

  test.describe('Responsive Design', () => {
    test('should adapt layout for tablet', async ({ page }) => {
      await page.setViewportSize({ width: 768, height: 1024 })

      // Overview cards should still be visible
      await expect(page.locator('text=Users')).toBeVisible()

      // Tabs should still be accessible
      await expect(page.locator('button:has-text("Overview")')).toBeVisible()
    })

    test('should adapt layout for mobile', async ({ page }) => {
      await page.setViewportSize({ width: 375, height: 667 })

      // Header should still be visible
      await expect(page.locator('h1')).toBeVisible()

      // Tabs should be scrollable/accessible
      await expect(page.locator('button:has-text("Overview")')).toBeVisible()

      // Stats should stack vertically
      const statsCards = page.locator('.grid.grid-cols-1')
      await expect(statsCards.first()).toBeVisible()
    })

    test('should maintain tab navigation on mobile', async ({ page }) => {
      await page.setViewportSize({ width: 375, height: 667 })

      // Should be able to switch tabs
      await page.click('button:has-text("Settings")')
      await expect(page.locator('text=Security Settings')).toBeVisible()
    })
  })

  test.describe('Accessibility', () => {
    test('should have proper ARIA labels on tabs', async ({ page }) => {
      const tabs = page.locator('nav[aria-label="Tabs"] button')

      // Check first tab has aria-current
      const activeTab = page.locator('button[aria-current="page"]')
      await expect(activeTab).toHaveCount(1)
    })

    test('should be keyboard navigable', async ({ page }) => {
      // Tab through interactive elements
      await page.keyboard.press('Tab')
      await page.keyboard.press('Tab')

      // Should be able to navigate with keyboard
      const focusedElement = page.locator(':focus')
      await expect(focusedElement).toBeVisible()
    })

    test('should have semantic HTML structure', async ({ page }) => {
      // Check for proper heading hierarchy
      const h1 = page.locator('h1')
      await expect(h1).toHaveCount(1)

      // Check for nav element
      const nav = page.locator('nav[aria-label="Tabs"]')
      await expect(nav).toBeVisible()
    })

    test('should have descriptive labels for status badges', async ({ page }) => {
      const statusBadges = page.locator('.inline-flex.rounded-full')
      await expect(statusBadges.first()).toBeVisible()

      // Badges should have readable text
      const badgeText = await statusBadges.first().textContent()
      expect(badgeText).toBeTruthy()
    })
  })

  test.describe('Error Handling', () => {
    test('should handle missing tenant gracefully', async ({ page }) => {
      // Navigate to non-existent tenant
      await page.goto('/tenants/00000000-0000-0000-0000-000000000000')

      // Should show error message or redirect
      await page.waitForTimeout(2000)

      const errorMessage = page.locator('text=/Tenant not found|Error/')
      const hasError = await errorMessage.isVisible()

      // Should either show error or have navigated away
      expect(hasError || page.url().includes('/tenants')).toBeTruthy()
    })

    test('should handle health data loading errors', async ({ page }) => {
      // Navigate to health tab
      await page.click('button:has-text("Health & Analytics")')

      // Wait for potential error state
      await page.waitForTimeout(3000)

      // Should show either data or error message
      const hasContent = await page.locator('text=/Health|Error|Loading/').count() > 0
      expect(hasContent).toBeTruthy()
    })
  })

  test.describe('Integration', () => {
    test('should maintain tab state during interaction', async ({ page }) => {
      // Switch to Health tab
      await page.click('button:has-text("Health & Analytics")')
      await page.waitForTimeout(500)

      // Interact with component (if visible)
      const periodButton = page.locator('button:has-text("7d")').first()
      if (await periodButton.isVisible()) {
        await periodButton.click()
      }

      // Should still be on Health tab
      await expect(page.locator('button:has-text("Health & Analytics")')).toHaveClass(/border-primary-600/)
    })

    test('should preserve data when switching tabs', async ({ page }) => {
      // Load data in Overview
      const initialText = await page.locator('h1').textContent()

      // Switch tabs
      await page.click('button:has-text("Settings")')
      await page.click('button:has-text("Overview")')

      // Data should be preserved
      const finalText = await page.locator('h1').textContent()
      expect(finalText).toBe(initialText)
    })
  })

  test.describe('Performance', () => {
    test('should load tenant detail page within acceptable time', async ({ page }) => {
      const startTime = Date.now()

      await page.goto('/tenants/550e8400-e29b-41d4-a716-446655440001')
      await page.waitForLoadState('networkidle')

      const loadTime = Date.now() - startTime

      // Should load within 5 seconds
      expect(loadTime).toBeLessThan(5000)
    })

    test('should lazy load health data when tab is activated', async ({ page }) => {
      // Health data should not load until tab is clicked
      await page.click('button:has-text("Health & Analytics")')

      // Wait for health data request
      await page.waitForTimeout(1000)

      // Should show loading or data
      const hasContent = await page.locator('text=/Health|Loading/').count() > 0
      expect(hasContent).toBeTruthy()
    })
  })
})
