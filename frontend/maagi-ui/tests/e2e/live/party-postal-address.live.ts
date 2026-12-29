/**
 * Live end-to-end (real dev backend, no mocks): the postal address the country pack asks for. The owner wizard
 * takes a PO box or a street address (with the mailing label beside it), an address abroad shows the region and
 * postal code, "Provide address later" leaves it pending and the owner page then offers to complete it. A company
 * renter takes the address on the renter form; an individual renter is not asked. Records are named
 * "Live postal <stamp>" and deleted at the end.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/party-postal-address.live.ts
 */
import { expect, test, type Page } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'
import { pickOption } from './support/selectMenu'

let session: LiveSession
const stamp = Date.now()
const ownerIds: string[] = []
const renterIds: string[] = []

test.describe.configure({ mode: 'serial' })

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
})

test.afterAll(async ({ request }) => {
  if (!session) return
  const c = api(request, session)
  for (const id of ownerIds) await c.del(`/owners/${id}`)
  for (const id of renterIds) await c.del(`/renters/${id}`)
})

async function startOwner(page: Page, last: string) {
  await signIn(page, session)
  await page.goto('/owners/create')
  await expect(page.getByTestId('owner-type-card-individual')).toBeVisible()
  await page.locator('#firstName').fill(`Live postal ${stamp}`)
  await page.locator('#lastName').fill(last)
  await page.locator('#email').fill(`live.postal.${last.toLowerCase()}.${stamp}@example.test`)
}

async function createOwner(page: Page): Promise<string> {
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-submit').click()
  await page.waitForURL(/\/owners\/[0-9a-f-]{36}/, { timeout: 30_000 })
  const id = page.url().match(/\/owners\/([0-9a-f-]{36})/)![1]
  ownerIds.push(id)
  return id
}

async function ownerRecord(request: Parameters<typeof api>[0], id: string) {
  const body = await (await api(request, session).get(`/owners/${id}`)).json()
  return body.data?.owner ?? body.data
}

test('a PO box is typed, shown on the mailing label, reviewed and printed on the owner page', async ({ page, request }) => {
  await startOwner(page, 'Pobox')
  // PO box is the first choice; the example follows the kind.
  await expect(page.getByTestId('postal-address-kind-po_box')).toHaveAttribute('aria-checked', 'true')
  await expect(page.getByTestId('postal-address-line1')).toContainText('01 BP 2456')
  await page.locator('[data-testid="postal-address-line1"] input').fill('01 BP 2456')
  await page.locator('[data-testid="postal-address-locality"] input').fill('Abidjan 01')
  // No region or postal code for the agency's own country.
  await expect(page.getByTestId('postal-address-region')).toHaveCount(0)
  const label = page.getByTestId('owner-mailing-label-card')
  await expect(label).toContainText('01 BP 2456 Abidjan 01')
  await expect(label).toContainText("Côte d'Ivoire")
  await expect(label).toContainText(`Live postal ${stamp}`)

  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-continue').click()
  const review = page.getByTestId('owner-review-postal-address')
  await expect(review).toContainText('01 BP 2456 Abidjan 01')
  await expect(review).toContainText("Côte d'Ivoire")
  await page.getByTestId('owner-wizard-submit').click()
  await page.waitForURL(/\/owners\/[0-9a-f-]{36}/, { timeout: 30_000 })
  const id = page.url().match(/\/owners\/([0-9a-f-]{36})/)![1]
  ownerIds.push(id)

  const detail = page.getByTestId('owner-postal-address-detail')
  await expect(detail).toContainText('01 BP 2456 Abidjan 01')
  await expect(detail).toContainText("Côte d'Ivoire")
  const owner = await ownerRecord(request, id)
  expect(owner.postal_address.fields).toMatchObject({ kind: 'po_box', line1: '01 BP 2456', locality: 'Abidjan 01' })
  expect(owner.postal_address.fields.country).toBeUndefined()
})

test('a street address keeps line 2 on its own line and switching the kind keeps the entries', async ({ page, request }) => {
  await startOwner(page, 'Street')
  await page.getByTestId('postal-address-kind-street').click()
  await expect(page.getByTestId('postal-address-line1')).toContainText('12 rue des Jardins')
  await page.locator('[data-testid="postal-address-line1"] input').fill('12 rue des Jardins')
  await page.locator('[data-testid="postal-address-line2"] input').fill('Apt 4')
  await page.locator('[data-testid="postal-address-locality"] input').fill('Abidjan')
  const label = page.getByTestId('owner-mailing-label-card')
  const lines = label.getByTestId('postal-mailing-label-line')
  await expect(lines).toHaveText(['12 rue des Jardins', 'Apt 4', 'Abidjan'])
  // As a PO box, line 2 prints first, on its own line.
  await page.getByTestId('postal-address-kind-po_box').click()
  await expect(lines).toHaveText(['Apt 4', '12 rue des Jardins Abidjan'])
  await page.getByTestId('postal-address-kind-street').click()
  await expect(lines).toHaveText(['12 rue des Jardins', 'Apt 4', 'Abidjan'])
  const id = await createOwner(page)
  const owner = await ownerRecord(request, id)
  expect(owner.postal_address.fields).toMatchObject({ kind: 'street', line1: '12 rue des Jardins', line2: 'Apt 4', locality: 'Abidjan' })
  expect(owner.postal_address.line).toBe('12 rue des Jardins\nApt 4\nAbidjan')
})

