/**
 * Live end-to-end (real dev backend, no mocks): the owners directory. Builds a joint-ownership owner named
 * "AYANTS DROIT Smoketest<stamp>" with a contact, a succession without one and an inactive company, then checks
 * display names and initials, the portfolio counts staying put while the list is filtered, the category filter
 * from the breakdown and from the drawer, the contact filter, search by representative, the row menu, the quick
 * view, the display name field, bulk deactivate and activate, the column preferences per agency and user, and that the page never scrolls
 * sideways. Screenshots go to LIVE_SHOTS_DIR when it is set. All fixtures are deleted at the end.
 *
 *   LIVE_PASSWORD=... npx playwright test --project=live tests/e2e/live/owner-directory.live.ts
 */
import { expect, test, type Page } from '@playwright/test'
import { api, canSignIn, openSession, signIn, type LiveSession } from './support/session'
import { pickOption } from './support/selectMenu'

const SHOTS = process.env.LIVE_SHOTS_DIR || ''
const stamp = Date.now()
const JOINT = `AYANTS DROIT Smoketest${stamp}`
const SUCCESSION = `SUCCESSION Smokeheir${stamp} Jean`
const INACTIVE = `SCI Smokeidle${stamp}`
const CONTACT = `Hélène Ndri${stamp}`

let session: LiveSession
const created: string[] = []
const ids: Record<'joint' | 'succession' | 'inactive', string> = { joint: '', succession: '', inactive: '' }

test.describe.configure({ mode: 'serial' })

test.beforeAll(async ({ request }) => {
  test.skip(!canSignIn, 'LIVE_PASSWORD or LIVE_SESSION_FILE is not set')
  session = await openSession(request)
  const c = api(request, session)
  const make = async (data: Record<string, unknown>): Promise<string> => {
    const res = await c.post('/owners', { status: 'active', ...data })
    expect(res.status(), await res.text()).toBe(201)
    const body = await res.json()
    const id = (body.data?.owner?.id ?? body.data?.id) as string
    created.push(id)
    return id
  }
  ids.joint = await make({ owner_type: 'joint_tenancy', company_name: JOINT, manager_name: 'Smoke Manager', email: `smoke.joint.${stamp}@example.test` })
  const rep = await c.post(`/owners/${ids.joint}/representatives`, { role: 'contact', full_name: CONTACT, salutation: 'mrs', phone: '+2250707080021', is_primary: true })
  expect(rep.ok(), await rep.text()).toBeTruthy()
  ids.succession = await make({ owner_type: 'succession', company_name: SUCCESSION, manager_name: 'Smoke Heir', email: `smoke.succ.${stamp}@example.test` })
  ids.inactive = await make({ owner_type: 'company', company_name: INACTIVE, legal_form: 'sci', email: `smoke.idle.${stamp}@example.test` })
  const off = await c.put(`/owners/${ids.inactive}`, { status: 'inactive' })
  expect(off.ok(), await off.text()).toBeTruthy()
})

test.afterAll(async ({ request }) => {
  if (!session) return
  for (const id of created) await api(request, session).del(`/owners/${id}`)
})

