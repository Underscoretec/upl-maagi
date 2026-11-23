/**
 * Payment Center E2E Tests
 *
 * Covers the three ad-hoc payment recording modals added in P6c:
 *   - Record Owner Payout
 *   - Record Vendor Payment
 *   - Record Renter Refund
 *
 * One full flow is exercised for Vendor Payment (the most representative path).
 * The other two modals follow the same pattern.
 */

import { test, expect, Page } from '@playwright/test'

// Use agency admin authentication state
test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

class PaymentCenterPage {
  constructor(private page: Page) {}

  async goto() {
    await this.page.goto('/financial/payments')
    await this.page.waitForLoadState('networkidle')
  }

  get recordOwnerPayoutBtn() {
    return this.page.locator('[data-testid="record-owner-payout-btn"]')
  }

  get recordVendorPaymentBtn() {
    return this.page.locator('[data-testid="record-vendor-payment-btn"]')
  }

  get recordRenterRefundBtn() {
    return this.page.locator('[data-testid="record-renter-refund-btn"]')
  }

  get vendorPaymentSubmitBtn() {
    return this.page.locator('[data-testid="vendor-payment-submit-btn"]')
  }

  get vendorModal() {
    return this.page.locator('[role="dialog"][aria-labelledby="vendor-payment-modal-title"]')
  }

  get successToast() {
    // Common toast patterns in MAAGI
    return this.page.locator('[role="status"], [data-testid="toast"], .toast, [class*="toast"]').first()
  }
}

test.describe('Payment Center — ad-hoc payment modals', () => {
  test('Record Vendor Payment — full happy-path flow', async ({ page }) => {
    const dashboardPage = new PaymentCenterPage(page)

    // Navigate to the financial payments page
    await dashboardPage.goto()

    // The three action buttons must be visible in the Quick Actions section
    await expect(dashboardPage.recordVendorPaymentBtn).toBeVisible()
    await expect(dashboardPage.recordOwnerPayoutBtn).toBeVisible()
    await expect(dashboardPage.recordRenterRefundBtn).toBeVisible()

    // Open the vendor payment modal
    await dashboardPage.recordVendorPaymentBtn.click()

    // Modal should appear
    const modal = dashboardPage.vendorModal
    await expect(modal).toBeVisible()

    // Wait for vendors to load (select should not be in loading state)
    await page.waitForSelector('#vendor-select', { state: 'visible', timeout: 5000 })

    // Fill the form — use first available vendor or pick by value if known
    const vendorSelect = page.locator('#vendor-select')
    const vendorOptions = vendorSelect.locator('option')
    const optionCount = await vendorOptions.count()

    if (optionCount > 1) {
      // Select the first real vendor (skip placeholder at index 0)
      const firstVendorValue = await vendorOptions.nth(1).getAttribute('value')
      if (firstVendorValue) {
        await vendorSelect.selectOption(firstVendorValue)
      }
    }

    // Fill amount
    await page.fill('#vendor-amount', '75000')

    // Fill optional reference
    await page.fill('#vendor-reference', 'INV-E2E-001')

    // Intercept the API call so we don't need a live backend
    await page.route('**/api/v1/payments/vendor', async route => {
      await route.fulfill({
        status: 201,
        contentType: 'application/json',
        body: JSON.stringify({
          success: true,
          message: 'Vendor payment recorded successfully',
          data: {
            transaction_id: 'txn-e2e-test-001',
            vendor_id: 'vendor-1',
            amount: { amount: 75000, currency: 'XOF' },
            status: 'recorded'
          }
        })
      })
    })

    // Submit
    await dashboardPage.vendorPaymentSubmitBtn.click()

    // Modal should close after success
    await expect(modal).not.toBeVisible({ timeout: 5000 })
  })

  test('Three action buttons are rendered in Quick Actions', async ({ page }) => {
    const dashboardPage = new PaymentCenterPage(page)
    await dashboardPage.goto()

    await expect(dashboardPage.recordOwnerPayoutBtn).toBeVisible()
    await expect(dashboardPage.recordVendorPaymentBtn).toBeVisible()
    await expect(dashboardPage.recordRenterRefundBtn).toBeVisible()
  })

  test('Vendor payment modal — client-side validation prevents empty submit', async ({ page }) => {
    const dashboardPage = new PaymentCenterPage(page)
    await dashboardPage.goto()

    await dashboardPage.recordVendorPaymentBtn.click()
    await expect(dashboardPage.vendorModal).toBeVisible()

    // Submit without filling anything
    await dashboardPage.vendorPaymentSubmitBtn.click()

    // Error message should appear (key rendered or translated)
    const errorText = page.locator('[role="alert"]').first()
    await expect(errorText).toBeVisible()
  })

  test('Owner payout modal opens and closes', async ({ page }) => {
    const dashboardPage = new PaymentCenterPage(page)
    await dashboardPage.goto()

    await dashboardPage.recordOwnerPayoutBtn.click()

    const ownerModal = page.locator('[role="dialog"][aria-labelledby="owner-payout-modal-title"]')
    await expect(ownerModal).toBeVisible()

    // Cancel closes modal
    await ownerModal.locator('button[type="button"]').first().click()
    await expect(ownerModal).not.toBeVisible({ timeout: 3000 })
  })

  test('Renter refund modal opens and closes', async ({ page }) => {
    const dashboardPage = new PaymentCenterPage(page)
    await dashboardPage.goto()

    await dashboardPage.recordRenterRefundBtn.click()

    const renterModal = page.locator('[role="dialog"][aria-labelledby="renter-refund-modal-title"]')
    await expect(renterModal).toBeVisible()

    // Cancel closes modal
    await renterModal.locator('button[type="button"]').first().click()
    await expect(renterModal).not.toBeVisible({ timeout: 3000 })
  })
})
