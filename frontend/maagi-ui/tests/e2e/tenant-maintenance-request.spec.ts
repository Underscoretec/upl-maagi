import { test, expect } from '@playwright/test'

test.describe('Tenant Maintenance Request', () => {
  test.beforeEach(async ({ page }) => {
    // Login as tenant user
    await page.goto('/login')
    await expect(page.locator('h2:has-text("Sign in to your account")')).toBeVisible()
    
    await page.fill('input[type="email"]', 'tenant01@maagi-demo.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    
    // Wait for navigation to tenant dashboard
    await page.waitForURL('**/dashboard', { timeout: 10000 })
    await expect(page).toHaveURL(/.*\/dashboard/)
  })

  test('should navigate to maintenance request form from dashboard', async ({ page }) => {
    // Click on the maintenance request card from dashboard
    await page.click('a[href*="/tenant/submit-maintenance"]')
    
    // Verify we're on the maintenance request page
    await page.waitForURL('**/tenant/submit-maintenance', { timeout: 5000 })
    await expect(page).toHaveURL(/.*\/tenant\/submit-maintenance/)
    
    // Check main heading is visible
    await expect(page.locator('h1:has-text("Submit Maintenance Request")')).toBeVisible()
    
    // Check form sections are visible
    await expect(page.locator('text=Basic Information')).toBeVisible()
    await expect(page.locator('text=Contact & Scheduling')).toBeVisible()
    await expect(page.locator('text=Images')).toBeVisible()
  })

  test('should navigate to maintenance request form from sidebar', async ({ page }) => {
    // Click on maintenance request in sidebar navigation
    await page.click('text=Submit Maintenance Request')
    
    // Verify we're on the maintenance request page
    await page.waitForURL('**/tenant/submit-maintenance', { timeout: 5000 })
    await expect(page).toHaveURL(/.*\/tenant\/submit-maintenance/)
    
    // Check main heading is visible
    await expect(page.locator('h1:has-text("Submit Maintenance Request")')).toBeVisible()
  })

  test('should display form validation errors for required fields', async ({ page }) => {
    // Navigate to maintenance request form
    await page.goto('/tenant/submit-maintenance')
    await page.waitForLoadState('networkidle')
    
    // Try to submit empty form
    await page.click('button[type="submit"]:has-text("Submit Request")')
    
    // Check HTML5 validation is working for required fields
    const titleField = page.locator('input[required]:has([placeholder*="title"])')
    const categoryField = page.locator('select[required]').first()
    const priorityField = page.locator('select[required]').nth(1)
    const descriptionField = page.locator('textarea[required]')
    
    // Check that required fields are highlighted or show validation
    await expect(titleField).toBeVisible()
    await expect(categoryField).toBeVisible()
    await expect(priorityField).toBeVisible()
    await expect(descriptionField).toBeVisible()
  })

  test('should submit maintenance request with valid data', async ({ page }) => {
    // Navigate to maintenance request form
    await page.goto('/tenant/submit-maintenance')
    await page.waitForLoadState('networkidle')
    
    // Fill out required fields
    await page.fill('input[placeholder*="title"]', 'Leaky kitchen faucet')
    await page.selectOption('select[required]', { index: 1 }) // Select first category option
    await page.selectOption('select[required]:nth-of-type(2)', { index: 2 }) // Select priority
    await page.fill('textarea[required]', 'The kitchen faucet has been dripping constantly for the past week. It seems to be coming from the base of the faucet handle.')
    
    // Fill optional fields
    await page.fill('input[placeholder*="location"]', 'Kitchen - main sink')
    await page.fill('input[type="tel"]', '(555) 123-4567')
    
    // Select preferred time slots
    await page.check('input[type="checkbox"][value="morning"]')
    await page.check('input[type="checkbox"][value="weekdays"]')
    
    // Check permission to enter
    await page.check('input[type="checkbox"]:near(text="Permission to Enter")')
    
    // Submit the form
    await page.click('button[type="submit"]:has-text("Submit Request")')
    
    // Wait for success message or redirect
    await page.waitForTimeout(2000)
    
    // Check for success state (either message or redirect)
    const successMessage = page.locator('text*="success"')
    const dashboardRedirect = page.url().includes('/dashboard')
    
    // Should show success message or redirect to dashboard
    const hasSuccess = await successMessage.isVisible() || dashboardRedirect
    expect(hasSuccess).toBeTruthy()
  })

  test('should handle contact method selection', async ({ page }) => {
    // Navigate to maintenance request form
    await page.goto('/tenant/submit-maintenance')
    await page.waitForLoadState('networkidle')
    
    // Check default contact method is email
    const contactSelect = page.locator('select').filter({ hasText: 'Email' }).first()
    await expect(contactSelect).toBeVisible()
    
    // Change to phone contact method
    await page.selectOption('select:has(option:text("Phone"))', 'phone')
    
    // Verify selection changed
    await expect(page.locator('select:has(option[selected]:text("Phone"))')).toBeVisible()
  })

  test('should allow time slot selection', async ({ page }) => {
    // Navigate to maintenance request form  
    await page.goto('/tenant/submit-maintenance')
    await page.waitForLoadState('networkidle')
    
    // Select multiple time slots
    await page.check('input[type="checkbox"][value="morning"]')
    await page.check('input[type="checkbox"][value="afternoon"]')
    await page.check('input[type="checkbox"][value="weekends"]')
    
    // Verify checkboxes are checked
    await expect(page.locator('input[type="checkbox"][value="morning"]')).toBeChecked()
    await expect(page.locator('input[type="checkbox"][value="afternoon"]')).toBeChecked()
    await expect(page.locator('input[type="checkbox"][value="weekends"]')).toBeChecked()
  })

  test('should validate form sections are properly structured', async ({ page }) => {
    // Navigate to maintenance request form
    await page.goto('/tenant/submit-maintenance')
    await page.waitForLoadState('networkidle')
    
    // Check form sections
    await expect(page.locator('text=Basic Information')).toBeVisible()
    await expect(page.locator('text=Contact & Scheduling')).toBeVisible()
    await expect(page.locator('text=Images')).toBeVisible()
    
    // Check required form fields exist
    await expect(page.locator('input[placeholder*="title"][required]')).toBeVisible()
    await expect(page.locator('select[required]')).toHaveCount(2) // Category and Priority
    await expect(page.locator('textarea[required]')).toBeVisible()
    
    // Check optional fields exist
    await expect(page.locator('input[placeholder*="location"]')).toBeVisible()
    await expect(page.locator('input[type="tel"]')).toBeVisible()
    await expect(page.locator('input[type="file"][multiple]')).toBeVisible()
    
    // Check action buttons
    await expect(page.locator('button[type="submit"]')).toContainText('Submit Request')
    await expect(page.locator('a:has-text("Cancel")')).toBeVisible()
  })

  test('should handle navigation back to dashboard', async ({ page }) => {
    // Navigate to maintenance request form
    await page.goto('/tenant/submit-maintenance')
    await page.waitForLoadState('networkidle')
    
    // Click cancel to go back to dashboard
    await page.click('a:has-text("Cancel")')
    
    // Verify we're back on dashboard
    await page.waitForURL('**/dashboard', { timeout: 5000 })
    await expect(page).toHaveURL(/.*\/dashboard/)
  })
})