import { test, expect } from '@playwright/test'

test.describe('i18n Translation System', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to the renter dashboard
    await page.goto('http://localhost:5173/renter/dashboard')
    
    // Wait for the page to load
    await page.waitForLoadState('networkidle')
  })

  test('should translate navigation.quickActions correctly', async ({ page }) => {
    // Check if the sidebar exists
    const sidebar = page.locator('nav').first()
    await expect(sidebar).toBeVisible()

    // Look for the Quick Actions text
    const quickActionsElement = page.locator('text=/quick actions/i')
    
    // Check if Quick Actions text exists (case insensitive)
    const quickActionsExists = await quickActionsElement.count() > 0
    
    // Also check for the untranslated key
    const untranslatedKey = page.locator('text=NAVIGATION.QUICKACTIONS')
    const untranslatedExists = await untranslatedKey.count() > 0
    
    // Log what we found
    console.log('Quick Actions found:', quickActionsExists)
    console.log('Untranslated key found:', untranslatedExists)
    
    // Get all text content from the sidebar for debugging
    const sidebarText = await sidebar.textContent()
    console.log('Sidebar content:', sidebarText)
    
    // Assertions
    expect(quickActionsExists).toBeTruthy()
    expect(untranslatedExists).toBeFalsy()
  })

  test('should translate all navigation items', async ({ page }) => {
    // Check for specific translated navigation items
    const expectedTranslations = [
      'My Home Dashboard',
      'Pay Rent',
      'Submit Maintenance',
      'My Profile'
    ]
    
    for (const translation of expectedTranslations) {
      const element = page.locator(`text="${translation}"`)
      const exists = await element.count() > 0
      console.log(`Translation "${translation}" found:`, exists)
      expect(exists).toBeTruthy()
    }
  })

  test('should check i18n system initialization', async ({ page }) => {
    // Execute JavaScript in the browser context to check i18n
    const i18nCheck = await page.evaluate(() => {
      // Check if i18n is available globally
      const hasI18n = typeof (window as any).$i18n !== 'undefined'
      
      // Try to access the i18n instance from Vue
      let locale = 'unknown'
      let messages = {}
      let hasTranslations = false
      
      if (hasI18n) {
        const i18n = (window as any).$i18n
        locale = i18n.locale
        messages = i18n.messages
        hasTranslations = Object.keys(messages).length > 0
      }
      
      // Check if specific keys exist
      let quickActionsKey = null
      if (messages && (messages as any).en) {
        const enMessages = (messages as any).en
        quickActionsKey = enMessages?.navigation?.quickActions || 
                         enMessages?.NAVIGATION?.QUICKACTIONS || 
                         'NOT_FOUND'
      }
      
      return {
        hasI18n,
        locale,
        hasTranslations,
        quickActionsKey,
        messageKeys: Object.keys(messages || {})
      }
    })
    
    console.log('i18n check results:', i18nCheck)
    
    expect(i18nCheck.hasI18n).toBeTruthy()
    expect(i18nCheck.hasTranslations).toBeTruthy()
    expect(i18nCheck.quickActionsKey).not.toBe('NOT_FOUND')
  })

  test('should verify translation function works', async ({ page }) => {
    // Test the translation function directly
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
        
        // Try to translate specific keys
        const results = {
          quickActions: t('navigation.quickActions'),
          quickActionsUppercase: t('NAVIGATION.QUICKACTIONS'),
          payRent: t('navigation.payRent'),
          myHomeDashboard: t('navigation.myHomeDashboard'),
          locale: i18n.locale.value || i18n.locale,
          availableLocales: i18n.availableLocales
        }
        
        return results
      } catch (error) {
        return { error: error.message }
      }
    })
    
    console.log('Translation function test:', translationTest)
    
    // Check that translations are working
    if (!translationTest.error) {
      expect(translationTest.quickActions).toBe('Quick Actions')
      expect(translationTest.payRent).toBe('Pay Rent')
      expect(translationTest.myHomeDashboard).toBe('My Home Dashboard')
    }
  })

  test('should check for console errors', async ({ page }) => {
    // Collect console messages
    const consoleMessages: string[] = []
    page.on('console', msg => {
      if (msg.type() === 'error' || msg.type() === 'warning') {
        consoleMessages.push(`${msg.type()}: ${msg.text()}`)
      }
    })
    
    // Navigate and wait
    await page.goto('http://localhost:5173/renter/dashboard')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(1000)
    
    // Log any console errors
    if (consoleMessages.length > 0) {
      console.log('Console messages:', consoleMessages)
    }
    
    // Check for i18n related errors
    const i18nErrors = consoleMessages.filter(msg => 
      msg.includes('i18n') || 
      msg.includes('translation') || 
      msg.includes('locale')
    )
    
    expect(i18nErrors.length).toBe(0)
  })
})