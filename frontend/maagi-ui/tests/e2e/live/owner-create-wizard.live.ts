/**
 * Live end-to-end (real dev backend, no mocks): the three-step owner creation wizard. Covers an individual with
 * the phone left blank, a company SCI with its type and legal representative (and the document preview), a
 * succession chosen from More types (deceased saved, payouts held), the invitation switch (off by default, the
 * button label follows it), payout accounts added in the drawer (a bank transfer and mobile money) and a draft
 * saved, restored after a reload and resumed. Owners are named
 * "Live wizard <stamp>" and deleted at the end.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/owner-create-wizard.live.ts
 *
 * Env: LIVE_API_BASE, LIVE_ADMIN_EMAIL, LIVE_PASSWORD or LIVE_SESSION_FILE (see support/session.ts).
 */
import { expect, test, type Page } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'
import { optionValues, pickOption, searchOptions } from './support/selectMenu'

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
  // Every owner this run made, found by name, so a failed test never leaves one behind.
  const body = await (await c.get(`/owners?search=${encodeURIComponent('Live wizard')}&limit=50`)).json()
  const rows: Array<{ id: string; first_name?: string; company_name?: string }> = body?.data?.items ?? []
  const ids = new Set(created)
  for (const r of rows) if (`${r.first_name ?? ''}${r.company_name ?? ''}`.includes('Live wizard')) ids.add(r.id)
  for (const id of ids) await c.del(`/owners/${id}`)
})

async function openWizard(page: Page) {
  await signIn(page, session)
  await page.goto('/owners/create')
  await expect(page.getByTestId('owner-type-card-individual')).toBeVisible()
}

async function ownerIdAfterCreate(page: Page): Promise<string> {
  await page.waitForURL(/\/owners\/[0-9a-f-]{36}/, { timeout: 30_000 })
  const id = page.url().match(/\/owners\/([0-9a-f-]{36})/)![1]
  created.push(id)
  return id
}

async function ownerRecord(request: Parameters<typeof api>[0], id: string) {
  const body = await (await api(request, session).get(`/owners/${id}`)).json()
  return body.data?.owner ?? body.data
}

test('an individual is created with the phone left blank and no invitation', async ({ page, request }) => {
  await openWizard(page)
  await page.locator('#firstName').fill(`Live wizard ${stamp}`)
  await page.locator('#lastName').fill('Individual')
  await page.locator('#email').fill(`live.wizard.${stamp}@example.test`)
  // The preview follows what is typed.
  await expect(page.getByTestId('owner-preview-name')).toContainText(`Live wizard ${stamp}`)
  await expect(page.getByTestId('owner-onboarding-portal')).toHaveText('Off')
  await page.getByTestId('owner-wizard-continue').click()
  await expect(page.getByTestId('owner-tax-number')).toBeVisible()
  await page.getByTestId('owner-wizard-continue').click()
  await expect(page.getByTestId('owner-review-name')).toContainText(`Live wizard ${stamp}`)
  await expect(page.getByTestId('owner-invite-toggle')).toHaveAttribute('aria-checked', 'false')
  await expect(page.getByTestId('owner-wizard-submit')).toHaveText('Create owner')
  await page.getByTestId('owner-wizard-submit').click()
  const id = await ownerIdAfterCreate(page)
  const owner = await ownerRecord(request, id)
  expect(owner.first_name).toBe(`Live wizard ${stamp}`)
  expect(owner.phone ?? '').toBe('')
  expect(owner.invitation_status ?? 'none').toBe('none')
})

