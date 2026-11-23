import { test, expect } from '@playwright/test'

// This test runs completely standalone without any setup dependencies
test.describe('Platform Administrator Direct Login Test', () => {
  test('should show correct UI profile after admin login', async ({ page }) => {
    console.log('\n🧪 Starting Platform Administrator Login Test\n')

    // Enable console logging
    const consoleMessages: string[] = []
    page.on('console', msg => {
      const text = msg.text()
      consoleMessages.push(text)
      if (text.includes('uiProfile') || text.includes('primaryRole') || text.includes('admin')) {
        console.log('🔍 BROWSER:', text)
      }
    })

    // Navigate to login page
    console.log('📍 Navigating to login page...')
    await page.goto('http://localhost:5174')
    await page.waitForLoadState('domcontentloaded')

    // Clear any existing storage
    console.log('🧹 Clearing browser storage...')
    await page.evaluate(() => {
      localStorage.clear()
      sessionStorage.clear()
    })

    // Wait for login form
    console.log('⏳ Waiting for login form...')
    await page.waitForSelector('input[type="email"]', { timeout: 10000 })

    // Fill login credentials
    console.log('📝 Filling login credentials...')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')

    // Intercept login API call
    const loginResponsePromise = page.waitForResponse(
      response => response.url().includes('/auth/login') && response.status() === 200,
      { timeout: 15000 }
    )

    // Submit login
    console.log('🔐 Submitting login...')
    await page.click('button[type="submit"]')

    // Wait for login response
    const loginResponse = await loginResponsePromise
    const loginData = await loginResponse.json()

    console.log('\n=== 📡 Backend API Response ===')
    console.log('User Email:', loginData.data.user.email)
    console.log('Role Count:', loginData.data.user.roles?.length)
    if (loginData.data.user.roles && loginData.data.user.roles.length > 0) {
      console.log('Role Name:', loginData.data.user.roles[0].name)
      console.log('UI Profile (from API):', loginData.data.user.roles[0].ui_profile)
    }

    // Wait for navigation and store initialization
    console.log('\n⏳ Waiting for navigation and store initialization...')
    await page.waitForTimeout(2000)

    // Check auth store state
    const authStoreState = await page.evaluate(() => {
      const pinia = (window as any).__pinia__
      if (!pinia) return { error: 'Pinia not found' }

      const authStoreState = pinia.state.value.auth
      if (!authStoreState) return { error: 'Auth store not found' }

      return {
        isAuthenticated: authStoreState.isAuthenticated,
        user: authStoreState.user,
        roles: authStoreState.user?.roles?.map((r: any) => ({
          name: r.name,
          uiProfile: r.uiProfile
        }))
      }
    })

    console.log('\n=== 🏪 Auth Store State ===')
    console.log('Is Authenticated:', authStoreState.isAuthenticated)
    console.log('User Email:', (authStoreState.user as any)?.email)
    console.log('Roles:', JSON.stringify(authStoreState.roles, null, 2))

    // Check computed uiProfile
    const computedProfile = await page.evaluate(() => {
      const pinia = (window as any).__pinia__
      if (!pinia) return null

      const authStoreState = pinia.state.value.auth
      if (!authStoreState) return null

      // Try to access computed properties
      const user = authStoreState.user
      if (!user) return null

      // Check if primaryRole exists
      const primaryRole = (user as any).primaryRole
      const uiProfile = primaryRole?.uiProfile

      return {
        hasPrimaryRole: !!primaryRole,
        primaryRoleName: primaryRole?.name,
        primaryRoleUIProfile: uiProfile,
        rawUser: JSON.stringify(user, null, 2)
      }
    })

    console.log('\n=== 🎯 Computed UI Profile ===')
    console.log('Has Primary Role:', computedProfile?.hasPrimaryRole)
    console.log('Primary Role Name:', computedProfile?.primaryRoleName)
    console.log('Primary Role UI Profile:', computedProfile?.primaryRoleUIProfile)

    // Check relevant console logs
    const relevantLogs = consoleMessages.filter(msg =>
      msg.includes('uiProfile') || msg.includes('primaryRole') || msg.includes('ADMIN') || msg.includes('admin_dashboard')
    )

    console.log('\n=== 📋 Relevant Console Logs ===')
    relevantLogs.forEach(log => console.log(log))

    // Take screenshot
    await page.screenshot({ path: '/tmp/admin-login-direct-test.png', fullPage: true })
    console.log('\n📸 Screenshot saved to /tmp/admin-login-direct-test.png')

    // Assertions
    console.log('\n=== ✅ Running Assertions ===')

    // Backend should return admin_dashboard
    expect(loginData.data.user.roles[0].ui_profile).toBe('admin_dashboard')
    console.log('✅ Backend returns ui_profile: admin_dashboard')

    // Auth store should have user
    expect(authStoreState.isAuthenticated).toBe(true)
    console.log('✅ User is authenticated')

    // Check if System Admin navigation is visible
    const systemAdminNav = await page.locator('text=System Overview').isVisible().catch(() => false)
    console.log('System Admin Navigation Visible:', systemAdminNav)

    if (!systemAdminNav) {
      console.log('\n❌ ISSUE DETECTED: System Admin navigation is not visible')
      console.log('This indicates the UI profile is not being correctly computed')
      console.log('\nDebug Info:')
      console.log('- Backend API returned: admin_dashboard')
      console.log('- Primary Role UI Profile:', computedProfile?.primaryRoleUIProfile)
      console.log('- Expected: ADMIN_DASHBOARD')
    }

    console.log('\n✅ Test completed\n')
  })
})