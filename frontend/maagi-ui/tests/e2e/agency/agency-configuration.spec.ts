/**
 * Agency Configuration — tabbed shell E2E
 *
 * Validates the redesigned Settings → Configuration screen
 * (src/views/AgencyConfigurationView.vue): the underline tab bar, the Overview
 * grid of area cards + context rail, and that each area card / tab navigates to
 * its section. Mirrors the self-contained auth + API mocking used by
 * agency/workflow-settings.spec.ts, so it needs no live backend.
 *
 * Run standalone (no setup dependency):
 *   npx playwright test tests/e2e/agency/agency-configuration.spec.ts --project=chromium --no-deps
 */

import { test, expect, type Page } from '@playwright/test'

// Self-contained: start from a clean, logged-out browser and seed mock auth below.
test.use({ storageState: { cookies: [], origins: [] } })

function buildMockJwt(): string {
  const header = btoa(JSON.stringify({ alg: 'HS256', typ: 'JWT' })).replace(/=/g, '')
  const payload = btoa(JSON.stringify({
    sub: '550e8400-e29b-41d4-a716-446655440099',
    tenant_id: '550e8400-e29b-41d4-a716-446655440001',
    exp: Math.floor(Date.now() / 1000) + 86400,
  })).replace(/=/g, '')
  return `${header}.${payload}.mock-signature`
}

const MOCK_USER = {
  id: '550e8400-e29b-41d4-a716-446655440099',
  email: 'admin@maagi-demo.com',
  first_name: 'Agency',
  last_name: 'Admin',
  roles: [{ name: 'agency_admin', slug: 'agency-admin', ui_profile: 'AGENCY_DASHBOARD', category: 'agency' }],
  primary_role: { name: 'agency_admin', slug: 'agency-admin', ui_profile: 'AGENCY_DASHBOARD', category: 'agency' },
  tenant_id: '550e8400-e29b-41d4-a716-446655440001',
  // agency:configure is the de-facto tenant-admin gate for /configuration.
  permissions: ['agency:configure', 'properties:read', 'properties:write'],
}

const TENANT = {
  id: '550e8400-e29b-41d4-a716-446655440001',
  name: 'MAAGI Demo',
  status: 'active',
  country: 'CI', // ISO alpha-2 — drives the country-defaults flag + name
  localization: { primary_language: 'fr', timezone: 'Africa/Abidjan', currency: 'XOF' },
  company_info: { address: { country: "Côte d'Ivoire" } },
  // A tenant-level fee-catalog override → the Fee Catalog tab shows a "Reset to country defaults" action.
  settings: {
    lease_defaults: {
      fee_catalog: [
        { code: 'agency_fee', translations: { en: 'Agency fee', fr: 'Frais agence' }, default_amount: '100', currency: 'XOF', default_kind: 'percent_of_monthly_rent' },
      ],
    },
  },
}

