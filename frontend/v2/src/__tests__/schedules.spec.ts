import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { canCreate, configError, configInputs, toConfig } from '../features/schedules/config'
import { isValidCron } from '../features/schedules/cron'
import { joinMoment, localDay, splitMoment } from '../features/schedules/dates'
import { filtersFromQuery } from '../features/schedules/composables/useScheduleList'
import {
  emptyScheduleForm,
  scheduleSchema,
  scheduleToForm,
  toCreatePayload,
  toUpdatePayload,
} from '../features/schedules/schemas'
import type { ApiSchedule, ApiScheduleDefinition } from '../features/schedules/types'
import {
  authResponse,
  fail,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
  type ApiCall,
} from './helpers'
import { successRate } from '@/features/schedules/display'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
  // jsdom does not scroll; the type list does when it opens.
  Element.prototype.scrollIntoView = () => {}
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const REMINDER: ApiScheduleDefinition = {
  id: 'def-rent',
  schedule_type: 'rent_reminder',
  name: 'Rent Payment Reminders',
  category: 'notification',
  is_active: true,
  default_schedule: '0 9 * * *',
  config_schema: {
    channels: { type: 'array', default: ['email'], validation: { enum: ['email', 'sms'] } },
    days_before: { type: 'array', default: [7, 3], validation: { min: 1, max: 30 } },
  },
}
const INVOICES: ApiScheduleDefinition = {
  id: 'def-invoice',
  schedule_type: 'invoice_generation',
  name: 'Recurring Invoice Generation',
  category: 'financial',
  is_active: true,
  config_schema: { invoice_config: { type: 'object', required: true } },
}

function schedule(n: number, extra: Partial<ApiSchedule> = {}): ApiSchedule {
  return {
    id: `sch-${n}`,
    schedule_definition_id: 'def-rent',
    name: `Reminder ${n}`,
    cron_expression: '0 9 * * *',
    timezone: 'Africa/Abidjan',
    status: 'active',
    config: { channels: ['email'], days_before: [7, 3], custom_key: 1 },
    total_executions: 4,
    successful_executions: 3,
    failed_executions: 1,
    consecutive_failures: 0,
    success_rate: 75,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...extra,
  }
}

describe('schedule rules', () => {
  it('accepts five valid cron fields and nothing else', () => {
    for (const good of ['0 9 * * *', '*/15 * * * *', '0 9 1,15 * 1-5']) {
      expect([good, isValidCron(good)]).toEqual([good, true])
    }
    for (const bad of ['', '0 9 * *', '60 * * * *', '0 24 * * *', '* * * * 7', '*/0 * * * *']) {
      expect([bad, isValidCron(bad)]).toEqual([bad, false])
    }
  })

  it('builds settings from the definition and keeps unknown keys', () => {
    const inputs = configInputs(REMINDER)
    expect(inputs.map((i) => [i.name, i.kind, i.numeric])).toEqual([
      ['channels', 'multi', false],
      ['days_before', 'list', true],
    ])
    expect(configError(inputs[1]!, ['0'])).toBe('range')
    expect(configError(inputs[1]!, ['x'])).toBe('integer')
    expect(toConfig(inputs, { channels: [], days_before: ['5'] }, { keep: 1 })).toEqual({
      keep: 1,
      days_before: [5],
    })
  })

  it('does not offer a type that needs structured data', () => {
    expect(canCreate(REMINDER)).toBe(true)
    expect(canCreate(INVOICES)).toBe(false)
  })

  it('requires a name, a type and a date for a one-time schedule', () => {
    const result = scheduleSchema([]).safeParse({ ...emptyScheduleForm(), occurrence: 'one_time' })
    expect(result.error?.issues.map((i) => i.path.join('.'))).toEqual([
      'definition_id',
      'name',
      'start_day',
    ])
  })

  it('sends a one-time schedule without a cron expression', () => {
    const payload = toCreatePayload(
      {
        ...emptyScheduleForm(),
        definition_id: 'def-rent',
        name: ' Once ',
        occurrence: 'one_time',
        start_day: '2027-01-05',
        start_time: '10:00',
      },
      [],
    )
    expect(payload.name).toBe('Once')
    expect(payload.cron_expression).toBeUndefined()
    expect(payload.event_start_time).toBe(new Date('2027-01-05T10:00:00').toISOString())
  })

  it('sends only what changed, and never the timing of a one-time schedule', () => {
    const inputs = configInputs(REMINDER)
    const saved = scheduleToForm(schedule(1), inputs)
    expect(toUpdatePayload({ ...saved }, saved, inputs)).toEqual({})
    expect(toUpdatePayload({ ...saved, description: 'New' }, saved, inputs)).toEqual({
      description: 'New',
    })

    const once = scheduleToForm(schedule(2, { cron_expression: '' }), inputs)
    expect(toUpdatePayload({ ...once, cron: '0 1 * * *', timezone: 'UTC' }, once, inputs)).toEqual(
      {},
    )
  })

  it('keeps the typed day and time across daylight saving changes', () => {
    vi.stubEnv('TZ', 'Europe/Paris')
    for (const [day, utc] of [
      ['2027-01-15', '09:00'],
      ['2027-07-15', '08:00'],
    ] as const) {
      const iso = joinMoment(day, '10:00')
      expect(iso).toBe(`${day}T${utc}:00.000Z`)
      expect(splitMoment(iso)).toEqual({ day, time: '10:00' })
    }
    vi.unstubAllEnvs()
  })

  it('checks a cron expression only when the user changes it', () => {
    const saved = scheduleToForm(schedule(1, { cron_expression: '0 9 * * MON-FRI' }), [])
    const cronErrors = (cron: string) =>
      scheduleSchema([], saved)
        .safeParse({ ...saved, name: 'Renamed', cron })
        .error?.issues.map((i) => i.path.join('.')) ?? []
    expect(cronErrors(saved.cron)).toEqual([])
    expect(cronErrors('99 * * * *')).toEqual(['cron'])
    expect(toUpdatePayload({ ...saved, name: 'Renamed' }, saved, [])).toEqual({ name: 'Renamed' })
  })

  it('reads the page and status from the URL', () => {
    expect(filtersFromQuery({ page: '3', status: 'paused' })).toEqual({
      page: 3,
      status: 'paused',
    })
    expect(filtersFromQuery({ page: '-1', status: 'failed' })).toEqual({ page: 1 })
  })
})

