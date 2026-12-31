import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { dueOf, filterItems, groupOf, recordLink } from '../features/home/work/display'
import { parseMinutes } from '../features/home/work/schemas'
import type { WorkItem } from '../features/home/work/types'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const item = (over: Partial<WorkItem> = {}): WorkItem => ({
  id: 't1',
  source: 'task',
  work_type: 'general',
  title: 'Call the owner',
  status: 'open',
  priority: 'medium',
  editable: true,
  ...over,
})

const queue = (items: WorkItem[], total = items.length) =>
  ok({ items, total, counts: { mine: items.length, agency: 7, unassigned: 0 }, scope: 'mine' })

function signedIn(permissions: string[], handlers: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  const role = {
    name: 'Role',
    slug: 'role',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /reporting/my-work': ok({
      my_agenda: [],
      kpi_counts: { overdue: 2, to_do_today: 1 },
      last_updated: '2026-12-30T12:00:00Z',
    }),
    'GET /reporting/my-work/items': queue([item()]),
    'GET /users': fail(500, 'internal'),
    ...handlers,
  })
}

const body = () => new DOMWrapper(document.body)
const find = (id: string) => body().find(`[data-testid="${id}"]`)

async function open(path = '/en/agency/my-work') {
  const mounted = await mountAt(path)
  await vi.waitFor(
    () => expect(mounted.wrapper.find('[data-testid="work-queue"]').exists()).toBe(true),
    { timeout: 5000 },
  )
  await flushPromises()
  return mounted
}

/** Leave the requests whose address holds `part` unanswered: a slow network. */
function hang(part: string) {
  const real = globalThis.fetch
  vi.stubGlobal('fetch', (input: RequestInfo | URL, init?: RequestInit) =>
    String(input).includes(part) ? new Promise<Response>(() => {}) : real(input, init),
  )
}

async function choose(entry: string) {
  await find('work-menu').trigger('click')
  await flushPromises()
  await find(entry).trigger('click')
  await flushPromises()
}

describe('my work rules', () => {
  it('does not call something due today overdue', () => {
    const now = new Date('2026-12-31T15:00:00Z')
    expect(dueOf('2026-12-31T00:00:00Z', now)).toMatchObject({ today: true, overdue: false })
    expect(dueOf('2026-12-30T00:00:00Z', now)).toMatchObject({ overdue: true })
    expect(dueOf(null, now)).toBeUndefined()
  })

  it('reads time spent as minutes or hours', () => {
    expect(['45', '1h30', '1:30', '2h'].map(parseMinutes)).toEqual([45, 90, 90, 120])
    expect(['', 'abc', '1h90'].map(parseMinutes)).toEqual([null, null, null])
  })

  it('groups, filters and links items', () => {
    expect(groupOf('payment_payout_held')).toBe('finance')
    expect(groupOf('something_new')).toBe('general')
    const items = [item({ title: 'Réunion' }), item({ id: 't2', priority: 'high' })]
    const titleOf = (i: WorkItem) => i.title
    expect(filterItems(items, { type: '', priority: '', search: 'reunion' }, titleOf)).toHaveLength(
      1,
    )
    expect(filterItems(items, { type: '', priority: 'high', search: '' }, titleOf)).toHaveLength(1)
    expect(recordLink(item())).toBeUndefined()
    expect(
      recordLink(item({ source: 'approval', link_entity_type: 'prospect', link_entity_id: 'p1' })),
    ).toEqual({ name: 'agency.prospects.view', params: { id: 'p1' } })
  })
})

