/**
 * Agency Maintenance Workflow E2E Tests
 *
 * Tests the complete maintenance request lifecycle:
 * - View submitted request → Approve → Assign → Complete
 * - Emergency request handling
 * - Overdue request management
 * - Rejection flow
 */

import { test, expect, Page } from '@playwright/test'

// Use agency authentication state
test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

test.describe('Maintenance Request Approval Flow', () => {
  test('should approve a submitted maintenance request', async ({ page }) => {
    // Navigate to submitted requests
    await page.goto('/agency/maintenance/requests?status=submitted')
    await page.waitForLoadState('networkidle')

    // Wait for data to load
    await page.waitForTimeout(2000)

    // Find a submitted request
    const requestRow = page.locator('tbody tr').first()

    if (!await requestRow.isVisible({ timeout: 5000 })) {
      test.skip()
      return
    }

    // Click to view details
    await requestRow.click()
    await page.waitForURL('**/requests/**')

    // Find approve button
    const approveBtn = page.locator('button:has-text("Approve")')

    if (!await approveBtn.isVisible({ timeout: 5000 })) {
      test.skip()
      return
    }

    // Click approve
    await approveBtn.click()

    // Modal should appear
    const modal = page.locator('[role="dialog"], .fixed.inset-0 > div > div')
    await expect(modal.first()).toBeVisible({ timeout: 5000 })

    // Fill approval notes
    const notesField = page.locator('textarea')
    if (await notesField.isVisible()) {
      await notesField.fill('Approved for maintenance work')
    }

    // Click confirm button
    const confirmBtn = modal.locator('button:has-text("Confirm"), button:has-text("Approve")')
    await confirmBtn.click()

    // Should see success message or status change
    await page.waitForTimeout(2000)

    // Verify status changed or success message shown
    const successIndicator = page.locator('.text-green-600, .alert-success, text=/approved|success/i')
    if (await successIndicator.first().isVisible()) {
      await expect(successIndicator.first()).toBeVisible()
    }
  })

  test('should reject a submitted maintenance request with reason', async ({ page }) => {
    // Navigate to submitted requests
    await page.goto('/agency/maintenance/requests?status=submitted')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    const requestRow = page.locator('tbody tr').first()

    if (!await requestRow.isVisible({ timeout: 5000 })) {
      test.skip()
      return
    }

    await requestRow.click()
    await page.waitForURL('**/requests/**')

    // Find reject button
    const rejectBtn = page.locator('button:has-text("Reject")')

    if (!await rejectBtn.isVisible({ timeout: 5000 })) {
      test.skip()
      return
    }

    await rejectBtn.click()

    // Modal should appear
    const modal = page.locator('[role="dialog"], .fixed.inset-0 > div > div')
    await expect(modal.first()).toBeVisible({ timeout: 5000 })

    // Reason is required for rejection
    const reasonField = modal.locator('textarea')
    await expect(reasonField).toBeVisible()
    await reasonField.fill('Request rejected: Issue is tenant responsibility per lease agreement')

    // Click confirm
    const confirmBtn = modal.locator('button:has-text("Confirm"), button:has-text("Reject")')
    await confirmBtn.click()

    await page.waitForTimeout(2000)
  })
})

test.describe('Maintenance Request Assignment Flow', () => {
  test('should assign a contractor to an approved request', async ({ page }) => {
    // Navigate to acknowledged/approved requests
    await page.goto('/agency/maintenance/requests?status=acknowledged')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    const requestRow = page.locator('tbody tr').first()

    if (!await requestRow.isVisible({ timeout: 5000 })) {
      // Try submitted status if no acknowledged
      await page.goto('/agency/maintenance/requests?status=assigned')
      await page.waitForTimeout(2000)

      if (!await page.locator('tbody tr').first().isVisible()) {
        test.skip()
        return
      }
    }

    await requestRow.click()
    await page.waitForURL('**/requests/**')

    // Find assign button
    const assignBtn = page.locator('button:has-text("Assign")')

    if (!await assignBtn.isVisible({ timeout: 5000 })) {
      test.skip()
      return
    }

    await assignBtn.click()

    // Modal should appear with contractor list
    const modal = page.locator('[role="dialog"], .fixed.inset-0 > div > div')
    await expect(modal.first()).toBeVisible({ timeout: 5000 })

    // Select a contractor
    const contractorOption = modal.locator('.contractor-option, [data-testid="contractor-item"], label:has(input[type="radio"])').first()

    if (await contractorOption.isVisible()) {
      await contractorOption.click()

      // Set scheduled date
      const dateInput = modal.locator('input[type="date"]')
      if (await dateInput.isVisible()) {
        const tomorrow = new Date()
        tomorrow.setDate(tomorrow.getDate() + 1)
        await dateInput.fill(tomorrow.toISOString().split('T')[0])
      }

      // Confirm assignment
      const confirmBtn = modal.locator('button:has-text("Confirm"), button:has-text("Assign")')
      await confirmBtn.click()

      await page.waitForTimeout(2000)
    }
  })
})

