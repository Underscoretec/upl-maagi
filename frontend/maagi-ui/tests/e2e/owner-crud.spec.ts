import { test, expect, TestHelpers, API_ENDPOINTS, TIMEOUTS } from './test-config'

// Test data for owner CRUD operations
const OWNER_TEST_DATA = {
  INDIVIDUAL: {
    firstName: 'John',
    lastName: 'Doe',
    email: 'john.doe@example.com',
    phone: '+1234567890',
    ownerType: 'individual' as const,
    profession: 'Engineer',
    nationality: 'Senegalese',
    address: {
      street: '123 Test Street',
      city: 'Dakar',
      region: 'Dakar',
      postalCode: '10000',
      country: 'Senegal'
    }
  },
  CORPORATE: {
    companyName: 'Test Corporation',
    managerName: 'Jane Manager',
    email: 'contact@testcorp.com',
    phone: '+1987654321',
    ownerType: 'corporate' as const,
    address: {
      street: '456 Business Ave',
      city: 'Dakar',
      region: 'Dakar',
      postalCode: '10001',
      country: 'Senegal'
    }
  },
  UPDATE_DATA: {
    firstName: 'Updated John',
    lastName: 'Updated Doe',
    email: 'updated.john@example.com',
    phone: '+9876543210',
    status: 'inactive',
    profession: 'Senior Engineer',
    nationality: 'French'
  }
}