describe('my work page', () => {
  it('shows the figures and the queue', async () => {
    signedIn(['*:*'])
    const { wrapper } = await open()
    expect(wrapper.get('[data-testid="work-kpi-mine"]').text()).toBe('1')
    expect(wrapper.get('[data-testid="work-kpi-overdue"]').text()).toBe('2')
    expect(wrapper.get('[data-testid="work-kpi-agency"]').text()).toBe('7')
    expect(wrapper.get('[data-testid="work-row"]').text()).toContain('Call the owner')
  })

  it('offers no changes without tasks:write', async () => {
    signedIn(['tasks:read'])
    const { wrapper } = await open()
    expect(wrapper.find('[data-testid="new-task"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="work-menu"]').exists()).toBe(false)
  })

  it('keeps the filters in the address and pages eight at a time', async () => {
    const items = Array.from({ length: 10 }, (_, i) =>
      item({ id: `t${i}`, title: `Task ${i}`, priority: i ? 'low' : 'high' }),
    )
    signedIn(['*:*'], { 'GET /reporting/my-work/items': queue(items, 120) })
    const { wrapper } = await open('/en/agency/my-work?page=9')
    // Past the last page: the last page with rows.
    expect(wrapper.findAll('[data-testid="work-row"]')).toHaveLength(2)
    expect(wrapper.get('[data-testid="work-truncated"]').text()).toContain('120')
    const filtered = await open('/en/agency/my-work?priority=high')
    expect(filtered.wrapper.findAll('[data-testid="work-row"]')).toHaveLength(1)
  })

  it('shows an error with a retry, not an empty queue, when the queue fails', async () => {
    signedIn(['*:*'], { 'GET /reporting/my-work/items': fail(500, 'internal') })
    const { wrapper } = await open()
    await vi.waitFor(
      () => expect(wrapper.find('[data-testid="dashboard-retry"]').exists()).toBe(true),
      { timeout: 5000 },
    )
    expect(wrapper.find('[data-testid="work-empty"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('Your work could not be loaded.')
    expect(wrapper.get('[data-testid="work-kpi-mine"]').text()).toBe('—')
  })

  it('asks before cancelling a task', async () => {
    const calls = signedIn(['*:*'], { 'PATCH /tasks/t1': ok({}) })
    await open()
    await choose('work-cancel')
    expect(calls.some((c) => c.route === 'PATCH /tasks/t1')).toBe(false)
    await find('confirm-action-confirm').trigger('click')
    await flushPromises()
    expect(calls.find((c) => c.route === 'PATCH /tasks/t1')?.body).toEqual({ action: 'cancel' })
  })

  it('says why a task that closes by itself cannot be completed', async () => {
    signedIn(['*:*'], { 'PATCH /tasks/t1': fail(409, 'TASK_MANAGED_BY_SOURCE') })
    await open()
    await choose('work-complete')
    await vi.waitFor(() => expect(document.body.textContent).toContain('closes by itself'))
  })

  it('creates a task for me when the team cannot be loaded', async () => {
    const calls = signedIn(['*:*'], { 'POST /tasks': ok({}) })
    await open()
    await find('new-task').trigger('click')
    await vi.waitFor(() => expect(document.body.textContent).toContain('only be assigned to you'))
    await find('task-save').trigger('click')
    await vi.waitFor(() => expect(document.body.textContent).toContain('Enter a title.'))
    expect(calls.some((c) => c.route === 'POST /tasks')).toBe(false)
    await find('field-title').setValue('  Visit the flat ')
    await find('task-save').trigger('click')
    await vi.waitFor(() => expect(find('task-dialog').exists()).toBe(false))
    expect(calls.find((c) => c.route === 'POST /tasks')?.body).toMatchObject({
      title: 'Visit the flat',
      category: 'general',
      priority: 'medium',
    })
  })

  it('keeps what was typed when saving fails', async () => {
    signedIn(['*:*'], { 'POST /tasks': fail(500, 'internal') })
    await open()
    await find('new-task').trigger('click')
    await flushPromises()
    await find('field-title').setValue('Visit')
    await find('task-save').trigger('click')
    await vi.waitFor(() => expect(find('task-error').exists()).toBe(true))
    expect((find('field-title').element as HTMLInputElement).value).toBe('Visit')
  })

  it('records time spent in minutes', async () => {
    const calls = signedIn(['*:*'], { 'PATCH /tasks/t1': ok({}) })
    await open()
    await choose('work-time')
    await find('field-time').setValue('1h30')
    await find('time-save').trigger('click')
    await vi.waitFor(() =>
      expect(calls.find((c) => c.route === 'PATCH /tasks/t1')?.body).toEqual({
        action: 'set_time_spent',
        time_spent_minutes: 90,
      }),
    )
  })

  it('does not call a tab empty before it has answered', async () => {
    signedIn(['*:*'], { 'GET /reporting/my-work/items': queue([]) })
    const { wrapper } = await open()
    expect(wrapper.find('[data-testid="work-empty"]').exists()).toBe(true)
    hang('scope=all')
    await router.replace({ query: { scope: 'all' } })
    await flushPromises()
    expect(wrapper.find('[data-testid="work-empty"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="work-loading"]').exists()).toBe(true)
  })

  it('keeps the focus on the menu button while a task is being changed', async () => {
    signedIn(['*:*'])
    await open()
    hang('/tasks/t1')
    const button = find('work-menu').element as HTMLButtonElement
    button.focus()
    await choose('work-start')
    await vi.waitFor(() => expect(button.getAttribute('aria-disabled')).toBe('true'))
    expect(button.disabled).toBe(false)
    await vi.waitFor(() => expect(document.activeElement).toBe(button))
    // And it cannot be opened again meanwhile.
    await find('work-menu').trigger('click')
    await flushPromises()
    expect(find('work-start').exists()).toBe(false)
  })

  it('lets the optional due date be cleared', async () => {
    const calls = signedIn(['*:*'], { 'POST /tasks': ok({}) })
    await open()
    await find('new-task').trigger('click')
    await flushPromises()
    expect(find('task-due-clear').exists()).toBe(false)
    await find('field-title').setValue('Visit')
    await find('field-due').trigger('click')
    await flushPromises()
    const day = body()
      .findAll('[data-testid="date-picker"] [data-reka-calendar-cell-trigger]')
      .find((cell) => !cell.attributes('data-outside-view'))
    await day!.trigger('click')
    await flushPromises()
    await find('task-due-clear').trigger('click')
    await flushPromises()
    await find('task-save').trigger('click')
    await vi.waitFor(() => expect(find('task-dialog').exists()).toBe(false))
    expect(calls.find((c) => c.route === 'POST /tasks')?.body).not.toHaveProperty('due_at')
  })

  it('keeps the task actions on a task about an owner', async () => {
    signedIn(['*:*'], {
      'GET /reporting/my-work/items': queue([
        item({ link_entity_type: 'owner', link_entity_id: 'o1' }),
      ]),
    })
    const { wrapper } = await open()
    const row = wrapper.get('[data-testid="work-row"]')
    expect(row.find('[data-testid="work-open"]').exists()).toBe(true)
    expect(row.find('[data-testid="work-menu"]').exists()).toBe(true)
  })

  it('offers every user as assignee, from every page', async () => {
    const calls = signedIn(['*:*'], {
      'GET /users': (_body, _init, query) =>
        ok({
          items: [{ id: `u${query.page}`, first_name: `User ${query.page}`, ui_profile: 'owner' }],
          total: 2,
        }),
    })
    await open()
    await find('new-task').trigger('click')
    await vi.waitFor(() => expect(calls.filter((c) => c.route === 'GET /users')).toHaveLength(2))
  })

  it('warns before losing typed time', async () => {
    signedIn(['*:*'])
    await open()
    await choose('work-time')
    await find('field-time').setValue('45')
    await body().get('[data-testid="time-dialog"] button[type="button"]').trigger('click')
    await flushPromises()
    expect(find('time-dialog').exists()).toBe(true)
    expect(document.body.textContent).toContain('Leave without saving?')
  })
})
