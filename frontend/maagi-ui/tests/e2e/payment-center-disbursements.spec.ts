/**
 * Payment Center — Disbursements E2E suite (Phase 2 Wave 3, task 2.10)
 *
 * Tests one disbursement creation flow per payee type plus a full lifecycle
 * smoke test.  All backend calls are intercepted with page.route() mocks so
 * the suite runs without a live backend — just `npm run dev` serving the SPA.
 *
 * If the dev stack is not available, set E2E_ENABLED=1 before running.
 *   E2E_ENABLED=1 npx playwright test tests/e2e/payment-center-disbursements.spec.ts
 *
 * Test user: king@kcra.com (real-tenant agency admin — project memory says
 * use this account, never sysadmin@maagi.com which is system-tenant scoped).
 *
 * Known deferred items (see TODO comments per test):
 *   - Vendor typeahead is not wired to the vendor store (Phase 3)
 *   - Renter typeahead is not wired to the renter store (Phase 3)
 *   - Tax-authority entity doesn't exist yet (Phase 4)
 */

import { test, expect, type Page } from '@playwright/test'

// ─── Guard — skip unless the dev stack is available ───────────────────────────

const E2E_ENABLED = !!process.env.E2E_ENABLED

// ─── Shared fixtures ──────────────────────────────────────────────────────────

const TENANT_ID = 'tenant-kcra-001'
const BASE_URL = process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:5173'

/** Mock auth payload for king@kcra.com (agency admin, AGENCY_DASHBOARD profile) */
const mockAuthResponse = {
  success: true,
  data: {
    token: 'mock-jwt-king-kcra',
    refresh_token: 'mock-refresh-king-kcra',
    user: {
      id: 'user-king-kcra',
      email: 'king@kcra.com',
      first_name: 'King',
      last_name: 'KCRA',
      tenant_id: TENANT_ID,
      roles: [
        {
          id: 'role-agency-admin-1',
          name: 'Agency Administrator',
          slug: 'agency_admin',
          ui_profile: 'AGENCY_DASHBOARD',
          category: 'agency',
          permissions: [
            'disbursements:read',
            'disbursements:write',
            'disbursements:transition',
            'payments:read',
            'payments:write',
          ],
        },
      ],
      primary_role: { slug: 'agency_admin', ui_profile: 'AGENCY_DASHBOARD' },
      preferred_language: 'fr',
    },
  },
}

// ─── Sample data ──────────────────────────────────────────────────────────────

const sampleOwner = {
  id: 'owner-e2e-001',
  first_name: 'Moussa',
  last_name: 'Diallo',
  company_name: null,
  owner_code: 'P-001',
  status: 'active',
}

const sampleDestination = {
  id: 'dest-e2e-001',
  payee_type: 'owner',
  payee_id: 'owner-e2e-001',
  kind: 'bank_account',
  label: 'Compte principal',
  is_primary: true,
  is_verified: true,
  is_deleted: false,
  details: {
    bank_name: 'Ecobank Sénégal',
    account_number: '**1234',
    iban: null,
    swift_bic: null,
    account_holder_name: 'Moussa Diallo',
  },
  created_at: '2025-01-01T00:00:00Z',
  updated_at: '2025-01-01T00:00:00Z',
}

/** Build a disbursement object with the given overrides */
function makeDisbursement(overrides: Record<string, unknown> = {}) {
  return {
    id: `disb-${Math.random().toString(36).slice(2, 9)}`,
    tenant_id: TENANT_ID,
    payee_type: 'owner',
    payee_id: 'owner-e2e-001',
    payee_name: 'Moussa Diallo',
    amount: { amount: 100000, currency: 'XOF' },
    method: 'bank_transfer',
    destination_id: 'dest-e2e-001',
    status: 'draft',
    notes: null,
    reference_period_start: null,
    reference_period_end: null,
    linked_artefact_type: null,
    linked_artefact_id: null,
    deposit_document_id: null,
    confirmation_document_id: null,
    cancelled_at: null,
    cancel_reason: null,
    validated_at: null,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
    version: 1,
    ...overrides,
  }
}

/** Inject mock auth state into localStorage before the app boots */
async function injectAuth(page: Page) {
  await page.addInitScript((auth) => {
    const u = auth.data.user
    const userStr = JSON.stringify({
      id: u.id,
      email: u.email,
      firstName: u.first_name,
      lastName: u.last_name,
      tenantId: u.tenant_id,
      roles: u.roles,
      primaryRole: u.primary_role,
      preferredLanguage: u.preferred_language,
    })
    localStorage.setItem('auth_token', auth.data.token)
    localStorage.setItem('refresh_token', auth.data.refresh_token)
    localStorage.setItem('user', userStr)
  }, mockAuthResponse)
}