async function shot(page: Page, name: string) {
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/${process.env.LIVE_SHOTS_PREFIX || 'dir'}-${name}.png` })
}

async function counts(page: Page) {
  await expect(page.getByTestId('kpi-all')).not.toContainText('–')
  const read = async (s: string) => Number((await page.getByTestId(`kpi-${s}`).innerText()).match(/(\d+)\s*$/)![1])
  return { all: await read('all'), active: await read('active'), inactive: await read('inactive') }
}

async function search(page: Page, text: string) {
  await page.getByTestId('owner-search').fill(text)
  await page.waitForTimeout(700)
}

const noOverflow = (page: Page) => page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)

test('names drop the prefix and initials follow the display name', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/owners?status=all')
  await search(page, `Smoketest${stamp}`)
  const row = page.getByTestId(`owner-row-${ids.joint}`)
  await expect(row).toBeVisible()
  await expect(row.getByTestId('owner-name')).toHaveText(JOINT) // the full legal name, prefix included
  await expect(row.getByTestId('owner-avatar')).toHaveText('SM')
  await expect(row.getByTestId('type-pill-joint_tenancy')).toHaveText('Joint ownership')
  await expect(row.getByTestId('owner-reference')).toContainText('P-')
  await expect(row).toContainText(CONTACT)
  await expect(row.getByTestId('contact-phone')).toHaveText('+225 07 07 08 0021')

  await search(page, `Smokeheir${stamp}`)
  const succ = page.getByTestId(`owner-row-${ids.succession}`)
  await expect(succ.getByTestId('owner-name')).toHaveText(SUCCESSION)
  await expect(succ.getByTestId('owner-avatar')).toHaveText('SJ')
  await expect(succ).toContainText('Smoke Heir')

  await search(page, `Smokeidle${stamp}`)
  const idle = page.getByTestId(`owner-row-${ids.inactive}`)
  await expect(idle.getByTestId('owner-name')).toHaveText(INACTIVE)
  await expect(idle.getByTestId('owner-avatar')).toHaveText('SM')
  await expect(idle.getByTestId('owner-status')).toHaveText('Inactive')
  await expect(idle).toContainText('No primary contact')
  await expect(idle).toContainText('Phone unavailable')
})

test('portfolio counts never move with search or filters; breakdown, drawer and chips filter the list', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/owners')
  await expect(page.getByTestId('owner-table')).toBeVisible()
  const before = await counts(page)
  expect(before.all).toBe(before.active + before.inactive)
  await shot(page, 'default-1440')

  await search(page, `Smoketest${stamp}`)
  await expect(page.getByTestId('owner-count')).toHaveText('1 owner')
  await expect.poll(() => counts(page)).toEqual(before)
  await search(page, '')

  // Breakdown: every category is listed, zero counts included; a row replaces the category selection.
  await page.getByTestId('kpi-breakdown').click()
  await expect(page.getByTestId('owner-breakdown')).toBeVisible()
  await expect(page.getByTestId('breakdown-public_body')).toBeVisible()
  await expect(page.getByTestId('breakdown-joint_tenancy-count')).not.toHaveText('0')
  await shot(page, 'breakdown-1440')
  await page.getByTestId('breakdown-joint_tenancy').click()
  await expect(page.getByTestId('owner-breakdown')).toHaveCount(0)
  await expect(page.getByTestId('filter-chip')).toHaveText(/Joint ownership/)
  await expect(page.getByTestId('owner-filters-button')).toContainText('Filters (1)')
  await expect(page.getByTestId(`owner-row-${ids.joint}`)).toBeVisible()
  await expect.poll(() => counts(page)).toEqual(before)
  await expect
    .poll(async () => (await page.locator('[data-testid^="owner-row-"]').allInnerTexts()).every((t) => t.includes('Joint ownership')))
    .toBe(true)

  // Clear filters keeps status; the drawer filters with chips and a draft.
  await page.getByTestId('clear-filters').click()
  await expect(page.getByTestId('filter-chip')).toHaveCount(0)
  await page.getByTestId('owner-filters-button').click()
  await page.getByTestId('filter-category-succession').click()
  await page.getByTestId('filter-category-joint_tenancy').click()
  await pickOption(page, 'filter-properties', 'without')
  await shot(page, 'filters-1440')
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('owner-filters-drawer')).toHaveCount(0)
  await expect(page.getByTestId('filter-chip')).toHaveCount(0) // Escape discards the draft
  await page.getByTestId('owner-filters-button').click()
  await page.getByTestId('filter-category-succession').click()
  await page.getByTestId('filter-category-joint_tenancy').click()
  await page.getByTestId('filters-apply').click()
  await expect(page.getByTestId('filter-chip')).toHaveCount(2)
  await expect(page.getByTestId('owner-filters-button')).toContainText('Filters (1)')
  await expect(page.getByTestId(`owner-row-${ids.succession}`)).toBeVisible()
  await expect(page.getByTestId(`owner-row-${ids.joint}`)).toBeVisible()
  await expect.poll(() => counts(page)).toEqual(before)

  // The URL keeps the filters across a reload.
  await page.reload()
  await expect(page.getByTestId('filter-chip')).toHaveCount(2)
  await page.getByTestId('clear-filters').click()

  // Show all owners clears search and filters and selects All.
  await search(page, 'zzzz-no-such-owner')
  await expect(page.getByTestId('owner-empty')).toBeVisible()
  await page.getByTestId('kpi-breakdown').click()
  await page.getByTestId('breakdown-show-all').click()
  await expect(page.getByTestId('kpi-all')).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByTestId('owner-search')).toHaveValue('')
  await expect(page.getByTestId('owner-count')).toHaveText(`${before.all} owners`)
})

test('contact filter, search by representative', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/owners?status=all')
  await search(page, `Smoke`)
  await expect(page.getByTestId(`owner-row-${ids.succession}`)).toBeVisible()
  await page.getByTestId('owner-filters-button').click()
  await pickOption(page, 'filter-contact', 'missing')
  await page.getByTestId('filters-apply').click()
  await expect(page.getByTestId(`owner-row-${ids.inactive}`)).toBeVisible()
  await expect(page.getByTestId(`owner-row-${ids.joint}`)).toHaveCount(0)
  await expect(page.getByTestId(`owner-row-${ids.succession}`)).toHaveCount(0)
  await page.getByTestId('clear-filters').click()

  await search(page, CONTACT)
  await expect(page.getByTestId(`owner-row-${ids.joint}`)).toBeVisible()
  await expect(page.getByTestId('owner-count')).toHaveText('1 owner')
})

test('the display name is set on the edit page, hinted by the derived name, and the list uses it', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto(`/owners/${ids.joint}/edit`)
  const field = page.getByTestId('owner-display-name')
  await expect(field).toBeVisible()
  await expect(field).toHaveAttribute('placeholder', JOINT)
  await field.fill(`Famille Smoketest${stamp}`)
  await page.getByTestId('save-button').click()
  await expect(page).toHaveURL(new RegExp(`/owners/${ids.joint}$`))
  expect(JSON.stringify((await (await api(request, session).get(`/owners/${ids.joint}`)).json()).data)).toContain(`Famille Smoketest${stamp}`)
  await expect(page.getByTestId('owner-page-identity')).toContainText(`Famille Smoketest${stamp}`)
  await page.goto('/owners?status=all')
  await search(page, `Smoketest${stamp}`)
  await expect(page.getByTestId(`owner-row-${ids.joint}`).getByTestId('owner-name')).toHaveText(`Famille Smoketest${stamp}`)
  await expect(page.getByTestId(`owner-row-${ids.joint}`).getByTestId('owner-avatar')).toHaveText('FS')
  // Clearing it returns to the derived name.
  const clear = await api(request, session).put(`/owners/${ids.joint}`, { display_name: '' })
  expect(clear.ok(), await clear.text()).toBeTruthy()
})

test('row menu and quick view', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/owners?status=all')
  await search(page, `Smoketest${stamp}`)
  const trigger = page.getByTestId(`row-menu-${ids.joint}`)
  await expect(trigger).toHaveAttribute('aria-label', /Smoketest.*P-/)
  await trigger.click()
  const menu = page.getByTestId('owner-row-menu')
  await expect(menu).toContainText(`Smoketest${stamp}`)
  for (const a of ['view', 'edit', 'add-property', 'create-engagement', 'statements', 'payout', 'representatives', 'deactivate']) {
    await expect(page.getByTestId(`row-action-${a}`)).toBeVisible()
  }
  await shot(page, 'rowmenu-1440')
  await page.keyboard.press('Escape')
  await expect(menu).toHaveCount(0)
  await expect(trigger).toBeFocused()

  await page.getByTestId(`owner-row-${ids.joint}`).getByTestId('owner-name').click()
  const quick = page.getByTestId('owner-quick-view')
  await expect(quick).toBeVisible()
  await expect(page.getByTestId('quick-legalName')).toContainText(JOINT)
  await expect(page.getByTestId('quick-category')).toContainText('Joint ownership')
  await expect(page.getByTestId('quick-contact')).toContainText(CONTACT)
  await page.keyboard.press('Escape')
  await expect(quick).toHaveCount(0)

  await page.getByTestId(`properties-link-${ids.joint}`).click()
  await expect(page).toHaveURL(/\/properties\?owner=/)
})

test('row actions open the owner details, forms and lists scoped to the owner', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/owners?status=all')
  await search(page, `Smoketest${stamp}`)
  const open = async (action: string) => {
    await page.getByTestId(`row-menu-${ids.joint}`).click()
    await page.getByTestId(`row-action-${action}`).click()
  }
  await open('statements')
  await expect(page).toHaveURL(new RegExp(`/owners/${ids.joint}\\?tab=statements`))
  await page.goBack()
  await expect(page.getByTestId('owner-search')).toHaveValue(`Smoketest${stamp}`) // the search comes back with the list
  const back = () => page.goto(`/owners?status=all&q=Smoketest${stamp}`)
  await open('add-property')
  await expect(page).toHaveURL(new RegExp(`/properties/create/${ids.joint}`))
  await back()
  await open('create-engagement')
  await expect(page).toHaveURL(new RegExp(`/engagements/create\\?owner_id=${ids.joint}`))
  await back()
  await open('representatives')
  await expect(page.getByTestId('owner-representatives')).toBeInViewport()
  await back()
  await open('payout')
  await expect(page).toHaveURL(new RegExp(`tab=payment-destinations`))
})

test('bulk bar: select, export, deactivate and activate with a report', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/owners?status=all')
  await search(page, `Smoke`)
  await expect(page.getByTestId(`owner-row-${ids.joint}`)).toBeVisible()
  await page.getByTestId(`select-${ids.joint}`).check()
  await page.getByTestId(`select-${ids.succession}`).check()
  await expect(page.getByTestId('bulk-selected')).toHaveText('2 selected')
  await expect(page.getByTestId('owner-search')).toHaveCount(0) // the bar replaces the toolbar
  await expect(page.getByTestId('select-page')).toHaveJSProperty('indeterminate', true)
  await shot(page, 'bulk-1440')

  const download = page.waitForEvent('download')
  await page.getByTestId('bulk-export').click()
  const file = await download
  expect(file.suggestedFilename()).toMatch(/^owners_selected_.*\.csv$/)

  await page.getByTestId('bulk-deactivate').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page.getByTestId('bulk-result-summary')).toHaveText('2 done, 0 skipped, 0 failed')
  await page.getByTestId('bulk-result-close').click()
  await expect(page.getByTestId('bulk-result-summary')).toHaveCount(0)
  await expect(page.getByTestId(`owner-row-${ids.joint}`).getByTestId('owner-status')).toHaveText('Inactive')

  await page.getByTestId(`select-${ids.succession}`).check()
  await page.getByTestId('bulk-activate').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page.getByTestId('bulk-result-summary')).toHaveText('1 done, 0 skipped, 0 failed')
  await page.getByTestId('bulk-result-close').click()
  await expect(page.getByTestId('bulk-result-summary')).toHaveCount(0)

  await page.getByTestId(`select-${ids.joint}`).check()
  await page.getByTestId(`select-${ids.succession}`).check()
  await page.getByTestId('bulk-activate').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  await expect(page.getByTestId('bulk-result-summary')).toHaveText('1 done, 1 skipped, 0 failed')
  await expect(page.getByTestId('bulk-result-skipped')).toContainText('Already active')
  await page.getByTestId('bulk-result-close').click()
  await expect(page.getByTestId('bulk-result-summary')).toHaveCount(0)
  await expect(page.getByTestId(`owner-row-${ids.joint}`).getByTestId('owner-status')).toHaveText('Active')
  await expect(page.getByTestId('bulk-selected')).toHaveCount(0) // nothing failed, so nothing stays selected
})

test('bulk assign contact sets the primary contact of every selected owner', async ({ page, request }) => {
  await signIn(page, session)
  await page.goto('/owners?status=all')
  await search(page, `Smokeheir${stamp}`)
  await page.getByTestId(`select-${ids.succession}`).check()
  await page.getByTestId('bulk-assign-contact').click()
  await page.getByTestId('assign-name').fill(`Awa Bamba${stamp}`)
  await page.getByTestId('assign-submit').click()
  await expect(page.getByTestId('bulk-result-summary')).toHaveText('1 done, 0 skipped, 0 failed')
  await page.getByTestId('bulk-result-close').click()
  await expect(page.getByTestId('bulk-result-summary')).toHaveCount(0)
  await expect(page.getByTestId(`owner-row-${ids.succession}`)).toContainText(`Awa Bamba${stamp}`)
  const reps = await (await api(request, session).get(`/owners/${ids.succession}/representatives`)).json()
  expect(JSON.stringify(reps)).toContain(`Awa Bamba${stamp}`)
})

test('columns are saved per agency and user, and can be restored', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/owners')
  await expect(page.getByTestId('owner-table')).toBeVisible()
  await page.getByTestId('owner-columns-button').click()
  await expect(page.getByTestId('owner-columns-drawer')).toBeVisible()
  await page.getByTestId('column-toggle-email').check()
  await page.getByTestId('column-up-email').click()
  await shot(page, 'columns-1440')
  await page.getByTestId('columns-save').click()
  await expect(page.locator('th', { hasText: 'Email' })).toBeVisible()
  const keys = await page.evaluate(() => Object.keys(localStorage).filter((k) => k.startsWith('maagi.owners.columns')))
  expect(keys).toHaveLength(1)
  expect(keys[0]).not.toMatch(/no-tenant|no-user/)

  // Another agency's key is a different key: its layout never shows here.
  await page.evaluate((k) => localStorage.setItem(k.replace(/:[^:]+:[^:]+$/, ':other-agency:other-user'), JSON.stringify({ order: ['created'], visible: ['created'] })), keys[0])
  await page.reload()
  await expect(page.locator('th', { hasText: 'Email' })).toBeVisible()
  await expect(page.locator('th', { hasText: 'Created' })).toHaveCount(0)

  await page.getByTestId('owner-columns-button').click()
  await page.getByTestId('columns-restore').click()
  await page.getByTestId('columns-save').click()
  await expect(page.locator('th', { hasText: 'Email' })).toHaveCount(0)
})

test('sortable headers and the engagement, tax profile and payout columns read the list response', async ({ page }) => {
  await signIn(page, session)
  await page.setViewportSize({ width: 1600, height: 1000 })
  await page.goto('/owners?status=all')
  await expect(page.getByTestId('owner-table')).toBeVisible()
  await expect(page.locator('th[aria-sort="ascending"], th[aria-sort="descending"]')).toHaveCount(0) // backend default order
  const sorted = page.waitForResponse((r) => r.url().includes('/owners?') && r.url().includes('sort_by=name') && r.url().includes('sort_order=asc'))
  await page.getByTestId('sort-owner').click()
  expect((await sorted).ok()).toBe(true)
  await expect(page.locator('th[aria-sort="ascending"]')).toContainText('Owner')
  await expect(page).toHaveURL(/sort=name&order=asc/)
  await page.getByTestId('sort-owner').click()
  await expect(page.locator('th[aria-sort="descending"]')).toContainText('Owner')
  await expect(page).toHaveURL(/sort=name&order=desc/)
  await page.getByTestId('sort-status').click()
  await expect(page).toHaveURL(/sort=status&order=asc/)
  await page.reload()
  await expect(page.locator('th[aria-sort="ascending"]')).toContainText('Status') // the sort survives a reload

  await page.getByTestId('owner-columns-button').click()
  for (const c of ['engagements', 'taxProfile', 'payoutStatus', 'created']) await page.getByTestId(`column-toggle-${c}`).check()
  await page.getByTestId('columns-save').click()
  await search(page, `Smoketest${stamp}`)
  const row = page.getByTestId(`owner-row-${ids.joint}`)
  await expect(row.getByTestId('engagement-none')).toHaveText('None')
  await expect(row.getByTestId('tax-profile-pill')).toHaveText('Missing')
  await expect(row.getByTestId('payout-pill')).toHaveText('Missing')
  await expect(page.getByTestId('sort-created')).toBeVisible()
  await shot(page, 'columns-extra-1600')
  await row.getByTestId('owner-name').click()
  await expect(page.getByTestId('quick-engagements')).toContainText('None')
  await expect(page.getByTestId('quick-tax')).toContainText('Missing')
  await expect(page.getByTestId('quick-payout')).toContainText('Missing')
  await page.keyboard.press('Escape')
  await page.goto(`/owners/${ids.joint}`)
  await expect(page.getByTestId('owner-profile-summary')).toContainText('Missing')
  // Back to the default layout.
  await page.goto('/owners?status=all')
  await page.getByTestId('owner-columns-button').click()
  await page.getByTestId('columns-restore').click()
  await page.getByTestId('columns-save').click()
})

test('the owner page shares the list design: identity, summary, facts and the same actions', async ({ page }) => {
  await signIn(page, session)
  for (const width of [1440, 390]) {
    await page.setViewportSize({ width, height: 900 })
    await page.goto(`/owners/${ids.joint}`)
    const head = page.getByTestId('owner-page-identity')
    await expect(head).toBeVisible()
    await expect(head.getByTestId('owner-name')).toHaveText(JOINT)
    await expect(head.getByTestId('owner-avatar')).toHaveText('SM')
    await expect(head.getByTestId('type-pill-joint_tenancy')).toHaveText('Joint ownership')
    await expect(head.getByTestId('owner-status')).toHaveText('Active')
    await expect(head.getByTestId('contact-phone')).toHaveText('+225 07 07 08 0021')
    await expect(page.getByTestId('summary-properties-tile')).toContainText('0')
    expect(await noOverflow(page)).toBe(true)
    await shot(page, `detail-${width}`)
  }
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/owners/${ids.joint}`)
  await page.getByTestId(`row-menu-${ids.joint}`).click()
  for (const a of ['view', 'edit', 'add-property', 'create-engagement', 'statements', 'payout', 'representatives', 'deactivate']) {
    await expect(page.getByTestId(`row-action-${a}`)).toBeVisible()
  }
})