test('a company SCI records its type and legal representative, and the preview names both', async ({ page, request }) => {
  await openWizard(page)
  await page.getByTestId('owner-type-card-company').click()
  await page.locator('#companyName').fill(`Live wizard ${stamp} SCI`)
  await searchOptions(page, 'owner-legal-form', 'Société civile immobilière')
  await expect(page.getByTestId('owner-legal-form-option-sci')).toBeVisible()
  await expect(page.getByTestId('owner-legal-form-option-sarl')).toHaveCount(0)
  await pickOption(page, 'owner-legal-form', 'sci')
  const kind = page.getByTestId('owner-legal-form-subcategory')
  await expect(kind).toBeVisible()
  await kind.click()
  // Each kind comes with what it is, so staff can tell them apart.
  await expect(page.getByTestId('owner-legal-form-subcategory-option-sci_location')).toContainText('Rents out')
  await expect(page.getByTestId('owner-legal-form-subcategory-option-')).toContainText('Confirm later')
  await page.getByTestId('owner-legal-form-subcategory-option-sci_location').click()
  await page.locator('#email').fill(`live.wizard.sci.${stamp}@example.test`)
  await pickOption(page, 'manager-salutation-select', 'mrs')
  await page.getByTestId('designated-contact-input').fill('Aya Koné')
  await pickOption(page, 'manager-capacity-select', 'gerant')

  const preview = page.getByTestId('owner-document-preview')
  await expect(preview).toContainText(`Live wizard ${stamp} SCI, represented by`)
  await expect(preview).toContainText('Aya Koné')
  await expect(page.getByTestId('owner-kind-guidance')).toContainText('leave it unspecified')

  // Switching the legal form away removes the kind from the form.
  await pickOption(page, 'owner-legal-form', 'sarl')
  await expect(page.getByTestId('owner-legal-form-subcategory')).toHaveCount(0)
  await pickOption(page, 'owner-legal-form', 'sci')
  await pickOption(page, 'owner-legal-form-subcategory', 'sci_location')

  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-tax-number').fill('1234567A')
  await expect(page.getByTestId('owner-tax-representative-name')).toContainText('Aya Koné')
  await page.getByTestId('owner-wizard-continue').click()
  await expect(page.getByTestId('owner-review-tax-number')).toHaveText('••••567A')
  await expect(page.getByTestId('owner-review-subtitle')).toContainText('SCI')

  // Edit jumps back to the step and keeps the entries.
  await page.getByTestId('owner-review-edit-owner').click()
  await expect(page.locator('#companyName')).toHaveValue(`Live wizard ${stamp} SCI`)
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-submit').click()

  const id = await ownerIdAfterCreate(page)
  const owner = await ownerRecord(request, id)
  expect(owner.legal_form).toBe('sci')
  expect(owner.manager_name).toBe('Aya Koné')
  // The capacity is the legal representative's, shown on the owner page.
  await expect(page.getByTestId('owner-manager-capacity')).toBeVisible()
  await expect.poll(async () => {
    const reps = await (await api(request, session).get(`/owners/${id}/representatives`)).json()
    return (reps?.data?.representatives ?? []).find((r: { role: string }) => r.role === 'legal_representative')?.capacity
  }).toBe('gerant')
  await expect.poll(async () => {
    const body = await (await api(request, session).get(`/tax/accounts/owner/${id}`)).json()
    const accounts = Array.isArray(body?.data) ? body.data : body?.data?.accounts ?? []
    return accounts.find((a: { taxpayer_subcategory?: string }) => a.taxpayer_subcategory)?.taxpayer_subcategory
  }).toBe('sci_location')
})

