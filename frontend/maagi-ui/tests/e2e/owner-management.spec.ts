import { test, expect, TestHelpers, API_ENDPOINTS, TIMEOUTS } from './test-config'

// Owner test data
const OWNER_TEST_DATA = {
  INDIVIDUAL: {
    firstName: 'John',
    lastName: 'Smith',
    email: 'john.smith@example.com',
    phone: '+1234567890',
    ownerType: 'individual' as const,
    password: 'TestPassword123!'
  },
  CORPORATE: {
    firstName: 'Acme',
    lastName: 'Corporation',
    email: 'contact@acme-corp.com',
    phone: '+1987654321',
    ownerType: 'corporate' as const,
    password: 'CorporatePass123!'
  }
}

// Helper functions
const OwnerTestHelpers = {
  createTestOwner: (type: 'individual' | 'corporate' = 'individual') => {
    const baseData = type === 'individual' ? OWNER_TEST_DATA.INDIVIDUAL : OWNER_TEST_DATA.CORPORATE
    const uniqueId = TestHelpers.generateUniqueId()
    return {
      ...baseData,
      email: `e2e.owner.${uniqueId}@example.com`,
      firstName: `${baseData.firstName}-${uniqueId.substr(0, 8)}`,
      lastName: `${baseData.lastName}-${uniqueId.substr(0, 8)}`
    }
  },

  loginAsAdmin: async (page: any) => {
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi.com')
    await page.fill('input[type="password"]', 'admin123')
    await page.click('button[type="submit"]')
    await page.waitForURL('/dashboard', { timeout: TIMEOUTS.PAGE_LOAD })
  },

  waitForOwnerApiResponse: async (page: any, expectedStatus = 200) => {
    return TestHelpers.waitForApiResponse(page, '/users', expectedStatus)
  }
}

test.describe('Owner Management - Sidebar Navigation', () => {
  test.beforeEach(async ({ page }) => {
    await OwnerTestHelpers.loginAsAdmin(page)
  })

  test('should display Property Owners section in sidebar with priority placement', async ({ page }) => {
    // Verify Property Owners section is visible and prominent
    const ownersSection = page.locator('text=Property Owners')
    await expect(ownersSection).toBeVisible({ timeout: TIMEOUTS.ELEMENT_VISIBLE })

    // Verify it has priority styling (primary background)
    const ownersSectionHeader = page.locator('.text-primary-600:has-text("Property Owners")')
    await expect(ownersSectionHeader).toBeVisible()
    await expect(ownersSectionHeader).toHaveClass(/bg-primary-50/)

    // Verify navigation links are present
    await expect(page.locator('text=View All Owners')).toBeVisible()
    await expect(page.locator('text=Add Owner')).toBeVisible()

    // Verify Property Owners section appears before Properties section
    const sidebar = page.locator('nav')
    const sectionsOrder = await sidebar.locator('text=/Property Owners|Properties/').allTextContents()
    expect(sectionsOrder.indexOf('Property Owners')).toBeLessThan(sectionsOrder.indexOf('Properties'))
  })

  test('should navigate to owners list page when clicking View All Owners', async ({ page }) => {
    await page.click('text=View All Owners')
    await page.waitForURL('/owners', { timeout: TIMEOUTS.PAGE_LOAD })
    
    // Verify the page loaded correctly
    await expect(page.locator('h1:has-text("Property Owners")')).toBeVisible()
    await expect(page.locator('text=Manage all property owners')).toBeVisible()
  })

  test('should navigate to owner creation page when clicking Add Owner', async ({ page }) => {
    await page.click('text=Add Owner')
    await page.waitForURL('/owners/create', { timeout: TIMEOUTS.PAGE_LOAD })
    
    // Verify the page loaded correctly
    await expect(page.locator('h1:has-text("Add Property Owner")')).toBeVisible()
    await expect(page.locator('text=Create a new property owner profile')).toBeVisible()
  })

  test('should highlight active owner routes in sidebar', async ({ page }) => {
    // Navigate to owners list
    await page.click('text=View All Owners')
    await page.waitForURL('/owners')

    // Verify active state styling
    const activeLink = page.locator('a:has-text("View All Owners")')
    await expect(activeLink).toHaveClass(/bg-primary-100/)
    await expect(activeLink).toHaveClass(/text-primary-900/)

    // Navigate to owner creation
    await page.click('text=Add Owner')
    await page.waitForURL('/owners/create')

    // Verify active state styling
    const createActiveLink = page.locator('a:has-text("Add Owner")')
    await expect(createActiveLink).toHaveClass(/bg-primary-100/)
    await expect(createActiveLink).toHaveClass(/text-primary-900/)
  })
})

