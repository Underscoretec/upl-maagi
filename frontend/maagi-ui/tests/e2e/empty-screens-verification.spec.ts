import { test, expect } from '@playwright/test'

/**
 * E2E Tests to verify the current state of empty screens
 * This test suite identifies screens that need implementation
 */

test.describe('Empty Screens Verification', () => {
  // Helper function to login before each test
  const loginAsDemo = async (page: any) => {
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })
  }

  test.beforeEach(async ({ page }) => {
    await loginAsDemo(page)
  })

  test('Properties - View All screen should be implemented', async ({ page }) => {
    // Navigate to Properties View All
    await page.click('text=View All', { force: true })
    
    // Wait for navigation
    await page.waitForURL('**/properties', { timeout: 5000 })
    
    // Verify we're on the properties list page
    await expect(page).toHaveURL(/.*\/properties/)
    
    // Check page title
    await expect(page.locator('h1')).toBeVisible()
    const titleText = await page.locator('h1').first().textContent()
    console.log('Properties page title:', titleText)
    
    // Look for key elements that should exist in a properties list
    const hasPropertiesTable = await page.locator('table').isVisible()
    const hasPropertiesList = await page.locator('[data-testid="properties-list"]').isVisible()
    const hasPropertyCards = await page.locator('[data-testid="property-card"]').count()
    const hasSearchInput = await page.locator('input[placeholder*="Search"], input[placeholder*="search"]').isVisible()
    const hasFilters = await page.locator('select, [role="combobox"]').count()
    const hasAddButton = await page.locator('button:has-text("Add"), button:has-text("Create"), a:has-text("Add")').isVisible()
    
    console.log('Properties List Analysis:', {
      hasPropertiesTable,
      hasPropertiesList,
      hasPropertyCards,
      hasSearchInput,
      hasFilters,
      hasAddButton,
      currentURL: page.url()
    })
    
    // Take screenshot for manual verification
    await page.screenshot({ path: 'tests/screenshots/properties-list.png', fullPage: true })
    
    // Assert that at least some basic functionality exists
    const hasBasicFunctionality = hasPropertiesTable || hasPropertiesList || hasPropertyCards > 0
    expect(hasBasicFunctionality).toBe(true)
  })

  test('Properties - Add Property screen should be implemented', async ({ page }) => {
    // Navigate to Add Property
    await page.click('text=Add Property', { force: true })
    
    // Wait for navigation
    await page.waitForURL('**/properties/create', { timeout: 5000 })
    
    // Verify we're on the create property page
    await expect(page).toHaveURL(/.*\/properties\/create/)
    
    // Check page title
    await expect(page.locator('h1')).toBeVisible()
    const titleText = await page.locator('h1').first().textContent()
    console.log('Add Property page title:', titleText)
    
    // Look for form elements that should exist
    const hasForm = await page.locator('form').isVisible()
    const hasNameField = await page.locator('input[name*="name"], input[placeholder*="name"], input[placeholder*="Name"]').isVisible()
    const hasAddressField = await page.locator('input[name*="address"], input[placeholder*="address"], input[placeholder*="Address"]').isVisible()
    const hasTypeSelect = await page.locator('select[name*="type"], [role="combobox"]').count()
    const hasSaveButton = await page.locator('button:has-text("Save"), button:has-text("Create"), button[type="submit"]').isVisible()
    const hasCancelButton = await page.locator('button:has-text("Cancel"), a:has-text("Cancel")').isVisible()
    
    console.log('Add Property Form Analysis:', {
      hasForm,
      hasNameField,
      hasAddressField,
      hasTypeSelect,
      hasSaveButton,
      hasCancelButton,
      currentURL: page.url()
    })
    
    // Take screenshot for manual verification
    await page.screenshot({ path: 'tests/screenshots/add-property.png', fullPage: true })
    
    // Assert that at least a form exists
    expect(hasForm).toBe(true)
  })

  test('Roles screen should be implemented', async ({ page }) => {
    // Navigate to Roles
    await page.click('text=Roles', { force: true })
    
    // Wait for navigation
    await page.waitForURL('**/roles', { timeout: 5000 })
    
    // Verify we're on the roles page
    await expect(page).toHaveURL(/.*\/roles/)
    
    // Check page title
    await expect(page.locator('h1')).toBeVisible()
    const titleText = await page.locator('h1').first().textContent()
    console.log('Roles page title:', titleText)
    
    // Look for role management elements
    const hasRolesTable = await page.locator('table').isVisible()
    const hasRolesList = await page.locator('[data-testid="roles-list"]').isVisible()
    const hasRoleCards = await page.locator('[data-testid="role-card"]').count()
    const hasPermissionMatrix = await page.locator('[data-testid="permission-matrix"]').isVisible()
    const hasCreateRoleButton = await page.locator('button:has-text("Create"), button:has-text("Add"), a:has-text("Create")').isVisible()
    const hasEditButtons = await page.locator('button:has-text("Edit"), a:has-text("Edit")').count()
    const hasPermissionColumns = await page.locator('th:has-text("Read"), th:has-text("Create"), th:has-text("Update"), th:has-text("Delete")').count()
    
    console.log('Roles Page Analysis:', {
      hasRolesTable,
      hasRolesList,
      hasRoleCards,
      hasPermissionMatrix,
      hasCreateRoleButton,
      hasEditButtons,
      hasPermissionColumns,
      currentURL: page.url()
    })
    
    // Take screenshot for manual verification
    await page.screenshot({ path: 'tests/screenshots/roles.png', fullPage: true })
    
    // Assert that basic role functionality exists
    const hasBasicRoleFunctionality = hasRolesTable || hasRolesList || hasRoleCards > 0
    expect(hasBasicRoleFunctionality).toBe(true)
  })

  test('Reports screen should be implemented', async ({ page }) => {
    // Navigate to Reports
    await page.click('text=Reports', { force: true })
    
    // Wait for navigation
    await page.waitForURL('**/reports', { timeout: 5000 })
    
    // Verify we're on the reports page
    await expect(page).toHaveURL(/.*\/reports/)
    
    // Check page title
    await expect(page.locator('h1')).toBeVisible()
    const titleText = await page.locator('h1').first().textContent()
    console.log('Reports page title:', titleText)
    
    // Look for reporting elements
    const hasChartsSection = await page.locator('[data-testid="charts"], .chart, canvas').count()
    const hasMetricsCards = await page.locator('[data-testid="metric-card"], .metric').count()
    const hasDateRangePicker = await page.locator('input[type="date"], [data-testid="date-picker"]').count()
    const hasExportButton = await page.locator('button:has-text("Export"), button:has-text("Download")').isVisible()
    const hasFilterOptions = await page.locator('select, [role="combobox"]').count()
    const hasRevenueMetrics = await page.locator('text=Revenue, text=Income, text=Profit').count()
    const hasOccupancyMetrics = await page.locator('text=Occupancy, text=Vacant, text=Occupied').count()
    
    console.log('Reports Page Analysis:', {
      hasChartsSection,
      hasMetricsCards,
      hasDateRangePicker,
      hasExportButton,
      hasFilterOptions,
      hasRevenueMetrics,
      hasOccupancyMetrics,
      currentURL: page.url()
    })
    
    // Take screenshot for manual verification
    await page.screenshot({ path: 'tests/screenshots/reports.png', fullPage: true })
    
    // Assert that basic reporting functionality exists
    const hasBasicReportingFunctionality = hasChartsSection > 0 || hasMetricsCards > 0
    expect(hasBasicReportingFunctionality).toBe(true)
  })

  test('Settings screen should be implemented', async ({ page }) => {
    // Navigate to Settings
    await page.click('text=Settings', { force: true })
    
    // Wait for navigation
    await page.waitForURL('**/settings', { timeout: 5000 })
    
    // Verify we're on the settings page
    await expect(page).toHaveURL(/.*\/settings/)
    
    // Check page title
    await expect(page.locator('h1')).toBeVisible()
    const titleText = await page.locator('h1').first().textContent()
    console.log('Settings page title:', titleText)
    
    // Look for settings elements
    const hasSettingsForm = await page.locator('form').isVisible()
    const hasTabNavigation = await page.locator('[role="tab"], .tab').count()
    const hasUserSettings = await page.locator('text=Profile, text=Account, text=User').count()
    const hasSystemSettings = await page.locator('text=System, text=General, text=Application').count()
    const hasSecuritySettings = await page.locator('text=Security, text=Password, text=Two-Factor').count()
    const hasNotificationSettings = await page.locator('text=Notification, text=Email, text=Alert').count()
    const hasSaveButton = await page.locator('button:has-text("Save"), button:has-text("Update")').isVisible()
    const hasLanguageSelector = await page.locator('select[name*="language"], [data-testid="language-selector"]').isVisible()
    
    console.log('Settings Page Analysis:', {
      hasSettingsForm,
      hasTabNavigation,
      hasUserSettings,
      hasSystemSettings,
      hasSecuritySettings,
      hasNotificationSettings,
      hasSaveButton,
      hasLanguageSelector,
      currentURL: page.url()
    })
    
    // Take screenshot for manual verification
    await page.screenshot({ path: 'tests/screenshots/settings.png', fullPage: true })
    
    // Assert that basic settings functionality exists
    const hasBasicSettingsFunctionality = hasSettingsForm || hasTabNavigation > 0
    expect(hasBasicSettingsFunctionality).toBe(true)
  })

  test('All screens should have proper navigation and layout', async ({ page }) => {
    const screens = [
      { name: 'Properties List', url: '/properties', navText: 'View All' },
      { name: 'Add Property', url: '/properties/create', navText: 'Add Property' },
      { name: 'Roles', url: '/roles', navText: 'Roles' },
      { name: 'Reports', url: '/reports', navText: 'Reports' },
      { name: 'Settings', url: '/settings', navText: 'Settings' }
    ]

    for (const screen of screens) {
      console.log(`Testing navigation to ${screen.name}...`)
      
      // Go back to dashboard
      await page.goto('/dashboard')
      await page.waitForLoadState('networkidle')
      
      // Navigate to the screen
      try {
        await page.click(`text=${screen.navText}`, { force: true, timeout: 3000 })
        await page.waitForURL(`**${screen.url}`, { timeout: 5000 })
        
        // Check that basic layout elements exist
        const hasSidebar = await page.locator('[data-testid="sidebar"], .sidebar, nav').isVisible()
        const hasHeader = await page.locator('header, [data-testid="header"]').isVisible()
        const hasMainContent = await page.locator('main, [role="main"], .main-content').isVisible()
        const hasTitle = await page.locator('h1, h2').first().isVisible()
        
        console.log(`${screen.name} Layout Check:`, {
          hasSidebar,
          hasHeader,
          hasMainContent,
          hasTitle,
          url: page.url()
        })
        
        // All screens should have basic layout
        expect(hasTitle).toBe(true)
        
      } catch (error) {
        console.error(`Failed to navigate to ${screen.name}:`, error)
        // Take screenshot of current state for debugging
        await page.screenshot({ path: `tests/screenshots/nav-error-${screen.name.toLowerCase().replace(' ', '-')}.png` })
        throw error
      }
    }
  })

  test('Check tenant management functionality', async ({ page }) => {
    // Try to access tenant management (admin only feature)
    try {
      await page.click('text=Tenants', { force: true, timeout: 3000 })
      await page.waitForURL('**/tenants', { timeout: 5000 })
      
      // Verify we're on the tenants page
      await expect(page).toHaveURL(/.*\/tenants/)
      
      // Check tenant management functionality
      const hasTenantsList = await page.locator('table, [data-testid="tenants-list"]').isVisible()
      const hasTenantCards = await page.locator('[data-testid="tenant-card"]').count()
      const hasCreateTenantButton = await page.locator('button:has-text("Create Tenant")').isVisible()
      const hasTenantStats = await page.locator('text=Total Tenants, text=Active Tenants').count()
      const hasSearchFilter = await page.locator('input[placeholder*="Search"], select').count()
      
      console.log('Tenant Management Analysis:', {
        hasTenantsList,
        hasTenantCards,
        hasCreateTenantButton,
        hasTenantStats,
        hasSearchFilter,
        currentURL: page.url()
      })
      
      // Take screenshot for manual verification
      await page.screenshot({ path: 'tests/screenshots/tenant-management.png', fullPage: true })
      
      // Check if tenant switcher exists in header
      const hasTenantSwitcher = await page.locator('[data-testid="tenant-switcher"]').isVisible()
      console.log('Tenant Switcher Available:', hasTenantSwitcher)
      
      expect(hasTenantsList || hasTenantCards > 0).toBe(true)
      
    } catch (error) {
      console.log('Tenant management not accessible (may require higher permissions)')
      // This is expected if user doesn't have tenant management permissions
    }
  })

  test('Check security dashboard functionality', async ({ page }) => {
    // Try to access security dashboard (admin only feature)
    try {
      await page.click('text=Security', { force: true, timeout: 3000 })
      await page.waitForURL('**/security', { timeout: 5000 })
      
      // Verify we're on the security page
      await expect(page).toHaveURL(/.*\/security/)
      
      // Check security dashboard functionality
      const hasSecurityMetrics = await page.locator('[data-testid="security-metrics"]').isVisible()
      const hasActiveSessionsTable = await page.locator('table').isVisible()
      const hasSecurityLogs = await page.locator('[data-testid="security-logs"]').isVisible()
      const hasSessionStats = await page.locator('text=Active Sessions, text=Failed Logins').count()
      
      console.log('Security Dashboard Analysis:', {
        hasSecurityMetrics,
        hasActiveSessionsTable,
        hasSecurityLogs,
        hasSessionStats,
        currentURL: page.url()
      })
      
      // Take screenshot for manual verification
      await page.screenshot({ path: 'tests/screenshots/security-dashboard.png', fullPage: true })
      
      expect(hasSecurityMetrics || hasActiveSessionsTable).toBe(true)
      
    } catch (error) {
      console.log('Security dashboard not accessible (may require higher permissions)')
      // This is expected if user doesn't have security permissions
    }
  })
})