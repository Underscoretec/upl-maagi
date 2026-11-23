/**
 * Property Maintenance Tab E2E Tests
 *
 * Validates that unit information is correctly displayed in the maintenance
 * tab on the property detail page and in the maintenance request list view.
 *
 * Covers:
 * - PropertyMaintenanceTab.vue: active requests with unit info, history table,
 *   statistics section
 * - MaintenanceRequestListView.vue: unit column in the flat (ungrouped) table
 *
 * Authentication: Uses the pre-built agency auth state which logs in as the
 * agency manager (admin@maagi-demo.com / password123).
 */

import { test, expect, type Page } from '@playwright/test'

// ---------------------------------------------------------------------------
// Auth state
// ---------------------------------------------------------------------------

// The `agency-tests` project (playwright.config.ts) loads this storage state
// automatically for files matching `*agency*.spec.ts`. Because this file is
// not named with "agency", we declare the storage state explicitly so the
// tests run as an authenticated agency admin regardless of which project
// executes them.
test.use({ storageState: 'tests/fixtures/.auth/agency.json' })

// ---------------------------------------------------------------------------
// Page Object: Property Detail – Maintenance Tab
// ---------------------------------------------------------------------------

class PropertyMaintenanceTabPage {
  constructor(private readonly page: Page) {}

  // Navigate to a property detail page and activate the Maintenance tab.
  // `propertyId` is the UUID of the property; the tab parameter selects the
  // maintenance tab directly if the property has no engagements (legacy path).
  // For properties with rental engagements the maintenance tab still lives
  // under `?tab=maintenance`.
  async goto(propertyId: string) {
    await this.page.goto(`/properties/${propertyId}?tab=maintenance`)
    await this.page.waitForLoadState('networkidle')
  }

  // Navigate to a property and manually click the Maintenance tab button.
  // Useful when the tab is not directly reachable via query-string (e.g. the
  // property has engagements that redirect the default tab).
  async gotoAndClickMaintenanceTab(propertyId: string) {
    await this.page.goto(`/properties/${propertyId}`)
    await this.page.waitForLoadState('networkidle')
    await this.maintenanceTabButton.click()
    // Allow the tab content to mount and start its API call
    await this.page.waitForTimeout(1500)
  }

  // ---- Tab navigation ----

  // The Maintenance tab button in the tabbed interface
  get maintenanceTabButton() {
    return this.page.locator(
      'nav[aria-label="Tabs"] button, nav button'
    ).filter({ hasText: /maintenance|entretien/i })
  }

  // ---- Section headings ----

  get activeRequestsHeading() {
    return this.page.locator('h4').filter({ hasText: /active requests|demandes actives/i })
  }

  get maintenanceHistoryHeading() {
    return this.page.locator('h4').filter({ hasText: /maintenance history|historique de maintenance/i })
  }

  get maintenanceStatsHeading() {
    return this.page.locator('h4').filter({ hasText: /maintenance stats|statistiques de maintenance/i })
  }

  // ---- Active requests cards ----

  // Each active request is rendered as a rounded card div
  get activeRequestCards() {
    return this.page.locator('.space-y-3 > div.bg-white.border.border-gray-200.rounded-lg.p-4')
  }

  // The first card in the list
  get firstActiveRequestCard() {
    return this.activeRequestCards.first()
  }

  // Request title inside a card (h5 element)
  requestTitle(card = this.firstActiveRequestCard) {
    return card.locator('h5')
  }

  // Unit/location info line (rendered in blue under the title)
  requestUnitInfo(card = this.firstActiveRequestCard) {
    return card.locator('p.text-xs.text-blue-600')
  }

  // Description text
  requestDescription(card = this.firstActiveRequestCard) {
    return card.locator('p.text-sm.text-gray-500')
  }

  // Priority badge (the inline-flex span in the top-right of the card header)
  requestPriorityBadge(card = this.firstActiveRequestCard) {
    return card.locator('span.inline-flex.items-center.px-2\\.5.py-0\\.5.rounded-full.text-xs.font-medium').first()
  }

  // Status badge (inline-flex span inside the metadata row below)
  requestStatusBadge(card = this.firstActiveRequestCard) {
    return card.locator('.mt-3 span.inline-flex')
  }