test('an SA asks for its governance structure and stores the variant chosen', async ({ page, request }) => {
  await openWizard(page)
  await page.getByTestId('owner-type-card-company').click()
  await page.locator('#companyName').fill(`Live wizard ${stamp} SA`)
  await page.locator('#email').fill(`live.wizard.sa.${stamp}@example.test`)
  await page.getByTestId('designated-contact-input').fill('Yao Konan')
  // The two SA variants are one entry; the second field names the structure.
  expect(await optionValues(page, 'owner-legal-form')).toEqual(['', 'sarl', 'sarlu', 'sa', 'sas', 'sasu', 'gie', 'sci', 'other'])
  await expect(page.getByTestId('owner-legal-form-governance')).toHaveCount(0)
  await pickOption(page, 'owner-legal-form', 'sa')
  await expect(page.getByTestId('owner-legal-form-governance')).toBeVisible()
  expect(await optionValues(page, 'owner-legal-form-governance')).toEqual(['', 'sa_conseil_administration', 'sa_administrateur_general'])
  await pickOption(page, 'owner-legal-form-governance', 'sa_administrateur_general')
  await expect(page.getByTestId('owner-legal-form-governance')).toContainText('General administrator')
  // Only one conditional field at a time: no SCI type beside an SA.
  await expect(page.getByTestId('owner-legal-form-subcategory')).toHaveCount(0)
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-submit').click()
  const id = await ownerIdAfterCreate(page)
  expect((await ownerRecord(request, id)).legal_form).toBe('sa_administrateur_general')

  // Read back: SA with the structure preselected, and changing away clears it.
  await page.goto(`/owners/${id}/edit`)
  await expect(page.getByTestId('owner-legal-form')).toContainText('SA')
  await expect(page.getByTestId('owner-legal-form-governance')).toContainText('General administrator')
  await pickOption(page, 'owner-legal-form', 'sarl')
  await expect(page.getByTestId('owner-legal-form-governance')).toHaveCount(0)
})

test('a succession from More types saves the deceased and holds payouts', async ({ page, request }) => {
  await openWizard(page)
  await page.getByTestId('owner-type-more').click()
  await page.getByTestId('owner-type-menu-item-succession').click()
  await expect(page.getByTestId('owner-type-more-label')).toHaveText(/Succession/)

  await page.getByTestId('owner-succession-deceased-name').fill(`Live wizard ${stamp} Kouassi`)
  await page.getByTestId('owner-estate-fill-label').click()
  await expect(page.locator('#companyName')).toHaveValue(`Estate of the late Live wizard ${stamp} Kouassi`)
  await page.getByTestId('designated-contact-input').fill('Yao Kouassi')
  await page.locator('#email').fill(`live.wizard.estate.${stamp}@example.test`)
  await page.locator('#deathDate').fill('2026-01-31')
  await page.locator('#heirCount').fill('3')

  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-continue').click()
  await expect(page.getByTestId('owner-review-estate-hold')).toBeVisible()
  await page.getByTestId('owner-wizard-submit').click()

  const id = await ownerIdAfterCreate(page)
  await expect.poll(async () => {
    const body = await (await api(request, session).get(`/owners/${id}/succession`)).json()
    return body?.data?.case?.deceased_name
  }).toBe(`Live wizard ${stamp} Kouassi`)
  const body = await (await api(request, session).get(`/owners/${id}/succession`)).json()
  expect(body.data.payout_held).toBe(true)
  expect(body.data.case.heir_count).toBe(3)
})

