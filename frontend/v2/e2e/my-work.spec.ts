import { expect, test, type Page } from '@playwright/test'

import { mockApi, ok, paged } from './support/api'

const task = (id: string, title: string, over: Record<string, unknown> = {}) => ({
  id,
  source: 'task',
  work_type: 'general',
  title,
  status: 'open',
  priority: 'medium',
  editable: true,
  ...over,
})

/** A word with no spaces: it must wrap, not widen the page. */
const LONG = 'Vérificationdudossierlocatifcompletsansaucunespacepourtesterlacoupuredeslignes'

const TASKS = [
  task('t1', 'Call the owner about the renewal', {
    work_type: 'owner_decision',
    link_entity_type: 'owner',
    link_entity_id: 'owner-1',
  }),
  task('t2', LONG, { subtitle: LONG, priority: 'high', due_at: '2026-01-10T00:00:00Z' }),
  task('m1', 'Leak in the bathroom', {
    source: 'maintenance',
    work_type: 'maintenance',
    editable: false,
    link_entity_id: 'case-1',
    unit_label: 'B-204',
  }),
  ...Array.from({ length: 7 }, (_, i) => task(`x${i}`, `Collect rent ${i + 1}`)),
]

async function open(page: Page, path = '/en/agency/my-work') {
  let items = [...TASKS]
  const without = (id: string) => () => {
    items = items.filter((item) => item.id !== id)
    return ok({})
  }
  const api = await mockApi(page, {
    'GET /reporting/my-work': ok({
      my_agenda: [{ title: LONG, start_time: '2026-12-31T10:00:00Z' }],
      kpi_counts: { overdue: 1, to_do_today: 0 },
      last_updated: '2026-12-31T06:00:00Z',
    }),
    'GET /reporting/my-work/items': () =>
      ok({
        items,
        total: items.length,
        counts: { mine: items.length, agency: 12, unassigned: 0 },
      }),
    'GET /users': paged([{ id: 'user-2', first_name: 'Koffi', last_name: LONG }]),
    'POST /tasks': ok({}),
    'PATCH /tasks/t1': ok({}),
    'PATCH /tasks/t2': without('t2'),
  })
  await page.goto(path)
  await expect(page.getByTestId('my-work-view')).toBeVisible()
  await expect(page.locator('[data-testid="work-menu"]:visible').first()).toBeVisible()
  return api
}

/** The table or, on a phone, the cards: whichever is on screen. */
const menuOf = (page: Page, id: string) =>
  page.locator(`[data-testid="work-menu"][data-row="${id}"]:visible`)

async function choose(page: Page, id: string, action: string) {
  await menuOf(page, id).click()
  await page.getByTestId(`work-${action}`).click()
}

const sideways = (page: Page, selector: string) =>
  page
    .locator(selector)
    .first()
    .evaluate((el) => el.scrollWidth - el.clientWidth)

test('figures, tabs, filters and pages are kept in the address', async ({ page }) => {
  const api = await open(page)
  await expect(page.getByTestId('work-kpi-mine')).toHaveText('10')
  await expect(page.getByTestId('work-kpi-agency')).toHaveText('12')

  // A task about an owner: the record and the task menu.
  const owner = page.getByTestId('work-row').filter({ hasText: 'renewal' })
  await expect(owner.getByTestId('work-open')).toBeVisible()
  await expect(owner.getByTestId('work-menu')).toBeVisible()

  await page.getByRole('button', { name: 'Next' }).click()
  await expect(page).toHaveURL(/page=2/)
  await expect(page.getByTestId('work-row')).toHaveCount(2)

  await page.getByPlaceholder('Search work').fill('leak')
  await expect(page).toHaveURL(/q=leak/)
  await expect(page).not.toHaveURL(/page=/)
  await expect(page.getByTestId('work-row')).toHaveCount(1)

  await page.getByTestId('work-clear').click()
  await page.getByTestId('work-scope-unassigned').click()
  await expect(page).toHaveURL(/scope=unassigned/)
  await expect.poll(() => api.last('GET /reporting/my-work/items')?.query.scope).toBe('unassigned')
})

