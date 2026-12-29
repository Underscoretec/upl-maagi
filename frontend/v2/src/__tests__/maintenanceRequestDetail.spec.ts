import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const ID = '39dbe2b3-bb95-4701-a54d-43a702610774'
const PROPERTY = '5a8d7d2a-14a9-45d3-b460-8198df63bfb0'
const PATH = `/en/agency/operations/maintenance/requests/${ID}`
const API = `/maintenance/requests/${ID}`

const request = (over: Record<string, unknown> = {}) => ({
  id: ID,
  title: '<b>Leaking tap</b>',
  description: 'Water under the sink',
  property_id: PROPERTY,
  property_name: 'Villa Riviera',
  category: 'plumbing',
  priority: 'medium',
  status: 'reviewing',
  requested_at: '2026-12-29T08:41:42Z',
  contact_info: { name: '' },
  communication_log: [
    { timestamp: '2026-12-29T09:00:00Z', subject: 'First', message: 'Under review' },
    { timestamp: '2026-12-29T10:00:00Z', subject: 'Second', message: 'Still looking' },
  ],
  ...over,
})

type Answer = () => ReturnType<typeof ok>

function signedIn(
  options: {
    data?: Record<string, unknown>
    transitions?: string[]
    change?: Answer
    read?: Answer
  } = {},
) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  let transitions = options.transitions ?? ['start_assessment', 'reject', 'cancel', 'put_on_hold']
  const sent: unknown[] = []
  const change = (body: unknown) => {
    sent.push(body)
    return (options.change ?? (() => ok({})))()
  }
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
    [`GET ${API}`]: options.read ?? (() => ok(request(options.data))),
    [`GET ${API}/transitions`]: () => ok({ transitions }),
    [`PATCH ${API}`]: change,
    [`POST ${API}/transition`]: change,
  })
  return { calls, sent, moveTo: (next: string[]) => (transitions = next) }
}

const element = <T extends Element = HTMLElement>(id: string) =>
  document.body.querySelector<T & HTMLElement>(`[data-testid="${id}"]`)
const waitFor = (id: string) =>
  vi.waitFor(() => expect(element(id)).not.toBeNull(), { timeout: 5000 })

async function open(path = PATH, until = 'request-actions') {
  const mounted = await mountAt(path)
  await waitFor(until)
  await flushPromises()
  return mounted
}
async function ask(action: string) {
  element(`action-${action}`)!.click()
  await waitFor('action-form')
}
async function submit(reason?: string) {
  if (reason !== undefined) {
    const field = element<HTMLTextAreaElement>('action-reason')!
    field.value = reason
    field.dispatchEvent(new Event('input'))
    await flushPromises()
  }
  element('action-form')!.dispatchEvent(new Event('submit', { cancelable: true }))
  await flushPromises()
}

describe('maintenance request page', () => {
  it('shows the request as text, its messages newest first and only the allowed actions', async () => {
    signedIn()
    const { wrapper } = await open()
    expect(wrapper.text()).toContain('<b>Leaking tap</b>')
    expect(wrapper.text()).toContain('Water under the sink')
    const messages = element('request-messages')!.textContent!
    expect(messages.indexOf('Second')).toBeLessThan(messages.indexOf('First'))
    expect(element('action-start_assessment')).not.toBeNull()
    expect(element('action-reject')).not.toBeNull()
    expect(element('action-approve')).toBeNull()
    expect(element('action-start_review')).toBeNull()
  })

  it('offers nothing on a rejected request, whatever the server lists', async () => {
    signedIn({
      data: { status: 'rejected', rejection_reason: 'Not needed' },
      transitions: ['reject', 'cancel', 'put_on_hold'],
    })
    await open(PATH, 'request-closed')
    expect(element('request-closed')!.textContent).toContain('Not needed')
    expect(element('request-actions')).toBeNull()
  })

  it('never sends an id that is not one', async () => {
    const { calls } = signedIn()
    await open('/en/agency/operations/maintenance/requests/..%2Fdashboard', 'request-load-error')
    expect(element('request-load-error')!.textContent).toContain('does not exist')
    expect(calls.filter((c) => c.route.includes('/maintenance/'))).toEqual([])
  })

  it('says when the request does not exist, with no retry', async () => {
    signedIn({ read: () => fail(404, 'not_found') })
    await open(PATH, 'request-load-error')
    expect(element('request-load-error')!.textContent).toContain('does not exist')
    expect(element('request-load-error')!.querySelector('button')).toBeNull()
  })

  it('confirms a review without asking for a reason', async () => {
    const { sent } = signedIn({ data: { status: 'submitted' }, transitions: ['start_review'] })
    await open()
    await ask('start_review')
    expect(element('action-reason')).toBeNull()
    await submit()
    await vi.waitFor(() => expect(element('action-dialog')).toBeNull())
    expect(sent).toEqual([{ action: 'start_review' }])
  })

  it('asks why before rejecting, and sends it once', async () => {
    const { sent } = signedIn()
    await open()
    await ask('reject')
    await submit('   ')
    await vi.waitFor(() =>
      expect(element('action-dialog')!.textContent).toContain('Enter a reason.'),
    )
    expect(sent).toEqual([])
    await submit(' Not needed ')
    await submit()
    await vi.waitFor(() => expect(element('action-dialog')).toBeNull())
    expect(sent).toEqual([
      { action: 'reject', reason: 'Not needed', rejected_by: expect.any(String) },
    ])
  })

  it('sends a hold with its reason to the transition endpoint', async () => {
    const { sent, calls } = signedIn()
    await open()
    await ask('put_on_hold')
    await submit('Waiting for a part')
    await vi.waitFor(() => expect(element('action-dialog')).toBeNull())
    expect(sent).toEqual([{ action: 'put_on_hold', reason: 'Waiting for a part' }])
    expect(calls.some((c) => c.route === `POST ${API}/transition`)).toBe(true)
  })

  it('explains that the request changed and does not send again', async () => {
    const api = signedIn({ change: () => fail(400, 'bad_request') })
    await open()
    await ask('cancel')
    api.moveTo([])
    await submit('Duplicate')
    await vi.waitFor(() =>
      expect(element('action-error')?.textContent).toContain('the request has changed'),
    )
    expect(element<HTMLButtonElement>('action-submit')!.disabled).toBe(true)
    await submit()
    expect(api.sent).toHaveLength(1)
  })
})