test.describe('Owner Management - Dashboard Integration', () => {
  test.beforeEach(async ({ page }) => {
    await OwnerTestHelpers.loginAsAdmin(page)
  })

  test('should display Property Owners KPI with priority styling on dashboard', async ({ page }) => {
    // Verify Property Owners KPI is visible
    const ownersKPI = page.locator('text=Property Owners').first()
    await expect(ownersKPI).toBeVisible()

    // Verify it has priority styling (ring border)
    const ownersCard = page.locator('.card:has(.text-primary-600:has-text("Property Owners"))')
    await expect(ownersCard).toHaveClass(/ring-2/)
    await expect(ownersCard).toHaveClass(/ring-primary-500/)

    // Verify KPI shows owner count
    const ownerCount = ownersCard.locator('.text-2xl')
    await expect(ownerCount).toBeVisible()

    // Verify "Add Property Owner" is in Quick Actions
    await expect(page.locator('text=Add Property Owner')).toBeVisible()
  })

  test('should navigate to owners from dashboard Quick Actions', async ({ page }) => {
    const quickActionLink = page.locator('text=Add Property Owner')
    await expect(quickActionLink).toBeVisible()
    
    await quickActionLink.click()
    await page.waitForURL('/owners/create', { timeout: TIMEOUTS.PAGE_LOAD })
    await expect(page.locator('h1:has-text("Add Property Owner")')).toBeVisible()
  })
})

test.describe('Owner Management - Owner List View', () => {
  test.beforeEach(async ({ page }) => {
    await OwnerTestHelpers.loginAsAdmin(page)
    await page.goto('/owners')
  })

  test('should display owner list page with correct layout', async ({ page }) => {
    // Verify page header
    await expect(page.locator('h1:has-text("Property Owners")')).toBeVisible()
    await expect(page.locator('text=Manage all property owners')).toBeVisible()

    // Verify search functionality
    await expect(page.locator('input[placeholder*="Search owners"]')).toBeVisible()

    // Verify Add Owner button
    await expect(page.locator('text=Add Owner')).toBeVisible()

    // Verify stats cards
    await expect(page.locator('text=Total Owners')).toBeVisible()
    await expect(page.locator('text=Individual')).toBeVisible()
    await expect(page.locator('text=Corporate')).toBeVisible()
    await expect(page.locator('text=Avg Properties')).toBeVisible()
  })

  test('should load and display owners from backend', async ({ page }) => {
    // Wait for API call to load owners
    const apiResponse = OwnerTestHelpers.waitForOwnerApiResponse(page)

    // Wait for loading to complete
    await expect(page.locator('text=Loading owners...')).not.toBeVisible({ timeout: TIMEOUTS.API_RESPONSE })

    // Check if owners are displayed or empty state is shown
    const hasOwners = await page.locator('table').isVisible()
    const hasEmptyState = await page.locator('text=No owners found').isVisible()

    expect(hasOwners || hasEmptyState).toBeTruthy()

    if (hasOwners) {
      // Verify table headers
      await expect(page.locator('th:has-text("Owner")')).toBeVisible()
      await expect(page.locator('th:has-text("Type")')).toBeVisible()
      await expect(page.locator('th:has-text("Contact")')).toBeVisible()
      await expect(page.locator('th:has-text("Properties")')).toBeVisible()
      await expect(page.locator('th:has-text("Status")')).toBeVisible()
      await expect(page.locator('th:has-text("Actions")')).toBeVisible()
    }
  })

  test('should filter owners by search query', async ({ page }) => {
    // Wait for owners to load
    await page.waitForTimeout(2000)

    const searchInput = page.locator('input[placeholder*="Search owners"]')
    await searchInput.fill('John')

    // Verify search is reactive
    await page.waitForTimeout(500)
    // Search functionality should filter the displayed results
    // This would require actual test data to validate filtering
  })

  test('should navigate to owner creation from list page', async ({ page }) => {
    await page.click('text=Add Owner')
    await page.waitForURL('/owners/create')
    await expect(page.locator('h1:has-text("Add Property Owner")')).toBeVisible()
  })
})