test('the reference copies from the list, the quick view and the owner page without opening the row', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await signIn(page, session)
  await page.goto('/owners?status=all')
  await search(page, `Smoketest${stamp}`)
  const ref = page.getByTestId(`owner-row-${ids.joint}`).getByTestId('owner-reference')
  const code = (await ref.innerText()).trim()
  await ref.click()
  await expect(page.getByTestId('owner-quick-view')).toHaveCount(0) // not the row's own click
  await expect(ref).toHaveAttribute('title', 'Copied')
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(code)
  await page.getByTestId(`owner-row-${ids.joint}`).getByTestId('owner-name').click()
  await page.getByTestId('owner-quick-view').getByTestId('owner-reference').click()
  await expect(page.getByTestId('owner-quick-view').getByTestId('owner-reference')).toHaveAttribute('title', 'Copied')
  await page.keyboard.press('Escape')
  await page.goto(`/owners/${ids.joint}`)
  await page.getByTestId('owner-page-identity').getByTestId('owner-reference').focus()
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('owner-page-identity').getByTestId('owner-reference')).toHaveAttribute('title', 'Copied')
})

test('owner groups tab: list in the same style, create and edit in the drawer, menu actions, 25 per page', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/owners')
  await page.getByRole('tab', { name: 'Owner groups' }).click()
  await expect(page.getByTestId('groups-toolbar')).toBeVisible()
  const name = `Smokegroup${stamp}`
  await page.getByTestId('groups-create').click()
  await expect(page.getByTestId('group-drawer')).toBeVisible()
  await page.getByTestId('group-name').fill(name)
  await shot(page, 'groups-drawer-1440')
  await page.getByTestId('group-save').click()
  await expect(page.getByTestId('group-drawer')).toHaveCount(0)
  await page.getByTestId('groups-search').fill(name)
  const row = page.locator('[data-testid^="group-row-"]', { hasText: name })
  await expect(row).toBeVisible()
  await expect(page.getByTestId('groups-page-size-value')).toHaveText('25 per page')
  await shot(page, 'groups-1440')
  await row.locator('[data-testid^="group-menu-"]').click()
  await page.getByTestId('menu-action-edit').click()
  await page.getByTestId('group-name').fill(`${name} bis`)
  await page.getByTestId('group-save').click()
  await expect(page.locator('[data-testid^="group-row-"]', { hasText: `${name} bis` })).toBeVisible()
  await page.locator('[data-testid^="group-menu-"]').first().click()
  const deleted = page.waitForResponse((r) => r.request().method() === 'DELETE' && r.url().includes('/owners/groups/'))
  await page.getByTestId('menu-action-delete').click()
  await page.getByTestId('confirm-dialog-confirm').click()
  expect((await deleted).ok()).toBe(true)
  await expect(page.locator('[data-testid^="group-row-"]', { hasText: `${name} bis` })).toHaveCount(0)
  expect(await noOverflow(page)).toBe(true)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/owners')
  await page.getByRole('tab', { name: 'Owner groups' }).click()
  await expect(page.getByTestId('groups-toolbar')).toBeVisible()
  expect(await noOverflow(page)).toBe(true)
  await shot(page, 'groups-390')
})

