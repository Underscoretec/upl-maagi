import { test, expect } from '@playwright/test'

test.describe('Admin Sidebar Translation Validation', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to login page
    await page.goto('http://localhost:5173/login')
    await page.waitForLoadState('networkidle')

    // Login as admin user
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')

    // Wait for dashboard to load
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000) // Additional wait for i18n to load
  })

  test('should display translated navigation text instead of raw i18n keys', async ({ page }) => {
    // Wait for sidebar to be visible
    const sidebar = page.locator('nav').first()
    await expect(sidebar).toBeVisible()

    // Check that specific navigation items are properly translated
    const expectedTranslations = [
      'System Overview',
      'Users & Roles & Permissions', // This should be translated, not raw keys
      'Users', // Check individual translation
      'Roles & Permissions', // Check individual translation
      'Reports', // This should be translated, not raw keys
      'Security Center',
      'Platform Configuration'
    ]

    // Log sidebar content for debugging
    const sidebarText = await sidebar.textContent()
    console.log('Full sidebar content:', sidebarText)

    for (const translation of expectedTranslations) {
      const element = page.locator(`text="${translation}"`)
      const exists = await element.count() > 0
      console.log(`Translation "${translation}" found:`, exists)

      if (!exists) {
        // Log what we found instead
        const similarElements = await page.locator('text*=' + translation.split(' ')[0]).allTextContents()
        console.log(`Similar elements for "${translation}":`, similarElements)
      }

      expect(exists).toBeTruthy()
    }
  })

  test('should not display raw i18n keys in navigation', async ({ page }) => {
    const sidebar = page.locator('nav').first()
    await expect(sidebar).toBeVisible()

    // Check that raw i18n keys are NOT present
    const forbiddenKeys = [
      'navigation.users',
      'navigation.roles',
      'navigation.reports',
      'navigation.systemOverview',
      'navigation.securityCenter',
      'navigation.platformConfiguration'
    ]

    const sidebarText = await sidebar.textContent()
    console.log('Checking for raw i18n keys in:', sidebarText)

    for (const key of forbiddenKeys) {
      const keyExists = sidebarText?.includes(key) || false
      console.log(`Raw key "${key}" found:`, keyExists)
      expect(keyExists).toBeFalsy()
    }
  })

  test('should validate i18n system is working for admin role', async ({ page }) => {
    // Test the translation function directly in browser context
    const translationTest = await page.evaluate(() => {
      try {
        // Get Vue app instance
        const app = document.querySelector('#app')?.__vue_app__
        if (!app) return { error: 'No Vue app found' }

        // Get i18n from the app
        const i18n = app.config.globalProperties.$i18n
        if (!i18n) return { error: 'No i18n found' }

        // Test translation function
        const t = app.config.globalProperties.$t
        if (!t) return { error: 'No $t function found' }

        // Try to translate the specific keys that were problematic
        const results = {
          users: t('navigation.users'),
          roles: t('navigation.roles'),
          reports: t('navigation.reports'),
          systemOverview: t('navigation.systemOverview'),
          securityCenter: t('navigation.securityCenter'),
          platformConfiguration: t('navigation.platformConfiguration'),
          locale: i18n.locale.value || i18n.locale,
          availableLocales: i18n.availableLocales || [],
          messageKeys: Object.keys(i18n.messages?.en?.navigation || {})
        }

        return results
      } catch (error) {
        return { error: error.message }
      }
    })

    console.log('Admin translation function test:', translationTest)

    // Verify translations are working properly
    if (!translationTest.error) {
      expect(translationTest.users).toBe('Users')
      expect(translationTest.roles).toBe('Roles & Permissions')
      expect(translationTest.reports).toBe('Reports')
      expect(translationTest.systemOverview).toBe('System Overview')
      expect(translationTest.securityCenter).toBe('Security Center')
      expect(translationTest.platformConfiguration).toBe('Platform Configuration')
      expect(translationTest.locale).toBe('en')
      expect(translationTest.messageKeys).toContain('users')
      expect(translationTest.messageKeys).toContain('roles')
      expect(translationTest.messageKeys).toContain('reports')
    } else {
      throw new Error(`Translation system error: ${translationTest.error}`)
    }
  })

  test('should check for duplicate translation keys in browser', async ({ page }) => {
    // Check if there are any duplicate key issues in the loaded translations
    const duplicateCheck = await page.evaluate(() => {
      try {
        const app = document.querySelector('#app')?.__vue_app__
        if (!app) return { error: 'No Vue app found' }

        const i18n = app.config.globalProperties.$i18n
        if (!i18n || !i18n.messages?.en?.navigation) return { error: 'No navigation messages found' }

        const navMessages = i18n.messages.en.navigation

        // Check specific keys that had duplicates
        const keyChecks = {
          users: navMessages.users,
          roles: navMessages.roles,
          reports: navMessages.reports,
          usersType: typeof navMessages.users,
          rolesType: typeof navMessages.roles,
          reportsType: typeof navMessages.reports
        }

        return keyChecks
      } catch (error) {
        return { error: error.message }
      }
    })

    console.log('Duplicate key check:', duplicateCheck)

    if (!duplicateCheck.error) {
      // Ensure the keys resolve to strings, not objects (which would indicate structure issues)
      expect(duplicateCheck.usersType).toBe('string')
      expect(duplicateCheck.rolesType).toBe('string')
      expect(duplicateCheck.reportsType).toBe('string')
      expect(duplicateCheck.users).toBe('Users')
      expect(duplicateCheck.roles).toBe('Roles & Permissions')
      expect(duplicateCheck.reports).toBe('Reports')
    }
  })

  test('should verify collapsible section title is properly translated', async ({ page }) => {
    // Look for the specific collapsible section that combines users and roles
    const userRolesSection = page.locator('[data-testid="users-roles-section"], .collapsible-section').first()

    // If the section exists, check its title
    const sectionExists = await userRolesSection.count() > 0
    if (sectionExists) {
      const sectionText = await userRolesSection.textContent()
      console.log('Users & Roles section text:', sectionText)

      // Should contain "Users & Roles & Permissions" or similar translated text
      expect(sectionText).toContain('Users')
      expect(sectionText).toContain('Roles')
      expect(sectionText).not.toContain('navigation.users')
      expect(sectionText).not.toContain('navigation.roles')
    }
  })

  test('should check console for i18n errors', async ({ page }) => {
    // Collect console messages
    const consoleMessages: string[] = []
    page.on('console', msg => {
      if (msg.type() === 'error' || msg.type() === 'warning') {
        consoleMessages.push(`${msg.type()}: ${msg.text()}`)
      }
    })

    // Reload the page to catch any initialization errors
    await page.reload()
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    // Log any console errors
    if (consoleMessages.length > 0) {
      console.log('Console messages:', consoleMessages)
    }

    // Check for i18n related errors
    const i18nErrors = consoleMessages.filter(msg =>
      msg.includes('i18n') ||
      msg.includes('translation') ||
      msg.includes('locale') ||
      msg.includes('navigation.') // Raw keys appearing in console
    )

    // Should not have any i18n-related errors
    expect(i18nErrors.length).toBe(0)
  })
})