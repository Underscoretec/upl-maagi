/**
 * Live end-to-end (real dev backend, no mocks): owner representatives. The owner page lists the
 * manager as the primary legal representative, an authorized signatory is added and verified from
 * the card, then removed. Creates its own owner (name starts with "Live reps") and deletes it at the end.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/owner-representatives.live.ts
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'
import { pickOption } from './support/selectMenu'

let session: LiveSession
let ownerId = ''

test.describe.configure({ mode: 'serial' })

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const stamp = Date.now()
  const res = await api(request, session).post('/owners', {
    owner_type: 'company',
    company_name: `Live reps SCI ${stamp}`,
    manager_name: 'Live reps Jean Kouassi',
    email: `live.reps.${stamp}@example.test`,
    status: 'active',
  })
  expect(res.status()).toBe(201)
  const body = await res.json()
  ownerId = body.data?.owner?.id ?? body.data?.id
})

test.afterAll(async ({ request }) => {
  if (session && ownerId) await api(request, session).del(`/owners/${ownerId}`)
})

async function representatives(request: Parameters<typeof api>[0]) {
  const body = await (await api(request, session).get(`/owners/${ownerId}/representatives`)).json()
  return (body.data?.representatives ?? []) as Array<{ id: string; role: string; full_name: string; verification_status: string; capacity?: string }>
}

test('the owner page lists the manager as primary legal representative', async ({ page }) => {
  await signIn(page, session)
  await page.goto(`/owners/${ownerId}`)
  const card = page.getByTestId('owner-representatives')
  await expect(card).toBeVisible()
  const row = card.locator('[data-testid="representative-row"][data-role="legal_representative"]')
  await expect(row).toContainText('Live reps Jean Kouassi')
  await expect(row.getByTestId('representative-primary-badge')).toBeVisible()
  await expect(card.locator('[data-testid="representative-row"][data-role="contact"]')).toContainText('Live reps Jean Kouassi')
})

test('an authorized signatory is added then verified', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto(`/owners/${ownerId}`)
  await page.getByTestId('representative-add').click()
  await pickOption(page, 'representative-role', 'authorized_signatory')
  await page.getByTestId('representative-name').fill('Live reps Awa Traoré')
  await pickOption(page, 'representative-capacity', 'mandataire')
  await page.getByTestId('representative-save').click()
  const row = page.locator('[data-testid="representative-row"][data-role="authorized_signatory"]')
  await expect(row).toContainText('Live reps Awa Traoré')
  await expect(row.getByTestId('representative-capacity-label')).toContainText('Authorised agent')
  await expect.poll(async () => (await representatives(request)).find((r) => r.full_name === 'Live reps Awa Traoré')?.capacity).toBe('mandataire')
  await row.getByTestId('representative-verify').click()
  await expect.poll(async () =>
    (await representatives(request)).find((r) => r.full_name === 'Live reps Awa Traoré')?.verification_status,
  ).toBe('verified')
})

test('the signatory is removed after confirming', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto(`/owners/${ownerId}`)
  const row = page.locator('[data-testid="representative-row"][data-role="authorized_signatory"]')
  await expect(row).toContainText('Live reps Awa Traoré')
  await row.getByTestId('representative-remove').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect.poll(async () =>
    (await representatives(request)).some((r) => r.full_name === 'Live reps Awa Traoré'),
  ).toBe(false)
})
