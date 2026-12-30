import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { durationLabel, fromActivity, fromEvent, inRange } from '../features/calendar/events'
import { emptyEventForm, eventSchema, toEventPayload } from '../features/calendar/schemas'
import { shiftDate } from '../features/calendar/views'
import { localDay } from '../features/schedules/dates'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const today = localDay(new Date())

describe('calendar rules', () => {
  it('places an event at its start, else its next run, else nowhere', () => {
    const base = { id: 'e1', name: 'Visit', status: 'active' }
    expect(fromEvent(base)).toBeNull()
    expect(fromEvent({ ...base, next_run_at: '2027-01-05T10:00:00Z' })?.start).toBe(
      '2027-01-05T10:00:00Z',
    )
    expect(
      fromEvent({ ...base, is_all_day: true, event_start_time: '2027-01-05T00:00:00Z' })?.start,
    ).toBe('2027-01-05')
  })

  it('keeps only preventive maintenance', () => {
    const activity = { id: 'm1', title: 'Pump', start_date: '2027-01-05T00:00:00Z' }
    expect(fromActivity({ ...activity, type: 'corrective' })).toBeNull()
    expect(fromActivity({ ...activity, type: 'preventive' })?.allDay).toBe(true)
  })

  it('leaves out items outside the range', () => {
    const item = fromActivity({
      id: 'm1',
      type: 'preventive',
      title: 'Pump',
      start_date: '2027-03-01',
    })!
    expect(inRange(item, { from: '2027-01-01', to: '2027-02-01' })).toBe(false)
    expect(inRange(item, { from: '2027-03-01', to: '2027-04-01' })).toBe(true)
  })

  it('refuses an end before the start and sends all-day as UTC midnight', () => {
    const form = { ...emptyEventForm('2027-01-05'), title: 'Visit', end_time: '08:00' }
    expect(eventSchema.safeParse(form).error?.issues[0]?.path).toEqual(['end_time'])
    const payload = toEventPayload({ ...form, all_day: true }, 'def-viewing')
    expect(payload.event_start_time).toBe('2027-01-05T00:00:00Z')
    expect(payload.event_end_time).toBe('2027-01-05T00:00:00Z')
  })

  it('words a length only when there is a sensible one', () => {
    const item = (end?: string, allDay = false) => ({
      key: 'k',
      source: 'event' as const,
      id: 'e1',
      title: 'Visit',
      start: '2027-01-05T10:00:00Z',
      end,
      allDay,
    })
    expect(durationLabel(item('2027-01-05T11:00:00Z'), 'en')).toBe('60 min')
    expect(durationLabel(item('2027-01-05T12:00:00Z'), 'en')).toBe('2 hours')
    expect(durationLabel(item('2027-01-05T12:30:00Z'), 'en')).toBe('2 hours 30 min')
    expect(durationLabel(item(), 'en')).toBe('')
    expect(durationLabel(item('2027-01-05T09:00:00Z'), 'en')).toBe('')
    expect(durationLabel(item('2027-01-07T10:00:00Z'), 'en')).toBe('')
    expect(durationLabel(item('2027-01-05T11:00:00Z', true), 'en')).toBe('')
  })

  it('never skips a month', () => {
    expect(shiftDate('2027-01-31', 'dayGridMonth', 1)).toBe('2027-02-01')
  })
})

const handlers = () => ({
  'POST /auth/refresh': ok(
    authResponse('agency_dashboard', {
      primary_role: {
        name: 'Agency Administrator',
        slug: 'agency_admin',
        ui_profile: 'agency_dashboard',
        permissions: [{ slug: 'leases:read' }],
      },
    }),
  ),
  'GET /schedules/definitions': ok({ definitions: [] }),
  'GET /schedules/calendar': ok([
    {
      id: 'sch-9',
      name: 'Visit',
      event_title: '<b>Visit of the villa</b>',
      status: 'active',
      event_start_time: `${today}T12:00:00Z`,
    },
  ]),
  'GET /maintenance/preventive/calendar': fail(403, 'forbidden'),
  'GET /leases': ok({ items: [], total: 0 }),
})

