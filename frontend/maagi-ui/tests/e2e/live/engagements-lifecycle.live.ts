/**
 * Live end-to-end (real dev backend, no mocks): the engagement ("mandat") lifecycle in the agency UI,
 * signed in as the KCRA agency admin.
 *
 *   npx playwright test --project=live tests/e2e/live/engagements-lifecycle.live.ts
 *
 * Env: LIVE_API_BASE (http://localhost:8080), LIVE_ENGAGEMENT_EMAIL (admin@kcra.com), LIVE_PASSWORD
 * (password123), LIVE_ENGAGEMENT_PROPERTY (optional property id to force).
 *
 * Scenarios (serial): 1 create a draft rental engagement with two-band tiered commission; 2 activate from
 * the row kebab menu (KPI + row update without reload); 3 replace the active one (confirmation dialog,
 * previous becomes Closed ending yesterday); 4 schedule a future one, unschedule it (draft), close it;
 * 5 set then clear the end date (PATCH end_date null); 6 French wording (?locale=fr); 7 close from the
 * detail page through the close dialog (end date defaults to today).
 *
 * Test data and clean-up:
 *  - Property: an active test fixture property "E2E Lease Bldg <n>" (left by earlier e2e runs) that has
 *    no open (non-closed) rental engagement, so no real KCRA property is touched. Inactive properties
 *    can't take a new engagement (the form's picker leaves them out). Override with
 *    LIVE_ENGAGEMENT_PROPERTY. The test skips when none qualifies.
 *  - Every engagement it creates carries the note "E2E engagement test <run id>".
 *  - The property starts without an open rental engagement, so the run ends by closing everything it
 *    created (also in afterAll via the API when a scenario failed midway). Result: only extra Closed
 *    records on that property; re-runnable any number of times.
 */
import { expect, test, type APIRequestContext, type Page } from '@playwright/test'

const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const EMAIL = process.env.LIVE_ENGAGEMENT_EMAIL || 'admin@kcra.com'
const PASSWORD = process.env.LIVE_PASSWORD || 'password123'
const RUN_ID = Date.now().toString(36)
const NOTE = `E2E engagement test ${RUN_ID}`

const ymd = (d: Date) =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
const addDays = (n: number) => {
  const d = new Date()
  d.setDate(d.getDate() + n)
  return ymd(d)
}

interface Eng { id: string; reference?: string; status: string; engagement_type: string; end_date?: string | null; notes?: string }
interface PropRow { property_id: string; property_title: string; engagements: Eng[] }

test.describe.configure({ mode: 'serial' })