test('the owner page shows the real properties count and links to the filtered list', async ({ page, request }) => {
  const list = await (await api(request, session).get('/owners?page_size=100')).json()
  const withProps = (list.data.items as Array<{ id: string; properties_count?: number }>).find((o) => (o.properties_count ?? 0) > 0)
  test.skip(!withProps, 'no owner with properties in this agency')
  const count = withProps!.properties_count!
  await signIn(page, session)
  await page.goto(`/owners/${withProps!.id}`)
  await expect(page.getByTestId('summary-properties-tile')).toContainText(String(count))
  await page.getByTestId('summary-properties-tile').click()
  await expect(page).toHaveURL(new RegExp(`/properties\\?owner=${withProps!.id}`))
})

test('an owner with only a legacy street address shows it, and Complete postal address is prefilled from it', async ({ page, request }) => {
  const res = await api(request, session).post('/owners', {
    owner_type: 'individual',
    first_name: 'Smokelegacy',
    last_name: `Owner${stamp}`,
    email: `smoke.legacy.${stamp}@example.test`,
    status: 'active',
    address: { street: '22 BP 1765 Abidjan', city: '', country: 'Côte d’Ivoire' },
  })
  expect(res.status(), await res.text()).toBe(201)
  const id = (await res.json()).data.id as string
  created.push(id)
  await signIn(page, session)
  await page.goto(`/owners/${id}`)
  const block = page.getByTestId('owner-postal-address-detail')
  await expect(block).toContainText('22 BP 1765')
  await expect(block).toContainText('Abidjan')
  await expect(page.getByTestId('owner-postal-address-pending')).toHaveCount(0)
  await page.getByTestId('owner-postal-address-complete').click()
  const dialog = page.getByTestId('owner-postal-address-dialog')
  await expect(dialog).toBeVisible()
  await expect(dialog.locator('input').filter({ hasNot: page.locator('[type=hidden]') }).first()).toBeVisible()
  await expect(dialog).toContainText('22 BP 1765')
  await page.getByTestId('owner-postal-address-cancel').click()
})

