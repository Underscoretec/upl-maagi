import { test, expect } from '@playwright/test'

test.describe('Tenant Maintenance Request - Frontend Only', () => {
  test('should display maintenance request form correctly', async ({ page }) => {
    // Navigate directly to the maintenance request form
    await page.goto('/tenant/submit-maintenance')
    await page.waitForLoadState('networkidle')
    
    // Check main heading is visible
    await expect(page.locator('h1:has-text("Submit Maintenance Request")')).toBeVisible()
    
    // Check form sections are visible
    await expect(page.locator('text=Basic Information')).toBeVisible()
    await expect(page.locator('text=Contact & Scheduling')).toBeVisible()
    await expect(page.locator('text=Images')).toBeVisible()
    
    // Check required form fields exist
    await expect(page.locator('input[placeholder*="brief summary"]')).toBeVisible()
    await expect(page.locator('select[required]').first()).toBeVisible() // Category
    await expect(page.locator('select[required]').nth(1)).toBeVisible() // Priority
    await expect(page.locator('textarea[required]')).toBeVisible()
    
    // Check optional fields exist
    await expect(page.locator('input[placeholder*="location"]')).toBeVisible()
    await expect(page.locator('input[type="tel"]')).toBeVisible()
    await expect(page.locator('input[type="file"][multiple]')).toBeVisible()
    
    // Check action buttons
    await expect(page.locator('button[type="submit"]')).toContainText('Submit Request')
    await expect(page.locator('a:has-text("Cancel")')).toBeVisible()
  })

  test('should validate form structure and options', async ({ page }) => {
    // Navigate directly to the maintenance request form
    await page.goto('/tenant/submit-maintenance')
    await page.waitForLoadState('networkidle')
    
    // Test category dropdown has options
    const categorySelect = page.locator('select[required]').first()
    await expect(categorySelect).toBeVisible()
    
    // Check category options exist
    await expect(categorySelect.locator('option')).toHaveCount(11) // Including placeholder + 10 categories
    
    // Test priority dropdown has options  
    const prioritySelect = page.locator('select[required]').nth(1)
    await expect(prioritySelect).toBeVisible()
    
    // Check priority options exist
    await expect(prioritySelect.locator('option')).toHaveCount(5) // Including placeholder + 4 priorities
    
    // Test contact method dropdown
    const contactSelect = page.locator('select').filter({ hasText: 'Email' }).first()
    await expect(contactSelect).toBeVisible()
    
    // Test time slot checkboxes are present
    await expect(page.locator('input[type="checkbox"][value="morning"]')).toBeVisible()
    await expect(page.locator('input[type="checkbox"][value="afternoon"]')).toBeVisible()
    await expect(page.locator('input[type="checkbox"][value="evening"]')).toBeVisible()
    await expect(page.locator('input[type="checkbox"][value="weekends"]')).toBeVisible()
    await expect(page.locator('input[type="checkbox"][value="weekdays"]')).toBeVisible()
    await expect(page.locator('input[type="checkbox"][value="anytime"]')).toBeVisible()
    
    // Test permission checkbox exists
    await expect(page.locator('input[type="checkbox"]:near(:text("Permission to Enter"))')).toBeVisible()
  })

  test('should allow form field interactions', async ({ page }) => {
    // Navigate directly to the maintenance request form
    await page.goto('/tenant/submit-maintenance')
    await page.waitForLoadState('networkidle')
    
    // Fill title field
    await page.fill('input[placeholder*="brief summary"]', 'Test maintenance request')
    await expect(page.locator('input[placeholder*="brief summary"]')).toHaveValue('Test maintenance request')
    
    // Select category
    await page.selectOption('select[required]', { index: 1 })
    
    // Select priority
    await page.selectOption('select[required]:nth-of-type(2)', { index: 2 })
    
    // Fill description
    await page.fill('textarea[required]', 'This is a test description for the maintenance request.')
    await expect(page.locator('textarea[required]')).toHaveValue('This is a test description for the maintenance request.')
    
    // Fill location
    await page.fill('input[placeholder*="location"]', 'Kitchen')
    await expect(page.locator('input[placeholder*="location"]')).toHaveValue('Kitchen')
    
    // Fill phone number
    await page.fill('input[type="tel"]', '555-123-4567')
    await expect(page.locator('input[type="tel"]')).toHaveValue('555-123-4567')
    
    // Select time slots
    await page.check('input[type="checkbox"][value="morning"]')
    await page.check('input[type="checkbox"][value="weekdays"]')
    
    // Verify checkboxes are checked
    await expect(page.locator('input[type="checkbox"][value="morning"]')).toBeChecked()
    await expect(page.locator('input[type="checkbox"][value="weekdays"]')).toBeChecked()
    
    // Check permission to enter
    await page.check('input[type="checkbox"]:near(:text("Permission to Enter"))')
    await expect(page.locator('input[type="checkbox"]:near(:text("Permission to Enter"))')).toBeChecked()
  })

  test('should handle contact method changes', async ({ page }) => {
    // Navigate directly to the maintenance request form
    await page.goto('/tenant/submit-maintenance')
    await page.waitForLoadState('networkidle')
    
    // Test changing contact method
    const contactSelect = page.locator('select').filter({ hasText: 'Email' }).first()
    
    // Change to phone
    await page.selectOption(contactSelect, 'phone')
    
    // Change to text
    await page.selectOption(contactSelect, 'text')
    
    // Change back to email  
    await page.selectOption(contactSelect, 'email')
    
    // Verify we can interact with the dropdown
    await expect(contactSelect).toBeVisible()
  })
})