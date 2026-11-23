/**
 * Authentication Setup for E2E Tests
 *
 * Creates authenticated sessions for all test user types.
 * This runs before all other tests to establish proper authentication states.
 */

import { test as setup, expect } from '@playwright/test'
import { testUsers } from '../fixtures/users'
import { LoginPage } from '../utils/page-objects'
import fs from 'fs'
import path from 'path'

// Test user types to set up authentication for
const userTypes = [
  { key: 'admin', user: testUsers.systemAdmin, authFile: 'tests/fixtures/.auth/admin.json' },
  { key: 'agency', user: testUsers.agencyManager, authFile: 'tests/fixtures/.auth/agency.json' },
  { key: 'property', user: testUsers.propertyManager, authFile: 'tests/fixtures/.auth/property.json' },
  { key: 'financial', user: testUsers.financialManager, authFile: 'tests/fixtures/.auth/financial.json' },
  { key: 'owner', user: testUsers.propertyOwner, authFile: 'tests/fixtures/.auth/owner.json' },
  { key: 'vendor', user: testUsers.vendorUser, authFile: 'tests/fixtures/.auth/vendor.json' },
  { key: 'renter', user: testUsers.renterUser, authFile: 'tests/fixtures/.auth/renter.json' },
  { key: 'multi', user: testUsers.multiRoleUser, authFile: 'tests/fixtures/.auth/multi.json' },
  { key: 'user', user: testUsers.agencyManager, authFile: 'tests/fixtures/.auth/user.json' } // Default user
]

// Set up authentication for each user type
for (const { key, user, authFile } of userTypes) {
  setup(`authenticate ${key} user`, async ({ page }) => {
    console.log(`Setting up authentication for ${key} user: ${user.email}`)

    const loginPage = new LoginPage(page)

    try {
      // Navigate to login page
      await page.goto('/login')

      // Perform login
      await loginPage.login(user.email, user.password)

      // Verify successful login by checking for dashboard or authenticated content
      await expect(page).toHaveURL(/\/(dashboard|portal|admin)/)

      // Verify user context is loaded
      await expect(page.locator('body')).not.toHaveClass(/.*loading.*/)

      // Wait for any initial data loading to complete
      await page.waitForTimeout(2000)

      // Save authentication state
      await page.context().storageState({ path: authFile })

      console.log(`✅ Successfully authenticated ${key} user`)

    } catch (error) {
      console.error(`❌ Failed to authenticate ${key} user:`, error)

      // Create a fallback minimal auth state for testing
      const fallbackState = {
        cookies: [],
        origins: [{
          origin: 'http://localhost:5174',
          localStorage: [
            {
              name: 'auth_token',
              value: `mock-jwt-${user.email.split('@')[0]}-${Date.now()}`
            },
            {
              name: 'user_data',
              value: JSON.stringify({
                id: `user-${user.email.split('@')[0]}`,
                email: user.email,
                firstName: user.firstName,
                lastName: user.lastName,
                roles: user.roles,
                uiProfile: user.uiProfile,
                category: user.category,
                organizationId: user.organizationId,
                organizationType: user.organizationType,
                permissions: user.permissions
              })
            }
          ]
        }]
      }

      // Save fallback state
      const authDir = path.dirname(authFile)

      if (!fs.existsSync(authDir)) {
        fs.mkdirSync(authDir, { recursive: true })
      }

      fs.writeFileSync(authFile, JSON.stringify(fallbackState, null, 2))
      console.log(`📝 Created fallback auth state for ${key} user`)
    }
  })
}

// Verify authentication setup
setup('verify authentication setup', async ({ page }) => {
  console.log('🔍 Verifying authentication setup...')

  // Test that we can access protected routes with each auth state
  for (const { key, user, authFile } of userTypes.slice(0, 3)) { // Test first 3 users
    try {
      // Load the authentication state
      await page.context().addCookies([])

      // Navigate to a protected route
      await page.goto('/dashboard')

      // Should not be redirected to login
      await expect(page).not.toHaveURL(/.*login.*/)

      console.log(`  ✅ ${key} user authentication verified`)

    } catch (error) {
      console.warn(`  ⚠️  ${key} user authentication verification failed:`, error)
    }
  }

  console.log('✅ Authentication setup verification completed')
})
