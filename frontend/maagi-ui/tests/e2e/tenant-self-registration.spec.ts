import { test, expect } from '@playwright/test'

/**
 * E2E Test Suite: Tenant Self-Registration Wizard
 *
 * Tests the complete tenant onboarding flow including:
 * - Multi-step registration wizard (5 steps)
 * - Form validation across all steps
 * - Email activation code submission
 * - Step navigation and progress tracking
 *
 * @see MAAGI Unified Role-Based Architecture
 */

// Test data for registration flow
const testData = {
  organization: {
    name: 'E2E Test Real Estate Agency',
    domain: 'e2e-test-agency',
    industry: 'Real Estate',
    size: '11-50'
  },
  contact: {
    name: 'John Doe',
    email: 'john.doe@e2etest.com',
    phone: '+1 (555) 123-4567',
    country: 'United States',
    address1: '123 Test Street',
    address2: 'Suite 100',
    city: 'Test City',
    state: 'California',
    postal: '12345'
  },
  plan: 'professional',
  admin: {
    firstName: 'John',
    lastName: 'Doe',
    email: 'john.doe@e2etest.com', // Must match contact email
    password: 'SecureP@ss123!',
    confirmPassword: 'SecureP@ss123!'
  },
  activationCode: 'ACTIVATE-123456'
}

