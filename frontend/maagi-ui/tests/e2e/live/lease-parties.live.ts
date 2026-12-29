/**
 * Live end-to-end (real dev backend, no mocks): the parties card on the lease page. An occupant
 * who is not a renter is added, listed, given another role, then removed; the co-renter role forces
 * "Existing renter". Uses an existing active lease and removes everything it creates.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/lease-parties.live.ts
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession
let leaseId = ''
const name = `Live parties Paul Yao ${Date.now()}`

test.describe.configure({ mode: 'serial' })

async function parties(request: Parameters<typeof api>[0]) {
  const body = await (await api(request, session).get(`/leases/${leaseId}/parties`)).json()
  return (body.data?.parties ?? []) as Array<{ id: string; role: string; full_name?: string }>
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const body = await (await api(request, session).get('/leases?status=active&page_size=5')).json()
  const list = body.data?.leases ?? body.data?.items ?? body.data ?? []
  leaseId = list[0]?.id ?? ''
})

test.afterAll(async ({ request }) => {
  if (!session || !leaseId) return
  for (const p of await parties(request)) {
    if (p.full_name === name) await api(request, session).del(`/leases/${leaseId}/parties/${p.id}`)
  }
})

test('an occupant is added, re-roled and removed', async ({ page, request }) => {
  test.skip(!leaseId, 'no active lease')
  await signIn(page, session)
  await page.goto(`/leases/${leaseId}`)
  const card = page.getByTestId('lease-parties-card')
  await expect(card).toBeVisible()

  await card.getByTestId('lease-party-add').click()
  await card.getByTestId('lease-party-role').selectOption('occupant')
  await card.getByTestId('lease-party-kind-person').click()
  await card.getByTestId('lease-party-full-name').fill(name)
  await card.getByTestId('lease-party-save').click()

  const row = card.getByTestId('lease-party-row').filter({ hasText: name })
  await expect(row).toBeVisible()
  await expect(row).toHaveAttribute('data-role', 'occupant')

  await row.getByTestId('lease-party-edit').click()
  await card.getByTestId('lease-party-role').selectOption('authorized_signatory')
  await card.getByTestId('lease-party-save').click()
  await expect(card.getByTestId('lease-party-row').filter({ hasText: name })).toHaveAttribute('data-role', 'authorized_signatory')
  await expect.poll(async () => (await parties(request)).find((p) => p.full_name === name)?.role).toBe('authorized_signatory')

  await card.getByTestId('lease-party-row').filter({ hasText: name }).getByTestId('lease-party-remove').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect.poll(async () => (await parties(request)).some((p) => p.full_name === name)).toBe(false)
})

test('the co-renter role forces an existing renter', async ({ page }) => {
  test.skip(!leaseId, 'no active lease')
  await signIn(page, session)
  await page.goto(`/leases/${leaseId}`)
  const card = page.getByTestId('lease-parties-card')
  await card.getByTestId('lease-party-add').click()
  await card.getByTestId('lease-party-kind-person').click()
  await expect(card.getByTestId('lease-party-full-name')).toBeVisible()
  await card.getByTestId('lease-party-role').selectOption('co_renter')
  await expect(card.getByTestId('lease-party-kind-person')).toBeDisabled()
  await expect(card.getByTestId('lease-party-full-name')).toHaveCount(0)
  await expect(card.getByTestId('lease-party-renter-search')).toBeVisible()
})