describe('maintenance request page: assignment, completion and attachments', () => {
  const contractor = { id: 'c-1', company_name: 'Fix Co', contact_name: 'Ali', status: 'active' }

  function withWork(data: Record<string, unknown>, transitions: string[], list = [contractor]) {
    localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
    const sent: unknown[] = []
    const calls = mockApi({
      'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
      'GET /tenants/current': () => ok({ currency: 'XOF', country: 'CI' }),
      [`GET ${API}`]: () => ok(request(data)),
      [`GET ${API}/transitions`]: () => ok({ transitions }),
      'GET /maintenance/contractors': () => ok(list),
      [`PATCH ${API}`]: (body) => {
        sent.push(body)
        return ok({})
      },
      [`POST ${API}/attachments`]: () => ok({}),
    })
    return { calls, sent }
  }
  async function type(id: string, value: string) {
    const field = element<HTMLInputElement>(id)!
    field.value = value
    field.dispatchEvent(new Event('input'))
    await flushPromises()
  }
  async function send(form: string) {
    element(form)!.dispatchEvent(new Event('submit', { cancelable: true }))
    await flushPromises()
  }

  it('assigns the chosen contractor as assigned_to', async () => {
    const { sent } = withWork({ status: 'approved' }, ['assign'])
    await open()
    element('action-assign')!.click()
    await waitFor('contractor-c-1')
    await send('assign-form')
    await vi.waitFor(() =>
      expect(element('assign-dialog')!.textContent).toContain('Choose a contractor.'),
    )
    expect(sent).toEqual([])
    element('contractor-c-1')!.click()
    await flushPromises()
    await send('assign-form')
    await vi.waitFor(() => expect(element('assign-dialog')).toBeNull())
    expect(sent).toEqual([
      { action: 'assign', assigned_to: 'c-1', assigned_by: expect.any(String) },
    ])
  })

  it('says there is no contractor and offers to register one', async () => {
    withWork({ status: 'approved' }, ['assign'], [{ ...contractor, status: 'blacklisted' }])
    await open()
    element('action-assign')!.click()
    await waitFor('assign-none')
    element('assign-register')!.click()
    await waitFor('contractor-form')
    await send('contractor-form')
    await vi.waitFor(() =>
      expect(element('contractor-form')!.textContent).toContain('Choose at least one specialty.'),
    )
  })

  it('completes with the notes and the cost in the agency currency', async () => {
    const { sent } = withWork({ status: 'in_progress' }, ['complete'])
    await open()
    element('action-complete')!.click()
    await waitFor('complete-form')
    await send('complete-form')
    await vi.waitFor(() =>
      expect(element('complete-dialog')!.textContent).toContain('Describe the work done.'),
    )
    await type('complete-notes', ' Washer replaced ')
    await type('complete-cost', '12 000')
    await send('complete-form')
    await vi.waitFor(() => expect(element('complete-dialog')).toBeNull())
    expect(sent).toEqual([
      {
        action: 'complete',
        completion_notes: 'Washer replaced',
        actual_cost: { amount: 12000, currency: 'XOF' },
      },
    ])
  })

  it('names the contractor and says when work cannot start', async () => {
    withWork({ status: 'assigned', assigned_to: 'c-1' }, ['schedule', 'cancel'])
    await open(PATH, 'stuck')
    await vi.waitFor(() => expect(element('request-overview')!.textContent).toContain('Fix Co'))
    expect(element('nobody')).toBeNull()
  })

  it('says when a request is assigned to nobody', async () => {
    withWork({ status: 'assigned', assigned_to: '00000000-0000-0000-0000-000000000000' }, [
      'schedule',
    ])
    await open(PATH, 'nobody')
    expect(element('request-overview')!.textContent).not.toContain('Contractor')
  })

  it('uploads photos and PDFs only', async () => {
    const { calls } = withWork({}, ['cancel'])
    await open()
    const input = element<HTMLInputElement>('attachment-input')!
    const pick = async (file: File) => {
      Object.defineProperty(input, 'files', { value: [file], configurable: true })
      input.dispatchEvent(new Event('change'))
      await flushPromises()
    }
    const uploads = () => calls.filter((c) => c.route === `POST ${API}/attachments`)
    await pick(new File(['x'], 'a.exe', { type: 'application/x-msdownload' }))
    expect(element('attachment-error')!.textContent).toContain('Only JPEG, PNG and PDF')
    expect(uploads()).toHaveLength(0)
    await pick(new File(['x'], 'a.pdf', { type: 'application/pdf' }))
    expect(uploads()).toHaveLength(1)
  })
})