test('payout accounts added in the drawer are listed masked and created with the owner', async ({ page, request }) => {
  await openWizard(page)
  await page.locator('#firstName').fill(`Live wizard ${stamp}`)
  await page.locator('#lastName').fill('Payout')
  await page.locator('#email').fill(`live.wizard.payout.${stamp}@example.test`)
  await page.locator('#phone').fill('+2250712345678')
  await page.locator('#phone').press('Tab') // let the phone input parse and format before moving on
  await expect(page.locator('#phone')).not.toHaveValue('')
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-continue').click()

  // The review reads like the design: short labels, the phone with its flag and grouping, "Payout accounts".
  await expect(page.getByTestId('owner-review-phone')).toContainText('+225')
  await expect(page.getByTestId('owner-review-phone')).toContainText('🇨🇮')
  await expect(page.locator('#review-bank-heading')).toContainText('Payout accounts')

  await page.getByTestId('add-bank-account-button').click()
  const drawer = page.getByTestId('owner-bank-drawer')
  await expect(drawer).toBeVisible()
  // Bank transfer shows no IBAN or SWIFT; switching to mobile money replaces the bank fields.
  await expect(drawer.locator('#drawerIban')).toHaveCount(0)
  await expect(page.getByTestId('bank-account-number')).toBeVisible()
  await page.getByTestId('payout-method-mobile_money').click()
  await expect(page.getByTestId('bank-account-number')).toHaveCount(0)

  let provider = ''
  const providerMenu = page.getByTestId('payout-provider-select')
  if (await providerMenu.count()) {
    await providerMenu.click()
    const first = page.locator('[role="option"]').first()
    provider = ((await first.textContent()) ?? '').trim()
    await first.click()
  } else {
    provider = 'Orange Money'
    await page.locator('#drawerProvider').fill(provider)
  }
  await page.locator('#drawerRecipient').fill('+2250707070707')
  await page.getByTestId('bank-account-label').fill('Pocket money')
  await page.getByTestId('bank-account-save').click()

  const summary = page.getByTestId('bank-account-summary-0')
  await expect(summary).toContainText('Mobile money')
  await expect(summary).toContainText('••••0707')
  await expect(summary).toContainText('Pocket money')
  await expect(summary).toContainText('Preferred')

  await page.getByTestId('owner-wizard-submit').click()
  const id = await ownerIdAfterCreate(page)
  await expect.poll(async () => {
    const body = await (await api(request, session).get(`/owners/${id}/bank-accounts`)).json()
    const rows: Array<{ account_type?: string; label?: string; bank_name?: string }> = body?.data?.items ?? body?.data ?? []
    return rows.find((r) => r.account_type === 'mobile_money')
  }).toMatchObject({ label: 'Pocket money', bank_name: provider })
  // The owner page lists it as a masked destination.
  await expect(page.getByTestId('bank-accounts-summary-list')).toContainText('••••0707')
})

test('the invitation is off by default and the action label follows the switch', async ({ page }) => {
  await openWizard(page)
  await page.locator('#firstName').fill(`Live wizard ${stamp}`)
  await page.locator('#lastName').fill('Invite')
  await page.locator('#email').fill(`live.wizard.invite.${stamp}@example.test`)
  await page.getByTestId('owner-wizard-continue').click()
  await page.getByTestId('owner-wizard-continue').click()

  const toggle = page.getByTestId('owner-invite-toggle')
  const submit = page.getByTestId('owner-wizard-submit')
  await expect(toggle).toHaveAttribute('aria-checked', 'false')
  await expect(submit).toHaveText('Create owner')
  await toggle.click()
  await expect(page.getByTestId('owner-invite-recipient-input')).toHaveValue(`live.wizard.invite.${stamp}@example.test`)
  await expect(submit).toHaveText('Create & invite owner')
  // Back to off: nothing is sent and the owner is not created here.
  await toggle.click()
  await expect(submit).toHaveText('Create owner')
  await expect(page.getByTestId('owner-invite-recipient')).toHaveCount(0)
})

test('a saved draft comes back after a reload and resumes on its step', async ({ page }) => {
  await openWizard(page)
  await page.locator('#firstName').fill(`Live wizard ${stamp}`)
  await page.locator('#lastName').fill('Draft')
  await page.locator('#email').fill(`live.wizard.draft.${stamp}@example.test`)
  await page.getByTestId('owner-wizard-continue').click()
  await expect(page.getByTestId('owner-tax-number')).toBeVisible()
  await page.getByTestId('owner-save-draft').click()

  await page.reload()
  await expect(page.getByTestId('owner-draft-banner')).toBeVisible()
  await page.getByTestId('owner-draft-resume').click()
  await expect(page.getByTestId('owner-tax-number')).toBeVisible()
  await page.getByTestId('owner-wizard-back').click()
  await expect(page.locator('#firstName')).toHaveValue(`Live wizard ${stamp}`)
  await expect(page.locator('#email')).toHaveValue(`live.wizard.draft.${stamp}@example.test`)

  // Leave nothing behind in the browser.
  await page.getByTestId('owner-save-draft').click()
  await page.reload()
  await page.getByTestId('owner-draft-discard').click()
  await expect(page.getByTestId('owner-draft-banner')).toHaveCount(0)
})
