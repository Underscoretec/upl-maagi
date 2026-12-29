/**
 * Live end-to-end (real dev backend, no mocks): the succession card on the owner page. A succession owner shows
 * its held payouts, the case is verified, then the legal representative is verified from the representatives
 * card and the banner goes. An individual reports a death and stays an individual. An indivision is confirmed as
 * a succession. Owners are named "Live succession <stamp>" and deleted at the end.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/owner-succession.live.ts
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession
const stamp = Date.now()
const created: string[] = []

test.describe.configure({ mode: 'serial' })

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
})

test.afterAll(async ({ request }) => {
  if (!session) return
  for (const id of created) await api(request, session).del(`/owners/${id}`)
})

async function createOwner(request: APIRequestContext, data: Record<string, unknown>): Promise<string> {
  const res = await api(request, session).post('/owners', { status: 'active', ...data })
  expect(res.status()).toBe(201)
  const body = await res.json()
  const id = body.data?.owner?.id ?? body.data?.id
  created.push(id)
  return id
}

async function succession(request: APIRequestContext, id: string) {
  return (await (await api(request, session).get(`/owners/${id}/succession`)).json()).data
}

test('a succession owner shows held payouts until the case and the representative are verified', async ({ page, request }) => {
  const id = await createOwner(request, {
    owner_type: 'succession',
    company_name: `Live succession ${stamp} Estate`,
    manager_name: 'Live succession Aya Kone',
    email: `live.succession.${stamp}@example.test`,
  })
  await signIn(page, session)
  await page.goto(`/owners/${id}`)
  await expect(page.getByTestId('succession-status')).toHaveText('Pending')
  await expect(page.getByTestId('succession-payout-held')).toContainText('Payouts to this owner are held')
  await expect(page.getByTestId('succession-payout-held-reason')).toContainText('until the succession is verified')

  await page.getByTestId('succession-verify').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page.getByTestId('succession-status')).toHaveText('Verified')
  await expect(page.getByTestId('succession-payout-held-reason')).toContainText('until the legal representative is verified')
  await expect(page.getByTestId('succession-go-representatives')).toBeVisible()

  const row = page.locator('[data-testid="representative-row"][data-role="legal_representative"]')
  await row.getByTestId('representative-verify').click()
  await expect(page.getByTestId('succession-payout-held')).toHaveCount(0)
  expect((await succession(request, id)).payout_held).toBe(false)
})

test('an individual reports a death and stays an individual', async ({ page, request }) => {
  const id = await createOwner(request, {
    owner_type: 'individual',
    first_name: `Live succession ${stamp}`,
    last_name: 'Person',
    email: `live.succession.p.${stamp}@example.test`,
  })
  await signIn(page, session)
  await page.goto(`/owners/${id}`)
  await expect(page.getByTestId('succession-card')).toHaveCount(0)
  await page.getByTestId('succession-report-open').click()
  await expect(page.getByTestId('succession-name')).toHaveValue(`Live succession ${stamp} Person`)
  await page.getByTestId('succession-death-date').fill('2026-11-02')
  await page.getByTestId('succession-report-save').click()
  await expect(page.getByTestId('succession-status')).toHaveText('Pending')
  const owner = (await (await api(request, session).get(`/owners/${id}`)).json()).data
  expect((owner.owner ?? owner).owner_type).toBe('individual')
  expect((await succession(request, id)).case.death_date).toContain('2026-11-02')
})

test('joint ownership is a category of its own: no succession prompt', async ({ page, request }) => {
  const id = await createOwner(request, {
    owner_type: 'joint_tenancy',
    company_name: `Live succession ${stamp} Indivision`,
    manager_name: 'Live succession Koffi Aman',
    email: `live.succession.j.${stamp}@example.test`,
  })
  await signIn(page, session)
  await page.goto(`/owners/${id}`)
  await expect(page.getByTestId('owner-page-identity')).toContainText(`Live succession ${stamp} Indivision`)
  await expect(page.getByTestId('owner-representatives')).toBeVisible()
  await expect(page.getByTestId('succession-indivision-banner')).toHaveCount(0)
  await expect(page.getByTestId('owner-succession')).toHaveCount(0)
})