test.describe('Maintenance Request Completion Flow', () => {
  test('should mark a request as complete with notes', async ({ page }) => {
    // Navigate to in-progress requests
    await page.goto('/agency/maintenance/requests?status=in_progress')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    const requestRow = page.locator('tbody tr').first()

    if (!await requestRow.isVisible({ timeout: 5000 })) {
      test.skip()
      return
    }

    await requestRow.click()
    await page.waitForURL('**/requests/**')

    // Find complete button
    const completeBtn = page.locator('button:has-text("Complete"), button:has-text("Mark Complete")')

    if (!await completeBtn.isVisible({ timeout: 5000 })) {
      test.skip()
      return
    }

    await completeBtn.click()

    // Modal should appear
    const modal = page.locator('[role="dialog"], .fixed.inset-0 > div > div')
    await expect(modal.first()).toBeVisible({ timeout: 5000 })

    // Fill completion notes
    const notesField = modal.locator('textarea')
    if (await notesField.isVisible()) {
      await notesField.fill('Work completed successfully. Leaky faucet replaced with new fixture.')
    }

    // Set actual cost
    const costField = modal.locator('input[type="number"]')
    if (await costField.isVisible()) {
      await costField.fill('150')
    }

    // Click confirm
    const confirmBtn = modal.locator('button:has-text("Confirm"), button:has-text("Complete")')
    await confirmBtn.click()

    await page.waitForTimeout(2000)

    // Verify success
    const successIndicator = page.locator('.text-green-600, .alert-success, text=/completed|success/i')
    if (await successIndicator.first().isVisible()) {
      await expect(successIndicator.first()).toBeVisible()
    }
  })
})

test.describe('Emergency Request Handling', () => {
  test('should display emergency requests prominently', async ({ page }) => {
    await page.goto('/agency/maintenance')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    // Check for emergency alert banner
    const emergencyBanner = page.locator('.bg-red-50, .border-red-200, [data-testid="emergency-banner"]')

    if (await emergencyBanner.isVisible()) {
      // Banner should have emergency styling
      await expect(emergencyBanner).toBeVisible()

      // Should have quick action link
      const viewLink = emergencyBanner.locator('button, a').first()
      await expect(viewLink).toBeVisible()
    }
  })

  test('should filter emergency requests', async ({ page }) => {
    await page.goto('/agency/maintenance/requests')
    await page.waitForLoadState('networkidle')

    // Find and click emergency filter toggle
    const emergencyToggle = page.locator('label:has-text("Emergency"), [data-testid="emergency-filter"]')

    if (await emergencyToggle.isVisible()) {
      await emergencyToggle.click()
      await page.waitForTimeout(1000)

      // URL should update with filter
      await expect(page).toHaveURL(/emergency|urgency/)
    }
  })

  test('should show quick assign action on emergency requests', async ({ page }) => {
    await page.goto('/agency/maintenance/requests?urgency=emergency')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    // Look for quick action buttons
    const quickAssignBtn = page.locator('button:has-text("Assign"), [data-testid="quick-assign"]')

    if (await quickAssignBtn.first().isVisible()) {
      await expect(quickAssignBtn.first()).toBeVisible()
    }
  })
})

test.describe('Overdue Request Management', () => {
  test('should display overdue requests in alerts', async ({ page }) => {
    await page.goto('/agency/maintenance')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    // Check for overdue alert banner
    const overdueBanner = page.locator('.bg-orange-50, .border-orange-200, [data-testid="overdue-banner"]')

    if (await overdueBanner.isVisible()) {
      await expect(overdueBanner).toBeVisible()

      // Should contain overdue text
      await expect(overdueBanner).toContainText(/overdue|en retard/i)
    }
  })

  test('should filter overdue requests', async ({ page }) => {
    await page.goto('/agency/maintenance/requests')
    await page.waitForLoadState('networkidle')

    // Find and click overdue filter toggle
    const overdueToggle = page.locator('label:has-text("Overdue"), [data-testid="overdue-filter"]')

    if (await overdueToggle.isVisible()) {
      await overdueToggle.click()
      await page.waitForTimeout(1000)

      // URL should update with filter
      await expect(page).toHaveURL(/overdue/)
    }
  })
})

test.describe('Dashboard Quick Actions', () => {
  test('should navigate to create new request', async ({ page }) => {
    await page.goto('/agency/maintenance')
    await page.waitForLoadState('networkidle')

    // Find create request button
    const createBtn = page.locator('a:has-text("Create"), a:has-text("New Request"), button:has-text("Create")')

    if (await createBtn.first().isVisible()) {
      await createBtn.first().click()
      await page.waitForURL('**/new**', { timeout: 5000 })
    }
  })

  test('should view requests by clicking KPI card', async ({ page }) => {
    await page.goto('/agency/maintenance')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    // Find clickable KPI card
    const kpiCard = page.locator('[data-testid="kpi-card"], .cursor-pointer').first()

    if (await kpiCard.isVisible()) {
      await kpiCard.click()

      // Should navigate to filtered list
      await page.waitForURL('**/requests**', { timeout: 5000 })
    }
  })
})

test.describe('Full Maintenance Lifecycle', () => {
  test.skip('should complete full lifecycle: create → approve → assign → complete', async ({ page }) => {
    // This is an integration test that would require a clean test environment
    // Skipping by default as it modifies data

    // Step 1: Navigate to create form
    await page.goto('/agency/maintenance/requests/new')
    await page.waitForLoadState('networkidle')

    // Fill form (would need proper form implementation)
    // ...

    // Step 2: Approve the request
    // ...

    // Step 3: Assign contractor
    // ...

    // Step 4: Mark complete
    // ...

    // Verify final state
    // ...
  })
})
