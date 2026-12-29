/**
 * Live end-to-end (real dev backend, no mocks): shared owner and renter categories. The owner creation wizard
 * offers the categories as cards and a menu and the renter creation form offers the six; an organisation category shows the company name instead of
 * the person's names; the owner edit form changes a sole proprietor into a company, and the change is
 * saved. Creates its own owner (name starts with "Live categories") and deletes it at the end.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/party-categories.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_ADMIN_EMAIL, LIVE_PASSWORD or LIVE_SESSION_FILE (see support/session.ts).
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'
import { optionValues, pickOption } from './support/selectMenu'

const CATEGORIES = ['individual', 'individual_enterprise', 'company', 'nonprofit', 'public_body', 'other_organization']

let session: LiveSession
let ownerId = ''

test.describe.configure({ mode: 'serial' })

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const stamp = Date.now()
  const res = await api(request, session).post('/owners', {
    owner_type: 'individual_enterprise',
    first_name: 'Live categories',
    last_name: `Sole ${stamp}`,
    email: `live.categories.${stamp}@example.test`,
    status: 'active',
  })
  expect(res.status()).toBe(201)
  ownerId = (await res.json()).data.id
})

test.afterAll(async ({ request }) => {
  if (session && ownerId) await api(request, session).del(`/owners/${ownerId}`)
})

test('the owner creation form offers the categories as cards and a menu, and adapts its fields', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/owners/create')
  // Cards: individual, sole proprietor, company. The other categories of the country pack are under More types.
  for (const code of ['individual', 'individual_enterprise', 'company']) {
    await expect(page.getByTestId(`owner-type-card-${code}`)).toBeVisible()
  }
  await page.getByTestId('owner-type-more').click()
  const menu = page.locator('[data-testid^="owner-type-menu-item-"]')
  await expect.poll(async () => menu.evaluateAll((els) => els.map((e) => e.getAttribute('data-testid')!.replace('owner-type-menu-item-', ''))))
    .toEqual(expect.arrayContaining(['nonprofit', 'public_body', 'other_organization']))
  // No technical code is shown as a label.
  for (const label of await menu.allTextContents()) {
    expect(CATEGORIES).not.toContain(label.trim())
  }
  await page.getByTestId('owner-type-menu-item-nonprofit').click()
  await expect(page.locator('#companyName')).toBeVisible()
  await expect(page.locator('#firstName')).toHaveCount(0)
  await page.getByTestId('owner-type-card-individual_enterprise').click()
  await expect(page.locator('#firstName')).toBeVisible()
})

test('the renter creation form offers the same categories', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/renters/create')
  const select = page.getByTestId('renter-category-select')
  await expect(select).toBeVisible()
  await expect.poll(async () => select.locator('option').evaluateAll((os) => os.map((o) => (o as HTMLOptionElement).value)))
    .toEqual(CATEGORIES)
})

test('a sole proprietor becomes a company from the owner edit form', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto(`/owners/${ownerId}/edit`)
  await expect(page.getByTestId('owner-type-card-individual_enterprise')).toHaveAttribute('aria-checked', 'true')
  await page.getByTestId('owner-type-card-company').click()
  // Changing the type confirms what it removes, when something is entered.
  const confirm = page.getByRole('button', { name: /change|continue|confirm|modifier|continuer|confirmer/i })
  if (await confirm.first().isVisible({ timeout: 1500 }).catch(() => false)) await confirm.first().click()
  await page.locator('#companyName').fill('Live categories Ets')
  await page.getByTestId('designated-contact-input').fill('Awa Koné')
  await page.getByTestId('save-button').click()
  await expect.poll(async () => {
    const body = await (await api(request, session).get(`/owners/${ownerId}`)).json()
    return body?.data?.owner_type ?? body?.data?.owner?.owner_type
  }).toBe('company')
})

test('an organisation owner records its legal form', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto(`/owners/${ownerId}/edit`)
  const legalForm = page.getByTestId('owner-legal-form')
  await expect(legalForm).toBeVisible()
  // The sole proprietorship is a category, never offered as an organisation's legal form.
  await expect.poll(async () => optionValues(page, 'owner-legal-form')).toContain('sci')
  expect(await optionValues(page, 'owner-legal-form')).not.toContain('entreprise_individuelle')
  await pickOption(page, 'owner-legal-form', 'sci')
  const manager = page.getByTestId('designated-contact-input')
  if (!(await manager.inputValue())) await manager.fill('Awa Koné')
  await page.getByTestId('save-button').click()
  await expect.poll(async () => {
    const body = await (await api(request, session).get(`/owners/${ownerId}`)).json()
    return body?.data?.legal_form ?? body?.data?.owner?.legal_form
  }).toBe('sci')
})

test("an owner's tax number goes to its tax profile", async ({ page, request }) => {
  await signIn(page, session)
  await page.goto(`/owners/${ownerId}/edit`)
  const taxNumber = page.getByTestId('owner-tax-number')
  await expect(taxNumber).toBeVisible()
  await taxNumber.fill('1234567A')
  const manager = page.getByTestId('designated-contact-input')
  if ((await manager.count()) && !(await manager.inputValue())) await manager.fill('Awa Koné')
  const company = page.locator('#companyName')
  if ((await company.count()) && !(await company.inputValue())) await company.fill('Live categories Ets')
  await page.getByTestId('save-button').click()
  await expect.poll(async () => {
    const body = await (await api(request, session).get(`/tax/accounts/owner/${ownerId}`)).json()
    const list = Array.isArray(body?.data) ? body.data : (body?.data?.items ?? body?.data?.accounts ?? [])
    return list.some((a: { account_number_last4?: string }) => a.account_number_last4 === '567A')
  }).toBe(true)
})

test("a renter's tax number is checked against the country's format", async ({ page, request }) => {
  const stamp = Date.now()
  const created = await api(request, session).post('/renters', {
    renter_type: 'company',
    company_name: `Live categories R ${stamp}`,
    email: `live.r.${stamp}@example.test`,
    phone: `+2250709${String(stamp).slice(-6)}`,
  })
  expect(created.status()).toBe(201)
  const body = await created.json()
  const renterId: string = body.data?.renter?.id ?? body.data?.id
  try {
    await signIn(page, session)
    await page.goto(`/renters/${renterId}/edit`)
    const taxNumber = page.getByTestId('renter-tax-number')
    await expect(taxNumber).toBeVisible()
    await taxNumber.fill('123')
    await taxNumber.blur()
    await expect(page.getByRole('alert').filter({ hasText: /./ }).first()).toBeVisible()
    await page.getByTestId('save-button').click()
    // Save is blocked: nothing was stored.
    const after = await (await api(request, session).get(`/renters/${renterId}`)).json()
    expect(after.data?.renter?.tax_number ?? null).toBeNull()

    await taxNumber.fill('1234567A')
    await page.getByTestId('save-button').click()
    await expect.poll(async () => {
      const r = await (await api(request, session).get(`/renters/${renterId}`)).json()
      return r.data?.renter?.tax_number
    }).toBe('1234567A')
  } finally {
    await api(request, session).del(`/renters/${renterId}`)
  }
})

test('an SCI owner records its kind from the owner form', async ({ page, request }) => {
  const c = api(request, session)
  // The owner is a company by now; make it an SCI through the API so the form asks for its kind.
  await c.patch(`/owners/${ownerId}`, { legal_form: 'sci' })
  await signIn(page, session)
  await page.goto(`/owners/${ownerId}/edit`)
  const kind = page.getByTestId('owner-legal-form-subcategory')
  await expect(kind).toBeVisible()
  expect(await optionValues(page, 'owner-legal-form-subcategory')).toContain('sci_location')
  await pickOption(page, 'owner-legal-form-subcategory', 'sci_location')
  const manager = page.getByTestId('designated-contact-input')
  if (!(await manager.inputValue())) await manager.fill('Awa Koné')
  await page.getByTestId('save-button').click()
  await expect.poll(async () => {
    const body = await (await c.get(`/tax/accounts/owner/${ownerId}`)).json()
    const accounts = Array.isArray(body?.data) ? body.data : body?.data?.accounts ?? []
    return accounts.find((a: { taxpayer_subcategory?: string }) => a.taxpayer_subcategory)?.taxpayer_subcategory
  }).toBe('sci_location')

  // A legal form without kinds does not ask.
  await page.goto(`/owners/${ownerId}/edit`)
  await pickOption(page, 'owner-legal-form', 'sarl')
  await expect(page.getByTestId('owner-legal-form-subcategory')).toHaveCount(0)
})
