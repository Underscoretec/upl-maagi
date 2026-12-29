/**
 * Live end-to-end (real dev backend, no mocks): a taxpayer's documents (property tax redesign P0.5b).
 *
 * On the test owner "E2E Tax": the documents page lists every notice, statement and receipt with its state and the
 * certificates the country issues. A missing document is marked not available with a reason, then reset; another is
 * asked for at the tax office, which opens the tax office task of its accounting post, then reset, which closes it.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-documents.live.ts --workers=1
 *
 * The tax office needs the owner's authorization: when the taxpayer has none, the test records one from the contract
 * and revokes it at the end.
 *
 * Leaves behind: one document request record (requests are kept as history) and, when it recorded it, the revoked
 * authorization. Env: see support/session.ts.
 */
import { expect, test, type APIRequestContext } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession
let profileId = ''
let authorizationId = ''

async function data<T>(res: Awaited<ReturnType<APIRequestContext['get']>>): Promise<T> {
  expect(res.ok(), await res.text()).toBeTruthy()
  return (await res.json()).data as T
}

interface Docs {
  documents: { key: string; kind: string; status: string; accounting_post?: string }[]
  certificate_kinds: { code: string }[]
}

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
  const current = await data<{ authorization: { id: string } | null }>(await c.get(`/tax/accounts/${profileId}/documents`))
  if (!current.authorization) {
    const a = await data<{ id: string }>(
      await c.post('/tax/authorizations', {
        taxpayer_profile_id: profileId,
        kinds: ['notice', 'statement', 'receipt', 'certificate'],
        source: 'contract',
        contract_signed_on: `${new Date().getFullYear()}-01-02T00:00:00Z`
      })
    )
    authorizationId = a.id
  }
})

test.afterAll(async ({ request }) => {
  if (!session || !profileId) return
  const c = api(request, session)
  const docs = await data<Docs>(await c.get(`/tax/accounts/${profileId}/documents`))
  const keys = docs.documents.filter((d) => d.status === 'requested' || d.status === 'not_available').map((d) => d.key)
  if (keys.length) await c.patch(`/tax/accounts/${profileId}/documents`, { action: 'reset', keys })
  if (authorizationId) await c.patch(`/tax/authorizations/${authorizationId}`, { action: 'revoke' })
})

test('documents are listed, marked not available, asked for at the tax office and reset', async ({ page, request }) => {
  const c = api(request, session)
  const docs = await data<Docs>(await c.get(`/tax/accounts/${profileId}/documents`))
  const missing = docs.documents.filter((d) => d.status === 'missing')
  test.skip(missing.length < 2, 'the test owner needs two missing documents')
  const [first, second] = missing

  await signIn(page, session)
  await page.goto(`/property-tax/accounts/${profileId}/documents`)
  await expect(page.getByTestId('taxpayer-documents')).toBeVisible()
  await expect(page.getByTestId('documents-counts')).toBeVisible()
  await expect(page.getByTestId('documents-certificates')).toBeVisible()
  for (const k of docs.certificate_kinds) await expect(page.getByTestId(`certificate-kind-${k.code}`)).toBeVisible()

  // Not available, with the reason.
  await page.getByTestId(`document-select-${first.key}`).check()
  await page.getByTestId('documents-not-available').click()
  await page.getByTestId('documents-na-reason').fill('E2E documents test: no longer issued')
  await page.getByTestId('documents-na-submit').click()
  await expect(page.getByTestId(`document-status-${first.key}`)).toHaveAttribute('data-status', 'not_available')
  await expect(page.getByTestId(`document-${first.key}`)).toContainText('E2E documents test')

  // Asked for at the tax office: the tax office task of its post opens.
  await page.getByTestId(`document-select-${second.key}`).check()
  await page.getByTestId('documents-request-office').click()
  await page.getByTestId('documents-office-note').fill('E2E documents test')
  await page.getByTestId('documents-office-submit').click()
  await expect(page.getByTestId(`document-status-${second.key}`)).toHaveAttribute('data-status', 'requested')
  const post = second.accounting_post || 'none'
  await expect
    .poll(async () => (await data<{ total: number }>(await c.get(`/tasks?source=tax&source_key_prefix=documents_at_office:${post}&status=open,in_progress,snoozed`))).total, {
      timeout: 45_000,
      intervals: [2_000]
    })
    .toBeGreaterThan(0)

  // Reset both: the task closes.
  await page.getByTestId(`document-select-${first.key}`).check()
  await page.getByTestId(`document-select-${second.key}`).check()
  await page.getByTestId('documents-reset').click()
  await expect(page.getByTestId(`document-status-${first.key}`)).toHaveAttribute('data-status', 'missing')
  await expect(page.getByTestId(`document-status-${second.key}`)).toHaveAttribute('data-status', 'missing')
  await expect
    .poll(async () => (await data<{ total: number }>(await c.get(`/tasks?source=tax&source_key_prefix=documents_at_office:${post}&status=open,in_progress,snoozed`))).total, {
      timeout: 45_000,
      intervals: [2_000]
    })
    .toBe(0)
})
