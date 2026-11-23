/**
 * Global Test Setup
 * 
 * Configures the testing environment before running any tests.
 * Sets up test data, mock services, and authentication states.
 */

import { chromium, FullConfig } from '@playwright/test'
import fs from 'fs'
import path from 'path'
import { testUsers, mockApiResponses } from '../fixtures/users'

async function globalSetup(config: FullConfig) {
  console.log('🔧 Setting up global test environment...')
  
  // Ensure directories exist
  const authDir = path.join(__dirname, '../fixtures/.auth')
  if (!fs.existsSync(authDir)) {
    fs.mkdirSync(authDir, { recursive: true })
  }

  // Set up browser for authentication
  const browser = await chromium.launch()
  const page = await browser.newPage()

  try {
    // Set up mock API interceptors
    await setupMockAPI(page)
    
    // Create authenticated sessions for different user types
    await createAuthSessions(page, authDir)
    
    console.log('✅ Global test setup completed successfully')
  } catch (error) {
    console.error('❌ Global test setup failed:', error)
    throw error
  } finally {
    await browser.close()
  }
}

async function setupMockAPI(page: any) {
  console.log('📡 Setting up mock API interceptors...')
  
  // Mock authentication endpoints
  await page.route('**/api/auth/login', async (route: any) => {
    const request = route.request()
    const postData = JSON.parse(request.postData() || '{}')
    const response = mockApiResponses.login(postData.email)
    
    if (response) {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify(response)
      })
    } else {
      await route.fulfill({
        status: 401,
        contentType: 'application/json',
        body: JSON.stringify({ error: 'Invalid credentials' })
      })
    }
  })
  
  // Mock user profile endpoint
  await page.route('**/api/auth/profile', async (route: any) => {
    const authHeader = route.request().headers()['authorization']
    if (!authHeader) {
      await route.fulfill({
        status: 401,
        contentType: 'application/json',
        body: JSON.stringify({ error: 'Unauthorized' })
      })
      return
    }
    
    // Extract user ID from mock token
    const userId = authHeader.replace('Bearer mock-token-', '').split('-')[0]
    const profile = mockApiResponses.userProfile(`user-${userId}`)
    
    if (profile) {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify(profile)
      })
    } else {
      await route.fulfill({
        status: 404,
        contentType: 'application/json',
        body: JSON.stringify({ error: 'User not found' })
      })
    }
  })
}

async function createAuthSessions(page: any, authDir: string) {
  console.log('🔑 Creating authenticated sessions for test users...')
  
  const baseURL = process.env.BASE_URL || 'http://localhost:5174'
  
  // Create sessions for each user type
  const userTypes = [
    { key: 'admin', user: testUsers.systemAdmin },
    { key: 'agency', user: testUsers.agencyManager },
    { key: 'property', user: testUsers.propertyManager },
    { key: 'financial', user: testUsers.financialManager },
    { key: 'owner', user: testUsers.propertyOwner },
    { key: 'vendor', user: testUsers.vendorUser },
    { key: 'renter', user: testUsers.renterUser },
    { key: 'multi', user: testUsers.multiRoleUser },
    { key: 'user', user: testUsers.agencyManager } // Default user
  ]

  for (const { key, user } of userTypes) {
    try {
      console.log(`  👤 Creating session for ${key} user (${user.email})...`)
      
      // Navigate to login page
      await page.goto(`${baseURL}/login`)
      
      // Wait for login form
      await page.waitForSelector('input[name="email"], input[type="email"]', { timeout: 10000 })
      
      // Fill login form
      await page.fill('input[name="email"], input[type="email"]', user.email)
      await page.fill('input[name="password"], input[type="password"]', user.password)
      
      // Submit form
      await page.click('button[type="submit"], .login-button, [data-testid="login-button"]')
      
      // Wait for successful login (redirect to dashboard or auth success)
      await page.waitForURL(url => url.pathname !== '/login', { timeout: 15000 })
      
      // Save authentication state
      await page.context().storageState({ 
        path: path.join(authDir, `${key}.json`) 
      })
      
      console.log(`  ✅ Session created for ${key} user`)
      
      // Clear session for next user
      await page.context().clearCookies()
      await page.evaluate(() => localStorage.clear())
      
    } catch (error) {
      console.warn(`  ⚠️  Failed to create session for ${key} user:`, error)
      
      // Create a minimal auth state for testing
      const minimalState = {
        cookies: [],
        origins: [{
          origin: baseURL,
          localStorage: [{
            name: 'auth_token',
            value: `mock-token-${user.email.split('@')[0]}-${Date.now()}`
          }, {
            name: 'user_profile',
            value: JSON.stringify({
              email: user.email,
              roles: user.roles,
              uiProfile: user.uiProfile,
              organizationId: user.organizationId
            })
          }]
        }]
      }
      
      fs.writeFileSync(
        path.join(authDir, `${key}.json`),
        JSON.stringify(minimalState, null, 2)
      )
      
      console.log(`  📝 Created minimal auth state for ${key} user`)
    }
  }
}

export default globalSetup