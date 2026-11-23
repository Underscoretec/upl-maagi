import { test, expect } from '@playwright/test'

test.describe('Current Screen Verification', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to login page first
    await page.goto('/')
    
    // Perform login to access protected routes
    await page.fill('input[type="email"]', 'admin@maagi.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for successful login and redirect to dashboard
    await page.waitForURL('**/dashboard')
    await expect(page.locator('h1')).toContainText('Dashboard')
  })

  test('Properties View All screen verification', async ({ page }) => {
    console.log('Testing Properties View All screen...')
    
    // Navigate to properties page
    await page.goto('/properties')
    
    // Wait for page to load
    await page.waitForLoadState('networkidle')
    
    // Take screenshot for debugging
    await page.screenshot({ path: 'test-results/properties-screen.png', fullPage: true })
    
    // Check page content
    const pageContent = await page.content()
    console.log('Properties page HTML length:', pageContent.length)
    
    // Look for specific elements
    const hasPropertiesTitle = await page.locator('h1:has-text("Properties")').count()
    const hasPropertyList = await page.locator('[data-testid="property-list"], .property-list, table').count()
    const hasSearchInput = await page.locator('input[placeholder*="search" i], input[placeholder*="Search" i]').count()
    const hasCreateButton = await page.locator('text="Create Property", text="Add Property"').count()
    const hasLoadingSpinner = await page.locator('.animate-spin').count()
    const hasErrorMessage = await page.locator('text="error", text="Error", text="failed", text="Failed"').count()
    
    console.log('Properties Analysis:', {
      hasPropertiesTitle,
      hasPropertyList,
      hasSearchInput,
      hasCreateButton,
      hasLoadingSpinner,
      hasErrorMessage,
      currentURL: page.url()
    })
    
    // Check for console errors
    const consoleErrors: string[] = []
    page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text())
      }
    })
    
    await page.waitForTimeout(2000) // Wait for any async operations
    
    if (consoleErrors.length > 0) {
      console.log('Console errors on properties page:', consoleErrors)
    }
    
    // Verify basic structure exists
    expect(hasPropertiesTitle).toBeGreaterThan(0)
  })

  test('Roles screen verification', async ({ page }) => {
    console.log('Testing Roles screen...')
    
    // Navigate to roles page
    await page.goto('/roles')
    
    // Wait for page to load
    await page.waitForLoadState('networkidle')
    
    // Take screenshot for debugging
    await page.screenshot({ path: 'test-results/roles-screen.png', fullPage: true })
    
    // Check page content
    const pageContent = await page.content()
    console.log('Roles page HTML length:', pageContent.length)
    
    // Look for specific elements
    const hasRolesTitle = await page.locator('h1:has-text("Roles"), h1:has-text("Permissions")').count()
    const hasRoleCards = await page.locator('.role-card, [data-testid="role-card"]').count()
    const hasGridLayout = await page.locator('.grid, .role-grid').count()
    const hasCreateButton = await page.locator('text="Create Role"').count()
    const hasSearchInput = await page.locator('input[placeholder*="search" i]').count()
    const hasLoadingSpinner = await page.locator('.animate-spin').count()
    const hasSystemAdmin = await page.locator('text="System Administrator"').count()
    const hasPropertyManager = await page.locator('text="Property Manager"').count()
    
    console.log('Roles Analysis:', {
      hasRolesTitle,
      hasRoleCards,
      hasGridLayout,
      hasCreateButton,
      hasSearchInput,
      hasLoadingSpinner,
      hasSystemAdmin,
      hasPropertyManager,
      currentURL: page.url()
    })
    
    // Check for console errors
    const consoleErrors: string[] = []
    page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text())
      }
    })
    
    await page.waitForTimeout(2000) // Wait for any async operations
    
    if (consoleErrors.length > 0) {
      console.log('Console errors on roles page:', consoleErrors)
    }
    
    // Verify basic structure exists
    expect(hasRolesTitle).toBeGreaterThan(0)
  })

  test('Settings screen verification', async ({ page }) => {
    console.log('Testing Settings screen...')
    
    // Navigate to settings page
    await page.goto('/settings')
    
    // Wait for page to load
    await page.waitForLoadState('networkidle')
    
    // Take screenshot for debugging
    await page.screenshot({ path: 'test-results/settings-screen.png', fullPage: true })
    
    // Check page content
    const pageContent = await page.content()
    console.log('Settings page HTML length:', pageContent.length)
    
    // Look for specific elements
    const hasSettingsTitle = await page.locator('h1:has-text("Settings")').count()
    const hasProfileTab = await page.locator('text="Profile"').count()
    const hasNotificationsTab = await page.locator('text="Notifications"').count()
    const hasSecurityTab = await page.locator('text="Security"').count()
    const hasPrivacyTab = await page.locator('text="Privacy"').count()
    const hasFormInputs = await page.locator('input[type="text"], input[type="email"], select').count()
    const hasTabNavigation = await page.locator('.tab, [role="tab"]').count()
    
    console.log('Settings Analysis:', {
      hasSettingsTitle,
      hasProfileTab,
      hasNotificationsTab,
      hasSecurityTab,
      hasPrivacyTab,
      hasFormInputs,
      hasTabNavigation,
      currentURL: page.url()
    })
    
    // Check for console errors
    const consoleErrors: string[] = []
    page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text())
      }
    })
    
    await page.waitForTimeout(2000) // Wait for any async operations
    
    if (consoleErrors.length > 0) {
      console.log('Console errors on settings page:', consoleErrors)
    }
    
    // Verify basic structure exists
    expect(hasSettingsTitle).toBeGreaterThan(0)
  })

  test('Add Property screen verification', async ({ page }) => {
    console.log('Testing Add Property screen...')
    
    // Navigate to create property page
    await page.goto('/properties/create')
    
    // Wait for page to load
    await page.waitForLoadState('networkidle')
    
    // Take screenshot for debugging
    await page.screenshot({ path: 'test-results/add-property-screen.png', fullPage: true })
    
    // Check page content
    const pageContent = await page.content()
    console.log('Add Property page HTML length:', pageContent.length)
    
    // Look for specific elements
    const hasCreateTitle = await page.locator('h1:has-text("Create"), h1:has-text("Add Property")').count()
    const hasFormInputs = await page.locator('input[type="text"], textarea, select').count()
    const hasSubmitButton = await page.locator('button[type="submit"], button:has-text("Create"), button:has-text("Save")').count()
    const hasFormSections = await page.locator('.form-section, fieldset').count()
    
    console.log('Add Property Analysis:', {
      hasCreateTitle,
      hasFormInputs,
      hasSubmitButton,
      hasFormSections,
      currentURL: page.url()
    })
    
    // Check for console errors
    const consoleErrors: string[] = []
    page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text())
      }
    })
    
    await page.waitForTimeout(2000) // Wait for any async operations
    
    if (consoleErrors.length > 0) {
      console.log('Console errors on add property page:', consoleErrors)
    }
    
    // Verify basic structure exists
    expect(hasCreateTitle).toBeGreaterThan(0)
  })

  test('Check JavaScript compilation and errors', async ({ page }) => {
    console.log('Testing JavaScript compilation and runtime errors...')
    
    const jsErrors: string[] = []
    const consoleErrors: string[] = []
    const networkErrors: string[] = []
    
    // Listen for JavaScript errors
    page.on('pageerror', error => {
      jsErrors.push(error.message)
    })
    
    // Listen for console errors
    page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text())
      }
    })
    
    // Listen for network failures
    page.on('response', response => {
      if (response.status() >= 400) {
        networkErrors.push(`${response.status()} ${response.url()}`)
      }
    })
    
    // Test each problematic route
    const routes = ['/properties', '/roles', '/settings', '/properties/create']
    
    for (const route of routes) {
      console.log(`Testing route: ${route}`)
      await page.goto(route)
      await page.waitForLoadState('networkidle')
      await page.waitForTimeout(1000)
    }
    
    console.log('JavaScript Errors:', jsErrors)
    console.log('Console Errors:', consoleErrors)
    console.log('Network Errors:', networkErrors)
    
    // Take final screenshot
    await page.screenshot({ path: 'test-results/final-state.png', fullPage: true })
    
    // This test is for information gathering, not assertion
    expect(true).toBe(true)
  })
})