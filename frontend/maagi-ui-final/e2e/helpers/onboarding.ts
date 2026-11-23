import { Page, expect } from '@playwright/test'

/**
 * Navigate to the next step in an onboarding flow
 */
export async function goToNextStep(page: Page) {
  const nextButton = page.locator('button:has-text("Next"), button:has-text("Continue")')
  await expect(nextButton).toBeEnabled()
  await nextButton.click()
  await page.waitForTimeout(500) // Wait for transition
}

/**
 * Navigate to the previous step in an onboarding flow
 */
export async function goToPreviousStep(page: Page) {
  const backButton = page.locator('button:has-text("Back"), button:has-text("Previous")')
  await expect(backButton).toBeEnabled()
  await backButton.click()
  await page.waitForTimeout(500) // Wait for transition
}

/**
 * Fill a form input field by placeholder or label
 */
export async function fillInput(
  page: Page,
  field: string,
  value: string,
  options?: { byPlaceholder?: boolean; byLabel?: boolean }
) {
  if (options?.byPlaceholder) {
    await page.fill(`input[placeholder*="${field}" i]`, value)
  } else if (options?.byLabel) {
    const label = page.locator(`label:has-text("${field}")`)
    const input = label.locator('..').locator('input')
    await input.fill(value)
  } else {
    // Try by placeholder first, then by id/name
    const placeholderInput = page.locator(`input[placeholder*="${field}" i]`)
    const idInput = page.locator(`input[id*="${field}" i], input[name*="${field}" i]`)
    
    if (await placeholderInput.count() > 0) {
      await placeholderInput.first().fill(value)
    } else if (await idInput.count() > 0) {
      await idInput.first().fill(value)
    } else {
      throw new Error(`Could not find input field: ${field}`)
    }
  }
}

/**
 * Check if a toast message is visible with specific text
 */
export async function expectToast(
  page: Page,
  message: string,
  type: 'success' | 'error' | 'info' | 'warning' = 'success'
) {
  // Wait for toast to appear
  await page.waitForTimeout(500)
  
  // Look for toast container (adjust selector based on your toast implementation)
  const toast = page.locator(`[role="alert"], .toast, [class*="toast"]`).filter({
    hasText: message,
  })
  
  await expect(toast.first()).toBeVisible({ timeout: 5000 })
  
  // Check toast type if possible
  if (type === 'error') {
    await expect(toast.first()).toHaveClass(/error|danger|red/i)
  } else if (type === 'success') {
    await expect(toast.first()).toHaveClass(/success|green|teal/i)
  }
}

/**
 * Check if an icon is present in a step header
 */
export async function expectStepIcon(page: Page, stepNumber: number) {
  const stepHeader = page.locator(`div:has(h2):nth-of-type(${stepNumber})`)
  const icon = stepHeader.locator('svg, [class*="icon"]')
  await expect(icon.first()).toBeVisible()
}

/**
 * Check if placeholders are visible on inputs
 */
export async function expectPlaceholders(page: Page, fields: string[]) {
  for (const field of fields) {
    const input = page.locator(`input[placeholder*="${field}" i]`)
    await expect(input.first()).toBeVisible()
    const placeholder = await input.first().getAttribute('placeholder')
    expect(placeholder).toBeTruthy()
  }
}

/**
 * Submit the onboarding form
 */
export async function submitOnboardingForm(page: Page) {
  const submitButton = page.locator('button:has-text("Submit"), button:has-text("Create"), button:has-text("Save")')
  await expect(submitButton).toBeEnabled()
  await submitButton.click()
  await page.waitForTimeout(1000) // Wait for submission
}

/**
 * Wait for API response and check network request
 */
export async function waitForApiResponse(
  page: Page,
  endpoint: string,
  method: 'GET' | 'POST' | 'PUT' | 'DELETE' = 'POST'
) {
  const responsePromise = page.waitForResponse(
    (response) => response.url().includes(endpoint) && response.request().method() === method,
    { timeout: 10000 }
  )
  
  const response = await responsePromise
  return response
}

/**
 * Check API response status and body
 */
export async function expectApiResponse(
  page: Page,
  endpoint: string,
  expectedStatus: number,
  expectedBody?: Record<string, unknown>
) {
  const response = await waitForApiResponse(page, endpoint)
  
  expect(response.status()).toBe(expectedStatus)
  
  if (expectedBody) {
    const body = await response.json()
    for (const [key, value] of Object.entries(expectedBody)) {
      expect(body).toHaveProperty(key, value)
    }
  }
  
  return response
}

/**
 * Fill renter onboarding form with test data
 */
export async function fillRenterOnboardingForm(page: Page, data: {
  firstName: string
  lastName: string
  email: string
  phone: string
  street?: string
  city?: string
  country?: string
}) {
  // Step 1: Renter Type & Property
  await page.click('button:has-text("Existing Renter"), button:has-text("Prospective Renter")')
  await goToNextStep(page)
  
  // Step 2: Personal Information
  await fillInput(page, 'first', data.firstName)
  await fillInput(page, 'last', data.lastName)
  await fillInput(page, 'email', data.email)
  await fillInput(page, 'phone', data.phone)
  await goToNextStep(page)
  
  // Step 3: Address
  if (data.street) await fillInput(page, 'street', data.street)
  if (data.city) await fillInput(page, 'city', data.city)
  if (data.country) await fillInput(page, 'country', data.country)
  await goToNextStep(page)
  
  // Continue through remaining steps with minimal data
  // (Employment, Emergency Contact, Preferences, Review)
  for (let i = 0; i < 3; i++) {
    await goToNextStep(page)
    await page.waitForTimeout(300)
  }
}

/**
 * Fill owner onboarding form with test data
 */
export async function fillOwnerOnboardingForm(page: Page, data: {
  ownerType: 'individual' | 'company' | 'trust' | 'partnership'
  firstName?: string
  lastName?: string
  companyName?: string
  email: string
  phone: string
}) {
  // Step 1: Owner Type
  await page.click(`button:has-text("${data.ownerType}")`)
  await goToNextStep(page)
  
  // Step 2: Basic Information
  if (data.ownerType === 'individual') {
    if (data.firstName) await fillInput(page, 'first', data.firstName)
    if (data.lastName) await fillInput(page, 'last', data.lastName)
  } else {
    if (data.companyName) await fillInput(page, 'company', data.companyName)
  }
  await fillInput(page, 'email', data.email)
  await fillInput(page, 'phone', data.phone)
  await goToNextStep(page)
  
  // Continue through remaining steps
  for (let i = 0; i < 4; i++) {
    await goToNextStep(page)
    await page.waitForTimeout(300)
  }
}

/**
 * Fill property creation form with test data
 */
export async function fillPropertyCreationForm(page: Page, data: {
  title: string
  listingType: 'sale' | 'rent'
  propertyType: string
  bedrooms: string
  bathrooms: string
  price: string
}) {
  // Step 1: Property Details
  await page.click(`button:has-text("${data.listingType === 'sale' ? 'Sale' : 'Rent'}")`)
  await fillInput(page, 'property', data.title)
  // Select property type, bedrooms, bathrooms, price
  await goToNextStep(page)
  
  // Continue through remaining steps
  for (let i = 0; i < 4; i++) {
    await goToNextStep(page)
    await page.waitForTimeout(300)
  }
}