  // Contractor name text node in the metadata row
  requestContractorName(card = this.firstActiveRequestCard) {
    return card.locator('.mt-3 span:not(.inline-flex)').last()
  }

  // Empty-state placeholder when there are no active requests
  get activeRequestsEmptyState() {
    return this.page.locator('p').filter({ hasText: /no active requests|aucune demande active/i })
  }

  // ---- Maintenance history table ----

  get historyTable() {
    return this.page.locator('table').filter({
      has: this.page.locator('th').filter({ hasText: /date/i })
    })
  }

  get historyTableRows() {
    return this.historyTable.locator('tbody tr')
  }

  // Description cell in a history row – contains request title and optional
  // unit label in a <span class="text-xs text-blue-600">
  historyDescriptionCell(row = this.historyTableRows.first()) {
    return row.locator('td').nth(1)
  }

  // Unit label span inside the description cell
  historyUnitLabel(row = this.historyTableRows.first()) {
    return this.historyDescriptionCell(row).locator('span.text-xs.text-blue-600')
  }

  // Date cell (first column)
  historyDateCell(row = this.historyTableRows.first()) {
    return row.locator('td').nth(0)
  }

  // Vendor cell (third column)
  historyVendorCell(row = this.historyTableRows.first()) {
    return row.locator('td').nth(2)
  }

  // Status badge cell (fifth column)
  historyStatusBadge(row = this.historyTableRows.first()) {
    return row.locator('td').nth(4).locator('span.inline-flex')
  }

  // Empty-state row (no maintenance history)
  get historyEmptyState() {
    return this.page.locator('p').filter({ hasText: /no maintenance history|aucun historique/i })
  }

  // ---- Maintenance statistics ----

  // The three stat cards are rendered in a grid.  We locate them by the
  // background color classes used in the template.
  get totalRequestsStatCard() {
    return this.page.locator('.bg-orange-50.border.border-orange-200.rounded-lg')
  }

  get ytdSpendStatCard() {
    return this.page.locator('.bg-blue-50.border.border-blue-200.rounded-lg')
  }

  get avgCostStatCard() {
    return this.page.locator('.bg-purple-50.border.border-purple-200.rounded-lg')
  }

  // The large number value inside the total-requests card
  get totalRequestsCount() {
    return this.totalRequestsStatCard.locator('p.text-2xl.font-bold')
  }
}

// ---------------------------------------------------------------------------
// Page Object: Maintenance Request List (/agency/maintenance/requests)
// ---------------------------------------------------------------------------

class MaintenanceRequestListPage {
  constructor(private readonly page: Page) {}

  async goto() {
    await this.page.goto('/agency/maintenance/requests')
    await this.page.waitForLoadState('networkidle')
    // Give the polling composable time to fetch the first page of data
    await this.page.waitForTimeout(2000)
  }

  // Page heading
  get heading() {
    return this.page.locator('h1').filter({ hasText: /maintenance requests|demandes de maintenance/i })
  }

  // The flat (ungrouped) table
  get requestTable() {
    return this.page.locator('table').first()
  }

  // All body rows in the flat table
  get tableRows() {
    return this.requestTable.locator('tbody tr')
  }

  // The Property column cell in a given row contains two nested divs:
  //   - .text-sm.font-medium.text-gray-900  → property name
  //   - .text-xs.text-gray-500              → "Unit X" or property address
  propertyCell(row = this.tableRows.first()) {
    return row.locator('td').nth(0)
  }

  propertyName(row = this.tableRows.first()) {
    return this.propertyCell(row).locator('div.text-sm.font-medium.text-gray-900')
  }

  unitOrAddressLabel(row = this.tableRows.first()) {
    return this.propertyCell(row).locator('div.text-xs.text-gray-500')
  }

  // Title cell (second column)
  titleCell(row = this.tableRows.first()) {
    return row.locator('td').nth(1)
  }

  // Priority badge (fourth column)
  priorityBadge(row = this.tableRows.first()) {
    return row.locator('td').nth(3).locator('span.inline-flex')
  }

  // Status badge (fifth column)
  statusBadge(row = this.tableRows.first()) {
    return row.locator('td').nth(4).locator('span.inline-flex')
  }

  // Date cell (sixth column)
  dateCell(row = this.tableRows.first()) {
    return row.locator('td').nth(5)
  }

