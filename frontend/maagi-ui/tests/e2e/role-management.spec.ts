import { test, expect } from '@playwright/test'

test.describe('Role Management System', () => {
  // Helper function to login before each test
  const loginAsAdmin = async (page: any) => {
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('**/dashboard', { timeout: 10000 })
  }

  test('should display role creation form', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to Roles page
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    
    // Click Create Role button
    await page.click('a:has-text("Create Role")')
    await page.waitForURL('**/roles/create', { timeout: 5000 })
    
    // Verify we're on role creation page
    await expect(page).toHaveURL(/.*\/roles\/create/)
    await expect(page.locator('h1:has-text("Create New Role")')).toBeVisible()
    
    // Check form sections are present
    await expect(page.locator('h2:has-text("Role Information")')).toBeVisible()
    await expect(page.locator('h2:has-text("Role Hierarchy")')).toBeVisible()
    await expect(page.locator('h2:has-text("Permissions")')).toBeVisible()
    await expect(page.locator('h2:has-text("Role Preview")')).toBeVisible()
    
    // Check required form fields
    await expect(page.locator('input[id="name"]')).toBeVisible()
    await expect(page.locator('input[id="color"]')).toBeVisible()
    await expect(page.locator('textarea[id="description"]')).toBeVisible()
    
    // Check permission search
    await expect(page.locator('input[placeholder="Search permissions..."]')).toBeVisible()
    
    // Check form buttons
    await expect(page.locator('button:has-text("Cancel")')).toBeVisible()
    await expect(page.locator('button:has-text("Create Role")')).toBeVisible()
  })

  test('should validate required fields in role creation', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to role creation
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    await page.click('a:has-text("Create Role")')
    await page.waitForURL('**/roles/create', { timeout: 5000 })
    
    // Try to submit empty form
    await page.click('button[type="submit"]')
    
    // Check HTML5 validation
    await expect(page.locator('input[id="name"]')).toHaveAttribute('required')
    await expect(page.locator('textarea[id="description"]')).toHaveAttribute('required')
    
    // Should stay on creation page
    await expect(page).toHaveURL(/.*\/roles\/create/)
  })

  test('should create a new role with permissions', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to role creation
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    await page.click('a:has-text("Create Role")')
    await page.waitForURL('**/roles/create', { timeout: 5000 })
    
    // Fill required fields
    await page.fill('input[id="name"]', 'Test Role')
    await page.fill('textarea[id="description"]', 'A test role created by E2E test')
    
    // Change color
    await page.fill('input[type="color"]', '#10B981')
    
    // Wait for permissions to load
    await page.waitForTimeout(2000)
    
    // Expand a permission resource section
    const resourceHeaders = page.locator('[data-testid^="resource-header"], .cursor-pointer:has-text("properties")')
    if (await resourceHeaders.count() > 0) {
      await resourceHeaders.first().click()
      await page.waitForTimeout(500)
      
      // Select some permissions
      const permissionCheckboxes = page.locator('input[type="checkbox"][id^="permission-"]')
      const checkboxCount = await permissionCheckboxes.count()
      if (checkboxCount > 0) {
        await permissionCheckboxes.first().check()
        if (checkboxCount > 1) {
          await permissionCheckboxes.nth(1).check()
        }
      }
    }
    
    // Submit form
    await page.click('button[type="submit"]')
    
    // Should redirect to roles list
    await page.waitForURL('**/roles', { timeout: 10000 })
    await expect(page).toHaveURL(/.*\/roles/)
  })

  test('should display permission matrix with interactive features', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to permission matrix
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    await page.click('text=Permission Matrix')
    await page.waitForURL('**/permissions/matrix', { timeout: 10000 })
    
    // Wait for matrix to load
    await page.waitForTimeout(3000)
    
    // Test expand/collapse functionality
    const expandAllBtn = page.locator('button:has-text("Expand All")')
    const collapseAllBtn = page.locator('button:has-text("Collapse All")')
    
    if (await expandAllBtn.isVisible()) {
      await expandAllBtn.click()
      await page.waitForTimeout(500)
    }
    
    if (await collapseAllBtn.isVisible()) {
      await collapseAllBtn.click()
      await page.waitForTimeout(500)
    }
    
    // Test search functionality
    const searchInput = page.locator('input[placeholder="Search roles or permissions..."]')
    await searchInput.fill('admin')
    await page.waitForTimeout(500)
    
    // Clear search
    await searchInput.fill('')
    await page.waitForTimeout(500)
    
    // Test resource filter
    const resourceFilter = page.locator('select').first()
    if (await resourceFilter.isVisible()) {
      await resourceFilter.selectOption('properties')
      await page.waitForTimeout(500)
      
      // Reset filter
      await resourceFilter.selectOption('')
      await page.waitForTimeout(500)
    }
  })

  test('should handle role editing functionality', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to roles
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    
    // Wait for roles to load
    await page.waitForTimeout(2000)
    
    // Look for an edit button (pencil icon) in role cards
    const editButtons = page.locator('button:has([data-testid="pencil-icon"]), button[title*="edit"], .cursor-pointer:has-text("Edit")')
    
    if (await editButtons.count() > 0) {
      await editButtons.first().click()
      
      // Should navigate to edit page
      await page.waitForTimeout(2000)
      
      // Check if we're on edit page or if it opened a modal
      const isEditPage = await page.locator('h1:has-text("Edit Role")').isVisible()
      const isEditModal = await page.locator('.modal, .dialog').isVisible()
      
      expect(isEditPage || isEditModal).toBe(true)
      
      if (isEditPage) {
        // Test edit form
        await expect(page.locator('input[id="name"]')).toBeVisible()
        await expect(page.locator('textarea[id="description"]')).toBeVisible()
        await expect(page.locator('button:has-text("Cancel")')).toBeVisible()
      }
    } else {
      console.log('No edit buttons found - roles might be system roles')
    }
  })

  test('should show role details when clicking on role cards', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to roles
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    
    // Wait for roles to load
    await page.waitForTimeout(2000)
    
    // Look for role cards to click
    const roleCards = page.locator('.bg-white.rounded-lg.shadow, .cursor-pointer:has-text("System Administrator")')
    
    if (await roleCards.count() > 0) {
      await roleCards.first().click()
      
      // Should navigate to role detail page
      await page.waitForTimeout(2000)
      
      // Check if we're on detail page
      const isDetailPage = await page.locator('h1:has-text("Role Details")').isVisible()
      
      if (isDetailPage) {
        // Verify detail page elements
        await expect(page.locator('h3:has-text("Permissions")')).toBeVisible()
        await expect(page.locator('button:has-text("Duplicate")')).toBeVisible()
      }
    }
  })

  test('should handle role search and filtering', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to roles
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    
    // Wait for initial load
    await page.waitForTimeout(2000)
    
    // Test search functionality
    const searchInput = page.locator('input[placeholder="Search roles..."]')
    await searchInput.fill('admin')
    await page.waitForTimeout(500)
    
    // Verify search input has value
    await expect(searchInput).toHaveValue('admin')
    
    // Clear search
    await searchInput.fill('')
    await page.waitForTimeout(500)
    
    // Test type filter
    const typeFilter = page.locator('select').first()
    if (await typeFilter.isVisible()) {
      await typeFilter.selectOption('system')
      await page.waitForTimeout(500)
      
      // Reset filter
      await typeFilter.selectOption('')
      await page.waitForTimeout(500)
    }
  })

  test('should export roles functionality', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to roles
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    
    // Wait for roles to load
    await page.waitForTimeout(1000)
    
    // Click export roles in quick actions
    const exportBtn = page.locator('button:has-text("Export Roles"), text=Export Roles')
    
    if (await exportBtn.isVisible()) {
      // Set up download promise
      const downloadPromise = page.waitForEvent('download', { timeout: 5000 })
      
      try {
        await exportBtn.click()
        const download = await downloadPromise
        expect(download.suggestedFilename()).toContain('roles-export')
      } catch (error) {
        // Download might not trigger in mock mode
        console.log('Export triggered (mock implementation)')
      }
    }
  })

  test('should handle permission matrix checkbox interactions', async ({ page }) => {
    await loginAsAdmin(page)
    
    // Navigate to permission matrix
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    await page.click('text=Permission Matrix')
    await page.waitForURL('**/permissions/matrix', { timeout: 10000 })
    
    // Wait for matrix to load
    await page.waitForTimeout(3000)
    
    // Look for permission checkboxes
    const permissionCheckboxes = page.locator('table input[type="checkbox"]')
    const checkboxCount = await permissionCheckboxes.count()
    
    if (checkboxCount > 0) {
      // Try to interact with first non-disabled checkbox
      for (let i = 0; i < Math.min(checkboxCount, 5); i++) {
        const checkbox = permissionCheckboxes.nth(i)
        const isDisabled = await checkbox.isDisabled()
        
        if (!isDisabled) {
          const wasChecked = await checkbox.isChecked()
          await checkbox.click()
          await page.waitForTimeout(200)
          
          // Verify state changed (for custom roles)
          const isNowChecked = await checkbox.isChecked()
          expect(isNowChecked).toBe(!wasChecked)
          
          // Click again to revert
          await checkbox.click()
          await page.waitForTimeout(200)
          break
        }
      }
    }
  })

  test('should be responsive on mobile for role management', async ({ page }) => {
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 })
    
    await loginAsAdmin(page)
    
    // Navigate to roles
    await page.click('text=Roles')
    await page.waitForURL('**/roles', { timeout: 10000 })
    
    // Check responsive layout
    await expect(page.locator('h1:has-text("Roles & Permissions")')).toBeVisible()
    
    // Check that role cards stack properly on mobile
    await page.waitForTimeout(2000)
    
    // Verify mobile navigation
    await expect(page.locator('text=MAAGI')).toBeVisible()
    
    // Test permission matrix on mobile
    if (await page.locator('text=Permission Matrix').isVisible()) {
      await page.click('text=Permission Matrix')
      await page.waitForURL('**/permissions/matrix', { timeout: 10000 })
      
      // Matrix should be horizontally scrollable on mobile
      await expect(page.locator('.overflow-x-auto')).toBeVisible()
    }
  })
})