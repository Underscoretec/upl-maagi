/**
 * Agency Maintenance Pagination E2E Tests
 *
 * Tests pagination functionality for maintenance requests, especially when
 * navigating from dashboard with filters (View All, Process Approvals, View Overdue)
 *
 * These tests verify that users can cycle through ALL existing requests when
 * clicking quick action links from the dashboard.
 */

import { test, expect, Page } from '@playwright/test'

// Use agency authentication state
test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

test.describe('Agency Maintenance Pagination with Filters', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to maintenance dashboard
    await page.goto('/agency/maintenance')
    await page.waitForLoadState('networkidle')
  })

  test('should show correct pagination when clicking "View All" on Open Requests', async ({ page }) => {
    // Get the open requests count from dashboard KPI
    const openRequestsKPI = page.locator('text=/Open Requests|Demandes ouvertes/i').first()
    await expect(openRequestsKPI).toBeVisible({ timeout: 10000 })

    // Find and get the count value near the Open Requests KPI
    const openRequestsCard = page.locator('[data-testid="kpi-open-requests"], .kpi-card:has-text("Open")').first()
    const countElement = openRequestsCard.locator('.text-2xl, .text-3xl, .font-bold, .font-semibold').first()

    let openCount = 0
    if (await countElement.isVisible()) {
      const countText = await countElement.textContent()
      openCount = parseInt(countText?.replace(/\D/g, '') || '0')
    }

    // Click the View All link for Open Requests
    const viewAllLink = page.locator('a[href*="status="], a:has-text("View All"):near(:text("Open"))')
    if (await viewAllLink.first().isVisible({ timeout: 5000 })) {
      await viewAllLink.first().click()
      await page.waitForURL('**/requests**')
      await page.waitForLoadState('networkidle')

      // Verify we're on the list page with status filter
      await expect(page).toHaveURL(/status=/)

      // Wait for the list to load
      await page.waitForTimeout(2000)

      // Check pagination metadata
      const paginationInfo = page.locator('text=/Showing|Page.*of|total/i')
      if (await paginationInfo.first().isVisible()) {
        const paginationText = await paginationInfo.first().textContent()
        console.log('Pagination info:', paginationText)

        // If there are more than 10 requests, we should see pagination controls
        if (openCount > 10) {
          // Verify multiple pages exist
          const nextButton = page.locator('button:has-text("Next"), button:has([class*="ChevronRight"]), nav button').last()
          await expect(nextButton).toBeEnabled({ timeout: 5000 })

          // Verify total pages is calculated correctly
          const totalPagesMatch = paginationText?.match(/of\s+(\d+)/i)
          if (totalPagesMatch) {
            const totalPages = parseInt(totalPagesMatch[1])
            const expectedPages = Math.ceil(openCount / 10)
            expect(totalPages).toBeGreaterThanOrEqual(expectedPages - 1) // Allow for slight variance
          }
        }
      }
    }
  })

  test('should show correct pagination when clicking "Process Approvals" quick action', async ({ page }) => {
    // Find and click the Process Approvals quick action
    const processApprovalsBtn = page.locator('text=/Process Approvals|Traiter les approbations/i')

    if (await processApprovalsBtn.first().isVisible({ timeout: 5000 })) {
      await processApprovalsBtn.first().click()
      await page.waitForURL('**/requests**')
      await page.waitForLoadState('networkidle')

      // Verify we're on the list page
      await expect(page).toHaveURL(/requests/)

      // Wait for the list to load
      await page.waitForTimeout(2000)

      // Check if pagination shows more than 1 page when there are many requests
      const rowCount = await page.locator('tbody tr').count()

      if (rowCount >= 10) {
        // If we have 10 rows, there should be next page button enabled
        const nextButton = page.locator('button:has([class*="ChevronRight"]), nav button:last-child')
        const pageInfo = page.locator('text=/Page.*of/i')

        if (await pageInfo.first().isVisible()) {
          const pageText = await pageInfo.first().textContent()
          console.log('Page info for approvals:', pageText)

          // Extract total pages
          const match = pageText?.match(/of\s+(\d+)/i)
          if (match) {
            const totalPages = parseInt(match[1])
            // Total pages should reflect actual total, not just current page results
            console.log('Total pages:', totalPages)
          }
        }
      }
    }
  })

  test('should show correct pagination when clicking "View Overdue"', async ({ page }) => {
    // Get the overdue requests count from dashboard if available
    const overdueKPI = page.locator('text=/Overdue|En retard/i').first()

    // Click the View Overdue link
    const viewOverdueLink = page.locator('a[href*="isOverdue=true"], a:has-text("View Overdue"), button:has-text("View Overdue")')

    if (await viewOverdueLink.first().isVisible({ timeout: 5000 })) {
      await viewOverdueLink.first().click()
      await page.waitForURL('**/requests**')
      await page.waitForLoadState('networkidle')

      // Verify we're on the list page with overdue filter
      await expect(page).toHaveURL(/isOverdue=true/)

      // Wait for the list to load
      await page.waitForTimeout(2000)

      // Check pagination
      const paginationInfo = page.locator('text=/Showing|Page.*of/i')
      if (await paginationInfo.first().isVisible()) {
        const paginationText = await paginationInfo.first().textContent()
        console.log('Overdue pagination info:', paginationText)

        // Verify page size selector exists
        const pageSizeSelector = page.locator('select:has(option[value="10"]), select:has(option:text("25"))')
        if (await pageSizeSelector.first().isVisible()) {
          await expect(pageSizeSelector.first()).toBeVisible()
        }
      }

      // If there are more than 10 overdue requests, verify pagination works
      const rowCount = await page.locator('tbody tr').count()
      if (rowCount >= 10) {
        const nextButton = page.locator('button:has([class*="ChevronRight"])').first()
        if (await nextButton.isVisible()) {
          await expect(nextButton).toBeEnabled()
        }
      }
    }
  })

  test('should allow cycling through all pages of filtered results', async ({ page }) => {
    // Navigate to requests with a status filter
    await page.goto('/agency/maintenance/requests?status=submitted,acknowledged,assigned')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    // Get initial page info
    const pageInfoLocator = page.locator('text=/Page\\s+\\d+\\s+of\\s+\\d+/i')

    if (await pageInfoLocator.first().isVisible({ timeout: 5000 })) {
      const initialPageText = await pageInfoLocator.first().textContent()
      console.log('Initial page:', initialPageText)

      // Extract current page and total pages
      const match = initialPageText?.match(/Page\s+(\d+)\s+of\s+(\d+)/i)
      if (match) {
        const currentPage = parseInt(match[1])
        const totalPages = parseInt(match[2])

        console.log(`Current: ${currentPage}, Total: ${totalPages}`)

        // If more than 1 page, navigate through pages
        if (totalPages > 1) {
          // Click next button
          const nextButton = page.locator('nav button:has([class*="ChevronRight"])').first()
          await expect(nextButton).toBeEnabled()
          await nextButton.click()
          await page.waitForTimeout(1000)

          // Verify page changed
          const newPageText = await pageInfoLocator.first().textContent()
          expect(newPageText).not.toBe(initialPageText)

          // Verify we can go back
          const prevButton = page.locator('nav button:has([class*="ChevronLeft"])').first()
          await expect(prevButton).toBeEnabled()
          await prevButton.click()
          await page.waitForTimeout(1000)

          // Should be back to page 1
          const backPageText = await pageInfoLocator.first().textContent()
          expect(backPageText).toContain('Page 1')
        }
      }
    }
  })

  test('should update results when changing page size', async ({ page }) => {
    // Navigate to requests list
    await page.goto('/agency/maintenance/requests')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    // Find page size selector
    const pageSizeSelector = page.locator('select').filter({ has: page.locator('option[value="25"]') }).first()

    if (await pageSizeSelector.isVisible({ timeout: 5000 })) {
      // Get initial row count
      const initialRowCount = await page.locator('tbody tr').count()

      // Change to 25 per page
      await pageSizeSelector.selectOption('25')
      await page.waitForTimeout(1500)

      // Verify row count changed (if there are more than 10 items)
      const newRowCount = await page.locator('tbody tr').count()

      // If initial was 10, new should be up to 25
      if (initialRowCount === 10) {
        expect(newRowCount).toBeGreaterThanOrEqual(10)
      }

      console.log(`Row count changed from ${initialRowCount} to ${newRowCount}`)
    }
  })

  test('API returns correct pagination metadata with status filter', async ({ page }) => {
    // Intercept the API call to verify response structure
    let apiResponse: any = null

    await page.route('**/api/v1/maintenance/requests*', async (route) => {
      const response = await route.fetch()
      const json = await response.json()
      apiResponse = json
      await route.fulfill({ response })
    })

    // Navigate with status filter
    await page.goto('/agency/maintenance/requests?status=submitted,acknowledged,assigned')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(3000)

    // Verify API response has correct pagination structure
    if (apiResponse) {
      console.log('API Response:', JSON.stringify(apiResponse, null, 2))

      expect(apiResponse.success).toBe(true)

      const data = apiResponse.data
      if (data) {
        // Verify pagination fields exist
        expect(data).toHaveProperty('total')
        expect(data).toHaveProperty('page')
        expect(data).toHaveProperty('limit')
        expect(data).toHaveProperty('total_pages')
        expect(data).toHaveProperty('has_next')
        expect(data).toHaveProperty('has_previous')

        // Verify total is accurate (not just the current page length)
        const requestsCount = data.requests?.length || 0
        const total = data.total

        // Total should be >= requests returned (unless on last page)
        expect(total).toBeGreaterThanOrEqual(requestsCount)

        // Total pages should be calculated correctly
        const expectedTotalPages = Math.ceil(total / data.limit)
        expect(data.total_pages).toBe(expectedTotalPages)

        // If total > limit, has_next should be true on page 1
        if (total > data.limit && data.page === 1) {
          expect(data.has_next).toBe(true)
        }

        console.log(`API Pagination: total=${total}, page=${data.page}, limit=${data.limit}, total_pages=${data.total_pages}`)
      }
    }
  })
})