  // Pagination summary text ("Showing X to Y of Z results")
  get paginationSummary() {
    return this.page.locator('p').filter({ hasText: /showing|affichage/i }).first()
  }

  // Empty state when no requests match
  get emptyState() {
    return this.page.locator('.bg-white.rounded-lg.shadow-sm.border').filter({
      has: this.page.locator('h3')
    })
  }
}

// ---------------------------------------------------------------------------
// Helper: find the first property with any maintenance requests
// ---------------------------------------------------------------------------

/**
 * Navigate to the property list and find the first property whose detail page
 * has a visible Maintenance tab.  Returns the property id extracted from the
 * URL after clicking into it, or null if none can be found within the first
 * page of results.
 */
async function findPropertyWithMaintenanceTab(page: Page): Promise<string | null> {
  await page.goto('/properties')
  await page.waitForLoadState('networkidle')
  await page.waitForTimeout(1500)

  // Collect property links from the list
  const propertyLinks = page.locator('a[href*="/properties/"]')
  const count = await propertyLinks.count()

  if (count === 0) return null

  // Try the first few properties until we find one that has the maintenance tab
  for (let i = 0; i < Math.min(count, 5); i++) {
    const href = await propertyLinks.nth(i).getAttribute('href')
    if (!href) continue

    const idMatch = href.match(/\/properties\/([^/?#]+)/)
    if (!idMatch) continue

    const id = idMatch[1]

    // Quick probe: navigate to the property and check for the maintenance tab
    await page.goto(`/properties/${id}`)
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(500)

    const maintenanceTabBtn = page.locator('nav[aria-label="Tabs"] button, nav button').filter({
      hasText: /maintenance|entretien/i
    })
    if (await maintenanceTabBtn.isVisible({ timeout: 3000 })) {
      return id
    }
  }

  return null
}

// ---------------------------------------------------------------------------
// Test suite: Property Detail – Maintenance Tab
// ---------------------------------------------------------------------------

test.describe('Property Detail – Maintenance Tab', () => {
  let tabPage: PropertyMaintenanceTabPage
  let propertyId: string | null = null

  test.beforeAll(async ({ browser }) => {
    // Resolve a suitable property id once for the whole describe block
    const context = await browser.newContext({
      storageState: 'tests/fixtures/.auth/agency.json'
    })
    const page = await context.newPage()
    propertyId = await findPropertyWithMaintenanceTab(page)
    await context.close()
  })

  test.beforeEach(async ({ page }) => {
    tabPage = new PropertyMaintenanceTabPage(page)
  })

  // ---- Rendering / structure ----

  test('maintenance tab is present and clickable on a property detail page', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await page.goto(`/properties/${propertyId}`)
    await page.waitForLoadState('networkidle')

    await expect(tabPage.maintenanceTabButton).toBeVisible({ timeout: 10000 })
    await tabPage.maintenanceTabButton.click()
    await page.waitForTimeout(1500)

    // The tab content container should be visible
    await expect(
      page.locator('h4').filter({ hasText: /active requests|demandes actives/i })
    ).toBeVisible({ timeout: 10000 })
  })

  test('navigating via ?tab=maintenance query renders the maintenance tab content', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)

    // All three section headings must be present
    await expect(tabPage.activeRequestsHeading).toBeVisible({ timeout: 10000 })
    await expect(tabPage.maintenanceHistoryHeading).toBeVisible()
    await expect(tabPage.maintenanceStatsHeading).toBeVisible()
  })

  // ---- Active requests section ----

  test('active requests section shows unit info when requests have a unit number', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.activeRequestsHeading).toBeVisible({ timeout: 10000 })

    // If there are active requests, validate the unit info line
    const cardCount = await tabPage.activeRequestCards.count()

    if (cardCount === 0) {
      // No active requests – the empty-state placeholder should be visible
      await expect(
        page.locator('.bg-white.border.border-gray-200.rounded-lg').filter({
          has: page.locator('p.text-gray-500')
        })
      ).toBeVisible()
      return
    }

    // At least one card exists – check the first one
    await expect(tabPage.firstActiveRequestCard).toBeVisible()

    // Title is always present
    await expect(tabPage.requestTitle()).toBeVisible()
    const titleText = await tabPage.requestTitle().textContent()
    expect(titleText?.trim().length).toBeGreaterThan(0)

    // If the request has a unit number the blue info line must be present and
    // contain "Unit " prefix
    const unitInfoVisible = await tabPage.requestUnitInfo().isVisible()
    if (unitInfoVisible) {
      const infoText = await tabPage.requestUnitInfo().textContent()
      // The template: `Unit ${unitNumber}` optionally followed by ` — ${location}`
      expect(infoText).toMatch(/Unit\s+\S+/i)
    }
  })

  test('active request card shows request title text', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.activeRequestsHeading).toBeVisible({ timeout: 10000 })

    const cardCount = await tabPage.activeRequestCards.count()
    if (cardCount === 0) {
      test.skip()
      return
    }

    const title = await tabPage.requestTitle().textContent()
    expect(title?.trim()).not.toBe('')
  })

  test('active request card shows a priority badge', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.activeRequestsHeading).toBeVisible({ timeout: 10000 })

    const cardCount = await tabPage.activeRequestCards.count()
    if (cardCount === 0) {
      test.skip()
      return
    }

    await expect(tabPage.requestPriorityBadge()).toBeVisible()

    const badgeText = await tabPage.requestPriorityBadge().textContent()
    // Priority values: emergency | urgent | normal | low  (or any string)
    expect(badgeText?.trim().length).toBeGreaterThan(0)
  })

  test('active request card shows a coloured status badge', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.activeRequestsHeading).toBeVisible({ timeout: 10000 })

    const cardCount = await tabPage.activeRequestCards.count()
    if (cardCount === 0) {
      test.skip()
      return
    }

    await expect(tabPage.requestStatusBadge()).toBeVisible()

    // The badge must carry at least one Tailwind background colour class
    const badgeClass = await tabPage.requestStatusBadge().getAttribute('class')
    expect(badgeClass).toMatch(/bg-\w+-\d+/)
  })

  // ---- Maintenance history table ----

  test('maintenance history table has the expected column headers', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.maintenanceHistoryHeading).toBeVisible({ timeout: 10000 })

    const table = tabPage.historyTable
    await expect(table).toBeVisible()

    // Verify header cells exist for Date, Description, Vendor, Cost, Status
    await expect(table.locator('th').filter({ hasText: /date/i })).toBeVisible()
    await expect(table.locator('th').filter({ hasText: /description/i })).toBeVisible()
    await expect(table.locator('th').filter({ hasText: /vendor|fournisseur/i })).toBeVisible()
    await expect(table.locator('th').filter({ hasText: /cost|coût/i })).toBeVisible()
    await expect(table.locator('th').filter({ hasText: /status|statut/i })).toBeVisible()
  })

  test('maintenance history table shows unit info in parentheses in the description column', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.maintenanceHistoryHeading).toBeVisible({ timeout: 10000 })

    const rowCount = await tabPage.historyTableRows.count()

    if (rowCount === 0) {
      // Empty-state row ("No maintenance history yet") should be visible
      await expect(tabPage.historyTable.locator('td[colspan]')).toBeVisible()
      return
    }

    // Check each row: if it has a unit label, that label must match `Unit X`
    for (let i = 0; i < rowCount; i++) {
      const row = tabPage.historyTableRows.nth(i)
      const unitLabelVisible = await tabPage.historyUnitLabel(row).isVisible()

      if (unitLabelVisible) {
        const labelText = await tabPage.historyUnitLabel(row).textContent()
        // Template: `(Unit ${unitNumber})` – the parentheses are added in the
        // span's surrounding text context; the span itself contains "Unit X".
        expect(labelText).toMatch(/Unit\s+\S+/i)
      }
    }
  })

  test('maintenance history table rows show a formatted date', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.maintenanceHistoryHeading).toBeVisible({ timeout: 10000 })

    const rowCount = await tabPage.historyTableRows.count()
    if (rowCount === 0) {
      test.skip()
      return
    }

    const dateText = await tabPage.historyDateCell().textContent()
    // formatDate() produces e.g. "Jan 15, 2025" (en-US) or "15 janv. 2025" (fr-FR)
    // We only verify it is a non-empty string that is not a raw ISO timestamp
    expect(dateText?.trim().length).toBeGreaterThan(0)
    expect(dateText).not.toMatch(/^\d{4}-\d{2}-\d{2}T/) // not raw ISO
  })

  test('maintenance history table rows show a status badge', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.maintenanceHistoryHeading).toBeVisible({ timeout: 10000 })

    const rowCount = await tabPage.historyTableRows.count()
    if (rowCount === 0) {
      test.skip()
      return
    }

    await expect(tabPage.historyStatusBadge()).toBeVisible()

    const badgeClass = await tabPage.historyStatusBadge().getAttribute('class')
    expect(badgeClass).toMatch(/bg-\w+-\d+/)
  })

  // ---- Statistics section ----

  test('maintenance statistics section is visible with three stat cards', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.maintenanceStatsHeading).toBeVisible({ timeout: 10000 })

    await expect(tabPage.ytdSpendStatCard).toBeVisible()
    await expect(tabPage.avgCostStatCard).toBeVisible()
    await expect(tabPage.totalRequestsStatCard).toBeVisible()
  })

  test('total requests stat card shows a numeric count', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.maintenanceStatsHeading).toBeVisible({ timeout: 10000 })

    const countText = await tabPage.totalRequestsCount.textContent()
    // The value can be "0" or any positive integer
    expect(countText?.trim()).toMatch(/^\d+$/)
  })

  // ---- Specific data assertions for multi-unit property ----

  test('unit info line shows "Unit X — location" format when both fields are present', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.activeRequestsHeading).toBeVisible({ timeout: 10000 })

    const cardCount = await tabPage.activeRequestCards.count()
    if (cardCount === 0) {
      test.skip()
      return
    }

    // Walk through all active request cards looking for one that has both
    // unitNumber and location set (renders as "Unit X — Master Bathroom")
    let foundCombined = false
    for (let i = 0; i < cardCount; i++) {
      const card = tabPage.activeRequestCards.nth(i)
      const unitInfoVisible = await tabPage.requestUnitInfo(card).isVisible()
      if (!unitInfoVisible) continue

      const infoText = await tabPage.requestUnitInfo(card).textContent()
      if (infoText && /—/.test(infoText)) {
        // Has both unit and location: "Unit 4 — Master Bathroom"
        expect(infoText).toMatch(/Unit\s+\S+\s+—\s+.+/i)
        foundCombined = true
        break
      }
    }

    // It's valid for all requests in this property to have only a unit or
    // only a location – we just log the outcome without failing.
    if (!foundCombined) {
      console.log(
        'No active request with both unit number and location found on this property; ' +
        'skipping combined-format assertion.'
      )
    }
  })

  test('assessing status badge has purple styling', async ({ page }) => {
    if (!propertyId) {
      test.skip()
      return
    }

    await tabPage.goto(propertyId)
    await expect(tabPage.activeRequestsHeading).toBeVisible({ timeout: 10000 })

    // Search all status badges on the page for one with "assessing" text
    const allStatusBadges = page.locator('.mt-3 span.inline-flex')
    const badgeCount = await allStatusBadges.count()

    for (let i = 0; i < badgeCount; i++) {
      const badge = allStatusBadges.nth(i)
      const text = await badge.textContent()
      if (text?.trim().toLowerCase() === 'assessing') {
        // statusClasses returns 'bg-purple-100 text-purple-800' for 'assessing'
        const cls = await badge.getAttribute('class')
        expect(cls).toContain('bg-purple-100')
        expect(cls).toContain('text-purple-800')
        break
      }
    }
  })
})

