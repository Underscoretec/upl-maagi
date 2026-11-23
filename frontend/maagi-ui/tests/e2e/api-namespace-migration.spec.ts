/**
 * API namespace migration — e2e guard
 *
 * Verifies the `/admin/*` (Part A) + `/settings/*` (Part B) namespace migration
 * from the browser: as the admin & settings screens load, every `/api/v1/*`
 * request they fire must use the NEW paths and NEVER the retired ones. Because
 * the migration is a hard cut (the old routes 404), a single missed frontend
 * caller is exactly the regression this test catches.
 *
 * Proposal: docs/proposals/api-simplification/admin-prefix-and-settings-namespace.md
 *
 * Prereqs (same as the other e2e specs): the dev server (localhost:5173) and the
 * API must be running against a seeded DB. Run:
 *   npx playwright test tests/e2e/api-namespace-migration.spec.ts --project=chromium
 */

import { test, expect, type Page, type Request, type Response } from '@playwright/test'

// This spec logs in inline (below), so it does NOT depend on the shared
// `setup` project / stored auth state. Start every test from a clean, logged-out
// browser. Run it without the setup dependency:
//   npx playwright test tests/e2e/api-namespace-migration.spec.ts --project=chromium --no-deps
test.use({ storageState: { cookies: [], origins: [] } })

// Credentials come from the environment — no secrets committed in the spec
// (same pattern the config already uses for PLAYWRIGHT_BASE_URL). The fallbacks
// are the DOCUMENTED local-dev values (see CLAUDE.md "Default Test Users"), so the
// test runs out-of-the-box against a seeded dev DB; CI should set E2E_PASSWORD
// (and the *_EMAIL vars if its users differ).
const PASSWORD = process.env.E2E_PASSWORD ?? 'password123'
const SYSADMIN = process.env.E2E_SYSADMIN_EMAIL ?? 'sysadmin@maagi.com' // platform admin — cross-tenant admin screens
const AGENCY_ADMIN = process.env.E2E_AGENCY_ADMIN_EMAIL ?? 'admin@maagi-demo.com' // agency admin — owns tenant settings

/** A retired path that must NOT be called anymore (old → new). */
interface Retired {
  test: (method: string, path: string) => boolean
  was: string
  now: string
}