test('an address abroad asks for the region and postal code and is stored with its country', async ({ page, request }) => {
  await startOwner(page, 'Abroad')
  await page.getByTestId('postal-address-kind-street').click()
  await page.locator('[data-testid="postal-address-line1"] input').fill('12 rue de Rivoli')
  await page.locator('[data-testid="postal-address-locality"] input').fill('Paris')
  await expect(page.getByTestId('postal-address-postal_code')).toHaveCount(0)
  await pickOption(page, 'postal-address-country', 'FR')
  await expect(page.getByTestId('postal-address-region')).toBeVisible()
  await page.locator('[data-testid="postal-address-postal_code"] input').fill('75001')
  const label = page.getByTestId('owner-mailing-label-card')
  await expect(label).toContainText('75001 Paris')
  await expect(label).toContainText('France')
  const id = await createOwner(page)
  const owner = await ownerRecord(request, id)
  expect(owner.postal_address.fields).toMatchObject({ country: 'FR', postal_code: '75001', locality: 'Paris' })
  await expect(page.getByTestId('owner-postal-address-detail')).toContainText('France')
})

test('providing the address later leaves it pending, and the owner page completes it', async ({ page, request }) => {
  await startOwner(page, 'Later')
  await page.locator('[data-testid="postal-address-line1"] input').fill('01 BP 9')
  await page.getByTestId('postal-address-later').check()
  await expect(page.getByTestId('postal-address-line1')).toHaveCount(0)
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-continue').click()
  const review = page.getByTestId('owner-review-postal-address')
  await expect(review).toContainText('Postal address pending')
  // Edit goes back to the address.
  await page.getByTestId('owner-review-edit-postal-address').click()
  await expect(page.getByTestId('postal-address-later')).toBeChecked()
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-submit').click()
  await page.waitForURL(/\/owners\/[0-9a-f-]{36}/, { timeout: 30_000 })
  const id = page.url().match(/\/owners\/([0-9a-f-]{36})/)![1]
  ownerIds.push(id)
  expect((await ownerRecord(request, id)).postal_address ?? null).toBeNull()

  await expect(page.getByTestId('owner-postal-address-pending')).toContainText('Postal address pending')
  await page.getByTestId('owner-postal-address-complete').click()
  await page.locator('[data-testid="postal-address-line1"] input').fill('01 BP 3300')
  await page.locator('[data-testid="postal-address-locality"] input').fill('Abidjan 01')
  await page.getByTestId('owner-postal-address-save').click()
  await expect(page.getByTestId('owner-postal-address-detail')).toContainText('01 BP 3300 Abidjan 01')
  await expect(page.getByTestId('owner-postal-address-pending')).toHaveCount(0)
})

test('a company renter takes the postal address; an individual is not asked', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/renters/create')
  const select = page.getByTestId('renter-category-select')
  await expect(select).toBeVisible()
  await expect(page.getByTestId('renter-postal-address')).toHaveCount(0)
  await select.selectOption('company')
  await expect(page.getByTestId('renter-postal-address')).toBeVisible()
  await page.locator('[data-testid="postal-address-line1"] input').fill('BP 1500')
  await page.locator('[data-testid="postal-address-locality"] input').fill('Abidjan')
  await expect(page.getByTestId('postal-address-preview')).toContainText('BP 1500 Abidjan')
  await select.selectOption('individual')
  await expect(page.getByTestId('renter-postal-address')).toHaveCount(0)
})

test('a company renter saved with a postal address shows it on its page', async ({ page, request }) => {
  const res = await api(request, session).post('/renters', {
    renter_type: 'company',
    company_name: `Live postal ${stamp} SARL`,
    email: `live.postal.renter.${stamp}@example.test`,
    phone: `+22507${String(stamp).slice(-8)}`,
    status: 'active',
    postal_address: { fields: { kind: 'po_box', line1: '01 BP 1500', locality: 'Abidjan 01' } },
  })
  expect(res.status()).toBe(201)
  const body = await res.json()
  const id = body.data?.renter?.id ?? body.data?.id
  renterIds.push(id)
  await signIn(page, session)
  await page.goto(`/renters/${id}`)
  await expect(page.getByTestId('renter-postal-address-detail')).toContainText('01 BP 1500 Abidjan 01')
})

test('a company renter without a postal address shows it pending and completes it from its page', async ({ page, request }) => {
  const res = await api(request, session).post('/renters', {
    renter_type: 'company',
    company_name: `Live postal ${stamp} Pending SA`,
    email: `live.postal.pending.${stamp}@example.test`,
    phone: `+22505${String(stamp).slice(-8)}`,
    status: 'active',
  })
  expect(res.status()).toBe(201)
  const body = await res.json()
  const id = body.data?.renter?.id ?? body.data?.id
  renterIds.push(id)
  await signIn(page, session)
  await page.goto(`/renters/${id}`)
  await expect(page.getByTestId('renter-postal-address-pending')).toContainText('Postal address pending')
  await page.getByTestId('renter-postal-address-complete').click()
  await page.locator('[data-testid="postal-address-line1"] input').fill('08 BP 2422')
  await page.locator('[data-testid="postal-address-locality"] input').fill('Abidjan 08')
  await page.getByTestId('renter-postal-address-save').click()
  await expect(page.getByTestId('renter-postal-address-detail')).toContainText('08 BP 2422 Abidjan 08')
  await expect(page.getByTestId('renter-postal-address-pending')).toHaveCount(0)
  const renter = (await (await api(request, session).get(`/renters/${id}`)).json()).data
  expect((renter.renter ?? renter).postal_address.fields).toMatchObject({ kind: 'po_box', line1: '08 BP 2422', locality: 'Abidjan 08' })
})
