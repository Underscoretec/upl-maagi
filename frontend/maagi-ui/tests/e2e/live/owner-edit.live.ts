/**
 * Live end-to-end (real dev backend, no mocks): the owner edit page. An owner created through the API with a
 * postal address, a legal representative capacity, an SCI type, a default commission and a tax preference opens
 * with every field filled and a single address section; a changed locality and capacity are saved. The
 * payout-account drawer is the same as in the creation wizard. Owners are named "Live edit <stamp>" and deleted
 * at the end.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/owner-edit.live.ts
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'
import { pickOption } from './support/selectMenu'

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
  const c = api(request, session)
  for (const id of created) await c.del(`/owners/${id}`)
})

async function ownerRecord(request: Parameters<typeof api>[0], id: string) {
  const body = await (await api(request, session).get(`/owners/${id}`)).json()
  return body.data?.owner ?? body.data
}

test('every stored field shows on the edit page, with one address, and changes are saved', async ({ page, request }) => {
  const c = api(request, session)
  const res = await c.post('/owners', {
    email: `live.edit.${stamp}@example.test`,
    company_name: `Live edit ${stamp} SCI`,
    manager_name: 'Aya Koné',
    manager_salutation: 'mrs',
    manager_capacity: 'gerant',
    owner_type: 'company',
    legal_form: 'sci',
    taxpayer_subcategory: 'sci_location',
    postal_address: { fields: { kind: 'po_box', line1: '04 BP 2344', locality: 'Abidjan' } },
  })
  expect(res.ok(), await res.text()).toBeTruthy()
  const id = (await res.json()).data.id as string
  created.push(id)
  // The default commission and the tax preference, set where the API takes them.
  const set = await c.put(`/owners/${id}`, { tax_management_preference: 'agency', default_commission_type: 'percentage', default_commission_value: 8 })
  expect(set.ok(), await set.text()).toBeTruthy()

  await signIn(page, session)
  await page.goto(`/owners/${id}/edit`)
  await expect(page.locator('#companyName')).toHaveValue(`Live edit ${stamp} SCI`)
  await expect(page.getByTestId('owner-legal-form')).toContainText('SCI')
  await expect(page.getByTestId('owner-legal-form-subcategory')).toContainText('Property')
  await expect(page.getByTestId('designated-contact-input')).toHaveValue('Aya Koné')
  await expect(page.getByTestId('manager-capacity-select')).toContainText(/Manager|Gérant/)
  await expect(page.locator('#email')).toHaveValue(`live.edit.${stamp}@example.test`)

  // One address section: the postal address, no separate street / city / region card.
  await expect(page.getByTestId('owner-postal-address')).toBeVisible()
  await expect(page.getByTestId('postal-address-line1').locator('input')).toHaveValue('04 BP 2344')
  await expect(page.getByTestId('postal-address-locality').locator('input')).toHaveValue('Abidjan')
  await expect(page.getByTestId('street-input')).toHaveCount(0)
  await expect(page.getByTestId('country-input')).toHaveCount(0)

  // The settings read back.
  await expect(page.getByTestId('tax-management-preference-select')).toHaveValue('agency')
  await expect(page.getByTestId('commission-type-select')).toHaveValue('percentage')
  await expect(page.getByTestId('commission-value-input')).toHaveValue('8')

  // Change the locality and the capacity, then save.
  await page.getByTestId('postal-address-locality').locator('input').fill('Bouaké')
  await pickOption(page, 'manager-capacity-select', 'president')
  await page.getByTestId('save-button').click()
  await page.waitForURL(new RegExp(`/owners/${id}$`), { timeout: 30_000 })

  await expect.poll(async () => (await ownerRecord(request, id)).postal_address?.fields?.locality).toBe('Bouaké')
  await expect.poll(async () => {
    const reps = await (await c.get(`/owners/${id}/representatives`)).json()
    return (reps?.data?.representatives ?? []).find((r: { role: string }) => r.role === 'legal_representative')?.capacity
  }).toBe('president')
  // Nothing else was wiped.
  const owner = await ownerRecord(request, id)
  expect(owner.manager_name).toBe('Aya Koné')
  expect(owner.legal_form).toBe('sci')
})

test('the payout account drawer of the edit page is the wizard\'s', async ({ page, request }) => {
  const c = api(request, session)
  const res = await c.post('/owners', { email: `live.edit.pay.${stamp}@example.test`, first_name: `Live edit ${stamp}`, last_name: 'Payout', owner_type: 'individual' })
  expect(res.ok(), await res.text()).toBeTruthy()
  const id = (await res.json()).data.id as string
  created.push(id)

  await signIn(page, session)
  await page.goto(`/owners/${id}/edit`)
  await expect(page.getByTestId('owner-edit-payout')).toContainText('Payout accounts')
  await page.getByTestId('add-bank-account-btn').click()
  await expect(page.getByTestId('payout-method-switch')).toBeVisible()
  await page.getByTestId('bank-account-holder').fill(`Live edit ${stamp} Payout`)
  if (await page.getByTestId('bank-account-bank-select').count()) await pickOption(page, 'bank-account-bank-select', '__other__')
  await page.getByTestId('bank-account-bankName').fill('Test bank')
  await page.getByTestId('bank-account-number').fill('CI93 0000 5454')
  await page.getByTestId('bank-account-label').fill('Main account')
  await page.getByTestId('bank-account-save').click()

  await expect.poll(async () => {
    const body = await (await c.get(`/owners/${id}/bank-accounts`)).json()
    const rows: Array<{ account_type?: string; label?: string; account_number_last4?: string }> = body?.data?.items ?? body?.data ?? []
    return rows[0]
  }).toMatchObject({ account_type: 'bank', label: 'Main account', account_number_last4: '5454' })
  await expect(page.getByTestId('owner-edit-payout')).toContainText('Main account')
})