const handlers = (profile = 'agency_dashboard', items = [schedule(1)]) => ({
  'POST /auth/refresh': ok(authResponse(profile)),
  'GET /schedules/definitions': ok({ definitions: [REMINDER, INVOICES] }),
  'GET /schedules': ok({ schedules: items, total: items.length }),
})

async function open(path: string) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'refresh-0')
  const app = await mountAt(path)
  await flushPromises()
  await vi.dynamicImportSettled()
  await flushPromises()
  return app
}

const sent = (calls: ApiCall[], route: string) => calls.filter((c) => c.route === route)

async function next() {
  document.querySelector<HTMLElement>('[data-testid="schedule-next"]')!.click()
  await flushPromises()
}

describe('schedules pages', () => {
  it('lists schedules with the server status filter', async () => {
    const calls = mockApi(handlers())
    const { wrapper } = await open('/en/agency/operations/schedules')

    await vi.waitFor(() => expect(wrapper.text()).toContain('Reminder 1'))
    expect(wrapper.text()).toContain('Rent reminders')
    expect(wrapper.text()).toContain('75%')

    await wrapper.get('[data-testid="schedules-filter-paused"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.status).toBe('paused')
    expect(sent(calls, 'GET /schedules').some((c) => c.query.status === 'paused')).toBe(true)
  })

  it('asks for no count the list already has, and keeps the types after an action', async () => {
    const calls = mockApi({ ...handlers(), 'POST /schedules/sch-1/pause': ok(null) })
    const { wrapper } = await open('/en/agency/operations/schedules')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Reminder 1'))

    const lists = () => sent(calls, 'GET /schedules')
    const counts = () => lists().filter((c) => String(c.query.limit) === '1')
    // The list, then active and paused; the total comes with the list.
    expect(lists()).toHaveLength(3)
    expect(
      counts()
        .map((c) => c.query.status)
        .sort(),
    ).toEqual(['active', 'paused'])

    await wrapper.get('[data-testid="schedules-filter-paused"]').trigger('click')
    await flushPromises()
    // The other counts are still fresh: only the paused list is asked for.
    expect(lists()).toHaveLength(4)
    expect(sent(calls, 'GET /schedules/definitions')).toHaveLength(1)
  })

  it('searches on the server after a pause, keeping the counts overall', async () => {
    const calls = mockApi(handlers())
    const { wrapper } = await open('/en/agency/operations/schedules?page=2')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Reminder 1'))
    const searches = () => sent(calls, 'GET /schedules').filter((c) => c.query.q)

    const input = wrapper.get('[data-testid="list-search-input"]')
    await input.setValue('  re')
    await input.setValue('  rent  ')
    expect(searches()).toHaveLength(0)
    await vi.waitFor(() => expect(router.currentRoute.value.query.q).toBe('rent'))
    await flushPromises()
    // One request for the finished word, from the first page.
    expect(searches().map((c) => [c.query.q, String(c.query.offset)])).toEqual([['rent', '0']])
    expect(router.currentRoute.value.query.page).toBeUndefined()
    expect(
      sent(calls, 'GET /schedules').some((c) => c.query.q && String(c.query.limit) === '1'),
    ).toBe(false)

    await input.trigger('keydown', { key: 'Escape' })
    await vi.waitFor(() => expect(router.currentRoute.value.query.q).toBeUndefined())
  })

  it('offers to clear a search that finds nothing', async () => {
    mockApi(handlers('agency_dashboard', []))
    const { wrapper } = await open('/en/agency/operations/schedules?q=zzz')
    await vi.waitFor(() => expect(wrapper.text()).toContain('No schedules match your search'))
    await wrapper.get('[data-testid="schedules-clear-search"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.text()).toContain('No schedules yet'))
    expect(router.currentRoute.value.query.q).toBeUndefined()
  })

  it('resumes a paused schedule, without offering run or pause', async () => {
    const paused = { ...schedule(1), status: 'paused' as const }
    const calls = mockApi({
      ...handlers(),
      'GET /schedules/sch-1': ok(paused),
      'GET /schedules/sch-1/history': ok({ executions: [], total: 0 }),
      'POST /schedules/sch-1/resume': ok(null),
    })
    const { wrapper } = await open('/en/agency/operations/schedules/sch-1')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="schedule-action-resume"]').exists()).toBe(true),
    )
    expect(wrapper.find('[data-testid="schedule-action-run"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="schedule-action-pause"]').exists()).toBe(false)

    await wrapper.get('[data-testid="schedule-action-resume"]').trigger('click')
    await vi.waitFor(() => expect(sent(calls, 'POST /schedules/sch-1/resume')).toHaveLength(1))
    await vi.waitFor(() => expect(document.body.textContent).toContain('1 schedule resumed.'))
  })

  it('asks for the next runs only once the card is opened', async () => {
    const calls = mockApi({
      ...handlers(),
      'GET /schedules/upcoming': ok({
        schedules: [
          { schedule_id: 'sch-9', schedule_name: 'Later run', next_run_at: '2099-01-01T00:00:00Z' },
        ],
      }),
    })
    const { wrapper } = await open('/en/agency/operations/schedules')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Reminder 1'))
    expect(sent(calls, 'GET /schedules/upcoming')).toHaveLength(0)
    expect(wrapper.find('[data-testid="run-due"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="cron-status-toggle"]').exists()).toBe(false)

    await wrapper.get('[data-testid="upcoming-toggle"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Later run'))
    expect(String(sent(calls, 'GET /schedules/upcoming')[0]!.query.hours)).toBe('24')
  })

  it('gives platform admins the scheduler status and run-due, after a yes, without force', async () => {
    const calls = mockApi({
      ...handlers('admin_dashboard'),
      'GET /admin/scheduling/cron-status': ok({ is_running: true, job_count: 3 }),
      'POST /schedules/run-due': ok(null),
    })
    const { wrapper } = await open('/en/admin/schedules')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Reminder 1'))

    await wrapper.get('[data-testid="cron-status-toggle"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.text()).toContain('job count'))

    await wrapper.get('[data-testid="run-due"]').trigger('click')
    await flushPromises()
    expect(sent(calls, 'POST /schedules/run-due')).toHaveLength(0)
    document.querySelector<HTMLElement>('[data-testid="confirm-action-confirm"]')!.click()
    await vi.waitFor(() =>
      expect(document.body.textContent).toContain('Due schedules were started.'),
    )
    expect(sent(calls, 'POST /schedules/run-due')).toHaveLength(1)
    expect(sent(calls, 'POST /schedules/run-due')[0]!.query.force).toBeUndefined()
  })

  it('shows the empty state', async () => {
    mockApi(handlers('agency_dashboard', []))
    const { wrapper } = await open('/en/agency/operations/schedules')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="schedules-empty"]').exists()).toBe(true),
    )
  })

  it('shows a load failure without the server message, with retry', async () => {
    mockApi({ ...handlers(), 'GET /schedules': fail(500, 'SECRET_DETAIL') })
    const { wrapper } = await open('/en/agency/operations/schedules')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="schedules-retry"]').exists()).toBe(true),
    )
    expect(wrapper.text()).not.toContain('SECRET_DETAIL')
  })

  it('confirms before deleting', async () => {
    const calls = mockApi({
      ...handlers(),
      'GET /schedules/sch-1': ok(schedule(1)),
      'GET /schedules/sch-1/history': ok({ executions: [], total: 0 }),
      'DELETE /schedules/sch-1': ok(null),
    })
    const { wrapper } = await open('/en/agency/operations/schedules/sch-1')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="schedule-action-delete"]').exists()).toBe(true),
    )
    await wrapper.get('[data-testid="schedule-action-delete"]').trigger('click')
    await flushPromises()
    expect(sent(calls, 'DELETE /schedules/sch-1')).toHaveLength(0)

    document.querySelector<HTMLElement>('[data-testid="confirm-action-confirm"]')!.click()
    await vi.waitFor(() => expect(sent(calls, 'DELETE /schedules/sch-1')).toHaveLength(1))
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.schedules'))
  })

  it('says so when a schedule does not exist', async () => {
    mockApi({ ...handlers(), 'GET /schedules/nope': fail(404, 'not_found') })
    const { wrapper } = await open('/en/agency/operations/schedules/nope')
    await vi.waitFor(() => expect(wrapper.text()).toContain('This schedule was not found.'))
  })

  it('is open to platform admins under /admin, in French too', async () => {
    mockApi(handlers('admin_dashboard'))
    const { wrapper } = await open('/fr/admin/schedules')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Rappels de loyer'))
    expect(router.currentRoute.value.name).toBe('admin.schedules')
    expect(wrapper.text()).toContain('Nouvelle planification')
  })

  it('runs now with force, only after a yes', async () => {
    const calls = mockApi({
      ...handlers(),
      'GET /schedules/sch-1': ok(schedule(1)),
      'GET /schedules/sch-1/history': ok({ executions: [], total: 0 }),
      'POST /schedules/sch-1/run-now': ok(null),
    })
    const { wrapper } = await open('/en/agency/operations/schedules/sch-1')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="schedule-action-run"]').exists()).toBe(true),
    )
    await wrapper.get('[data-testid="schedule-action-run"]').trigger('click')
    await flushPromises()
    expect(sent(calls, 'POST /schedules/sch-1/run-now')).toHaveLength(0)

    document.querySelector<HTMLElement>('[data-testid="confirm-action-confirm"]')!.click()
    await vi.waitFor(() =>
      expect(sent(calls, 'POST /schedules/sch-1/run-now')[0]?.query).toEqual({ force: 'true' }),
    )
  })

  it('keeps what failed ticked after a bulk pause', async () => {
    const calls = mockApi({
      ...handlers('agency_dashboard', [schedule(1), schedule(2)]),
      'POST /schedules/sch-1/pause': ok(null),
      'POST /schedules/sch-2/pause': fail(500, 'SECRET_DETAIL'),
    })
    const { wrapper } = await open('/en/agency/operations/schedules')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Reminder 2'))
    await wrapper.get('[aria-label="Select all schedules on this page"]').trigger('click')
    await wrapper.get('[data-testid="bulk-pause"]').trigger('click')

    await vi.waitFor(() => expect(wrapper.text()).toContain('1 schedule selected'))
    expect(sent(calls, 'POST /schedules/sch-1/pause')).toHaveLength(1)
    await vi.waitFor(() => expect(document.body.textContent).toContain('1 failed: Reminder 2.'))
    expect(document.body.textContent).not.toContain('SECRET_DETAIL')
  })

  it('saves only the changed field of a schedule', async () => {
    const calls = mockApi({
      ...handlers(),
      'GET /schedules/sch-1': ok(schedule(1)),
      'GET /schedules/sch-1/history': ok({ executions: [], total: 0 }),
      'PUT /schedules/sch-1': ok(schedule(1)),
    })
    const { wrapper } = await open('/en/agency/operations/schedules/sch-1')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="schedule-edit"]').exists()).toBe(true),
    )
    await wrapper.get('[data-testid="schedule-edit"]').trigger('click')
    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="schedule-name"]')).not.toBeNull(),
    )
    const name = document.querySelector<HTMLInputElement>('[data-testid="schedule-name"]')!
    name.value = 'Renamed'
    name.dispatchEvent(new Event('input'))
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="schedule-save"]')!.click()
    await vi.waitFor(() =>
      expect(sent(calls, 'PUT /schedules/sch-1')[0]?.body).toEqual({ name: 'Renamed' }),
    )
  })

  it('creates a schedule from the chosen type’s defaults', async () => {
    const calls = mockApi({ ...handlers(), 'POST /schedules': ok(schedule(2)) })
    const { wrapper } = await open('/en/agency/operations/schedules')
    await wrapper.get('[data-testid="new-schedule"]').trigger('click')
    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="schedule-type"]')).not.toBeNull(),
    )

    document
      .querySelector('[data-testid="schedule-type"]')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    const options = [...document.querySelectorAll<HTMLElement>('[role="option"]')]
    // Invoice generation needs data this form cannot collect.
    expect(options.map((o) => o.textContent?.trim())).toEqual(['Rent reminders'])
    options[0]!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()

    const name = document.querySelector<HTMLInputElement>('[data-testid="schedule-name"]')!
    name.value = 'Monthly reminders'
    name.dispatchEvent(new Event('input'))
    await flushPromises()
    await next()
    await next()
    document.querySelector<HTMLElement>('[data-testid="schedule-save"]')!.click()

    await vi.waitFor(() =>
      expect(sent(calls, 'POST /schedules')[0]?.body).toMatchObject({
        definition_id: 'def-rent',
        name: 'Monthly reminders',
        occurrence_type: 'recurring',
        cron_expression: '0 9 * * *',
        config: { channels: ['email'], days_before: [7, 3] },
      }),
    )
  })

  it('keeps each step until its own fields are filled in', async () => {
    const calls = mockApi(handlers())
    const { wrapper } = await open('/en/agency/operations/schedules')
    await wrapper.get('[data-testid="new-schedule"]').trigger('click')
    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="schedule-next"]')).not.toBeNull(),
    )

    await next()
    const dialog = () => document.querySelector('[data-testid="schedule-dialog"]')!.textContent
    await vi.waitFor(() => expect(dialog()).toContain('This field is required.'))
    expect(document.querySelector('[data-testid="schedule-back"]')).toBeNull()
    expect(document.querySelector('[data-testid="schedule-save"]')).toBeNull()
    expect(sent(calls, 'POST /schedules')).toHaveLength(0)
  })

  it('saves a one-time schedule although its frequency fields are hidden', async () => {
    const calls = mockApi({ ...handlers(), 'POST /schedules': ok(schedule(2)) })
    const { wrapper } = await open('/en/agency/operations/schedules')
    await wrapper.get('[data-testid="new-schedule"]').trigger('click')
    const el = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)!
    await vi.waitFor(() => expect(el('schedule-type')).not.toBeNull())
    el('schedule-type').dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    document
      .querySelector('[role="option"]')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()

    el('schedule-one-time').click()
    await flushPromises()
    const name = el('schedule-name') as HTMLInputElement
    name.value = 'Once'
    name.dispatchEvent(new Event('input'))
    await next()
    el('schedule-start-day').click()
    await flushPromises()
    document
      .querySelector<HTMLElement>(
        `[data-testid="date-picker"] [data-value="${localDay(new Date())}"]:not([data-outside-view])`,
      )!
      .click()
    await flushPromises()
    await next()
    el('schedule-save').click()

    await vi.waitFor(() =>
      expect(sent(calls, 'POST /schedules')[0]?.body).toMatchObject({
        occurrence_type: 'one_time',
        name: 'Once',
      }),
    )
  })

  it('shows the server’s 0% for runs that never reported a result', async () => {
    mockApi(
      handlers('agency_dashboard', [
        schedule(1, {
          total_executions: 250,
          successful_executions: 0,
          failed_executions: 0,
          success_rate: 0,
        }),
      ]),
    )
    const { wrapper } = await open('/en/agency/operations/schedules')
    await vi.waitFor(() => expect(wrapper.text()).toContain('0%'))
    expect(wrapper.find('[data-testid="schedule-no-rate-sch-1"]').exists()).toBe(false)
  })

  it.each([
    ['no run at all', { total_executions: 0, success_rate: 0 }, null],
    ['runs with no result', { total_executions: 250, success_rate: 0 }, 0],
    ['runs with no result and no rate', { total_executions: 250, success_rate: null }, null],
    ['only failures', { total_executions: 5, failed_executions: 5, success_rate: 0 }, 0],
    ['the server rate', { total_executions: 4, success_rate: 75 }, 75],
    [
      'no rate sent',
      { total_executions: 4, successful_executions: 3, failed_executions: 1, success_rate: null },
      75,
    ],
    [
      'an impossible rate',
      { total_executions: 2, successful_executions: 1, failed_executions: 1, success_rate: 400 },
      50,
    ],
    ['negative counts', { total_executions: -1, successful_executions: -1, success_rate: 0 }, null],
  ])('works out the success rate with %s', (_, fields, expected) => {
    expect(successRate(fields as unknown as ApiSchedule)).toBe(expected)
  })
})