describe('calendar page', () => {
  it('shows events as text and survives a maintenance refusal', async () => {
    const calls = mockApi(handlers())
    localStorage.setItem(REFRESH_TOKEN_KEY, 'refresh-0')
    const { wrapper } = await mountAt('/en/agency/operations/calendar?view=listMonth')
    await flushPromises()
    await vi.dynamicImportSettled()

    await vi.waitFor(() => expect(wrapper.text()).toContain('<b>Visit of the villa</b>'))
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="calendar-error-maintenance"]').exists()).toBe(true),
    )
    expect(calls.some((c) => c.route === 'GET /schedules/calendar')).toBe(true)

    await wrapper.get('[data-testid="calendar-next"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.date).toBeDefined()
  })

  it('cannot create an event when no calendar type is set up', async () => {
    mockApi(handlers())
    localStorage.setItem(REFRESH_TOKEN_KEY, 'refresh-0')
    const { wrapper } = await mountAt('/en/agency/operations/calendar')
    await flushPromises()
    await vi.dynamicImportSettled()
    await vi.waitFor(() => expect(wrapper.find('[data-testid="new-event"]').exists()).toBe(true))
    await wrapper.get('[data-testid="new-event"]').trigger('click')
    await vi.waitFor(() =>
      expect(document.body.textContent).toContain('no calendar event type is set up'),
    )
    expect(document.querySelector<HTMLButtonElement>('[data-testid="event-save"]')?.disabled).toBe(
      true,
    )
  })

  it('creates an event with the type’s definition', async () => {
    const calls = mockApi({
      ...handlers(),
      'GET /schedules/definitions': ok({
        definitions: [{ id: 'def-meeting', schedule_type: 'calendar_meeting', name: 'Meeting' }],
      }),
      'POST /schedules/events': ok({ id: 'sch-10', name: 'Visit', status: 'active' }),
    })
    localStorage.setItem(REFRESH_TOKEN_KEY, 'refresh-0')
    const { wrapper } = await mountAt('/en/agency/operations/calendar')
    await flushPromises()
    await vi.dynamicImportSettled()
    await vi.waitFor(() => expect(wrapper.find('[data-testid="new-event"]').exists()).toBe(true))
    await wrapper.get('[data-testid="new-event"]').trigger('click')
    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="event-title"]')).not.toBeNull(),
    )

    const title = document.querySelector<HTMLInputElement>('[data-testid="event-title"]')!
    title.value = 'Site visit'
    title.dispatchEvent(new Event('input'))
    // The date field opens a calendar: pick today.
    const form = document.querySelector('[data-testid="event-form"]')!
    ;[...form.querySelectorAll('button')]
      .find((b) => b.textContent?.includes('Pick a date'))!
      .click()
    await flushPromises()
    document
      .querySelector<HTMLElement>(
        `[data-testid="date-picker"] [data-value="${today}"]:not([data-outside-view])`,
      )!
      .click()
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="event-save"]')!.click()

    await vi.waitFor(() =>
      expect(calls.find((c) => c.route === 'POST /schedules/events')?.body).toMatchObject({
        definition_id: 'def-meeting',
        calendar_event_type: 'viewing',
        event_title: 'Site visit',
        is_all_day: false,
      }),
    )
  })

  it('creates an all-day event although the time fields are hidden', async () => {
    const calls = mockApi({
      ...handlers(),
      'GET /schedules/definitions': ok({
        definitions: [{ id: 'def-meeting', schedule_type: 'calendar_meeting', name: 'Meeting' }],
      }),
      'POST /schedules/events': ok({ id: 'sch-10', name: 'Visit', status: 'active' }),
    })
    localStorage.setItem(REFRESH_TOKEN_KEY, 'refresh-0')
    const { wrapper } = await mountAt('/en/agency/operations/calendar')
    await flushPromises()
    await vi.dynamicImportSettled()
    await vi.waitFor(() => expect(wrapper.find('[data-testid="new-event"]').exists()).toBe(true))
    await wrapper.get('[data-testid="new-event"]').trigger('click')
    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="event-title"]')).not.toBeNull(),
    )

    const title = document.querySelector<HTMLInputElement>('[data-testid="event-title"]')!
    title.value = 'Site visit'
    title.dispatchEvent(new Event('input'))
    // The date field opens a calendar: pick today.
    const form = document.querySelector('[data-testid="event-form"]')!
    ;[...form.querySelectorAll('button')]
      .find((b) => b.textContent?.includes('Pick a date'))!
      .click()
    await flushPromises()
    document
      .querySelector<HTMLElement>(
        `[data-testid="date-picker"] [data-value="${today}"]:not([data-outside-view])`,
      )!
      .click()
    await flushPromises()
    form.querySelector<HTMLElement>('[role="switch"]')!.click()
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="event-save"]')!.click()

    await vi.waitFor(() =>
      expect(calls.find((c) => c.route === 'POST /schedules/events')?.body).toMatchObject({
        event_start_time: `${today}T00:00:00Z`,
        is_all_day: true,
      }),
    )
  })
})

describe('leasing calendar tab', () => {
  async function openAt(path: string) {
    localStorage.setItem(REFRESH_TOKEN_KEY, 'refresh-0')
    const app = await mountAt(path)
    await flushPromises()
    await vi.dynamicImportSettled()
    await flushPromises()
    return app
  }

  it('shows the Leasing tabs and asks for no maintenance', async () => {
    const calls = mockApi(handlers())
    const { wrapper } = await openAt('/en/agency/leasing/calendar?view=listMonth')

    await vi.waitFor(() => expect(wrapper.text()).toContain('<b>Visit of the villa</b>'))
    expect(wrapper.get('[data-testid="leasing-tab-calendar"]').attributes('aria-current')).toBe(
      'page',
    )
    expect(wrapper.find('[data-testid="leasing-tab-renters"]').exists()).toBe(true)
    expect(calls.some((c) => c.route === 'GET /maintenance/preventive/calendar')).toBe(false)
  })

  it('sends the type in the URL to the server and ignores an unknown one', async () => {
    const calls = mockApi(handlers())
    await openAt('/en/agency/leasing/calendar?view=listMonth&type=meeting')
    await vi.waitFor(() => expect(calls.some((c) => c.query.event_type === 'meeting')).toBe(true))

    await router.replace({ query: { view: 'listMonth', type: 'nonsense' } })
    await flushPromises()
    expect(calls.some((c) => c.query.event_type === 'nonsense')).toBe(false)
  })

  it('does not say all caught up when lease expiries fail to load', async () => {
    mockApi({
      ...handlers(),
      'GET /schedules/calendar': ok([]),
      'GET /leases': fail(500, 'boom'),
    })
    const { wrapper } = await openAt('/en/agency/leasing/calendar')
    const panel = () => wrapper.get('[data-testid="upcoming-panel"]').text()
    await vi.waitFor(() => expect(panel()).toContain('may be incomplete'), { timeout: 4000 })
    expect(panel()).not.toContain('All caught up')
  })
})