test.describe('Tenant Self-Registration Wizard', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to tenant registration page before each test
    await page.goto('/tenant/register')
    await page.waitForLoadState('networkidle')
  })

  test('should display the registration wizard with step 1', async ({ page }) => {
    // Verify page loads successfully
    await expect(page.locator('[data-testid="registration-wizard"]')).toBeVisible()

    // Verify we're on step 1
    await expect(page.locator('[data-testid="step-indicator"]')).toContainText('1')
    await expect(page.locator('[data-testid="step-title"]')).toContainText('Organization Information')

    // Verify key form fields are present
    await expect(page.locator('[data-testid="organization-name"]')).toBeVisible()
    await expect(page.locator('[data-testid="organization-domain"]')).toBeVisible()
    await expect(page.locator('[data-testid="organization-industry"]')).toBeVisible()
    await expect(page.locator('[data-testid="organization-size"]')).toBeVisible()

    // Take screenshot of initial state
    await page.screenshot({ path: 'test-results/screenshots/registration-step-1.png' })
  })

  test('should complete the full registration flow successfully', async ({ page }) => {
    // STEP 1: Organization Information
    await expect(page.locator('[data-testid="step-indicator"]')).toContainText('1')

    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)

    // Click Next to go to Step 2
    await page.click('[data-testid="btn-next"]')
    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')

    // STEP 2: Contact Details
    await expect(page.locator('[data-testid="step-title"]')).toContainText('Contact Details')

    await page.fill('[data-testid="contact-name"]', testData.contact.name)
    await page.fill('[data-testid="contact-email"]', testData.contact.email)
    await page.fill('[data-testid="contact-phone"]', testData.contact.phone)
    await page.selectOption('[data-testid="contact-country"]', testData.contact.country)
    await page.fill('[data-testid="contact-address1"]', testData.contact.address1)
    await page.fill('[data-testid="contact-address2"]', testData.contact.address2)
    await page.fill('[data-testid="contact-city"]', testData.contact.city)
    await page.fill('[data-testid="contact-state"]', testData.contact.state)
    await page.fill('[data-testid="contact-postal"]', testData.contact.postal)

    // Click Next to go to Step 3
    await page.click('[data-testid="btn-next"]')
    await page.waitForSelector('[data-testid="step-indicator"]:has-text("3")')

    // STEP 3: Plan Selection
    await expect(page.locator('[data-testid="step-title"]')).toContainText('Plan')

    // Select Professional plan
    await page.click(`[data-testid="plan-${testData.plan}"]`)
    await expect(page.locator(`[data-testid="plan-${testData.plan}"]`)).toHaveClass(/selected|active/)

    // Click Next to go to Step 4
    await page.click('[data-testid="btn-next"]')
    await page.waitForSelector('[data-testid="step-indicator"]:has-text("4")')

    // STEP 4: Admin Account Setup
    await expect(page.locator('[data-testid="step-title"]')).toContainText('Admin Account')

    await page.fill('[data-testid="admin-first-name"]', testData.admin.firstName)
    await page.fill('[data-testid="admin-last-name"]', testData.admin.lastName)
    await page.fill('[data-testid="admin-email"]', testData.admin.email)
    await page.fill('[data-testid="admin-password"]', testData.admin.password)
    await page.fill('[data-testid="admin-confirm-password"]', testData.admin.confirmPassword)

    // Accept terms and conditions
    await page.check('[data-testid="terms-checkbox"]')

    // Click Next to go to Step 5
    await page.click('[data-testid="btn-next"]')
    await page.waitForSelector('[data-testid="step-indicator"]:has-text("5")')

    // STEP 5: Review and Submit
    await expect(page.locator('[data-testid="step-title"]')).toContainText('Review')

    // Verify all entered data is displayed in review
    await expect(page.locator('[data-testid="review-org-name"]')).toContainText(testData.organization.name)
    await expect(page.locator('[data-testid="review-org-domain"]')).toContainText(testData.organization.domain)
    await expect(page.locator('[data-testid="review-contact-email"]')).toContainText(testData.contact.email)
    await expect(page.locator('[data-testid="review-plan"]')).toContainText(testData.plan)
    await expect(page.locator('[data-testid="review-admin-name"]')).toContainText(`${testData.admin.firstName} ${testData.admin.lastName}`)

    // Take screenshot of review page
    await page.screenshot({ path: 'test-results/screenshots/registration-step-5-review.png' })

    // Submit the registration
    await page.click('[data-testid="btn-submit"]')

    // Verify loading state appears
    await expect(page.locator('[data-testid="btn-submit"]')).toBeDisabled()
    await expect(page.locator('[data-testid="btn-submit"]')).toContainText(/submitting|processing/i)

    // Wait for success message
    await page.waitForSelector('[data-testid="success-message"]', { timeout: 15000 })
    await expect(page.locator('[data-testid="success-message"]')).toBeVisible()
    await expect(page.locator('[data-testid="success-message"]')).toContainText(/success|registered|created/i)

    // Take screenshot of success state
    await page.screenshot({ path: 'test-results/screenshots/registration-success.png' })
  })

  test('should submit activation code and activate account', async ({ page }) => {
    // First complete the registration flow (simplified)
    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')
    await page.fill('[data-testid="contact-name"]', testData.contact.name)
    await page.fill('[data-testid="contact-email"]', testData.contact.email)
    await page.fill('[data-testid="contact-phone"]', testData.contact.phone)
    await page.selectOption('[data-testid="contact-country"]', testData.contact.country)
    await page.fill('[data-testid="contact-address1"]', testData.contact.address1)
    await page.fill('[data-testid="contact-city"]', testData.contact.city)
    await page.fill('[data-testid="contact-state"]', testData.contact.state)
    await page.fill('[data-testid="contact-postal"]', testData.contact.postal)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("3")')
    await page.click(`[data-testid="plan-${testData.plan}"]`)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("4")')
    await page.fill('[data-testid="admin-first-name"]', testData.admin.firstName)
    await page.fill('[data-testid="admin-last-name"]', testData.admin.lastName)
    await page.fill('[data-testid="admin-email"]', testData.admin.email)
    await page.fill('[data-testid="admin-password"]', testData.admin.password)
    await page.fill('[data-testid="admin-confirm-password"]', testData.admin.confirmPassword)
    await page.check('[data-testid="terms-checkbox"]')
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("5")')
    await page.click('[data-testid="btn-submit"]')

    // Wait for success message
    await page.waitForSelector('[data-testid="success-message"]', { timeout: 15000 })

    // Activation code input should appear
    await expect(page.locator('[data-testid="activation-code-section"]')).toBeVisible()
    await expect(page.locator('[data-testid="activation-code-input"]')).toBeVisible()

    // Fill in activation code
    await page.fill('[data-testid="activation-code-input"]', testData.activationCode)

    // Click activate button
    await page.click('[data-testid="btn-activate"]')

    // Verify activation is processing
    await expect(page.locator('[data-testid="btn-activate"]')).toBeDisabled()

    // Wait for activation success
    await page.waitForSelector('[data-testid="activation-success-message"]', { timeout: 10000 })
    await expect(page.locator('[data-testid="activation-success-message"]')).toBeVisible()
    await expect(page.locator('[data-testid="activation-success-message"]')).toContainText(/activated|active|success/i)

    // Take screenshot of activation success
    await page.screenshot({ path: 'test-results/screenshots/activation-success.png' })

    // Should redirect to login or dashboard
    await page.waitForURL(/\/(login|dashboard)/, { timeout: 10000 })
  })

  test('should validate required fields in Step 1', async ({ page }) => {
    // Try to proceed without filling required fields
    await page.click('[data-testid="btn-next"]')

    // Verify validation errors appear
    await expect(page.locator('[data-testid="error-organization-name"]')).toBeVisible()
    await expect(page.locator('[data-testid="error-organization-name"]')).toContainText(/required/i)

    await expect(page.locator('[data-testid="error-organization-domain"]')).toBeVisible()
    await expect(page.locator('[data-testid="error-organization-domain"]')).toContainText(/required/i)

    // Next button should remain on Step 1
    await expect(page.locator('[data-testid="step-indicator"]')).toContainText('1')

    // Take screenshot of validation errors
    await page.screenshot({ path: 'test-results/screenshots/validation-step-1-errors.png' })
  })

  test('should validate email format in Step 2', async ({ page }) => {
    // Complete Step 1
    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')

    // Enter invalid email
    await page.fill('[data-testid="contact-email"]', 'invalid-email')
    await page.fill('[data-testid="contact-name"]', testData.contact.name)

    // Try to proceed
    await page.click('[data-testid="btn-next"]')

    // Verify email validation error
    await expect(page.locator('[data-testid="error-contact-email"]')).toBeVisible()
    await expect(page.locator('[data-testid="error-contact-email"]')).toContainText(/valid email|invalid/i)

    // Still on Step 2
    await expect(page.locator('[data-testid="step-indicator"]')).toContainText('2')

    // Take screenshot of email validation error
    await page.screenshot({ path: 'test-results/screenshots/validation-email-error.png' })
  })

  test('should validate domain name format in Step 1', async ({ page }) => {
    // Enter invalid domain (with uppercase and special characters)
    await page.fill('[data-testid="organization-domain"]', 'Invalid-Domain!')
    await page.fill('[data-testid="organization-name"]', testData.organization.name)

    // Try to proceed
    await page.click('[data-testid="btn-next"]')

    // Verify domain validation error
    await expect(page.locator('[data-testid="error-organization-domain"]')).toBeVisible()
    await expect(page.locator('[data-testid="error-organization-domain"]')).toContainText(/lowercase|alphanumeric|invalid/i)
  })

  test('should validate password strength in Step 4', async ({ page }) => {
    // Navigate to Step 4
    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')
    await page.fill('[data-testid="contact-name"]', testData.contact.name)
    await page.fill('[data-testid="contact-email"]', testData.contact.email)
    await page.fill('[data-testid="contact-phone"]', testData.contact.phone)
    await page.selectOption('[data-testid="contact-country"]', testData.contact.country)
    await page.fill('[data-testid="contact-address1"]', testData.contact.address1)
    await page.fill('[data-testid="contact-city"]', testData.contact.city)
    await page.fill('[data-testid="contact-state"]', testData.contact.state)
    await page.fill('[data-testid="contact-postal"]', testData.contact.postal)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("3")')
    await page.click(`[data-testid="plan-${testData.plan}"]`)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("4")')

    // Enter weak password
    await page.fill('[data-testid="admin-password"]', 'weak')
    await page.fill('[data-testid="admin-first-name"]', testData.admin.firstName)
    await page.fill('[data-testid="admin-last-name"]', testData.admin.lastName)
    await page.fill('[data-testid="admin-email"]', testData.admin.email)

    // Try to proceed
    await page.click('[data-testid="btn-next"]')

    // Verify password strength error
    await expect(page.locator('[data-testid="error-admin-password"]')).toBeVisible()
    await expect(page.locator('[data-testid="error-admin-password"]')).toContainText(/password.*strong|minimum.*characters|uppercase|lowercase|number|special/i)

    // Take screenshot of password validation error
    await page.screenshot({ path: 'test-results/screenshots/validation-password-error.png' })
  })

  test('should validate password confirmation matches in Step 4', async ({ page }) => {
    // Navigate to Step 4
    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')
    await page.fill('[data-testid="contact-name"]', testData.contact.name)
    await page.fill('[data-testid="contact-email"]', testData.contact.email)
    await page.fill('[data-testid="contact-phone"]', testData.contact.phone)
    await page.selectOption('[data-testid="contact-country"]', testData.contact.country)
    await page.fill('[data-testid="contact-address1"]', testData.contact.address1)
    await page.fill('[data-testid="contact-city"]', testData.contact.city)
    await page.fill('[data-testid="contact-state"]', testData.contact.state)
    await page.fill('[data-testid="contact-postal"]', testData.contact.postal)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("3")')
    await page.click(`[data-testid="plan-${testData.plan}"]`)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("4")')

    // Enter non-matching passwords
    await page.fill('[data-testid="admin-password"]', testData.admin.password)
    await page.fill('[data-testid="admin-confirm-password"]', 'DifferentPassword123!')
    await page.fill('[data-testid="admin-first-name"]', testData.admin.firstName)
    await page.fill('[data-testid="admin-last-name"]', testData.admin.lastName)
    await page.fill('[data-testid="admin-email"]', testData.admin.email)

    // Try to proceed
    await page.click('[data-testid="btn-next"]')

    // Verify password match error
    await expect(page.locator('[data-testid="error-admin-confirm-password"]')).toBeVisible()
    await expect(page.locator('[data-testid="error-admin-confirm-password"]')).toContainText(/match|same/i)
  })

  test('should validate admin email matches contact email', async ({ page }) => {
    // Navigate to Step 4
    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')
    await page.fill('[data-testid="contact-name"]', testData.contact.name)
    await page.fill('[data-testid="contact-email"]', testData.contact.email)
    await page.fill('[data-testid="contact-phone"]', testData.contact.phone)
    await page.selectOption('[data-testid="contact-country"]', testData.contact.country)
    await page.fill('[data-testid="contact-address1"]', testData.contact.address1)
    await page.fill('[data-testid="contact-city"]', testData.contact.city)
    await page.fill('[data-testid="contact-state"]', testData.contact.state)
    await page.fill('[data-testid="contact-postal"]', testData.contact.postal)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("3")')
    await page.click(`[data-testid="plan-${testData.plan}"]`)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("4")')

    // Enter different email for admin
    await page.fill('[data-testid="admin-email"]', 'different.email@example.com')
    await page.fill('[data-testid="admin-first-name"]', testData.admin.firstName)
    await page.fill('[data-testid="admin-last-name"]', testData.admin.lastName)
    await page.fill('[data-testid="admin-password"]', testData.admin.password)
    await page.fill('[data-testid="admin-confirm-password"]', testData.admin.confirmPassword)

    // Try to proceed
    await page.click('[data-testid="btn-next"]')

    // Verify admin email match error
    await expect(page.locator('[data-testid="error-admin-email"]')).toBeVisible()
    await expect(page.locator('[data-testid="error-admin-email"]')).toContainText(/match.*contact|same.*contact/i)
  })

  test('should require terms acceptance in Step 4', async ({ page }) => {
    // Navigate to Step 4
    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')
    await page.fill('[data-testid="contact-name"]', testData.contact.name)
    await page.fill('[data-testid="contact-email"]', testData.contact.email)
    await page.fill('[data-testid="contact-phone"]', testData.contact.phone)
    await page.selectOption('[data-testid="contact-country"]', testData.contact.country)
    await page.fill('[data-testid="contact-address1"]', testData.contact.address1)
    await page.fill('[data-testid="contact-city"]', testData.contact.city)
    await page.fill('[data-testid="contact-state"]', testData.contact.state)
    await page.fill('[data-testid="contact-postal"]', testData.contact.postal)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("3")')
    await page.click(`[data-testid="plan-${testData.plan}"]`)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("4")')

    // Fill all fields but don't check terms
    await page.fill('[data-testid="admin-first-name"]', testData.admin.firstName)
    await page.fill('[data-testid="admin-last-name"]', testData.admin.lastName)
    await page.fill('[data-testid="admin-email"]', testData.admin.email)
    await page.fill('[data-testid="admin-password"]', testData.admin.password)
    await page.fill('[data-testid="admin-confirm-password"]', testData.admin.confirmPassword)

    // Try to proceed without accepting terms
    await page.click('[data-testid="btn-next"]')

    // Verify terms acceptance error
    await expect(page.locator('[data-testid="error-terms-checkbox"]')).toBeVisible()
    await expect(page.locator('[data-testid="error-terms-checkbox"]')).toContainText(/accept.*terms|required/i)
  })

  test('should allow navigating back to previous steps', async ({ page }) => {
    // Navigate to Step 2
    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')

    // Click Previous button
    await page.click('[data-testid="btn-previous"]')

    // Verify we're back on Step 1
    await page.waitForSelector('[data-testid="step-indicator"]:has-text("1")')
    await expect(page.locator('[data-testid="step-title"]')).toContainText('Organization Information')

    // Verify data is preserved
    await expect(page.locator('[data-testid="organization-name"]')).toHaveValue(testData.organization.name)
    await expect(page.locator('[data-testid="organization-domain"]')).toHaveValue(testData.organization.domain)
  })

  test('should update progress stepper when navigating steps', async ({ page }) => {
    // Step 1
    await expect(page.locator('[data-testid="progress-step-1"]')).toHaveClass(/active|current/)
    await expect(page.locator('[data-testid="progress-step-2"]')).not.toHaveClass(/active|current/)

    // Navigate to Step 2
    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')

    // Verify progress stepper updated
    await expect(page.locator('[data-testid="progress-step-1"]')).toHaveClass(/completed|done/)
    await expect(page.locator('[data-testid="progress-step-2"]')).toHaveClass(/active|current/)

    // Take screenshot of progress stepper
    await page.screenshot({ path: 'test-results/screenshots/progress-stepper-step-2.png' })
  })

  test('should allow editing from review page', async ({ page }) => {
    // Navigate through all steps to review
    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')
    await page.fill('[data-testid="contact-name"]', testData.contact.name)
    await page.fill('[data-testid="contact-email"]', testData.contact.email)
    await page.fill('[data-testid="contact-phone"]', testData.contact.phone)
    await page.selectOption('[data-testid="contact-country"]', testData.contact.country)
    await page.fill('[data-testid="contact-address1"]', testData.contact.address1)
    await page.fill('[data-testid="contact-city"]', testData.contact.city)
    await page.fill('[data-testid="contact-state"]', testData.contact.state)
    await page.fill('[data-testid="contact-postal"]', testData.contact.postal)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("3")')
    await page.click(`[data-testid="plan-${testData.plan}"]`)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("4")')
    await page.fill('[data-testid="admin-first-name"]', testData.admin.firstName)
    await page.fill('[data-testid="admin-last-name"]', testData.admin.lastName)
    await page.fill('[data-testid="admin-email"]', testData.admin.email)
    await page.fill('[data-testid="admin-password"]', testData.admin.password)
    await page.fill('[data-testid="admin-confirm-password"]', testData.admin.confirmPassword)
    await page.check('[data-testid="terms-checkbox"]')
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("5")')

    // Click edit button for Step 1
    await page.click('[data-testid="edit-step-1"]')

    // Verify we're back on Step 1
    await page.waitForSelector('[data-testid="step-indicator"]:has-text("1")')
    await expect(page.locator('[data-testid="step-title"]')).toContainText('Organization Information')
  })

  test('should disable Next button when required fields are empty', async ({ page }) => {
    // Verify Next button is disabled initially
    const nextButton = page.locator('[data-testid="btn-next"]')
    await expect(nextButton).toBeDisabled()

    // Fill some but not all required fields
    await page.fill('[data-testid="organization-name"]', testData.organization.name)

    // Next button should still be disabled
    await expect(nextButton).toBeDisabled()

    // Fill all required fields
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)

    // Next button should now be enabled
    await expect(nextButton).toBeEnabled()
  })

  test('should display plan features when hovering or selecting', async ({ page }) => {
    // Navigate to Step 3
    await page.fill('[data-testid="organization-name"]', testData.organization.name)
    await page.fill('[data-testid="organization-domain"]', testData.organization.domain)
    await page.selectOption('[data-testid="organization-industry"]', testData.organization.industry)
    await page.selectOption('[data-testid="organization-size"]', testData.organization.size)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("2")')
    await page.fill('[data-testid="contact-name"]', testData.contact.name)
    await page.fill('[data-testid="contact-email"]', testData.contact.email)
    await page.fill('[data-testid="contact-phone"]', testData.contact.phone)
    await page.selectOption('[data-testid="contact-country"]', testData.contact.country)
    await page.fill('[data-testid="contact-address1"]', testData.contact.address1)
    await page.fill('[data-testid="contact-city"]', testData.contact.city)
    await page.fill('[data-testid="contact-state"]', testData.contact.state)
    await page.fill('[data-testid="contact-postal"]', testData.contact.postal)
    await page.click('[data-testid="btn-next"]')

    await page.waitForSelector('[data-testid="step-indicator"]:has-text("3")')

    // Verify plan options are visible
    await expect(page.locator('[data-testid="plan-starter"]')).toBeVisible()
    await expect(page.locator('[data-testid="plan-professional"]')).toBeVisible()
    await expect(page.locator('[data-testid="plan-enterprise"]')).toBeVisible()

    // Click Professional plan
    await page.click('[data-testid="plan-professional"]')

    // Verify plan features are visible
    await expect(page.locator('[data-testid="plan-professional-features"]')).toBeVisible()

    // Take screenshot of plan selection
    await page.screenshot({ path: 'test-results/screenshots/plan-selection.png' })
  })
})
