import { test, expect, TestHelpers, TEST_DATA, API_ENDPOINTS, TIMEOUTS } from './test-config'

test.describe('Phase 2: Authentication & API Client Integration', () => {
  const testCredentials = {
    email: 'test.user@example.com',
    password: 'TestPassword123!'
  }

  test.describe('Authentication Flow', () => {
    test('should handle login process successfully', async ({ page }) => {
      await page.goto('/login')
      await page.waitForLoadState('networkidle')

      // Fill login form
      await page.fill('[data-testid="email-input"]', testCredentials.email)
      await page.fill('[data-testid="password-input"]', testCredentials.password)

      // Submit login and wait for API response
      const responsePromise = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/login`)
      await page.click('[data-testid="login-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(responseData.data.token).toBeDefined()
      expect(responseData.data.user).toBeDefined()
      expect(responseData.data.user.email).toBe(testCredentials.email)

      // Should redirect to dashboard after successful login
      await page.waitForURL('/dashboard', { timeout: TIMEOUTS.PAGE_LOAD })
      expect(page.url()).toContain('/dashboard')
    })

    test('should handle login with invalid credentials', async ({ page }) => {
      await page.goto('/login')
      await page.waitForLoadState('networkidle')

      await page.fill('[data-testid="email-input"]', 'invalid@example.com')
      await page.fill('[data-testid="password-input"]', 'wrongpassword')

      const responsePromise = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/login`, 401)
      await page.click('[data-testid="login-button"]')

      const response = await responsePromise
      expect(response.status()).toBe(401)

      // Should show error message
      await expect(page.locator('[data-testid="error-message"]')).toBeVisible({ timeout: TIMEOUTS.ELEMENT_VISIBLE })
    })

    test('should handle password reset flow', async ({ page }) => {
      await page.goto('/login')
      await page.waitForLoadState('networkidle')

      // Click forgot password link
      await page.click('[data-testid="forgot-password-link"]')
      await page.waitForURL('/forgot-password')

      // Fill email for password reset
      await page.fill('[data-testid="reset-email-input"]', testCredentials.email)

      const responsePromise = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/forgot-password`)
      await page.click('[data-testid="send-reset-button"]')

      const response = await responsePromise
      expect(response.status()).toBe(200)

      // Should show confirmation message
      await expect(page.locator('[data-testid="reset-confirmation"]')).toBeVisible()
    })

    test('should handle logout process', async ({ page }) => {
      // First login
      await page.goto('/login')
      await page.waitForLoadState('networkidle')

      await page.fill('[data-testid="email-input"]', testCredentials.email)
      await page.fill('[data-testid="password-input"]', testCredentials.password)
      await page.click('[data-testid="login-button"]')
      await page.waitForURL('/dashboard')

      // Now logout
      await page.click('[data-testid="user-menu"]')
      
      const responsePromise = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/logout`)
      await page.click('[data-testid="logout-button"]')

      const response = await responsePromise
      expect(response.status()).toBe(200)

      // Should redirect to login page
      await page.waitForURL('/login', { timeout: TIMEOUTS.PAGE_LOAD })
      expect(page.url()).toContain('/login')
    })
  })

  test.describe('User Profile Management', () => {
    test.beforeEach(async ({ page }) => {
      // Login before each test
      await page.goto('/login')
      await page.fill('[data-testid="email-input"]', testCredentials.email)
      await page.fill('[data-testid="password-input"]', testCredentials.password)
      await page.click('[data-testid="login-button"]')
      await page.waitForURL('/dashboard')
    })

    test('should retrieve current user profile', async ({ page }) => {
      await page.goto('/profile')
      await page.waitForLoadState('networkidle')

      const response = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/me`)
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(responseData.data.email).toBe(testCredentials.email)
      expect(responseData.data.id).toBeDefined()
      expect(responseData.data.firstName).toBeDefined()
      expect(responseData.data.lastName).toBeDefined()
    })

    test('should update user profile successfully', async ({ page }) => {
      await page.goto('/profile')
      await page.waitForLoadState('networkidle')

      const newFirstName = `Updated-${TestHelpers.generateUniqueId().substr(0, 8)}`
      const newPhone = '+1555000123'

      // Update profile fields
      await page.fill('[data-testid="profile-first-name"]', newFirstName)
      await page.fill('[data-testid="profile-phone"]', newPhone)

      const responsePromise = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/profile`)
      await page.click('[data-testid="update-profile-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(responseData.data.firstName).toBe(newFirstName)
      expect(responseData.data.phone).toBe(newPhone)
    })

    test('should change password successfully', async ({ page }) => {
      await page.goto('/profile/security')
      await page.waitForLoadState('networkidle')

      // Fill password change form
      await page.fill('[data-testid="current-password"]', testCredentials.password)
      await page.fill('[data-testid="new-password"]', 'NewPassword123!')
      await page.fill('[data-testid="confirm-password"]', 'NewPassword123!')

      const responsePromise = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/change-password`)
      await page.click('[data-testid="change-password-button"]')

      const response = await responsePromise
      expect(response.status()).toBe(200)

      // Should show success message
      await expect(page.locator('[data-testid="password-changed-message"]')).toBeVisible()

      // Reset password back for other tests
      await page.fill('[data-testid="current-password"]', 'NewPassword123!')
      await page.fill('[data-testid="new-password"]', testCredentials.password)
      await page.fill('[data-testid="confirm-password"]', testCredentials.password)
      await page.click('[data-testid="change-password-button"]')
    })
  })

  test.describe('User Permissions & Authorization', () => {
    test.beforeEach(async ({ page }) => {
      // Login before each test
      await page.goto('/login')
      await page.fill('[data-testid="email-input"]', testCredentials.email)
      await page.fill('[data-testid="password-input"]', testCredentials.password)
      await page.click('[data-testid="login-button"]')
      await page.waitForURL('/dashboard')
    })

    test('should retrieve user permissions', async ({ page }) => {
      await page.goto('/profile/permissions')
      await page.waitForLoadState('networkidle')

      const response = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/permissions`)
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(responseData.data.permissions).toBeDefined()
      expect(Array.isArray(responseData.data.permissions)).toBe(true)
      expect(responseData.data.roles).toBeDefined()
      expect(Array.isArray(responseData.data.roles)).toBe(true)
    })

    test('should validate role-based access control', async ({ page }) => {
      // Try to access an admin-only page
      await page.goto('/admin/system-settings')
      await page.waitForLoadState('networkidle')

      // Should either redirect to unauthorized page or show access denied message
      const currentUrl = page.url()
      const hasUnauthorizedContent = await page.locator('[data-testid="access-denied"]').isVisible()
      
      expect(
        currentUrl.includes('/unauthorized') || 
        currentUrl.includes('/403') || 
        hasUnauthorizedContent
      ).toBeTruthy()
    })

    test('should handle token refresh on expiry', async ({ page }) => {
      // Mock an expired token scenario
      await page.route(`${API_ENDPOINTS.PROPERTIES}**`, route => {
        if (!route.request().headers().authorization) {
          route.fulfill({ status: 401, json: { error: 'Token expired' } })
        } else {
          route.continue()
        }
      })

      await page.goto('/properties')
      await page.waitForLoadState('networkidle')

      // Should automatically attempt to refresh token
      const refreshResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/refresh`)
      expect(refreshResponse.status()).toBe(200)
    })
  })

  test.describe('API Client Error Handling', () => {
    test.beforeEach(async ({ page }) => {
      await page.goto('/login')
      await page.fill('[data-testid="email-input"]', testCredentials.email)
      await page.fill('[data-testid="password-input"]', testCredentials.password)
      await page.click('[data-testid="login-button"]')
      await page.waitForURL('/dashboard')
    })

    test('should handle network errors gracefully', async ({ page }) => {
      // Simulate network failure
      await page.route('**/*', route => {
        if (route.request().url().includes('/api/')) {
          route.abort('failed')
        } else {
          route.continue()
        }
      })

      await page.goto('/properties')
      await page.waitForLoadState('networkidle')

      // Should show error message or fallback content
      const errorVisible = await page.locator('[data-testid="network-error"]').isVisible()
      const fallbackVisible = await page.locator('[data-testid="offline-mode"]').isVisible()
      
      expect(errorVisible || fallbackVisible).toBeTruthy()
    })

    test('should handle API rate limiting', async ({ page }) => {
      // Mock rate limiting response
      await page.route(`${API_ENDPOINTS.PROPERTIES}**`, route => {
        route.fulfill({ 
          status: 429,
          headers: {
            'Retry-After': '60'
          },
          json: { error: 'Too many requests' }
        })
      })

      await page.goto('/properties')
      await page.waitForLoadState('networkidle')

      // Should show rate limit message
      await expect(page.locator('[data-testid="rate-limit-error"]')).toBeVisible()
    })

    test('should handle server errors with fallback data', async ({ page }) => {
      // Mock server error
      await page.route(`${API_ENDPOINTS.PROPERTIES}**`, route => {
        route.fulfill({ 
          status: 500,
          json: { error: 'Internal server error' }
        })
      })

      await page.goto('/properties')
      await page.waitForLoadState('networkidle')

      // Should show mock/fallback data for demo purposes
      const mockDataVisible = await page.locator('[data-testid="mock-data-notice"]').isVisible()
      const propertiesVisible = await page.locator('[data-testid="property-card"]').isVisible()
      
      expect(mockDataVisible || propertiesVisible).toBeTruthy()
    })
  })

  test.describe('Session Management', () => {
    test('should persist session across page reloads', async ({ page }) => {
      // Login
      await page.goto('/login')
      await page.fill('[data-testid="email-input"]', testCredentials.email)
      await page.fill('[data-testid="password-input"]', testCredentials.password)
      await page.click('[data-testid="login-button"]')
      await page.waitForURL('/dashboard')

      // Reload page
      await page.reload()
      await page.waitForLoadState('networkidle')

      // Should still be authenticated and on dashboard
      expect(page.url()).toContain('/dashboard')
      
      // User info should be available
      await expect(page.locator('[data-testid="user-menu"]')).toBeVisible()
    })

    test('should handle session timeout', async ({ page }) => {
      // Login
      await page.goto('/login')
      await page.fill('[data-testid="email-input"]', testCredentials.email)
      await page.fill('[data-testid="password-input"]', testCredentials.password)
      await page.click('[data-testid="login-button"]')
      await page.waitForURL('/dashboard')

      // Mock session expiry
      await page.route(`${API_ENDPOINTS.AUTH}/me`, route => {
        route.fulfill({ status: 401, json: { error: 'Session expired' } })
      })

      // Try to access a protected resource
      await page.goto('/properties')
      await page.waitForLoadState('networkidle')

      // Should redirect to login
      await page.waitForURL('/login', { timeout: TIMEOUTS.PAGE_LOAD })
      expect(page.url()).toContain('/login')
    })
  })

  test.describe('Multi-tenant Context', () => {
    test.beforeEach(async ({ page }) => {
      await page.goto('/login')
      await page.fill('[data-testid="email-input"]', testCredentials.email)
      await page.fill('[data-testid="password-input"]', testCredentials.password)
      await page.click('[data-testid="login-button"]')
      await page.waitForURL('/dashboard')
    })

    test('should handle tenant context switching', async ({ page }) => {
      // Assume user has access to multiple tenants
      await page.goto('/tenant-selector')
      await page.waitForLoadState('networkidle')

      const tenantsResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.TENANTS}/user-tenants`)
      const tenantsData = await tenantsResponse.json()

      if (tenantsData.data.length > 1) {
        // Switch to different tenant
        const secondTenant = tenantsData.data[1]
        await page.selectOption('[data-testid="tenant-selector"]', secondTenant.id)
        
        const switchResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/switch-tenant`)
        expect(switchResponse.status()).toBe(200)

        // Verify tenant context has changed
        await page.reload()
        await page.waitForLoadState('networkidle')
        
        const contextResponse = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.AUTH}/context`)
        const contextData = await contextResponse.json()
        expect(contextData.data.currentTenant.id).toBe(secondTenant.id)
      }
    })
  })
})