// Helper functions for owner CRUD operations
const OwnerCrudHelpers = {
  generateUniqueOwner: (type: 'individual' | 'corporate' = 'individual') => {
    const baseData = type === 'individual' ? OWNER_TEST_DATA.INDIVIDUAL : OWNER_TEST_DATA.CORPORATE
    const uniqueId = TestHelpers.generateUniqueId()
    
    return {
      ...baseData,
      email: `e2e.owner.${uniqueId}@example.com`,
      ...(type === 'individual' ? {
        firstName: `${baseData.firstName}-${uniqueId.substr(0, 8)}`,
        lastName: `${baseData.lastName}-${uniqueId.substr(0, 8)}`
      } : {
        companyName: `${baseData.companyName}-${uniqueId.substr(0, 8)}`,
        managerName: `${baseData.managerName}-${uniqueId.substr(0, 8)}`
      })
    }
  },

  loginAsAdmin: async (page: any) => {
    await page.goto('/login')
    await page.waitForLoadState('networkidle')
    
    await page.fill('input[data-testid="email-input"]', 'admin@maagi-demo.com')
    await page.fill('input[data-testid="password-input"]', 'admin123')
    await page.click('button[data-testid="login-button"]')
    
    await page.waitForURL(/\/dashboard/, { timeout: TIMEOUTS.PAGE_LOAD })
    await page.waitForLoadState('networkidle')
  },

  navigateToOwners: async (page: any) => {
    // Navigate to owners page through sidebar
    await page.click('[data-testid="owners-nav"]')
    await page.waitForURL(/\/owners/, { timeout: TIMEOUTS.PAGE_LOAD })
    await page.waitForLoadState('networkidle')
  },

  waitForOwnerListLoad: async (page: any) => {
    // Wait for owner list to load
    await page.waitForSelector('[data-testid="owner-list"]', { timeout: TIMEOUTS.API_CALL })
  },

  createOwnerViaUI: async (page: any, ownerData: any) => {
    // Click create owner button
    await page.click('[data-testid="create-owner-button"]')
    await page.waitForSelector('[data-testid="owner-form"]')

    // Fill in owner type
    await page.selectOption('[data-testid="owner-type-select"]', ownerData.ownerType)

    if (ownerData.ownerType === 'individual') {
      await page.fill('[data-testid="first-name-input"]', ownerData.firstName)
      await page.fill('[data-testid="last-name-input"]', ownerData.lastName)
      if (ownerData.profession) {
        await page.fill('[data-testid="profession-input"]', ownerData.profession)
      }
      if (ownerData.nationality) {
        await page.fill('[data-testid="nationality-input"]', ownerData.nationality)
      }
    } else {
      await page.fill('[data-testid="company-name-input"]', ownerData.companyName)
      await page.fill('[data-testid="manager-name-input"]', ownerData.managerName)
    }

    // Fill common fields
    await page.fill('[data-testid="email-input"]', ownerData.email)
    await page.fill('[data-testid="phone-input"]', ownerData.phone)

    // Fill address if provided
    if (ownerData.address) {
      await page.fill('[data-testid="street-input"]', ownerData.address.street)
      await page.fill('[data-testid="city-input"]', ownerData.address.city)
      await page.fill('[data-testid="region-input"]', ownerData.address.region)
      await page.fill('[data-testid="postal-code-input"]', ownerData.address.postalCode)
      await page.fill('[data-testid="country-input"]', ownerData.address.country)
    }

    // Submit form
    await page.click('[data-testid="submit-button"]')
    
    // Wait for success message or redirect
    await page.waitForSelector('[data-testid="success-message"]', { timeout: TIMEOUTS.API_CALL })
    await page.waitForURL(/\/owners/, { timeout: TIMEOUTS.PAGE_LOAD })
  },

  findOwnerInList: async (page: any, email: string) => {
    await page.waitForSelector('[data-testid="owner-list"]')
    return page.locator(`[data-testid="owner-row"][data-owner-email="${email}"]`)
  },

  viewOwnerDetails: async (page: any, email: string) => {
    const ownerRow = await OwnerCrudHelpers.findOwnerInList(page, email)
    await ownerRow.locator('[data-testid="view-owner-button"]').click()
    await page.waitForURL(/\/owners\/[^\/]+$/, { timeout: TIMEOUTS.PAGE_LOAD })
    await page.waitForLoadState('networkidle')
  },

  editOwnerViaUI: async (page: any, updateData: any) => {
    // Click edit button
    await page.click('[data-testid="edit-owner-button"]')
    await page.waitForURL(/\/owners\/[^\/]+\/edit/, { timeout: TIMEOUTS.PAGE_LOAD })
    await page.waitForLoadState('networkidle')

    // Update fields
    if (updateData.firstName) {
      await page.fill('[data-testid="first-name-input"]', updateData.firstName)
    }
    if (updateData.lastName) {
      await page.fill('[data-testid="last-name-input"]', updateData.lastName)
    }
    if (updateData.email) {
      await page.fill('[data-testid="email-input"]', updateData.email)
    }
    if (updateData.phone) {
      await page.fill('[data-testid="phone-input"]', updateData.phone)
    }
    if (updateData.status) {
      await page.selectOption('[data-testid="status-select"]', updateData.status)
    }
    if (updateData.profession) {
      await page.fill('[data-testid="profession-input"]', updateData.profession)
    }
    if (updateData.nationality) {
      await page.fill('[data-testid="nationality-input"]', updateData.nationality)
    }

    // Submit form
    await page.click('[data-testid="save-button"]')
    await page.waitForURL(/\/owners\/[^\/]+$/, { timeout: TIMEOUTS.PAGE_LOAD })
    await page.waitForLoadState('networkidle')
  },

  deleteOwnerViaUI: async (page: any, reason?: string) => {
    // Click delete button
    await page.click('[data-testid="delete-owner-button"]')
    await page.waitForSelector('[data-testid="confirmation-modal"]')

    // Fill deletion reason if provided
    if (reason) {
      await page.fill('textarea[placeholder*="reason"]', reason)
    }

    // Confirm deletion
    await page.click('[data-testid="confirm-button"]')
    await page.waitForURL(/\/owners$/, { timeout: TIMEOUTS.PAGE_LOAD })
    await page.waitForLoadState('networkidle')
  }
}