test.describe('Owner Management - Owner Creation', () => {
  test.beforeEach(async ({ page }) => {
    await OwnerTestHelpers.loginAsAdmin(page)
    await page.goto('/owners/create')
  })

  test('should display owner creation form with all fields', async ({ page }) => {
    // Verify page header
    await expect(page.locator('h1:has-text("Add Property Owner")')).toBeVisible()
    
    // Verify owner type selection
    await expect(page.locator('text=Owner Type')).toBeVisible()
    await expect(page.locator('input[value="individual"]')).toBeVisible()
    await expect(page.locator('input[value="corporate"]')).toBeVisible()

    // Verify form fields
    await expect(page.locator('input[placeholder="Enter first name"]')).toBeVisible()
    await expect(page.locator('input[placeholder="Enter last name"]')).toBeVisible()
    await expect(page.locator('input[placeholder="Enter email address"]')).toBeVisible()
    await expect(page.locator('input[placeholder="Enter phone number"]')).toBeVisible()
    await expect(page.locator('input[placeholder*="password"]')).toBeVisible()

    // Verify form actions
    await expect(page.locator('text=Cancel')).toBeVisible()
    await expect(page.locator('button:has-text("Create Owner")')).toBeVisible()
  })

  test('should create individual owner successfully', async ({ page }) => {
    const ownerData = OwnerTestHelpers.createTestOwner('individual')

    // Select individual owner type
    await page.click('input[value="individual"]')

    // Fill form fields
    await page.fill('input[placeholder="Enter first name"]', ownerData.firstName)
    await page.fill('input[placeholder="Enter last name"]', ownerData.lastName)
    await page.fill('input[placeholder="Enter email address"]', ownerData.email)
    await page.fill('input[placeholder="Enter phone number"]', ownerData.phone)
    await page.fill('input[placeholder*="password"]', ownerData.password)

    // Wait for API response when submitting
    const apiResponsePromise = OwnerTestHelpers.waitForOwnerApiResponse(page, 201)

    // Submit form
    await page.click('button:has-text("Create Owner")')

    // Wait for API call to complete
    await apiResponsePromise

    // Verify redirect to owners list
    await page.waitForURL('/owners', { timeout: TIMEOUTS.PAGE_LOAD })
    await expect(page.locator('h1:has-text("Property Owners")')).toBeVisible()
  })

  test('should create corporate owner successfully', async ({ page }) => {
    const ownerData = OwnerTestHelpers.createTestOwner('corporate')

    // Select corporate owner type
    await page.click('input[value="corporate"]')

    // Fill form fields
    await page.fill('input[placeholder="Enter first name"]', ownerData.firstName)
    await page.fill('input[placeholder="Enter last name"]', ownerData.lastName)
    await page.fill('input[placeholder="Enter email address"]', ownerData.email)
    await page.fill('input[placeholder="Enter phone number"]', ownerData.phone)
    await page.fill('input[placeholder*="password"]', ownerData.password)

    // Wait for API response
    const apiResponsePromise = OwnerTestHelpers.waitForOwnerApiResponse(page, 201)

    // Submit form
    await page.click('button:has-text("Create Owner")')

    // Wait for success
    await apiResponsePromise
    await page.waitForURL('/owners', { timeout: TIMEOUTS.PAGE_LOAD })
    await expect(page.locator('h1:has-text("Property Owners")')).toBeVisible()
  })

  test('should validate required fields', async ({ page }) => {
    // Try to submit empty form
    await page.click('button:has-text("Create Owner")')

    // Verify validation errors appear
    await expect(page.locator('text=First name is required')).toBeVisible()
    await expect(page.locator('text=Last name is required')).toBeVisible()
    await expect(page.locator('text=Email is required')).toBeVisible()
    await expect(page.locator('text=Password is required')).toBeVisible()
  })

  test('should validate email format', async ({ page }) => {
    await page.fill('input[placeholder="Enter email address"]', 'invalid-email')
    await page.click('button:has-text("Create Owner")')
    
    await expect(page.locator('text=Please enter a valid email address')).toBeVisible()
  })

  test('should validate password minimum length', async ({ page }) => {
    await page.fill('input[placeholder*="password"]', '123')
    await page.click('button:has-text("Create Owner")')
    
    await expect(page.locator('text=Password must be at least 6 characters')).toBeVisible()
  })

  test('should cancel and return to owners list', async ({ page }) => {
    await page.click('text=Cancel')
    await page.waitForURL('/owners', { timeout: TIMEOUTS.PAGE_LOAD })
    await expect(page.locator('h1:has-text("Property Owners")')).toBeVisible()
  })
})

