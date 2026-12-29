/**
 * Live end-to-end (real dev backend, no mocks): collecting documents on the owner's behalf (property tax redesign
 * P0.5b2).
 *
 * On the test owner "E2E Tax": without an authorization the page says so and the tax office refuses; the agency
 * proposes the authorization to the owner (waiting for the owner), revokes it, records it from the contract; asks the
 * tax office for a document, whose visit sheet lists the taxpayer; asks the owner for another, which opens the
 * "waiting for the owner" task; then resets both and revokes the authorization.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-documents-owner.live.ts --workers=1
 *
 * The owner's message goes to the dev mail catcher (dev SMS and WhatsApp are mocks). Leaves behind: the document
 * requests and the revoked authorizations (kept as history). Skipped when the taxpayer already has an authorization.
 * Env: see support/session.ts.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession
let profileId = ''

async function data<T>(res: Awaited<ReturnType<APIRequestContext['get']>>): Promise<T> {
  expect(res.ok(), await res.text()).toBeTruthy()
  return (await res.json()).data as T
}

interface Docs {
  documents: { key: string; kind: string; status: string; accounting_post?: string }[]
  authorization: { id: string; status: string } | null
}

const openTasks = (prefix: string) => `/tasks?source=tax&source_key_prefix=${prefix}&status=open,in_progress,snoozed`

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const owners = await data<{ items: { id: string; first_name: string; last_name: string }[] }>(await c.get('/owners?search=E2E%20Tax&page_size=50'))
  const owner = owners.items.find((o) => o.first_name === 'E2E' && o.last_name === 'Tax')
  test.skip(!owner, 'the test owner "E2E Tax" does not exist on this environment')
  const files = await data<{ items: { taxpayer_profile_id?: string }[] }>(await c.get(`/tax/register?owner_id=${owner!.id}`))
  profileId = (files.items ?? (files as unknown as { rows: { taxpayer_profile_id?: string }[] }).rows ?? []).find((r) => r.taxpayer_profile_id)?.taxpayer_profile_id ?? ''
  test.skip(!profileId, 'the test owner has no taxpayer profile with a tax file')
  const docs = await data<Docs>(await c.get(`/tax/accounts/${profileId}/documents`))
  test.skip(!!docs.authorization, 'the taxpayer already has an authorization')
})

test.afterAll(async ({ request }) => {
  if (!session || !profileId) return
  const c = api(request, session)
  const docs = await data<Docs>(await c.get(`/tax/accounts/${profileId}/documents`))
  const keys = docs.documents.filter((d) => ['requested', 'received', 'not_held', 'not_available'].includes(d.status)).map((d) => d.key)
  if (keys.length) await c.patch(`/tax/accounts/${profileId}/documents`, { action: 'reset', keys })
  if (docs.authorization) await c.patch(`/tax/authorizations/${docs.authorization.id}`, { action: 'revoke' })
})

test('authorization, visit sheet and a request to the owner', async ({ page, request }) => {
  const c = api(request, session)
  const docs = await data<Docs>(await c.get(`/tax/accounts/${profileId}/documents`))
  const missing = docs.documents.filter((d) => d.status === 'missing')
  test.skip(missing.length < 2, 'the test owner needs two missing documents')
  const [atOffice, fromOwner] = missing

  // Without an authorization the tax office refuses.
  const refused = await c.patch(`/tax/accounts/${profileId}/documents`, { action: 'request_at_office', keys: [atOffice.key] })
  expect(refused.status()).toBe(409)
  expect((await refused.json()).error?.code ?? JSON.stringify(await refused.json())).toContain('tax.document.authorization_required')

  await signIn(page, session)
  await page.goto(`/property-tax/accounts/${profileId}/documents`)
  await expect(page.getByTestId('authorization-none')).toBeVisible()

  // Proposed to the owner: waiting for them. Then revoked.
  await page.getByTestId('authorization-propose').click()
  await page.getByTestId('authorization-save').click()
  await expect(page.getByTestId('authorization-current')).toHaveAttribute('data-status', 'proposed')
  await page.getByTestId('authorization-revoke').click()
  await page.getByTestId('authorization-revoke-submit').click()
  await expect(page.getByTestId('authorization-none')).toBeVisible()

  // Recorded from the contract: in force.
  await page.getByTestId('authorization-record').click()
  await page.getByTestId('authorization-signed-on').fill(`${new Date().getFullYear()}-01-02`)
  await page.getByTestId('authorization-save').click()
  await expect(page.getByTestId('authorization-current')).toHaveAttribute('data-status', 'approved')

  // The tax office: the visit sheet of the post lists the taxpayer and the document.
  await page.getByTestId(`document-select-${atOffice.key}`).check()
  await page.getByTestId('documents-request-office').click()
  await page.getByTestId('documents-office-submit').click()
  await expect(page.getByTestId(`document-status-${atOffice.key}`)).toHaveAttribute('data-status', 'requested')
  await page.goto(`/property-tax/office-visits?post=${encodeURIComponent(atOffice.accounting_post || 'none')}`)
  await expect(page.getByTestId(`visit-taxpayer-${profileId}`)).toBeVisible()
  await expect(page.getByTestId(`visit-document-${atOffice.key}`)).toBeVisible()
  await expect(page.getByTestId(`visit-authorization-${profileId}`)).not.toContainText(/No authorization|Pas d'autorisation/)

  // The owner: one request, the "waiting for the owner" task opens.
  await page.goto(`/property-tax/accounts/${profileId}/documents`)
  await page.getByTestId(`document-select-${fromOwner.key}`).check()
  await page.getByTestId('documents-request-owner').click()
  await page.getByTestId('documents-owner-note').fill('E2E documents test')
  await page.getByTestId('documents-owner-submit').click()
  await expect(page.getByTestId(`document-status-${fromOwner.key}`)).toHaveAttribute('data-status', 'requested')
  await expect
    .poll(async () => (await data<{ total: number }>(await c.get(openTasks(`documents_from_owner:${profileId}`)))).total, { timeout: 45_000, intervals: [2_000] })
    .toBeGreaterThan(0)

  // Reset both: the task closes.
  await page.getByTestId(`document-select-${atOffice.key}`).check()
  await page.getByTestId(`document-select-${fromOwner.key}`).check()
  await page.getByTestId('documents-reset').click()
  await expect(page.getByTestId(`document-status-${fromOwner.key}`)).toHaveAttribute('data-status', 'missing')
  await expect
    .poll(async () => (await data<{ total: number }>(await c.get(openTasks(`documents_from_owner:${profileId}`)))).total, { timeout: 45_000, intervals: [2_000] })
    .toBe(0)
})