// `path` is the URL pathname (no origin, no query). Only the paths this
// migration actually moved are listed; everything else is untouched.
const RETIRED: Retired[] = [
  // Part B — tenant self-service config → /settings/*
  { test: (_m, p) => /^\/api\/v1\/config(\/|$)/.test(p), was: '/config/*', now: '/settings/config/*' },
  { test: (_m, p) => /^\/api\/v1\/customizations\//.test(p), was: '/customizations/*', now: '/settings/*' },
  { test: (_m, p) => /^\/api\/v1\/workflows(\/|$)/.test(p), was: '/workflows (tenant overrides)', now: '/settings/workflows' },
  { test: (_m, p) => /^\/api\/v1\/documents\/brand-settings/.test(p), was: '/documents/brand-settings', now: '/settings/brand' },
  {
    test: (_m, p) =>
      /^\/api\/v1\/tenants\/current\/(lease-defaults|fee-catalog|renter-payment-policy|control-center-close|generation-schedules|payment-method-catalog|renter-document-culture|accounting-settings|payment-gateways)/.test(p),
    was: '/tenants/current/<config>',
    now: '/settings/<config>',
  },
  // Part A — platform admin → /admin/*
  // Bare GET /api/v1/tenants (the admin list) moved; POST /api/v1/tenants (create) STAYS,
  // so this only flags the GET.
  { test: (m, p) => m === 'GET' && p === '/api/v1/tenants', was: 'GET /tenants (list)', now: '/admin/tenants' },
  { test: (_m, p) => /^\/api\/v1\/tenants\/(search|stats)(\/|$)/.test(p), was: '/tenants/{search,stats}', now: '/admin/tenants/*' },
  { test: (_m, p) => /^\/api\/v1\/tenants\/onboarding\/(active|metrics)/.test(p), was: '/tenants/onboarding/*', now: '/admin/tenants/onboarding/*' },
  { test: (_m, p) => /^\/api\/v1\/outbox\/dead-letter/.test(p), was: '/outbox/dead-letter', now: '/admin/outbox/dlq' },
  { test: (_m, p) => /^\/api\/v1\/events\/catalog/.test(p), was: '/events/catalog', now: '/admin/events/catalog' },
  { test: (_m, p) => /^\/api\/v1\/admin\/workflow-definitions/.test(p), was: '/admin/workflow-definitions', now: '/admin/config/workflow-definitions' },
]

interface Captured {
  method: string
  path: string
  url: string
  status?: number
}

function startRecorder(page: Page): Captured[] {
  const captured: Captured[] = []
  const byUrl = new Map<string, Captured>()
  const pathOf = (url: string) => {
    try {
      return new URL(url).pathname
    } catch {
      return url
    }
  }
  page.on('request', (r: Request) => {
    const url = r.url()
    if (!url.includes('/api/v1/')) return
    const entry: Captured = { method: r.method(), path: pathOf(url), url }
    captured.push(entry)
    byUrl.set(r.method() + ' ' + url, entry)
  })
  page.on('response', (res: Response) => {
    const url = res.url()
    if (!url.includes('/api/v1/')) return
    const entry = byUrl.get(res.request().method() + ' ' + url)
    if (entry) entry.status = res.status()
  })
  return captured
}

async function login(page: Page, email: string): Promise<void> {
  // Identifier-first flow (UnifiedLoginView): #identifier → Continue → #password.
  await page.goto('/login')
  const identifier = page.locator('#identifier')
  await identifier.waitFor({ state: 'visible', timeout: 15000 })
  await identifier.fill(email)
  await identifier.press('Enter') // submits the identifier step → reveals the password step
  const password = page.locator('#password')
  await password.waitFor({ state: 'visible', timeout: 15000 })
  await password.fill(PASSWORD)
  await password.press('Enter')
  // Landing route varies by role (/dashboard, /agency/overview, /system/..., a portal);
  // just wait until we've navigated away from /login.
  await page.waitForURL((url) => !url.pathname.includes('/login'), { timeout: 20000 })
  await page.waitForLoadState('networkidle').catch(() => {})
}

/** Visit a route and let its data loads settle. */
async function visit(page: Page, path: string): Promise<void> {
  await page.goto(path)
  await page.waitForLoadState('networkidle').catch(() => {})
  await page.waitForTimeout(800)
}

function assertNoRetired(captured: Captured[]): void {
  for (const r of RETIRED) {
    const hit = captured.find((c) => r.test(c.method, c.path))
    expect(
      hit,
      `Retired API path still called: ${r.was} → should be ${r.now}. Offending request: ${hit?.method} ${hit?.path}`,
    ).toBeUndefined()
  }
}

/** None of the migrated `/admin/*` or `/settings/*` calls should 404 (hard cut landed). */
function assertNoMigratedNotFound(captured: Captured[]): void {
  const notFound = captured.filter(
    (c) => c.status === 404 && /^\/api\/v1\/(admin|settings)\//.test(c.path),
  )
  expect(
    notFound,
    `Migrated paths returned 404 (missing/renamed route?): ${notFound.map((c) => c.path).join(', ')}`,
  ).toHaveLength(0)
}

test.describe('API namespace migration — frontend uses the new /admin and /settings paths', () => {
  test('platform-admin tenant screens call /api/v1/admin/* (not the old /tenants admin paths)', async ({ page }) => {
    const captured = startRecorder(page)
    await login(page, SYSADMIN)

    // Admin tenant management (list) + the platform stats/health surfaces.
    await visit(page, '/tenants')
    await visit(page, '/system/tenant-statistics')
    await visit(page, '/system/tenant-health')

    const adminCalls = captured.filter((c) => c.path.startsWith('/api/v1/admin/'))
    console.log('admin/* calls:', adminCalls.map((c) => `${c.method} ${c.path}`))

    // Positive: the migrated admin surface is actually exercised.
    expect(
      adminCalls.some((c) => /^\/api\/v1\/admin\/tenants/.test(c.path)),
      'expected the tenant-management screen to call /api/v1/admin/tenants*',
    ).toBeTruthy()

    assertNoRetired(captured)
    assertNoMigratedNotFound(captured)
  })

  test('tenant settings screens call /api/v1/settings/* (not /config, /customizations, /tenants/current/<config>, /documents/brand-settings)', async ({ page }) => {
    const captured = startRecorder(page)
    await login(page, AGENCY_ADMIN)

    // The config inspector + the tenant settings surfaces.
    await visit(page, '/system/config')
    await visit(page, '/settings/customizations/financial')
    await visit(page, '/settings/customizations/schemas')
    await visit(page, '/settings/payment-gateways')
    await visit(page, '/settings/accounting')

    const settingsCalls = captured.filter((c) => c.path.startsWith('/api/v1/settings/'))
    console.log('settings/* calls:', settingsCalls.map((c) => `${c.method} ${c.path}`))

    // Positive: at least one real /settings/* call fired (screens loaded their config).
    expect(
      settingsCalls.length,
      'expected the settings screens to call /api/v1/settings/* at least once',
    ).toBeGreaterThan(0)

    assertNoRetired(captured)
    assertNoMigratedNotFound(captured)
  })
})
