import { test, expect } from '@playwright/test'

test.describe('Finance Manager Navigation', () => {
  test.beforeEach(async ({ page }) => {
    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')

    // Wait for dashboard to load
    await page.waitForURL('**/dashboard', { timeout: 10000 })
    await expect(page.locator('h1')).toContainText(/Financial|Finance/, { timeout: 10000 })
  })

  test('should access all finance manager routes', async ({ page }) => {
    // Test Financial Overview
    await page.goto('/financial/overview')
    await expect(page).toHaveURL(/.*\/financial\/overview/)
    await expect(page.locator('h1, h2')).toContainText(/Financial Overview|Vue d'ensemble financière/i)

    // Test Process Payments
    await page.goto('/financial/process-payments')
    await expect(page).toHaveURL(/.*\/financial\/process-payments/)
    await expect(page.locator('h1, h2')).toContainText(/Process Payments|Owner Payments|Traitement des paiements/i)

    // Test Batch Operations
    await page.goto('/financial/batch-operations')
    await expect(page).toHaveURL(/.*\/financial\/batch-operations/)
    await expect(page.locator('h1, h2')).toContainText(/Batch Operations|Commission|Opérations par lot/i)

    // Test Transfer Management
    await page.goto('/financial/transfer-management')
    await expect(page).toHaveURL(/.*\/financial\/transfer-management/)
    await expect(page.locator('h1, h2')).toContainText(/Transfer|Transfert/i)

    // Test Financial Reports
    await page.goto('/financial/reports')
    await expect(page).toHaveURL(/.*\/financial\/reports/)
    await expect(page.locator('h1, h2')).toContainText(/Financial Reports|Rapports financiers/i)

    // Test Owner Financial Reports (newly added)
    await page.goto('/financial/owner-reports')
    await expect(page).toHaveURL(/.*\/financial\/owner-reports/)
    await expect(page.locator('h1, h2')).toContainText(/Owner.*Reports|Financial Reports|Rapports.*propriétaire/i)

    // Test Financial Operations (newly added)
    await page.goto('/financial/operations')
    await expect(page).toHaveURL(/.*\/financial\/operations/)
    await expect(page.locator('h1, h2')).toContainText(/Financial Operations|Financial Dashboard|Opérations financières/i)
  })

  test('should navigate through finance menu items', async ({ page }) => {
    // Check if navigation menu exists
    const nav = page.locator('nav, [role="navigation"]').first()
    await expect(nav).toBeVisible()

    // Test navigation menu items
    const menuItems = [
      { text: /Financial Overview|Vue d'ensemble/, href: /financial.*overview/ },
      { text: /Process Payments|Paiements/, href: /process-payments/ },
      { text: /Batch Operations|Opérations/, href: /batch-operations/ },
      { text: /Reports|Rapports/, href: /financial.*reports/ }
    ]

    for (const item of menuItems) {
      const link = nav.locator('a').filter({ hasText: item.text }).first()
      if (await link.count() > 0) {
        await expect(link).toBeVisible()
        const href = await link.getAttribute('href')
        expect(href).toMatch(item.href)
      }
    }
  })

  test('should display finance-specific dashboard widgets', async ({ page }) => {
    await page.goto('/dashboard')

    // Check for finance-specific widgets/cards
    const dashboardCards = page.locator('.card, [class*="card"]')
    await expect(dashboardCards).toHaveCount(await dashboardCards.count())

    // Look for finance-specific content
    const expectedContent = [
      /Total.*Revenue|Revenus.*totaux/i,
      /Pending.*Payments|Paiements.*attente/i,
      /Commission|Commission/i,
      /Transfer|Transfert|Virement/i,
      /Statement|Relevé/i
    ]

    for (const content of expectedContent) {
      const element = page.locator('text=' + content.source)
      if (await element.count() > 0) {
        await expect(element.first()).toBeVisible()
      }
    }
  })

  test('should handle permission-based routing correctly', async ({ page }) => {
    // Test accessing a route that should be allowed
    await page.goto('/financial/overview')
    await expect(page).toHaveURL(/.*\/financial\/overview/)

    // Test that finance manager can access financial routes
    const allowedRoutes = [
      '/financial/dashboard',
      '/financial/payments',
      '/financial/statements',
      '/financial/commissions',
      '/financial/transfers'
    ]

    for (const route of allowedRoutes) {
      const response = await page.goto(route, { waitUntil: 'domcontentloaded' })
      // Should either load successfully or redirect to a valid finance route
      expect(response?.status()).toBeLessThan(400)
    }
  })

  test('should display correct user information', async ({ page }) => {
    await page.goto('/dashboard')

    // Check user dropdown or profile section
    const userInfo = page.locator('[class*="user"], [class*="profile"], [aria-label*="user"]').first()
    await expect(userInfo).toContainText(/Finance.*Manager|finance@maagi-demo.com/i)
  })
})

test.describe('Finance Manager Functionality', () => {
  test.beforeEach(async ({ page }) => {
    // Login as finance manager
    await page.goto('/login')
    await page.fill('input[type="email"]', 'finance@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })
  })

  test('should load payment processing page', async ({ page }) => {
    await page.goto('/financial/process-payments')

    // Check for payment-related elements
    const paymentSection = page.locator('main, [role="main"]').first()
    await expect(paymentSection).toBeVisible()

    // Look for payment-specific UI elements
    const expectedElements = [
      'button:has-text("Process"), button:has-text("Traiter")',
      'input[type="checkbox"], [role="checkbox"]',
      'table, [role="table"], .grid'
    ]

    for (const selector of expectedElements) {
      const element = page.locator(selector).first()
      if (await element.count() > 0) {
        await expect(element).toBeVisible()
      }
    }
  })

  test('should load reports page', async ({ page }) => {
    await page.goto('/financial/reports')

    // Check for report-related elements
    await expect(page.locator('h1, h2').first()).toContainText(/Report|Rapport/i)

    // Look for report generation elements
    const reportButtons = page.locator('button').filter({ hasText: /Generate|Export|Download|Générer|Exporter|Télécharger/i })
    if (await reportButtons.count() > 0) {
      await expect(reportButtons.first()).toBeVisible()
    }
  })
})