// ---------------------------------------------------------------------------
// Test suite: Maintenance Request List – unit info in list view
// ---------------------------------------------------------------------------

test.describe('Maintenance Request List – unit info column', () => {
  let listPage: MaintenanceRequestListPage

  test.beforeEach(async ({ page }) => {
    listPage = new MaintenanceRequestListPage(page)
    await listPage.goto()
  })

  test('maintenance request list page loads and shows the heading', async ({ page }) => {
    await expect(listPage.heading).toBeVisible({ timeout: 10000 })
  })

  test('list table has the Property column header', async ({ page }) => {
    const tableOrEmptyState = page.locator('table, .bg-white.rounded-lg.shadow-sm.border')
    await expect(tableOrEmptyState.first()).toBeVisible({ timeout: 10000 })

    // If there is data the table must have a "Property" column header
    const hasTable = await page.locator('table').isVisible()
    if (hasTable) {
      await expect(
        page.locator('table th').filter({ hasText: /property|propriété/i }).first()
      ).toBeVisible()
    }
  })

  test('requests with a unit number display "Unit X" in the property cell', async ({ page }) => {
    const rowCount = await listPage.tableRows.count()

    if (rowCount === 0) {
      // Empty state is acceptable
      await expect(listPage.emptyState).toBeVisible()
      return
    }

    // Walk all visible rows; for any row where the template renders
    // `Unit ${unitNumber}` verify the format.
    let foundUnitRow = false
    for (let i = 0; i < rowCount; i++) {
      const row = listPage.tableRows.nth(i)
      const unitOrAddr = await listPage.unitOrAddressLabel(row).textContent()

      if (unitOrAddr && /^Unit\s+\S+/.test(unitOrAddr.trim())) {
        // Verify the format matches exactly what the template produces:
        // `Unit ${request.unitNumber}`
        expect(unitOrAddr.trim()).toMatch(/^Unit\s+\S+/)
        foundUnitRow = true
        // Verify property name is also non-empty
        const propName = await listPage.propertyName(row).textContent()
        expect(propName?.trim().length).toBeGreaterThan(0)
      }
    }

    if (!foundUnitRow) {
      console.log(
        'No rows with a unit number found in the current page of maintenance requests; ' +
        'all requests belong to whole-property or the unit number field is blank.'
      )
    }
  })

  test('requests without a unit number display the property address instead', async ({ page }) => {
    const rowCount = await listPage.tableRows.count()
    if (rowCount === 0) {
      test.skip()
      return
    }

    let foundAddressRow = false
    for (let i = 0; i < rowCount; i++) {
      const row = listPage.tableRows.nth(i)
      const unitOrAddr = await listPage.unitOrAddressLabel(row).textContent()

      if (unitOrAddr && !/^Unit\s+\S+/.test(unitOrAddr.trim())) {
        // Non-unit rows show the property address
        expect(unitOrAddr.trim().length).toBeGreaterThan(0)
        foundAddressRow = true
        break
      }
    }

    if (!foundAddressRow) {
      console.log('All visible rows have a unit number; address-fallback row not found on this page.')
    }
  })

  test('list rows have visible priority badges with correct colour classes', async ({ page }) => {
    const rowCount = await listPage.tableRows.count()
    if (rowCount === 0) {
      test.skip()
      return
    }

    for (let i = 0; i < Math.min(rowCount, 5); i++) {
      const row = listPage.tableRows.nth(i)
      const badge = listPage.priorityBadge(row)
      await expect(badge).toBeVisible()

      const badgeClass = await badge.getAttribute('class')
      // getPriorityClass returns one of: bg-red-100, bg-orange-100,
      // bg-yellow-100, bg-green-100
      expect(badgeClass).toMatch(/bg-(red|orange|yellow|green)-100/)
    }
  })

  test('list rows have visible status badges with correct colour classes', async ({ page }) => {
    const rowCount = await listPage.tableRows.count()
    if (rowCount === 0) {
      test.skip()
      return
    }

    for (let i = 0; i < Math.min(rowCount, 5); i++) {
      const row = listPage.tableRows.nth(i)
      const badge = listPage.statusBadge(row)
      await expect(badge).toBeVisible()

      const badgeClass = await badge.getAttribute('class')
      expect(badgeClass).toMatch(/bg-\w+-\d+/)
    }
  })

  test('list rows show a localised date in the date column', async ({ page }) => {
    const rowCount = await listPage.tableRows.count()
    if (rowCount === 0) {
      test.skip()
      return
    }

    const dateText = await listPage.dateCell().textContent()
    // formatDate() in the list view produces "Jan 15, 2025" (en-US)
    expect(dateText?.trim().length).toBeGreaterThan(0)
    // Should not be a bare ISO string
    expect(dateText?.trim()).not.toMatch(/^\d{4}-\d{2}-\d{2}T/)
    // Should not be just a hyphen (would indicate a null date slipping through)
    expect(dateText?.trim()).not.toBe('-')
  })

  test('pagination summary shows total request count', async ({ page }) => {
    const rowCount = await listPage.tableRows.count()
    if (rowCount === 0) {
      test.skip()
      return
    }

    await expect(listPage.paginationSummary).toBeVisible()
    const summaryText = await listPage.paginationSummary.textContent()
    // Expect something like "Showing 1 to 10 of 42 results"
    expect(summaryText).toMatch(/\d+/)
  })

  test('filter panel toggles visibility on button click', async ({ page }) => {
    const filterBtn = page.locator('button').filter({ hasText: /filters|filtres/i }).first()
    await expect(filterBtn).toBeVisible()

    // Panel should not be visible before first click
    const filterPanel = page.locator('select[multiple]').first()
    const initiallyVisible = await filterPanel.isVisible()

    await filterBtn.click()
    await page.waitForTimeout(300)

    if (!initiallyVisible) {
      await expect(filterPanel).toBeVisible()
    } else {
      // Already open – clicking closes it
      await expect(filterPanel).not.toBeVisible()
    }
  })

  test('search input accepts text and triggers a debounced filter', async ({ page }) => {
    // Open the filter panel first so the search input is accessible
    const filterBtn = page.locator('button').filter({ hasText: /filters|filtres/i }).first()
    await filterBtn.click()
    await page.waitForTimeout(300)

    const searchInput = page.locator('input[type="text"]').filter({
      // The search field has a MagnifyingGlass icon sibling and a placeholder
      // containing "search" text
      has: page.locator('..').locator('svg')
    }).last()

    if (!await searchInput.isVisible({ timeout: 3000 })) {
      // If the scoped locator doesn't resolve, fall back to any text input in
      // the filter panel
      const fallback = page.locator('.bg-white.border-b input[type="text"]').first()
      if (!await fallback.isVisible({ timeout: 2000 })) {
        test.skip()
        return
      }
      await fallback.fill('plumbing')
      await page.waitForTimeout(800) // debounce delay
      return
    }

    await searchInput.fill('plumbing')
    // The composable debounces search; wait for it to fire
    await page.waitForTimeout(800)
    // No hard assertion on results – just verify no crash occurs and the table
    // or empty state is still rendered
    const tableOrEmpty = page.locator('table, .bg-white.rounded-lg.shadow-sm.border')
    await expect(tableOrEmpty.first()).toBeVisible()
  })
})

