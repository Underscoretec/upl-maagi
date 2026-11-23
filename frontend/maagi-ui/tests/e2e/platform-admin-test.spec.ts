import { test, expect } from '@playwright/test'

test.describe('Platform Administrator UI Profile Test', () => {
  test('should correctly detect admin_dashboard UI profile after login', async ({ page }) => {
    // Enable console logging
    const consoleMessages: string[] = []
    page.on('console', msg => {
      consoleMessages.push(msg.text())
      console.log('BROWSER:', msg.text())
    })

    // Navigate to login page
    await page.goto('http://localhost:5174')

    // Clear storage first
    await page.evaluate(() => {
      localStorage.clear()
      sessionStorage.clear()
    })

    // Fill login form
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')

    // Intercept the login API call
    const loginResponsePromise = page.waitForResponse(
      response => response.url().includes('/auth/login') && response.status() === 200
    )

    // Click login button
    await page.click('button[type="submit"]')

    // Wait for login response
    const loginResponse = await loginResponsePromise
    const loginData = await loginResponse.json()

    console.log('\n=== Backend API Response ===')
    console.log('Role Name:', loginData.data.user.roles[0].name)
    console.log('UI Profile (raw):', loginData.data.user.roles[0].ui_profile)
    console.log('Expected: admin_dashboard')
    console.log('Match:', loginData.data.user.roles[0].ui_profile === 'admin_dashboard' ? '✅' : '❌')

    // Wait for navigation after login
    await page.waitForLoadState('networkidle')

    // Check the auth store state via browser console
    const authStoreState = await page.evaluate(() => {
      const store = (window as any).__pinia__?.stores?.get('auth')
      if (!store) return { error: 'Store not found' }

      return {
        user: store.user,
        uiProfile: store.uiProfile,
        primaryRole: store.user?.primaryRole,
        roles: store.user?.roles,
        isAuthenticated: store.isAuthenticated
      }
    })

    console.log('\n=== Auth Store State ===')
    console.log('Is Authenticated:', authStoreState.isAuthenticated)
    console.log('UI Profile:', authStoreState.uiProfile)
    console.log('Primary Role:', authStoreState.primaryRole)
    console.log('Roles:', authStoreState.roles?.map((r: any) => ({
      name: r.name,
      uiProfile: r.uiProfile
    })))

    // Check console logs for uiProfile computation
    const uiProfileLogs = consoleMessages.filter(msg =>
      msg.includes('uiProfile') || msg.includes('primaryRole')
    )

    console.log('\n=== Console Logs ===')
    uiProfileLogs.forEach(log => console.log(log))

    // Assertions
    expect(loginData.data.user.roles[0].ui_profile).toBe('admin_dashboard')
    expect(authStoreState.uiProfile).toBe('ADMIN_DASHBOARD')
    expect(authStoreState.isAuthenticated).toBe(true)

    // Check if System Admin navigation is visible
    const systemAdminNav = await page.locator('text=System Overview').isVisible().catch(() => false)
    console.log('\n=== Navigation Check ===')
    console.log('System Admin Navigation Visible:', systemAdminNav)

    expect(systemAdminNav).toBe(true)

    // Take a screenshot for debugging
    await page.screenshot({ path: '/tmp/platform-admin-test.png', fullPage: true })
    console.log('\n📸 Screenshot saved to /tmp/platform-admin-test.png')
  })
})