/** Wire common API mocks needed by every Payment Center test */
async function wireCommonMocks(page: Page, disbursementList: unknown[] = []) {
  // Auth
  await page.route('**/api/v1/auth/**', async (route) => {
    await route.fulfill({ json: mockAuthResponse })
  })

  // Disbursements list
  await page.route('**/api/v1/disbursements*', async (route, req) => {
    if (req.method() === 'GET') {
      await route.fulfill({
        json: {
          success: true,
          data: {
            items: disbursementList,
            total_count: disbursementList.length,
            page: 1,
            page_size: 20,
            total_pages: disbursementList.length > 0 ? 1 : 0,
          },
        },
      })
    } else if (req.method() === 'POST') {
      const body = JSON.parse(req.postData() ?? '{}')
      const created = makeDisbursement({
        payee_type: body.payee_type,
        payee_id: body.payee_id ?? '',
        amount: body.amount,
        method: body.method,
        destination_id: body.destination_id ?? null,
      })
      await route.fulfill({ json: { success: true, data: created } })
    } else {
      await route.continue()
    }
  })

  // KPIs
  await page.route('**/api/v1/disbursements/kpis', async (route) => {
    await route.fulfill({
      json: {
        success: true,
        data: {
          pending_signature_count: 0,
          pending_signature_total: 0,
          pending_deposit_count: 0,
          pending_deposit_total: 0,
          pending_confirmation_count: 0,
          pending_confirmation_total: 0,
          pending_validation_count: 0,
          pending_validation_total: 0,
          due_within_7d_count: 0,
          currency: 'XOF',
        },
      },
    })
  })

  // Owners list (used by step 2 payee typeahead for payee_type=owner)
  await page.route('**/api/v1/owners*', async (route) => {
    await route.fulfill({
      json: {
        success: true,
        data: {
          owners: [sampleOwner],
          total_count: 1,
          page: 1,
          page_size: 50,
          total_pages: 1,
        },
      },
    })
  })

  // Payment destinations for the selected owner
  await page.route('**/api/v1/payment-destinations*', async (route) => {
    await route.fulfill({
      json: {
        success: true,
        data: {
          items: [sampleDestination],
          total_count: 1,
        },
      },
    })
  })
}

// ─── Helper: navigate to Payment Center ───────────────────────────────────────

async function goToPaymentCenter(page: Page) {
  await page.goto(`${BASE_URL}/financial/payment-center`)
  // Wait for the page to render the "Nouveau versement" button
  await page.waitForSelector('[data-testid="new-disbursement-btn"]', { timeout: 15000 })
}

/** Open the modal by clicking "Nouveau versement" */
async function openNewDisbursementModal(page: Page) {
  await page.click('[data-testid="new-disbursement-btn"]')
  // The modal header should appear
  await page.waitForSelector('[role="dialog"]', { timeout: 5000 })
}

// ─── Test 1: Owner disbursement ───────────────────────────────────────────────

