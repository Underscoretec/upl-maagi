/**
 * Live end-to-end (real dev backend, no mocks): renter representatives. A company renter lists its
 * contact person as the primary legal representative; an authorized signatory is added and verified
 * from the card, then removed. A natural-person renter's card offers no legal representative role.
 * Creates its own renters ("Live renter reps ...") and deletes them at the end.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/renter-representatives.live.ts
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'
import { optionValues, pickOption } from './support/selectMenu'

let session: LiveSession
let companyId = ''
let personId = ''
const created: string[] = []

test.describe.configure({ mode: 'serial' })

async function createRenter(request: Parameters<typeof api>[0], payload: Record<string, unknown>, n: number): Promise<string> {
  const stamp = `${Date.now()}${n}`
  const res = await api(request, session).post('/renters', {
    email: `live.renter.reps.${stamp}@example.test`,
    phone: `+22507${stamp.slice(-8)}`,
    ...payload,
  })
  expect(res.status()).toBe(201)
  const body = await res.json()
  const id: string = body.data?.renter?.id ?? body.data?.id
  created.push(id)
  return id
}

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const stamp = Date.now()
  companyId = await createRenter(request, {
    renter_type: 'company',
    company_name: `Live renter reps ${stamp}`,
    contact_person_name: 'Live renter reps Jean Kouassi',
  }, 1)
  personId = await createRenter(request, {
    renter_type: 'individual',
    first_name: 'Live renter reps',
    last_name: `Person ${stamp}`,
  }, 2)
})

test.afterAll(async ({ request }) => {
  if (!session) return
  for (const id of created) await api(request, session).del(`/renters/${id}`)
})

async function representatives(request: Parameters<typeof api>[0]) {
  const body = await (await api(request, session).get(`/renters/${companyId}/representatives`)).json()
  return (body.data?.representatives ?? []) as Array<{ id: string; role: string; full_name: string; verification_status: string }>
}

test('the contact person is listed as legal representative', async ({ page }) => {
  await signIn(page, session)
  await page.goto(`/renters/${companyId}`)
  const card = page.getByTestId('renter-representatives-card')
  await expect(card).toBeVisible()
  await expect(
    card.locator('[data-testid="renter-representative-row"][data-role="legal_representative"]'),
  ).toContainText('Live renter reps Jean Kouassi')
})

test('an authorized signatory is added then verified', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto(`/renters/${companyId}`)
  await page.getByTestId('renter-representative-add').click()
  await pickOption(page, 'renter-representative-role', 'authorized_signatory')
  await page.getByTestId('renter-representative-full-name').fill('Live renter reps Awa Traoré')
  await page.getByTestId('renter-representative-save').click()
  const row = page.locator('[data-testid="renter-representative-row"][data-role="authorized_signatory"]')
  await expect(row).toContainText('Live renter reps Awa Traoré')
  await row.getByTestId('renter-representative-verify').click()
  await expect.poll(async () =>
    (await representatives(request)).find((r) => r.full_name === 'Live renter reps Awa Traoré')?.verification_status,
  ).toBe('verified')
})

test('the signatory is removed after confirming', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto(`/renters/${companyId}`)
  const row = page.locator('[data-testid="renter-representative-row"][data-role="authorized_signatory"]')
  await expect(row).toContainText('Live renter reps Awa Traoré')
  await row.getByTestId('renter-representative-remove').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect.poll(async () =>
    (await representatives(request)).some((r) => r.full_name === 'Live renter reps Awa Traoré'),
  ).toBe(false)
})

test('a natural person has no legal representative role', async ({ page }) => {
  await signIn(page, session)
  await page.goto(`/renters/${personId}`)
  await expect(page.getByTestId('renter-representatives-card')).toBeVisible()
  await page.getByTestId('renter-representative-add').click()
  const values = await optionValues(page, 'renter-representative-role')
  expect(values).toEqual(['authorized_signatory', 'contact'])
})
