import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { parseReading } from '../features/moves/records'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const PATH = '/en/agency/operations/moves'

const move = (over: Record<string, unknown> = {}) => ({
  id: 'm-1',
  direction: 'move_out',
  status: 'scheduled',
  scheduled_at: '2026-12-15T00:00:00Z',
  renter_name: '<b>Maya Patel</b>',
  renter_salutation: 'mrs',
  property_title: 'Cedar Court',
  ...over,
})
const page = (items: unknown[] | null, total = items?.length ?? 0) =>
  ok({ items, total, page: 1, page_size: 20 })
const FIGURES = {
  scheduled_move_ins: 4,
  scheduled_move_outs: 1,
  in_progress: 0,
  completed_recent: 2,
  overdue: 3,
}

function signedIn(
  handlers: Parameters<typeof mockApi>[0] = {},
  permissions = ['move:view', 'move:manage'],
) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  const role = {
    name: 'Property Manager',
    slug: 'property_manager',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /move-events': page([move()]),
    'GET /move-events/summary': ok(FIGURES),
    ...handlers,
  })
}

type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']
const find = (wrapper: Wrapper, id: string) => wrapper.find(`[data-testid="${id}"]`)
const shown = async (wrapper: Wrapper, id: string) => {
  // The first visit loads the page's code, which can take longer than the default second.
  await vi.waitFor(() => expect(find(wrapper, id).exists()).toBe(true), { timeout: 5000 })
  await flushPromises()
}

