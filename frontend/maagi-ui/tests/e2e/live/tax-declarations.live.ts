/**
 * Live end-to-end (real dev backend, no mocks): the old yearly records screen (formerly Declarations) pages, searches, filters and
 * counts on the server. The spec creates 23 declarations for fiscal year 2031 (a year no agency uses
 * yet) on the agency's first taxpayers, checks the API and the screen, then deletes them.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-declarations.live.ts
 *   LIVE_SESSION_FILE=login.json npx playwright test --project=live tests/e2e/live/tax-declarations.live.ts
 *
 * Env: LIVE_API_BASE (http://localhost:8080), LIVE_ADMIN_EMAIL (admin@e2e-agency.test), LIVE_PASSWORD
 * or LIVE_SESSION_FILE (see support/session.ts). The agency needs at least 23 taxpayers.
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

const YEAR = 2031
const COUNT = 23
const NORTH = 'E2E Centre Nord'
const SOUTH = 'E2E Centre Sud'

let session: LiveSession
const created: { id: string; ownerName: string; center: string }[] = []

/** Lower-case and strip accents, as a person would type a name in the search box. */
function plain(s: string): string {
  return s.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const existing = await (await c.get(`/tax/declarations?year=${YEAR}&page_size=1`)).json()
  test.skip(existing.data.total > 0, `the agency already has declarations for ${YEAR}`)
  const accounts = (await (await c.get('/tax/accounts?page_size=50')).json()).data.items as { id: string; owner_name?: string }[]
  const named = accounts.filter((a) => (a.owner_name ?? '').trim().length > 3)
  test.skip(named.length < COUNT, `the agency has fewer than ${COUNT} named taxpayers`)
  for (let i = 0; i < COUNT; i++) {
    const center = i % 3 === 0 ? SOUTH : NORTH
    const res = await c.post('/tax/declarations', {
      tax_account_id: named[i].id, tax_year: YEAR, tax_center: center,
      declared_amount: { amount: 100_000 + i, currency: 'XOF' }, notes: 'Live test (deleted after the run)',
    })
    expect(res.ok(), await res.text()).toBeTruthy()
    created.push({ id: (await res.json()).data.id, ownerName: named[i].owner_name!.trim(), center })
  }
})

test.afterAll(async ({ request }) => {
  if (!session) return
  const c = api(request, session)
  for (const d of created) await c.del(`/tax/declarations/${d.id}`)
})

test('the API pages, searches, filters and counts', async ({ request }) => {
  const c = api(request, session)
  const page1 = (await (await c.get(`/tax/declarations?year=${YEAR}&page=1&page_size=10`)).json()).data
  expect(page1.total).toBe(COUNT)
  expect(page1.items).toHaveLength(10)
  expect(page1.has_next).toBe(true)
  const counts = page1.status_counts
  expect(counts.paid + counts.partial + counts.due + counts.overdue).toBe(COUNT)
  expect(page1.tax_centers).toEqual(expect.arrayContaining([NORTH, SOUTH]))

  const page3 = (await (await c.get(`/tax/declarations?year=${YEAR}&page=3&page_size=10`)).json()).data
  expect(page3.items).toHaveLength(3)
  expect(page3.has_next).toBe(false)
  const ids = new Set([...page1.items, ...page3.items].map((d: { id: string }) => d.id))
  expect(ids.size).toBe(13)

  const south = (await (await c.get(`/tax/declarations?year=${YEAR}&tax_center=${encodeURIComponent(SOUTH)}&page_size=50`)).json()).data
  expect(south.total).toBe(created.filter((d) => d.center === SOUTH).length)

  const target = created[5]
  const found = (await (await c.get(`/tax/declarations?year=${YEAR}&search=${encodeURIComponent(plain(target.ownerName))}&page_size=50`)).json()).data
  expect(found.items.map((d: { id: string }) => d.id)).toContain(target.id)
  for (const d of found.items) expect(plain(`${d.owner_name}`)).toContain(plain(target.ownerName))

  const bad = await c.get(`/tax/declarations?year=${YEAR}&status=maybe`)
  expect(bad.status()).toBe(400)
  expect(JSON.stringify(await bad.json())).toContain('tax.declarations.invalid_status')
})

test('the screen pages through the server and filters', async ({ page }) => {
  await signIn(page, session)
  await page.goto(`/property-tax/declarations/records?year=${YEAR}`)
  const rows = page.locator('[data-testid^="declaration-row-"]')
  await expect(page.getByTestId('declarations-total')).toContainText(String(COUNT))
  await expect(rows).toHaveCount(20)

  const footer = page.getByTestId('list-pagination')
  await expect(footer).toBeVisible()
  await footer.getByRole('button', { name: '2', exact: true }).click()
  await expect(rows).toHaveCount(COUNT - 20)

  // A filter goes back to page 1 and the server's count follows.
  await page.getByTestId('tax-center-filter').selectOption(SOUTH)
  const southCount = created.filter((d) => d.center === SOUTH).length
  await expect(page.getByTestId('declarations-total')).toContainText(String(southCount))
  await expect(rows).toHaveCount(southCount)
  await page.getByTestId('tax-center-filter').selectOption('')

  const target = created[5]
  await page.getByTestId('declarations-search').fill(plain(target.ownerName))
  await expect(page.getByTestId(`declaration-row-${target.id}`)).toBeVisible()
  await expect(rows).not.toHaveCount(20)
})