test('PC-1: create owner disbursement — draft row appears in list', async ({ page }) => {
  test.skip(!E2E_ENABLED, 'Set E2E_ENABLED=1 to run live E2E tests')

  const createdDisbursement = makeDisbursement({ payee_type: 'owner', status: 'draft' })

  await injectAuth(page)
  await wireCommonMocks(page)

  // Override POST to return a known disbursement so we can assert on the row
  await page.route('**/api/v1/disbursements', async (route, req) => {
    if (req.method() === 'POST') {
      await route.fulfill({ json: { success: true, data: createdDisbursement } })
    } else {
      await route.continue()
    }
  })

  // Second GET after creation returns the new row
  let getCount = 0
  await page.route('**/api/v1/disbursements*', async (route, req) => {
    if (req.method() === 'GET' && !req.url().includes('kpis')) {
      getCount++
      const items = getCount > 1 ? [createdDisbursement] : []
      await route.fulfill({
        json: {
          success: true,
          data: { items, total_count: items.length, page: 1, page_size: 20, total_pages: items.length > 0 ? 1 : 0 },
        },
      })
    } else {
      await route.continue()
    }
  })

  await goToPaymentCenter(page)
  await openNewDisbursementModal(page)

  // Step 1 — select payee type "Propriétaire"
  await page.click('[data-testid="payee-type-owner"]')
  await page.click('[data-testid="step-next"]')

  // Step 2 — pick an owner from the typeahead / list
  // The modal shows owner options; click the first one
  const ownerOption = page.locator('[data-testid^="owner-option-"], [data-payee-id="owner-e2e-001"]').first()
  await ownerOption.waitFor({ timeout: 5000 })
  await ownerOption.click()
  await page.click('[data-testid="step-next"]')

  // Step 3 — amount
  await page.fill('[data-testid="amount-input"]', '100000')
  await page.click('[data-testid="step-next"]')

  // Step 4 — destination: pick first available
  const destOption = page.locator('[data-testid^="destination-option-"]').first()
  await destOption.waitFor({ timeout: 5000 })
  await destOption.click()
  await page.click('[data-testid="step-next"]')

  // Step 5 — method
  await page.click('[data-testid="method-bank_transfer"]')

  // Submit
  await page.click('[data-testid="submit-btn"]')

  // Assert: modal closes and a row for the new disbursement appears
  await expect(page.locator('[role="dialog"]')).toHaveCount(0, { timeout: 5000 })
  const row = page.locator(`[data-testid="disbursement-row-${createdDisbursement.id}"]`)
  await expect(row).toBeVisible({ timeout: 5000 })
  // Status badge shows Brouillon (draft)
  await expect(row.locator('[data-testid^="status-badge"]').or(row.locator('text=Brouillon').or(row.locator('text=draft')))).toBeVisible()
})

// ─── Test 2: Vendor disbursement ─────────────────────────────────────────────

test.skip(
  true, // TODO PHASE-3: wire vendor store + typeahead in RecordDisbursementModal step 2
  'PC-2: vendor typeahead — skipped until vendor store is wired (Phase 3). ' +
  'RecordDisbursementModal step 2 only resolves owner entities today; the ' +
  'VendorStore.fetchVendors() call and the corresponding vendor option list ' +
  'inside the modal are not implemented. Remove this skip when Phase 3 lands.'
)

// Placeholder so the test appears in the report as intentionally skipped
test('PC-2: create vendor disbursement (Phase 3)', async ({ page }) => {
  test.skip(true, 'TODO PHASE-3: vendor typeahead not yet wired — see skip above')
})

// ─── Test 3: Renter refund ────────────────────────────────────────────────────

test.skip(
  true, // TODO PHASE-3: wire renter store + typeahead in RecordDisbursementModal step 2
  'PC-3: renter refund typeahead — skipped until renter store is wired (Phase 3). ' +
  'Same rationale as PC-2: step 2 only resolves owners today. Remove this skip when ' +
  'Phase 3 lands and the renter typeahead is implemented.'
)

test('PC-3: create renter refund (Phase 3)', async ({ page }) => {
  test.skip(true, 'TODO PHASE-3: renter typeahead not yet wired — see skip above')
})

// ─── Test 4: Tax authority ────────────────────────────────────────────────────

test('PC-4: create tax-authority disbursement — free-text payee, cash method', async ({ page }) => {
  test.skip(!E2E_ENABLED, 'Set E2E_ENABLED=1 to run live E2E tests')

  // TODO PHASE-4: a proper TaxAuthority entity + dedicated store doesn't exist yet.
  // This test covers the "tax_authority" payee type using the free-text fallback
  // path (no typeahead — the modal accepts a free-text payee name for types that
  // have no entity store).  When Phase 4 lands this test may need updating to use
  // a structured tax-authority selector if one is introduced.

  const createdDisbursement = makeDisbursement({
    payee_type: 'tax_authority',
    payee_id: '',
    payee_name: 'DGID Dakar',
    method: 'cash',
    destination_id: null,
    status: 'draft',
  })

  await injectAuth(page)
  await wireCommonMocks(page)

  await page.route('**/api/v1/disbursements', async (route, req) => {
    if (req.method() === 'POST') {
      await route.fulfill({ json: { success: true, data: createdDisbursement } })
    } else {
      await route.continue()
    }
  })

  await goToPaymentCenter(page)
  await openNewDisbursementModal(page)

  // Step 1 — select payee type "Autorité fiscale"
  await page.click('[data-testid="payee-type-tax_authority"]')
  await page.click('[data-testid="step-next"]')

  // Step 2 — free-text payee name (no typeahead for tax authority)
  const freeTextField = page.locator('[data-testid="payee-name-input"], input[placeholder*="payee"], input[placeholder*="bénéficiaire"]').first()
  await freeTextField.waitFor({ timeout: 5000 })
  await freeTextField.fill('DGID Dakar')
  await page.click('[data-testid="step-next"]')

  // Step 3 — amount
  await page.fill('[data-testid="amount-input"]', '50000')
  await page.click('[data-testid="step-next"]')

  // Step 4 — destination: cash (no bank account needed); pick or skip
  // For cash method destinations may be empty — the step may be skippable
  const noDestinationOption = page.locator('[data-testid="no-destination"], text=Aucun')
  const skipBtn = page.locator('[data-testid="step-skip"], [data-testid="step-next"]').first()
  if (await noDestinationOption.isVisible()) {
    await noDestinationOption.click()
  }
  await skipBtn.click()

  // Step 5 — method: cash
  await page.click('[data-testid="method-cash"]')

  // Submit
  await page.click('[data-testid="submit-btn"]')

  // Assert modal closed (success path)
  await expect(page.locator('[role="dialog"]')).toHaveCount(0, { timeout: 5000 })
})