describe('move-ins and move-outs list', () => {
  it('shows each handover as text, with the figures', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'move-row')
    const row = find(wrapper, 'move-row').text()
    for (const part of ['Move-out', '<b>Maya Patel</b>', 'Cedar Court', 'Scheduled']) {
      expect(row).toContain(part)
    }
    expect(row).toContain('Dec 15, 2026')
    expect(find(wrapper, 'move-count-moveIns').text()).toBe('4')
    expect(find(wrapper, 'move-count-overdue').text()).toBe('3')
    expect(find(wrapper, 'move-show-overdue').exists()).toBe(false)
    expect(calls.find((c) => c.route === 'GET /move-events')!.query).toEqual({
      page: '1',
      page_size: '20',
    })
  })

  it('filters by direction and status in the address, ignoring unknown values', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?direction=sideways&status=lost&page=-2`)
    await shown(wrapper, 'move-row')
    const last = () => {
      const sent = calls.filter((c) => c.route === 'GET /move-events')
      return sent[sent.length - 1]!.query
    }
    expect(last()).toEqual({ page: '1', page_size: '20' })

    await wrapper.get('[data-testid="moves-direction-move_in"]').trigger('click')
    await vi.waitFor(() => expect(last().direction).toBe('move_in'))
    expect(router.currentRoute.value.query.direction).toBe('move_in')

    await wrapper.get('[data-testid="move-show-completed"]').trigger('click')
    await vi.waitFor(() => expect(last().status).toBe('completed'))
    expect(last().direction).toBeUndefined()
  })

  it('keeps the list when the figures fail, and says so rather than showing zeros', async () => {
    signedIn({ 'GET /move-events/summary': fail(500, 'internal') })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'moves-summary-error')
    await shown(wrapper, 'move-row')
    expect(find(wrapper, 'move-count-moveIns').text()).toBe('—')
  })

  it('tells an empty list from an empty filter', async () => {
    signedIn({ 'GET /move-events': page([]) })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'moves-empty')
    expect(find(wrapper, 'moves-empty').text()).toContain('No handovers yet')
    await router.replace({ query: { status: 'cancelled' } })
    await vi.waitFor(() =>
      expect(find(wrapper, 'moves-empty').text()).toContain('No handovers match these filters'),
    )
  })

  it('offers a retry after a failure, but not when access is refused', async () => {
    signedIn({ 'GET /move-events': fail(500, 'internal') })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'moves-error')
    expect(find(wrapper, 'moves-retry').exists()).toBe(true)
    wrapper.unmount()

    signedIn({ 'GET /move-events': fail(403, 'forbidden') })
    const second = (await mountAt(PATH)).wrapper
    await shown(second, 'moves-error')
    expect(find(second, 'moves-retry').exists()).toBe(false)
  })

  it('does not call an unreadable answer an empty list, and fills in what is missing', async () => {
    signedIn({ 'GET /move-events': page([{}]) })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'moves-error')
    wrapper.unmount()

    signedIn({
      'GET /move-events': page([
        move({ renter_name: '', property_title: '', scheduled_at: '0001-01-01T00:00:00Z' }),
      ]),
    })
    const second = (await mountAt(PATH)).wrapper
    await shown(second, 'move-row')
    expect(find(second, 'move-row').text()).toContain('Unknown renter')
    expect(find(second, 'move-row').text()).toContain('—')
  })

  it('shows only the buttons the user may use', async () => {
    signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'move-row')
    const view = () => find(wrapper, 'moves-view').text()
    expect(view()).toContain('Schedule a handover')
    expect(view()).not.toContain('Configure checklist')
  })

  it('stays closed without move:view', async () => {
    const calls = signedIn({}, [])
    const { wrapper } = await mountAt(PATH)
    await flushPromises()
    expect(find(wrapper, 'moves-view').exists()).toBe(false)
    expect(calls.some((c) => c.route === 'GET /move-events')).toBe(false)
  })
})

describe('scheduling a handover', () => {
  const lease = {
    id: 'l-1',
    lease_number: 'LSE-1',
    renter_id: 'r-1',
    renter_name: 'Awa Koné',
    property_name: 'Cedar Court',
    unit_number: '2B',
  }
  const element = (id: string) => document.body.querySelector<HTMLElement>(`[data-testid="${id}"]`)
  const present = (id: string) =>
    vi.waitFor(() => expect(element(id)).not.toBeNull(), { timeout: 5000 })
  const sent = (calls: ReturnType<typeof mockApi>) =>
    calls.filter((c) => c.route === 'POST /move-events')

  async function open(
    handlers: Parameters<typeof mockApi>[0] = {},
    permissions = ['move:view', 'move:manage', 'leases:read'],
  ) {
    const calls = signedIn(
      {
        'GET /leases': ok({ items: [lease], total: 1, page: 1, page_size: 20, total_pages: 1 }),
        'POST /move-events': ok({ id: 'm-2' }),
        ...handlers,
      },
      permissions,
    )
    const { wrapper } = await mountAt(PATH)
    mounted = wrapper
    await shown(wrapper, 'move-row')
    await wrapper.get('[data-testid="moves-schedule"]').trigger('click')
    await present('schedule-dialog')
    return { calls, wrapper }
  }
  const submit = async () => {
    element('schedule-submit')!.click()
    await flushPromises()
  }
  async function chooseLease() {
    element('move-lease')!.click()
    await present('picker-option')
    element('picker-option')!.click()
    await flushPromises()
  }

  let mounted: Wrapper | undefined
  afterEach(() => {
    mounted?.unmount()
    mounted = undefined
  })

  it('needs a lease', async () => {
    const { calls } = await open()
    await submit()
    await vi.waitFor(() => expect(document.body.textContent).toContain('Choose a lease.'))
    expect(sent(calls)).toHaveLength(0)
  })

  it('sends the lease and direction, no date when none is chosen, and closes', async () => {
    const { calls } = await open()
    await chooseLease()
    expect(element('move-lease')!.textContent).toContain('Awa Koné — Cedar Court · 2B')
    await submit()
    await vi.waitFor(() => expect(element('schedule-dialog')).toBeNull())
    expect(sent(calls).map((c) => c.body)).toEqual([{ lease_id: 'l-1', direction: 'move_in' }])
    // The list and figures are asked again.
    await vi.waitFor(() =>
      expect(calls.filter((c) => c.route === 'GET /move-events/summary').length).toBe(2),
    )
  })

  it('stays open with the reason when the server refuses', async () => {
    await open({ 'POST /move-events': fail(400, 'validation') })
    await chooseLease()
    await submit()
    await present('schedule-error')
    expect(element('schedule-error')!.textContent).toContain('did not accept')
    expect(element('schedule-dialog')).not.toBeNull()
  })

  it('says why when leases cannot be read, and sends nothing', async () => {
    const { calls } = await open({}, ['move:view', 'move:manage'])
    expect(element('move-lease-forbidden')).not.toBeNull()
    await submit()
    expect(sent(calls)).toHaveLength(0)
    expect(calls.some((c) => c.route === 'GET /leases')).toBe(false)
  })
})

describe('one handover', () => {
  const element = (id: string) => document.body.querySelector<HTMLElement>(`[data-testid="${id}"]`)
  const present = (id: string) =>
    vi.waitFor(() => expect(element(id)).not.toBeNull(), { timeout: 5000 })
  const sent = (calls: ReturnType<typeof mockApi>) =>
    calls.filter((c) => c.route === 'PATCH /move-events/m-1').map((c) => c.body)
  const offered = () =>
    ['start', 'complete_inspection', 'complete', 'cancel'].filter((a) =>
      element(`move-action-${a}`),
    )

  let mounted: Wrapper | undefined
  afterEach(() => {
    mounted?.unmount()
    mounted = undefined
  })

  async function open(
    handlers: Parameters<typeof mockApi>[0] = {},
    permissions = ['move:view', 'move:manage'],
  ) {
    let status = 'scheduled'
    const calls = signedIn(
      {
        'GET /move-events/m-1': () =>
          ok({ id: 'm-1', direction: 'move_in', status, notes: '<i>Bring keys</i>' }),
        'PATCH /move-events/m-1': () => {
          status = 'in_progress'
          return ok({})
        },
        'GET /move-events': page([move({ direction: 'move_in' })]),
        ...handlers,
      },
      permissions,
    )
    const { wrapper } = await mountAt(PATH)
    mounted = wrapper
    await shown(wrapper, 'move-row')
    await wrapper.get('[data-testid="move-view"]').trigger('click')
    await present('move-panel')
    return { calls, wrapper }
  }

  it('opens over the list, keeps it in the address, and takes the next step', async () => {
    const { calls } = await open()
    await present('move-action-start')
    expect(router.currentRoute.value.query.move).toBe('m-1')
    // Names come from the list's row when the handover itself has none.
    expect(element('move-panel')!.textContent).toContain('<b>Maya Patel</b>')
    expect(element('move-panel')!.textContent).toContain('<i>Bring keys</i>')
    expect(offered()).toEqual(['start', 'cancel'])
    element('move-action-start')!.click()
    await present('move-action-complete_inspection')
    expect(sent(calls)).toEqual([{ action: 'start' }])
    expect(offered()).toEqual(['complete_inspection', 'complete', 'cancel'])
  })

  it('asks before cancelling', async () => {
    const { calls } = await open()
    await present('move-action-cancel')
    element('move-action-cancel')!.click()
    await present('confirm-action')
    expect(sent(calls)).toHaveLength(0)
    element('confirm-action-confirm')!.click()
    await vi.waitFor(() => expect(sent(calls)).toEqual([{ action: 'cancel' }]))
  })

  it('says why a step was refused', async () => {
    await open({ 'PATCH /move-events/m-1': fail(400, 'validation') })
    await present('move-action-start')
    element('move-action-start')!.click()
    await present('move-action-error')
    expect(element('move-action-error')!.textContent).toContain('refused this step')
  })

  it('offers no step without move:manage', async () => {
    await open({}, ['move:view'])
    await vi.waitFor(() => expect(element('move-panel')!.textContent).toContain('Bring keys'))
    expect(offered()).toEqual([])
  })

  it('says when the handover is not found', async () => {
    await open({ 'GET /move-events/m-1': fail(404, 'not_found') })
    await present('move-panel-error')
    expect(element('move-panel-error')!.textContent).toContain('not found')
  })
})

describe('condition report', () => {
  const element = (id: string) => document.body.querySelector<HTMLElement>(`[data-testid="${id}"]`)
  const present = (id: string) =>
    vi.waitFor(() => expect(element(id)).not.toBeNull(), { timeout: 5000 })
  const sent = (calls: ReturnType<typeof mockApi>, route: string) =>
    calls.filter((c) => c.route === route).map((c) => c.body)
  const TEMPLATE = {
    condition_scale: [{ code: 'good' }, { code: 'bad' }],
    rooms: [{ key: 'kitchen', items: [{ key: 'walls' }, { key: 'sink' }] }],
  }
  const row = { area: 'kitchen', item: 'walls', condition: 'good', notes: '' }
  const old = { area: 'attic', item: 'beam', condition: 'worn', notes: 'kept' }

  let mounted: Wrapper | undefined
  afterEach(() => {
    mounted?.unmount()
    mounted = undefined
  })

  async function open(
    detail: Record<string, unknown> = {},
    handlers: Parameters<typeof mockApi>[0] = {},
  ) {
    const calls = signedIn({
      'GET /move-events/inspection-template': ok(TEMPLATE),
      'GET /move-events/m-1': ok({
        id: 'm-1',
        lease_id: 'l-1',
        direction: 'move_in',
        status: 'in_progress',
        condition_reports: [{ kind: 'entry', items: [row, old], signatures: [] }],
        ...detail,
      }),
      'PUT /move-events/m-1/condition-report': ok({}),
      'POST /move-events/m-1/condition-report/sign': ok({}),
      ...handlers,
    })
    const { wrapper } = await mountAt(`${PATH}?move=m-1`)
    mounted = wrapper
    await present('condition-section')
    return calls
  }
  const select = (id: string, value: string) => {
    const field = element(id)!.querySelector('select')!
    field.value = value
    field.dispatchEvent(new Event('change', { bubbles: true }))
  }

  it('saves the ratings, keeping rows the checklist no longer has', async () => {
    const calls = await open()
    await present('condition-form-entry')
    select('condition-row-entry-kitchen-sink', 'bad')
    await flushPromises()
    element('condition-save-entry')!.click()
    await vi.waitFor(() =>
      expect(sent(calls, 'PUT /move-events/m-1/condition-report')).toEqual([
        {
          kind: 'entry',
          items: [
            { ...row, photo_file_ids: [] },
            { area: 'kitchen', item: 'sink', condition: 'bad', notes: '', photo_file_ids: [] },
            { ...old, photo_file_ids: [] },
          ],
        },
      ]),
    )
  })

  it('records a typed signature, with the renter’s name filled in', async () => {
    const calls = await open()
    await present('sign-renter')
    element('sign-renter')!.click()
    await present('sign-dialog')
    element('sign-submit')!.click()
    await vi.waitFor(() =>
      expect(sent(calls, 'POST /move-events/m-1/condition-report/sign')).toEqual([
        { kind: 'entry', role: 'renter', method: 'typed', signatory_name: '<b>Maya Patel</b>' },
      ]),
    )
  })

  it('is read-only outside the inspection, and asks for a save before signing', async () => {
    await open({ status: 'scheduled', condition_reports: [] })
    await present('condition-form-entry')
    expect(element('condition-save-entry')).toBeNull()
    expect(element('sign-renter')!.hasAttribute('disabled')).toBe(true)
  })

  it('asks before closing over unsaved ratings', async () => {
    await open()
    await present('condition-form-entry')
    select('condition-row-entry-kitchen-sink', 'bad')
    await flushPromises()
    void router.replace({ query: {} })
    await vi.waitFor(() => expect(document.body.textContent).toContain('Leave without saving'))
    expect(element('move-panel')).not.toBeNull()
  })

  it('compares a move-out with the move-in, and marks what changed', async () => {
    await open(
      {
        direction: 'move_out',
        condition_reports: [{ kind: 'exit', items: [{ ...row, condition: 'bad' }] }],
      },
      {
        'GET /move-events': page([{ id: 'm-0', status: 'completed', direction: 'move_in' }]),
        'GET /move-events/m-0': ok({
          id: 'm-0',
          status: 'completed',
          condition_reports: [{ kind: 'entry', items: [row] }],
        }),
      },
    )
    await present('comparison-row')
    expect(element('comparison-row')!.textContent).toContain('Changed')
  })

  it('keeps the rest of the panel when the checklist fails', async () => {
    await open({}, { 'GET /move-events/inspection-template': fail(500, 'internal') })
    await present('template-error')
    expect(element('move-action-complete')).not.toBeNull()
    expect(element('move-panel')!.textContent).toContain('In progress')
  })
})

describe('meter readings and keys', () => {
  const element = (id: string) => document.body.querySelector<HTMLElement>(`[data-testid="${id}"]`)
  const present = (id: string) =>
    vi.waitFor(() => expect(element(id)).not.toBeNull(), { timeout: 5000 })
  const texts = (id: string) =>
    [...document.body.querySelectorAll(`[data-testid="${id}"]`)].map((el) =>
      el.textContent!.replace(/\s+/g, ' ').trim(),
    )
  const METERS = 'POST /move-events/m-1/meter-readings'
  const KEYS = 'POST /move-events/m-1/keys'
  const sent = (calls: ReturnType<typeof mockApi>, route: string) =>
    calls.filter((c) => c.route === route).map((c) => c.body)

  let mounted: Wrapper | undefined
  afterEach(() => {
    mounted?.unmount()
    mounted = undefined
  })

  async function open(
    detail: Record<string, unknown> = {},
    handlers: Parameters<typeof mockApi>[0] = {},
    permissions?: string[],
  ) {
    const calls = signedIn(
      {
        'GET /move-events/inspection-template': ok({
          rooms: [{ key: 'kitchen', items: [{ key: 'walls' }] }],
          meters: [
            { code: 'electricity', unit: 'kWh' },
            { code: 'water', unit: 'm3' },
            { code: 'solar', label: 'Solar panels' },
          ],
        }),
        'GET /move-events/m-1': () =>
          ok({ id: 'm-1', direction: 'move_in', status: 'in_progress', ...detail }),
        [METERS]: ok({}),
        [KEYS]: ok({}),
        ...handlers,
      },
      permissions,
    )
    const { wrapper } = await mountAt(`${PATH}?move=m-1`)
    mounted = wrapper
    await present('key-section')
    await flushPromises()
    return calls
  }
  async function type(id: string, value: string) {
    const field = element(id) as HTMLInputElement | HTMLSelectElement
    field.value = value
    field.dispatchEvent(
      new Event(field.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }),
    )
    await flushPromises()
  }
  const value = (id: string) => (element(id) as HTMLInputElement).value

  it('reads a reading as it is written in each language', () => {
    expect(parseReading('14 523,5', 'fr')).toBe(14523.5)
    expect(parseReading('1,234', 'fr')).toBe(1.234)
    expect(parseReading('1,234', 'en')).toBe(1234)
    expect(parseReading('0', 'en')).toBe(0)
    for (const text of ['', '-3', '1e5', '12 kWh', '1.2.3', '0x10']) {
      expect(parseReading(text, 'en')).toBeNaN()
    }
  })

  it('lists what is recorded as text, filling in what is missing', async () => {
    await open({
      meter_readings: [
        { id: 'a', utility: 'electricity', value: 14523.5, unit: 'kWh', read_at: '2026-01-15' },
        { id: 'b', utility: 'steam', value: 0, unit: '<b>bar</b>' },
        { id: 'c', utility: 'gas', read_at: null },
      ],
      key_custody: [
        { id: 'k', label: '<i>Front door</i>', count: 2, action: 'returned' },
        { id: 'l', label: 'Badge', action: 'lost' },
      ],
    })
    expect(texts('meter-row')).toEqual([
      'Electricity Jan 15, 202614,523.5 kWh',
      'steam 0 <b>bar</b>',
      'Gas —',
    ])
    expect(texts('key-row')).toEqual(['<i>Front door</i> ×2Returned', 'Badge ×1lost'])
  })

  it('adds a reading once, with the meter’s unit, and clears the form', async () => {
    const calls = await open()
    await type('meter-utility', 'electricity')
    expect(value('meter-unit')).toBe('kWh')
    await type('meter-utility', 'water')
    expect(value('meter-unit')).toBe('m3')
    await type('meter-value', '1,234.5')
    element('meter-add')!.click()
    element('meter-add')!.click()
    await vi.waitFor(() => expect(value('meter-value')).toBe(''))
    expect(sent(calls, METERS)).toEqual([{ utility: 'water', value: 1234.5, unit: 'm3' }])
    expect(calls.filter((c) => c.route === 'GET /move-events/m-1')).toHaveLength(2)
    expect(value('meter-unit')).toBe('')
  })

  it('keeps a unit that was typed when the meter changes', async () => {
    await open()
    await type('meter-utility', 'electricity')
    await type('meter-unit', 'MWh')
    await type('meter-utility', 'water')
    expect(value('meter-unit')).toBe('MWh')
  })

  it('sends nothing until the entries make sense', async () => {
    const calls = await open()
    await type('meter-value', '-4')
    element('meter-add')!.click()
    await type('key-count', '0')
    element('key-add')!.click()
    await vi.waitFor(() => {
      const words = element('move-panel')!.textContent
      expect(words).toContain('Choose a meter.')
      expect(words).toContain('Enter the reading as a number')
      expect(words).toContain('Enter the key or badge.')
      expect(words).toContain('Enter 1 to 999.')
    })
    expect([...sent(calls, METERS), ...sent(calls, KEYS)]).toEqual([])
  })

  it('adds a key entry and keeps the direction for the next one', async () => {
    const calls = await open()
    await type('key-label', ' Front door ')
    await type('key-count', '2')
    await type('key-action', 'returned')
    element('key-add')!.click()
    await vi.waitFor(() => expect(value('key-label')).toBe(''))
    expect(sent(calls, KEYS)).toEqual([{ label: 'Front door', count: 2, action: 'returned' }])
    expect(value('key-action')).toBe('returned')
  })

  it('keeps the entry and says why when it is refused, then reads the log again', async () => {
    const calls = await open({}, { [KEYS]: fail(403, 'forbidden') })
    await type('key-label', 'Badge')
    element('key-add')!.click()
    await present('key-error')
    expect(element('key-error')!.textContent).toContain('do not have permission')
    expect(value('key-label')).toBe('Badge')
    await vi.waitFor(() =>
      expect(calls.filter((c) => c.route === 'GET /move-events/m-1')).toHaveLength(2),
    )
  })

  it('asks before closing over a half-filled entry', async () => {
    await open()
    await type('key-label', 'Badge')
    void router.replace({ query: {} })
    await vi.waitFor(() => expect(document.body.textContent).toContain('Leave without saving'))
    expect(element('move-panel')).not.toBeNull()
  })

  it('only shows the logs without move:manage', async () => {
    await open({}, {}, ['move:view'])
    expect(element('meter-section')!.textContent).toContain('No meter readings yet.')
    expect(element('meter-form')).toBeNull()
    expect(element('key-form')).toBeNull()
  })

  it('says so when the checklist has no meters', async () => {
    await open(
      {},
      {
        'GET /move-events/inspection-template': ok({
          rooms: [{ key: 'kitchen', items: [{ key: 'walls' }] }],
          meters: null,
        }),
      },
    )
    await vi.waitFor(() =>
      expect(element('meter-section')!.textContent).toContain('No meters are set up'),
    )
  })
})

describe('configure checklist and charges', () => {
  const element = (id: string) => document.body.querySelector<HTMLElement>(`[data-testid="${id}"]`)
  const all = (id: string) => [
    ...document.body.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`),
  ]
  const present = (id: string) =>
    vi.waitFor(() => expect(element(id)).not.toBeNull(), { timeout: 5000 })
  const CHECKLIST = '/move-events/inspection-template/override'
  const CHARGES = '/move-events/charge-schedule/override'
  const effective = {
    meters: [{ code: 'electricity', unit: 'kWh', label: 'CIE' }],
    condition_scale: [{ code: 'good' }, { code: 'bad' }],
    rooms: [{ key: 'kitchen', items: [{ key: 'walls' }] }],
  }
  const inheritedAll = { meters: null, condition_scale: null, rooms: null }
  const charge = (code: string, amount: number) => ({
    code,
    label: `Label ${code}`,
    default_amount: { amount, currency: 'XOF' },
  })

  let mounted: Wrapper | undefined
  afterEach(() => {
    mounted?.unmount()
    mounted = undefined
  })

  async function open(
    which: 'checklist' | 'charges',
    handlers: Parameters<typeof mockApi>[0] = {},
  ) {
    const calls = signedIn(
      {
        'GET /tenants/current': ok({ currency: 'XOF', country: 'CI' }),
        [`GET ${CHECKLIST}`]: ok({ effective, override: inheritedAll }),
        [`PUT ${CHECKLIST}`]: ok({}),
        [`DELETE ${CHECKLIST}`]: ok({}),
        [`GET ${CHARGES}`]: ok({ effective: [charge('key', 25000)], override: [] }),
        [`PUT ${CHARGES}`]: ok({}),
        [`DELETE ${CHARGES}`]: ok({}),
        ...handlers,
      },
      ['move:view', 'move:configure'],
    )
    const { wrapper } = await mountAt(PATH)
    mounted = wrapper
    await shown(wrapper, 'moves-view')
    await wrapper.get(`[data-testid="moves-configure-${which}"]`).trigger('click')
    await present(`${which}-form`)
    await flushPromises()
    return calls
  }
  async function type(field: Element, value: string) {
    ;(field as HTMLInputElement).value = value
    field.dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
  }
  const click = async (id: string) => {
    element(id)!.click()
    await flushPromises()
  }
  const sent = (calls: ReturnType<typeof mockApi>, route: string) =>
    calls.filter((c) => c.route === route)
  async function giveReason(text: string) {
    await present('reason-dialog')
    await type(element('reason-text')!, text)
    await click('reason-confirm')
  }

  it('saves only the customised section, with the reason', async () => {
    const calls = await open('checklist')
    expect(element('configure-save')!.hasAttribute('disabled')).toBe(true)
    await click('checklist-toggle-scale')
    await click('checklist-add-scale')
    const inputs = () => element('checklist-section-scale')!.querySelectorAll('input')
    await type(inputs()[4]!, ' très usé ')
    await click('configure-save')
    await giveReason('  Nouvel état ')
    await vi.waitFor(() => expect(sent(calls, `PUT ${CHECKLIST}`)).toHaveLength(1))
    const call = sent(calls, `PUT ${CHECKLIST}`)[0]!
    expect(call.body).toEqual({
      meters: [],
      condition_scale: [{ code: 'good' }, { code: 'bad' }, { code: 'très usé' }],
      rooms: [],
      reason: 'Nouvel état',
    })
    expect(call.headers['X-Change-Reason']).toBe('Nouvel etat')
    await vi.waitFor(() => expect(element('checklist-form')).toBeNull())
  })

  it('keeps folded rooms, and sends nothing with a blank, repeated or empty entry', async () => {
    const calls = await open('checklist')
    await click('checklist-toggle-rooms')
    await click('checklist-add-rooms')
    await click('configure-save')
    await vi.waitFor(() =>
      expect(element('checklist-form')!.textContent).toContain('Enter a code.'),
    )
    expect(element('reason-dialog')).toBeNull()

    const room = () => all('checklist-room')[1]!.querySelectorAll('input')
    await type(room()[0]!, 'kitchen')
    await type(room()[2]!, 'sink')
    await click('configure-save')
    await vi.waitFor(() => expect(element('checklist-form')!.textContent).toContain('already used'))

    await type(room()[0]!, 'hall')
    await click('configure-save')
    await giveReason('Add the hall')
    await vi.waitFor(() => expect(sent(calls, `PUT ${CHECKLIST}`)).toHaveLength(1))
    expect((sent(calls, `PUT ${CHECKLIST}`)[0]!.body as { rooms: unknown }).rooms).toEqual([
      { key: 'kitchen', items: [{ key: 'walls' }] },
      { key: 'hall', items: [{ key: 'sink' }] },
    ])
  })

  it('removes the row that was asked for, not the last one', async () => {
    const calls = await open('checklist')
    await click('checklist-toggle-scale')
    element('checklist-section-scale')!
      .querySelector<HTMLElement>('[aria-label="Remove Level 1"]')!
      .click()
    await flushPromises()
    await click('configure-save')
    await giveReason('Fewer levels')
    await vi.waitFor(() => expect(sent(calls, `PUT ${CHECKLIST}`)).toHaveLength(1))
    expect(
      (sent(calls, `PUT ${CHECKLIST}`)[0]!.body as { condition_scale: unknown }).condition_scale,
    ).toEqual([{ code: 'bad' }])
  })

  it('resets the checklist with a reason, and asks before discarding changes', async () => {
    const calls = await open('checklist', {
      [`GET ${CHECKLIST}`]: ok({
        effective,
        override: { ...inheritedAll, meters: effective.meters },
      }),
    })
    await click('configure-reset')
    await giveReason('Back to pack')
    await vi.waitFor(() => expect(sent(calls, `DELETE ${CHECKLIST}`)).toHaveLength(1))
    expect(sent(calls, `DELETE ${CHECKLIST}`)[0]!.body).toEqual({ reason: 'Back to pack' })
  })

  it('asks before closing over changes', async () => {
    await open('checklist')
    await click('checklist-toggle-meters')
    await click('checklist-add-meters')
    await click('configure-cancel')
    await vi.waitFor(() => expect(document.body.textContent).toContain('Leave without saving'))
    expect(element('checklist-form')).not.toBeNull()
  })

  it('overrides an inherited charge and saves it in the agency’s currency', async () => {
    const calls = await open('charges')
    await click('charge-override')
    expect((element('charge-code') as HTMLInputElement).value).toBe('key')
    expect((element('charge-amount') as HTMLInputElement).value).toBe('25000')
    expect(element('charge-override')!.hasAttribute('disabled')).toBe(true)
    await type(element('charge-amount')!, '30 000')
    await click('charge-add')
    await type(all('charge-code')[1]!, 'paint')
    await type(all('charge-amount')[1]!, '0')
    await click('configure-save')
    await vi.waitFor(() => expect(sent(calls, `PUT ${CHARGES}`)).toHaveLength(1))
    expect(sent(calls, `PUT ${CHARGES}`)[0]!.body).toEqual({
      items: [
        {
          code: 'key',
          label: 'Label key',
          default_amount: { amount: 30000, currency: 'XOF' },
        },
        { code: 'paint', label: '', default_amount: { amount: 0, currency: 'XOF' } },
      ],
    })
  })

  it('leaves the amount empty when the inherited charge is in another currency', async () => {
    const euro = { ...charge('key', 2500), default_amount: { amount: 2500, currency: 'EUR' } }
    await open('charges', { [`GET ${CHARGES}`]: ok({ effective: [euro], override: [] }) })
    await click('charge-override')
    expect((element('charge-code') as HTMLInputElement).value).toBe('key')
    expect((element('charge-amount') as HTMLInputElement).value).toBe('')
  })

  it('refuses a repeated code and an amount with decimals', async () => {
    const calls = await open('charges')
    for (const [index, amount] of ['10.5', '-1'].entries()) {
      await click('charge-add')
      await type(all('charge-code')[index]!, 'same')
      await type(all('charge-amount')[index]!, amount)
    }
    await click('configure-save')
    await vi.waitFor(() => {
      const words = element('charges-form')!.textContent
      expect(words).toContain('already used')
      expect(words!.match(/valid amount/g)).toHaveLength(2)
    })
    expect(sent(calls, `PUT ${CHARGES}`)).toEqual([])
  })

  it('reads a grouped amount as thousands, never as a fraction of it', async () => {
    const calls = await open('charges')
    await click('charge-add')
    await type(all('charge-code')[0]!, 'paint')
    await type(all('charge-amount')[0]!, '30.000')
    await click('configure-save')
    await vi.waitFor(() => expect(element('charges-form')!.textContent).toContain('valid amount'))
    expect(sent(calls, `PUT ${CHARGES}`)).toEqual([])

    await type(all('charge-amount')[0]!, '30,000')
    await click('configure-save')
    await vi.waitFor(() => expect(sent(calls, `PUT ${CHARGES}`)).toHaveLength(1))
    const body = sent(calls, `PUT ${CHARGES}`)[0]!.body as {
      items: { default_amount: { amount: number } }[]
    }
    expect(body.items[0]!.default_amount.amount).toBe(30000)
  })

  it('keeps each room’s own items when the room above it is removed', async () => {
    const calls = await open('checklist', {
      [`GET ${CHECKLIST}`]: ok({
        effective,
        override: {
          ...inheritedAll,
          rooms: [
            { key: 'kitchen', items: [{ key: 'walls' }] },
            { key: 'hall', items: [{ key: 'door' }, { key: 'floor' }] },
          ],
        },
      }),
    })
    all('checklist-room')[0]!.querySelector<HTMLElement>('[aria-label="Remove Kitchen"]')!.click()
    await flushPromises()
    await click('configure-save')
    await giveReason('No kitchen')
    await vi.waitFor(() => expect(sent(calls, `PUT ${CHECKLIST}`)).toHaveLength(1))
    expect((sent(calls, `PUT ${CHECKLIST}`)[0]!.body as { rooms: unknown }).rooms).toEqual([
      { key: 'hall', items: [{ key: 'door' }, { key: 'floor' }] },
    ])
  })

  it('keeps the typed reason when the save fails', async () => {
    await open('checklist', { [`PUT ${CHECKLIST}`]: fail(500, 'boom') })
    await click('checklist-toggle-scale')
    await click('configure-save')
    await giveReason('Own scale')
    await present('reason-error')
    expect((element('reason-text') as HTMLTextAreaElement).value).toBe('Own scale')
  })

  it('brings typed rows back after a section is inherited and customised again', async () => {
    await open('checklist')
    await click('checklist-toggle-scale')
    await click('checklist-add-scale')
    const inputs = () => element('checklist-section-scale')!.querySelectorAll('input')
    await type(inputs()[4]!, 'worn')
    await click('checklist-toggle-scale')
    await click('checklist-toggle-scale')
    expect(inputs()[4]!.value).toBe('worn')
  })

  it('sends one save however often the buttons are pressed', async () => {
    const calls = await open('checklist')
    await click('checklist-toggle-scale')
    await click('configure-save')
    await present('reason-dialog')
    await type(element('reason-text')!, 'Own scale')
    element('reason-confirm')!.click()
    element('reason-confirm')!.click()
    await vi.waitFor(() => expect(element('checklist-form')).toBeNull())
    expect(sent(calls, `PUT ${CHECKLIST}`)).toHaveLength(1)
  })

  it('confirms before removing every charge of the agency', async () => {
    const calls = await open('charges', {
      [`GET ${CHARGES}`]: ok({ effective: [charge('mine', 100)], override: [charge('mine', 100)] }),
    })
    await click('charge-remove')
    await click('configure-save')
    await present('confirm-action')
    await click('confirm-action-confirm')
    await vi.waitFor(() => expect(sent(calls, `DELETE ${CHARGES}`)).toHaveLength(1))
    expect(sent(calls, `PUT ${CHARGES}`)).toEqual([])
  })

  it('keeps the entries when the server cannot store them', async () => {
    await open('charges', { [`PUT ${CHARGES}`]: fail(503, 'unavailable') })
    await click('charge-override')
    await click('configure-save')
    await present('configure-error')
    expect(element('configure-error')!.textContent).toContain('not available on this server')
    expect(all('charge-row')).toHaveLength(1)
  })

  it('does not offer a form over an answer it cannot read', async () => {
    signedIn({ [`GET ${CHECKLIST}`]: ok({}) }, ['move:view', 'move:configure'])
    const { wrapper } = await mountAt(PATH)
    mounted = wrapper
    await shown(wrapper, 'moves-view')
    await wrapper.get('[data-testid="moves-configure-checklist"]').trigger('click')
    await present('configure-load-error')
    expect(element('checklist-form')).toBeNull()
  })
})