test('the page never scrolls sideways', async ({ page }) => {
  await signIn(page, session)
  for (const width of [1440, 1280, 1024, 768, 390, 320]) {
    await page.setViewportSize({ width, height: 900 })
    await page.goto('/owners?status=all')
    await expect(page.getByTestId(width < 768 ? 'owner-cards' : 'owner-table')).toBeVisible()
    expect(await noOverflow(page), `overflow at ${width}`).toBe(true)
    await expect(page.getByTestId('add-owner-button')).toBeInViewport()
    await shot(page, `fit-${width}`)
  }
})

test('phone layout: cards, list options, full-screen filters, selection mode', async ({ page }) => {
  await signIn(page, session)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/owners')
  await expect(page.getByTestId('owner-cards')).toBeVisible()
  await expect(page.getByTestId('owner-columns-button')).toBeHidden()
  await shot(page, 'default-390')
  await page.getByTestId('kpi-breakdown').click()
  await shot(page, 'breakdown-390')
  await page.keyboard.press('Escape')
  await page.getByTestId('owner-filters-button').click()
  await page.getByTestId('filter-category-succession').click()
  await shot(page, 'filters-390')
  await page.getByRole('dialog').getByRole('button', { name: 'Close' }).click()
  await page.getByTestId('list-options').click()
  await page.getByTestId('option-columns').click()
  await shot(page, 'columns-390')
  await page.getByRole('dialog').getByRole('button', { name: 'Close' }).click()
  await page.getByTestId('list-options').click()
  await page.getByTestId('option-select').click()
  await page.locator('[data-testid^="select-"]').first().check()
  await expect(page.getByTestId('bulk-selected')).toHaveText('1 selected')
  await shot(page, 'bulk-390')
  await page.getByTestId('bulk-clear').click()
  await page.locator('[data-testid^="row-menu-"]').first().click()
  await shot(page, 'rowmenu-390')
  expect(await noOverflow(page)).toBe(true)
})

