import { test, expect } from '@playwright/test'

test.describe('Direct Screen Content Check', () => {
  test('Check Roles screen content and errors', async ({ page }) => {
    console.log('Testing Roles screen directly...')
    
    const consoleMessages: string[] = []
    const jsErrors: string[] = []
    
    // Capture console messages
    page.on('console', msg => {
      consoleMessages.push(`${msg.type()}: ${msg.text()}`)
    })
    
    // Capture JavaScript errors
    page.on('pageerror', error => {
      jsErrors.push(error.message)
    })
    
    // Navigate directly to roles page
    await page.goto('/roles')
    
    // Wait for page to load
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(3000) // Give it time to render
    
    // Take screenshot
    await page.screenshot({ path: 'test-results/roles-direct.png', fullPage: true })
    
    // Get page content
    const bodyText = await page.locator('body').textContent()
    const pageHTML = await page.content()
    
    console.log('Page URL:', page.url())
    console.log('Body text length:', bodyText?.length || 0)
    console.log('HTML length:', pageHTML.length)
    console.log('Body text preview:', bodyText?.substring(0, 500))
    
    // Check for specific elements
    const elements = {
      h1: await page.locator('h1').count(),
      h2: await page.locator('h2').count(),
      buttons: await page.locator('button').count(),
      inputs: await page.locator('input').count(),
      divs: await page.locator('div').count(),
      hasRolesText: await page.locator('text="Roles"').count(),
      hasPermissionsText: await page.locator('text="Permissions"').count(),
      hasCreateRoleText: await page.locator('text="Create Role"').count(),
      hasLoadingSpinner: await page.locator('.animate-spin').count(),
      hasErrorText: await page.locator('text="error", text="Error"').count()
    }
    
    console.log('Element counts:', elements)
    console.log('Console messages:', consoleMessages)
    console.log('JavaScript errors:', jsErrors)
    
    // Check if we're on login page instead
    const isLoginPage = await page.locator('input[type="password"]').count() > 0
    console.log('Is login page:', isLoginPage)
    
    if (isLoginPage) {
      console.log('Detected login page - trying to bypass authentication')
      
      // Try to navigate directly by setting some mock auth state
      await page.evaluate(() => {
        localStorage.setItem('token', 'mock-token')
        localStorage.setItem('user', JSON.stringify({
          id: 'user-1',
          email: 'admin@maagi.com',
          name: 'Admin User',
          roles: ['admin']
        }))
      })
      
      // Try navigating again
      await page.goto('/roles')
      await page.waitForLoadState('networkidle')
      await page.waitForTimeout(2000)
      
      // Take another screenshot
      await page.screenshot({ path: 'test-results/roles-after-mock-auth.png', fullPage: true })
      
      const newBodyText = await page.locator('body').textContent()
      console.log('After mock auth - Body text:', newBodyText?.substring(0, 500))
      
      const newElements = {
        h1: await page.locator('h1').count(),
        hasRolesText: await page.locator('text="Roles"').count(),
        hasPermissionsText: await page.locator('text="Permissions"').count(),
        isStillLoginPage: await page.locator('input[type="password"]').count() > 0
      }
      
      console.log('After mock auth - Elements:', newElements)
    }
    
    // This test is for information gathering
    expect(true).toBe(true)
  })

  test('Check Properties screen content', async ({ page }) => {
    console.log('Testing Properties screen directly...')
    
    const consoleMessages: string[] = []
    const jsErrors: string[] = []
    
    // Capture console messages
    page.on('console', msg => {
      consoleMessages.push(`${msg.type()}: ${msg.text()}`)
    })
    
    // Capture JavaScript errors
    page.on('pageerror', error => {
      jsErrors.push(error.message)
    })
    
    // Set mock auth first
    await page.goto('/')
    await page.evaluate(() => {
      localStorage.setItem('token', 'mock-token')
      localStorage.setItem('user', JSON.stringify({
        id: 'user-1',
        email: 'admin@maagi.com',
        name: 'Admin User',
        roles: ['admin']
      }))
    })
    
    // Navigate to properties page
    await page.goto('/properties')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(3000)
    
    // Take screenshot
    await page.screenshot({ path: 'test-results/properties-direct.png', fullPage: true })
    
    const bodyText = await page.locator('body').textContent()
    console.log('Properties page body text:', bodyText?.substring(0, 500))
    console.log('Console messages:', consoleMessages)
    console.log('JavaScript errors:', jsErrors)
    
    const elements = {
      h1: await page.locator('h1').count(),
      hasPropertiesText: await page.locator('text="Properties"').count(),
      tables: await page.locator('table').count(),
      cards: await page.locator('.card, [class*="card"]').count(),
      isLoginPage: await page.locator('input[type="password"]').count() > 0
    }
    
    console.log('Properties elements:', elements)
    
    expect(true).toBe(true)
  })

  test('Check Settings screen content', async ({ page }) => {
    console.log('Testing Settings screen directly...')
    
    const consoleMessages: string[] = []
    const jsErrors: string[] = []
    
    // Capture console messages
    page.on('console', msg => {
      consoleMessages.push(`${msg.type()}: ${msg.text()}`)
    })
    
    // Capture JavaScript errors
    page.on('pageerror', error => {
      jsErrors.push(error.message)
    })
    
    // Set mock auth first
    await page.goto('/')
    await page.evaluate(() => {
      localStorage.setItem('token', 'mock-token')
      localStorage.setItem('user', JSON.stringify({
        id: 'user-1',
        email: 'admin@maagi.com',
        name: 'Admin User',
        roles: ['admin']
      }))
    })
    
    // Navigate to settings page
    await page.goto('/settings')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(3000)
    
    // Take screenshot
    await page.screenshot({ path: 'test-results/settings-direct.png', fullPage: true })
    
    const bodyText = await page.locator('body').textContent()
    console.log('Settings page body text:', bodyText?.substring(0, 500))
    console.log('Console messages:', consoleMessages)
    console.log('JavaScript errors:', jsErrors)
    
    const elements = {
      h1: await page.locator('h1').count(),
      hasSettingsText: await page.locator('text="Settings"').count(),
      hasProfileText: await page.locator('text="Profile"').count(),
      hasNotificationsText: await page.locator('text="Notifications"').count(),
      forms: await page.locator('form').count(),
      inputs: await page.locator('input').count(),
      isLoginPage: await page.locator('input[type="password"]').count() > 0
    }
    
    console.log('Settings elements:', elements)
    
    expect(true).toBe(true)
  })
})