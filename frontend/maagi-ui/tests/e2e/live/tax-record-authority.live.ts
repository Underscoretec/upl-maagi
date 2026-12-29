/**
 * Live end-to-end (real dev backend, no mocks): the tax authority comes from the country pack. The old
 * "new tax record" form lists the pack's tax centres; the record it creates puts the account in the
 * agency's country (a tax centre is not a jurisdiction) and the chosen centre on the declaration. The
 * account form names the taxpayer identifier as the pack does. The spec creates a company owner through
 * the API and deletes the declaration, the account and the owner when it ends.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-record-authority.live.ts
 *   LIVE_SESSION_FILE=login.json npx playwright test --project=live tests/e2e/live/tax-record-authority.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_ADMIN_EMAIL, LIVE_PASSWORD or LIVE_SESSION_FILE (see support/session.ts).
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

interface Office {
  code: string
  name: string
}

let session: LiveSession
let ownerId = ''
let ownerName = ''
let secondOwnerId = ''
let secondOwnerName = ''
let authority: { country_code: string; identifier_label: Record<string, string>; tax_centres: Office[] } | undefined
const cleanup: string[] = []

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const res = await c.get('/tax/authority')
  if (res.ok()) authority = (await res.json()).data

  const suffix = `${Date.now()}`
  ownerName = `E2E Authority ${suffix}`
  const owner = await c.post('/owners', {
    company_name: ownerName,
    first_name: 'E2E',
    last_name: `Authority-${suffix}`,
    email: `e2e-authority-${suffix}@smoke.maagi.test`,
    phone: `+225${suffix.slice(-10)}`,
    owner_type: 'company',
    status: 'active'
  })
  expect(owner.ok(), await owner.text()).toBeTruthy()
  ownerId = (await owner.json()).data.id

  secondOwnerName = `E2E Authority form ${suffix}`
  const second = await c.post('/owners', {
    company_name: secondOwnerName,
    first_name: 'E2E',
    last_name: `Authority-form-${suffix}`,
    email: `e2e-authority-form-${suffix}@smoke.maagi.test`,
    phone: `+225${String(Number(suffix.slice(-10)) + 1).padStart(10, '0')}`,
    owner_type: 'company',
    status: 'active'
  })
  expect(second.ok(), await second.text()).toBeTruthy()
  secondOwnerId = (await second.json()).data.id
})

test.afterAll(async ({ request }) => {
  if (!session) return
  const c = api(request, session)
  for (const path of cleanup.reverse()) await c.del(path)
  if (ownerId) await c.del(`/owners/${ownerId}`)
  if (secondOwnerId) await c.del(`/owners/${secondOwnerId}`)
})

test('the record form lists the pack tax centres and files the centre on the declaration', async ({ page, request }) => {
  test.skip(!authority || authority.tax_centres.length === 0, 'the country pack has no tax centres')
  const centre = authority!.tax_centres[0]

  await signIn(page, session)
  await page.goto('/property-tax/declarations/records')
  await page.getByTestId('create-tax-record').click()

  const centres = page.getByTestId('record-tax-centre').locator('option:not([value=""])')
  await expect(centres).toHaveText(authority!.tax_centres.map((o) => o.name))

  await page.getByTestId('record-owner-search').fill(ownerName)
  await page.getByTestId('record-owner-option').filter({ hasText: ownerName }).first().click()
  await page.getByTestId('record-tax-centre').selectOption(centre.code)
  await page.getByTestId('record-annual-amount').fill('150000')
  await page.getByTestId('record-submit').click()
  await expect(page.getByTestId('record-submit')).toHaveCount(0)

  const c = api(request, session)
  const accounts = (await (await c.get(`/tax/accounts/owner/${ownerId}`)).json()).data
  const list = Array.isArray(accounts) ? accounts : accounts.items ?? [accounts]
  expect(list).toHaveLength(1)
  expect(list[0].jurisdiction_code, 'the account is in the agency country, not in a tax centre').toBe(authority!.country_code)

  const decls = (await (await c.get(`/tax/declarations?search=${encodeURIComponent(ownerName)}&page_size=10`)).json()).data
  const items = decls.items ?? decls.declarations ?? []
  expect(items).toHaveLength(1)
  expect(items[0].tax_center ?? items[0].taxCenter).toBe(centre.name)
  cleanup.push(`/tax/accounts/${list[0].id}`, `/tax/declarations/${items[0].id}`)
})

test('the account form names the identifier as the pack does and creates the account in the agency country', async ({ page, request }) => {
  test.skip(!authority, 'the country pack has no tax authority')
  await signIn(page, session)
  await page.goto('/property-tax/accounts')
  const lang = (await page.evaluate(() => document.documentElement.lang || 'en')).slice(0, 2).toLowerCase()
  await page.getByRole('button', { name: /new|nouveau|ajouter|add/i }).first().click()
  const label = authority!.identifier_label[lang] || authority!.identifier_label.en
  await expect(page.getByTestId('account-number-label')).toContainText(label)
  // No jurisdiction to pick: the account is in the agency's country.
  await expect(page.locator('#jurisdiction')).toHaveCount(0)

  await page.locator('#owner-search').fill(secondOwnerName)
  await page.getByTestId('account-owner-option').filter({ hasText: secondOwnerName }).first().click()
  await page.locator('#account-number').fill('7654321B')
  await page.getByTestId('account-form-submit').click()
  await expect(page.getByTestId('account-form-submit')).toHaveCount(0)

  const c = api(request, session)
  const accounts = (await (await c.get(`/tax/accounts/owner/${secondOwnerId}`)).json()).data
  const list = Array.isArray(accounts) ? accounts : accounts.items ?? [accounts]
  expect(list).toHaveLength(1)
  expect(list[0].jurisdiction_code).toBe(authority!.country_code)
  cleanup.push(`/tax/accounts/${list[0].id}`)
})