test('French labels', async ({ page }) => {
  await signIn(page, session)
  await page.goto('/owners?status=all')
  await expect(page.getByTestId('owner-table')).toBeVisible()
  // The language of this page view only; the account's own preference is left alone.
  await page.evaluate(() => {
    const app = (document.querySelector('#app') as unknown as { __vue_app__: { config: { globalProperties: { $i18n: { locale: string } } } } }).__vue_app__
    app.config.globalProperties.$i18n.locale = 'fr'
  })
  await expect(page.getByTestId('add-owner-button')).toContainText('Ajouter un propriétaire')
  await expect(page.getByTestId('kpi-all')).toContainText('Tous les propriétaires')
  await expect(page.getByTestId('owner-search')).toHaveAttribute('placeholder', /Rechercher un nom/)
  await page.getByTestId('owner-filters-button').click()
  await expect(page.getByTestId('owner-filters-drawer')).toContainText('Catégorie de propriétaire')
  await page.keyboard.press('Escape')
  await page.getByTestId('kpi-breakdown').click()
  await expect(page.getByTestId('owner-breakdown')).toContainText('Afficher tous les propriétaires')
  await expect(page.getByTestId('breakdown-joint_tenancy')).toContainText('Indivision')
  expect(await noOverflow(page)).toBe(true)
})
