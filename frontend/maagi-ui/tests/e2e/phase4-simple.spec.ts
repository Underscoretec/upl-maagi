import { test, expect } from '@playwright/test'

/**
 * Simple Phase 4 Navigation Test
 *
 * Tests the basic functionality without complex auth setup
 */

test.describe('Phase 4 Simple Navigation Test', () => {
  test('should show login page and allow navigation to dashboard', async ({ page }) => {
    // Navigate to the application
    await page.goto('http://localhost:5173')

    // Should show login form or redirect to dashboard if already logged in
    await page.waitForTimeout(2000) // Wait for page to load

    const currentUrl = page.url()

    if (currentUrl.includes('/login')) {
      // Login page - perform login
      await page.fill('input[type="email"]', 'manager@maagi-demo.com')
      await page.fill('input[type="password"]', 'password123')

      // Click login button
      await page.click('button[type="submit"], button:has-text("Login"), button:has-text("Sign In")')

      // Wait for dashboard
      await page.waitForTimeout(3000)
    }

    // Should now be on dashboard or some main page
    // Verify page is loaded by checking for main content
    await expect(page.locator('body')).toBeVisible()

    // Check for MAAGI branding
    await expect(page.locator('text=MAAGI')).toBeVisible()

    // Check for navigation elements
    const nav = page.locator('nav').first()
    await expect(nav).toBeVisible()

    // Check for dashboard content
    await expect(page.locator('text=/Dashboard|Tableau|Property|Properties|Owners/')).toBeVisible()

    console.log('✅ Page loaded successfully with navigation')
  })

  test('should display Phase 4 navigation elements', async ({ page }) => {
    await page.goto('http://localhost:5173')
    await page.waitForTimeout(2000)

    // Handle login if needed
    if (page.url().includes('/login')) {
      await page.fill('input[type="email"]', 'manager@maagi-demo.com')
      await page.fill('input[type="password"]', 'password123')
      await page.click('button[type="submit"], button:has-text("Login"), button:has-text("Sign In")')
      await page.waitForTimeout(3000)
    }

    // Check for Phase 4 navigation sections
    const hasPropertyOwners = await page.locator('text=/Property Owners|Propriétaires/').count() > 0
    const hasProperties = await page.locator('text=/Properties|Biens/').count() > 0
    const hasRenterManagement = await page.locator('text=/Renter|Locataire/').count() > 0
    const hasSales = await page.locator('text=/Sales|Vente/').count() > 0
    const hasOperations = await page.locator('text=/Operations|Opérations/').count() > 0

    console.log('Navigation elements found:', {
      propertyOwners: hasPropertyOwners,
      properties: hasProperties,
      renterManagement: hasRenterManagement,
      sales: hasSales,
      operations: hasOperations
    })

    // At least some navigation elements should be present
    expect(hasPropertyOwners || hasProperties).toBeTruthy()
  })

  test('should have working badges and translations', async ({ page }) => {
    await page.goto('http://localhost:5173')
    await page.waitForTimeout(2000)

    // Handle login if needed
    if (page.url().includes('/login')) {
      await page.fill('input[type="email"]', 'manager@maagi-demo.com')
      await page.fill('input[type="password"]', 'password123')
      await page.click('button[type="submit"], button:has-text("Login"), button:has-text("Sign In")')
      await page.waitForTimeout(3000)
    }

    // Check for badges (NEW, ENHANCED, NOUVEAU, AMÉLIORÉ)
    const badges = await page.locator('span').filter({
      hasText: /NEW|ENHANCED|NOUVEAU|AMÉLIORÉ/
    }).count()

    console.log('Badges found:', badges)

    // Should have some badges for Phase 4 features
    expect(badges).toBeGreaterThan(0)

    // Check that no raw translation keys are showing
    const rawKeys = await page.locator('text=/navigation\.|dashboard\.|smartDashboard\./')
    const rawKeyCount = await rawKeys.count()

    console.log('Raw translation keys found:', rawKeyCount)

    // Should not have raw translation keys visible
    expect(rawKeyCount).toBe(0)
  })
})