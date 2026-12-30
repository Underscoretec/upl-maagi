import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const PATH = '/en/agency/operations/maintenance/requests'

const request = (over: Record<string, unknown> = {}) => ({
  id: 'r-1',
  title: '<b>Leaking tap</b>',
  property_name: 'Villa Riviera',
  category: 'plumbing',
  priority: 'medium',
  status: 'submitted',
  requested_at: '2026-12-29T08:41:42Z',
  contact_info: { name: 'Awa Koné' },
  ...over,
})

/** The shape a filtered or sorted call answers with. */
const filtered = (requests: unknown[] | null, total = requests?.length ?? 0, pages = 1) =>
  ok({ requests, total, page: 1, limit: 20, total_pages: pages })
/** The shape a plain call answers with. */
const plain = (items: unknown[] | null, total = items?.length ?? 0) =>
  ok({ items, total, page: 1, page_size: 20, total_pages: total ? 1 : 0 })

const TOTALS: Record<string, number> = {
  '': 9,
  submitted: 4,
  'reviewing,assessing': 3,
  approved: 2,
  completed: 0,
}

/**
 * The counts ask for 100 rows, then (when that is not all) one row per status;
 * anything else is the table's page.
 */
const forCounts = (query: Record<string, string>) => ['1', '100'].includes(query.page_size ?? '')
function signedIn(rows: () => ReturnType<typeof ok> = () => filtered([request()])) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
    'GET /maintenance/requests': (_body, _init, query) =>
      forCounts(query) ? filtered([], TOTALS[query.status ?? ''] ?? 0) : rows(),
  })
}

type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']
const shown = async (wrapper: Wrapper, id: string) => {
  // The first visit loads the page's code, which can take longer than the default second.
  await vi.waitFor(() => expect(wrapper.find(`[data-testid="${id}"]`).exists()).toBe(true), {
    timeout: 5000,
  })
  await flushPromises()
}
const tableCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'GET /maintenance/requests' && !forCounts(c.query))

