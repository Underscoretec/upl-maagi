import { test, expect } from '@playwright/test'

test.describe('Owner Management', () => {
  test.beforeEach(async ({ page }) => {
    // For testing purposes, we'll mock authentication or navigate directly
    // In a real scenario, you'd want proper login flow
    await page.goto('/owners')
    
    // Wait for the page to load
    await page.waitForLoadState('networkidle')
    
    // If we're redirected to login, handle it
    if (page.url().includes('/login')) {
      // Try to login with generic selectors
      const emailInput = page.locator('input[type="email"], input[name="email"], #email')
      const passwordInput = page.locator('input[type="password"], input[name="password"], #password')
      const loginButton = page.locator('button[type="submit"], button:has-text("Login"), button:has-text("Sign in")')
      
      if (await emailInput.count() > 0) {
        await emailInput.fill('admin@maagi-demo.com')
        await passwordInput.fill('admin123')
        await loginButton.click()
        
        // Wait for navigation after login
        await page.waitForURL('/dashboard', { timeout: 10000 }).catch(() => {
          // If we don't reach dashboard, try to navigate to owners directly
          return page.goto('/owners')
        })
        
        // Navigate to owners page if we're on dashboard
        if (page.url().includes('/dashboard')) {
          await page.click('text=View All Owners').catch(() => {
            // If "View All Owners" doesn't exist, navigate directly
            return page.goto('/owners')
          })
        }
      }
    }
    
    // Ensure we're on the owners page
    if (!page.url().includes('/owners')) {
      await page.goto('/owners')
    }
    
    await page.waitForLoadState('networkidle')
  })

  test.describe('Individual Owner Creation', () => {
    test('should create individual owner successfully', async ({ page }) => {
      // Click Add Owner button
      await page.click('[data-testid="add-owner-button"]')
      await expect(page).toHaveURL('/owners/create')
      
      // Verify page title
      await expect(page.locator('h1')).toContainText('Add Property Owner')
      
      // Select Individual owner type (should be default)
      await expect(page.locator('[data-testid="individual-radio"]')).toBeChecked()
      
      // Fill individual owner form
      await page.fill('#firstName', 'John')
      await page.fill('#lastName', 'Doe')
      await page.fill('#email', `john.doe.${Date.now()}@example.com`)
      await page.fill('#phone', '+1234567890')
      
      // Verify invitation checkbox is checked by default
      await expect(page.locator('input[type="checkbox"]')).toBeChecked()
      
      // Submit form
      await page.click('[data-testid="create-owner-button"]')
      
      // Should redirect to owners list
      await expect(page).toHaveURL('/owners')
      
      // Verify success (owner should appear in the list)
      await expect(page.locator('text=John Doe')).toBeVisible()
      
      // Verify owner type badge shows "Individual"
      await expect(page.locator('text=Individual').first()).toBeVisible()
    })
    
    test('should validate required fields for individual owner', async ({ page }) => {
      await page.click('[data-testid="add-owner-button"]')
      await expect(page).toHaveURL('/owners/create')
      
      // Select individual type and try to submit without filling required fields
      await page.click('[data-testid="individual-radio"]')
      await page.click('[data-testid="create-owner-button"]')
      
      // Should show validation errors
      await expect(page.locator('text=First name is required')).toBeVisible()
      await expect(page.locator('text=Last name is required')).toBeVisible()
      await expect(page.locator('text=Email is required')).toBeVisible()
    })
    
    test('should validate email format for individual owner', async ({ page }) => {
      await page.click('[data-testid="add-owner-button"]')
      
      // Fill form with invalid email
      await page.fill('#firstName', 'John')
      await page.fill('#lastName', 'Doe')
      await page.fill('#email', 'invalid-email')
      
      await page.click('[data-testid="create-owner-button"]')
      
      // Should show email validation error
      await expect(page.locator('text=Please enter a valid email address')).toBeVisible()
    })
  })

  test.describe('Corporate Owner Creation', () => {
    test('should create corporate owner successfully', async ({ page }) => {
      await page.click('[data-testid="add-owner-button"]')
      await expect(page).toHaveURL('/owners/create')
      
      // Select Corporate owner type
      await page.click('[data-testid="corporate-radio"]')
      
      // Verify form fields changed to corporate fields
      await expect(page.locator('#companyName')).toBeVisible()
      await expect(page.locator('#managerName')).toBeVisible()
      await expect(page.locator('#firstName')).not.toBeVisible()
      await expect(page.locator('#lastName')).not.toBeVisible()
      
      // Fill corporate owner form
      await page.fill('#companyName', 'Acme Corporation')
      await page.fill('#managerName', 'Jane Smith')
      await page.fill('#email', `acme.corp.${Date.now()}@example.com`)
      await page.fill('#phone', '+0987654321')
      
      // Submit form
      await page.click('[data-testid="create-owner-button"]')
      
      // Should redirect to owners list
      await expect(page).toHaveURL('/owners')
      
      // Verify success (company should appear in the list)
      await expect(page.locator('text=Acme Corporation')).toBeVisible()
      
      // Verify owner type badge shows "Corporate"
      await expect(page.locator('text=Corporate').first()).toBeVisible()
    })
    
    test('should validate required fields for corporate owner', async ({ page }) => {
      await page.click('[data-testid="add-owner-button"]')
      
      // Select corporate type and try to submit without filling required fields
      await page.click('[data-testid="corporate-radio"]')
      await page.click('[data-testid="create-owner-button"]')
      
      // Should show validation errors for corporate fields
      await expect(page.locator('text=Company name is required')).toBeVisible()
      await expect(page.locator('text=Manager name is required')).toBeVisible()
      await expect(page.locator('text=Email is required')).toBeVisible()
    })
    
    test('should show correct initials for corporate owner', async ({ page }) => {
      await page.click('[data-testid="add-owner-button"]')
      await page.click('input[value="corporate"]')
      
      // Create a corporate owner with multi-word company name
      await page.fill('#companyName', 'Tech Solutions Inc')
      await page.fill('#managerName', 'Bob Johnson')
      await page.fill('#email', `tech.solutions.${Date.now()}@example.com`)
      
      await page.click('[data-testid="create-owner-button"]')
      await expect(page).toHaveURL('/owners')
      
      // The initials should be "TS" for "Tech Solutions"
      await expect(page.locator('text=TS').first()).toBeVisible()
    })
  })

  test.describe('Owner Type Switching', () => {
    test('should switch between individual and corporate forms correctly', async ({ page }) => {
      await page.click('[data-testid="add-owner-button"]')
      
      // Start with individual (default)
      await expect(page.locator('#firstName')).toBeVisible()
      await expect(page.locator('#lastName')).toBeVisible()
      await expect(page.locator('#companyName')).not.toBeVisible()
      await expect(page.locator('#managerName')).not.toBeVisible()
      
      // Switch to corporate
      await page.click('input[value="corporate"]')
      
      await expect(page.locator('#companyName')).toBeVisible()
      await expect(page.locator('#managerName')).toBeVisible()
      await expect(page.locator('#firstName')).not.toBeVisible()
      await expect(page.locator('#lastName')).not.toBeVisible()
      
      // Switch back to individual
      await page.click('input[value="individual"]')
      
      await expect(page.locator('#firstName')).toBeVisible()
      await expect(page.locator('#lastName')).toBeVisible()
      await expect(page.locator('#companyName')).not.toBeVisible()
      await expect(page.locator('#managerName')).not.toBeVisible()
    })
  })

  test.describe('Owner List Display', () => {
    test('should display owner information correctly in the list', async ({ page }) => {
      // Verify the owners list page elements
      await expect(page.locator('h1')).toContainText('Property Owners')
      await expect(page.locator('text=Manage all property owners')).toBeVisible()
      
      // Verify stats cards are present
      await expect(page.locator('text=Total Owners')).toBeVisible()
      await expect(page.locator('text=Individual')).toBeVisible()
      await expect(page.locator('text=Corporate')).toBeVisible()
      
      // Verify table headers
      await expect(page.locator('text=Owner')).toBeVisible()
      await expect(page.locator('text=Type')).toBeVisible()
      await expect(page.locator('text=Contact')).toBeVisible()
      await expect(page.locator('text=Status')).toBeVisible()
    })
    
    test('should search owners by name and email', async ({ page }) => {
      // Verify search functionality exists
      await expect(page.locator('input[placeholder*="Search owners"]')).toBeVisible()
      
      // If there are existing owners, test search
      const ownerRows = page.locator('tbody tr')
      const ownerCount = await ownerRows.count()
      
      if (ownerCount > 0) {
        // Get the first owner's name or email from the table
        const firstOwnerText = await page.locator('tbody tr:first-child').textContent()
        
        if (firstOwnerText) {
          // Extract searchable text (email is always present)
          const emailMatch = firstOwnerText.match(/[\\w.-]+@[\\w.-]+\\.[\\w.-]+/)
          if (emailMatch) {
            const searchTerm = emailMatch[0].substring(0, 5) // Use first 5 chars of email
            
            // Perform search
            await page.fill('input[placeholder*="Search owners"]', searchTerm)
            
            // Wait a bit for the search to filter
            await page.waitForTimeout(500)
            
            // Should show filtered results
            const filteredRows = await page.locator('tbody tr').count()
            expect(filteredRows).toBeGreaterThan(0)
          }
        }
      }
    })
  })

  test.describe('Owner Actions', () => {
    test('should have view and edit actions for each owner', async ({ page }) => {
      const ownerRows = page.locator('tbody tr')
      const ownerCount = await ownerRows.count()
      
      if (ownerCount > 0) {
        // Check that the first owner has action buttons
        const firstRow = page.locator('tbody tr:first-child')
        
        // Should have view action (eye icon)
        await expect(firstRow.locator('[data-testid="view-owner"], svg')).toBeVisible()
        
        // Should have edit action (pencil icon)  
        await expect(firstRow.locator('[data-testid="edit-owner"], svg')).toBeVisible()
      }
    })
  })

  test.describe('Modern UX Features', () => {
    test('should show modern invitation UI instead of password field', async ({ page }) => {
      await page.click('[data-testid="add-owner-button"]')
      
      // Should not have password field
      await expect(page.locator('#password')).not.toBeVisible()
      await expect(page.locator('text=Initial Password')).not.toBeVisible()
      
      // Should have modern invitation section
      await expect(page.locator('text=Account Setup')).toBeVisible()
      await expect(page.locator('text=A secure temporary password will be generated automatically')).toBeVisible()
      await expect(page.locator('text=Send invitation email immediately')).toBeVisible()
      
      // Invitation checkbox should be checked by default
      await expect(page.locator('input[type="checkbox"]')).toBeChecked()
    })
    
    test('should allow unchecking invitation email option', async ({ page }) => {
      await page.click('[data-testid="add-owner-button"]')
      
      // Uncheck the invitation option
      await page.click('input[type="checkbox"]')
      await expect(page.locator('input[type="checkbox"]')).not.toBeChecked()
      
      // Re-check it
      await page.click('input[type="checkbox"]')
      await expect(page.locator('input[type="checkbox"]')).toBeChecked()
    })
  })
})