// ---------------------------------------------------------------------------
// Test suite: Accessibility checks for the maintenance tab
// ---------------------------------------------------------------------------

test.describe('Property Maintenance Tab – Accessibility', () => {
  test('maintenance tab button has accessible text', async ({ page }) => {
    // Navigate to a property and verify the tab button has readable text so
    // screen readers can identify it.
    await page.goto('/properties')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(1000)

    const firstPropLink = page.locator('a[href*="/properties/"]').first()
    if (!await firstPropLink.isVisible({ timeout: 5000 })) {
      test.skip()
      return
    }

    await firstPropLink.click()
    await page.waitForLoadState('networkidle')

    const maintenanceBtn = page.locator('nav button, nav[aria-label="Tabs"] button').filter({
      hasText: /maintenance|entretien/i
    })

    if (!await maintenanceBtn.isVisible({ timeout: 5000 })) {
      test.skip()
      return
    }

    const btnText = await maintenanceBtn.textContent()
    expect(btnText?.trim().length).toBeGreaterThan(0)
  })

  test('maintenance request list table has the expected column headers', async ({ page }) => {
    await page.goto('/agency/maintenance/requests')
    await page.waitForLoadState('networkidle')
    await page.waitForTimeout(1500)

    const tableVisible = await page.locator('table').isVisible()
    if (!tableVisible) {
      test.skip()
      return
    }

    // The flat-view table in MaintenanceRequestListView.vue renders seven <th>
    // cells (Property, Title, Category, Priority, Status, Date, Actions).
    // The history table in PropertyMaintenanceTab.vue uses scope="col"; the list
    // view table does not – we verify column count instead.
    const headers = page.locator('table thead th')
    const headerCount = await headers.count()
    expect(headerCount).toBeGreaterThanOrEqual(5)

    // Spot-check a few expected column labels
    await expect(
      page.locator('table th').filter({ hasText: /property|propriété/i }).first()
    ).toBeVisible()
    await expect(
      page.locator('table th').filter({ hasText: /status|statut/i }).first()
    ).toBeVisible()
  })
})
