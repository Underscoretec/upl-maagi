import { test, expect } from '@playwright/test'

/**
 * E2E Tests to verify API integration and backend connectivity
 * This test suite identifies API endpoints that need proper backend implementation
 */

test.describe('API Integration Tests', () => {
  let page: any

  test.beforeEach(async ({ page: testPage }) => {
    page = testPage
    
    // Set up network monitoring
    await page.route('**/*', (route: any) => {
      // Log all requests for debugging
      console.log(`${route.request().method()} ${route.request().url()}`)
      route.continue()
    })
  })

  test('Should verify login API endpoint', async () => {
    const apiCalls: any[] = []
    
    // Monitor API calls
    page.on('response', (response: any) => {
      if (response.url().includes('/api/') || response.url().includes('/auth/')) {
        apiCalls.push({
          url: response.url(),
          status: response.status(),
          method: response.request().method()
        })
      }
    })

    await page.goto('/login')
    
    // Try login with demo credentials
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for potential API calls
    await page.waitForTimeout(3000)
    
    console.log('Login API Calls:', apiCalls)
    
    // Check if we successfully logged in (should redirect to dashboard)
    const currentUrl = page.url()
    console.log('Current URL after login:', currentUrl)
    
    if (currentUrl.includes('/dashboard')) {
      console.log('✅ Login successful - using frontend-only auth')
    } else {
      console.log('❌ Login failed - check API integration')
    }
  })

  test('Should verify properties API endpoints', async () => {
    // Login first
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    const apiCalls: any[] = []
    
    // Monitor API calls
    page.on('response', (response: any) => {
      if (response.url().includes('/api/') || response.url().includes('/properties')) {
        apiCalls.push({
          url: response.url(),
          status: response.status(),
          method: response.request().method(),
          headers: response.headers()
        })
      }
    })

    // Navigate to properties list
    try {
      await page.click('text=View All', { force: true })
      await page.waitForURL('**/properties', { timeout: 5000 })
      
      // Wait for potential API calls
      await page.waitForTimeout(3000)
      
      console.log('Properties List API Calls:', apiCalls)
      
      // Check if properties are loaded
      const hasPropertiesContent = await page.locator('table, [data-testid="properties-list"], [data-testid="property-card"]').isVisible()
      const hasLoadingIndicator = await page.locator('[data-testid="loading"], .loading, .spinner').isVisible()
      const hasErrorMessage = await page.locator('[data-testid="error"], .error, text=Error').isVisible()
      
      console.log('Properties Page State:', {
        hasPropertiesContent,
        hasLoadingIndicator,
        hasErrorMessage,
        apiCallsCount: apiCalls.length
      })
      
    } catch (error) {
      console.error('Failed to navigate to properties:', error)
    }
  })

  test('Should verify user management API endpoints', async () => {
    // Login first
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    const apiCalls: any[] = []
    
    // Monitor API calls
    page.on('response', (response: any) => {
      if (response.url().includes('/api/') || response.url().includes('/users')) {
        apiCalls.push({
          url: response.url(),
          status: response.status(),
          method: response.request().method()
        })
      }
    })

    // Navigate to users list
    try {
      await page.click('text=Users', { force: true })
      await page.waitForURL('**/users', { timeout: 5000 })
      
      // Wait for potential API calls
      await page.waitForTimeout(3000)
      
      console.log('User Management API Calls:', apiCalls)
      
      // Check if users are loaded
      const hasUsersContent = await page.locator('table, [data-testid="users-list"]').isVisible()
      const hasCreateUserButton = await page.locator('button:has-text("Create"), button:has-text("Add")').isVisible()
      
      console.log('Users Page State:', {
        hasUsersContent,
        hasCreateUserButton,
        apiCallsCount: apiCalls.length
      })
      
    } catch (error) {
      console.error('Failed to navigate to users:', error)
    }
  })

  test('Should verify roles API endpoints', async () => {
    // Login first
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    const apiCalls: any[] = []
    
    // Monitor API calls
    page.on('response', (response: any) => {
      if (response.url().includes('/api/') || response.url().includes('/roles')) {
        apiCalls.push({
          url: response.url(),
          status: response.status(),
          method: response.request().method()
        })
      }
    })

    // Navigate to roles list
    try {
      await page.click('text=Roles', { force: true })
      await page.waitForURL('**/roles', { timeout: 5000 })
      
      // Wait for potential API calls
      await page.waitForTimeout(3000)
      
      console.log('Roles API Calls:', apiCalls)
      
      // Check if roles are loaded
      const hasRolesContent = await page.locator('table, [data-testid="roles-list"]').isVisible()
      const hasPermissionMatrix = await page.locator('[data-testid="permission-matrix"]').isVisible()
      
      console.log('Roles Page State:', {
        hasRolesContent,
        hasPermissionMatrix,
        apiCallsCount: apiCalls.length
      })
      
    } catch (error) {
      console.error('Failed to navigate to roles:', error)
    }
  })

  test('Should verify reports API endpoints', async () => {
    // Login first
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    const apiCalls: any[] = []
    
    // Monitor API calls
    page.on('response', (response: any) => {
      if (response.url().includes('/api/') || response.url().includes('/reports') || response.url().includes('/analytics')) {
        apiCalls.push({
          url: response.url(),
          status: response.status(),
          method: response.request().method()
        })
      }
    })

    // Navigate to reports
    try {
      await page.click('text=Reports', { force: true })
      await page.waitForURL('**/reports', { timeout: 5000 })
      
      // Wait for potential API calls
      await page.waitForTimeout(3000)
      
      console.log('Reports API Calls:', apiCalls)
      
      // Check if reports are loaded
      const hasReportsContent = await page.locator('canvas, .chart, [data-testid="chart"]').count()
      const hasMetrics = await page.locator('[data-testid="metric"], .metric-card').count()
      
      console.log('Reports Page State:', {
        hasReportsContent,
        hasMetrics,
        apiCallsCount: apiCalls.length
      })
      
    } catch (error) {
      console.error('Failed to navigate to reports:', error)
    }
  })

  test('Should verify tenant management API endpoints', async () => {
    // Login first
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })

    const apiCalls: any[] = []
    
    // Monitor API calls
    page.on('response', (response: any) => {
      if (response.url().includes('/api/') || response.url().includes('/tenants')) {
        apiCalls.push({
          url: response.url(),
          status: response.status(),
          method: response.request().method()
        })
      }
    })

    // Navigate to tenant management
    try {
      await page.click('text=Tenants', { force: true })
      await page.waitForURL('**/tenants', { timeout: 5000 })
      
      // Wait for potential API calls
      await page.waitForTimeout(3000)
      
      console.log('Tenant Management API Calls:', apiCalls)
      
      // Check if tenants are loaded
      const hasTenantsContent = await page.locator('table, [data-testid="tenants-list"]').isVisible()
      const hasTenantStats = await page.locator('[data-testid="tenant-stats"]').isVisible()
      
      console.log('Tenant Management Page State:', {
        hasTenantsContent,
        hasTenantStats,
        apiCallsCount: apiCalls.length
      })
      
    } catch (error) {
      console.error('Failed to navigate to tenant management:', error)
    }
  })

  test('Should check for common API patterns and configurations', async () => {
    await page.goto('/login')
    
    // Check if environment variables are configured correctly
    const envChecks = await page.evaluate(() => {
      return {
        hasViteApiUrl: !!(window as any).import?.meta?.env?.VITE_API_BASE_URL,
        hasViteApiKey: !!(window as any).import?.meta?.env?.VITE_API_KEY,
        userAgent: navigator.userAgent,
        baseUrl: window.location.origin
      }
    })
    
    console.log('Environment Configuration:', envChecks)
    
    // Check if fetch is being properly configured
    const fetchIntercept = await page.evaluate(() => {
      const originalFetch = fetch
      const interceptedCalls: any[] = []
      
      window.fetch = async (input, init) => {
        interceptedCalls.push({
          url: input.toString(),
          method: init?.method || 'GET',
          headers: init?.headers
        })
        return originalFetch(input, init)
      }
      
      return interceptedCalls
    })
    
    console.log('Fetch Configuration Setup:', fetchIntercept)
  })

  test('Should verify CORS and API base URL configuration', async () => {
    const networkErrors: any[] = []
    
    // Monitor network errors
    page.on('response', (response: any) => {
      if (response.status() >= 400) {
        networkErrors.push({
          url: response.url(),
          status: response.status(),
          statusText: response.statusText()
        })
      }
    })
    
    page.on('requestfailed', (request: any) => {
      networkErrors.push({
        url: request.url(),
        error: request.failure()?.errorText,
        method: request.method()
      })
    })
    
    await page.goto('/login')
    
    // Try to make a test API call to see what happens
    const apiTestResult = await page.evaluate(async () => {
      try {
        const response = await fetch('/api/health', {
          method: 'GET',
          headers: {
            'Content-Type': 'application/json'
          }
        })
        return {
          status: response.status,
          ok: response.ok,
          url: response.url
        }
      } catch (error) {
        return {
          error: (error as Error).message
        }
      }
    })
    
    console.log('API Health Check:', apiTestResult)
    console.log('Network Errors:', networkErrors)
    
    // Check for common CORS and configuration issues
    const hasCorsErrors = networkErrors.some(err => 
      err.error?.includes('CORS') || 
      err.error?.includes('Access-Control-Allow-Origin')
    )
    
    const hasNetworkErrors = networkErrors.some(err => 
      err.error?.includes('net::ERR_CONNECTION_REFUSED') ||
      err.error?.includes('net::ERR_NAME_NOT_RESOLVED')
    )
    
    console.log('Configuration Issues:', {
      hasCorsErrors,
      hasNetworkErrors,
      totalErrors: networkErrors.length
    })
  })
})