describe('maintenance requests list', () => {
  it('shows each request as text, newest first, with its figures', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'request-row')
    const row = wrapper.get('[data-testid="request-row"]').text()
    for (const part of ['<b>Leaking tap</b>', 'Villa Riviera', 'Awa Koné', 'Plumbing', 'Medium']) {
      expect(row).toContain(part)
    }
    expect(row).toContain('Submitted')
    expect(tableCalls(calls)[0]!.query).toEqual({
      page: '1',
      page_size: '20',
      sortBy: 'reportedDate',
      sortOrder: 'desc',
    })
    expect(wrapper.get('[data-testid="request-count-all"]').text()).toBe('9')
    expect(wrapper.get('[data-testid="request-count-inReview"]').text()).toBe('3')
    expect(wrapper.get('[data-testid="request-tab-completed"]').text()).toContain('- 0')
  })

  it('counts every tab from one call when it brings them all', async () => {
    localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
    const all = ['submitted', 'reviewing', 'assessing', 'approved', 'cancelled'].map((status) =>
      request({ id: status, status }),
    )
    const calls = mockApi({
      'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
      'GET /maintenance/requests': () => filtered(all),
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'request-row')
    const count = (id: string) => wrapper.get(`[data-testid="request-count-${id}"]`).text()
    await vi.waitFor(() => expect(count('all')).toBe('5'))
    expect(['submitted', 'inReview', 'approved'].map(count)).toEqual(['1', '2', '1'])
    // The table's page and the counts.
    expect(calls.filter((c) => c.route === 'GET /maintenance/requests')).toHaveLength(2)
  })

  it('takes several statuses at once, and "All" clears them', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?status=completed`)
    await shown(wrapper, 'request-row')
    const pill = wrapper.get('[data-testid="requests-filter-status"]')
    expect(pill.text()).toBe('Completed')
    await pill.trigger('keydown', { key: 'Enter' })
    const item = (name: string) =>
      [...document.body.querySelectorAll<HTMLElement>('[role="menuitemcheckbox"]')].find(
        (el) => el.textContent?.trim() === name,
      )
    await vi.waitFor(() => expect(item('Submitted')).toBeDefined())
    item('Submitted')!.click()
    // Kept in the statuses' own order, with the menu still open.
    await vi.waitFor(() =>
      expect(router.currentRoute.value.query.status).toBe('submitted,completed'),
    )
    expect(pill.text()).toBe('Status: 2')
    await vi.waitFor(() =>
      expect(tableCalls(calls).slice(-1)[0]!.query.status).toBe('submitted,completed'),
    )
    item('All')!.click()
    await vi.waitFor(() => expect(router.currentRoute.value.query.status).toBeUndefined())
  })

  it('reads the other response shape too', async () => {
    signedIn(() => plain([request({ title: 'Plain', requested_at: '0001-01-01T00:00:00Z' })]))
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'request-row')
    expect(wrapper.get('[data-testid="request-row"]').text()).toContain('Plain')
    expect(wrapper.text()).not.toContain('Invalid Date')
  })

  it('filters from the tabs and cards, keeping it in the URL', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?page=3`)
    await shown(wrapper, 'request-row')
    await wrapper.get('[data-testid="request-tab-inReview"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ status: 'reviewing,assessing' })
    await vi.waitFor(() =>
      expect(tableCalls(calls)[tableCalls(calls).length - 1]!.query.status).toBe(
        'reviewing,assessing',
      ),
    )
    await wrapper.get('[data-testid="request-show-approved"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ status: 'approved' })
  })

  it('takes filters from the URL and ignores what it does not know', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(
      `${PATH}?status=submitted,bogus&priority=urgent&category=plumbing&q=tap&size=7`,
    )
    await shown(wrapper, 'request-row')
    expect(tableCalls(calls)[0]!.query).toEqual({
      page: '1',
      page_size: '20',
      status: 'submitted',
      category: 'plumbing',
      search: 'tap',
      sortBy: 'reportedDate',
      sortOrder: 'desc',
    })
  })

  it.each([
    ['no requests at all', PATH, 'No maintenance requests found'],
    ['nothing matching', `${PATH}?q=zzz`, 'No requests match your filters'],
  ])('says so when there are %s', async (_, path, message) => {
    signedIn(() => filtered(null, 0))
    const { wrapper } = await mountAt(path)
    await shown(wrapper, 'requests-empty')
    expect(wrapper.text()).toContain(message)
  })

  it('shows only the overdue ones, from the link or the button', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?overdue=true`)
    await shown(wrapper, 'request-row')
    expect(tableCalls(calls)[0]!.query.isOverdue).toBe('true')
    const button = wrapper.get('[data-testid="requests-filter-overdue"]')
    expect(button.attributes('aria-pressed')).toBe('true')
    await button.trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query.overdue).toBeUndefined())
    await vi.waitFor(() =>
      expect(tableCalls(calls).slice(-1)[0]!.query).not.toHaveProperty('isOverdue'),
    )
  })

  it('combines emergency, overdue and unassigned, and clears them together', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?overdue=true`)
    await shown(wrapper, 'request-row')
    await wrapper.get('[data-testid="requests-filter-emergency"]').trigger('click')
    await vi.waitFor(() =>
      expect(tableCalls(calls).slice(-1)[0]!.query).toMatchObject({
        isEmergency: 'true',
        isOverdue: 'true',
      }),
    )
    await wrapper.get('[data-testid="requests-filter-unassigned"]').trigger('click')
    await vi.waitFor(() =>
      expect(tableCalls(calls).slice(-1)[0]!.query).toMatchObject({
        isEmergency: 'true',
        isOverdue: 'true',
        isUnassigned: 'true',
      }),
    )
    expect(router.currentRoute.value.query.unassigned).toBe('true')
    await wrapper.get('[data-testid="requests-clear"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({}))
  })

  it('goes back to the last page from one past the end', async () => {
    signedIn(() => filtered([request()], 25, 2))
    const { wrapper } = await mountAt(`${PATH}?page=9`)
    await shown(wrapper, 'request-row')
    await vi.waitFor(() => expect(router.currentRoute.value.query.page).toBe('2'))
  })

  it.each([
    ['fails', fail(500, 'internal')],
    ['has neither list', ok({ total: 2 })],
    ['has rows that cannot be read', filtered([{ name: 'x' }], 1)],
  ])('shows an error, not "no requests", when the answer %s', async (_, answer) => {
    signedIn(() => answer)
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'requests-error')
    expect(wrapper.find('[data-testid="requests-empty"]').exists()).toBe(false)
  })

  it('retries, and offers no retry when access is refused', async () => {
    let status = 500
    signedIn(() => (status ? fail(status, 'x') : filtered([request()])))
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'requests-error')
    status = 0
    await wrapper.get('[data-testid="requests-retry"]').trigger('click')
    await shown(wrapper, 'request-row')

    status = 403
    await wrapper.get('[data-testid="request-tab-approved"]').trigger('click')
    await shown(wrapper, 'requests-error')
    expect(wrapper.text()).toContain('do not have access')
    expect(wrapper.find('[data-testid="requests-retry"]').exists()).toBe(false)
  })

  it('reads in French', async () => {
    signedIn()
    const { wrapper } = await mountAt('/fr/agency/operations/maintenance/requests')
    await shown(wrapper, 'request-row')
    expect(wrapper.text()).toContain('Total des demandes')
    expect(wrapper.get('[data-testid="request-row"]').text()).toContain('Soumise')
  })
})

