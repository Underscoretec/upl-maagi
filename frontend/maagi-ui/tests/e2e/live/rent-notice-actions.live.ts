/**
 * Live end-to-end (real dev backend): an agency administrator works with the official rent notice
 * from the invoice page, and switches what documents print about the agency.
 *
 *   npx playwright test --project=live tests/e2e/live/rent-notice-actions.live.ts
 *
 * Env: LIVE_API_BASE (http://localhost:8080), LIVE_PASSWORD, LIVE_NOTICE_AGENCY_EMAIL: the admin of a
 * test agency with issued rent notices (default admin@e2e-agency.test). The test regenerates one
 * notice's PDF and leaves the agency's document settings as it found them.
 * Optional LIVE_SCREENSHOT_DIR: where to save screenshots.
 */
import { expect, test, type Page } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const ADMIN = process.env.LIVE_NOTICE_AGENCY_EMAIL || 'admin@e2e-agency.test'
const SHOTS = process.env.LIVE_SCREENSHOT_DIR || ''

let token = ''
let invoiceId = ''
let noticeNumber = ''

async function signIn(page: Page): Promise<void> {
  await page.goto('/login')
  await page.fill('#identifier', ADMIN)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })
}

async function shot(page: Page, name: string) {
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/${name}.png`, fullPage: true })
}

test.beforeAll(async ({ request }) => {
  const res = await request.post(`${API}/api/v1/auth/login`, { data: { email: ADMIN, password: PASSWORD } })
  test.skip(!res.ok(), `${ADMIN} cannot sign in on this environment`)
  token = (await res.json()).data.access_token
  const list = await request.get(`${API}/api/v1/rent-notices?latest_per_lease=false&page_size=100`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  const notice = ((await list.json()).data.items as { invoice_id: string | null; statement_number: string }[]).find(
    (n) => n.invoice_id
  )
  test.skip(!notice, `${ADMIN}'s agency has no rent notice with an invoice`)
  invoiceId = notice!.invoice_id!
  noticeNumber = notice!.statement_number
})

test('invoice page: the issued rent notice can be opened and regenerated', async ({ page }) => {
  await signIn(page)
  await page.goto(`/financial/invoices/${invoiceId}`)
  const card = page.getByTestId('rent-notice-card')
  await expect(card).toBeVisible()
  await expect(page.getByTestId('rent-notice-number')).toContainText(noticeNumber)

  const opened = page.waitForResponse((r) => r.url().includes('/document/content') && r.status() === 200)
  await page.getByTestId('rent-notice-open').click()
  await opened
  await expect(page.locator('iframe')).toBeVisible()
  await page.keyboard.press('Escape')
  await page.goto(`/financial/invoices/${invoiceId}`)

  await page.getByTestId('rent-notice-regenerate').click()
  await expect(page.getByTestId('rent-notice-confirm')).toBeVisible()
  const regenerated = page.waitForResponse(
    (r) => /\/api\/v1\/rent-notices\/[^/]+$/.test(r.url()) && r.request().method() === 'PATCH'
  )
  await page.getByTestId('rent-notice-confirm-yes').click()
  expect((await regenerated).status()).toBe(200)
  await expect(page.getByTestId('rent-notice-message')).toBeVisible()
  await shot(page, 'rent-notice-card')
})

test('documents settings: the two print switches show and save', async ({ page }) => {
  await signIn(page)
  await page.goto('/configuration?section=documents')
  await page.getByTestId('cfg-doc-subtab-templates').click()
  const panel = page.getByTestId('document-print-settings')
  await expect(panel).toBeVisible()
  const legal = panel.getByTestId('docprint-legal-line')
  const before = await legal.getAttribute('aria-checked')

  for (const value of [before === 'true' ? 'false' : 'true', before]) {
    await legal.click()
    await expect(legal).toHaveAttribute('aria-checked', value!)
    await panel.getByTestId('docprint-save').click()
    // The change reason dialog.
    const reason = page.getByRole('dialog').locator('textarea, input[type=text]').first()
    await reason.fill('Live test of the document print settings')
    const saved = page.waitForResponse((r) => r.url().endsWith('/api/v1/settings/config') && r.request().method() === 'PATCH')
    await page.getByRole('dialog').getByRole('button', { name: /save|confirm|enregistrer/i }).last().click()
    expect((await saved).status()).toBe(200)
    await expect(panel.getByTestId('docprint-saved')).toBeVisible()
  }
  await shot(page, 'document-print-settings')
})