// ─── Test 5: Misc / other ─────────────────────────────────────────────────────

test('PC-5: create misc/other disbursement — free-text payee, cash method', async ({ page }) => {
  test.skip(!E2E_ENABLED, 'Set E2E_ENABLED=1 to run live E2E tests')

  const createdDisbursement = makeDisbursement({
    payee_type: 'other',
    payee_id: '',
    payee_name: 'Réparation toiture',
    method: 'cash',
    destination_id: null,
    status: 'draft',
  })

  await injectAuth(page)
  await wireCommonMocks(page)

  await page.route('**/api/v1/disbursements', async (route, req) => {
    if (req.method() === 'POST') {
      await route.fulfill({ json: { success: true, data: createdDisbursement } })
    } else {
      await route.continue()
    }
  })

  await goToPaymentCenter(page)
  await openNewDisbursementModal(page)

  // Step 1 — select payee type "Autre"
  await page.click('[data-testid="payee-type-other"]')
  await page.click('[data-testid="step-next"]')

  // Step 2 — free-text
  const freeTextField = page.locator('[data-testid="payee-name-input"], input[placeholder*="payee"], input[placeholder*="bénéficiaire"]').first()
  await freeTextField.waitFor({ timeout: 5000 })
  await freeTextField.fill('Réparation toiture')
  await page.click('[data-testid="step-next"]')

  // Step 3 — amount
  await page.fill('[data-testid="amount-input"]', '25000')
  await page.click('[data-testid="step-next"]')

  // Step 4 — no destination needed for misc; skip or pick "none"
  const noDestinationOption = page.locator('[data-testid="no-destination"], text=Aucun')
  const nextOrSkip = page.locator('[data-testid="step-skip"], [data-testid="step-next"]').first()
  if (await noDestinationOption.isVisible()) {
    await noDestinationOption.click()
  }
  await nextOrSkip.click()

  // Step 5 — method: cash
  await page.click('[data-testid="method-cash"]')

  // Submit
  await page.click('[data-testid="submit-btn"]')

  await expect(page.locator('[role="dialog"]')).toHaveCount(0, { timeout: 5000 })
})

// ─── Test 6: Full lifecycle smoke ─────────────────────────────────────────────

