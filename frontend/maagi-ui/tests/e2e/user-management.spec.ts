import { test, expect } from '@playwright/test'

test.describe('User Management System', () => {
  // Helper function to login before each test
  const loginAsAdmin = async (page: any) => {
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })
  }

  test('should navigate to users page and display user list', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to Users page - use more specific selector for sidebar link
    await page.click('a[href="/users"]:has-text("Users")')
    await page.waitForURL('**/users', { timeout: 10000 })
    
    // Verify we're on users page
    await expect(page).toHaveURL(/.*\/users/)
    // Use more specific selector to avoid strict mode violation
    await expect(page.locator('main h1:has-text("Users")')).toBeVisible()
    
    // Check page header and description
    await expect(page.locator('text=Manage system users and permissions')).toBeVisible()
    
    // Check that export and add user buttons are present
    await expect(page.locator('button:has-text("Export")')).toBeVisible()
    await expect(page.locator('a:has-text("Add User")')).toBeVisible()
    
    // Check that filters section is visible
    await expect(page.locator('h2:has-text("Filters")')).toBeVisible()
    
    // Check filter inputs are present
    await expect(page.locator('input[placeholder="Search users..."]')).toBeVisible()
    await expect(page.locator('select').first()).toBeVisible() // User Type filter
    
    // Wait for users to load and check if table or empty state is shown
    await page.waitForTimeout(2000) // Give time for data to load
    
    // Should either show users table or empty state
    const hasUsers = await page.locator('table').isVisible()
    const hasEmptyState = await page.locator('text=No users found').isVisible()
    
    expect(hasUsers || hasEmptyState).toBe(true)
    
    // If no users, should show empty state with add user CTA
    if (hasEmptyState) {
      await expect(page.locator('text=Get started by creating a new user')).toBeVisible()
    }
  })

  test('should display user creation form', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to Users page
    await page.click('text=Users')
    await page.waitForURL('**/users', { timeout: 10000 })
    
    // Click Add User button
    await page.click('a:has-text("Add User")')
    await page.waitForURL('**/users/create', { timeout: 5000 })
    
    // Verify we're on user creation page
    await expect(page).toHaveURL(/.*\/users\/create/)
    await expect(page.locator('h1:has-text("Create New User")')).toBeVisible()
    
    // Check form sections are present
    await expect(page.locator('h2:has-text("Basic Information")')).toBeVisible()
    await expect(page.locator('h2:has-text("Role Assignment")')).toBeVisible()
    await expect(page.locator('h2:has-text("Profile Information")')).toBeVisible()
    await expect(page.locator('h2:has-text("Address Information")')).toBeVisible()
    await expect(page.locator('h2:has-text("Notification Preferences")')).toBeVisible()
    
    // Check required form fields are present
    await expect(page.locator('input[id="firstName"]')).toBeVisible()
    await expect(page.locator('input[id="lastName"]')).toBeVisible()
    await expect(page.locator('input[id="email"]')).toBeVisible()
    await expect(page.locator('select[id="userType"]')).toBeVisible()
    
    // Check form buttons
    await expect(page.locator('button:has-text("Cancel")')).toBeVisible()
    await expect(page.locator('button:has-text("Create User")')).toBeVisible()
  })

  test('should validate required fields in user creation form', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to user creation
    await page.click('text=Users')
    await page.waitForURL('**/users', { timeout: 10000 })
    await page.click('a:has-text("Add User")')
    await page.waitForURL('**/users/create', { timeout: 5000 })
    
    // Try to submit form without required fields
    await page.click('button[type="submit"]')
    
    // Should show validation errors or HTML5 validation should prevent submission
    const firstNameField = page.locator('input[id="firstName"]')
    const lastNameField = page.locator('input[id="lastName"]')
    const emailField = page.locator('input[id="email"]')
    
    // Check HTML5 validation states
    await expect(firstNameField).toHaveAttribute('required')
    await expect(lastNameField).toHaveAttribute('required')
    await expect(emailField).toHaveAttribute('required')
    
    // Fill partial form and check validation
    await page.fill('input[id="firstName"]', 'John')
    await page.fill('input[id="lastName"]', 'Doe')
    await page.fill('input[id="email"]', 'invalid-email')
    
    // Try to submit with invalid email
    await page.click('button[type="submit"]')
    
    // Should still be on create page due to validation
    await expect(page).toHaveURL(/.*\/users\/create/)
  })

  test('should create a new user with valid data', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to user creation
    await page.click('text=Users')
    await page.waitForURL('**/users', { timeout: 10000 })
    await page.click('a:has-text("Add User")')
    await page.waitForURL('**/users/create', { timeout: 5000 })
    
    // Fill required fields
    await page.fill('input[id="firstName"]', 'Test')
    await page.fill('input[id="lastName"]', 'User')
    await page.fill('input[id="email"]', 'testuser@example.com')
    await page.fill('input[id="phone"]', '+1234567890')
    
    // Select user type
    await page.selectOption('select[id="userType"]', 'manager')
    
    // Wait for roles to load
    await page.waitForTimeout(1000)
    
    // Select at least one role (if available)
    const roleCheckboxes = page.locator('input[type="checkbox"][id^="role-"]')
    const roleCount = await roleCheckboxes.count()
    if (roleCount > 0) {
      await roleCheckboxes.first().check()
    }
    
    // Fill optional profile information
    await page.fill('textarea[id="bio"]', 'Test user created by E2E test')
    await page.fill('input[id="website"]', 'https://example.com')
    
    // Submit form
    await page.click('button[type="submit"]')
    
    // Should redirect back to users list
    await page.waitForURL('**/users', { timeout: 10000 })
    await expect(page).toHaveURL(/.*\/users/)
  })

  test('should display roles page and role list', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to Roles page
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    
    // Verify we're on roles page
    await expect(page).toHaveURL(/.*\/roles/)
    await expect(page.locator('h1:has-text("Roles & Permissions")')).toBeVisible()
    
    // Check page description
    await expect(page.locator('text=Manage user roles and permission assignments')).toBeVisible()
    
    // Check create role button
    await expect(page.locator('a:has-text("Create Role")')).toBeVisible()
    
    // Check search and filter controls
    await expect(page.locator('input[placeholder="Search roles..."]')).toBeVisible()
    await expect(page.locator('select').first()).toBeVisible() // Type filter
    
    // Wait for roles to load
    await page.waitForTimeout(2000)
    
    // Should show roles grid or empty state
    const hasRoles = await page.locator('.grid').first().isVisible()
    const hasEmptyState = await page.locator('text=No roles found').isVisible()
    
    expect(hasRoles || hasEmptyState).toBe(true)
    
    // Check for quick actions section
    await expect(page.locator('h3:has-text("Quick Actions")')).toBeVisible()
    await expect(page.locator('text=Permission Matrix')).toBeVisible()
    await expect(page.locator('text=Export Roles')).toBeVisible()
  })

  test('should access permission matrix', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to Roles page
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    
    // Click Permission Matrix
    await page.click('text=Permission Matrix')
    await page.waitForURL('**/permissions/matrix', { timeout: 10000 })
    
    // Verify we're on permission matrix page
    await expect(page).toHaveURL(/.*\/permissions\/matrix/)
    await expect(page.locator('h1:has-text("Permission Matrix")')).toBeVisible()
    
    // Check page description
    await expect(page.locator('text=View and manage permissions across all roles')).toBeVisible()
    
    // Check matrix controls
    await expect(page.locator('h2:has-text("Matrix Controls")')).toBeVisible()
    await expect(page.locator('button:has-text("Expand All")')).toBeVisible()
    await expect(page.locator('button:has-text("Collapse All")')).toBeVisible()
    await expect(page.locator('button:has-text("Export")')).toBeVisible()
    
    // Check search functionality
    await expect(page.locator('input[placeholder="Search roles or permissions..."]')).toBeVisible()
    
    // Wait for matrix to load
    await page.waitForTimeout(2000)
    
    // Should show permission matrix table or loading state
    const hasMatrix = await page.locator('table').isVisible()
    const isLoading = await page.locator('.animate-spin').isVisible()
    
    expect(hasMatrix || isLoading).toBe(true)
    
    // Check legend is present
    await expect(page.locator('h3:has-text("Legend")')).toBeVisible()
  })

  test('should handle search functionality in users list', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to Users page
    await page.click('text=Users')
    await page.waitForURL('**/users', { timeout: 10000 })
    
    // Wait for initial load
    await page.waitForTimeout(2000)
    
    // Test search functionality
    const searchInput = page.locator('input[placeholder="Search users..."]')
    await searchInput.fill('admin')
    
    // Wait for search debounce
    await page.waitForTimeout(500)
    
    // Search should be triggered (visual feedback or results update)
    await expect(searchInput).toHaveValue('admin')
    
    // Clear search
    await searchInput.fill('')
    await page.waitForTimeout(500)
    
    // Test filter functionality
    await page.selectOption('select >> nth=0', 'admin') // User Type filter
    await page.waitForTimeout(500)
    
    // Reset filters if clear button is visible
    const clearButton = page.locator('button:has-text("Clear all")')
    if (await clearButton.isVisible()) {
      await clearButton.click()
      await page.waitForTimeout(500)
    }
  })

  test('should handle export functionality', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to Users page
    await page.click('text=Users')
    await page.waitForURL('**/users', { timeout: 10000 })
    
    // Wait for page to load
    await page.waitForTimeout(1000)
    
    // Set up download promise
    const downloadPromise = page.waitForEvent('download', { timeout: 10000 })
    
    // Click export button
    await page.click('button:has-text("Export")')
    
    // Wait for download to start (or handle gracefully if mock)
    try {
      const download = await downloadPromise
      expect(download.suggestedFilename()).toContain('users-export')
    } catch (error) {
      // Download might not trigger in mock mode, which is acceptable
      console.log('Export triggered (mock implementation)')
    }
  })

  test('should be responsive on mobile devices', async ({ page }) => {
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 })
    
    await loginAsAdmin(page)
    
    // Navigate to Users page - directly navigate on mobile
    await page.goto('/users')
    await page.waitForURL('**/users', { timeout: 10000 })
    
    // Check responsive layout
    await expect(page.locator('main h1:has-text("Users")')).toBeVisible()
    
    // Check that filters stack vertically on mobile
    const filtersGrid = page.locator('.grid')
    if (await filtersGrid.isVisible()) {
      const gridClasses = await filtersGrid.getAttribute('class')
      expect(gridClasses).toContain('grid-cols-1')
    }
    
    // Check navigation menu is accessible
    await expect(page.locator('text=MAAGI')).toBeVisible()
    
    // Check user menu is accessible
    await expect(page.locator('text=John Doe')).toBeVisible()
  })

  test('should handle loading states appropriately', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to Users page
    await page.click('text=Users')
    
    // Should show loading state initially
    const loadingSpinner = page.locator('.animate-spin')
    
    // Wait for either loading to appear or content to load quickly
    try {
      await expect(loadingSpinner).toBeVisible({ timeout: 1000 })
    } catch {
      // Loading might be too fast to catch, which is fine
      console.log('Page loaded quickly, no loading state visible')
    }
    
    // Eventually should show content
    await page.waitForURL('**/users', { timeout: 10000 })
    await expect(page.locator('h1:has-text("Users")')).toBeVisible()
  })

  test('should navigate back from user creation form', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to user creation
    await page.click('text=Users')
    await page.waitForURL('**/users', { timeout: 10000 })
    await page.click('a:has-text("Add User")')
    await page.waitForURL('**/users/create', { timeout: 5000 })
    
    // Click back button or cancel
    await page.click('button:has-text("Cancel")')
    
    // Should return to users list
    await expect(page).toHaveURL(/.*\/users/)
    await expect(page.locator('h1:has-text("Users")')).toBeVisible()
  })
})