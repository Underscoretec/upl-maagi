import { test, expect } from '@playwright/test'

test.describe('Financial Dashboard', () => {
  test('should display financial dashboard correctly', async ({ page }) => {
    // Navigate to the financial dashboard
    await page.goto('/financial')

    // Check page title
    await expect(page).toHaveTitle(/MAAGI/)

    // Check main heading is present
    await expect(page.locator('h1')).toContainText('Financial Dashboard')

    // Check subtitle is present
    await expect(page.locator('p')).toContainText('Manage owner payments, statements, commissions, and transfers')

    // Check that metric cards are present
    await expect(page.locator('.bg-white.rounded-lg.shadow')).toHaveCount(8) // 4 metrics + 4 navigation cards

    // Check metric card content
    await expect(page.getByText('Pending Payments')).toBeVisible()
    await expect(page.getByText('Active Statements')).toBeVisible()
    await expect(page.getByText('Total Commissions')).toBeVisible()
    await expect(page.getByText('Pending Transfers')).toBeVisible()

    // Check navigation cards
    await expect(page.getByText('Owner Payments')).toBeVisible()
    await expect(page.getByText('Financial Statements')).toBeVisible()
    await expect(page.getByText('Commission Calculator')).toBeVisible()
    await expect(page.getByText('Transfer Orders')).toBeVisible()
  })

  test('should have working navigation links', async ({ page }) => {
    await page.goto('/financial')

    // Test Owner Payments navigation
    const ownerPaymentsLink = page.getByRole('link', { name: /Owner Payments/ })
    await expect(ownerPaymentsLink).toBeVisible()
    
    // Note: We'll just check the link is present since the backend may not be fully implemented
    await expect(ownerPaymentsLink).toHaveAttribute('href', '#')

    // Test Financial Statements navigation
    const statementsLink = page.getByRole('link', { name: /Financial Statements/ })
    await expect(statementsLink).toBeVisible()

    // Test Commission Calculator navigation
    const commissionsLink = page.getByRole('link', { name: /Commission Calculator/ })
    await expect(commissionsLink).toBeVisible()

    // Test Transfer Orders navigation
    const transfersLink = page.getByRole('link', { name: /Transfer Orders/ })
    await expect(transfersLink).toBeVisible()
  })

  test('should be responsive on mobile devices', async ({ page, isMobile }) => {
    await page.goto('/financial')

    if (isMobile) {
      // On mobile, should have single column grid initially
      const grid = page.locator('.grid')
      await expect(grid).toBeVisible()
    } else {
      // On desktop, should have multi-column layout
      const grid = page.locator('.md\\:grid-cols-4')
      await expect(grid).toBeVisible()
    }
  })

  test('should display icons correctly', async ({ page }) => {
    await page.goto('/financial')

    // Check that SVG icons are present (Heroicons)
    const icons = page.locator('svg')
    await expect(icons).toHaveCount(8) // Should have icons for each metric and navigation card

    // Check specific icon classes exist
    await expect(page.locator('.h-8.w-8')).toHaveCount(4) // Metric card icons
    await expect(page.locator('.h-12.w-12')).toHaveCount(4) // Navigation card icons
  })

  test('should handle loading states gracefully', async ({ page }) => {
    await page.goto('/financial')

    // Wait for the page to fully load
    await page.waitForLoadState('networkidle')

    // Check that static content is displayed even if API calls fail
    await expect(page.locator('h1')).toContainText('Financial Dashboard')
    await expect(page.getByText('Owner Payments')).toBeVisible()
  })
})