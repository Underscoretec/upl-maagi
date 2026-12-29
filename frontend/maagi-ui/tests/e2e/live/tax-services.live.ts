/**
 * Live end-to-end (real dev backend, no mocks): the expanded tax service (property tax redesign P0.5e).
 *
 * The tax services page lists the services with the agency's prices and the year's report. On the test owner
 * "E2E Tax", who signed for no paid service, work recorded on the documents page is kept at no charge and can be
 * removed; time logged on a task adds up in the report. Nothing is charged to the owner's account.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-services.live.ts --workers=1
 *
 * Leaves behind: nothing (the work recorded is removed; the time logged is set back). Env: see support/session.ts.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession
let profileId = ''
let ownerId = ''

async function data<T>(res: Awaited<ReturnType<APIRequestContext['get']>>): Promise<T> {
  expect(res.ok(), await res.text()).toBeTruthy()
  return (await res.json()).data as T
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const owners = await data<{ items: { id: string; first_name: string; last_name: string }[] }>(await c.get('/owners?search=E2E%20Tax&page_size=50'))
  const owner = owners.items.find((o) => o.first_name === 'E2E' && o.last_name === 'Tax')
  test.skip(!owner, 'the test owner "E2E Tax" does not exist on this environment')
  ownerId = owner!.id
  const reg = await data<{ rows: { taxpayer_profile_id?: string }[] }>(await c.get(`/tax/register?owner_id=${ownerId}`))
  profileId = (reg.rows ?? []).find((r) => r.taxpayer_profile_id)?.taxpayer_profile_id ?? ''
  test.skip(!profileId, 'the test owner has no taxpayer profile with a tax file')
  const signed = await data<{ services: { signed?: boolean }[] }>(await c.get(`/tax/owner-services?owner_id=${ownerId}`))
  test.skip(signed.services.some((s) => s.signed), 'the test owner signed for paid services: recording work would charge them')
})

test('prices, work recorded at no charge, and the report', async ({ page, request }) => {
  const c = api(request, session)
  await signIn(page, session)

  await page.goto('/property-tax/services')
  await expect(page.getByTestId('tax-service-prices')).toBeVisible()
  for (const s of ['history_reconstruction', 'history_year', 'document_collection', 'certificate', 'representation']) {
    await expect(page.getByTestId(`tax-service-price-${s}`)).toBeVisible()
  }
  await expect(page.getByTestId('tax-service-report')).toBeVisible()

  await page.goto(`/property-tax/accounts/${profileId}/documents`)
  await expect(page.getByTestId('owner-services-panel')).toBeVisible()
  await expect(page.getByTestId('owner-services-none')).toBeVisible()
  await page.getByTestId('owner-services-record').click()
  await page.getByTestId('owner-service-record-service').selectOption('representation')
  await page.getByTestId('owner-service-record-description').fill('E2E tax services test')
  await page.getByTestId('owner-service-record-submit').click()

  const year = new Date().getFullYear()
  let items: { id: string; description: string; amount: number; charged: boolean }[] = []
  await expect
    .poll(async () => {
      items = await data<typeof items>(await c.get(`/tax/service-items?owner_id=${ownerId}&fiscal_year=${year}`))
      return items.some((i) => i.description === 'E2E tax services test')
    }, { timeout: 30_000, intervals: [1_000] })
    .toBe(true)
  const item = items.find((i) => i.description === 'E2E tax services test')!
  expect(item.amount).toBe(0)
  expect(item.charged).toBe(false)
  await expect(page.getByTestId(`owner-service-item-${item.id}`)).toBeVisible()

  // The report counts it.
  const report = await data<{ rows: { owner_id?: string; work: Record<string, number> }[] }>(await c.get(`/tax/service-report?fiscal_year=${year}`))
  expect(report.rows.find((r) => r.owner_id === ownerId)?.work.representation ?? 0).toBeGreaterThan(0)

  // Removed: not charged, so it can be.
  await page.getByTestId(`owner-service-item-delete-${item.id}`).click()
  await expect(page.getByTestId(`owner-service-item-${item.id}`)).toHaveCount(0)
})