test.describe('Owner CRUD Operations', () => {
  test.beforeEach(async ({ page }) => {
    await OwnerCrudHelpers.loginAsAdmin(page)
    await OwnerCrudHelpers.navigateToOwners(page)
  })

  test('should create individual owner successfully', async ({ page }) => {
    const ownerData = OwnerCrudHelpers.generateUniqueOwner('individual')

    // Create owner via UI
    await OwnerCrudHelpers.createOwnerViaUI(page, ownerData)

    // Verify owner appears in list
    const ownerRow = await OwnerCrudHelpers.findOwnerInList(page, ownerData.email)
    await expect(ownerRow).toBeVisible()

    // Verify owner details
    await expect(ownerRow.locator('[data-testid="owner-name"]')).toContainText(`${ownerData.firstName} ${ownerData.lastName}`)
    await expect(ownerRow.locator('[data-testid="owner-email"]')).toContainText(ownerData.email)
    await expect(ownerRow.locator('[data-testid="owner-type"]')).toContainText('Individual')
  })

  test('should create corporate owner successfully', async ({ page }) => {
    const ownerData = OwnerCrudHelpers.generateUniqueOwner('corporate')

    // Create owner via UI
    await OwnerCrudHelpers.createOwnerViaUI(page, ownerData)

    // Verify owner appears in list
    const ownerRow = await OwnerCrudHelpers.findOwnerInList(page, ownerData.email)
    await expect(ownerRow).toBeVisible()

    // Verify owner details
    await expect(ownerRow.locator('[data-testid="owner-name"]')).toContainText(ownerData.companyName)
    await expect(ownerRow.locator('[data-testid="owner-email"]')).toContainText(ownerData.email)
    await expect(ownerRow.locator('[data-testid="owner-type"]')).toContainText('Corporate')
  })

  test('should view owner details', async ({ page }) => {
    const ownerData = OwnerCrudHelpers.generateUniqueOwner('individual')

    // First create an owner
    await OwnerCrudHelpers.createOwnerViaUI(page, ownerData)

    // Navigate back to list if not already there
    await OwnerCrudHelpers.navigateToOwners(page)

    // View owner details
    await OwnerCrudHelpers.viewOwnerDetails(page, ownerData.email)

    // Verify owner details page
    await expect(page.locator('[data-testid="owner-details"]')).toBeVisible()
    await expect(page.locator('h1')).toContainText('Owner Details')
    
    // Verify displayed information
    if (ownerData.ownerType === 'individual') {
      await expect(page.locator('[data-testid="owner-name"]')).toContainText(`${ownerData.firstName} ${ownerData.lastName}`)
    }
    await expect(page.locator('[data-testid="owner-email"]')).toContainText(ownerData.email)
    await expect(page.locator('[data-testid="owner-phone"]')).toContainText(ownerData.phone)

    // Verify address information if provided
    if (ownerData.address) {
      await expect(page.locator('[data-testid="owner-address"]')).toContainText(ownerData.address.street)
      await expect(page.locator('[data-testid="owner-city"]')).toContainText(ownerData.address.city)
    }

    // Verify action buttons are present
    await expect(page.locator('[data-testid="edit-owner-button"]')).toBeVisible()
    await expect(page.locator('[data-testid="delete-owner-button"]')).toBeVisible()
  })

  test('should edit owner successfully', async ({ page }) => {
    const ownerData = OwnerCrudHelpers.generateUniqueOwner('individual')
    const updateData = {
      ...OWNER_TEST_DATA.UPDATE_DATA,
      email: `updated.${ownerData.email}`
    }

    // First create an owner
    await OwnerCrudHelpers.createOwnerViaUI(page, ownerData)

    // Navigate to details page
    await OwnerCrudHelpers.navigateToOwners(page)
    await OwnerCrudHelpers.viewOwnerDetails(page, ownerData.email)

    // Edit owner
    await OwnerCrudHelpers.editOwnerViaUI(page, updateData)

    // Verify updated information is displayed
    await expect(page.locator('[data-testid="owner-name"]')).toContainText(`${updateData.firstName} ${updateData.lastName}`)
    await expect(page.locator('[data-testid="owner-email"]')).toContainText(updateData.email)
    await expect(page.locator('[data-testid="owner-phone"]')).toContainText(updateData.phone)
    
    // Verify status change
    const statusElement = page.locator('[data-testid="owner-status"]')
    await expect(statusElement).toContainText('Inactive')
  })

  test('should validate required fields on create', async ({ page }) => {
    // Click create owner button
    await page.click('[data-testid="create-owner-button"]')
    await page.waitForSelector('[data-testid="owner-form"]')

    // Select individual owner type
    await page.selectOption('[data-testid="owner-type-select"]', 'individual')

    // Try to submit without filling required fields
    await page.click('[data-testid="submit-button"]')

    // Verify validation errors appear
    await expect(page.locator('[data-testid="first-name-error"]')).toBeVisible()
    await expect(page.locator('[data-testid="last-name-error"]')).toBeVisible()
    await expect(page.locator('[data-testid="email-error"]')).toBeVisible()
  })

  test('should validate email format', async ({ page }) => {
    // Click create owner button
    await page.click('[data-testid="create-owner-button"]')
    await page.waitForSelector('[data-testid="owner-form"]')

    // Select individual owner type and fill required fields
    await page.selectOption('[data-testid="owner-type-select"]', 'individual')
    await page.fill('[data-testid="first-name-input"]', 'Test')
    await page.fill('[data-testid="last-name-input"]', 'User')
    await page.fill('[data-testid="email-input"]', 'invalid-email')

    // Try to submit with invalid email
    await page.click('[data-testid="submit-button"]')

    // Verify email validation error appears
    await expect(page.locator('[data-testid="email-error"]')).toBeVisible()
    await expect(page.locator('[data-testid="email-error"]')).toContainText('email')
  })

  test('should soft delete owner successfully', async ({ page }) => {
    const ownerData = OwnerCrudHelpers.generateUniqueOwner('individual')
    const deleteReason = 'E2E test deletion'

    // First create an owner
    await OwnerCrudHelpers.createOwnerViaUI(page, ownerData)

    // Navigate to details page
    await OwnerCrudHelpers.navigateToOwners(page)
    await OwnerCrudHelpers.viewOwnerDetails(page, ownerData.email)

    // Delete owner
    await OwnerCrudHelpers.deleteOwnerViaUI(page, deleteReason)

    // Verify we're back on the owners list page
    await expect(page.locator('[data-testid="owner-list"]')).toBeVisible()

    // Verify owner no longer appears in the active list
    const deletedOwnerRow = page.locator(`[data-testid="owner-row"][data-owner-email="${ownerData.email}"]`)
    await expect(deletedOwnerRow).not.toBeVisible()
  })

  test('should handle API errors gracefully', async ({ page }) => {
    // Intercept API calls and return error
    await page.route('**/api/v1/owners', (route) => {
      if (route.request().method() === 'POST') {
        route.fulfill({
          status: 400,
          contentType: 'application/json',
          body: JSON.stringify({
            success: false,
            message: 'Invalid owner data'
          })
        })
      } else {
        route.continue()
      }
    })

    const ownerData = OwnerCrudHelpers.generateUniqueOwner('individual')

    // Try to create owner - should show error
    await page.click('[data-testid="create-owner-button"]')
    await page.waitForSelector('[data-testid="owner-form"]')

    await page.selectOption('[data-testid="owner-type-select"]', ownerData.ownerType)
    await page.fill('[data-testid="first-name-input"]', ownerData.firstName)
    await page.fill('[data-testid="last-name-input"]', ownerData.lastName)
    await page.fill('[data-testid="email-input"]', ownerData.email)
    await page.fill('[data-testid="phone-input"]', ownerData.phone)

    await page.click('[data-testid="submit-button"]')

    // Verify error message is displayed
    await expect(page.locator('[data-testid="error-message"]')).toBeVisible()
    await expect(page.locator('[data-testid="error-message"]')).toContainText('Invalid owner data')
  })

  test('should navigate between owner views correctly', async ({ page }) => {
    const ownerData = OwnerCrudHelpers.generateUniqueOwner('individual')

    // Create owner
    await OwnerCrudHelpers.createOwnerViaUI(page, ownerData)

    // Navigate to details
    await OwnerCrudHelpers.navigateToOwners(page)
    await OwnerCrudHelpers.viewOwnerDetails(page, ownerData.email)

    // Navigate to edit
    await page.click('[data-testid="edit-owner-button"]')
    await page.waitForURL(/\/owners\/[^\/]+\/edit/)
    await expect(page.locator('h1')).toContainText('Edit Owner')

    // Cancel back to details
    await page.click('[data-testid="cancel-button"]')
    await page.waitForURL(/\/owners\/[^\/]+$/)
    await expect(page.locator('h1')).toContainText('Owner Details')

    // Back to list
    await page.click('[data-testid="back-to-list-button"]')
    await page.waitForURL(/\/owners$/)
    await expect(page.locator('[data-testid="owner-list"]')).toBeVisible()
  })
})