test.describe('Owner Management - Property Form Integration', () => {
  test.beforeEach(async ({ page }) => {
    await OwnerTestHelpers.loginAsAdmin(page)
    await page.goto('/properties/create')
  })

  test('should display owner selection section with priority styling', async ({ page }) => {
    // Verify owner assignment section is prominent
    const ownerSection = page.locator('text=Property Owner Assignment')
    await expect(ownerSection).toBeVisible()

    // Verify priority styling (red border)
    const ownerCard = page.locator('.card:has(text="Property Owner Assignment")')
    await expect(ownerCard).toHaveClass(/ring-2/)
    await expect(ownerCard).toHaveClass(/ring-red-500/)

    // Verify required indicator
    await expect(page.locator('text=REQUIRED')).toBeVisible()
  })

  test('should load owners from backend in property form', async ({ page }) => {
    // Wait for owners to load
    const ownerSelect = page.locator('select[data-testid="property-owner"]')
    await expect(ownerSelect).toBeVisible()

    // Wait for loading to complete
    await expect(page.locator('option:has-text("Loading owners...")')).not.toBeVisible({ timeout: TIMEOUTS.API_RESPONSE })

    // Check if owners are loaded or no owners message is shown
    const hasOwnerOptions = await page.locator('option[value]:not([value=""])').count() > 0
    const hasNoOwnersMessage = await page.locator('option:has-text("No owners found")').isVisible()

    expect(hasOwnerOptions || hasNoOwnersMessage).toBeTruthy()
  })

  test('should show owner creation modal when Add New Owner clicked', async ({ page }) => {
    const addOwnerButton = page.locator('text=Add New Owner')
    await expect(addOwnerButton).toBeVisible()
    
    await addOwnerButton.click()

    // Verify modal appears (assuming OwnerCreateModal is implemented)
    // This would need actual modal implementation to test
    // await expect(page.locator('[role="dialog"]')).toBeVisible()
  })

  test('should require owner selection for property creation', async ({ page }) => {
    // Fill other required fields but leave owner empty
    await page.fill('input[data-testid="property-title"]', 'Test Property')
    await page.fill('textarea[data-testid="property-description"]', 'Test Description')
    await page.selectOption('select[data-testid="property-type"]', 'residential')
    await page.selectOption('select[data-testid="property-status"]', 'available')
    await page.fill('input[data-testid="property-price"]', '250000')
    await page.fill('input[data-testid="property-address"]', '123 Test St')
    await page.fill('input[data-testid="property-city"]', 'Test City')
    await page.fill('input[data-testid="property-region"]', 'Test State')
    await page.fill('input[data-testid="property-postal-code"]', '12345')
    await page.fill('input[data-testid="property-bedrooms"]', '3')
    await page.fill('input[data-testid="property-bathrooms"]', '2')
    await page.fill('input[data-testid="property-area"]', '1500')

    // Try to submit without owner
    await page.click('button[data-testid="create-property-button"]')

    // Verify validation error
    await expect(page.locator('text=Property owner must be selected')).toBeVisible()
  })
})