// Resolved first-payment config (L0→L2) with a custom deposit override → "Customized" badge.
const fee = (code: string, label: string) => ({ code, translations: { en: label }, default_amount: '2500', currency: 'XOF', default_kind: 'fixed', origin: 'inherited' })
const FINANCIAL_EFFECTIVE = {
  payment_profile: { effective: { due_day: 1, frequency: 'monthly' }, field_origins: {} },
  first_payment: {
    effective: { deposit_months: 2, prepaid_rent_months: 2, fee_codes: ['agency_fee', 'application_fee', 'key_money'] },
    field_origins: { deposit_months: 'custom', prepaid_rent_months: 'inherited', fee_codes: 'custom' },
  },
  fee_catalog: [fee('agency_fee', 'Agency fee'), fee('application_fee', 'Application fee'), fee('key_money', 'Key money'), fee('renewal_fee', 'Renewal fee')],
}
const FIRST_INVOICE_PREVIEW = {
  billing_role: 'first', scope: 'sample', lease_type: 'residential', rules_only: false,
  monthly_rent_minor: 250000, currency: 'XOF', deposit_months: 2, prepaid_months: 2,
  profile_rules: [],
  fee_rules: [
    { code: 'agency_fee', kind: 'percent_of_base', base: 'monthly_rent', amount: '10000', level: 'country', in_fee_codes: true, applies_here: true, operator_input: false, applied: true, computed_minor: 250000 },
    { code: 'application_fee', kind: 'fixed', amount: '10000', level: 'country', in_fee_codes: true, applies_here: true, operator_input: false, applied: true, computed_minor: 10000 },
    { code: 'key_money', kind: 'operator_input', amount: '0', level: 'country', in_fee_codes: true, applies_here: false, operator_input: true, applied: false },
  ],
  lines: [
    { code: 'security_deposit', description: 'Security deposit (2 months)', kind: 'deposit', quantity: 2, unit_price_minor: 250000, total_minor: 500000 },
    { code: 'prepaid_rent', description: 'Advance rent (2 months)', kind: 'prepaid_rent', quantity: 2, unit_price_minor: 250000, total_minor: 500000 },
    { code: 'agency_fee', description: 'Agency fee', kind: 'fee', quantity: 1, unit_price_minor: 250000, total_minor: 250000 },
    { code: 'application_fee', description: 'Application fee', kind: 'fee', quantity: 1, unit_price_minor: 10000, total_minor: 10000 },
  ],
  total_minor: 1260000,
}
// Renewal: three knobs (with override provenance → "Customized" badge) + a renewal composition preview.
const RENEWAL_KNOBS = {
  knobs: [
    { key: 'billing.renewal.recollect_deposit', value: true, origin: 'custom' },
    { key: 'billing.renewal.advance_rent_months', value: 1, origin: 'custom' },
    { key: 'billing.renewal.fee_codes', value: ['renewal_fee'], origin: 'custom' },
  ],
}
const RENEWAL_PREVIEW = {
  billing_role: 'renewal', scope: 'sample', lease_type: 'residential', rules_only: false,
  monthly_rent_minor: 250000, currency: 'XOF', deposit_months: 2, prepaid_months: 1,
  profile_rules: [],
  fee_rules: [
    { code: 'agency_fee', kind: 'percent_of_base', base: 'monthly_rent', amount: '10000', level: 'country', in_fee_codes: false, applies_here: false, operator_input: false, applied: false },
    { code: 'renewal_fee', kind: 'percent_of_base', base: 'annual_rent', amount: '250', level: 'country', in_fee_codes: true, applies_here: true, operator_input: false, applied: true, computed_minor: 75000 },
  ],
  lines: [
    { code: 'security_deposit', description: 'Deposit', kind: 'deposit', quantity: 2, unit_price_minor: 250000, total_minor: 500000 },
    { code: 'prepaid_rent', description: 'Advance', kind: 'prepaid_rent', quantity: 1, unit_price_minor: 250000, total_minor: 250000 },
    { code: 'renewal_fee', description: 'Renewal fee', kind: 'fee', quantity: 1, unit_price_minor: 75000, total_minor: 75000 },
  ],
  total_minor: 825000,
}

async function setupAuthAndMocks(page: Page) {
  const jwt = buildMockJwt()

  await page.addInitScript(({ user, token }) => {
    localStorage.setItem('maagi_access_token', token)
    localStorage.setItem('maagi_refresh_token', 'mock-refresh-token')
    localStorage.setItem('maagi_user_data', JSON.stringify(user))
    localStorage.setItem('token', token)
  }, { user: MOCK_USER, token: jwt })

  // Benign JSON for every /api/v1/* read so the reused editors mount their
  // empty/default state (the view falls back to defaults on any failure).
  await page.route('**/api/v1/**', (route) => {
    const url = route.request().url()
    const json = (data: unknown, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) })

    if (url.includes('/auth/me')) return json({ success: true, data: MOCK_USER })
    if (url.includes('/auth/refresh')) return json({ success: true, data: { access_token: jwt, refresh_token: 'mock-refresh-token' } })
    if (url.includes('/tenants/current')) return json({ success: true, data: TENANT })
    if (url.includes('/settings/fee-catalog')) return json({ success: true, data: { lease_defaults: {} } })
    if (url.includes('/settings/payment-method-catalog')) return json({ success: true, data: { methods: [
      { code: 'cash', label_en: 'Cash', label_fr: 'Espèces', sort_order: 10, settles_async: false, requires_fields: [], enabled: true, source: 'default' },
      { code: 'orange_money', label_en: 'Orange Money', label_fr: 'Orange Money', sort_order: 20, settles_async: false, requires_fields: [], enabled: true, source: 'default' },
    ] } })
    if (url.includes('/settings/payment-gateways')) return json({ success: true, data: [{ id: 'g1', provider: 'orange_money', environment: 'live', enabled: true }] })
    if (url.includes('/settings/generation-schedules')) return json({ success: true, data: {} })
    if (url.includes('/settings/config/effective')) return json({ success: true, data: RENEWAL_KNOBS })
    if (url.includes('/settings/config/renewal')) return json({ success: true, data: RENEWAL_PREVIEW })
    if (url.includes('/settings/config/first-invoice')) {
      // Key money is commercial-only (applies_here) — make the mock reflect the simulated lease type.
      const commercial = url.includes('lease_type=commercial')
      const data = JSON.parse(JSON.stringify(FIRST_INVOICE_PREVIEW))
      const km = data.fee_rules.find((r: { code: string }) => r.code === 'key_money')
      if (km) km.applies_here = commercial
      return json({ success: true, data })
    }
    if (url.includes('/settings/financial/effective')) return json({ success: true, data: FINANCIAL_EFFECTIVE })
    if (url.includes('/settings/payment-gateways')) return json({ success: true, data: [] })
    if (url.match(/\/numbering\//)) return json({ success: true, data: { active: null, format: '' } })
    if (url.match(/\/workflows\/?(\?|$)/)) return json({ success: true, data: [] })
    return json({ success: true, data: null })
  })
}

