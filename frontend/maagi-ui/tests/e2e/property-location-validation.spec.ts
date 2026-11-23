import { test, expect } from '@playwright/test'

/**
 * E2E tests for property creation Step 1 — location validation.
 *
 * The form requires at least ONE of:
 *   1. Street address
 *   2. Cadastral reference
 *   3. GPS coordinates (lat + lng)
 *   4. Location description
 *   5. Lot/parcel + municipality
 *
 * These tests verify that options 1, 3, and 4 each independently
 * satisfy the location requirement and allow proceeding to Step 2.
 */
test.describe('Property Creation — Location Validation', () => {
  test.beforeEach(async ({ page }) => {
    // Login as agency admin (2-step login flow)
    await page.goto('/login')
    // Step 1: Enter email
    await page.fill('input[placeholder*="Email"]', 'admin@maagi-demo.com')
    await page.click('button:has-text("Continue")')
    // Step 2: Enter password
    await page.waitForSelector('input[type="password"]', { timeout: 10000 })
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    // Wait for redirect away from login page
    await page.waitForURL((url) => !url.pathname.includes('/login'), { timeout: 20000 })

    // Navigate to property creation
    await page.goto('/properties/create')
    await page.waitForLoadState('networkidle')
  })

  /**
   * Fill all required fields EXCEPT location, so we can test
   * each location option in isolation.
   */
  async function fillRequiredFieldsExceptLocation(page: import('@playwright/test').Page) {
    // Property type
    await page.selectOption('#property-type', 'house')

    // Title (min 3 chars)
    await page.fill('#property-title', 'Test Property Location')

    // Country (always required)
    await page.fill('#country', 'Senegal')

    // Area (required for single-unit)
    await page.fill('#area', '120')
  }

  /**
   * Locate the "Next" button in the wizard.
   * It may be labelled "Next", "Suivant", or similar.
   */
  function getNextButton(page: import('@playwright/test').Page) {
    return page.locator('button').filter({ hasText: /next|suivant|step 2|étape 2/i })
  }

  test('should NOT allow proceeding without any location identifier', async ({ page }) => {
    await fillRequiredFieldsExceptLocation(page)

    const nextBtn = getNextButton(page)

    // Next button should be disabled (no location provided)
    await expect(nextBtn).toBeDisabled({ timeout: 3000 })
  })

  test('should allow proceeding with street address only', async ({ page }) => {
    await fillRequiredFieldsExceptLocation(page)

    // Fill street address
    await page.fill('#street-address', '123 Main Street')
    // Trigger blur to run validation
    await page.locator('#street-address').blur()

    // Wait for validation to propagate
    await page.waitForTimeout(500)

    const nextBtn = getNextButton(page)
    await expect(nextBtn).toBeEnabled({ timeout: 3000 })
  })

  test('should allow proceeding with GPS coordinates only', async ({ page }) => {
    await fillRequiredFieldsExceptLocation(page)

    // Fill latitude and longitude
    await page.fill('#latitude', '14.6937')
    await page.fill('#longitude', '-17.4441')
    // Trigger blur to ensure validation
    await page.locator('#longitude').blur()

    // Wait for watcher-based validation to propagate
    await page.waitForTimeout(500)

    const nextBtn = getNextButton(page)
    await expect(nextBtn).toBeEnabled({ timeout: 3000 })
  })

  test('should allow proceeding with location description only', async ({ page }) => {
    await fillRequiredFieldsExceptLocation(page)

    // Fill location description
    await page.fill('#address-description', 'Near the main market, opposite the school')
    // Trigger blur to run validation
    await page.locator('#address-description').blur()

    // Wait for validation to propagate
    await page.waitForTimeout(500)

    const nextBtn = getNextButton(page)
    await expect(nextBtn).toBeEnabled({ timeout: 3000 })
  })

  test('should show location error when no location is provided', async ({ page }) => {
    await fillRequiredFieldsExceptLocation(page)

    // Click somewhere to trigger validation
    await page.locator('#property-title').click()

    // The location error box should be visible
    const errorBox = page.locator('.bg-red-50.border-red-200')
    await expect(errorBox).toBeVisible({ timeout: 3000 })
  })

  test('should clear location error after filling GPS coordinates', async ({ page }) => {
    await fillRequiredFieldsExceptLocation(page)

    // Error should initially be visible (no location)
    const errorBox = page.locator('.bg-red-50.border-red-200')
    await expect(errorBox).toBeVisible({ timeout: 3000 })

    // Fill GPS coordinates
    await page.fill('#latitude', '14.6937')
    await page.fill('#longitude', '-17.4441')
    await page.locator('#longitude').blur()

    await page.waitForTimeout(500)

    // Error should be gone
    await expect(errorBox).not.toBeVisible({ timeout: 3000 })
  })

  test('should clear location error after filling location description', async ({ page }) => {
    await fillRequiredFieldsExceptLocation(page)

    // Error should initially be visible
    const errorBox = page.locator('.bg-red-50.border-red-200')
    await expect(errorBox).toBeVisible({ timeout: 3000 })

    // Fill location description
    await page.fill('#address-description', 'Behind the mosque, next to the park')
    await page.locator('#address-description').blur()

    await page.waitForTimeout(500)

    // Error should be gone
    await expect(errorBox).not.toBeVisible({ timeout: 3000 })
  })
})