test('PC-6: full lifecycle smoke — draft → pending_signature → deposited → confirmed → validated', async ({ page }) => {
  test.skip(!E2E_ENABLED, 'Set E2E_ENABLED=1 to run live E2E tests')

  // Start with one draft owner disbursement in the list
  const disbId = 'disb-lifecycle-001'

  // Mutable state so each PATCH returns the next status
  let currentStatus = 'draft'

  const disbByStatus = (status: string) =>
    makeDisbursement({
      id: disbId,
      status,
      payee_type: 'owner',
      payee_id: 'owner-e2e-001',
      payee_name: 'Moussa Diallo',
    })

  await injectAuth(page)

  // List returns whatever the current status is
  await page.route('**/api/v1/disbursements*', async (route, req) => {
    if (req.method() === 'GET' && req.url().includes('kpis')) {
      await route.fulfill({
        json: {
          success: true,
          data: {
            pending_signature_count: 0,
            pending_signature_total: 0,
            pending_deposit_count: 0,
            pending_deposit_total: 0,
            pending_confirmation_count: 0,
            pending_confirmation_total: 0,
            pending_validation_count: 0,
            pending_validation_total: 0,
            due_within_7d_count: 0,
            currency: 'XOF',
          },
        },
      })
    } else if (req.method() === 'GET') {
      const disb = disbByStatus(currentStatus)
      await route.fulfill({
        json: {
          success: true,
          data: { items: [disb], total_count: 1, page: 1, page_size: 20, total_pages: 1 },
        },
      })
    } else if (req.method() === 'PATCH') {
      // Transition: advance status based on action in body
      const body = JSON.parse(req.postData() ?? '{}')
      const actionMap: Record<string, string> = {
        request_signature: 'pending_signature',
        mark_deposited: 'deposited',
        confirm: 'confirmed',
        validate: 'validated',
      }
      if (body.action && actionMap[body.action]) {
        currentStatus = actionMap[body.action]
      }
      await route.fulfill({
        json: { success: true, data: disbByStatus(currentStatus) },
      })
    } else {
      await route.continue()
    }
  })

  await page.route('**/api/v1/owners*', async (route) => {
    await route.fulfill({
      json: {
        success: true,
        data: { owners: [sampleOwner], total_count: 1, page: 1, page_size: 50, total_pages: 1 },
      },
    })
  })

  await page.route('**/api/v1/payment-destinations*', async (route) => {
    await route.fulfill({ json: { success: true, data: { items: [sampleDestination], total_count: 1 } } })
  })

  await goToPaymentCenter(page)

  // Assert the draft row is visible
  const row = page.locator(`[data-testid="disbursement-row-${disbId}"]`)
  await expect(row).toBeVisible({ timeout: 5000 })

  // ── Transition 1: draft → pending_signature ──────────────────────────────

  // Open the action menu for the row
  await row.locator('[data-testid^="transition-menu-btn"]').click()
  const reqSigBtn = page.locator(`[data-testid="action-request-signature-${disbId}"]`)
  await expect(reqSigBtn).toBeVisible({ timeout: 3000 })
  await reqSigBtn.click()

  // Status badge should update to pending_signature
  await expect(row.locator(`text=pending_signature, text=En attente de signature`).or(
    row.locator('[data-status="pending_signature"]')
  )).toBeVisible({ timeout: 5000 })

  // ── Transition 2: pending_signature → deposited ──────────────────────────

  await row.locator('[data-testid^="transition-menu-btn"]').click()
  const markDepBtn = page.locator(`[data-testid="action-mark-deposited-${disbId}"]`)
  await expect(markDepBtn).toBeVisible({ timeout: 3000 })
  await markDepBtn.click()

  // Dialog asks for deposit document ID
  const dialog = page.locator('[role="dialog"][aria-label*="dépôt"], [role="dialog"]:has-text("Référence")').first()
  await dialog.waitFor({ timeout: 3000 })
  await page.fill('input[type="text"]', 'DOC-DEPOSIT-SENTINEL-001')
  await page.click('button:has-text("Confirmer")')

  await expect(row.locator('text=deposited, text=Déposé').or(
    row.locator('[data-status="deposited"]')
  )).toBeVisible({ timeout: 5000 })

  // ── Transition 3: deposited → confirmed ─────────────────────────────────

  await row.locator('[data-testid^="transition-menu-btn"]').click()
  const confirmBtn = page.locator(`[data-testid="action-confirm-${disbId}"]`)
  await expect(confirmBtn).toBeVisible({ timeout: 3000 })
  await confirmBtn.click()

  // Dialog asks for confirmation document ID
  const confirmDialog = page.locator('[role="dialog"]').last()
  await confirmDialog.waitFor({ timeout: 3000 })
  await page.fill('input[type="text"]', 'DOC-CONFIRM-001')
  await page.click('button:has-text("Confirmer")')

  await expect(row.locator('text=confirmed, text=Confirmé').or(
    row.locator('[data-status="confirmed"]')
  )).toBeVisible({ timeout: 5000 })

  // ── Transition 4: confirmed → validated ─────────────────────────────────

  await row.locator('[data-testid^="transition-menu-btn"]').click()
  const validateBtn = page.locator(`[data-testid="action-validate-${disbId}"]`)
  await expect(validateBtn).toBeVisible({ timeout: 3000 })
  await validateBtn.click()

  await expect(row.locator('text=validated, text=Validé').or(
    row.locator('[data-status="validated"]')
  )).toBeVisible({ timeout: 5000 })
})
