/**
 * Live end-to-end (real dev backend, no mocks): the tax profile form takes the taxpayer categories and
 * their subcategories from the country pack. The spec creates a company owner and its tax account through
 * the API, classes it as a large enterprise with a sector through the form, checks the read view shows
 * the pack's labels, moves it back to a company (the sector is cleared), then deletes what it created.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/tax-fiscal-profile.live.ts
 *   LIVE_SESSION_FILE=login.json npx playwright test --project=live tests/e2e/live/tax-fiscal-profile.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_ADMIN_EMAIL, LIVE_PASSWORD or LIVE_SESSION_FILE (see support/session.ts).
 * The agency's country must be Côte d'Ivoire (its pack has five taxpayer categories).
 */
import { expect, test } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'

let session: LiveSession
let ownerId = ''
let accountId = ''
let categories: Array<{ code: string; labels?: Record<string, string>; subcategories?: Array<{ code: string; labels?: Record<string, string> }> }> = []

// Labels come from the pack in the user's language (the page's lang), else English.
let lang = 'en'
const label = (labels: Record<string, string> | undefined, code: string) => labels?.[lang] || labels?.en || code

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const sets = (await (await c.get('/tax/rule-sets')).json()).data as Array<{ fiscal_year: number; taxpayer_categories?: typeof categories }>
  const year = new Date().getFullYear()
  const inForce = sets.filter((s) => (s.taxpayer_categories ?? []).length > 0).sort((a, b) => b.fiscal_year - a.fiscal_year)
  categories = (inForce.find((s) => s.fiscal_year <= year) ?? inForce[inForce.length - 1])?.taxpayer_categories ?? []

  const suffix = `${Date.now()}`
  const owner = await c.post('/owners', {
    company_name: `E2E Profile ${suffix}`,
    first_name: 'E2E',
    last_name: `Profile-${suffix}`,
    email: `e2e-profile-${suffix}@smoke.maagi.test`,
    phone: `+225${suffix.slice(-10)}`,
    owner_type: 'company',
    status: 'active'
  })
  expect(owner.ok(), await owner.text()).toBeTruthy()
  ownerId = (await owner.json()).data.id
  const account = await c.post('/tax/accounts', { owner_id: ownerId, jurisdiction_code: 'CI' })
  expect(account.ok(), await account.text()).toBeTruthy()
  const body = (await account.json()).data
  accountId = body.id
  expect(body.taxpayer_type, 'a company is pre-filled with the pack default for legal entities').toBe('legal_entity')
})

test.afterAll(async ({ request }) => {
  if (!session) return
  const c = api(request, session)
  if (accountId) await c.del(`/tax/accounts/${accountId}`)
  if (ownerId) await c.del(`/owners/${ownerId}`)
})

test('the profile form offers the pack categories and a category subcategories', async ({ page }) => {
  const large = categories.find((c) => c.code === 'large_enterprise')
  const company = categories.find((c) => c.code === 'legal_entity')
  test.skip(!large || !company || !(large.subcategories ?? []).length, 'the country pack has no large enterprise with subcategories')

  await signIn(page, session)
  await page.goto('/property-tax/accounts')
  lang = (await page.evaluate(() => document.documentElement.lang || 'en')).slice(0, 2).toLowerCase()
  await page.getByTestId(`tax-account-row-${accountId}`).getByTestId('tax-account-view').click()
  const profile = page.getByTestId('tax-fiscal-profile')
  await expect(profile.getByTestId('fiscal-taxpayer-type')).toHaveText(label(company!.labels, 'legal_entity'))

  await profile.getByTestId('fiscal-edit').click()
  const options = profile.locator('[data-testid^="fiscal-type-option-"]')
  await expect(options).toHaveText(categories.map((c) => label(c.labels, c.code)))
  // A company offers its own subcategories (the SCI kinds) when the pack has them.
  const companySubs = company!.subcategories ?? []
  if (companySubs.length) await expect(profile.getByTestId('fiscal-sector-select').locator('option')).toHaveCount(companySubs.length + 1)
  else await expect(profile.getByTestId('fiscal-sector-select')).toHaveCount(0)

  await profile.getByTestId('fiscal-type-select').selectOption('large_enterprise')
  const subs = large!.subcategories!
  await expect(profile.getByTestId('fiscal-sector-select').locator('option')).toHaveCount(subs.length + 1)
  const sector = subs[subs.length - 1]
  await profile.getByTestId('fiscal-sector-select').selectOption(sector.code)
  await profile.getByTestId('fiscal-save').click()
  await expect(profile.getByTestId('fiscal-taxpayer-type')).toHaveText(label(large!.labels, 'large_enterprise'))
  await expect(profile.getByTestId('fiscal-sector')).toHaveText(label(sector.labels, sector.code))

  // Back to a company: the large enterprise sector does not belong to it and is cleared.
  await profile.getByTestId('fiscal-edit').click()
  await profile.getByTestId('fiscal-type-select').selectOption('legal_entity')
  if (companySubs.length) await expect(profile.getByTestId('fiscal-sector-select')).toHaveValue('')
  else await expect(profile.getByTestId('fiscal-sector-select')).toHaveCount(0)
  await profile.getByTestId('fiscal-save').click()
  await expect(profile.getByTestId('fiscal-taxpayer-type')).toHaveText(label(company!.labels, 'legal_entity'))
  // No subcategory saved: shown as not set where the company has subcategories, hidden otherwise.
  if (companySubs.length) await expect(profile.getByTestId('fiscal-sector')).not.toContainText(label(sector.labels, sector.code))
  else await expect(profile.getByTestId('fiscal-sector')).toHaveCount(0)
})