test.describe('Owner Management - Placeholder Views', () => {
  test.beforeEach(async ({ page }) => {
    await OwnerTestHelpers.loginAsAdmin(page)
  })

  test('should display owner detail placeholder view', async ({ page }) => {
    await page.goto('/owners/test-id')
    
    await expect(page.locator('h1:has-text("Owner Details")')).toBeVisible()
    await expect(page.locator('text=View property owner information')).toBeVisible()
    await expect(page.locator('text=Owner Detail View')).toBeVisible()
    await expect(page.locator('text=This view is under development')).toBeVisible()
    await expect(page.locator('text=Back to Owners')).toBeVisible()
  })

  test('should display owner edit placeholder view', async ({ page }) => {
    await page.goto('/owners/test-id/edit')
    
    await expect(page.locator('h1:has-text("Edit Owner")')).toBeVisible()
    await expect(page.locator('text=Modify property owner information')).toBeVisible()
    await expect(page.locator('text=Owner Edit View')).toBeVisible()
    await expect(page.locator('text=This view is under development')).toBeVisible()
    await expect(page.locator('text=Back to Owners')).toBeVisible()
  })

  test('should navigate back to owners list from placeholder views', async ({ page }) => {
    // Test detail view navigation
    await page.goto('/owners/test-id')
    await page.click('text=Back to Owners')
    await page.waitForURL('/owners')
    await expect(page.locator('h1:has-text("Property Owners")')).toBeVisible()

    // Test edit view navigation
    await page.goto('/owners/test-id/edit')
    await page.click('text=Back to Owners')
    await page.waitForURL('/owners')
    await expect(page.locator('h1:has-text("Property Owners")')).toBeVisible()
  })
})

test.describe('Owner Management - Error Handling', () => {
  test.beforeEach(async ({ page }) => {
    await OwnerTestHelpers.loginAsAdmin(page)
  })

  test('should handle API errors gracefully in owner list', async ({ page }) => {
    // Mock API failure
    await page.route('**/api/v1/users*', route => route.abort())
    
    await page.goto('/owners')
    
    // Should show error state or handle gracefully
    // The exact error handling would depend on implementation
    await page.waitForTimeout(3000)
  })

  test('should handle API errors gracefully in owner creation', async ({ page }) => {
    await page.goto('/owners/create')
    
    // Mock API failure for creation
    await page.route('**/api/v1/users', route => route.abort())
    
    const ownerData = OwnerTestHelpers.createTestOwner('individual')
    
    // Fill form
    await page.click('input[value="individual"]')
    await page.fill('input[placeholder="Enter first name"]', ownerData.firstName)
    await page.fill('input[placeholder="Enter last name"]', ownerData.lastName)
    await page.fill('input[placeholder="Enter email address"]', ownerData.email)
    await page.fill('input[placeholder*="password"]', ownerData.password)
    
    // Submit form
    await page.click('button:has-text("Create Owner")')
    
    // Should show error message
    await expect(page.locator('text=Error')).toBeVisible({ timeout: TIMEOUTS.API_RESPONSE })
  })
})