describe('maintenance requests: order, grouping and approval', () => {
  const assessing = request({ id: 'r-2', title: 'No power', status: 'assessing' })

  function withApproval(
    answers: Record<string, () => ReturnType<typeof ok>> = {},
    rows: unknown[] = [request(), assessing],
  ) {
    localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
    const sent: unknown[] = []
    const calls = mockApi({
      'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
      'GET /tenants/current': () => ok({ currency: 'XOF', country: 'CI' }),
      'GET /maintenance/requests': (_body, _init, query) =>
        forCounts(query) ? filtered([], 2) : filtered(rows),
      'PATCH /maintenance/requests/r-2': (body) => {
        sent.push(body)
        return (answers.patch ?? (() => ok({})))()
      },
      'GET /maintenance/requests/r-2': answers.read ?? (() => ok({ status: 'assessing' })),
    })
    return { calls, sent }
  }

  const element = <T extends Element = HTMLElement>(id: string) =>
    document.body.querySelector<T & HTMLElement>(`[data-testid="${id}"]`)
  async function type(id: string, value: string) {
    const field = element<HTMLInputElement>(id)!
    field.value = value
    field.dispatchEvent(new Event(field.tagName === 'SELECT' ? 'change' : 'input'))
    await flushPromises()
  }
  async function submit() {
    element('approve-form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await flushPromises()
  }
  async function openDialog() {
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'request-row')
    await wrapper.get('[data-testid="request-approve"]').trigger('click')
    await vi.waitFor(() => expect(element('approve-form')).not.toBeNull())
    return wrapper
  }

  it('sorts by reported date, priority or status, either way, as the URL says', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?sort=priority&order=asc`)
    await shown(wrapper, 'request-row')
    expect(tableCalls(calls)[0]!.query).toMatchObject({ sortBy: 'priority', sortOrder: 'asc' })

    // The chosen row of the Sort menu turns the direction round.
    await wrapper.get('[data-testid="requests-sort"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
    const chosen = document.body.querySelector<HTMLElement>(
      '[role="menuitemradio"][aria-checked="true"]',
    )!
    expect(chosen.textContent).toContain('Ascending')
    chosen.click()
    await flushPromises()
    await vi.waitFor(() =>
      expect(tableCalls(calls).slice(-1)[0]!.query).toMatchObject({
        sortBy: 'priority',
        sortOrder: 'desc',
      }),
    )
    await router.replace({ query: { sort: 'status' } })
    await vi.waitFor(() =>
      expect(tableCalls(calls).slice(-1)[0]!.query).toMatchObject({ sortBy: 'status' }),
    )
    await router.replace({ query: { sort: 'bogus' } })
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({ sort: 'bogus' }))
    expect(
      tableCalls(calls).every((call) =>
        ['reportedDate', 'priority', 'status'].includes(call.query.sortBy as string),
      ),
    ).toBe(true)
  })

  it('groups the rows on screen by renter without asking the server again', async () => {
    const calls = signedIn(() =>
      filtered([request(), request({ id: 'r-2', contact_info: null }), request({ id: 'r-3' })]),
    )
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'request-row')
    const before = tableCalls(calls).length
    await router.replace({ query: { group: 'renter' } })
    await flushPromises()
    const names = wrapper.findAll('[data-testid="request-group"]').map((g) => g.text())
    expect(names).toEqual(['Awa Koné2', 'No renter1'])
    expect(wrapper.findAll('[data-testid="request-row"]')).toHaveLength(3)
    expect(tableCalls(calls)).toHaveLength(before)
  })

  it('folds a group and opens it again', async () => {
    signedIn(() => filtered([request(), request({ id: 'r-2', contact_info: null })]))
    const { wrapper } = await mountAt(`${PATH}?group=renter`)
    await shown(wrapper, 'request-group')
    const heading = wrapper.get('[data-testid="request-group"] button')
    expect(heading.attributes('aria-expanded')).toBe('true')
    await heading.trigger('click')
    expect(heading.attributes('aria-expanded')).toBe('false')
    expect(wrapper.findAll('[data-testid="request-row"]')).toHaveLength(1)
    await heading.trigger('click')
    expect(wrapper.findAll('[data-testid="request-row"]')).toHaveLength(2)
  })

  it('opens the request from its row, but not from a button in it', async () => {
    withApproval()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'request-row')
    await wrapper.get('[data-testid="request-approve"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('agency.maintenanceRequests')
    await wrapper.findAll('[data-testid="request-row"] td')[0]!.trigger('click')
    // The first visit loads the page's code.
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe(`${PATH}/r-1`), {
      timeout: 5000,
    })
  })

  it('offers approval only for a request being assessed', async () => {
    withApproval()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'request-row')
    const buttons = wrapper.findAll('[data-testid="request-approve"]')
    expect(buttons).toHaveLength(1)
    expect(buttons[0]!.attributes('aria-label')).toBe('Approve No power')
  })

  it('approves once with the note and cost, then changes the priority', async () => {
    const { sent } = withApproval()
    await openDialog()
    await type('approve-notes', '  Go ahead  ')
    await type('approve-cost', '25 000')
    await type('approve-priority', 'emergency')
    await submit()
    await submit()
    await vi.waitFor(() => expect(element('approve-dialog')).toBeNull())
    expect(sent).toEqual([
      {
        action: 'approve',
        approved_by: expect.any(String),
        notes: 'Go ahead',
        estimated_cost: { amount: 25000, currency: 'XOF' },
      },
      { priority: 'emergency' },
    ])
  })

  it('refuses a cost that is not an amount', async () => {
    const { sent } = withApproval()
    await openDialog()
    await type('approve-cost', '12.5')
    await submit()
    await vi.waitFor(() =>
      expect(element('approve-dialog')!.textContent).toContain('Enter a valid amount.'),
    )
    expect(sent).toEqual([])
  })

  it('explains that the request moved on, and does not send it again', async () => {
    const { sent } = withApproval({
      patch: () => fail(400, 'bad_request'),
      read: () => ok({ status: 'rejected' }),
    })
    await openDialog()
    await submit()
    await vi.waitFor(() =>
      expect(element('approve-error')?.textContent).toContain('Its status is now: Rejected.'),
    )
    expect(element<HTMLButtonElement>('approve-submit')!.disabled).toBe(true)
    await submit()
    expect(sent).toHaveLength(1)
  })

  it('keeps the dialog open to try again when the server fails', async () => {
    withApproval({ patch: () => fail(500, 'internal_error') })
    await openDialog()
    await submit()
    await vi.waitFor(() =>
      expect(element('approve-error')?.textContent).toContain('could not be approved'),
    )
    expect(element<HTMLButtonElement>('approve-submit')!.disabled).toBe(false)
  })
})