test.describe('engagement lifecycle (KCRA agency, live)', () => {
  let token = ''
  let property = { id: '', title: '' }
  const created: string[] = [] // engagement ids made by this run
  let first = { id: '', ref: '' }
  let second = { id: '', ref: '' }
  let third = { id: '', ref: '' }
  let ctx: APIRequestContext

  const auth = () => ({ Authorization: `Bearer ${token}` })

  async function apiGet(path: string) {
    return (await (await ctx.get(`${API}/api/v1${path}`, { headers: auth() })).json()).data
  }

  async function login(page: Page) {
    await page.goto('/login')
    await page.fill('#identifier', EMAIL)
    await page.keyboard.press('Enter')
    await page.locator('input[type=password]').fill(PASSWORD)
    await page.keyboard.press('Enter')
    await page.waitForURL((u) => !u.pathname.includes('login'), { timeout: 20_000 })
  }

  /** Creates through the form; returns after the redirect to the detail page. */
  async function fillAndSubmit(page: Page, opts: { start: string; commission: 'tiered' | 'percent'; submit: 'save' | 'activate' }) {
    await page.goto(`/engagements/create?property_id=${property.id}&type=rental`)
    await expect(page.locator('#eng-start-date')).toBeVisible()
    // The picker loads every property (all pages), so the preselected one shows by name.
    await expect(page.getByRole('combobox', { name: /^Property/ })).toHaveValue(property.title)
    await page.waitForLoadState('networkidle')
    await page.fill('#eng-start-date', opts.start)
    if (opts.commission === 'tiered') {
      await page.locator('input[name="commission-type"][value="tiered"]').check()
      await page.fill('#tier-limit-0', '1000000')
      await page.fill('#tier-rate-0', '8')
      await page.fill('#tier-rate-1', '5')
      await page.locator('input[name="commission-tier-mode"][value="flat_by_band"]').check()
    } else {
      await page.fill('#commission-rate', '7')
    }
    await page.fill('#eng-notes', NOTE)
    await page.getByTestId(opts.submit).click()
  }

  async function detailIdentity(page: Page) {
    await page.waitForURL(/\/engagements\/[0-9a-f-]{36}$/)
    const id = page.url().split('/').pop() as string
    created.push(id)
    const h1 = page.locator('h1.text-2xl')
    await expect(h1).toContainText('ENG-')
    const ref = ((await h1.innerText()).match(/ENG-[\w-]+/) as RegExpMatchArray)[0]
    return { id, ref }
  }

  async function openPropertyRow(page: Page) {
    await page.goto('/engagements')
    await page.getByTestId('engagement-search').fill(property.title)
    return expandPropertyRow(page)
  }

  async function expandPropertyRow(page: Page) {
    const row = page.getByTestId(`property-row-${property.id}`)
    await expect(row).toBeVisible()
    const toggle = row.locator('button[aria-expanded]').first()
    if ((await toggle.getAttribute('aria-expanded')) !== 'true') await toggle.click()
    return row
  }

  /** The close dialog: confirm with its default end date (today), or with a chosen one. */
  async function closeViaDialog(page: Page, endDate?: string) {
    await page.getByTestId('close').click()
    await expect(page.getByTestId('close-dialog')).toBeVisible()
    if (endDate) await page.getByTestId('close-end-date').fill(endDate)
    else await expect(page.getByTestId('close-end-date')).toHaveValue(addDays(0))
    await page.getByTestId('close-confirm').click()
    await expect(page.getByTestId('close-dialog')).toBeHidden()
  }

  const endDateValue = (page: Page) => page.locator('dl > div').filter({ hasText: 'End Date' }).locator('dd')

  const kpiValue = async (page: Page, key: string) =>
    Number((await page.getByTestId(`kpi-${key}`).getByTestId('kpi-value').innerText()).trim())

  test.beforeAll(async ({ playwright }) => {
    ctx = await playwright.request.newContext()
    const res = await ctx.post(`${API}/api/v1/auth/login`, { data: { email: EMAIL, password: PASSWORD } })
    token = (await res.json()).data.access_token
    const forced = process.env.LIVE_ENGAGEMENT_PROPERTY
    const rows: PropRow[] = (await apiGet('/engagements/properties?q=E2E%20Lease%20Bldg&page_size=100')).items
    const free = rows.filter(
      (r) => (!forced || r.property_id === forced) && !r.engagements.some((e) => e.engagement_type === 'rental' && e.status !== 'closed')
    )
    test.skip(free.length === 0, 'no property without an open rental engagement is available')
    property = { id: free[0].property_id, title: free[0].property_title }
  })

  test.afterAll(async () => {
    // Safety net when a scenario failed midway: close whatever this run left open.
    for (const id of created) {
      const e = await apiGet(`/engagements/${id}`).catch(() => null)
      if (e && e.status !== 'closed') {
        await ctx.patch(`${API}/api/v1/engagements/${id}`, { headers: auth(), data: { action: 'close' } })
      }
    }
    await ctx.dispose()
  })

  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('1. create a tiered rental engagement as draft', async ({ page }) => {
    await fillAndSubmit(page, { start: addDays(-30), commission: 'tiered', submit: 'save' })
    first = await detailIdentity(page)
    await expect(page.getByText('Draft', { exact: true }).first()).toBeVisible()
    // Tier summary on the detail page: both band rates are shown.
    const terms = page.getByTestId('current-terms')
    await expect(terms).toContainText('8')
    await expect(terms).toContainText('5')
    await expect(page.getByTestId('commission-summary')).toContainText('8')

    const row = await openPropertyRow(page)
    const line = row.locator('tr', { hasText: first.ref })
    await expect(line).toContainText('Draft')
  })

  test('2. activate from the row kebab menu without a reload', async ({ page }) => {
    const row = await openPropertyRow(page)
    const before = await kpiValue(page, 'active')
    const draftBefore = await kpiValue(page, 'draft')
    await page.evaluate(() => ((window as unknown as { __noReload: boolean }).__noReload = true))
    await row.locator('tr', { hasText: first.ref }).getByTestId('row-actions').click()
    await page.getByTestId('action-activate').click()
    await expect.poll(() => kpiValue(page, 'active')).toBe(before + 1)
    await expect.poll(() => kpiValue(page, 'draft')).toBe(draftBefore - 1)
    // Same document: the page refreshed itself, it was not reloaded.
    expect(await page.evaluate(() => (window as unknown as { __noReload?: boolean }).__noReload)).toBe(true)
    // The refresh happens in place: the expanded property row stays open.
    await expect(row.locator('tr', { hasText: first.ref })).toContainText('Active')
  })

  test('3. replace the active engagement', async ({ page }) => {
    await fillAndSubmit(page, { start: addDays(0), commission: 'percent', submit: 'activate' })
    await expect(page.getByTestId('activation-notice')).toBeVisible()
    await page.getByTestId('confirm-replace').click()
    second = await detailIdentity(page)
    await expect(page.getByText('Active', { exact: true }).first()).toBeVisible()
    // Leases of the property are listed on the new engagement's detail page.
    await expect(page.getByTestId('section-leases')).toBeVisible()

    const row = await openPropertyRow(page)
    await expect(row.locator('tr', { hasText: second.ref })).toContainText('Active')
    await expect(row.locator('tr', { hasText: first.ref })).toContainText('Closed')

    const old: Eng = await apiGet(`/engagements/${first.id}`)
    expect(old.status).toBe('closed')
    expect((old.end_date || '').slice(0, 10)).toBe(addDays(-1))
    await page.goto(`/engagements/${first.id}`)
    await expect(page.getByText('Closed', { exact: true }).first()).toBeVisible()
  })

  test('4. schedule a future engagement, unschedule, close', async ({ page }) => {
    await fillAndSubmit(page, { start: addDays(30), commission: 'percent', submit: 'activate' })
    third = await detailIdentity(page)
    await expect(page.getByText('Scheduled', { exact: true }).first()).toBeVisible()
    await expect(page.getByTestId('starts-on')).toBeVisible()
    // the current engagement is untouched by a future handover
    expect((await apiGet(`/engagements/${second.id}`)).status).toBe('active')

    await page.getByTestId('unschedule').click()
    await expect(page.getByText('Draft', { exact: true }).first()).toBeVisible()
    // Draft with a start date still to come: nothing to pick, it ends at its start.
    await page.getByTestId('close').click()
    await expect(page.getByTestId('close-dialog')).toBeVisible()
    await expect(page.getByTestId('close-end-date')).toHaveCount(0)
    await page.getByTestId('close-confirm').click()
    await expect(page.getByText('Closed', { exact: true }).first()).toBeVisible()
    await expect.poll(async () => ((await apiGet(`/engagements/${third.id}`)).end_date || '').slice(0, 10)).toBe(addDays(30))
  })

  test('5. set then clear the end date', async ({ page }) => {
    await page.goto(`/engagements/${second.id}/edit`)
    await expect(page.locator('#eng-end-mode')).toBeVisible()
    await page.selectOption('#eng-end-mode', 'date')
    await page.locator('input[type=date][aria-label]').fill(addDays(60))
    await page.getByTestId('save').click()
    await page.waitForURL(new RegExp(`/engagements/${second.id}$`))
    await expect(endDateValue(page)).not.toHaveText('Open-ended')
    await expect(endDateValue(page)).toContainText('2027')
    expect(((await apiGet(`/engagements/${second.id}`)).end_date || '').slice(0, 10)).toBe(addDays(60))

    await page.goto(`/engagements/${second.id}/edit`)
    await expect(page.locator('#eng-end-mode')).toHaveValue('date')
    await page.selectOption('#eng-end-mode', 'open')
    await page.getByTestId('save').click()
    await page.waitForURL(new RegExp(`/engagements/${second.id}$`))
    await expect(endDateValue(page)).toHaveText('Open-ended')
    expect((await apiGet(`/engagements/${second.id}`)).end_date ?? null).toBeNull()
  })

  test('6. French wording', async ({ browser }) => {
    // The only language switch is the account preference (the header switcher is not on the agency
    // layout, and saving it would change the shared KCRA admin account). So a fresh browser context
    // is served the login / profile responses with preferred_language = fr; nothing is saved.
    const context = await browser.newContext({ locale: 'fr-FR', viewport: { width: 1440, height: 1100 } })
    const page = await context.newPage()
    const forceFrench = (node: unknown): unknown => {
      if (Array.isArray(node)) return node.map(forceFrench)
      if (node && typeof node === 'object') {
        return Object.fromEntries(
          Object.entries(node).map(([k, v]) => [k, k === 'preferred_language' ? 'fr' : forceFrench(v)])
        )
      }
      return node
    }
    await page.route(/\/api\/v1\/(auth\/login|users\/profile)(\?.*)?$/, async (route) => {
      if (route.request().method() === 'PUT') return route.fulfill({ status: 200, contentType: 'application/json', body: '{"success":true,"data":{}}' })
      const res = await route.fetch()
      let body = await res.text()
      try { body = JSON.stringify(forceFrench(JSON.parse(body))) } catch { /* not JSON */ }
      return route.fulfill({ response: res, body })
    })
    try {
      await login(page)
      await page.goto(`/engagements/${second.id}`)
      await expect(page.locator('h1.text-2xl')).toContainText('Mandat ENG-')
      await expect(page.getByText('Actif', { exact: true }).first()).toBeVisible()
      await page.goto('/engagements')
      await expect(page.locator('h1.text-2xl')).toContainText('Mandats')
    } finally {
      await context.close()
    }
  })

  test('7. clean-up: close what the run created', async ({ page }) => {
    await page.goto(`/engagements/${second.id}`)
    await closeViaDialog(page)
    await expect(page.getByText('Closed', { exact: true }).first()).toBeVisible()
    await expect(endDateValue(page)).not.toHaveText('Open-ended')
    // The dialog's default is the user's calendar day; the sent date is what is stored.
    await expect.poll(async () => ((await apiGet(`/engagements/${second.id}`)).end_date || '').slice(0, 10)).toBe(addDays(0))
    // The page already lists the replaced engagement as Closed, so wait on the API, not the text.
    for (const id of [first.id, second.id, third.id]) {
      await expect.poll(async () => (await apiGet(`/engagements/${id}`)).status).toBe('closed')
    }
  })
})
