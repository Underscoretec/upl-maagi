import { test, expect, TestHelpers, TEST_DATA, API_ENDPOINTS, TIMEOUTS } from './test-config'

test.describe('Phase 1: Properties, Users & Roles API Integration', () => {
  let createdPropertyId: string
  let createdUserId: string
  let createdRoleId: string

  test.beforeEach(async ({ page }) => {
    // Navigate to the app
    await page.goto('/')
    await page.waitForLoadState('networkidle')
  })

  test.describe('Property Management API', () => {
    test('should create a new property successfully', async ({ page }) => {
      const testProperty = TestHelpers.createTestProperty()

      // Navigate to properties page
      await page.goto('/properties/create')
      await page.waitForLoadState('networkidle')

      // Fill property form
      await page.fill('[data-testid="property-title"]', testProperty.title)
      await page.fill('[data-testid="property-description"]', testProperty.description)
      await page.selectOption('[data-testid="property-type"]', testProperty.type)
      await page.selectOption('[data-testid="property-status"]', testProperty.status)
      await page.fill('[data-testid="property-price"]', testProperty.price.toString())
      await page.fill('[data-testid="property-address"]', testProperty.address)
      await page.fill('[data-testid="property-city"]', testProperty.city)
      await page.fill('[data-testid="property-region"]', testProperty.region)
      await page.fill('[data-testid="property-postal-code"]', testProperty.postalCode)
      await page.fill('[data-testid="property-bedrooms"]', testProperty.bedrooms.toString())
      await page.fill('[data-testid="property-bathrooms"]', testProperty.bathrooms.toString())
      await page.fill('[data-testid="property-area"]', testProperty.area.toString())

      // Set features
      if (testProperty.features.hasParking) {
        await page.check('[data-testid="feature-parking"]')
      }
      if (testProperty.features.hasAirConditioning) {
        await page.check('[data-testid="feature-ac"]')
      }

      // Submit form and wait for API response
      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.PROPERTIES, 201)
      await page.click('[data-testid="create-property-button"]')
      
      const response = await responsePromise
      const responseData = await response.json()
      
      expect(response.status()).toBe(201)
      expect(responseData.data).toBeDefined()
      expect(responseData.data.title).toBe(testProperty.title)
      
      createdPropertyId = responseData.data.id
    })

    test('should retrieve property list with pagination', async ({ page }) => {
      await page.goto('/properties')
      await page.waitForLoadState('networkidle')

      // Wait for API response
      const response = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.PROPERTIES)
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(responseData.data).toBeDefined()
      expect(Array.isArray(responseData.data.properties)).toBe(true)
      expect(responseData.data.total).toBeGreaterThanOrEqual(0)
      expect(responseData.data.page).toBe(1)
      expect(responseData.data.limit).toBeGreaterThan(0)
    })

    test('should search and filter properties', async ({ page }) => {
      await page.goto('/properties')
      await page.waitForLoadState('networkidle')

      // Test search functionality
      await page.fill('[data-testid="property-search"]', 'Test')
      await page.click('[data-testid="search-button"]')

      const searchResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.PROPERTIES)
      expect(searchResponse.status()).toBe(200)

      // Test filter by type
      await page.selectOption('[data-testid="property-type-filter"]', 'residential')
      await page.click('[data-testid="apply-filters-button"]')

      const filterResponse = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.PROPERTIES)
      expect(filterResponse.status()).toBe(200)
    })

    test('should update property details', async ({ page, browserName }) => {
      test.skip(browserName === 'webkit', 'Skip on WebKit due to form submission issues')
      
      if (!createdPropertyId) {
        test.skip('No property created in previous test')
      }

      await page.goto(`/properties/${createdPropertyId}/edit`)
      await page.waitForLoadState('networkidle')

      // Update property title
      const newTitle = `Updated ${TestHelpers.generateUniqueId()}`
      await page.fill('[data-testid="property-title"]', newTitle)
      await page.fill('[data-testid="property-price"]', '275000')

      // Submit update
      const responsePromise = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.PROPERTIES}/${createdPropertyId}`)
      await page.click('[data-testid="update-property-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(responseData.data.title).toBe(newTitle)
      expect(responseData.data.price).toBe(275000)
    })
  })

  test.describe('User Management API', () => {
    test('should create a new user successfully', async ({ page }) => {
      const testUser = TestHelpers.createTestUser()

      await page.goto('/users/create')
      await page.waitForLoadState('networkidle')

      // Fill user form
      await page.fill('[data-testid="user-email"]', testUser.email)
      await page.fill('[data-testid="user-first-name"]', testUser.firstName)
      await page.fill('[data-testid="user-last-name"]', testUser.lastName)
      await page.fill('[data-testid="user-phone"]', testUser.phone)
      await page.selectOption('[data-testid="user-role"]', testUser.role)

      // Submit form
      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.USERS, 201)
      await page.click('[data-testid="create-user-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.email).toBe(testUser.email)
      expect(responseData.data.firstName).toBe(testUser.firstName)

      createdUserId = responseData.data.id
    })

    test('should retrieve user list with filtering', async ({ page }) => {
      await page.goto('/users')
      await page.waitForLoadState('networkidle')

      const response = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.USERS)
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(Array.isArray(responseData.data.users)).toBe(true)
      expect(responseData.data.total).toBeGreaterThanOrEqual(0)
    })

    test('should update user profile', async ({ page }) => {
      if (!createdUserId) {
        test.skip('No user created in previous test')
      }

      await page.goto(`/users/${createdUserId}/edit`)
      await page.waitForLoadState('networkidle')

      // Update user details
      const newFirstName = `Updated-${TestHelpers.generateUniqueId().substr(0, 8)}`
      await page.fill('[data-testid="user-first-name"]', newFirstName)
      await page.fill('[data-testid="user-phone"]', '+1987654321')

      const responsePromise = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.USERS}/${createdUserId}`)
      await page.click('[data-testid="update-user-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(responseData.data.firstName).toBe(newFirstName)
      expect(responseData.data.phone).toBe('+1987654321')
    })
  })

  test.describe('Role Management API', () => {
    test('should retrieve available roles', async ({ page }) => {
      await page.goto('/roles')
      await page.waitForLoadState('networkidle')

      const response = await TestHelpers.waitForApiResponse(page, API_ENDPOINTS.ROLES)
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(Array.isArray(responseData.data)).toBe(true)
      expect(responseData.data.length).toBeGreaterThan(0)

      // Validate role structure
      const firstRole = responseData.data[0]
      expect(firstRole.id).toBeDefined()
      expect(firstRole.name).toBeDefined()
      expect(firstRole.permissions).toBeDefined()
      expect(Array.isArray(firstRole.permissions)).toBe(true)
    })

    test('should create custom role', async ({ page }) => {
      const roleName = `E2E Custom Role ${TestHelpers.generateUniqueId()}`
      
      await page.goto('/roles/create')
      await page.waitForLoadState('networkidle')

      await page.fill('[data-testid="role-name"]', roleName)
      await page.fill('[data-testid="role-description"]', 'Custom role created by E2E tests')

      // Select some permissions
      await page.check('[data-testid="permission-properties-read"]')
      await page.check('[data-testid="permission-properties-write"]')
      await page.check('[data-testid="permission-users-read"]')

      const responsePromise = TestHelpers.waitForApiResponse(page, API_ENDPOINTS.ROLES, 201)
      await page.click('[data-testid="create-role-button"]')

      const response = await responsePromise
      const responseData = await response.json()

      expect(response.status()).toBe(201)
      expect(responseData.data.name).toBe(roleName)
      expect(responseData.data.permissions.length).toBeGreaterThan(0)

      createdRoleId = responseData.data.id
    })

    test('should assign role to user', async ({ page }) => {
      if (!createdUserId || !createdRoleId) {
        test.skip('No user or role created in previous tests')
      }

      await page.goto(`/users/${createdUserId}/roles`)
      await page.waitForLoadState('networkidle')

      // Assign role
      await page.selectOption('[data-testid="role-select"]', createdRoleId)
      
      const responsePromise = TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.USERS}/${createdUserId}/roles`)
      await page.click('[data-testid="assign-role-button"]')

      const response = await responsePromise
      expect(response.status()).toBe(200)
    })
  })

  test.describe('Property Statistics and Analytics', () => {
    test('should retrieve property statistics', async ({ page }) => {
      await page.goto('/properties/dashboard')
      await page.waitForLoadState('networkidle')

      const response = await TestHelpers.waitForApiResponse(page, `${API_ENDPOINTS.PROPERTIES}/statistics`)
      const responseData = await response.json()

      expect(response.status()).toBe(200)
      expect(responseData.data.total).toBeDefined()
      expect(responseData.data.byStatus).toBeDefined()
      expect(responseData.data.byType).toBeDefined()
      expect(responseData.data.averagePrice).toBeDefined()
    })

    test('should export property data', async ({ page }) => {
      await page.goto('/properties')
      await page.waitForLoadState('networkidle')

      // Trigger export
      await page.click('[data-testid="export-button"]')
      await page.selectOption('[data-testid="export-format"]', 'csv')
      
      const downloadPromise = page.waitForEvent('download')
      await page.click('[data-testid="confirm-export-button"]')
      
      const download = await downloadPromise
      expect(download.suggestedFilename()).toContain('properties')
      expect(download.suggestedFilename()).toContain('.csv')
    })
  })

  test.afterAll(async ({ request }) => {
    // Cleanup created test data
    if (createdPropertyId) {
      try {
        await request.delete(`${API_ENDPOINTS.PROPERTIES}/${createdPropertyId}`)
      } catch (error) {
        console.warn('Failed to cleanup test property:', error)
      }
    }

    if (createdUserId) {
      try {
        await request.delete(`${API_ENDPOINTS.USERS}/${createdUserId}`)
      } catch (error) {
        console.warn('Failed to cleanup test user:', error)
      }
    }

    if (createdRoleId) {
      try {
        await request.delete(`${API_ENDPOINTS.ROLES}/${createdRoleId}`)
      } catch (error) {
        console.warn('Failed to cleanup test role:', error)
      }
    }
  })
})