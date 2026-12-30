import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { typedAmount } from '../features/moves/configure'
import {
  settlementPayload,
  settlementValues,
  toSettlement,
  totals,
} from '../features/moves/settlement'
import { authResponse, fail, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const xof = (amount: number) => ({ amount, currency: 'XOF' })
const stored = (over: Record<string, unknown> = {}) => ({
  security_deposit: xof(200000),
  status: 'draft',
  persisted: true,
  lines: [
    {
      id: 'l-1',
      section: 'restoration_works',
      label: 'Paint',
      amount: xof(45000),
      source: 'manual',
      evidence_file_id: 'f-1',
    },
  ],
  notes: 'Agreed',
  refund_deadline: '2027-01-15T00:00:00Z',
  exit_inspection_ref: 'EDL-1',
  ...over,
})

const SETTLEMENT = '/move-events/m-1/settlement'

describe('settlement figures', () => {
  it('refuses a grouped amount in French, in euros too', () => {
    expect(typedAmount('30.000', 'EUR', 'fr')).toBe('')
    expect(typedAmount('30,000', 'EUR', 'fr')).toBe('')
    expect(typedAmount('30,50', 'EUR', 'fr')).toBe('30,50')
    expect(typedAmount('30,000', 'EUR', 'en')).toBe('30000')
  })

  it('sends back what the form does not show', () => {
    const values = settlementValues(toSettlement(stored()))
    expect(settlementPayload(values, 'XOF', 'en')).toEqual({
      lines: [
        {
          id: 'l-1',
          section: 'restoration_works',
          label: 'Paint',
          amount: xof(45000),
          source: 'manual',
          evidence_file_id: 'f-1',
        },
      ],
      notes: 'Agreed',
      refund_deadline: '2027-01-15',
      exit_inspection_ref: 'EDL-1',
    })
  })

  it('adds up, and does not across currencies', () => {
    const settlement = toSettlement(stored())
    const values = settlementValues(settlement)
    expect(totals(settlement.deposit, values.lines, 'XOF', 'en')).toEqual({
      resources: 200000,
      expenses: 45000,
      balance: 155000,
    })
    values.lines[0]!.currency = 'EUR'
    expect(totals(settlement.deposit, values.lines, 'XOF', 'en')).toBeNull()
  })

  it('refuses an answer with money it cannot read', () => {
    expect(() => toSettlement(stored({ lines: [{ label: 'x' }] }))).toThrow('cannot be read')
    expect(() => toSettlement(null)).toThrow('cannot be read')
  })
})

describe('settlement in the panel', () => {
  type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']
  let mounted: Wrapper | undefined
  afterEach(() => {
    mounted?.unmount()
    mounted = undefined
  })

  const element = (id: string) => document.body.querySelector<HTMLElement>(`[data-testid="${id}"]`)
  const all = (id: string) => [
    ...document.body.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`),
  ]
  const present = (id: string) =>
    vi.waitFor(() => expect(element(id)).not.toBeNull(), { timeout: 5000 })
  const click = async (id: string) => {
    element(id)!.click()
    await flushPromises()
  }
  async function type(field: Element, value: string) {
    ;(field as HTMLInputElement).value = value
    field.dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
  }
  const disabled = (id: string) => element(id)!.hasAttribute('disabled')

  async function open(
    handlers: Parameters<typeof mockApi>[0] = {},
    permissions = ['move:view', 'move:manage'],
    direction = 'move_out',
  ) {
    localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
    const role = {
      name: 'Property Manager',
      slug: 'property_manager',
      ui_profile: 'agency_dashboard',
      permissions: permissions.map((slug) => ({ slug })),
    }
    const event = { id: 'm-1', direction, status: 'completed' }
    const calls = mockApi({
      'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
      'GET /tenants/current': ok({ currency: 'XOF', country: 'CI' }),
      'GET /move-events': ok({ items: [event], total: 1, page: 1, page_size: 20 }),
      'GET /move-events/summary': ok({
        scheduled_move_ins: 0,
        scheduled_move_outs: 0,
        in_progress: 0,
        completed_recent: 1,
        overdue: 0,
      }),
      'GET /move-events/m-1': ok(event),
      [`GET ${SETTLEMENT}`]: ok(stored()),
      'GET /move-events/charge-schedule': ok([
        { code: 'key', label: 'Key', default_amount: xof(15000) },
      ]),
      ...handlers,
    })
    const { wrapper } = await mountAt('/en/agency/operations/moves?move=m-1')
    mounted = wrapper
    await present('move-panel')
    await flushPromises()
    return calls
  }
  const sent = (calls: ReturnType<typeof mockApi>, route: string) =>
    calls.filter((call) => call.route === route)

  it('is not asked for on a move-in, or without move:manage', async () => {
    const calls = await open({}, ['move:view', 'move:manage'], 'move_in')
    expect(element('settlement-section')).toBeNull()
    expect(sent(calls, `GET ${SETTLEMENT}`)).toEqual([])
    mounted!.unmount()
    mounted = undefined
    document.body.innerHTML = ''
    const viewer = await open({}, ['move:view'])
    expect(element('settlement-section')).toBeNull()
    expect(sent(viewer, `GET ${SETTLEMENT}`)).toEqual([])
  })

  it('saves added lines, and holds finalize while there are unsaved edits', async () => {
    const calls = await open({ [`PUT ${SETTLEMENT}`]: ok(stored({ notes: 'Saved' })) })
    await present('settlement-form')
    expect(disabled('settlement-save')).toBe(true)
    expect(disabled('settlement-finalize')).toBe(false)

    await click('settlement-add')
    expect(disabled('settlement-finalize')).toBe(true)
    expect(disabled('settlement-statement')).toBe(true)
    await click('settlement-save')
    await vi.waitFor(() =>
      expect(element('settlement-form')!.textContent).toContain('Enter an amount above zero.'),
    )
    expect(sent(calls, `PUT ${SETTLEMENT}`)).toEqual([])

    await type(all('settlement-line-label')[1]!, ' Cleaning ')
    await type(all('settlement-line-amount')[1]!, '30,000')
    expect(element('settlement-totals')!.textContent).toContain('125,000')
    await click('settlement-save')
    await vi.waitFor(() => expect(sent(calls, `PUT ${SETTLEMENT}`)).toHaveLength(1))
    const body = sent(calls, `PUT ${SETTLEMENT}`)[0]!.body as { lines: unknown[] }
    expect(body.lines[1]).toEqual({
      section: 'restoration_works',
      label: 'Cleaning',
      amount: xof(30000),
      source: 'manual',
    })
    await vi.waitFor(() => expect(disabled('settlement-finalize')).toBe(false))
  })

  it('fills a standard charge’s amount only in the deposit’s currency', async () => {
    await open({
      'GET /move-events/charge-schedule': ok([
        { code: 'key', label: 'Key', default_amount: xof(15000) },
        { code: 'lock', label: 'Lock', default_amount: { amount: 2000, currency: 'EUR' } },
      ]),
    })
    await present('settlement-standard')
    const pick = async (code: string) => {
      const select = element('settlement-standard') as HTMLSelectElement
      select.value = code
      select.dispatchEvent(new Event('change', { bubbles: true }))
      await flushPromises()
    }
    await pick('key')
    await pick('lock')
    const values = (id: string) => all(id).map((field) => (field as HTMLInputElement).value)
    expect(values('settlement-line-label')).toEqual(['Paint', 'Key', 'Lock'])
    expect(values('settlement-line-amount')).toEqual(['45000', '15000', ''])
  })

  it('asks before closing over unsaved settlement edits', async () => {
    await open()
    await present('settlement-form')
    await type(element('settlement-notes')!, 'Not saved yet')
    element('move-panel')!.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
    )
    await vi.waitFor(() => expect(document.body.textContent).toContain('Leave without saving'))
    expect(element('move-panel')).not.toBeNull()
  })

  it('asks before finalizing, then is read-only', async () => {
    const calls = await open({
      [`GET ${SETTLEMENT}`]: ok(stored({ deposit_custody: 'held_by_owner' })),
      [`POST ${SETTLEMENT}/finalize`]: ok(stored({ status: 'finalized' })),
    })
    await present('settlement-owner-held')
    await click('settlement-finalize')
    await present('confirm-action')
    expect(element('confirm-action')!.textContent).toContain('owner')
    expect(sent(calls, `POST ${SETTLEMENT}/finalize`)).toEqual([])
    const confirm = [...element('confirm-action')!.querySelectorAll('button')].find(
      (button) => button.textContent!.trim() === 'Finalize',
    )!
    confirm.click()
    await present('settlement-finalized')
    expect(element('settlement-add')).toBeNull()
    expect(element('settlement-save')).toBeNull()
    expect(disabled('settlement-statement')).toBe(false)
  })

  it('creates a repair for a stored restoration line', async () => {
    const line = stored().lines[0]!
    const calls = await open({
      [`POST ${SETTLEMENT}/lines/l-1/repair`]: ok(
        stored({ lines: [{ ...line, work_order_id: 'w-1' }] }),
      ),
    })
    await present('settlement-repair')
    await click('settlement-repair')
    await vi.waitFor(() =>
      expect(element('settlement-form')!.textContent).toContain('Repair created'),
    )
    expect(sent(calls, `POST ${SETTLEMENT}/lines/l-1/repair`)).toHaveLength(1)
    expect(element('settlement-repair')).toBeNull()
  })

  it('asks for the statement of this move-out, and says when there is no template', async () => {
    const calls = await open({ 'POST /documents/generate': fail(404, 'not_found') })
    await present('settlement-form')
    await click('settlement-statement')
    await present('settlement-error')
    expect(sent(calls, 'POST /documents/generate')[0]!.body).toMatchObject({
      document_type: 'move_out_settlement',
      entity_ref: 'move_settlement:m-1',
      language: 'en',
    })
    expect(element('settlement-error')!.textContent).toContain('no statement template')
  })

  it('says why a save failed and keeps what was typed', async () => {
    await open({ [`PUT ${SETTLEMENT}`]: fail(409, 'conflict') })
    await present('settlement-form')
    await type(all('settlement-line-label')[0]!, 'Repaint')
    await click('settlement-save')
    await present('settlement-error')
    expect(element('settlement-error')!.textContent).toContain('changed or finalized')
    expect((all('settlement-line-label')[0] as HTMLInputElement).value).toBe('Repaint')
  })

  it('offers a retry when it does not load, and works without the standard charges', async () => {
    await open({
      [`GET ${SETTLEMENT}`]: fail(500, 'boom'),
    })
    await present('settlement-load-error')
    expect(element('settlement-form')).toBeNull()
    mounted!.unmount()
    mounted = undefined
    document.body.innerHTML = ''
    await open({ 'GET /move-events/charge-schedule': fail(500, 'boom') })
    await present('settlement-form')
    await vi.waitFor(() =>
      expect(element('settlement-form')!.textContent).toContain('could not be loaded'),
    )
  })
})