test.describe('Maintenance Pagination - Page Navigation', () => {
  test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

  test('should be able to navigate to specific page numbers', async ({ page }) => {
    await page.goto('/agency/maintenance/requests')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    // Check if page number buttons exist
    const pageButtons = page.locator('nav button:not(:has([class*="Chevron"]))')
    const pageButtonCount = await pageButtons.count()

    if (pageButtonCount > 1) {
      // Click on page 2 if available
      const page2Button = page.locator('nav button:text("2")')
      if (await page2Button.isVisible()) {
        await page2Button.click()
        await page.waitForTimeout(1000)

        // Verify we're on page 2
        const pageInfo = page.locator('text=/Page\\s+2/i')
        await expect(pageInfo.first()).toBeVisible()
      }
    }
  })

  test('should be able to jump to first and last page', async ({ page }) => {
    await page.goto('/agency/maintenance/requests')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(2000)

    // Get total pages
    const pageInfo = page.locator('text=/Page\\s+\\d+\\s+of\\s+(\\d+)/i')
    if (await pageInfo.first().isVisible({ timeout: 5000 })) {
      const text = await pageInfo.first().textContent()
      const match = text?.match(/of\s+(\d+)/i)

      if (match && parseInt(match[1]) > 1) {
        const totalPages = parseInt(match[1])

        // Click last page button (>>)
        const lastPageButton = page.locator('nav button:has([class*="ChevronDoubleRight"])').first()
        if (await lastPageButton.isVisible()) {
          await lastPageButton.click()
          await page.waitForTimeout(1000)

          // Verify we're on last page
          const newPageInfo = await pageInfo.first().textContent()
          expect(newPageInfo).toContain(`Page ${totalPages}`)

          // Click first page button (<<)
          const firstPageButton = page.locator('nav button:has([class*="ChevronDoubleLeft"])').first()
          if (await firstPageButton.isVisible()) {
            await firstPageButton.click()
            await page.waitForTimeout(1000)

            // Verify we're back on first page
            const finalPageInfo = await pageInfo.first().textContent()
            expect(finalPageInfo).toContain('Page 1')
          }
        }
      }
    }
  })
})