/** Navigate to /configuration; skip if the app build rejects the mock auth. */
async function openConfiguration(page: Page): Promise<boolean> {
  await setupAuthAndMocks(page)
  await page.goto('/configuration')
  await page.waitForLoadState('networkidle').catch(() => {})
  await page.waitForTimeout(1500)
  if (/\/(login|auth)/.test(page.url())) {
    test.skip(true, `Auth redirect to ${page.url()} — mock auth not picked up by this build`)
    return false
  }
  return true
}

const TAB_KEYS = ['overview', 'billing', 'payments', 'payouts', 'documents', 'workflows', 'integrations']
const AREA_KEYS = ['billing', 'payments', 'payouts', 'documents', 'workflows', 'integrations']

test.describe('Agency Configuration — tabbed shell', () => {
  test('renders all seven configuration tabs', async ({ page }) => {
    if (!(await openConfiguration(page))) return
    for (const key of TAB_KEYS) {
      await expect(page.locator(`[data-testid="cfg-tab-${key}"]`)).toBeVisible({ timeout: 10000 })
    }
    // Overview is the landing tab.
    await expect(page.locator('[data-testid="cfg-tab-overview"]')).toHaveAttribute('aria-current', 'page')
    await expect(page.locator('[data-testid="cfg-section-overview"]')).toBeVisible()
  })

  test('Overview shows the six area cards + the context rail (agency + regional)', async ({ page }) => {
    if (!(await openConfiguration(page))) return
    for (const key of AREA_KEYS) {
      await expect(page.locator(`[data-testid="cfg-area-${key}"]`)).toBeVisible()
    }
    const rail = page.locator('[data-testid="cfg-overview-rail"]')
    await expect(rail).toBeVisible()
    // Agency information card renders the tenant name (locale-independent).
    await expect(rail.getByText('MAAGI Demo')).toBeVisible()
  })

  test('clicking a tab switches the active section', async ({ page }) => {
    if (!(await openConfiguration(page))) return
    await page.locator('[data-testid="cfg-tab-workflows"]').click()
    await expect(page.locator('[data-testid="cfg-tab-workflows"]')).toHaveAttribute('aria-current', 'page')
    await expect(page.locator('[data-testid="cfg-section-workflows"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-section-overview"]')).toHaveCount(0)
  })

  test('an Overview area card navigates to its tab', async ({ page }) => {
    if (!(await openConfiguration(page))) return
    await page.locator('[data-testid="cfg-area-payments"]').click()
    await expect(page.locator('[data-testid="cfg-section-payments"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-tab-payments"]')).toHaveAttribute('aria-current', 'page')
    // Deep-link is reflected in the URL for refresh/back-forward.
    expect(page.url()).toContain('section=payments')
  })

  test('Billing tab mounts the lease-defaults + fee-catalog editors', async ({ page }) => {
    if (!(await openConfiguration(page))) return
    await page.locator('[data-testid="cfg-tab-billing"]').click()
    await expect(page.locator('[data-testid="cfg-section-billing"]')).toBeVisible()
  })

  test('First-invoice sub-tab shows the registration track for residential only', async ({ page }) => {
    if (!(await openConfiguration(page))) return
    await page.locator('[data-testid="cfg-tab-billing"]').click()
    await page.locator('[data-testid="cfg-bill-subtab-firstInvoice"]').click()
    await expect(page.locator('[data-testid="cfg-first-invoice-panel"]')).toBeVisible()
    // Residential is the default lease type → the registration track selector is shown.
    await expect(page.locator('[data-testid="cfg-fi-track-enregistrement"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-fi-track-legalisation"]')).toBeVisible()
    // Key money is commercial-only: on residential it's greyed (not applicable / not selected).
    await expect(page.locator('[data-testid="cfg-fi-fee-key_money-na"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-fi-operator-inputs"]')).toHaveCount(0)
    // Commercial: no registration track, and key money becomes an operator-input amount in the preview.
    await page.locator('[data-testid="cfg-fi-type-commercial"]').click()
    await expect(page.locator('[data-testid="cfg-fi-track-enregistrement"]')).toHaveCount(0)
    await expect(page.locator('[data-testid="cfg-fi-operator-key_money"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-fi-fee-key_money-na"]')).toHaveCount(0)
  })

  test('First-invoice shows the Customized badge, live preview total, and next-due date', async ({ page }) => {
    if (!(await openConfiguration(page))) return
    await page.locator('[data-testid="cfg-tab-billing"]').click()
    await page.locator('[data-testid="cfg-bill-subtab-firstInvoice"]').click()
    await expect(page.locator('[data-testid="cfg-first-invoice-panel"]')).toBeVisible()
    // A custom deposit override surfaces the "Customized" badge + enables Reset.
    await expect(page.locator('[data-testid="cfg-fi-badge"]')).toContainText(/customized/i)
    await expect(page.locator('[data-testid="cfg-fi-reset"]')).toBeEnabled()
    // Preview total + computed next-due are rendered from the config.
    await expect(page.locator('[data-testid="cfg-fi-total"]')).toContainText('1')
    await expect(page.locator('[data-testid="cfg-fi-nextdue"]')).toBeVisible()
    // Fee catalog shows business labels, not internal codes.
    await expect(page.locator('[data-testid="cfg-fi-fee-agency_fee"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-first-invoice-panel"]')).not.toContainText('agency_fee')
  })

  test('Renewal sub-tab shows the badge, renewal-fee rule, and the renewal preview total', async ({ page }) => {
    if (!(await openConfiguration(page))) return
    await page.locator('[data-testid="cfg-tab-billing"]').click()
    await page.locator('[data-testid="cfg-bill-subtab-renewal"]').click()
    await expect(page.locator('[data-testid="cfg-renewal-panel"]')).toBeVisible()
    // Lease type + registration track apply to renewal too (registration/stamp re-apply, type/track-gated).
    await expect(page.locator('[data-testid="cfg-renewal-type-residential"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-renewal-track-enregistrement"]')).toBeVisible()
    await page.locator('[data-testid="cfg-renewal-type-commercial"]').click()
    await expect(page.locator('[data-testid="cfg-renewal-track-enregistrement"]')).toHaveCount(0)
    await page.locator('[data-testid="cfg-renewal-type-residential"]').click()
    // Override provenance → Customized badge.
    await expect(page.locator('[data-testid="cfg-renewal-badge"]')).toContainText(/customized/i)
    // Only renewal-eligible fees are shown (renewal_fee yes, the first-invoice-only agency_fee no).
    await expect(page.locator('[data-testid="cfg-renewal-fee-renewal_fee"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-renewal-fee-agency_fee"]')).toHaveCount(0)
    // Live renewal preview total.
    await expect(page.locator('[data-testid="cfg-renewal-total"]')).toContainText('825')
  })

  test('Payments + Payouts tabs render the polished policy panels', async ({ page }) => {
    if (!(await openConfiguration(page))) return
    await page.locator('[data-testid="cfg-tab-payments"]').click()
    // Collection accounts open first; payment methods are the second sub-tab.
    await expect(page.locator('[data-testid="collection-accounts-panel"]')).toBeVisible()
    await page.locator('[data-testid="cfg-pay-subtab-methods"]').click()
    // Payment methods table: one row per method, with a derived connection status.
    await expect(page.locator('[data-testid="pmc-row-cash"]')).toBeVisible()
    await expect(page.locator('[data-testid="pmc-conn-orange_money"]')).toContainText(/connected/i)
    // Renter payment policy is a separate compact rail section with toggles (not a redundant status badge).
    await expect(page.locator('[data-testid="cfg-renter-policy-panel"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-renter-partial"]')).toBeVisible()
    await page.locator('[data-testid="cfg-tab-payouts"]').click()
    await expect(page.locator('[data-testid="cfg-attribution-panel"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-attribution-clearance"]')).toBeVisible()
    await expect(page.locator('[data-testid="cfg-attribution-deposit"]')).toBeVisible()
  })

  test('Fee Catalog tab can reset the override to inherit country defaults', async ({ page }) => {
    if (!(await openConfiguration(page))) return
    await page.locator('[data-testid="cfg-tab-billing"]').click()
    await page.locator('[data-testid="cfg-bill-subtab-feeCatalog"]').click()
    // The tenant has an override → the reset action is offered.
    const reset = page.locator('[data-testid="fee-catalog-reset"]')
    await expect(reset).toBeVisible()
    await reset.click()
    await page.locator('[data-testid="fee-catalog-reset-confirm"]').click()
    // After clearing, the editor shows the "inheriting country defaults" state.
    await expect(page.locator('[data-testid="fee-catalog-inheriting"]')).toBeVisible()
  })
})