test('reassign warns about unsaved input and gives the focus back', async ({ page }) => {
  const api = await open(page)
  await choose(page, 't2', 'reassign')
  const dialog = page.getByTestId('reassign-dialog')
  await dialog.getByTestId('field-assignee').click()
  await page.getByRole('option', { name: /Koffi/ }).click()
  // The list is still closing: Escape would go to it.
  await expect(page.getByRole('listbox')).toBeHidden()
  expect(await sideways(page, '[data-testid="reassign-dialog"]')).toBeLessThanOrEqual(0)

  await page.keyboard.press('Escape')
  await page.getByTestId('confirm-leave-stay').click()
  await expect(page.getByRole('alertdialog')).toBeHidden()
  await expect(dialog).toBeVisible()
  await page.keyboard.press('Escape')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Leave' }).click()
  await expect(dialog).toBeHidden()
  await expect(menuOf(page, 't2')).toBeFocused()
  expect(api.calls('PATCH /tasks/t2')).toHaveLength(0)

  // Saved: the task leaves the list, so the focus goes to the tab.
  await choose(page, 't2', 'reassign')
  await dialog.getByTestId('field-assignee').click()
  await page.getByRole('option', { name: /Koffi/ }).click()
  await page.getByTestId('reassign-save').click()
  await expect(dialog).toBeHidden()
  await expect(page.getByTestId('work-scope-mine')).toBeFocused()
  expect(api.last('PATCH /tasks/t2')?.body).toEqual({
    action: 'assign',
    assignee_user_id: 'user-2',
  })
})

test('log time says it replaces the total, and 0 resets', async ({ page }) => {
  const api = await open(page)
  await choose(page, 't1', 'time')
  const dialog = page.getByTestId('time-dialog')
  await expect(dialog).toContainText('Replaces the time already recorded')
  await page.getByTestId('field-time').fill('5')
  await page.keyboard.press('Escape')
  await page.getByTestId('confirm-leave-stay').click()
  await expect(page.getByRole('alertdialog')).toBeHidden()
  await page.getByTestId('field-time').fill('0')
  await page.getByTestId('time-save').click()
  await expect(dialog).toBeHidden()
  await expect(menuOf(page, 't1')).toBeFocused()
  expect(api.last('PATCH /tasks/t1')?.body).toEqual({
    action: 'set_time_spent',
    time_spent_minutes: 0,
  })
})

test('cancel asks first and leaves the focus somewhere useful', async ({ page }) => {
  const api = await open(page)
  await choose(page, 't2', 'cancel')
  await page.getByTestId('confirm-action-cancel').click()
  await expect(menuOf(page, 't2')).toBeFocused()
  expect(api.calls('PATCH /tasks/t2')).toHaveLength(0)

  await choose(page, 't2', 'cancel')
  await page.getByTestId('confirm-action-confirm').click()
  await expect(page.getByTestId('confirm-action')).toBeHidden()
  await expect(page.getByTestId('work-scope-mine')).toBeFocused()
  expect(api.last('PATCH /tasks/t2')?.body).toEqual({ action: 'cancel' })
})

test('a new task is checked, warns before closing and is created', async ({ page }) => {
  const api = await open(page)
  await page.getByTestId('new-task').click()
  await page.getByTestId('task-save').click()
  await expect(page.getByTestId('task-dialog')).toContainText('Enter a title.')
  await page.getByTestId('field-title').fill('Visit the site')
  await page.keyboard.press('Escape')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Leave' }).click()
  await expect(page.getByTestId('new-task')).toBeFocused()

  await page.getByTestId('new-task').click()
  await page.getByTestId('field-title').fill('Visit the site')
  await page.getByTestId('task-save').click()
  await expect(page.getByTestId('task-dialog')).toBeHidden()
  await expect(page.getByTestId('new-task')).toBeFocused()
  expect(api.last('POST /tasks')?.body).toMatchObject({ title: 'Visit the site' })
})

test('the queue tabs and the row menu work from the keyboard', async ({ page }) => {
  await open(page)
  await page.getByTestId('work-scope-mine').focus()
  await page.keyboard.press('ArrowRight')
  await expect(page).toHaveURL(/scope=all/)
  await menuOf(page, 't1').focus()
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('work-start')).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(menuOf(page, 't1')).toBeFocused()
})

for (const width of [360, 900, 1440]) {
  test(`French fits at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 })
    await open(page, '/fr/agency/my-work')
    expect(await sideways(page, 'html')).toBeLessThanOrEqual(0)
    // The table scrolls inside its own box: the action column must not be cut off.
    if (width > 360)
      expect(await sideways(page, '[data-slot="table-container"]')).toBeLessThanOrEqual(0)
    for (const action of ['reassign', 'time', 'cancel']) {
      await choose(page, 't2', action)
      await expect(page.locator('[data-slot="dialog-content"]')).toBeVisible()
      expect(await sideways(page, '[data-slot="dialog-content"]'), action).toBeLessThanOrEqual(0)
      await page.keyboard.press('Escape')
      await expect(page.locator('[data-slot="dialog-content"]')).toBeHidden()
    }
  })
}
